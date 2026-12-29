package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func onDay(day, hour, minute int) time.Time {
	return time.Date(2026, 12, day, hour, minute, 0, 0, tripLocation)
}

// restPlan has A 09:10-10:10, B 10:20-11:20 and C 11:30-12:30 on 20 December, D and E on the 21st; ten minutes a way.
func restPlan() model.Plan {
	stop := func(day, seq int, id string, arrive time.Time) model.ItineraryItem {
		return model.ItineraryItem{DayNo: day, SeqNo: seq, PlaceID: id, PlaceName: id, ArriveAt: arrive, DepartAt: arrive.Add(time.Hour),
			Travel: &model.TravelLeg{Mode: "walk", Minutes: 10}}
	}
	back := &model.TravelLeg{Mode: "walk", Minutes: 10}
	return model.Plan{ID: "plan", StartDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
		Days: []model.PlanDay{
			{Day: 1, StartBase: "hotel", EndBase: "hotel", Return: back, Items: []model.ItineraryItem{
				stop(1, 1, "A", onDay(20, 9, 10)), stop(1, 2, "B", onDay(20, 10, 20)), stop(1, 3, "C", onDay(20, 11, 30))}},
			{Day: 2, StartBase: "hotel", EndBase: "hotel", Return: back, Items: []model.ItineraryItem{
				stop(2, 1, "D", onDay(21, 9, 10)), stop(2, 2, "E", onDay(21, 10, 20))}},
		}}
}

func TestTheRestBeginsAfterWhatTheGroupAlreadyLeavesFor(t *testing.T) {
	s := &adjustmentService{config: AdjustmentConfig{ReplanLead: 30 * time.Minute, Travel: InstanceDefaults{DayStartMinute: 480, DayEndMinute: 1200}}}
	for name, tc := range map[string]struct {
		now      time.Time
		from, to int
		wantFrom int
		done     []string
		leave    time.Time
	}{
		"days before":              {onDay(18, 9, 0), 0, 0, 1, nil, time.Time{}},
		"before the first way":     {onDay(20, 8, 0), 0, 0, 1, nil, onDay(20, 8, 30)},
		"on the way to A":          {onDay(20, 9, 5), 0, 0, 1, []string{"A"}, onDay(20, 10, 10)},
		"B starts within the lead": {onDay(20, 9, 41), 0, 0, 1, []string{"A", "B"}, onDay(20, 11, 20)},
		"seconds round up":         {onDay(20, 13, 0).Add(time.Second), 0, 0, 1, []string{"A", "B", "C"}, onDay(20, 13, 31)},
		"too late today":           {onDay(20, 19, 40), 0, 0, 2, nil, time.Time{}},
		"from tomorrow":            {onDay(20, 9, 5), 2, 0, 2, nil, time.Time{}},
		"a day that is over":       {onDay(21, 8, 0), 1, 0, 2, nil, onDay(21, 8, 30)},
	} {
		t.Run(name, func(t *testing.T) {
			part, err := s.Rest(restPlan(), tc.from, tc.to, tc.now)
			require.NoError(t, err)
			assert.Equal(t, []int{tc.wantFrom, 2}, []int{part.From, part.To})
			var done []string
			for _, stop := range part.Rest.Done {
				done = append(done, stop.PlaceID)
			}
			assert.Equal(t, tc.done, done)
			assert.True(t, tc.leave.Equal(part.Rest.Leave), part.Rest.Leave)
		})
	}
	for name, now := range map[string]time.Time{"the last evening": onDay(21, 19, 45), "after the trip": onDay(23, 9, 0)} {
		_, err := s.Rest(restPlan(), 0, 0, now)
		assert.ErrorIs(t, err, model.ErrNothingAhead, name)
	}
	_, err := s.Rest(restPlan(), 0, 1, onDay(21, 8, 0))
	assert.ErrorIs(t, err, model.ErrNothingAhead, "only days that are over")
}

func TestTheRestJoinsTheDayThatHadBegun(t *testing.T) {
	plan := restPlan()
	part := PlanPart{Plan: plan, From: 1, To: 2, Rest: &RestOfTrip{Done: plan.Days[0].Items[:1], Leave: onDay(20, 10, 10)}}
	members := []model.PlanMember{{UserID: "m", MustVisit: []string{"C", "gone"}}}
	kept := KeptDays{From: 1, Days: []model.PlanDay{{Day: 1, StartBase: "hotel", Items: part.Rest.Done}}, Rest: part.Rest}
	kept.followPlan(part, members, model.PlanRequest{MustVisit: []string{"A"}})
	assert.Equal(t, []string{"C"}, members[0].MustVisit, "what the nhóm took out does not come back")
	assert.Equal(t, []string{"B", "C", "D", "E"}, members[0].Preferred)
	require.Len(t, kept.Fixed, 1)
	assert.Equal(t, "A", kept.startsAt())

	late := plan.Days[0].Items[2]
	late.SeqNo, late.ArriveAt, late.DepartAt = 1, late.ArriveAt.Add(time.Second), late.DepartAt.Add(time.Second)
	days := kept.join([]model.PlanDay{{Day: 1, StartBase: "A", EndBase: "hotel", Items: []model.ItineraryItem{late}}})
	require.Len(t, days, 1)
	assert.Equal(t, "hotel", days[0].StartBase)
	require.Len(t, days[0].Items, 2)
	assert.Equal(t, []int{1, 2}, []int{days[0].Items[0].SeqNo, days[0].Items[1].SeqNo})
	assert.Equal(t, onDay(20, 11, 30), days[0].Items[1].ArriveAt, "a required stop keeps its time to the second")
}

