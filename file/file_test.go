package file

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadLines(t *testing.T) {
	name := filepath.Join(t.TempDir(), "input")
	require.Empty(t, ReadFileOneLine(name))
	require.NoFileExists(t, name)
	long := strings.Repeat("x", 100000)
	require.NoError(t, WriteFile(name, long+"\r\n\nlast", true))
	lines, err := ReadLines(name)
	require.NoError(t, err)
	require.Equal(t, []string{long, "", "last"}, lines)
	require.Equal(t, long+"\r\n", ReadFileOneLine(name))

	require.NoError(t, WriteFile(name, "last", true))
	require.Equal(t, "last", ReadFileOneLine(name))
	_, err = ReadLines(filepath.Dir(name))
	require.Error(t, err)
}

func TestWriteAndHashFile(t *testing.T) {
	name := filepath.Join(t.TempDir(), "subdir", "with spaces")
	_, err := Md5FromLocal(name)
	require.ErrorIs(t, err, os.ErrNotExist)
	require.NoError(t, WriteFileWithLine(name, "abc"))
	digest, err := Md5FromLocal(name)
	require.NoError(t, err)
	require.Equal(t, "0bee89b07a248e27c83fc3d5951213c1", digest)
	require.NoError(t, WriteFileWithLine(name, "next"))
	content, err := ReadAll(name)
	require.NoError(t, err)
	require.Equal(t, "abc\nnext\n", string(content))
	require.Error(t, WriteFileWithLine(filepath.Join(name, "child"), "invalid"))
}

func TestCopyWithoutOverwrite(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	require.NoError(t, Mkdir(filepath.Join(source, "empty")))
	require.NoError(t, WriteFile(filepath.Join(source, "existing"), "new", true))
	require.NoError(t, WriteFile(filepath.Join(target, "existing"), "old", true))
	require.NoError(t, Copy(source, target, false))
	require.DirExists(t, filepath.Join(target, "empty"))
	require.Equal(t, "old", ReadFileOneLine(filepath.Join(target, "existing")))
	nested := filepath.Join(source, "backup")
	require.NoError(t, Mkdir(nested))
	require.NoError(t, Copy(source, nested, false))
	require.NoDirExists(t, filepath.Join(nested, "backup"))
	require.ErrorIs(t, Copy(filepath.Join(source, "missing"), target, false), os.ErrNotExist)
}

func TestDirFilesListInvalidPattern(t *testing.T) {
	dir := t.TempDir()
	_, err := DirFilesList(dir, []string{"["}, nil)
	require.Error(t, err)
	_, err = DirFilesList(dir, nil, []string{"["})
	require.Error(t, err)
}
