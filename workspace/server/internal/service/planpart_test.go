package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func partTestPlan() model.Plan {
	stop := func(day int, id string) model.PlanDay {
		return model.PlanDay{Day: day, EndBase: "hotel", Return: &model.TravelLeg{Mode: "car", FareHighVND: 20000}, Items: []model.ItineraryItem{
			{DayNo: day, SeqNo: 1, PlaceID: id, EstCostVND: 50000, Travel: &model.TravelLeg{Mode: "car", FareHighVND: 30000}}}}
	}
	// Day 3 has no stop, so the stored phương án does not list it.
	return model.Plan{StartDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC),
		Days: []model.PlanDay{stop(1, "a"), stop(2, "b"), stop(4, "d")}, Notes: []string{longWalkNote}}
}

func TestKeptDaysArePaidFirstAndPutBack(t *testing.T) {
	request := model.PlanRequest{BudgetVND: 2000000, MustVisit: []string{"a", "new"}}
	kept, err := PlanPart{Plan: partTestPlan(), From: 2, To: 2}.keep(&request, 3, 100000)
	require.NoError(t, err)
	// Two fees for three people, two pairs of rides, three nights: the day without a stop has one too.
	assert.EqualValues(t, 2*50000*3+2*50000+3*100000, kept.CostVND)
	assert.EqualValues(t, 2000000-kept.CostVND, request.BudgetVND)
	assert.Contains(t, kept.Notes, longWalkNote)

	_, members := kept.withoutVisited(nil, []model.PlanMember{{MustVisit: []string{"d", "b"}, Preferred: []string{"a"}}}, &request)
	assert.Equal(t, []string{"new"}, request.MustVisit)
	assert.Equal(t, []string{"b"}, members[0].MustVisit, "a required place of the replaced day has to come again")
	assert.Empty(t, members[0].Preferred)

	days := kept.join([]model.PlanDay{{Day: 1, Items: []model.ItineraryItem{{DayNo: 1, SeqNo: 1, PlaceID: "new"}}}})
	require.Len(t, days, 3)
	assert.Equal(t, partTestPlan().Days[0], days[0])
	assert.Equal(t, []int{2, 2}, []int{days[1].Day, days[1].Items[0].DayNo})
	assert.Equal(t, partTestPlan().Days[2], days[2])

	request.BudgetVND = kept.CostVND
	_, err = PlanPart{Plan: partTestPlan(), From: 2, To: 2}.keep(&request, 3, 100000)
	var infeasible *model.InfeasiblePlan
	assert.ErrorAs(t, err, &infeasible)
}

// A chặng of a kept day that gets dearer counts against the budget of the whole phương án.
func TestOverBudgetSeesTheKeptDays(t *testing.T) {
	request := model.PlanRequest{BudgetVND: 1000000}
	kept, err := PlanPart{Plan: partTestPlan(), From: 2, To: 2}.keep(&request, 1, 0)
	require.NoError(t, err)
	snapshot, err := json.Marshal(map[string]any{
		"config":     map[string]any{"day_start_abs": []float64{480}, "money_budget": request.BudgetVND / 1000},
		"provenance": map[string]any{"start_date": "2026-12-21", "money_unit_vnd": 1000, "kept": kept},
	})
	require.NoError(t, err)
	output, err := json.Marshal(SolveOutput{Plans: []SolvedPlan{{
		Days:      []SolvedDay{{Day: 1, Visits: []SolvedVisit{{PlaceID: "new", Arrive: 500, Depart: 560}}}},
		Objective: SolvedObjective{Money: float64(request.BudgetVND / 1000), MoneyUnitVND: 1000},
	}}})
	require.NoError(t, err)
	changed := model.Plan{Days: kept.join([]model.PlanDay{{Day: 1, Items: []model.ItineraryItem{{PlaceID: "new"}}}})}
	over, err := overBudget(snapshot, output, changed)
	require.NoError(t, err)
	assert.Zero(t, over)
	dearer := *changed.Days[2].Return
	dearer.FareHighVND += 70000
	changed.Days[2].Return = &dearer
	over, err = overBudget(snapshot, output, changed)
	require.NoError(t, err)
	assert.EqualValues(t, 70000, over)
}

func TestHoursTextGroupsDays(t *testing.T) {
	place := Place{HoursState: model.PlaceFactOSM}
	for day := 1; day < 7; day++ {
		place.WeekdayWindows[day] = []Window{{Open: 480, Close: 690}, {Open: 810, Close: 1020}}
	}
	assert.Equal(t, "T2 đóng cửa; T3–CN 08:00–11:30, 13:30–17:00", hoursText(place))
	assert.Equal(t, model.HoursUnknownNote, hoursText(Place{HoursState: model.PlaceFactUnknown}))
}
