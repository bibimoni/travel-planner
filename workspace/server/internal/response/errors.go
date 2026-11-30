package response

import (
	"errors"
	"net/http"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type Code string

const (
	CodeMalformed       Code = "MALFORMED_REQUEST"
	CodeInvalidInput    Code = "INVALID_INPUT"
	CodeUnauthenticated Code = "UNAUTHENTICATED"
	CodeForbidden       Code = "FORBIDDEN"
	CodeNotFound        Code = "NOT_FOUND"
	CodeConflict        Code = "CONFLICT"
	CodeUnavailable     Code = "UNAVAILABLE"
	CodeInternal        Code = "INTERNAL_ERROR"
	CodeTripNotFound    Code = "TRIP_NOT_FOUND"
)

// FieldCode is the per-field code in the "errors" map of a 422 response.
type FieldCode string

const (
	FieldRequired   FieldCode = "REQUIRED"
	FieldTooLong    FieldCode = "TOO_LONG"
	FieldTooShort   FieldCode = "TOO_SHORT"
	FieldFormat     FieldCode = "INVALID_FORMAT"
	FieldType       FieldCode = "INVALID_TYPE"
	FieldNotAllowed FieldCode = "NOT_ALLOWED"
	FieldInvalid    FieldCode = "INVALID"
)

var fieldCodes = map[model.Rule]FieldCode{
	model.RuleRequired:   FieldRequired,
	model.RuleTooLong:    FieldTooLong,
	model.RuleTooShort:   FieldTooShort,
	model.RuleFormat:     FieldFormat,
	model.RuleType:       FieldType,
	model.RuleNotAllowed: FieldNotAllowed,
	model.RuleInvalid:    FieldInvalid,
}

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
	{model.ErrTripNotFound, clientError{http.StatusNotFound, CodeTripNotFound, "Trip not found."}},

	{model.ErrMalformed, clientError{http.StatusBadRequest, CodeMalformed, "The request body could not be read."}},
	{model.ErrInvalidInput, clientError{http.StatusUnprocessableEntity, CodeInvalidInput, "Some fields are not valid."}},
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

func fieldErrors(err error) map[string]FieldCode {
	var invalid model.InvalidFields
	if !errors.As(err, &invalid) {
		return nil
	}
	out := make(map[string]FieldCode, len(invalid))
	for field, rule := range invalid {
		code, ok := fieldCodes[rule]
		if !ok {
			code = FieldInvalid
		}
		out[field] = code
	}
	return out
}
