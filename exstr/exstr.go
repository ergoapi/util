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

package exstr

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

// Str2Int string to int
func Str2Int(s string) int {
	si, _ := strconv.Atoi(s)
	return si
}

// Str2Int32 string to int32
func Str2Int32(s string) int32 {
	si32, _ := strconv.ParseInt(s, 10, 32)
	return int32(si32)
}

// Str2Int64 string to int64
func Str2Int64(s string) int64 {
	si64, _ := strconv.ParseInt(s, 10, 64)
	return si64
}

// Str2UInt64 string to uint64
func Str2UInt64(s string) uint64 {
	si64, _ := strconv.ParseUint(s, 10, 64)
	return si64
}

// Str2Float64 string to float64
func Str2Float64(s string) float64 {
	sf, _ := strconv.ParseFloat(s, 64)
	return sf
}

// Deprecated: 请使用 []byte(s)。
func Str2Byte(s string) []byte {
	return []byte(s)
}

// Deprecated: 请使用 strconv.FormatInt(i, 10)。
func Int642Str(i int64) string {
	return strconv.FormatInt(i, 10)
}

// Deprecated: 请使用 strconv.FormatUint(i, 10)。
func UInt642Str(i uint64) string {
	return strconv.FormatUint(i, 10)
}

// Deprecated: 请使用 strconv.Itoa(i)。
func Int2Str(i int) string {
	return strconv.Itoa(i)
}

// Str2Bytes 返回与字符串共享内存的只读视图。需要写入时使用 Str2Byte。
func Str2Bytes(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// Bytes2Str 与原切片共享内存，字符串使用期间不能修改原切片。
//
// Deprecated: 需要共享内存时请使用 UnsafeString(b)，否则使用 string(b)。
func Bytes2Str(b []byte) string {
	return UnsafeString(b)
}

func IsEmptyLine(str string) bool {
	return strings.Trim(str, " \t\r\n\f") == ""
}

func TrimWS(str string) string {
	return strings.Trim(str, "\n\t")
}

func TrimSpaceWS(str string) string {
	return strings.TrimRight(str, " \n\t")
}

func RemoveSliceEmpty(list []string) (fList []string) {
	for i := range list {
		if strings.TrimSpace(list[i]) != "" {
			fList = append(fList, list[i])
		}
	}
	return
}

func SplitRemoveEmpty(s, sep string) []string {
	data := strings.Split(s, sep)
	return RemoveSliceEmpty(data)
}

func Merge(haystack []string, haystack2 []string) []string {
	return unique(haystack, haystack2)
}

func Int64Float64(i int64) (string, float64) {
	t := "MB"
	k := math.Round(float64(i)/1024.0/1024.0*100) / 100
	if k >= 1024.0 {
		t = "GB"
		k = math.Round(k/1024.0*100) / 100
	}
	if k >= 1024.0 {
		t = "TB"
		k = math.Round(k/1024.0*100) / 100
	}
	return t, k
}

// Deprecated: 请使用 slices.Equal。
func StringsEqual(left, right []string) bool {
	return slices.Equal(left, right)
}
