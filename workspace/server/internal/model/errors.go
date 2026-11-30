package model

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Error kinds; response/errors.go maps each error to a client code and message.
var (
	ErrMalformed       = errors.New("malformed request")
	ErrInvalidInput    = errors.New("invalid input")
	ErrUnauthenticated = errors.New("unauthenticated")
	ErrForbidden       = errors.New("forbidden")
	ErrNotFound        = errors.New("not found")
	ErrConflict        = errors.New("conflict")
	ErrUnavailable     = errors.New("unavailable")
)

var ErrTripNotFound = fmt.Errorf("%w: trip", ErrNotFound)

// Rule names the validation rule a field broke.
type Rule string

const (
	RuleRequired   Rule = "required"
	RuleTooLong    Rule = "too_long"
	RuleTooShort   Rule = "too_short"
	RuleFormat     Rule = "format"
	RuleType       Rule = "type"
	RuleNotAllowed Rule = "not_allowed"
	RuleInvalid    Rule = "invalid"
)

// InvalidFields maps a field's JSON name to the rule it broke; it is an ErrInvalidInput.
type InvalidFields map[string]Rule

func (f InvalidFields) Error() string {
	parts := make([]string, 0, len(f))
	for field, rule := range f {
		parts = append(parts, field+"="+string(rule))
	}
	sort.Strings(parts)
	return "invalid input: " + strings.Join(parts, ", ")
}

func (InvalidFields) Is(target error) bool { return target == ErrInvalidInput }
