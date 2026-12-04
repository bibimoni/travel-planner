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
	var fields model.InvalidFields
	if errors.As(err, &fields) {
		return model.ErrInvalidInput, fields
	}
	var e *model.Error
	if errors.As(err, &e) {
		return e, nil
	}
	return model.ErrInternal, nil
}
