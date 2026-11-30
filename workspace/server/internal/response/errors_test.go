package response

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestCatalogOrderAndUniqueCodes(t *testing.T) {
	seen := map[Code]bool{}
	for _, e := range catalog {
		assert.Equal(t, e.out, lookup(fmt.Errorf("wrapped: %w", e.err)), "%v is shadowed by an earlier, more general entry", e.err)
		assert.False(t, seen[e.out.code], "duplicate code %s", e.out.code)
		seen[e.out.code] = true
	}
	assert.Equal(t, internalError, lookup(errors.New("db down")))
}

func TestFieldErrors(t *testing.T) {
	rules := []model.Rule{model.RuleRequired, model.RuleTooLong, model.RuleTooShort, model.RuleFormat, model.RuleType, model.RuleNotAllowed, model.RuleInvalid}
	for _, r := range rules {
		assert.Contains(t, fieldCodes, r, "rule %s has no field code", r)
	}
	err := fmt.Errorf("create trip: %w", model.InvalidFields{"name": model.RuleRequired})
	assert.Equal(t, CodeInvalidInput, lookup(err).code)
	assert.Equal(t, map[string]FieldCode{"name": FieldRequired}, fieldErrors(err))
	assert.Nil(t, fieldErrors(model.ErrNotFound))
}
