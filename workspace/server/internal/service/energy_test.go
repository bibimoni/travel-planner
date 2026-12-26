package service

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// fixedEnergy answers for the plan service in the adjustment tests.
type fixedEnergy DayEnergy

func (e fixedEnergy) DayEnergy(context.Context, model.Plan) (DayEnergy, error) {
	return DayEnergy(e), nil
}

// The worker's checker test reads the same day and finds the same member over (F7).
func TestGoAndTheCheckerAgreeOnTheEnergyOfADay(t *testing.T) {
	raw, err := os.ReadFile("../../../worker/tests/data/energy_day.json")
	require.NoError(t, err)
	var fixture struct {
		Instance struct {
			Party  solverParty   `json:"party"`
			Travel solverTravel  `json:"travel"`
			Places []solverPlace `json:"places"`
		} `json:"instance"`
		Output SolveOutput `json:"output"`
	}
	require.NoError(t, json.Unmarshal(raw, &fixture))

	d := InstanceDefaults{MealKinds: []string{"meal"}, ModeActivityCodes: map[string]string{"walk": "walk"}}
	// MET − 1 kcal a minute for the 60 kg body.
	energy := DayEnergy{METs: map[string]float64{"walk": fixture.Instance.Travel.Modes["walk"].FatiguePerMin + 1}}
	for _, place := range fixture.Instance.Places {
		stored := Place{PlaceID: place.ID, Kind: "poi", Fatigue: place.Fatigue}
		if place.Recovers {
			stored.PlaceKind, stored.Fatigue, d.MealCreditKcal = "meal", 0, -place.Fatigue
		}
		energy.Places = append(energy.Places, stored)
	}
	for _, member := range fixture.Instance.Party.Members {
		energy.Limits = append(energy.Limits, fixture.Instance.Party.FatigueLimit[member.ID])
	}
	solved := fixture.Output.Plans[0].Days[0]
	day, from := model.PlanDay{Day: 1}, solved.StartBase
	leg := func(to, mode string) *model.TravelLeg {
		minutes := fixture.Instance.Travel.Matrix[mode][from+"|"+to]
		from = to
		return &model.TravelLeg{Mode: mode, Minutes: minutes}
	}
	for _, visit := range solved.Visits {
		day.Items = append(day.Items, model.ItineraryItem{PlaceID: visit.PlaceID, Travel: leg(visit.PlaceID, visit.Travel.Mode)})
	}
	day.Return = leg(solved.EndBase, solved.ReturnTravel.Mode)

	assert.Equal(t, 1, d.overLimit(day, energy))
}

func TestAChangeByHandWarnsWhenItMakesADayTooTiring(t *testing.T) {
	s, places, _ := legTestChanges(t)
	// Ten kcal a minute on foot and one by car: the ride to A on foot takes the second member over.
	energy := fixedEnergy{METs: map[string]float64{"walk": 11, "car": 2}, Limits: []float64{5000, 200}}
	s.(*adjustmentService).energy = energy
	s.(*adjustmentService).config.Travel.ModeActivityCodes = map[string]string{"walk": "walk", "car": "car"}
	warnings := func(plan model.Plan) (found []string) {
		for _, note := range plan.Notes {
			if strings.Contains(note, "quá sức") {
				found = append(found, note)
			}
		}
		return found
	}
	warned := []string{changeWarningPrefix + "Ngày 1 quá sức với 1 người trong nhóm."}

	walked, err := s.Retravel(t.Context(), legTestPlan("car"), places, model.AdjustmentChoice{Day: 1, Seq: 1, Mode: "walk"})
	require.NoError(t, err)
	assert.Equal(t, warned, warnings(walked.Plan), "before chốt")
	assert.Contains(t, walked.Changes, model.AdjustmentChange{Kind: model.AdjustWarning, Text: "Ngày 1 quá sức với 1 người trong nhóm"})

	proposed, err := s.Alternative(t.Context(), legTestPlan("car"), places,
		model.AdjustmentChoice{Kind: model.AdjustTravel, Day: 1, Seq: 1, Mode: "walk"}, at("07:00"))
	require.NoError(t, err)
	assert.Equal(t, warned, warnings(proposed.Plan), "in a đề xuất")

	again, err := s.Retravel(t.Context(), walked.Plan, places, model.AdjustmentChoice{Day: 1, Seq: 2, Mode: "walk"})
	require.NoError(t, err)
	assert.Equal(t, warned, warnings(again.Plan), "the day stays warned after another change")

	already := legTestPlan("walk")
	quiet, err := s.Retravel(t.Context(), already, places, model.AdjustmentChoice{Day: 1, Seq: 1, Mode: "car"})
	require.NoError(t, err)
	assert.Empty(t, warnings(quiet.Plan), "a day already over before the change stays quiet")
}
