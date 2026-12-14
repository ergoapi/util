// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package main

import (
	"context"
	"log"
	"time"

	"github.com/ergoapi/util/cache"
)

type User struct {
	ID   int64
	Name string
}

func main() {
	ctx := context.Background()
	backend := cache.NewGoCache(cache.WithExpiration(5 * time.Minute))
	users := cache.New[User](backend, "example:users:")
	load := func(context.Context) (User, error) {
		log.Println("loading user")
		return User{ID: 42, Name: "Alice"}, nil
	}
	for range 2 {
		user, err := users.GetOrLoad(ctx, "42", load)
		if err != nil {
			log.Fatal(err)
		}
		log.Println(user.Name)
	}
}
