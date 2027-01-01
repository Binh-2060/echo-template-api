package cache

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Binh-2060/echo-template-api/internal/platform/config"
)

func TestConnectBadURLHidesPassword(t *testing.T) {
	// Arrange
	cfg := config.Redis{URL: "redis://me:secret@host:bad port/0", PoolSize: 1}

	// Act
	_, err := Connect(t.Context(), cfg)

	// Assert
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("got error %v, want one without the password", err)
	}
}

func TestConnectStartsWithoutRedis(t *testing.T) {
	// Arrange
	cfg := config.Redis{URL: "redis://127.0.0.1:1/0", PoolSize: 1}

	// Act
	client, err := Connect(t.Context(), cfg)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	client.Close()
}

// TestConnect needs a real Redis. It only writes one key, which it deletes.
func TestConnect(t *testing.T) {
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL is not set")
	}

	// Arrange
	client, err := Connect(t.Context(), config.Redis{URL: url, PoolSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	const key = "echo-template-api:test:connect"
	defer client.Del(t.Context(), key)

	// Act
	if err := client.Set(t.Context(), key, "hello", time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	got, err := client.Get(t.Context(), key).Result()

	// Assert
	if err != nil || got != "hello" {
		t.Errorf("got %q, %v", got, err)
	}
}
