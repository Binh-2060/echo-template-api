package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker/v2"
)

// Cache stores values in Redis as JSON. main creates the only one; features
// receive it from registerRoutes. Start keys with the feature name, such as
// "example:1", so that features do not overwrite each other.
// While Redis is down, every method returns ErrUnavailable without waiting.
type Cache struct {
	client  *redis.Client
	breaker *gobreaker.CircuitBreaker[struct{}]
}

func New(client *redis.Client) *Cache {
	return &Cache{client: client, breaker: newBreaker(openFor)}
}

// Get reads the value into dst, which must be a pointer. It reports false when
// the key does not exist or has expired.
func (c *Cache) Get(ctx context.Context, key string, dst any) (bool, error) {
	var b []byte
	err := c.run(ctx, func(ctx context.Context) (err error) {
		b, err = c.client.Get(ctx, key).Bytes()
		return err
	})
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("cache get %q: %w", key, err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return false, fmt.Errorf("cache decode %q: %w", key, err)
	}
	return true, nil
}

// Set stores the value until ttl has passed. Only exported fields are kept,
// because the value is stored as JSON.
func (c *Cache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	if ttl <= 0 {
		return fmt.Errorf("cache set %q: ttl must be positive", key) // Redis would keep it forever
	}
	b, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache encode %q: %w", key, err)
	}
	err = c.run(ctx, func(ctx context.Context) error { return c.client.Set(ctx, key, b, ttl).Err() })
	if err != nil {
		return fmt.Errorf("cache set %q: %w", key, err)
	}
	return nil
}

// Delete removes the keys. Call it after the data changes, once the
// transaction has committed. Keys that do not exist are ignored.
// If it fails, the old value can be served until its ttl has passed.
func (c *Cache) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	err := c.run(ctx, func(ctx context.Context) error { return c.client.Del(ctx, keys...).Err() })
	if err != nil {
		return fmt.Errorf("cache delete: %w", err)
	}
	return nil
}

// Remember returns the cached value, or calls load and caches its result.
// An error from load is returned and not cached. While Redis is down it calls
// load directly, so requests still work without the cache.
func Remember[T any](ctx context.Context, c *Cache, key string, ttl time.Duration, load func(context.Context) (T, error)) (T, error) {
	var cached T
	found, err := c.Get(ctx, key, &cached)
	if errors.Is(err, ErrUnavailable) {
		return load(ctx) // the breaker logs the outage, once instead of per request
	}
	if err != nil {
		slog.WarnContext(ctx, "cache read failed", "error", err)
	}
	if found {
		return cached, nil
	}

	value, err := load(ctx)
	if err != nil {
		var zero T
		return zero, err
	}
	if err := c.Set(ctx, key, value, ttl); err != nil {
		slog.WarnContext(ctx, "cache write failed", "error", err)
	}
	return value, nil
}
