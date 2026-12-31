package example

import (
	"context"

	"github.com/Binh-2060/echo-template-api/internal/platform/database"
)

// Store is what the service needs from storage. *Repository implements it.
type Store interface {
	Create(ctx context.Context, ex Example) (Example, error)
}

// Service holds the business rules for examples.
type Service struct {
	tx    database.Transactor
	store Store
}

func NewService(tx database.Transactor, store Store) *Service {
	return &Service{tx: tx, store: store}
}

// Create builds the domain model and stores it in one transaction.
func (s *Service) Create(ctx context.Context, in CreateInput) (Example, error) {
	var created Example

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		created, err = s.store.Create(ctx, Example{Name: in.Name, Tel: in.Tel})
		if err != nil {
			return err // rollback
		}

		// Add other writes here, with this same ctx, to commit them together.

		return nil // commit
	})
	if err != nil {
		return Example{}, err
	}
	return created, nil
}
