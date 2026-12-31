package example

import (
	"context"
)

// Service holds the business rules for examples.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// CreateInput holds only the values Create needs. It has no JSON or validation
// tags, so the service knows nothing about HTTP.
type CreateInput struct {
	Name string
	Tel  string
}

// Create builds the domain model and stores it.
func (s *Service) Create(ctx context.Context, in CreateInput) (Example, error) {
	return s.repo.Create(ctx, Example{Name: in.Name, Tel: in.Tel})
}
