package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVisibleToHidesWhatOthersKeptPrivate(t *testing.T) {
	member := func(id string, shared ...string) PlanParameterMember {
		return PlanParameterMember{UserID: id, SharedFields: shared,
			Fields: map[string]PlanParameterValue{"avoid": {}},
			Notes:  []PlanParameterNote{{Field: "constraints"}, {Field: "condition"}, {Field: "preference"}}}
	}
	all := PlanParameters{Members: []PlanParameterMember{member("me"), member("other", "constraints")}}

	seen := all.VisibleTo("me")

	assert.Len(t, seen.Members[0].Notes, 3)
	assert.Equal(t, []PlanParameterNote{{Field: "constraints"}}, seen.Members[1].Notes)
	assert.Empty(t, seen.Members[1].Fields)
	assert.Len(t, all.Members[1].Notes, 3, "the planner's copy is untouched")
}
