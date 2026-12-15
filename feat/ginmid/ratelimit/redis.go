// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package ratelimit

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type redisStoreType struct {
	windowMS   int64
	limit      uint
	client     *redis.Client
	panicOnErr bool
	skip       func(c *gin.Context) bool
}

// 沿用 ts 和 hits 两个键，旧版 ts 为 Unix 秒。只有放行且计数的请求才能续期。
var limitScript = redis.NewScript(`
local clock = redis.call("TIME")
local now = clock[1] * 1000 + math.floor(clock[2] / 1000)
local window = tonumber(ARGV[1])
local limit = tonumber(ARGV[2])
local ts = tonumber(redis.call("GET", KEYS[1])) or now
local hits = tonumber(redis.call("GET", KEYS[2]) or "0")
if not hits or hits < 0 or hits ~= math.floor(hits) then
    return redis.error_reply("invalid rate limit counter")
end
if ts < 100000000000 then
    ts = ts * 1000
end
if ts + window <= now then
    ts = now
    hits = 0
end
if ARGV[3] == "1" then
    return {hits, ts + window, 0}
end
if hits >= limit then
    return {hits, ts + window, 1}
end
hits = hits + 1
if window > 0 then
    redis.call("SET", KEYS[1], now, "PX", window)
    redis.call("SET", KEYS[2], hits, "PX", window)
end
return {hits, now + window, 0}
`)

func (s *redisStoreType) Limit(key string, c *gin.Context) Info {
	skip := s.skip != nil && s.skip(c)
	result, err := limitScript.Run(c.Request.Context(), s.client,
		[]string{key + "ts", key + "hits"}, s.windowMS, s.limit, skip).Int64Slice()
	if err != nil {
		if s.panicOnErr && !skip {
			panic(err)
		}
		remaining := s.limit
		if !skip && remaining > 0 {
			remaining--
		}
		return Info{
			Limit:         s.limit,
			ResetTime:     time.UnixMilli(time.Now().UnixMilli() + s.windowMS),
			RemainingHits: remaining,
		}
	}
	return Info{
		Limit:         s.limit,
		RateLimited:   result[2] == 1,
		ResetTime:     time.UnixMilli(result[1]),
		RemainingHits: s.limit - min(s.limit, uint(result[0])),
	}
}

type RedisOptions struct {
	// the user can make Limit amount of requests every Rate
	Rate time.Duration
	// the amount of requests that can be made every Rate
	Limit       uint
	RedisClient *redis.Client
	// should gin-rate-limit panic when there is an error with redis
	PanicOnErr bool
	// a function that returns true if the request should not count toward the rate limit
	Skip func(*gin.Context) bool
}

func RedisStore(options *RedisOptions) Store {
	windowMS := options.Rate.Milliseconds()
	if options.Rate%time.Millisecond > 0 {
		windowMS++
	}
	return &redisStoreType{
		client:     options.RedisClient,
		windowMS:   windowMS,
		limit:      options.Limit,
		panicOnErr: options.PanicOnErr,
		skip:       options.Skip,
	}
}
