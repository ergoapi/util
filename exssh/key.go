// AGPL License
// Copyright (c) 2023 ysicing <i@ysicing.me>

package exssh

import (
	"bytes"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/cockroachdb/errors"
	gossh "golang.org/x/crypto/ssh"
)

// This file Borrowed from https://github.com/docker/machine/blob/master/libmachine/ssh/keys.go.
var (
	ErrKeyGeneration     = errors.New("unable to generate key")
	ErrValidation        = errors.New("unable to validate key")
	ErrPublicKey         = errors.New("unable to convert public key")
	ErrUnableToWriteFile = errors.New("unable to write file")
)

// KeyPair struct for private/public key.
type KeyPair struct {
	PrivateKey []byte
	PublicKey  []byte
}

// NewKeyPair generates a new SSH keypair
// The private key uses PKCS#1 DER and the public key uses authorized_keys format.
func NewKeyPair() (keyPair *KeyPair, err error) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, ErrKeyGeneration
	}
	if err := priv.Validate(); err != nil {
		return nil, ErrValidation
	}
	privDer := x509.MarshalPKCS1PrivateKey(priv)

	pubSSH, err := gossh.NewPublicKey(&priv.PublicKey)
	if err != nil {
		return nil, ErrPublicKey
	}
	return &KeyPair{
		PrivateKey: privDer,
		PublicKey:  gossh.MarshalAuthorizedKey(pubSSH),
	}, nil
}

// WriteToFile writes keypair to files.
func (kp *KeyPair) WriteToFile(privateKeyPath string, publicKeyPath string) error {
	privateKey := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: kp.PrivateKey})
	if err := writeKeyFile(privateKeyPath, privateKey); err != nil {
		return err
	}
	return writeKeyFile(publicKeyPath, kp.PublicKey)
}

func writeKeyFile(name string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
		return fmt.Errorf("fail to create default ssh dir: %w", err)
	}
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return errors.Join(ErrUnableToWriteFile, err)
	}
	if runtime.GOOS != "windows" {
		err = file.Chmod(0600)
	}
	if err == nil {
		_, err = file.Write(data)
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return errors.Join(ErrUnableToWriteFile, err)
	}
	return nil
}

// Fingerprint 返回无分隔符的 MD5 十六进制指纹，公钥无效时返回空串。
func (kp *KeyPair) Fingerprint() string {
	key, _, _, rest, err := gossh.ParseAuthorizedKey(kp.PublicKey)
	if err != nil || len(bytes.TrimSpace(rest)) != 0 {
		return ""
	}
	return fmt.Sprintf("%x", md5.Sum(key.Marshal()))
}

// GenerateSSHKey generates SSH keypair based on path of the private key
// The public key would be generated to the same path with ".pub" added.
func GenerateSSHKey(path string) error {
	if _, err := os.Stat(path); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("desired directory for SSH keys does not exist: %s", err)
		}

		kp, err := NewKeyPair()
		if err != nil {
			return fmt.Errorf("error generating key pair: %s", err)
		}

		if err := kp.WriteToFile(path, fmt.Sprintf("%s.pub", path)); err != nil {
			return fmt.Errorf("error writing keys to file(s): %s", err)
		}
	}

	return nil
}

// RemoveSSHKey delete SSH keypair based on path.
func RemoveSSHKey(path string) error {
	if _, err := os.Stat(path); err == nil {
		_ = os.Remove(path)
	}

	return nil
}
