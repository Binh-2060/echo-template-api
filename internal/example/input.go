package example

// CreateInput holds only the values Create needs. It has no JSON or validation
// tags, so the service knows nothing about HTTP.
type CreateInput struct {
	Name string
	Tel  string
}

// LoginInput holds the values Login needs.
type LoginInput struct {
	Username string
	Password string
}
