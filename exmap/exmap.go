// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package exmap

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Struct2Map 按 Go 字段名浅拷贝结构体的导出字段，保留字段类型。
// 支持结构体和一级结构体指针，其他输入返回 nil。
func Struct2Map(obj any) map[string]any {
	value := reflect.Indirect(reflect.ValueOf(obj))
	if value.Kind() != reflect.Struct {
		return nil
	}

	typ := value.Type()
	data := make(map[string]any, typ.NumField())
	for index := range typ.NumField() {
		field := typ.Field(index)
		if field.IsExported() {
			data[field.Name] = value.Field(index).Interface()
		}
	}
	return data
}

// Struct2Json2Map 按 JSON 编解码规则转换字段，遵循 json 标签。
// 数字解码为 float64，大整数可能丢失精度。需要保留 Go 字段类型时可用 Struct2Map。
func Struct2Json2Map(obj any) (result map[string]any, err error) {
	jsonBytes, err := json.Marshal(obj)
	if err != nil {
		return
	}
	err = json.Unmarshal(jsonBytes, &result)
	return
}

// Slice 将环境变量按完整的 key=value 字符串排序，空输入返回 nil。
func Slice(env map[string]string) []string {
	if len(env) == 0 {
		return nil
	}
	pairs := make([]string, 0, len(env))
	for key, value := range env {
		pairs = append(pairs, key+"="+value)
	}
	slices.Sort(pairs)
	return pairs
}

// Slice2String 将各元素转为带双引号的 Go 字符串字面量，再用逗号连接。
func Slice2String(data []string) string {
	size := 0
	for _, value := range data {
		size += len(value) + 3
	}
	result := make([]byte, 0, size)
	for index, value := range data {
		if index > 0 {
			result = append(result, ',')
		}
		result = strconv.AppendQuote(result, value)
	}
	return string(result)
}

// MapString2String 按键排序后，用逗号连接各个 key=value。
func MapString2String(labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	size := 0
	for key, value := range labels {
		keys = append(keys, key)
		size += len(key) + len(value) + 2
	}
	slices.Sort(keys)

	var result strings.Builder
	result.Grow(size)
	for index, key := range keys {
		if index > 0 {
			result.WriteByte(',')
		}
		result.WriteString(key)
		result.WriteByte('=')
		result.WriteString(labels[key])
	}
	return result.String()
}

// MergeLabels 将 updates 原地合并到 old，同名键以 updates 为准。
// old 为 nil 时返回 updates 的副本。
func MergeLabels(old map[string]string, updates map[string]string) map[string]string {
	if old == nil {
		return maps.Clone(updates)
	}
	maps.Copy(old, updates)
	return old
}

// CloneAndAddLabel 在副本中添加或覆盖标签，键为空时直接返回原 map。
func CloneAndAddLabel(labels map[string]string, labelKey, labelValue string) map[string]string {
	if labelKey == "" {
		return labels
	}
	return AddLabel(maps.Clone(labels), labelKey, labelValue)
}

// CloneAndRemoveLabel 在副本中删除标签，键为空时直接返回原 map。
func CloneAndRemoveLabel(labels map[string]string, labelKey string) map[string]string {
	if labelKey == "" {
		return labels
	}
	newLabels := make(map[string]string, len(labels))
	maps.Copy(newLabels, labels)
	delete(newLabels, labelKey)
	return newLabels
}

// AddLabel 原地添加或覆盖标签，键为空时直接返回原 map。
func AddLabel(labels map[string]string, labelKey, labelValue string) map[string]string {
	if labelKey == "" {
		return labels
	}
	if labels == nil {
		labels = make(map[string]string)
	}
	labels[labelKey] = labelValue
	return labels
}

// CheckLabel 判断标签是否存在，空键始终视为存在。
func CheckLabel(labels map[string]string, labelKey string) bool {
	if labelKey == "" {
		return true
	}
	_, ok := labels[labelKey]
	return ok
}

// GetLabelValue 返回标签值，键为空或不存在时返回空字符串。
func GetLabelValue(labels map[string]string, labelKey string) string {
	if labelKey == "" {
		return ""
	}
	return labels[labelKey]
}

// CopyMap 返回 map 的浅拷贝，输入为 nil 时返回 nil。
//
// Deprecated: 请使用 maps.Clone。
func CopyMap(m map[string]string) map[string]string {
	return maps.Clone(m)
}

// MergeMaps 返回合并后的新 map，同名键以 b 为准。
// 仅当同名值均为 map[string]any 时递归合并，其他引用类型的值仍与输入共享。
func MergeMaps(a, b map[string]any) map[string]any {
	out := make(map[string]any, len(a))
	maps.Copy(out, a)
	for key, value := range b {
		if update, ok := value.(map[string]any); ok {
			if original, ok := a[key].(map[string]any); ok {
				value = MergeMaps(original, update)
			}
		}
		out[key] = value
	}
	return out
}
