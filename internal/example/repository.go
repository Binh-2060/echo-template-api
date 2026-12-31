package example

import "context"

// Repository is where examples are stored.
type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

// Create returns the example with an ID.
// TODO: save it to the database; for now nothing is stored and the ID is always 1.
func (r *Repository) Create(_ context.Context, ex Example) (Example, error) {
	ex.ID = "1"
	return ex, nil
}
