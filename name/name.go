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
	"unicode/utf8"
)

// GuessPluralName returns the plural form of the word
func GuessPluralName(name string) string {
	if name == "" {
		return name
	}
	if strings.EqualFold(name, "Endpoints") {
		return name
	}
	if strings.HasSuffix(name, "s") || strings.HasSuffix(name, "ch") ||
		strings.HasSuffix(name, "x") || strings.HasSuffix(name, "sh") {
		return name + "es"
	}
	switch strings.ToLower(name) {
	case "leaf", "wolf", "shelf", "half", "calf", "thief", "loaf", "elf", "self":
		return name[:len(name)-1] + "ves"
	case "knife", "life", "wife":
		return name[:len(name)-2] + "ves"
	}
	if strings.HasSuffix(name, "y") && len(name) > 2 && !strings.ContainsAny(name[len(name)-2:len(name)-1], "aeiou") {
		return name[0:len(name)-1] + "ies"
	}
	return name + "s"
}

// Limit 按字节限制名称长度。达到上限时附加哈希，空间不足时仅保留哈希。
func Limit(s string, count int) string {
	if count <= 0 {
		return ""
	}
	if len(s) < count {
		return s
	}
	// 保留已有资源名称的五位后缀，避免升级后同一输入生成不同名称。
	digest := md5.Sum([]byte(s))
	hash := hex.EncodeToString(digest[:3])[:5]
	if count <= len(hash) {
		return hash[:count]
	}
	end := count - 6
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end] + "-" + hash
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
