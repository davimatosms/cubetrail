// Package domain holds the entities and rules of CubeTrail. It depends on no other package.
package domain

import "errors"

var (
	// ErrNotFound means the requested entity does not exist.
	ErrNotFound = errors.New("não encontrado")
	// ErrConflict means the change clashes with something that already exists.
	ErrConflict = errors.New("conflito com um item existente")
)

// ValidationError explains to the user why a field was refused.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

func invalid(field, message string) error { return &ValidationError{Field: field, Message: message} }
