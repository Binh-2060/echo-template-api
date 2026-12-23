package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"
)

// Database holds the connection URL, the schema and the pool settings.
type Database struct {
	URL             string // contains the password: do not log it
	Schema          string // empty keeps the search_path of the URL or the server
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

func loadDatabase() (Database, error) {
	var db Database
	var err error

	if db.URL, err = databaseURL(); err != nil {
		return Database{}, err
	}
	db.Schema = os.Getenv("DB_SCHEMA")
	if db.MaxConns, err = envInt32("DB_MAX_CONNS", "10"); err != nil {
		return Database{}, err
	}
	if db.MinConns, err = envInt32("DB_MIN_CONNS", "0"); err != nil {
		return Database{}, err
	}
	if db.MaxConnLifetime, err = envDuration("DB_MAX_CONN_LIFETIME", "1h"); err != nil {
		return Database{}, err
	}
	if db.MaxConnIdleTime, err = envDuration("DB_MAX_CONN_IDLE_TIME", "30m"); err != nil {
		return Database{}, err
	}

	if db.MaxConns < 1 {
		return Database{}, fmt.Errorf("DB_MAX_CONNS must be at least 1")
	}
	if db.MinConns < 0 || db.MinConns > db.MaxConns {
		return Database{}, fmt.Errorf("DB_MIN_CONNS must be from 0 to DB_MAX_CONNS (%d)", db.MaxConns)
	}
	return db, nil
}

// databaseURL returns DATABASE_URL if set, and otherwise builds the URL from
// the separate DB_* variables.
func databaseURL() (string, error) {
	if u := os.Getenv("DATABASE_URL"); u != "" {
		return u, nil
	}

	for _, key := range []string{"DB_HOST", "DB_USER", "DB_NAME"} {
		if os.Getenv(key) == "" {
			return "", fmt.Errorf("%s is required when DATABASE_URL is not set", key)
		}
	}
	port := envOr("DB_PORT", "5432")
	if err := checkPort("DB_PORT", port); err != nil {
		return "", err
	}

	// url.URL escapes special characters such as @ : / in the password.
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD")),
		Host:     net.JoinHostPort(os.Getenv("DB_HOST"), port),
		Path:     "/" + os.Getenv("DB_NAME"),
		RawQuery: url.Values{"sslmode": {envOr("DB_SSLMODE", "require")}}.Encode(),
	}
	return u.String(), nil
}

func envInt32(key, def string) (int32, error) {
	v := envOr(key, def)
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s %q must be a whole number", key, v)
	}
	return int32(n), nil
}

func envDuration(key, def string) (time.Duration, error) {
	v := envOr(key, def)
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s %q must be a positive duration such as 30m or 1h", key, v)
	}
	return d, nil
}
