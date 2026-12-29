package service

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		part, refused := InstanceDefaults{Days: 7, DayStartMinute: 480, DayEndMinute: 1200}.withoutStay(plan, 1, choice)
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
	_, refused := InstanceDefaults{Days: 4, DayStartMinute: 480, DayEndMinute: 1200}.withoutStay(plan, 1, FreeDaysStay)
	assert.Contains(t, refused, "tối đa là 4")
	assert.Len(t, outline.Stays, 3, "the lịch trình in force is not touched")
}

// The new way takes a day and a half, so more than the first day in the next city changes.
func TestWithoutStayPlansUntilTheNewTransferArrives(t *testing.T) {
	d := InstanceDefaults{Days: 7, DayStartMinute: 480, DayEndMinute: 1200, Outline: OutlineRules{
		Transfers: map[string]TransferTimes{"train": {BeforeMinutes: 60, AfterMinutes: 30}},
		Typical:   []TypicalTransfer{{Between: [2]string{"Hà Nội", "TP. Hồ Chí Minh"}, Mode: "train", Minutes: 1500}}}}
	plan := func(lastDays int) model.Plan {
		return model.Plan{Outline: &model.Outline{StartDate: time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC),
			Stays: []model.Stay{{DestinationID: "hn", Destination: "Hà Nội", Days: 2}, {DestinationID: "dn", Destination: "Đà Nẵng", Days: 1},
				{DestinationID: "sg", Destination: "TP. Hồ Chí Minh", Days: lastDays}},
			Transfers: []model.Transfer{{Mode: "train"}, {Mode: "train"}}}}
	}
	for choice, to := range map[string]int{FreeDaysStay: 5, FreeDaysGoOn: 4, FreeDaysGoHome: 5} {
		part, refused := d.withoutStay(plan(3), 1, choice)
		assert.Empty(t, refused, choice)
		assert.Equal(t, [2]int{3, to}, [2]int{part.From, part.To}, choice)
	}
	_, refused := d.withoutStay(plan(1), 1, FreeDaysStay)
	assert.Contains(t, refused, "không còn thời gian ở TP. Hồ Chí Minh")
}

// A day nobody planned again still has to fit the changed khung.
func TestAnUnchangedDayIsCheckedAgainstTheNewTransfer(t *testing.T) {
	s := &adjustmentService{config: AdjustmentConfig{Travel: InstanceDefaults{DayStartMinute: 480, DayEndMinute: 1200}}}
	outline := model.Outline{StartDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Stays:     []model.Stay{{DestinationID: "hn", Destination: "Hà Nội", Days: 1}, {DestinationID: "dn", Destination: "Đà Nẵng", Days: 1}},
		Transfers: []model.Transfer{{FromID: "hn", ToID: "dn", Mode: "flight", TypicalMinutes: 10}}}
	current, changed, later := restPlan(), restPlan(), outline.Clone()
	later.Transfers[0].TypicalMinutes = 300
	current.Outline, changed.Outline = &outline, &later
	assert.Contains(t, strings.Join(s.conflicts(current, changed, tripWays{}, onDay(19, 8, 0)), "; "), "Chưa đến Đà Nẵng")
	current.Outline = &later
	assert.Empty(t, s.conflicts(current, changed, tripWays{}, onDay(19, 8, 0)), "what was so before is no reason to refuse")
}

// A long stay in one city is split in two; the nhóm skips the city, not one half.
func TestSkipLeavesOutBothHalvesOfALongStay(t *testing.T) {
	d := InstanceDefaults{Days: 7, DayStartMinute: 480, DayEndMinute: 1200, Outline: OutlineRules{
		Typical: []TypicalTransfer{{Between: [2]string{"Hà Nội", "TP. Hồ Chí Minh"}, Mode: "flight", Minutes: 130}}}}
	s := &adjustmentService{config: AdjustmentConfig{Travel: d}}
	hanoi, danang := model.Stay{DestinationID: "hn", Destination: "Hà Nội", Days: 1}, model.Stay{DestinationID: "dn", Destination: "Đà Nẵng", Days: 2}
	saigon := model.Stay{DestinationID: "sg", Destination: "TP. Hồ Chí Minh", Days: 1}
	way := func(from, to model.Stay) model.Transfer {
		return model.Transfer{FromID: from.DestinationID, From: from.Destination, ToID: to.DestinationID, To: to.Destination, Mode: "flight", Code: "VN"}
	}
	inside := func(stay model.Stay) model.Transfer {
		return model.Transfer{FromID: stay.DestinationID, ToID: stay.DestinationID}
	}
	plan := model.Plan{Outline: &model.Outline{StartDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Stays:     []model.Stay{hanoi, danang, danang, saigon, saigon},
		Transfers: []model.Transfer{way(hanoi, danang), inside(danang), way(danang, saigon), inside(saigon)}}}
	part, options, err := s.Skip(plan, nil, "dn", FreeDaysGoHome, onDay(20, 9, 0))
	require.NoError(t, err)
	assert.Len(t, options, 3)
	outline := part.Plan.Outline
	assert.Equal(t, []model.Stay{hanoi, saigon, saigon}, outline.Stays)
	assert.Len(t, outline.Dropped, 2)
	require.Len(t, outline.Transfers, 2)
	assert.Equal(t, []any{"Hà Nội", "TP. Hồ Chí Minh", 130}, []any{outline.Transfers[0].From, outline.Transfers[0].To, outline.Transfers[0].TypicalMinutes})
	assert.True(t, outline.Transfers[1].None())
	assert.Equal(t, [2]int{2, 3}, [2]int{part.From, part.To})
	_, _, err = s.Skip(plan, nil, "dn", FreeDaysGoHome, onDay(22, 9, 0))
	assert.ErrorIs(t, err, model.ErrStayNotAhead, "the nhóm is in the first half")
}