func TestALaterStartStillReachesARequiredStop(t *testing.T) {
	stop := restPlan().Days[1].Items[0]
	in := InstanceInput{EndBaseFixed: "hotel", Defaults: InstanceDefaults{DayStartMinute: 480, DayEndMinute: 1200},
		Request: model.PlanRequest{Limits: model.PlanLimits{MaxStopsPerDay: 1, DayStart: "09:30"}},
		Kept:    &KeptDays{From: 2, Fixed: []model.ItineraryItem{stop, stop}, Rest: &RestOfTrip{}}}
	assert.InDelta(t, 570, in.dayStart(2, nil), 1e-9)
	assert.Equal(t, 2, in.dayMaxStops(1, 0), "never fewer than the required ones")
	assert.Equal(t, 1, in.dayMaxStops(2, 0))
	in.Kept.Rest = &RestOfTrip{Done: restPlan().Days[0].Items, Leave: onDay(21, 12, 30)}
	assert.InDelta(t, 750, in.dayStart(1, nil), 1e-9, "today goes on from the last stop")
	assert.Equal(t, 2, in.dayMaxStops(1, 0))
	assert.Equal(t, 1, in.dayMaxStops(2, 0))
}

func TestAStopRightAfterARequiredOneIsInTime(t *testing.T) {
	s := &adjustmentService{config: AdjustmentConfig{Travel: legTestDefaults()}}
	from, to := restPlan().Days[1].Items[0], restPlan().Days[1].Items[1]
	roads := RoadTable{Legs: map[RoadKey]RoadLeg{
		{From: from.PlaceID, To: to.PlaceID, Mode: s.config.Travel.roadMode(s.modeTo(to))}: {Minutes: 10, KM: 1},
	}}
	reach := s.reachExactly(roads, from, to)
	assert.True(t, reach.After(from.DepartAt), "the road takes time")
	assert.False(t, s.tooLate(roads, from, to, reach.Add(-1500*time.Millisecond)), "the solver's visit is a second shorter, and times are rounded")
	assert.True(t, s.tooLate(roads, from, to, reach.Add(-3*time.Second)))
}

// Once the nhóm has to leave the hotel for its flight, that điểm đến has no time left to plan.
func TestTheRestBeginsInTheNextCityOnceTheGroupLeavesForIt(t *testing.T) {
	s := &adjustmentService{config: AdjustmentConfig{ReplanLead: 30 * time.Minute, Travel: InstanceDefaults{DayStartMinute: 480, DayEndMinute: 1200,
		Outline: OutlineRules{Transfers: map[string]TransferTimes{"flight": {BeforeMinutes: 135, AfterMinutes: 75}}}}}}
	plan := restPlan()
	depart, arrive := onDay(20, 18, 0), onDay(20, 19, 30)
	plan.Outline = &model.Outline{StartDate: plan.StartDate, Stays: []model.Stay{{DestinationID: "hn", Days: 1}, {DestinationID: "dn", Days: 1}},
		Transfers: []model.Transfer{{FromID: "hn", ToID: "dn", Mode: "flight", DepartAt: &depart, ArriveAt: &arrive}}}
	for now, from := range map[time.Time]int{onDay(20, 14, 0): 1, onDay(20, 15, 20): 2, onDay(20, 17, 0): 2} {
		part, err := s.Rest(plan, 0, 0, now)
		require.NoError(t, err)
		assert.Equal(t, from, part.From, now)
		assert.Equal(t, from == 2, part.Rest.Leave.IsZero(), now)
	}
}

func TestARestThatAddsNoStopLeavesTheWayBackAsPlanned(t *testing.T) {
	plan := restPlan()
	ride := &model.TravelLeg{Mode: "car", Minutes: 10}
	plan.Days[0].Return = ride
	part := PlanPart{Plan: plan, From: 1, To: 2, Rest: &RestOfTrip{Done: plan.Days[0].Items, Leave: onDay(20, 13, 0)}}
	kept, err := part.keep(&model.PlanRequest{BudgetVND: 10_000_000}, 2, 0)
	require.NoError(t, err)

	days := kept.join([]model.PlanDay{{Day: 1, StartBase: "C", EndBase: "hotel", Return: &model.TravelLeg{Mode: "walk", Minutes: 40}}})
	require.Len(t, days, 1)
	assert.Equal(t, ride, days[0].Return)
	assert.Len(t, days[0].Items, 3)
}
