// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package name

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// GuessPluralName returns the plural form of the word
func GuessPluralName(name string) string {
	if name == "" {
		return name
	}
	if strings.EqualFold(name, "Endpoints") {
		return name
	}
	if suffix(name, "s") || suffix(name, "ch") || suffix(name, "x") || suffix(name, "sh") {
		return name + "es"
	}
	if suffix(name, "f") || suffix(name, "fe") {
		return name + "ves"
	}
	if suffix(name, "y") && len(name) > 2 && !strings.ContainsAny(name[len(name)-2:len(name)-1], "[aeiou]") {
		return name[0:len(name)-1] + "ies"
	}
	return name + "s"
}

func suffix(str, end string) bool {
	return strings.HasSuffix(str, end)
}

// Limit the length of a string to count characters. If the string's length is
// greater or equal to count, it will be truncated and a hash will be appended
// to the end.
// Warning: runtime error for count <= 5: https://go.dev/play/p/UAbpZIOvIYo
func Limit(s string, count int) string {
	if len(s) < count {
		return s
	}
	// 保留已有资源名称的五位后缀，避免升级后同一输入生成不同名称。
	digest := md5.Sum([]byte(s))
	return s[:count-6] + "-" + hex.EncodeToString(digest[:3])[:5]
}

// SafeConcatName concatenates the given strings with a dash and returns a string
func SafeConcatName(name ...string) string {
	fullPath := strings.Join(name, "-")
	if len(fullPath) < 64 {
		return fullPath
	}
	digest := sha256.Sum256([]byte(fullPath))
	// since we cut the string in the middle, the last char may not be compatible with what is expected in k8s
	// we are checking and if necessary removing the last char
	c := fullPath[56]
	if 'a' <= c && c <= 'z' || '0' <= c && c <= '9' {
		return fullPath[0:57] + "-" + hex.EncodeToString(digest[0:])[0:5]
	}

	return fullPath[0:56] + "-" + hex.EncodeToString(digest[0:])[0:6]
}
