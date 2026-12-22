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

func (s *Service) Create(ctx context.Context, title string) (Example, error) {
	return s.repo.Create(ctx, Example{Title: title})
}
