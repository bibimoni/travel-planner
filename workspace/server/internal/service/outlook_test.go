package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestOutlookOfASlowRoad(t *testing.T) {
	for name, tc := range map[string]struct {
		minutes  float64
		closes   int
		visitEnd string
		required []string
		want     []string
	}{
		"made up for by a shorter visit": {minutes: 19, closes: 1000, want: nil},
		"late but not worth a word":      {minutes: 39, closes: 1000, want: nil},
		"more than half an hour late":    {minutes: 45, closes: 1000, want: []string{"late B"}},
		"a required place further on":    {minutes: 45, closes: 1000, required: []string{"C"}, want: []string{"late B", "late C urgent"}},
		"closed by then":                 {minutes: 30, closes: 680, want: []string{"unfit B"}},
	} {
		t.Run(name, func(t *testing.T) {
			changes, places, _ := legTestChanges(t)
			service := changes.(*adjustmentService)
			service.config.Outlook = OutlookRules{LateAfter: 30 * time.Minute, IgnoreDelay: 10 * time.Minute, OutdoorTag: "outdoor"}
			for day := range places[2].WeekdayWindows {
				places[2].WeekdayWindows[day] = []Window{{Open: 480, Close: tc.closes}}
			}
			plan := legTestPlan("car")
			plan.EndDate = plan.StartDate

			leg, due, err := service.NextLeg(t.Context(), plan, places, at("09:50"), 20*time.Minute)
			require.NoError(t, err)
			require.True(t, due)
			assert.Equal(t, []any{1, at("10:00"), 9.0}, []any{leg.Item, leg.Leave, leg.Minutes})
			_, due, err = service.NextLeg(t.Context(), plan, places, at("09:30"), 20*time.Minute)
			require.NoError(t, err)
			assert.False(t, due)
			leg.Minutes, leg.Live = tc.minutes, true
			problems, err := service.Outlook(t.Context(), plan, places, tc.required, 1, &leg, at("09:50"))
			require.NoError(t, err)

			var found []string
			for _, problem := range problems {
				text := string(problem.Kind) + " " + problem.PlaceID
				if problem.Urgent {
					text += " urgent"
				}
				found = append(found, text)
				assert.Equal(t, model.FromTraffic, problem.Source)
			}
			assert.Equal(t, tc.want, found)
		})
	}
}

func TestOutlookWarnsOfTheDarkOutdoors(t *testing.T) {
	for tag, want := range map[string]int{"outdoor": 1, "indoor": 0} {
		changes, places, _ := legTestChanges(t)
		service := changes.(*adjustmentService)
		service.config.Outlook = OutlookRules{LateAfter: 30 * time.Minute, IgnoreDelay: 10 * time.Minute, OutdoorTag: "outdoor"}
		service.config.Travel.PlaceTagRules = []PlaceTagRule{{Tag: tag, Categories: []string{"leisure"}}}
		places[2].Category = "leisure"
		for day := range places[2].WeekdayWindows {
			places[2].WeekdayWindows[day] = []Window{{Open: 480, Close: 1320}}
		}
		plan := legTestPlan("car")
		plan.EndDate = plan.StartDate
		plan.Days[0].Items = plan.Days[0].Items[:2]
		stop := &plan.Days[0].Items[1]
		plan.Days[0].Items[0].ArriveAt, plan.Days[0].Items[0].DepartAt = at("15:00"), at("16:00")
		stop.Lat, stop.Lon, stop.ArriveAt, stop.DepartAt = 21, 105.8, at("16:10"), at("17:10")

		problems, err := service.Outlook(t.Context(), plan, places, nil, 1, &LegAhead{Day: 1, ToPlaceID: stop.PlaceID, Mode: "car", Leave: at("16:00"), Minutes: 30, Live: true}, at("15:50"))

		require.NoError(t, err)
		assert.Len(t, problems, want, tag)
	}
}

// Open-Meteo gives 06:30 and 17:22 for Hà Nội on this day.
func TestSunTimes(t *testing.T) {
	noon, err := time.Parse(time.RFC3339, "2026-12-24T12:00:00+07:00")
	require.NoError(t, err)

	sunrise, sunset := sunTimes(noon, 20.98, 105.79)

	assert.WithinDuration(t, noon.Add(-5*time.Hour-30*time.Minute), sunrise, 90*time.Second)
	assert.WithinDuration(t, noon.Add(5*time.Hour+22*time.Minute), sunset, 90*time.Second)
}
