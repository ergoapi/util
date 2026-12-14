// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package cache

import (
	"context"
	"time"

	gocache "github.com/patrickmn/go-cache"
)

type GoCache struct {
	Client  *gocache.Cache
	options *Options
}

func NewGoCache(options ...Option) *GoCache {
	opts := ApplyOptionsWithDefault(&Options{CleanupInterval: time.Minute}, options...)
	return &GoCache{
		Client:  gocache.New(opts.Expiration, opts.CleanupInterval),
		options: opts,
	}
}

func (g *GoCache) Get(ctx context.Context, key string) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	value, found := g.Client.Get(key)
	if !found {
		return nil, ErrNotFound
	}
	return value, nil
}

func (g *GoCache) GetWithTTL(ctx context.Context, key string) (any, time.Duration, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	value, expiry, found := g.Client.GetWithExpiration(key)
	if !found {
		return nil, 0, ErrNotFound
	}
	if expiry.IsZero() {
		return value, NoExpiration, nil
	}
	return value, max(0, time.Until(expiry)), nil
}

func (g *GoCache) Set(ctx context.Context, key string, value any, options ...Option) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	expiration := g.options.expiration(options)
	if expiration == 0 {
		expiration = gocache.NoExpiration
	}
	g.Client.Set(key, value, expiration)
	return nil
}

func (g *GoCache) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	g.Client.Delete(key)
	return nil
}

func (g *GoCache) Flush(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	g.Client.Flush()
	return nil
}

func (g *GoCache) Ping(ctx context.Context) error {
	return ctx.Err()
}
