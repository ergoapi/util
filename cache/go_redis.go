// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type GoRedis struct {
	Client  *goredis.Client
	options *Options
}

func NewGoRedis(options ...Option) *GoRedis {
	opts := ApplyOptions(options...)
	if len(opts.RedisHost) == 0 {
		opts.RedisHost = "127.0.0.1:6379"
	}
	client := goredis.NewClient(&goredis.Options{
		Addr:                  opts.RedisHost,
		DB:                    opts.RedisDB,
		Username:              opts.RedisUser,
		Password:              opts.RedisPassword,
		MaxIdleConns:          opts.RedisMaxidle,
		MaxActiveConns:        opts.RedisMaxactive,
		ConnMaxIdleTime:       opts.RedisIdleTimeout,
		ContextTimeoutEnabled: true,
	})
	return &GoRedis{
		Client:  client,
		options: opts,
	}
}

func (g *GoRedis) Get(ctx context.Context, key string) (any, error) {
	return redisGet(ctx, g.Client, key)
}

func redisGet(ctx context.Context, client goredis.Cmdable, key string) (any, error) {
	object, err := client.Get(ctx, key).Result()
	if err == goredis.Nil {
		return nil, ErrNotFound
	}
	return object, err
}

const getWithTTLScript = `
local value = redis.call("GET", KEYS[1])
if not value then return false end
return {value, redis.call("PTTL", KEYS[1])}
`

func (g *GoRedis) GetWithTTL(ctx context.Context, key string) (any, time.Duration, error) {
	return redisGetWithTTL(ctx, g.Client, key)
}

func redisGetWithTTL(ctx context.Context, client goredis.Cmdable, key string) (any, time.Duration, error) {
	reply, err := client.Eval(ctx, getWithTTLScript, []string{key}).Slice()
	if err == goredis.Nil {
		return nil, 0, ErrNotFound
	}
	if err != nil {
		return nil, 0, err
	}
	return parseRedisTTL(reply)
}

func parseRedisTTL(reply []any) (any, time.Duration, error) {
	if len(reply) != 2 {
		return nil, 0, errors.New("cache: invalid GET/PTTL response")
	}
	millis, ok := reply[1].(int64)
	if !ok {
		return nil, 0, errors.New("cache: invalid PTTL value")
	}
	switch millis {
	case -2:
		return nil, 0, ErrNotFound
	case -1:
		return reply[0], NoExpiration, nil
	default:
		return reply[0], time.Duration(millis) * time.Millisecond, nil
	}
}

func (g *GoRedis) Set(ctx context.Context, key string, value any, options ...Option) error {
	return redisSet(ctx, g.Client, key, value, g.options.expiration(options))
}

func redisSet(ctx context.Context, client goredis.Cmdable, key string, value any, expiration time.Duration) error {
	if data, ok := value.(json.RawMessage); ok {
		value = []byte(data)
	}
	return client.Set(ctx, key, value, expiration).Err()
}

// Delete removes data from Redis for given key identifier
func (g *GoRedis) Delete(ctx context.Context, key string) error {
	_, err := g.Client.Del(ctx, key).Result()
	return err
}

// Flush 清空当前 Redis 数据库，包括其他前缀的键。
func (g *GoRedis) Flush(ctx context.Context) error {
	return g.Client.FlushDB(ctx).Err()
}

func (g *GoRedis) Ping(ctx context.Context) error {
	return g.Client.Ping(ctx).Err()
}
