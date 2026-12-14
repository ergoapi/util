// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package expass

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAesDecryptGCMLegacyFormat(t *testing.T) {
	const encrypted = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gISIjJCUmJygpKitgQUduwcMARrbTvHlXdXaXZBrCiqSkOwMiUb5ofHRh"
	const key = "fixture-only"
	plaintext, err := AesDecryptGCM(encrypted, key)
	require.NoError(t, err)
	require.Equal(t, "兼容性测试", plaintext)

	raw, err := base64.StdEncoding.DecodeString(encrypted)
	require.NoError(t, err)
	for _, offset := range []int{0, 32, 32 + 12, len(raw) - 1} {
		raw[offset] ^= 1
		got, err := AesDecryptGCM(base64.StdEncoding.EncodeToString(raw), key)
		require.ErrorContains(t, err, "decryption failed")
		require.Empty(t, got)
		raw[offset] ^= 1
	}
}
