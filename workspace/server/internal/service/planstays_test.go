package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func twoStays() PlanPart {
	outline := model.Outline{StartDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Stays:     []model.Stay{{DestinationID: "hn", Destination: "Hà Nội", Days: 2}, {DestinationID: "dn", Destination: "Đà Nẵng", Days: 2, Failed: "hết giờ"}},
		Transfers: []model.Transfer{{FromID: "hn", ToID: "dn", Mode: "flight"}}}
	return PlanPart{Plan: model.Plan{ID: "plan", StartDate: outline.StartDate, EndDate: outline.EndDate(), Outline: &outline}, From: 2, To: 3}
}

func TestAStayStaysFailedUntilAllOfItsDaysArePlanned(t *testing.T) {
	s := &planService{config: PlanConfig{Defaults: InstanceDefaults{DayStartMinute: 480, DayEndMinute: 1200}}}
	for to, failed := range map[int]string{3: "hết giờ", 4: ""} {
		whole := twoStays()
		whole.To = to
		stays := staysOf(whole)
		for _, stay := range stays {
			stay.plans = []model.Plan{{Days: []model.PlanDay{{Day: stay.part.From}}}}
		}
		assert.Equal(t, failed, s.joined(whole, stays, 0, 2).Outline.Stays[1].Failed, to)
	}
}

// A đề xuất with a stay missing would empty days of the trip, so nothing is made and the member can try again.
func TestARestIsNeverPlannedByHalves(t *testing.T) {
	whole := twoStays()
	stays := staysOf(whole)
	stays[0].plans, stays[1].err = []model.Plan{{}}, context.DeadlineExceeded
	s := &planService{config: PlanConfig{Defaults: InstanceDefaults{DayStartMinute: 480, DayEndMinute: 1200}}}
	_, err := s.joinStays(context.Background(), SuggestParams{}, whole, stays, make([]model.PlanMember, 2))
	var late *model.SolverNotFoundInTime
	require.ErrorAs(t, err, &late)
	assert.Contains(t, late.Detail, "Đà Nẵng")
	assert.Contains(t, late.Detail, "không đổi; hãy thử lại")

	// Both answered, but the second visits what a kept day already has.
	stop := model.ItineraryItem{PlaceID: "A", PlaceName: "A"}
	whole.Plan.Days = []model.PlanDay{{Day: 1, Items: []model.ItineraryItem{stop}}}
	stays = staysOf(whole)
	stays[0].plans, stays[1].plans = []model.Plan{{}}, []model.Plan{{Days: []model.PlanDay{{Day: 3, Items: []model.ItineraryItem{stop}}}}}
	_, err = s.joinStays(context.Background(), SuggestParams{}, whole, stays, make([]model.PlanMember, 2))
	require.ErrorIs(t, err, model.ErrNoFeasiblePlan)
	assert.ErrorContains(t, err, "đã có ở một ngày khác")
}
