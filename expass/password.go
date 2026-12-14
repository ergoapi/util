// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package expass

import (
	"crypto/aes"
	"crypto/cipher"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"strconv"

	"github.com/cockroachdb/errors"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/pbkdf2"
)

const (
	defaultPBKDF2Iterations = 600_000
	defaultSaltLength       = 32
	derivedKeyLength        = 32
	gcmOverhead             = 12 + 16 // 历史格式包含 12 字节 nonce 和 16 字节认证标签。
)

// Config holds configuration for password operations
type Config struct {
	PBKDF2Iterations int
	SaltLength       int
	BCryptCost       int
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		PBKDF2Iterations: defaultPBKDF2Iterations,
		SaltLength:       defaultSaltLength,
		BCryptCost:       bcrypt.DefaultCost,
	}
}

// GenerateHash generates a bcrypt hash of the password using the default cost
func GenerateHash(password []byte) ([]byte, error) {
	return GenerateHashWithCost(password, bcrypt.DefaultCost)
}

// GenerateHashWithCost generates a bcrypt hash with specified cost
func GenerateHashWithCost(password []byte, cost int) ([]byte, error) {
	if len(password) == 0 {
		return nil, errors.New("password cannot be empty")
	}
	return bcrypt.GenerateFromPassword(password, cost)
}

// CompareHash compares a bcrypt hashed password with its possible plaintext equivalent.
func CompareHash(hashedPassword, password []byte) bool {
	return bcrypt.CompareHashAndPassword(hashedPassword, password) == nil
}

// SaltPbkdf2Pass generates a PBKDF2 hash with configurable iterations
func SaltPbkdf2Pass(salt, password string, iterations int) string {
	if iterations <= 0 {
		iterations = defaultPBKDF2Iterations
	}
	digest := pbkdf2.Key([]byte(password), []byte(salt), iterations, derivedKeyLength, sha256.New)
	return "pbkdf2_sha256$" + strconv.Itoa(iterations) + "$" + salt + "$" + base64.StdEncoding.EncodeToString(digest)
}

// SaltPbkdf2PassDefault generates a PBKDF2 hash with default iterations
func SaltPbkdf2PassDefault(salt, password string) string {
	return SaltPbkdf2Pass(salt, password, defaultPBKDF2Iterations)
}

func newPasswordGCM(password string, salt []byte) (cipher.AEAD, error) {
	key := pbkdf2.Key([]byte(password), salt, defaultPBKDF2Iterations, derivedKeyLength, sha256.New)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create cipher")
	}
	aesgcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create GCM")
	}
	return aesgcm, nil
}

// AesEncryptGCM 使用 AES-GCM 加密，返回盐、nonce、密文和认证标签的 Base64 编码。
func AesEncryptGCM(data, password string) (string, error) {
	if data == "" {
		return "", errors.New("data cannot be empty")
	}
	if password == "" {
		return "", errors.New("password cannot be empty")
	}

	salt := make([]byte, defaultSaltLength)
	if _, err := io.ReadFull(cryptorand.Reader, salt); err != nil {
		return "", errors.Wrap(err, "failed to generate salt")
	}

	aesgcm, err := newPasswordGCM(password, salt)
	if err != nil {
		return "", err
	}

	// 密文前缀与用作附加认证数据的盐必须使用独立的存储空间。
	result := make([]byte, len(salt), len(salt)+aesgcm.Overhead()+len(data))
	copy(result, salt)
	result = aesgcm.Seal(result, nil, []byte(data), salt)
	return base64.StdEncoding.EncodeToString(result), nil
}

// AesDecryptGCM decrypts data encrypted by AesEncryptGCM using AES-GCM.
func AesDecryptGCM(data, password string) (string, error) {
	if data == "" {
		return "", errors.New("encrypted data cannot be empty")
	}
	if password == "" {
		return "", errors.New("password cannot be empty")
	}

	// Decode from base64
	encrypted, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", errors.Wrap(err, "failed to decode base64")
	}

	if len(encrypted) < defaultSaltLength+gcmOverhead {
		return "", errors.New("invalid encrypted data format")
	}
	salt := encrypted[:defaultSaltLength]
	aesgcm, err := newPasswordGCM(password, salt)
	if err != nil {
		return "", err
	}

	plaintext, err := aesgcm.Open(nil, nil, encrypted[defaultSaltLength:], salt)
	if err != nil {
		return "", errors.Wrap(err, "decryption failed")
	}

	return string(plaintext), nil
}
