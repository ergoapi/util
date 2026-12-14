// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package main

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"github.com/ergoapi/util/cache"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	backend := cache.NewRedigo(
		cache.WithRedisHost(os.Getenv("REDIS_ADDR")),
		cache.WithRedisPassword(os.Getenv("REDIS_PASSWORD")),
	)
	defer backend.Client.Close()
	names := cache.New[string](backend, "example:names:")
	name, err := names.Get(ctx, "42")
	if errors.Is(err, cache.ErrNotFound) {
		log.Println("cache miss")
		return
	}
	if err != nil {
		panic(err)
	}
	log.Println(name)
}
