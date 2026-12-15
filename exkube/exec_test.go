package exkube

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCopyToResumesAfterPartialRead(t *testing.T) {
	var dst bytes.Buffer
	var offsets []uint64
	err := copyTo(&dst, &CopyOptions{
		MaxTries: 2,
		ReadFunc: func(offset uint64, writer io.Writer) error {
			offsets = append(offsets, offset)
			switch len(offsets) {
			case 1:
				return io.ErrUnexpectedEOF
			case 2:
				if _, err := io.WriteString(writer, "abc"); err != nil {
					return err
				}
				return io.ErrUnexpectedEOF
			default:
				_, err := io.WriteString(writer, "def")
				return err
			}
		},
	})
	require.NoError(t, err)
	require.Equal(t, []uint64{0, 0, 4}, offsets)
	require.Equal(t, "abcdef", dst.String())
}

type failingWriter struct {
	err error
}

func (dst failingWriter) Write([]byte) (int, error) {
	return 0, dst.err
}

func TestCopyToUnblocksWriterAfterRetry(t *testing.T) {
	writeErr := errors.New("destination full")
	done := make(chan error, 1)
	attempts := 0
	err := copyTo(failingWriter{writeErr}, &CopyOptions{
		MaxTries: 1,
		ReadFunc: func(_ uint64, writer io.Writer) error {
			attempts++
			if attempts == 1 {
				return io.ErrUnexpectedEOF
			}
			_, err := io.WriteString(writer, "first")
			if err == nil {
				_, err = io.WriteString(writer, "blocked")
			}
			done <- err
			return err
		},
	})
	require.ErrorIs(t, err, writeErr)
	select {
	case err := <-done:
		require.ErrorIs(t, err, writeErr)
	case <-time.After(2 * time.Second):
		t.Fatal("writer remained blocked after destination failure")
	}
}

func TestCopyToStopsRetrying(t *testing.T) {
	for _, test := range []struct {
		err      error
		attempts int
	}{
		{context.Canceled, 1},
		{context.DeadlineExceeded, 1},
		{io.ErrUnexpectedEOF, 3},
	} {
		attempts := 0
		err := copyTo(io.Discard, &CopyOptions{
			MaxTries: 2,
			ReadFunc: func(uint64, io.Writer) error {
				attempts++
				return test.err
			},
		})
		require.ErrorIs(t, err, test.err)
		require.Equal(t, test.attempts, attempts)
	}
}

func TestCopyFromPodRejectsInvalidDestinationBeforeStreaming(t *testing.T) {
	client := &Client{}
	err := client.CopyFromPod(t.Context(), "ns", "pod", "container", "source", t.TempDir(), 0)
	require.Error(t, err)
}
