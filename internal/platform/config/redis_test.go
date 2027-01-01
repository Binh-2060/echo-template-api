package config

import (
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"
)

// setRedisEnv clears every Redis variable, then sets the given ones.
func setRedisEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range []string{
		"REDIS_URL", "REDIS_HOST", "REDIS_PORT", "REDIS_USER", "REDIS_PASSWORD", "REDIS_DB", "REDIS_POOL_SIZE",
	} {
		t.Setenv(key, env[key])
	}
}

func TestRedisFromParts(t *testing.T) {
	// Arrange
	const password = `p@ss:w/rd?#$% 1`
	setRedisEnv(t, map[string]string{
		"REDIS_HOST": "localhost", "REDIS_PORT": "6380", "REDIS_USER": "me",
		"REDIS_PASSWORD": password, "REDIS_DB": "2",
	})

	// Act
	cfg, err := loadRedis()

	// Assert: parse with go-redis to check that the special characters survive.
	if err != nil {
		t.Fatal(err)
	}
	o, err := redis.ParseURL(cfg.URL)
	if err != nil {
		t.Fatal(err)
	}
	if o.Addr != "localhost:6380" || o.Username != "me" || o.Password != password || o.DB != 2 {
		t.Errorf("got addr=%q user=%q password=%q db=%d", o.Addr, o.Username, o.Password, o.DB)
	}
}

func TestRedisURLWins(t *testing.T) {
	// Arrange
	const want = "rediss://a:b@cache:6379/1"
	setRedisEnv(t, map[string]string{"REDIS_URL": want, "REDIS_HOST": "other"})

	// Act
	cfg, err := loadRedis()

	// Assert
	if err != nil || cfg.URL != want {
		t.Errorf("got %q, %v", cfg.URL, err)
	}
}

func TestRedisErrors(t *testing.T) {
	tests := []struct {
		name, wantKey string
		env           map[string]string
	}{
		{"nothing set", "REDIS_HOST", nil},
		{"bad port", "REDIS_PORT", map[string]string{"REDIS_HOST": "h", "REDIS_PORT": "x"}},
		{"negative db", "REDIS_DB", map[string]string{"REDIS_HOST": "h", "REDIS_DB": "-1"}},
		{"zero pool", "REDIS_POOL_SIZE", map[string]string{"REDIS_HOST": "h", "REDIS_POOL_SIZE": "0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			setRedisEnv(t, tt.env)

			// Act
			_, err := loadRedis()

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantKey) {
				t.Errorf("got error %v, want one naming %s", err, tt.wantKey)
			}
		})
	}
}
