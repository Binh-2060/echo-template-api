package example_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Binh-2060/echo-template-api/internal/example"
	"github.com/Binh-2060/echo-template-api/internal/platform/database"
)

// failAfterCreate inserts the example, then fails, so the insert must be rolled back.
type failAfterCreate struct {
	*example.Repository
	err error
}

func (f failAfterCreate) Create(ctx context.Context, ex example.Example) (example.Example, error) {
	if _, err := f.Repository.Create(ctx, ex); err != nil {
		return example.Example{}, err
	}
	return example.Example{}, f.err
}

// TestCreateInDatabase needs a real PostgreSQL. It only creates a temporary table.
func TestCreateInDatabase(t *testing.T) {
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

	// Same columns as the real examples table.
	if _, err := pool.Exec(t.Context(), `CREATE TEMP TABLE examples (
		id   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		name varchar(255) NOT NULL,
		tel  varchar(10) NOT NULL
	)`); err != nil {
		t.Fatal(err)
	}

	db := database.NewDB(pool)
	repo := example.NewRepository(db)
	in := example.CreateInput{Name: "First", Tel: "2012345678"}
	count := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM examples WHERE name = $1 AND tel = $2", in.Name, in.Tel).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	errFail := errors.New("fail")
	if _, err := example.NewService(db, failAfterCreate{repo, errFail}, nil).Create(t.Context(), in); !errors.Is(err, errFail) {
		t.Errorf("err = %v, want %v", err, errFail)
	}
	if n := count(); n != 0 {
		t.Errorf("rows after rollback = %d, want 0", n)
	}

	ex, err := example.NewService(db, repo, nil).Create(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	if ex.ID == "" || ex.Name != in.Name || ex.Tel != in.Tel {
		t.Errorf("created = %+v", ex)
	}
	if n := count(); n != 1 {
		t.Errorf("rows after commit = %d, want 1", n)
	}
}
