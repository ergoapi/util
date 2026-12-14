// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package expass

import (
	cryptorand "crypto/rand"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cockroachdb/errors"
	"github.com/ergoapi/util/common"
)

// Character sets for password generation
var (
	AlphaNum        = common.DIGITS + common.Alpha
	AlphaNumSymbols = AlphaNum + common.Symbols
)

// NewPwGen 从字符集中均匀抽取 length 个 Unicode 码点。
func NewPwGen(length int, chars string) (string, error) {
	if length <= 0 {
		return "", errors.New("length must be positive")
	}
	if len(chars) == 0 {
		return "", errors.New("chars cannot be empty")
	}

	count := utf8.RuneCountInString(chars)
	var runes []rune
	if count != len(chars) {
		runes = []rune(chars)
	}
	var result strings.Builder
	result.Grow(length)
	limit := big.NewInt(int64(count))
	for range length {
		index, err := cryptorand.Int(cryptorand.Reader, limit)
		if err != nil {
			return "", errors.Wrap(err, "failed to generate random number")
		}
		if runes == nil {
			result.WriteByte(chars[index.Int64()])
		} else {
			result.WriteRune(runes[index.Int64()])
		}
	}
	return result.String(), nil
}

// PwGenNum generates a random string of the given length out of numeric characters
func PwGenNum(length int) (string, error) {
	return NewPwGen(length, common.DIGITS)
}

// PwGenAlpha generates a random string of the given length out of alphabetic characters
func PwGenAlpha(length int) (string, error) {
	return NewPwGen(length, common.Alpha)
}

// PwGenSymbols generates a random string of the given length out of symbols
func PwGenSymbols(length int) (string, error) {
	return NewPwGen(length, common.Symbols)
}

// PwGenAlphaNum generates a random string of the given length out of alphanumeric characters
func PwGenAlphaNum(length int) (string, error) {
	return NewPwGen(length, AlphaNum)
}

// PwGenAlphaNumSymbols generates a random string of the given length out of alphanumeric characters and
// symbols
func PwGenAlphaNumSymbols(length int) (string, error) {
	return NewPwGen(length, AlphaNumSymbols)
}

// PasswordStrength represents the strength level of a password
type PasswordStrength int

const (
	StrengthVeryWeak PasswordStrength = iota
	StrengthWeak
	StrengthFair
	StrengthStrong
	StrengthVeryStrong
)

// String returns the string representation of password strength
func (ps PasswordStrength) String() string {
	switch ps {
	case StrengthVeryWeak:
		return "Very Weak"
	case StrengthWeak:
		return "Weak"
	case StrengthFair:
		return "Fair"
	case StrengthStrong:
		return "Strong"
	case StrengthVeryStrong:
		return "Very Strong"
	default:
		return "Unknown"
	}
}

// CheckPasswordStrength analyzes password strength based on length and character variety
func CheckPasswordStrength(password string) PasswordStrength {
	var hasLetter, hasUpper, hasDigit, hasSpecial bool
	length := 0
	for _, ch := range password {
		length++
		switch {
		case unicode.IsUpper(ch) || unicode.IsTitle(ch):
			hasUpper = true
		case unicode.IsLetter(ch):
			hasLetter = true
		case unicode.IsDigit(ch):
			hasDigit = true
		default:
			hasSpecial = true
		}
	}

	charTypes := 0
	for _, present := range [...]bool{hasLetter, hasUpper, hasDigit, hasSpecial} {
		if present {
			charTypes++
		}
	}

	switch {
	case length < 6:
		return StrengthVeryWeak
	case length < 8:
		if charTypes >= 3 {
			return StrengthWeak
		}
		return StrengthVeryWeak
	}

	// 从 8 位起，每多 4 位或多一种超过两类的字符，强度提升一级。
	strength := StrengthVeryWeak
	if length >= 12 {
		strength++
	}
	if length >= 16 {
		strength++
	}
	if charTypes >= 3 {
		strength++
	}
	if charTypes == 4 {
		strength++
	}
	return strength
}

// GenerateSecurePassword generates a cryptographically secure password with specified requirements
func GenerateSecurePassword(length int, requireUpper, requireLower, requireDigit, requireSpecial bool) (string, error) {
	required := make([]string, 0, 4)
	if requireUpper {
		required = append(required, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	}
	if requireLower {
		required = append(required, "abcdefghijklmnopqrstuvwxyz")
	}
	if requireDigit {
		required = append(required, common.DIGITS)
	}
	if requireSpecial {
		required = append(required, "!@#$%^&*()_+-=[]{}|;:,.<>?")
	}
	if len(required) == 0 {
		return PwGenAlphaNum(length)
	}
	if length < len(required) {
		return "", errors.New("length too short for all requirements")
	}

	chars := strings.Join(required, "")
	// 整串重试，保证所有符合约束的密码等概率出现。
retry:
	for {
		password, err := NewPwGen(length, chars)
		if err != nil {
			return "", err
		}

		for _, reqChars := range required {
			if !strings.ContainsAny(password, reqChars) {
				continue retry
			}
		}
		return password, nil
	}
}
