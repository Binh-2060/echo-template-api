package example

import (
	"context"
	"fmt"

	"github.com/Binh-2060/echo-template-api/internal/platform/database"
)

// Repository stores examples in PostgreSQL.
type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

// Create inserts the example and returns it with its new ID.
// It joins the transaction in ctx if there is one.
func (r *Repository) Create(ctx context.Context, ex Example) (Example, error) {
	query := database.Builder.
		Insert("examples").
		Columns("name", "tel").
		Values(ex.Name, ex.Tel).
		Suffix("RETURNING id::text")

	if err := r.db.QueryRow(ctx, query).Scan(&ex.ID); err != nil {
		return Example{}, fmt.Errorf("insert example: %w", err)
	}
	return ex, nil
}
