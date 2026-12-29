package e2e

import (
	"fmt"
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

// TestUC_07_0004_Extra_AChangeKeepsTheWarningsOfOtherDays: only the changed day is judged again.
func TestUC_07_0004_Extra_AChangeKeepsTheWarningsOfOtherDays(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "other-days", "Hà")
	far := []string{placeIDNamed(t, app, "Bảo tàng Hà Nội"), placeIDNamed(t, app, "Bảo tàng Lịch sử Quân sự Việt Nam")}
	for _, id := range far {
		setPlaceHours(t, app, id, [2]int{420, 1320})
	}
	worker.answerDays(hotelOf(t, app, "Hà Nội"), far[:1], far[1:])
	plan := suggestedTravel(t, app, leader, map[string]any{"days": 2, "budget_vnd": 3000000, "start_date": tripDate(10)})

	first := otherWay(t, app, leader, plan.ID, 1, 1, "walk")
	kept := notesStarting(first.Notes, "Ngày 1 ")
	require.NotEmpty(t, kept, first.Notes)
	second := otherWay(t, app, leader, first.ID, 2, 1, "walk")
	assert.Equal(t, kept, notesStarting(second.Notes, "Ngày 1 "), second.Notes)
	require.NotEmpty(t, notesStarting(second.Notes, "Ngày 2 "), second.Notes)
	mended := otherWay(t, app, leader, second.ID, 2, 1, "car")
	assert.Equal(t, kept, notesStarting(mended.Notes, "Ngày 1 "), mended.Notes)
	assert.Len(t, notesStarting(mended.Notes, "Ngày 2 "), 1, "the changed day is told once")
}

// TestUC_08_0003_Extra_AReplanKeepsTheWarningsOfOtherDays: the days it plans again lose theirs.
func TestUC_08_0003_Extra_AReplanKeepsTheWarningsOfOtherDays(t *testing.T) {
	app, trip := startTired(t)
	warning := func(day int) string {
		return fmt.Sprintf("%sNgày %d quá sức với 1 người trong nhóm.", changeNote, day)
	}
	require.NoError(t, app.DB.Exec(`UPDATE itinerary_plans SET notes = CAST(? AS jsonb) WHERE itinerary_id = ?`,
		fmt.Sprintf("[%q,%q]", warning(1), warning(2)), trip.planID).Error)
	trip.worker.answerDays(trip.hotel, []string{trip.id["E"]}, []string{trip.id["F"]})
	reply := trip.askRest(t, app, map[string]any{"rest": true, "lighter": true, "from_day": 2}, func(restOutcome) {},
		map[string]any{"budget_vnd": tiredBudget}, nil)
	outcome := restReply(t, reply)
	require.Equal(t, "proposed", outcome.Status, reply.toolReply)
	expect(t, apply(t, app, trip.leader, outcome.Adjustment.ID), http.StatusOK, "")
	live := planByID(t, app, trip.leader, openLive(t, app, trip.leader).PlanID)
	assert.Contains(t, live.Notes, warning(1))
	assert.NotContains(t, live.Notes, warning(2))
}

// TestUC_08_0001_Extra_SlowRoadStaysWhileNobodyAsksAgain: without a live answer nothing says the road cleared.
func TestUC_08_0001_Extra_SlowRoadStaysWhileNobodyAsksAgain(t *testing.T) {
	_, slow := slowRoads(t, 50)
	app, trip := startWatched(t, slow)
	watchAt(t, app, "09:00")
	require.Len(t, openLive(t, app, trip.member).Warnings, 1)

	// The slow chặng has left; dropping a later stop changes nothing about it.
	setClock(t, app, "09:20")
	p := propose(t, app, trip.member, 3, "drop")
	expect(t, apply(t, app, trip.leader, p.ID), http.StatusOK, "")
	watchAt(t, app, "09:20")
	assert.Len(t, openLive(t, app, trip.member).Warnings, 1)
}

// TestUC_08_0001_Extra_SlowRoadIsSolvedWithItsLeg: a later stop at risk is safe once the slow chặng is travelled
// another way, although nobody asks about the road again.
func TestUC_08_0001_Extra_SlowRoadIsSolvedWithItsLeg(t *testing.T) {
	source, slow := slowRoads(t, 200)
	app, trip := startWatched(t, slow)
	requirePlace(t, app, trip, "Đền")
	places := func() (ids []string) {
		for _, warning := range openLive(t, app, trip.member).Warnings {
			for _, problem := range warning.Problems {
				ids = append(ids, problem.PlaceID)
			}
		}
		return ids
	}
	watchAt(t, app, "09:00")
	require.Contains(t, places(), trip.place["Đền"])

	// On foot the road source is not asked at all.
	found := read[struct {
		Alternatives []struct {
			alternative
			Mode string `json:"travel_mode"`
		} `json:"alternatives"`
	}](t, expect(t, call(t, app, trip.member.asFriend(), "QUERY", "/trips/"+trip.leader.tripID+"/adjustments/alternatives",
		map[string]any{"plan_id": trip.planID, "day": 1, "seq": 2, "kind": "travel"}), http.StatusOK, "")).Alternatives
	walk := slices.IndexFunc(found, func(option struct {
		alternative
		Mode string `json:"travel_mode"`
	}) bool {
		return option.Mode == "walk"
	})
	require.GreaterOrEqual(t, walk, 0)
	p := read[adjustment](t, expect(t, call(t, app, trip.member.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/adjustments",
		map[string]any{"plan_id": trip.planID, "kind": "travel", "day": 1, "seq": 2, "travel_mode": "walk", "reason": "other", "revision": found[walk].Revision}),
		http.StatusCreated, ""))
	expect(t, apply(t, app, trip.leader, p.ID), http.StatusOK, "")
	watchAt(t, app, "09:00")
	require.Len(t, source.calls(), 1, "nobody asks about the road again")
	assert.NotContains(t, places(), trip.place["Đền"])
}
