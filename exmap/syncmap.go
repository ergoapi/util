// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package exmap

import "sync"

// SyncMapLen 遍历统计条目数，时间复杂度为 O(n)。并发写入时结果不保证对应同一时刻。
func SyncMapLen(m *sync.Map) int {
	if m == nil {
		return 0
	}
	length := 0
	m.Range(func(key, value any) bool {
		length++
		return true
	})
	return length
}
