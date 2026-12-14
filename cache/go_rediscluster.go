// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package cache

import (
	"context"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type GoRedisCluster struct {
	Client  *goredis.ClusterClient
	options *Options
}

func NewGoRedisCluster(options ...Option) *GoRedisCluster {
	opts := ApplyOptions(options...)
	endpoints := opts.Endpoints
	if len(endpoints) == 0 {
		endpoints = strings.Split(opts.RedisHost, ",")
	}
	var addresses []string
	for _, endpoint := range endpoints {
		if addr := strings.TrimSpace(endpoint); addr != "" {
			addresses = append(addresses, addr)
		}
	}
	if len(addresses) == 0 {
		addresses = []string{"127.0.0.1:6379"}
	}
	client := goredis.NewClusterClient(&goredis.ClusterOptions{
		Addrs:                 addresses,
		Username:              opts.RedisUser,
		Password:              opts.RedisPassword,
		MaxIdleConns:          opts.RedisMaxidle,
		MaxActiveConns:        opts.RedisMaxactive,
		ConnMaxIdleTime:       opts.RedisIdleTimeout,
		ContextTimeoutEnabled: true,
	})
	return &GoRedisCluster{
		Client:  client,
		options: opts,
	}
}

func (g *GoRedisCluster) Get(ctx context.Context, key string) (any, error) {
	return redisGet(ctx, g.Client, key)
}

// GetWithTTL returns data stored from a given key and its corresponding TTL
func (g *GoRedisCluster) GetWithTTL(ctx context.Context, key string) (any, time.Duration, error) {
	return redisGetWithTTL(ctx, g.Client, key)
}

// Set defines data in Redis for given key identifier
func (g *GoRedisCluster) Set(ctx context.Context, key string, value any, options ...Option) error {
	return redisSet(ctx, g.Client, key, value, g.options.expiration(options))
}

// Delete removes data from Redis for given key identifier
func (g *GoRedisCluster) Delete(ctx context.Context, key string) error {
	_, err := g.Client.Del(ctx, key).Result()
	return err
}

// Flush resets all data in the store
func (g *GoRedisCluster) Flush(ctx context.Context) error {
	return g.Client.FlushAll(ctx).Err()
}

func (g *GoRedisCluster) Ping(ctx context.Context) error {
	return g.Client.Ping(ctx).Err()
}
