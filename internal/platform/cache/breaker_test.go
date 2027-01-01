package cache

import (
	"context"
	"errors"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"github.com/redis/go-redis/v9"
)

var errDown = errors.New("connection refused")

// fail opens the breaker of c.
func fail(t *testing.T, c *Cache) {
	t.Helper()
	for range maxFailures {
		if err := c.run(t.Context(), func(context.Context) error { return errDown }); !errors.Is(err, errDown) {
			t.Fatalf("err = %v, want %v", err, errDown)
		}
	}
}

func TestBreakerOpensAndRecovers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // fake clock: no real waiting
		// Arrange
		c := New(nil)
		calls := 0
		ok := func(context.Context) error { calls++; return nil }
		fail(t, c)

		// Act
		openErr := c.run(t.Context(), ok)
		callsWhileOpen := calls
		time.Sleep(openFor + time.Second)
		recoveredErr := c.run(t.Context(), ok)

		// Assert
		if !errors.Is(openErr, ErrUnavailable) || callsWhileOpen != 0 {
			t.Errorf("open: err = %v, calls = %d, want ErrUnavailable and 0", openErr, callsWhileOpen)
		}
		if recoveredErr != nil || calls != 1 {
			t.Errorf("recovered: err = %v, calls = %d, want nil and 1", recoveredErr, calls)
		}
	})
}

func TestBreakerStaysClosed(t *testing.T) {
	tests := []struct {
		name string
		op   func(context.Context) error
	}{
		{"key not found", func(context.Context) error { return redis.Nil }},
		{"client disconnected", func(ctx context.Context) error { return ctx.Err() }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			c := New(nil)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			// Act
			var err error
			for range maxFailures + 1 {
				err = c.run(ctx, tt.op)
			}

			// Assert
			if errors.Is(err, ErrUnavailable) {
				t.Errorf("err = %v, want the breaker closed", err)
			}
		})
	}
}

func TestRememberSkipsRedisWhenOpen(t *testing.T) {
	// Arrange
	client := redis.NewClient(&redis.Options{
		MaxRetries: -1,
		Dialer: func(context.Context, string, string) (net.Conn, error) {
			t.Error("Redis was called")
			return nil, errDown
		},
	})
	defer client.Close()
	c := New(client)
	fail(t, c)
	errQuery := errors.New("query failed")

	// Act
	got, err := Remember(t.Context(), c, "k", time.Minute,
		func(context.Context) (string, error) { return "from query", nil })
	_, queryErr := Remember(t.Context(), c, "k", time.Minute,
		func(context.Context) (string, error) { return "", errQuery })

	// Assert
	if err != nil || got != "from query" {
		t.Errorf("got %q, %v", got, err)
	}
	if !errors.Is(queryErr, errQuery) {
		t.Errorf("err = %v, want %v", queryErr, errQuery)
	}
}
