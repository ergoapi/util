// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package exhash

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	b64 "encoding/base64"

	"github.com/cockroachdb/errors"
)

func newFSGCM(key string) (cipher.AEAD, error) {
	digest := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(digest[:])
	if err != nil {
		return nil, errors.Wrap(err, "create cipher error")
	}
	aesgcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, errors.Wrap(err, "create GCM error")
	}
	return aesgcm, nil
}

// FSEncryptGCM 使用 AES-GCM 加密，返回 nonce、密文和认证标签的 Base64 编码。
func FSEncryptGCM(plaintext string, key string) (string, error) {
	if plaintext == "" {
		return "", errors.New("plaintext cannot be empty")
	}
	if key == "" {
		return "", errors.New("key cannot be empty")
	}

	aesgcm, err := newFSGCM(key)
	if err != nil {
		return "", err
	}
	encrypted := aesgcm.Seal(nil, nil, []byte(plaintext), nil)
	return b64.StdEncoding.EncodeToString(encrypted), nil
}

// FSDecryptGCM decrypts data encrypted by FSEncryptGCM using AES-GCM.
func FSDecryptGCM(encrypt string, key string) (string, error) {
	buf, err := b64.StdEncoding.DecodeString(encrypt)
	if err != nil {
		return "", errors.Wrap(err, "base64 decode error")
	}

	aesgcm, err := newFSGCM(key)
	if err != nil {
		return "", err
	}
	if len(buf) < aesgcm.Overhead() {
		return "", errors.New("cipher too short")
	}

	plaintext, err := aesgcm.Open(nil, nil, buf, nil)
	if err != nil {
		return "", errors.Wrap(err, "decryption failed")
	}

	return string(plaintext), nil
}
