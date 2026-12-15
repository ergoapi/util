// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

// Package exerror provides utilities.
package exerror

import "fmt"

type ErgoError struct {
	Message string
}

func (ee *ErgoError) Error() string {
	return ee.Message
}

func (ee *ErgoError) String() string {
	return ee.Message
}

func Bomb(format string, args ...any) {
	panic(ErgoError{Message: fmt.Sprintf(format, args...)})
}

// Deprecated: 请显式检查错误或空字符串，需要触发 ErgoError 时使用 Bomb。
func Dangerous(v any) {
	if v == nil {
		return
	}

	switch t := v.(type) {
	case string:
		if t != "" {
			panic(ErgoError{Message: t})
		}
	case error:
		panic(ErgoError{Message: t.Error()})
	}
}

// Deprecated: 请显式判断 v != nil，需要触发 ErgoError 时使用 Bomb("%s", value)。
func Boka(value string, v any) {
	if v == nil {
		return
	}
	Bomb("%s", value)
}

// Deprecated: 请直接处理或返回错误。此函数在 err 非空时调用 panic(err)。
func CheckAndExit(err error) {
	if err != nil {
		panic(err)
	}
}
