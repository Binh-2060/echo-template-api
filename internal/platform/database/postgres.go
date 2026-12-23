package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Binh-2060/echo-template-api/internal/platform/config"
)

// pingTimeout keeps startup from hanging when the database host does not answer.
const pingTimeout = 5 * time.Second

// Connect opens a connection pool and checks that the database is reachable.
// The caller must close the pool.
func Connect(ctx context.Context, cfg config.Database) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	if cfg.Schema != "" {
		// Every connection in the pool starts with this search_path.
		poolCfg.ConnConfig.RuntimeParams["search_path"] = pgx.Identifier{cfg.Schema}.Sanitize()
	}
	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// The pool connects lazily, so ping to fail fast on bad credentials or a down database.
	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	if cfg.Schema != "" {
		if err := checkSchema(pingCtx, pool, cfg.Schema); err != nil {
			pool.Close()
			return nil, err
		}
	}

	log.Print("connect database success")
	return pool, nil
}

// checkSchema fails when the schema is not usable. Postgres accepts a
// search_path with a missing schema, so queries would only fail later.
func checkSchema(ctx context.Context, pool *pgxpool.Pool, schema string) error {
	var current *string // NULL when no schema in search_path is usable
	if err := pool.QueryRow(ctx, "SELECT current_schema()").Scan(&current); err != nil {
		return fmt.Errorf("check schema: %w", err)
	}
	if current == nil || *current != schema {
		return fmt.Errorf("schema %q does not exist or the user has no access to it", schema)
	}
	return nil
}
