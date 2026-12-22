package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// A two-day plan: the solver numbers minutes from midnight of the trip's first date, so
// day 1 08:00 is 480 and day 2 08:00 is 1920 — the same clock time a day later.
func TestTimestampsPlaceTwoDaysOnTheTripsDates(t *testing.T) {
	startDate := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	plan := SolvedPlan{Days: []SolvedDay{
		{Day: 1, StartBase: "base", EndBase: "base", Visits: []SolvedVisit{
			{PlaceID: "poi_a", Offset: 15, Arrive: 495, Start: 495, Depart: 555},
			{PlaceID: "poi_b", Offset: 90, Arrive: 570, Start: 570, Depart: 615},
		}},
		{Day: 2, StartBase: "base", EndBase: "base", Visits: []SolvedVisit{
			{PlaceID: "poi_c", Offset: 0, Arrive: 1920, Start: 1920, Depart: 1980},
		}},
	}}
	days, err := timestamps(startDate, []SolvedPlan{plan})
	require.NoError(t, err)
	require.Len(t, days, 2)
	require.Len(t, days[0].Items, 2)
	require.Len(t, days[1].Items, 1)

	// Asia/Ho_Chi_Minh is UTC+7 all year, so 08:15 local is 01:15 UTC.
	assert.Equal(t, time.Date(2026, 12, 20, 1, 15, 0, 0, time.UTC), days[0].Items[0].ArriveAt.UTC())
	assert.Equal(t, time.Date(2026, 12, 20, 2, 30, 0, 0, time.UTC), days[0].Items[1].ArriveAt.UTC(),
		"minute 570 is 09:30 local")
	assert.Equal(t, time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC), days[1].Items[0].ArriveAt.UTC(),
		"day 2 08:00 is a day after day 1 08:00")

	// Read back in the trip's own zone, the wall clock is what a member sees.
	location, err := time.LoadLocation(TripTimeZone)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-20 08:15", days[0].Items[0].ArriveAt.In(location).Format("2006-01-02 15:04"))
	assert.Equal(t, "2026-12-20 08:15", days[0].Items[0].ArriveAt.In(location).Format("2006-01-02 15:04"))
	assert.Equal(t, "2026-12-21 08:00", days[1].Items[0].ArriveAt.In(location).Format("2006-01-02 15:04"))

	// The days and stops keep the solver's order.
	assert.Equal(t, 1, days[0].Day)
	assert.Equal(t, 2, days[1].Day)
	assert.Equal(t, 1, days[0].Items[0].SeqNo)
	assert.Equal(t, 2, days[0].Items[1].SeqNo)
}

// The solver works in real-valued minutes; a timestamp is whole seconds.
func TestTimestampsRoundToWholeSeconds(t *testing.T) {
	startDate := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	plan := SolvedPlan{Days: []SolvedDay{{Day: 1, Visits: []SolvedVisit{
		{PlaceID: "poi_a", Arrive: 495.25, Depart: 495.75},
	}}}}
	days, err := timestamps(startDate, []SolvedPlan{plan})
	require.NoError(t, err)
	require.Len(t, days[0].Items, 1)
	assert.Equal(t, 15*time.Second, days[0].Items[0].ArriveAt.UTC().Sub(
		time.Date(2026, 12, 20, 1, 15, 0, 0, time.UTC)))
	assert.Equal(t, 45*time.Second, days[0].Items[0].DepartAt.UTC().Sub(
		time.Date(2026, 12, 20, 1, 15, 0, 0, time.UTC)))
}

// The trip's dates come from the instance snapshot's provenance, so a collector on another
// replica places the times exactly as the replica that queued them would.
func TestDecodeInstanceReadsTheSnapshotDates(t *testing.T) {
	raw := []byte(`{"schema":"spip-instance/1","config":{"day_start_abs":[480,1920]},
		"provenance":{"start_date":"2026-12-20","timezone":"Asia/Ho_Chi_Minh"}}`)
	decoded, err := decodeInstance(raw)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-20", decoded.StartDate.Format(time.DateOnly))
	assert.Equal(t, int64(480), decoded.DayStartMinute)

	_, err = decodeInstance([]byte(`{"schema":"spip-instance/1"}`))
	assert.ErrorIs(t, err, errNoPlanDates)
}

func TestDayOfPlanFollowsTheVietnamDate(t *testing.T) {
	plan := model.Plan{StartDate: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}
	// Midnight in Vietnam is 17:00 UTC of the day before.
	for now, want := range map[string]int{
		"2026-12-30T16:59:59Z": 0, "2026-12-30T17:00:00Z": 1, "2026-12-31T16:59:59Z": 1,
		"2026-12-31T17:00:00Z": 2, "2027-01-01T16:59:59Z": 2, "2027-01-01T17:00:00Z": 0,
	} {
		instant, err := time.Parse(time.RFC3339, now)
		require.NoError(t, err)
		day, err := DayOfPlan(plan, instant)
		require.NoError(t, err)
		assert.Equal(t, want, day, now)
	}
}
