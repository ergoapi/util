// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package cache

import (
	"context"
	"encoding/json"
	"time"

	redigo "github.com/gomodule/redigo/redis"
)

type Redigo struct {
	Client  *redigo.Pool
	options *Options
}

func NewRedigo(options ...Option) *Redigo {
	opts := ApplyOptionsWithDefault(&Options{
		RedisMaxidle:     30,
		RedisMaxactive:   30,
		RedisIdleTimeout: 200 * time.Second,
	}, options...)
	if len(opts.RedisHost) == 0 {
		opts.RedisHost = "127.0.0.1:6379"
	}
	client := &redigo.Pool{
		MaxIdle:     opts.RedisMaxidle,
		MaxActive:   opts.RedisMaxactive,
		IdleTimeout: opts.RedisIdleTimeout,
		DialContext: func(ctx context.Context) (redigo.Conn, error) {
			return redigo.DialContext(ctx, "tcp", opts.RedisHost,
				redigo.DialDatabase(opts.RedisDB),
				redigo.DialUsername(opts.RedisUser),
				redigo.DialPassword(opts.RedisPassword),
				redigo.DialReadTimeout(3*time.Second),
				redigo.DialWriteTimeout(3*time.Second))
		},
		TestOnBorrowContext: func(ctx context.Context, conn redigo.Conn, lastUsed time.Time) error {
			if time.Since(lastUsed) < time.Minute {
				return nil
			}
			_, err := redigo.DoContext(conn, ctx, "PING")
			return err
		},
	}
	return &Redigo{
		Client:  client,
		options: opts,
	}
}

func (g *Redigo) do(ctx context.Context, command string, args ...any) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	conn, err := g.Client.GetContext(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	return redigo.DoContext(conn, ctx, command, args...)
}

func (g *Redigo) Get(ctx context.Context, key string) (any, error) {
	reply, err := redigo.Bytes(g.do(ctx, "GET", key))
	if err == redigo.ErrNil {
		return nil, ErrNotFound
	}
	return reply, err
}

// GetWithTTL returns data stored from a given key and its corresponding TTL
func (g *Redigo) GetWithTTL(ctx context.Context, key string) (any, time.Duration, error) {
	reply, err := redigo.Values(g.do(ctx, "EVAL", getWithTTLScript, 1, key))
	if err == redigo.ErrNil {
		return nil, 0, ErrNotFound
	}
	if err != nil {
		return nil, 0, err
	}
	return parseRedisTTL(reply)
}

// Set defines data in Redis for given key identifier
func (g *Redigo) Set(ctx context.Context, key string, value any, options ...Option) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if expiration := g.options.expiration(options); expiration > 0 {
		_, err = g.do(ctx, "SET", key, data, "PX", max(1, expiration.Milliseconds()))
	} else {
		_, err = g.do(ctx, "SET", key, data)
	}
	return err
}

// Delete removes data from Redis for given key identifier
func (g *Redigo) Delete(ctx context.Context, key string) error {
	_, err := g.do(ctx, "DEL", key)
	return err
}

// Flush 清空当前 Redis 数据库，包括其他前缀的键。
func (g *Redigo) Flush(ctx context.Context) error {
	_, err := g.do(ctx, "FLUSHDB")
	return err
}

func (g *Redigo) Ping(ctx context.Context) error {
	_, err := g.do(ctx, "PING")
	return err
}

// Exists checks if a key exists in the store
func (g *Redigo) Exists(key string) bool {
	conn := g.Client.Get()
	defer conn.Close()
	exists, err := redigo.Bool(conn.Do("EXISTS", key))
	if err != nil {
		return false
	}
	return exists
}

func (g *Redigo) ReSet(key string, data any, options ...Option) error {
	return g.Set(context.Background(), key, data, options...)
}

func (g *Redigo) LikeDelete(key string) error {
	conn := g.Client.Get()
	defer conn.Close()
	keys, err := redigo.Strings(conn.Do("KEYS", "*"+key+"*"))
	if err != nil {
		return err
	}
	for _, key := range keys {
		g.Delete(context.Background(), key)
	}
	return nil
}

func (g *Redigo) RPushQueueEnd(queue string, payload any) error {
	conn := g.Client.Get()
	defer conn.Close()
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = conn.Do("RPUSH", queue, data)
	return err
}

func (g *Redigo) LPushQueueHeader(queue string, payload any) error {
	conn := g.Client.Get()
	defer conn.Close()
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = conn.Do("LPUSH", queue, data)
	return err
}

// QueueReadHeader read list header
func (g *Redigo) QueueReadHeader(queue string) any {
	conn := g.Client.Get()
	defer conn.Close()
	reply, err := conn.Do("LPOP", queue) // 头部
	if err != nil {
		return nil
	}
	return reply
}

// QueueReadEnd read list end
func (g *Redigo) QueueReadEnd(queue string) any {
	conn := g.Client.Get()
	defer conn.Close()
	reply, err := conn.Do("RPOP", queue) // 尾部
	if err != nil {
		return nil
	}
	return reply
}

func RedigoParse(replay any, t string) (any, error) {
	switch t {
	case "string":
		return redigo.String(replay, nil)
	case "int":
		return redigo.Int(replay, nil)
	case "int64":
		return redigo.Int64(replay, nil)
	case "byte":
		return redigo.Bytes(replay, nil)
	case "bool":
		return redigo.Bool(replay, nil)
	}
	return replay, nil
}
