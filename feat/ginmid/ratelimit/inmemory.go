// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package ratelimit

import (
	"context"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type user struct {
	reset  time.Time
	tokens uint
}

type inMemoryStoreType struct {
	rate   time.Duration
	limit  uint
	data   sync.Map
	skip   func(ctx *gin.Context) bool
	cancel context.CancelFunc
}

func (s *inMemoryStoreType) Limit(key string, c *gin.Context) Info {
	skip := s.skip != nil && s.skip(c)
	for {
		previous, exists := s.data.Load(key)
		now := time.Now()
		state, _ := previous.(user)
		if !now.Before(state.reset) {
			state = user{reset: now.Add(s.rate), tokens: s.limit}
		}
		if skip || state.tokens == 0 {
			return Info{
				Limit:         s.limit,
				RateLimited:   !skip,
				ResetTime:     state.reset,
				RemainingHits: state.tokens,
			}
		}

		state.tokens--
		state.reset = now.Add(s.rate)
		if exists {
			if !s.data.CompareAndSwap(key, previous, state) {
				continue
			}
		} else if _, loaded := s.data.LoadOrStore(key, state); loaded {
			continue
		}
		return Info{
			Limit:         s.limit,
			ResetTime:     state.reset,
			RemainingHits: state.tokens,
		}
	}
}

// Close stops the background cleanup goroutine.
func (s *inMemoryStoreType) Close() {
	if s.cancel != nil {
		s.cancel()
	}
}

type InMemoryOptions struct {
	// the user can make Limit amount of requests every Rate
	Rate time.Duration
	// the amount of requests that can be made every Rate
	Limit uint
	// a function that returns true if the request should not count toward the rate limit
	Skip func(*gin.Context) bool
}

// InMemoryStore creates a new in-memory rate limit store.
// Call Close() on the returned store when done to stop the background cleanup goroutine.
func InMemoryStore(options *InMemoryOptions) *inMemoryStoreType {
	ctx, cancel := context.WithCancel(context.Background())
	store := &inMemoryStoreType{
		rate:   options.Rate,
		limit:  options.Limit,
		skip:   options.Skip,
		cancel: cancel,
	}
	go clearInBackground(ctx, &store.data)
	return store
}

func clearInBackground(ctx context.Context, data *sync.Map) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			data.Range(func(key, value any) bool {
				if !now.Before(value.(user).reset) {
					data.CompareAndDelete(key, value)
				}
				return true
			})
		}
	}
}
