package exssh

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
)

func TestKeyPairFingerprint(t *testing.T) {
	pair, err := NewKeyPair()
	require.NoError(t, err)
	key, _, _, rest, err := ssh.ParseAuthorizedKey(pair.PublicKey)
	require.NoError(t, err)
	require.Empty(t, rest)
	want := strings.ReplaceAll(ssh.FingerprintLegacyMD5(key), ":", "")
	require.Equal(t, want, pair.Fingerprint())
	pair.PublicKey = append(pair.PublicKey, pair.PublicKey...)
	require.Empty(t, pair.Fingerprint())
	pair.PublicKey = []byte("invalid")
	require.Empty(t, pair.Fingerprint())
}

func TestKeyPairWriteToFile(t *testing.T) {
	pair, err := NewKeyPair()
	require.NoError(t, err)
	private := filepath.Join(t.TempDir(), "id_rsa")
	public := private + ".pub"
	require.NoError(t, os.WriteFile(private, nil, 0644))
	require.NoError(t, pair.WriteToFile(private, public))
	data, err := os.ReadFile(private)
	require.NoError(t, err)
	signer, err := ssh.ParsePrivateKey(data)
	require.NoError(t, err)
	data, err = os.ReadFile(public)
	require.NoError(t, err)
	require.Equal(t, ssh.MarshalAuthorizedKey(signer.PublicKey()), data)
	if runtime.GOOS != "windows" {
		info, err := os.Stat(private)
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0600), info.Mode().Perm())
	}
}
