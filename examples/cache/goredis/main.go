// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/ergoapi/util/cache"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	backend := cache.NewGoRedis(
		cache.WithRedisHost(os.Getenv("REDIS_ADDR")),
		cache.WithRedisPassword(os.Getenv("REDIS_PASSWORD")),
		cache.WithExpiration(time.Minute),
	)
	defer backend.Client.Close()
	names := cache.New[string](backend, "example:names:")
	if err := names.Set(ctx, "42", "Alice"); err != nil {
		panic(err)
	}
	name, ttl, err := names.GetWithTTL(ctx, "42")
	if err != nil {
		panic(err)
	}
	log.Println(name, ttl)
	if err := names.Delete(ctx, "42"); err != nil {
		panic(err)
	}
}
