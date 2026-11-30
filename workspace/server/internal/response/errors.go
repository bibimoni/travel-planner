package response

import (
	"errors"
	"net/http"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type Code string

const (
	CodeInvalidInput     Code = "INVALID_INPUT"
	CodeUnauthenticated  Code = "UNAUTHENTICATED"
	CodeForbidden        Code = "FORBIDDEN"
	CodeNotFound         Code = "NOT_FOUND"
	CodeConflict         Code = "CONFLICT"
	CodeUnavailable      Code = "UNAVAILABLE"
	CodeInternal         Code = "INTERNAL_ERROR"
	CodeTripNameRequired Code = "TRIP_NAME_REQUIRED"
	CodeTripNameTooLong  Code = "TRIP_NAME_TOO_LONG"
	CodeTripIDInvalid    Code = "TRIP_ID_INVALID"
	CodeTripNotFound     Code = "TRIP_NOT_FOUND"
)

type clientError struct {
	status  int
	code    Code
	message string
}

// catalog is the only source of client error text; specific errors must come before their kind.
var catalog = []struct {
	err error
	out clientError
}{
	{model.ErrTripNameRequired, clientError{http.StatusBadRequest, CodeTripNameRequired, "Trip name is required."}},
	{model.ErrTripNameTooLong, clientError{http.StatusBadRequest, CodeTripNameTooLong, "Trip name is too long."}},
	{model.ErrTripIDInvalid, clientError{http.StatusBadRequest, CodeTripIDInvalid, "Trip id is not valid."}},
	{model.ErrTripNotFound, clientError{http.StatusNotFound, CodeTripNotFound, "Trip not found."}},

	{model.ErrInvalidInput, clientError{http.StatusBadRequest, CodeInvalidInput, "The request is not valid."}},
	{model.ErrUnauthenticated, clientError{http.StatusUnauthorized, CodeUnauthenticated, "Please log in."}},
	{model.ErrForbidden, clientError{http.StatusForbidden, CodeForbidden, "You do not have permission for this action."}},
	{model.ErrNotFound, clientError{http.StatusNotFound, CodeNotFound, "Not found."}},
	{model.ErrConflict, clientError{http.StatusConflict, CodeConflict, "This conflicts with the current state."}},
	{model.ErrUnavailable, clientError{http.StatusServiceUnavailable, CodeUnavailable, "The service is temporarily unavailable."}},
}

var internalError = clientError{http.StatusInternalServerError, CodeInternal, "Something went wrong."}

func lookup(err error) clientError {
	for _, e := range catalog {
		if errors.Is(err, e.err) {
			return e.out
		}
	}
	return internalError
}
