//  Copyright (c) 2021. The EFF Team Authors.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  See the License for the specific language governing permissions and
//  limitations under the License.

package exstr

import "slices"

func unique[T comparable](lists ...[]T) []T {
	size := 0
	for _, list := range lists {
		size += len(list)
	}
	result := make([]T, 0, size)
	seen := make(map[T]struct{})
	for _, list := range lists {
		for _, item := range list {
			if _, found := seen[item]; !found {
				seen[item] = struct{}{}
				result = append(result, item)
			}
		}
	}
	return result
}

// DuplicateInt64ElementInt64 数组去重
func DuplicateInt64ElementInt64(addrs []int64) []int64 {
	return unique(addrs)
}

// DuplicateIntElementInt 数组去重
func DuplicateIntElementInt(addrs []int) []int {
	return unique(addrs)
}

// DuplicateStrElement 字符串去重
func DuplicateStrElement(addrs []string) []string {
	return unique(addrs)
}

// Deprecated: 请使用 slices.Contains。
func StringArrayContains(arr []string, str string) bool {
	return slices.Contains(arr, str)
}

// Deprecated: 请使用 slices.Contains。
func Int64ArrayContains(addrs []int64, i int64) bool {
	return slices.Contains(addrs, i)
}

// Deprecated: 请使用 slices.Contains。
func IntArrayContains(addrs []int, i int) bool {
	return slices.Contains(addrs, i)
}
