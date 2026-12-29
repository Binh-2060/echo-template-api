package database

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Builder starts every squirrel query. PostgreSQL needs $1 placeholders, not squirrel's default ?.
var Builder = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

// Exec runs a squirrel query that returns no rows, inside the transaction in ctx if there is one.
func (db *DB) Exec(ctx context.Context, query sq.Sqlizer) (pgconn.CommandTag, error) {
	sql, args, err := query.ToSql()
	if err != nil {
		return pgconn.CommandTag{}, fmt.Errorf("build query: %w", err)
	}
	return db.Conn(ctx).Exec(ctx, sql, args...)
}

// Query runs a squirrel query that returns rows, inside the transaction in ctx if there is one.
// The caller must close the rows; pgx.CollectRows does that.
func (db *DB) Query(ctx context.Context, query sq.Sqlizer) (pgx.Rows, error) {
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	return db.Conn(ctx).Query(ctx, sql, args...)
}

// QueryRow runs a squirrel query that returns one row, inside the transaction in ctx if there is one.
// Every error, including a failed build, is returned by Scan.
func (db *DB) QueryRow(ctx context.Context, query sq.Sqlizer) pgx.Row {
	sql, args, err := query.ToSql()
	if err != nil {
		return errRow{fmt.Errorf("build query: %w", err)}
	}
	return db.Conn(ctx).QueryRow(ctx, sql, args...)
}

// errRow is a row that only reports an error.
type errRow struct{ err error }

func (r errRow) Scan(...any) error { return r.err }
