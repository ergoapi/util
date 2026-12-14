# util

![GitHub go.mod Go version (subdirectory of monorepo)](https://img.shields.io/github/go-mod/go-version/ergoapi/util?filename=go.mod&style=flat-square)
![GitHub commit activity](https://img.shields.io/github/commit-activity/w/ergoapi/util?style=flat-square)
![GitHub](https://img.shields.io/github/license/ergoapi/util?style=flat-square)
[![Go Report Card](https://goreportcard.com/badge/ergoapi/util)](https://goreportcard.com/report/ergoapi/util)
[![Releases](https://img.shields.io/github/release-pre/ergoapi/util.svg)](https://github.com/ergoapi/util/releases)

## Usage

```bash
go get -u github.com/ergoapi/util
```

## Cache

引入 `github.com/ergoapi/util/cache`，在应用启动时创建后端。多个业务可以复用同一后端，用不同的键前缀区分数据。

```go
type User struct {
    ID   int64
    Name string
}

backend := cache.NewGoCache(cache.WithExpiration(5 * time.Minute))
users := cache.New[User](backend, "app:users:")

user, err := users.GetOrLoad(ctx, "42", func(ctx context.Context) (User, error) {
    return loadUser(ctx, 42)
})
```

切换到 Redis 时只需替换 `backend`。可以使用 `NewGoRedis`、`NewGoRedisCluster` 或 `NewRedigo`。连接池由创建方在应用退出时调用 `backend.Client.Close()` 关闭。

```go
backend := cache.NewGoRedis(
    cache.WithRedisHost(os.Getenv("REDIS_ADDR")),
    cache.WithRedisPassword(os.Getenv("REDIS_PASSWORD")),
    cache.WithExpiration(5 * time.Minute),
)
defer backend.Client.Close()
```

- `New[T]` 按原样拼接前缀和键，以 JSON 保存值。请选择能用 JSON 往返的类型，避免与旧接口的原始值混用同一键。
- `Get`、`GetWithTTL` 未命中时可用 `errors.Is(err, cache.ErrNotFound)` 判断。`GetOrLoad` 只在未命中时加载，加载失败不缓存，回填失败返回已加载的值和写入错误。并发未命中可能多次加载。
- `Set` 和 `GetOrLoad` 回填默认沿用后端有效期。传入 `cache.WithExpiration(30*time.Second)` 可单独覆盖，`0` 或 `cache.NoExpiration` 表示永久。`GetWithTTL` 对永久键返回 `cache.NoExpiration`，Redis 通过 `EVAL` 原子读取值和毫秒级剩余时间。
- 更新数据后用 `users.Delete(ctx, "42")` 失效单个键。`Store` 不提供 `Flush`。底层单机 Redis 的 `Flush` 会清空所选数据库，集群的 `Flush` 作用于整个集群，均不受前缀限制。

## Thanks

[golang-module/carbon](https://github.com/golang-module/carbon)
[e421083458/golang_common](https://github.com/e421083458/golang_common)
