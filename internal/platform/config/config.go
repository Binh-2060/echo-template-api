// Package config reads the application settings from the environment.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds every setting the application reads from the environment.
type Config struct {
	Port     string
	Database Database
	Redis    Redis
	Log      Log
	JWT      JWT
}

// Load reads .env from the working directory, if there is one, and then the
// environment. Real environment variables win over values in .env.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	port := envOr("PORT", "8080")
	if err := checkPort("PORT", port); err != nil {
		return Config{}, err
	}

	log, err := loadLog()
	if err != nil {
		return Config{}, err
	}

	//load each database and jwt when you need
	db, err := loadDatabase()
	if err != nil {
		return Config{}, err
	}
	redis, err := loadRedis()
	if err != nil {
		return Config{}, err
	}
	jwt, err := loadJWT()
	if err != nil {
		return Config{}, err
	}

	return Config{Port: port, Database: db, Redis: redis, Log: log, JWT: jwt}, nil
}

// envOr returns the variable, or def when it is unset or empty.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func checkPort(key, value string) error {
	if p, err := strconv.Atoi(value); err != nil || p < 1 || p > 65535 {
		return fmt.Errorf("%s %q must be a number from 1 to 65535", key, value)
	}
	return nil
}
