package example

import (
	"context"
	"errors"
	"time"

	"github.com/Binh-2060/echo-template-api/internal/platform/database"
	"github.com/Binh-2060/echo-template-api/internal/platform/token"
)

// ErrWrongLogin does not say which value was wrong, so nobody can find out which
// usernames exist.
var ErrWrongLogin = errors.New("wrong username or password")

// Hardcoded login, for trying out JWT only. Anyone who reads this code can sign
// in, so replace it with a users table and hashed passwords before going live.
const (
	demoUsername = "demo"
	demoPassword = "demo1234"
)

var demoUser = token.User{ID: "1", Username: demoUsername, Role: "USER"}

// Store is what the service needs from storage. *Repository implements it.
type Store interface {
	Create(ctx context.Context, ex Example) (Example, error)
}

// Service holds the business rules for examples.
type Service struct {
	tx     database.Transactor
	store  Store
	tokens *token.Manager
}

func NewService(tx database.Transactor, store Store, tokens *token.Manager) *Service {
	return &Service{tx: tx, store: store, tokens: tokens}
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

// Login checks the username and password and returns an access token with the
// time it expires.
func (s *Service) Login(_ context.Context, in LoginInput) (string, time.Time, error) {
	if in.Username != demoUsername || in.Password != demoPassword {
		return "", time.Time{}, ErrWrongLogin
	}
	return s.tokens.Create(demoUser)
}
