package cache

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Binh-2060/echo-template-api/internal/platform/config"
)

type item struct {
	ID   string
	Name string
}

// newTestCache needs a real Redis. It deletes key before and after the test.
func newTestCache(t *testing.T, key string) *Cache {
	t.Helper()
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL is not set")
	}
	client, err := Connect(t.Context(), config.Redis{URL: url, PoolSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	client.Del(t.Context(), key)
	t.Cleanup(func() {
		client.Del(context.Background(), key)
		client.Close()
	})
	return New(client)
}

func TestSetGetDelete(t *testing.T) {
	// Arrange
	const key = "echo-template-api:test:set"
	c := newTestCache(t, key)
	want := item{ID: "1", Name: "a"}

	// Act
	setErr := c.Set(t.Context(), key, want, time.Minute)
	var got item
	found, getErr := c.Get(t.Context(), key, &got)
	delErr := c.Delete(t.Context(), key)
	foundAfter, afterErr := c.Get(t.Context(), key, &item{})

	// Assert
	if err := errors.Join(setErr, getErr, delErr, afterErr); err != nil {
		t.Fatal(err)
	}
	if !found || got != want {
		t.Errorf("got %+v, found %v, want %+v", got, found, want)
	}
	if foundAfter {
		t.Error("the key still exists after Delete")
	}
}

func TestRememberLoadsOnce(t *testing.T) {
	// Arrange
	const key = "echo-template-api:test:remember"
	c := newTestCache(t, key)
	want := item{ID: "1", Name: "a"}
	errFail := errors.New("fail")
	calls := 0
	fail := func(context.Context) (item, error) { return item{}, errFail }
	load := func(context.Context) (item, error) { calls++; return want, nil }

	// Act
	_, failErr := Remember(t.Context(), c, key, time.Minute, fail)
	first, err1 := Remember(t.Context(), c, key, time.Minute, load)
	second, err2 := Remember(t.Context(), c, key, time.Minute, load)

	// Assert
	if !errors.Is(failErr, errFail) {
		t.Errorf("load error = %v, want %v", failErr, errFail)
	}
	if err1 != nil || err2 != nil || first != want || second != want {
		t.Errorf("got %+v, %v and %+v, %v", first, err1, second, err2)
	}
	if calls != 1 {
		t.Errorf("load ran %d times, want 1", calls)
	}
}

func TestRememberWithoutRedis(t *testing.T) {
	// Arrange: nothing listens on port 1.
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	defer client.Close()

	// Act
	got, err := Remember(t.Context(), New(client), "k", time.Minute,
		func(context.Context) (string, error) { return "from load", nil })

	// Assert
	if err != nil || got != "from load" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestSetNeedsTTL(t *testing.T) {
	// Arrange
	c := New(nil)

	// Act
	err := c.Set(t.Context(), "k", "v", 0)

	// Assert
	if err == nil {
		t.Error("want an error")
	}
}
