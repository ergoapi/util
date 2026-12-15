package exkube

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKubeconfigFallback(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	path := filepath.Join(home, ".kube", "config")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
	const kubeconfig = `apiVersion: v1
kind: Config
clusters:
- name: local
  cluster:
    server: https://localhost:6443
contexts:
- name: local
  context:
    cluster: local
current-context: local
`
	require.NoError(t, os.WriteFile(path, []byte(kubeconfig), 0600))

	options := &ClientConfig{QPS: 25, Burst: 50}
	config, err := NewRestConfig(options)
	require.NoError(t, err)
	require.Equal(t, "https://localhost:6443", config.Host)
	require.Equal(t, options.QPS, config.QPS)
	require.Equal(t, options.Burst, config.Burst)

	client, err := New(options)
	require.NoError(t, err)
	require.NotNil(t, client)
	require.Empty(t, options.Kubeconfig)

	options.Kubeconfig = filepath.Join(home, "missing")
	client, err = NewFromConfig(options)
	require.Error(t, err)
	require.Nil(t, client)
}
