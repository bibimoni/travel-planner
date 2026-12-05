package response

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestEveryKindHasAStatus(t *testing.T) {
	kinds := []model.Kind{model.KindMalformed, model.KindInvalid, model.KindUnauthenticated, model.KindForbidden,
		model.KindNotFound, model.KindConflict, model.KindUnavailable, model.KindRateLimited, model.KindInternal}
	for _, k := range kinds {
		assert.Contains(t, statusOf, k)
	}
}

func TestClientError(t *testing.T) {
	e, _ := clientError(fmt.Errorf("trip x: %w", model.ErrTripNotFound))
	assert.Equal(t, model.ErrTripNotFound, e, "wrapped specific error keeps its own code")
	assert.ErrorIs(t, model.ErrTripNotFound, model.ErrNotFound, "specific error still matches its kind")

	e, fields := clientError(fmt.Errorf("create trip: %w", model.InvalidFields{"name": model.RuleRequired}))
	assert.Equal(t, model.ErrInvalidInput, e)
	assert.Equal(t, model.InvalidFields{"name": model.RuleRequired}, fields)

	e, _ = clientError(errors.New("db down"))
	assert.Equal(t, model.ErrInternal, e)

	e, _ = clientError(model.ErrRateLimited)
	assert.Equal(t, "RATE_LIMITED", e.Code)
	assert.Equal(t, "Bạn thử lại sau vài phút", e.Message)
	assert.Equal(t, http.StatusTooManyRequests, statusOf[e.Kind])
}
