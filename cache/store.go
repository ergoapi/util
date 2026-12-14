package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var ErrNotFound = errors.New("cache: key not found")

const NoExpiration time.Duration = -1

type Store[T any] struct {
	backend Cache
	prefix  string
}

func New[T any](backend Cache, prefix string) *Store[T] {
	return &Store[T]{backend: backend, prefix: prefix}
}

func (store *Store[T]) Set(ctx context.Context, key string, value T, options ...Option) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return store.backend.Set(ctx, store.prefix+key, json.RawMessage(data), options...)
}

func (store *Store[T]) Get(ctx context.Context, key string) (T, error) {
	return decode[T](store.backend.Get(ctx, store.prefix+key))
}

func (store *Store[T]) GetWithTTL(ctx context.Context, key string) (T, time.Duration, error) {
	raw, ttl, err := store.backend.GetWithTTL(ctx, store.prefix+key)
	value, err := decode[T](raw, err)
	if err != nil {
		return value, 0, err
	}
	return value, ttl, nil
}

func decode[T any](raw any, err error) (T, error) {
	var value T
	if err != nil {
		return value, err
	}
	var data []byte
	switch encoded := raw.(type) {
	case json.RawMessage:
		data = encoded
	case []byte:
		data = encoded
	case string:
		data = []byte(encoded)
	default:
		return value, fmt.Errorf("cache: expected JSON data, got %T", raw)
	}
	if err := json.Unmarshal(data, &value); err != nil {
		var zero T
		return zero, fmt.Errorf("cache: decode value: %w", err)
	}
	return value, nil
}

func (store *Store[T]) GetOrLoad(ctx context.Context, key string, load func(context.Context) (T, error), options ...Option) (T, error) {
	value, err := store.Get(ctx, key)
	if !errors.Is(err, ErrNotFound) {
		return value, err
	}
	value, err = load(ctx)
	if err != nil {
		return value, err
	}
	return value, store.Set(ctx, key, value, options...)
}

func (store *Store[T]) Delete(ctx context.Context, key string) error {
	return store.backend.Delete(ctx, store.prefix+key)
}
