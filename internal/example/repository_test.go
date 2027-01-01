package example_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/zap"

	"github.com/Binh-2060/echo-template-api/internal/example"
	"github.com/Binh-2060/echo-template-api/internal/platform/database"
	"github.com/Binh-2060/echo-template-api/internal/platform/database/dbtest"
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

// TestCreateInDatabase starts PostgreSQL in a container, so it needs Docker.
// Run it with INTEGRATION_TEST=true.
func TestCreateInDatabase(t *testing.T) {
	// Arrange: one database and temporary table shared by all cases.
	pool := dbtest.NewPool(t)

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
	count := func(t *testing.T, in example.CreateInput) (n int) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM examples WHERE name = $1 AND tel = $2", in.Name, in.Tel).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Each case uses its own name, because count only sees rows that match the input.
	t.Run("rolls back on error", func(t *testing.T) {
		// Arrange
		errFail := errors.New("fail")
		svc := example.NewService(db, failAfterCreate{repo, errFail}, nil, zap.NewNop())
		in := example.CreateInput{Name: "Rollback", Tel: "2012345678"}

		// Act
		_, err := svc.Create(t.Context(), in)

		// Assert
		if !errors.Is(err, errFail) {
			t.Errorf("err = %v, want %v", err, errFail)
		}
		if n := count(t, in); n != 0 {
			t.Errorf("rows after rollback = %d, want 0", n)
		}
	})

	t.Run("commits on success", func(t *testing.T) {
		// Arrange
		svc := example.NewService(db, repo, nil, zap.NewNop())
		in := example.CreateInput{Name: "Commit", Tel: "2012345678"}

		// Act
		ex, err := svc.Create(t.Context(), in)

		// Assert
		if err != nil {
			t.Fatal(err)
		}
		if ex.ID == "" || ex.Name != in.Name || ex.Tel != in.Tel {
			t.Errorf("created = %+v", ex)
		}
		if n := count(t, in); n != 1 {
			t.Errorf("rows after commit = %d, want 1", n)
		}
	})
}
