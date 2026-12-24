package e2e

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	changeNote = "Lưu ý sau khi đổi: "
	notedLimit = 350
)

// notesStarting are the notes about a change by hand that begin like this.
func notesStarting(notes []string, start string) []string {
	return slices.DeleteFunc(slices.Clone(notes), func(note string) bool { return !strings.HasPrefix(note, changeNote+start) })
}

func otherWay(t *testing.T, app *testApp, who planUser, planID string, day, seq int, mode string) travelPlan {
	t.Helper()
	return read[travelPlan](t, expect(t, call(t, app, who.asFriend(), http.MethodPost, "/trips/"+who.tripID+"/plans/"+planID+"/travel",
		map[string]any{"day": day, "seq": seq, "travel_mode": mode}), http.StatusCreated, ""))
}

// TestUC_07_0004_Extra_ASecondChangeKeepsTheLimitsTheAINoted: a copy is judged with the limits the plan was solved with.
func TestUC_07_0004_Extra_ASecondChangeKeepsTheLimitsTheAINoted(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "limit-copy", "Hà")
	worker.answerWithRide(hotelOf(t, app, "Hà Nội"), "car")
	plan := suggestedTravel(t, app, leader, map[string]any{"days": 1, "budget_vnd": 1500000, "start_date": tripDate(10)})
	// Far below any pace limit, as a noted condition leaves it, and above the day as solved.
	require.NoError(t, app.DB.Exec(`UPDATE itinerary_plans SET input_snapshot = jsonb_set(input_snapshot, ARRAY['party','fatigue_limit',CAST(? AS text)], to_jsonb(CAST(? AS numeric)))
		WHERE itinerary_id = ?`, leader.id, notedLimit, plan.ID).Error)

	walked := otherWay(t, app, leader, plan.ID, 1, 3, "walk")
	require.Len(t, notesStarting(walked.Notes, "Ngày 1 quá sức"), 1, walked.Notes)
	again := otherWay(t, app, leader, walked.ID, 1, 1, "car")
	assert.Len(t, notesStarting(again.Notes, "Ngày 1 quá sức"), 1, again.Notes)
}
