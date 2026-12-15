// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Cilium

package exkube

import (
	"context"
	"fmt"
	"io"
	"sync"

	"github.com/cockroachdb/errors"
)

// CtrlCReader implements a simple Reader/Closer that returns Ctrl-C and EOF
// on Read() after it has been closed, and nothing before it.
type CtrlCReader struct {
	ctx       context.Context
	closeOnce sync.Once
	closed    chan struct{}
}

// NewCtrlCReader returns a new CtrlCReader instance
func NewCtrlCReader(ctx context.Context) *CtrlCReader {
	return &CtrlCReader{
		ctx:    ctx,
		closed: make(chan struct{}),
	}
}

// Read implements io.Reader.
// Blocks until we are done.
func (cc *CtrlCReader) Read(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	select {
	case <-cc.closed:
		// Graceful close, EOF without any data
		return 0, io.EOF
	case <-cc.ctx.Done():
		// Context cancelled, send Ctrl-C/Ctrl-D
		p[0] = byte(3) // Ctrl-C
		if len(p) > 1 {
			// Add Ctrl-D for the case Ctrl-C alone is ineffective.
			// We skip this in the odd case where the buffer is too small.
			p[1] = byte(4) // Ctrl-D
			return 2, io.EOF
		}
		return 1, io.EOF
	}
}

// Close implements io.Closer. Note that we do not return an error on
// second close, not do we wait for the close to have any effect.
func (cc *CtrlCReader) Close() error {
	cc.closeOnce.Do(func() {
		close(cc.closed)
	})
	return nil
}

// CopyOptions have the data required to perform the copy operation
type CopyOptions struct {
	// Maximum number of retries, -1 for unlimited retries.
	MaxTries int

	// ReaderFunc is the actual implementation for reading file content
	ReadFunc ReadFunc
}

// ReadFunc function is to support reading content from given offset till EOF.
// The content will be written to io.Writer.
type ReadFunc func(offset uint64, writer io.Writer) error

// CopyPipe struct is simple implementation to support copy files with retry.
type CopyPipe struct {
	Options *CopyOptions

	Reader *io.PipeReader
	Writer *io.PipeWriter

	bytesRead uint64
	retries   int
}

func copyTo(dst io.Writer, options *CopyOptions) error {
	pipe := &CopyPipe{Options: options}
	pipe.startReadFrom(0)
	_, err := io.Copy(dst, pipe)
	// 重试会替换 Reader。关闭当前读端，让本地写入失败时阻塞的生产者退出。
	_ = pipe.Reader.CloseWithError(err)
	return err
}

func (t *CopyPipe) startReadFrom(offset uint64) {
	reader, writer := io.Pipe()
	t.Reader, t.Writer = reader, writer
	read := t.Options.ReadFunc
	go func() {
		err := read(offset, writer)
		_ = writer.CloseWithError(err)
	}()
}

// Read function is to satisfy io.Reader interface.
// This is simple implementation to support resuming copy in case of there is any temporary issue (e.g. networking)
func (t *CopyPipe) Read(p []byte) (int, error) {
	for {
		n, err := t.Reader.Read(p)
		t.bytesRead += uint64(n)
		if err == nil || errors.Is(err, io.EOF) || errors.Is(err, io.ErrClosedPipe) ||
			errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return n, err
		}

		if t.Options.MaxTries >= 0 && t.retries >= t.Options.MaxTries {
			return n, fmt.Errorf("dropping out copy after %d retries: %w", t.retries, err)
		}

		_ = t.Reader.Close()
		// tail -c+N 从第 N 个字节开始，首次读取仍沿用偏移 0。
		offset := t.bytesRead
		if offset > 0 {
			offset++
		}
		t.retries++
		t.startReadFrom(offset)
	}
}
