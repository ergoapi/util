// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package cache

// Deprecated: 请使用 NewGoCache 并保存返回的实例。
func InitGoCache(options ...Option) {
	Instance = NewGoCache(options...)
}

// Deprecated: 请使用 NewGoRedis 并保存返回的实例。
func InitGoRedis(options ...Option) {
	Instance = NewGoRedis(options...)
}

// Deprecated: 请使用 NewGoRedisCluster 并保存返回的实例。
func InitGoRedisCluster(options ...Option) {
	Instance = NewGoRedisCluster(options...)
}

// Deprecated: 请使用 NewRedigo 并保存返回的实例。
func InitRedigo(options ...Option) {
	Instance = NewRedigo(options...)
}
