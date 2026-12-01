package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestMemberRoleAtLeast(t *testing.T) {
	assert.True(t, model.MemberLeader.AtLeast(model.MemberDeputy))
	assert.True(t, model.MemberDeputy.AtLeast(model.MemberDeputy))
	assert.True(t, model.MemberDeputy.AtLeast(model.MemberTraveler))
	assert.False(t, model.MemberTraveler.AtLeast(model.MemberDeputy))
	assert.False(t, model.MemberRole("").AtLeast(model.MemberTraveler), "unknown role has no powers")
}
