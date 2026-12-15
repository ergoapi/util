//  Copyright (c) 2020. The EFF Team Authors.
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

package ptr

// Deprecated: Go 1.26 起请使用 new(p)。
func IntPtr(p int) *int { return &p }

// Deprecated: Go 1.26 起请使用 new(int32(p))。
func Int32Ptr(p int32) *int32 { return &p }

// Deprecated: Go 1.26 起请使用 new(int64(p))。
func Int64Ptr(p int64) *int64 { return &p }

// Deprecated: Go 1.26 起请使用 new(p)。
func StringPtr(p string) *string { return &p }

// ReverseStringPtr returns a string from a string pointer
func ReverseStringPtr(val *string) string {
	if val == nil {
		return ""
	}
	return *val
}

// Deprecated: Go 1.26 起请使用 new(p)。
func BoolPtr(p bool) *bool { return &p }

// ReverseBoolPtr returns a bool from a bool pointer
func ReverseBoolPtr(val *bool) bool {
	if val == nil {
		return false
	}

	return *val
}

func ArrayPtr2Ptr(ptrs []*string) []string {
	if len(ptrs) == 0 {
		return nil
	}
	values := make([]string, len(ptrs))
	for index, ptr := range ptrs {
		values[index] = ReverseStringPtr(ptr)
	}
	return values
}

func Array2Ptr(s []string) []*string {
	if len(s) == 0 {
		return nil
	}
	ptrs := make([]*string, len(s))
	for index, value := range s {
		ptrs[index] = new(value)
	}
	return ptrs
}

// To returns a pointer to a shallow copy of v.
//
// Deprecated: Go 1.26 起请使用 new(v)，需要指定类型时使用 new(T(v))。
func To[T any](v T) *T {
	return &v
}
