package model

import "errors"

// Domain errors. Lower layers wrap them with context (fmt.Errorf("%w: ...")).
// Only the response package maps them to HTTP status codes.
var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrUnauthenticated = errors.New("unauthenticated")
	ErrForbidden       = errors.New("forbidden")
	ErrNotFound        = errors.New("not found")
	ErrConflict        = errors.New("conflict")
	ErrUnavailable     = errors.New("unavailable")
)
