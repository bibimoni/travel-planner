package model

import (
	"errors"
	"fmt"
)

// Error kinds; response/errors.go maps each error to a client code and message.
var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrUnauthenticated = errors.New("unauthenticated")
	ErrForbidden       = errors.New("forbidden")
	ErrNotFound        = errors.New("not found")
	ErrConflict        = errors.New("conflict")
	ErrUnavailable     = errors.New("unavailable")
)

var (
	ErrTripNameRequired = fmt.Errorf("%w: trip name is required", ErrInvalidInput)
	ErrTripNameTooLong  = fmt.Errorf("%w: trip name is too long", ErrInvalidInput)
	ErrTripIDInvalid    = fmt.Errorf("%w: trip id is not a UUID", ErrInvalidInput)
	ErrTripNotFound     = fmt.Errorf("%w: trip", ErrNotFound)
)
