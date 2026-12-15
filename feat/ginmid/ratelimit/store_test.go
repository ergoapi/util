package ratelimit

import (
	"crypto/rand"
	"errors"
	"net/http/httptest"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func requestContext() *gin.Context {
	return &gin.Context{Request: httptest.NewRequest("GET", "/", nil)}
}

func TestInMemoryWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const rate = 500 * time.Millisecond
		skipped := requestContext()
		store := InMemoryStore(&InMemoryOptions{
			Limit: 2, Rate: rate,
			Skip: func(ctx *gin.Context) bool { return ctx == skipped },
		})
		defer store.Close()

		first := store.Limit("key", nil)
		if first.RateLimited || first.RemainingHits != 1 || !first.ResetTime.Equal(time.Now().Add(rate)) {
			t.Fatalf("first request = %+v", first)
		}
		time.Sleep(rate / 2)
		if got := store.Limit("key", skipped); got != first {
			t.Fatalf("skipped request changed window = %+v", got)
		}
		second := store.Limit("key", nil)
		if second.RateLimited || second.RemainingHits != 0 || !second.ResetTime.Equal(time.Now().Add(rate)) {
			t.Fatalf("second request = %+v", second)
		}
		time.Sleep(rate / 2)
		if got := store.Limit("key", nil); !got.RateLimited || !got.ResetTime.Equal(second.ResetTime) {
			t.Fatalf("at original deadline = %+v", got)
		}
		if got := store.Limit("key", skipped); got != second {
			t.Fatalf("skipped while exhausted = %+v", got)
		}
		time.Sleep(rate / 2)
		if got := store.Limit("key", nil); got.RateLimited || got.RemainingHits != 1 {
			t.Fatalf("at extended deadline = %+v", got)
		}
	})
}

func TestInMemoryCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := InMemoryStore(&InMemoryOptions{Limit: 1, Rate: 10 * time.Second})
		defer store.Close()
		store.Limit("expired", nil)
		store.Limit("active", nil)
		time.Sleep(55 * time.Second)
		store.Limit("active", nil)
		time.Sleep(6 * time.Second)
		synctest.Wait()
		if _, exists := store.data.Load("expired"); exists {
			t.Fatal("expired key retained")
		}
		if !store.Limit("active", nil).RateLimited {
			t.Fatal("cleanup removed a refreshed window")
		}
	})
}

func checkConcurrentLimit(t *testing.T, store Store, key string, limit uint) {
	t.Helper()
	const requests = 64
	start := make(chan struct{})
	results := make(chan Info, requests)
	for range requests {
		go func() {
			ctx := requestContext()
			<-start
			results <- store.Limit(key, ctx)
		}()
	}
	close(start)
	var allowed uint
	seen := make(map[uint]bool)
	for range requests {
		result := <-results
		if !result.RateLimited {
			allowed++
			seen[result.RemainingHits] = true
		}
	}
	if allowed != limit || len(seen) != int(limit) {
		t.Fatalf("allowed %d, distinct remaining counts %v, want %d", allowed, seen, limit)
	}
}

func TestInMemoryConcurrentLimit(t *testing.T) {
	store := InMemoryStore(&InMemoryOptions{Limit: 8, Rate: time.Minute})
	defer store.Close()
	checkConcurrentLimit(t, store, "key", 8)
}

func TestRedisErrorHandling(t *testing.T) {
	client := redis.NewClient(&redis.Options{})
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	options := &RedisOptions{RedisClient: client, Limit: 2, Rate: time.Second}
	if got := RedisStore(options).Limit("key", requestContext()); got.RateLimited || got.RemainingHits != 1 {
		t.Fatalf("expected fail-open, got %+v", got)
	}
	options.PanicOnErr = true
	skipped := requestContext()
	options.Skip = func(ctx *gin.Context) bool { return ctx == skipped }
	store := RedisStore(options)
	if got := store.Limit("key", skipped); got.RateLimited || got.RemainingHits != 2 {
		t.Fatalf("skipped request = %+v", got)
	}
	defer func() {
		err, _ := recover().(error)
		if !errors.Is(err, redis.ErrClosed) {
			t.Errorf("PanicOnErr recovered %v, want redis.ErrClosed", err)
		}
	}()
	store.Limit("key", requestContext())
}

func TestRedisIntegration(t *testing.T) {
	addr := os.Getenv("RATELIMIT_REDIS_ADDR")
	if addr == "" {
		t.Skip("set RATELIMIT_REDIS_ADDR to a temporary Redis host:port")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	defer client.Close()
	ctx := t.Context()
	key := "ratelimit:test:" + rand.Text() + ":"
	defer client.Del(ctx, key+"ts", key+"hits")
	now, err := client.Time(ctx).Result()
	require.NoError(t, err)
	skipped := requestContext()
	options := &RedisOptions{
		RedisClient: client, Limit: 1, Rate: time.Minute,
		Skip: func(ctx *gin.Context) bool { return ctx == skipped },
	}
	legacy := now.Add(-10 * time.Second).Unix()
	require.NoError(t, client.MSet(ctx, key+"ts", legacy, key+"hits", 1).Err())
	store := RedisStore(options)
	deadline := time.Unix(legacy, 0).Add(options.Rate)
	if got := store.Limit(key, skipped); got.RateLimited || got.RemainingHits != 0 || !got.ResetTime.Equal(deadline) {
		t.Fatalf("skipped legacy request = %+v", got)
	}
	if got := store.Limit(key, requestContext()); !got.RateLimited || !got.ResetTime.Equal(deadline) {
		t.Fatalf("legacy window = %+v", got)
	}

	options.Limit = 2
	if got := RedisStore(options).Limit(key, requestContext()); got.RateLimited || got.RemainingHits != 0 || !got.ResetTime.After(deadline) {
		t.Fatalf("expected a counted request to extend the legacy window, got %+v", got)
	}
	require.NoError(t, client.Set(ctx, key+"ts", legacy, time.Minute).Err())
	options.Rate, options.Limit = 500*time.Millisecond, 1
	store = RedisStore(options)
	first := store.Limit(key, requestContext())
	if first.RateLimited || first.RemainingHits != 0 {
		t.Fatalf("expired legacy window = %+v", first)
	}
	if got := store.Limit(key, requestContext()); !got.RateLimited || !got.ResetTime.Equal(first.ResetTime) {
		t.Fatalf("subsecond window = %+v", got)
	}
	for _, suffix := range []string{"ts", "hits"} {
		ttl, err := client.PTTL(ctx, key+suffix).Result()
		if err != nil || ttl <= 0 || ttl > options.Rate {
			t.Fatalf("%s TTL = %v, err = %v", suffix, ttl, err)
		}
	}
	require.NoError(t, client.Del(ctx, key+"ts", key+"hits").Err())
	options.Rate, options.Limit = time.Minute, 8
	checkConcurrentLimit(t, RedisStore(options), key, options.Limit)
}
