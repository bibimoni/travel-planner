package model

import "errors"

// Domain errors. Lower layers wrap them with context (fmt.Errorf("%w: ...")).
// Only the controller layer maps them to HTTP status codes.
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
)
