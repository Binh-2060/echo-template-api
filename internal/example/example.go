// Package example is a small, complete feature to copy when adding a new one.
package example

// Example is the domain model. It knows nothing about HTTP or the database.
type Example struct {
	ID   string
	Name string
	Tel  string
}
