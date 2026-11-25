package domain

import "errors"

// Sentinel errors. Adapters map them to transport codes (rest maps them to HTTP status).
var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
)
