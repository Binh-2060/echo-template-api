package database

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestBuildError(t *testing.T) {
	db := NewDB(nil)
	bad := Builder.Insert("items") // no values

	if _, err := db.Exec(t.Context(), bad); err == nil {
		t.Error("Exec: want an error")
	}
	if _, err := db.Query(t.Context(), bad); err == nil {
		t.Error("Query: want an error")
	}
	if err := db.QueryRow(t.Context(), bad).Scan(); err == nil {
		t.Error("QueryRow: want an error")
	}
}

// TestWithinTx needs a real PostgreSQL. It only creates a temporary table.
func TestWithinTx(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 1 // a temporary table exists on one connection only
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(t.Context(), `CREATE TEMP TABLE items (title text)`); err != nil {
		t.Fatal(err)
	}

	db := NewDB(pool)
	errFail := errors.New("fail")
	insert := func(ctx context.Context, title string) error {
		var got string
		return db.QueryRow(ctx, Builder.Insert("items").Columns("title").Values(title).
			Suffix("RETURNING title")).Scan(&got)
	}

	tests := []struct {
		name    string
		fn      func(ctx context.Context) error
		wantErr error
		want    []string
	}{
		{"commit", func(ctx context.Context) error {
			return errors.Join(insert(ctx, "a"), insert(ctx, "b"))
		}, nil, []string{"a", "b"}},
		{"rollback", func(ctx context.Context) error {
			return errors.Join(insert(ctx, "a"), errFail)
		}, errFail, nil},
		{"nested rollback keeps outer", func(ctx context.Context) error {
			if err := insert(ctx, "a"); err != nil {
				return err
			}
			err := db.WithinTx(ctx, func(ctx context.Context) error {
				return errors.Join(insert(ctx, "b"), errFail)
			})
			if !errors.Is(err, errFail) {
				t.Errorf("nested err = %v", err)
			}
			return nil
		}, nil, []string{"a"}},
		{"panic", func(ctx context.Context) error {
			if err := insert(ctx, "a"); err != nil {
				t.Error(err)
			}
			panic("boom")
		}, nil, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := db.Exec(t.Context(), Builder.Delete("items")); err != nil {
				t.Fatal(err)
			}

			func() {
				defer func() {
					if r := recover(); r != nil && r != "boom" {
						panic(r)
					}
				}()
				if err := db.WithinTx(t.Context(), tt.fn); !errors.Is(err, tt.wantErr) {
					t.Errorf("err = %v, want %v", err, tt.wantErr)
				}
			}()

			rows, err := db.Query(t.Context(), Builder.Select("title").From("items").
				Where(sq.Eq{"title": []string{"a", "b"}}).OrderBy("title"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("rows = %v, want %v", got, tt.want)
			}
		})
	}
}
