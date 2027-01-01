// Package dbtest gives tests a real PostgreSQL.
package dbtest

import (
	"os"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// NewPool starts PostgreSQL in a container and connects to it. It needs Docker.
// Both are removed when the test ends. It skips the test unless INTEGRATION_TEST is true.
//
// The pool has one connection, so a temporary table is visible to every query.
func NewPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	requireIntegration(t)

	ctr, err := postgres.Run(t.Context(), "postgres:16", postgres.BasicWaitStrategies())
	testcontainers.CleanupContainer(t, ctr) // before the error check: a failed start can leave a container
	if err != nil {
		t.Fatal(err)
	}
	url, err := ctr.ConnectionString(t.Context(), "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func requireIntegration(t *testing.T) {
	t.Helper()
	value := os.Getenv("INTEGRATION_TEST")
	if value == "" {
		t.Skip("INTEGRATION_TEST is not set")
	}
	enabled, err := strconv.ParseBool(value)
	if err != nil {
		t.Fatalf("INTEGRATION_TEST = %q, want true or false", value)
	}
	if !enabled {
		t.Skip("INTEGRATION_TEST is false")
	}
}
