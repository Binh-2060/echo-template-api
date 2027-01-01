package cache

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker/v2"
)

const (
	opTimeout   = 500 * time.Millisecond // the longest one cache call can delay a request
	maxFailures = 3                      // failures in a row that open the breaker
	openFor     = 10 * time.Second       // how long Redis is skipped before one request tries it again
)

// ErrUnavailable means Redis did not answer, or was skipped because it
// recently did not.
var ErrUnavailable = errors.New("cache unavailable")

func newBreaker(openFor time.Duration) *gobreaker.CircuitBreaker[struct{}] {
	return gobreaker.NewCircuitBreaker[struct{}](gobreaker.Settings{
		Name:         "redis",
		Timeout:      openFor,
		ReadyToTrip:  func(n gobreaker.Counts) bool { return n.ConsecutiveFailures >= maxFailures },
		IsSuccessful: answered,
		OnStateChange: func(_ string, _, to gobreaker.State) {
			switch to {
			case gobreaker.StateOpen:
				slog.Warn("redis is unavailable, cache is off", "retry_after", openFor.String())
			case gobreaker.StateClosed:
				slog.Info("redis is back, cache is on")
			}
		},
	})
}

// answered reports whether Redis replied. Error replies count, and so does
// redis.Nil (key not found): the server is up.
func answered(err error) bool {
	var reply redis.Error
	return err == nil || errors.As(err, &reply)
}

// run calls op through the breaker. While the breaker is open it returns
// ErrUnavailable at once, without calling op.
func (c *Cache) run(ctx context.Context, op func(context.Context) error) error {
	_, err := c.breaker.Execute(func() (struct{}, error) {
		// WithoutCancel: a client that disconnects must not count as a Redis failure.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), opTimeout)
		defer cancel()
		return struct{}{}, op(ctx)
	})
	if answered(err) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrUnavailable, err)
}
