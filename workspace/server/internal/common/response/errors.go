package response

import (
	"errors"
	"net/http"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

var statusOf = map[model.Kind]int{
	model.KindMalformed:        http.StatusBadRequest,
	model.KindInvalid:          http.StatusUnprocessableEntity,
	model.KindUnauthenticated:  http.StatusUnauthorized,
	model.KindForbidden:        http.StatusForbidden,
	model.KindNotFound:         http.StatusNotFound,
	model.KindConflict:         http.StatusConflict,
	model.KindUnavailable:      http.StatusServiceUnavailable,
	model.KindGone:             http.StatusGone,
	model.KindRateLimited:      http.StatusTooManyRequests,
	model.KindFileTooLarge:     http.StatusRequestEntityTooLarge,
	model.KindUnsupportedMedia: http.StatusUnsupportedMediaType,
	model.KindInternal:         http.StatusInternalServerError,
}

// clientError finds the model.Error in err's chain; anything else becomes ErrInternal.
func clientError(err error) (*model.Error, model.InvalidFields) {
	var infeasible *model.InfeasiblePlan
	if errors.As(err, &infeasible) {
		return model.NoFeasiblePlan(infeasible.Detail), nil
	}
	var notFound *model.SolverNotFoundInTime
	if errors.As(err, &notFound) {
		return model.NotFoundInTime(notFound.Detail), nil
	}
	var fields model.InvalidFields
	if errors.As(err, &fields) {
		return model.ErrInvalidInput, fields
	}
	var e *model.Error
	if errors.As(err, &e) {
		return e, nil
	}
	// A domain error that only wraps a cause is answered by its cause, so one code can own
	// a family of reasons (NO_FEASIBLE_PLAN with the solver's own explanation).
	for _, cause := range model.Errors() {
		if errors.Is(err, cause) {
			return cause, nil
		}
	}
	return model.ErrInternal, nil
}
