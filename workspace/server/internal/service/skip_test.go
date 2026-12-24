package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// The nhóm goes back to the city it came from, so skipping the one in between makes one stay of the two.
func TestWithoutStayJoinsTheSameCity(t *testing.T) {
	outline := model.Outline{StartDate: time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC),
		Stays:     []model.Stay{{DestinationID: "hn", Destination: "Hà Nội", Days: 2}, {DestinationID: "dn", Destination: "Đà Nẵng", Days: 1}, {DestinationID: "hn", Destination: "Hà Nội", Days: 2, RestDays: []int{2}}},
		Transfers: []model.Transfer{{Mode: "flight", Code: "VN 181"}, {Mode: "train"}}}
	plan := model.Plan{Outline: &outline}
	for day := 1; day <= 5; day++ {
		plan.Days = append(plan.Days, model.PlanDay{Day: day})
	}
	for choice, want := range map[string]struct {
		days, rest, from, to int
		refused              bool
	}{
		FreeDaysStay:   {days: 5, rest: 5, from: 3, to: 5},
		FreeDaysGoHome: {days: 4, rest: 4, from: 3, to: 4},
		FreeDaysGoOn:   {refused: true},
	} {
		part, refused := InstanceDefaults{Days: 7}.withoutStay(plan, 1, choice)
		if want.refused {
			assert.NotEmpty(t, refused, choice)
			continue
		}
		assert.Empty(t, refused, choice)
		stays := part.Plan.Outline.Stays
		assert.Len(t, stays, 1, choice)
		assert.Equal(t, []any{want.days, []int{want.rest}}, []any{stays[0].Days, stays[0].RestDays}, choice)
		assert.Equal(t, [2]int{want.from, want.to}, [2]int{part.From, part.To}, choice)
		assert.Empty(t, part.Plan.Outline.Transfers, choice)
		assert.Len(t, part.Plan.Outline.Dropped, 1, "only what the nhóm booked has to be changed or cancelled")
	}
	_, refused := InstanceDefaults{Days: 4}.withoutStay(plan, 1, FreeDaysStay)
	assert.Contains(t, refused, "tối đa là 4")
	assert.Len(t, outline.Stays, 3, "the lịch trình in force is not touched")
}
