// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package exhash

import (
	"crypto/aes"
	"crypto/cipher"
	cryptorand "crypto/rand"
	"crypto/sha256"
	b64 "encoding/base64"
	"io"

	"github.com/cockroachdb/errors"
)

// FSEncryptGCM encrypts data using AES-GCM for authenticated encryption.
// GCM mode provides both confidentiality and authenticity.
func FSEncryptGCM(plaintext string, key string) (string, error) {
	if plaintext == "" {
		return "", errors.New("plaintext cannot be empty")
	}
	if key == "" {
		return "", errors.New("key cannot be empty")
	}

	// Derive key from the main key
	keyBs := sha256.Sum256([]byte(key))
	encKey := keyBs[:32] // Use full 256-bit key for AES-256

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return "", errors.Wrap(err, "create cipher error")
	}

	// Create GCM mode
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", errors.Wrap(err, "create GCM error")
	}

	// Generate cryptographically secure random nonce
	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(cryptorand.Reader, nonce); err != nil {
		return "", errors.Wrap(err, "generate nonce error")
	}

	// Encrypt and authenticate
	encrypted := aesgcm.Seal(nil, nonce, []byte(plaintext), nil)

	// Combine nonce + encrypted (which includes the auth tag)
	result := make([]byte, len(nonce)+len(encrypted))
	copy(result, nonce)
	copy(result[len(nonce):], encrypted)

	return b64.StdEncoding.EncodeToString(result), nil
}

// FSDecryptGCM decrypts data encrypted by FSEncryptGCM using AES-GCM.
func FSDecryptGCM(encrypt string, key string) (string, error) {
	buf, err := b64.StdEncoding.DecodeString(encrypt)
	if err != nil {
		return "", errors.Wrap(err, "base64 decode error")
	}

	// Derive key
	keyBs := sha256.Sum256([]byte(key))
	encKey := keyBs[:32] // Use full 256-bit key for AES-256

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return "", errors.Wrap(err, "create cipher error")
	}

	// Create GCM mode
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", errors.Wrap(err, "create GCM error")
	}

	// Minimum size: nonce + ciphertext + auth tag
	if len(buf) < aesgcm.NonceSize()+aesgcm.Overhead() {
		return "", errors.New("cipher too short")
	}

	// Extract nonce and ciphertext
	nonce := buf[:aesgcm.NonceSize()]
	ciphertext := buf[aesgcm.NonceSize():]

	// Decrypt and verify
	plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", errors.Wrap(err, "decryption failed")
	}

	return string(plaintext), nil
}
