package usecase

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestSharedOnlyHidesPrivateFields(t *testing.T) {
	budget := int64(5)
	out := sharedOnly(model.PersonalRequirement{BudgetMax: &budget, Constraints: "riêng", Condition: "riêng",
		SharedFields: []string{"budget_max"}})
	assert.Equal(t, &budget, out.BudgetMax)
	assert.Empty(t, out.Constraints)
	assert.Empty(t, out.Condition)
}
