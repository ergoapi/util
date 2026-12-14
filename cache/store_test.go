package cache_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ergoapi/util/cache"
	"github.com/stretchr/testify/require"
)

type profile struct {
	Name string
	Tags []string
}

func TestMemoryStore(t *testing.T) {
	checkStore(t, cache.NewGoCache(cache.WithExpiration(time.Minute)))
}

func checkStore(t *testing.T, backend cache.Cache) {
	ctx := t.Context()
	users := cache.New[profile](backend, "users:")
	other := cache.New[profile](backend, "other:")
	_, err := users.Get(ctx, "42")
	require.ErrorIs(t, err, cache.ErrNotFound)

	calls := 0
	load := func(context.Context) (profile, error) {
		calls++
		return profile{Name: "Alice", Tags: []string{"admin"}}, nil
	}
	first, err := users.GetOrLoad(ctx, "42", load)
	require.NoError(t, err)
	first.Tags[0] = "modified"
	second, err := users.GetOrLoad(ctx, "42", load)
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.Equal(t, []string{"admin"}, second.Tags)
	_, err = other.Get(ctx, "42")
	require.ErrorIs(t, err, cache.ErrNotFound)
	value, ttl, err := users.GetWithTTL(ctx, "42")
	require.NoError(t, err)
	require.Equal(t, second, value)
	require.Positive(t, ttl)
	require.LessOrEqual(t, ttl, time.Minute)

	require.NoError(t, users.Set(ctx, "42", value, cache.WithExpiration(cache.NoExpiration)))
	_, ttl, err = users.GetWithTTL(ctx, "42")
	require.NoError(t, err)
	require.Equal(t, cache.NoExpiration, ttl)
	require.NoError(t, users.Delete(ctx, "42"))
	_, _, err = users.GetWithTTL(ctx, "42")
	require.ErrorIs(t, err, cache.ErrNotFound)

	require.NoError(t, users.Set(ctx, "42", value, cache.WithExpiration(250*time.Millisecond)))
	_, ttl, err = users.GetWithTTL(ctx, "42")
	require.NoError(t, err)
	require.Positive(t, ttl)
	require.LessOrEqual(t, ttl, 250*time.Millisecond)
	require.Eventually(t, func() bool {
		_, err := users.Get(ctx, "42")
		return errors.Is(err, cache.ErrNotFound)
	}, 2*time.Second, 20*time.Millisecond)

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	require.ErrorIs(t, users.Set(canceled, "42", value), context.Canceled)
	_, err = users.GetOrLoad(canceled, "42", load)
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, 1, calls)

	failure := errors.New("load failed")
	_, err = users.GetOrLoad(ctx, "42", func(context.Context) (profile, error) {
		return profile{}, failure
	})
	require.ErrorIs(t, err, failure)
	_, err = users.Get(ctx, "42")
	require.ErrorIs(t, err, cache.ErrNotFound)

	require.NoError(t, backend.Set(ctx, "users:42", "bad data"))
	_, err = users.GetOrLoad(ctx, "42", load)
	require.Error(t, err)
	require.Equal(t, 1, calls)
}

