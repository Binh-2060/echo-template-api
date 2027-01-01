package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
)

// Redis holds the connection URL and the pool settings.
type Redis struct {
	URL      string // contains the password: do not log it
	PoolSize int
}

func loadRedis() (Redis, error) {
	u, err := redisURL()
	if err != nil {
		return Redis{}, err
	}
	poolSize, err := envInt32("REDIS_POOL_SIZE", "10")
	if err != nil {
		return Redis{}, err
	}
	if poolSize < 1 {
		return Redis{}, fmt.Errorf("REDIS_POOL_SIZE must be at least 1")
	}
	return Redis{URL: u, PoolSize: int(poolSize)}, nil
}

// redisURL returns REDIS_URL if set, and otherwise builds the URL from the
// separate REDIS_* variables.
func redisURL() (string, error) {
	if u := os.Getenv("REDIS_URL"); u != "" {
		return u, nil
	}

	host := os.Getenv("REDIS_HOST")
	if host == "" {
		return "", fmt.Errorf("REDIS_HOST is required when REDIS_URL is not set")
	}
	port := envOr("REDIS_PORT", "6379")
	if err := checkPort("REDIS_PORT", port); err != nil {
		return "", err
	}
	db, err := envInt32("REDIS_DB", "0")
	if err != nil {
		return "", err
	}
	if db < 0 {
		return "", fmt.Errorf("REDIS_DB must be 0 or more")
	}

	// url.URL escapes special characters such as @ : / in the password.
	u := url.URL{
		Scheme: "redis",
		User:   url.UserPassword(os.Getenv("REDIS_USER"), os.Getenv("REDIS_PASSWORD")),
		Host:   net.JoinHostPort(host, port),
		Path:   "/" + strconv.Itoa(int(db)),
	}
	return u.String(), nil
}
