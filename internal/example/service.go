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

// Create builds the domain model and stores it.
func (s *Service) Create(ctx context.Context, in CreateInput) (Example, error) {
	return s.repo.Create(ctx, Example{Name: in.Name, Tel: in.Tel})
}