func TestRedisStores(t *testing.T) {
	addr := startRedis(t)
	ctx := t.Context()
	opts := []cache.Option{cache.WithRedisHost(addr), cache.WithRedisDB(3), cache.WithExpiration(time.Minute)}
	single := cache.NewGoRedis(opts...)
	defer single.Client.Close()
	opts = append(opts, cache.WithRedisMaxactive(1), cache.WithRedisMaxidle(1), cache.WithRedisIdleTimeout(time.Minute))
	legacy := cache.NewRedigo(opts...)
	defer legacy.Client.Close()
	require.Equal(t, 1, legacy.Client.MaxActive)
	require.Equal(t, 1, legacy.Client.MaxIdle)
	require.Equal(t, time.Minute, legacy.Client.IdleTimeout)
	zero := cache.NewGoRedis(cache.WithRedisHost(addr))
	defer zero.Client.Close()
	require.NoError(t, zero.Set(ctx, "keep", "other database"))
	for _, backend := range []cache.Cache{single, legacy} {
		t.Run(fmt.Sprintf("%T", backend), func(t *testing.T) {
			checkStore(t, backend)
			require.NoError(t, backend.Flush(ctx))
			_, err := single.Get(ctx, "users:42")
			require.ErrorIs(t, err, cache.ErrNotFound)
			_, err = zero.Get(ctx, "keep")
			require.NoError(t, err)
		})
	}

	t.Run("cluster", func(t *testing.T) {
		config, err := zero.Client.ConfigGet(t.Context(), "cluster-bus-port-protected-mode").Result()
		require.NoError(t, err)
		args := []string{"--cluster-enabled", "yes", "--cluster-announce-ip", "127.0.0.1"}
		if len(config) != 0 {
			args = append(args, "--cluster-bus-port-protected-mode", "no")
		}
		checkCluster(t, startRedis(t, args...))
	})

	writer := cache.New[string](legacy, "shared:")
	reader := cache.New[string](single, "shared:")
	require.NoError(t, writer.Set(ctx, "key", "hello"))
	require.Error(t, legacy.ReSet("shared:key", make(chan int)))
	value, err := reader.Get(ctx, "key")
	require.NoError(t, err)
	require.Equal(t, "hello", value)
	require.NoError(t, reader.Set(ctx, "key", "world"))
	value, err = writer.Get(ctx, "key")
	require.NoError(t, err)
	require.Equal(t, "world", value)
}

func checkCluster(t *testing.T, addr string) {
	seed := cache.NewGoRedis(cache.WithRedisHost(addr))
	defer seed.Client.Close()
	ctx := t.Context()
	require.NoError(t, seed.Client.ClusterAddSlotsRange(ctx, 0, 16383).Err())
	require.Eventually(t, func() bool {
		info, err := seed.Client.ClusterInfo(ctx).Result()
		return err == nil && strings.Contains(info, "cluster_state:ok")
	}, 8*time.Second, 100*time.Millisecond)
	cluster := cache.NewGoRedisCluster(cache.WithEndpoints([]string{addr}), cache.WithExpiration(time.Minute))
	defer cluster.Client.Close()
	require.Equal(t, []string{addr}, cluster.Client.Options().Addrs)
	checkStore(t, cluster)
}

func startRedis(t *testing.T, clusterArgs ...string) string {
	t.Helper()
	binary, err := exec.LookPath("redis-server")
	if err != nil {
		t.Skip("redis-server is required for integration tests")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	addr := listener.Addr().String()
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	args := []string{"--bind", "127.0.0.1", "--port", port, "--dir", t.TempDir(),
		"--save", "", "--appendonly", "no", "--daemonize", "no", "--loglevel", "warning"}
	if len(clusterArgs) > 0 {
		bus, err := net.Listen("tcp4", "127.0.0.1:0")
		require.NoError(t, err)
		busPort := strconv.Itoa(bus.Addr().(*net.TCPAddr).Port)
		require.NoError(t, bus.Close())
		args = append(args, clusterArgs...)
		args = append(args, "--cluster-port", busPort)
	}
	require.NoError(t, listener.Close())
	server := exec.Command(binary, args...)
	server.Stdout = os.Stdout
	server.Stderr = os.Stderr
	require.NoError(t, server.Start())
	t.Cleanup(func() {
		_ = server.Process.Kill()
		_ = server.Wait()
	})
	probe := cache.NewGoRedis(cache.WithRedisHost(addr))
	defer probe.Client.Close()
	identity := fmt.Sprintf("process_id:%d\r\n", server.Process.Pid)
	require.Eventually(t, func() bool {
		info, err := probe.Client.Info(t.Context(), "server").Result()
		return err == nil && strings.Contains(info, identity)
	}, 5*time.Second, 50*time.Millisecond)
	return addr
}
