package excmd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExecWithoutStderr(t *testing.T) {
	if !CheckBin("false") {
		t.Skip("false is unavailable")
	}
	_, err := Exec("false")
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
}

func TestDownloadFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/missing":
			http.NotFound(writer, req)
			return
		case "/incomplete":
			writer.Header().Set("Content-Length", "100")
		}
		_, _ = writer.Write([]byte(req.URL.Path))
	}))
	defer server.Close()

	dir := t.TempDir()
	DownloadFile(server.URL+"/file%20name?part=1", dir)
	name := filepath.Join(dir, "file name")
	content, err := os.ReadFile(name)
	require.NoError(t, err)
	require.Equal(t, "/file name", string(content))

	require.NoError(t, DownloadFileWithError(server.URL+"/replacement", name))
	require.Error(t, DownloadFileWithError(server.URL+"/missing", name))
	require.Error(t, DownloadFileWithError(server.URL+"/incomplete", name))
	content, err = os.ReadFile(name)
	require.NoError(t, err)
	require.Equal(t, "/replacement", string(content))
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
}
