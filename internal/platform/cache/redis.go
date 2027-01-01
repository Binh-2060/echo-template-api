// Package cache connects to Redis and stores values in it.
package cache

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Binh-2060/echo-template-api/internal/platform/config"
)

// pingTimeout keeps startup from hanging when the Redis host does not answer.
const pingTimeout = 5 * time.Second

// Connect opens a Redis client. The client is a connection pool, safe to share.
// The caller must close it.
//
// A server that is down is only logged: the API works without the cache, and
// the client connects when Redis is back. Wrong settings, such as a bad URL or
// password, are returned as an error because waiting does not fix them.
func Connect(ctx context.Context, cfg config.Redis) (*redis.Client, error) {
	opts, err := redis.ParseURL(cfg.URL)
	if err != nil {
		// err can contain the URL, and so the password: do not wrap it.
		return nil, errors.New("parse Redis URL: want redis://user:password@host:port/db, or rediss:// for TLS")
	}
	opts.PoolSize = cfg.PoolSize
	// Give up quickly: a slow cache is worse than no cache.
	opts.DialTimeout = opTimeout
	opts.DialerRetries = 1
	opts.MaxRetries = 1
	opts.ContextTimeoutEnabled = true // obey the timeout set in Cache.run

	redis.SetLogger(redisLogger{}) // go-redis writes plain text to stderr by default
	client := redis.NewClient(opts)

	// The client connects lazily, so ping to find wrong settings at startup.
	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	err = client.Ping(pingCtx).Err()
	if !answered(err) || redis.IsLoadingError(err) {
		slog.Warn("redis is unavailable, starting without cache", "error", err)
		return client, nil
	}
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("ping Redis: %w", err)
	}

	slog.Info("connect redis success")
	return client, nil
}

// redisLogger sends the internal messages of go-redis to slog.
type redisLogger struct{}

func (redisLogger) Printf(ctx context.Context, format string, v ...any) {
	slog.WarnContext(ctx, fmt.Sprintf(format, v...))
}
