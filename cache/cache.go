// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

// Package cache provides a unified caching interface with multiple backend support.
package cache

import (
	"context"
	"time"
)

type Cache interface {
	Get(ctx context.Context, key string) (any, error)
	GetWithTTL(ctx context.Context, key string) (any, time.Duration, error)
	Set(ctx context.Context, key string, value any, options ...Option) error
	Delete(ctx context.Context, key string) error
	Flush(ctx context.Context) error
	Ping(ctx context.Context) error
}

// Deprecated: 请显式传递 Cache 实例。需要类型约束和键前缀时可用 New[T](backend, prefix)。
var Instance Cache

// Deprecated: 请使用后端实例的 Get 方法。
func Get(ctx context.Context, key string) (any, error) {
	return Instance.Get(ctx, key)
}

// Deprecated: 请使用后端实例的 GetWithTTL 方法。
func GetWithTTL(ctx context.Context, key string) (any, time.Duration, error) {
	return Instance.GetWithTTL(ctx, key)
}

// Deprecated: 请使用后端实例的 Set 方法。
func Set(ctx context.Context, key string, value any, options ...Option) error {
	return Instance.Set(ctx, key, value, options...)
}

// Deprecated: 请使用后端实例的 Delete 方法。
func Delete(ctx context.Context, key string) error {
	return Instance.Delete(ctx, key)
}

// Deprecated: 请使用后端实例的 Flush 方法。该操作不受键前缀限制。
func Flush(ctx context.Context) error {
	return Instance.Flush(ctx)
}

// Deprecated: 请使用后端实例的 Ping 方法。
func Ping(ctx context.Context) error {
	return Instance.Ping(ctx)
}
