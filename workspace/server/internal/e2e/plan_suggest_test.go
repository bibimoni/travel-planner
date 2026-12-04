package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/seed"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// planUser is one signed-in person with their chuyến đi, as the plan tests need it.
type planUser = requestUser

// planEnvelope is the wrapper of every plan route, with the fields these tests read.
type planEnvelope struct {
	Success bool   `json:"success"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    struct {
		ID         string `json:"id"`
		TripID     string `json:"trip_id"`
		RequestID  string `json:"request_id"`
		Title      string `json:"title"`
		Status     string `json:"status"`
		KeptBy     string `json:"kept_by"`
		KeptByName string `json:"kept_by_name"`
		KeptAt     string `json:"kept_at"`
		TotalCost  int64  `json:"total_cost_vnd"`
		StartDate  string `json:"start_date"`
		EndDate    string `json:"end_date"`
		Days       []struct {
			Day       int            `json:"day"`
			StartBase string         `json:"start_base"`
			EndBase   string         `json:"end_base"`
			Items     []planItemBody `json:"items"`
		} `json:"days"`
		Plans []struct {
			ID         string `json:"id"`
			Title      string `json:"title"`
			Status     string `json:"status"`
			KeptBy     string `json:"kept_by"`
			KeptByName string `json:"kept_by_name"`
			TotalCost  int64  `json:"total_cost_vnd"`
		} `json:"plans"`
	} `json:"data"`
}

type planItemBody struct {
	Day        int    `json:"day"`
	Seq        int    `json:"seq"`
	PlaceID    string `json:"place_id"`
	PlaceName  string `json:"place_name"`
	Category   string `json:"category"`
	ArriveAt   string `json:"arrive_at"`
	DepartAt   string `json:"depart_at"`
	EstCostVND int64  `json:"est_cost_vnd"`
}

// newPlanApp starts the app against a fake Harness poller and a fake worker that consumes the
// real Redis queue, and seeds the places a suggestion is built from.
func newPlanApp(t *testing.T, adjust ...func(*config.Config)) (*testApp, *fakePoller, *fakeWorker) {
	t.Helper()
	app, harness := newRequestApp(t, adjust...)
	worker := newFakeWorker(t, app)
	seedPlanPlaces(t, app)
	return app, harness, worker
}

// seedPlanPlaces loads the Hoàn Kiếm seed into `places`, the same importer the stack runs.
func seedPlanPlaces(t *testing.T, app *testApp) {
	t.Helper()
	state, err := seed.Read("../../../seed/hoankiem/pilot_hoankiem_n60_d2_p4.json", 1000)
	require.NoError(t, err)
	_, err = seed.NewImporter(app.DB).Import(context.Background(), state)
	require.NoError(t, err)
}

// suggestedPlan is one plan the fake worker invented, shaped like the real one.
type suggestedPlan struct {
	placeIDs []string
	visitMin float64
}

// solveScript is what the fake worker answers for a job. The default is one feasible
// plan visiting the first two places the instance offers.
func (w *fakeWorker) answerFeasible(plans ...suggestedPlan) {
	w.respond(func(job service.SolverJob) any {
		if len(plans) == 0 {
			ids := placePoolIDs(job, 2)
			plans = []suggestedPlan{{placeIDs: ids, visitMin: 60}}
		}
		return service.SolveOutput{
			Schema: "harmotrek-solve-output/1", PlanID: job.PlanID, Status: service.SolverFeasible,
			Plans:    []service.SolvedPlan{solvedPlansOf(job, plans)},
			Metadata: service.SolverRunMetadata{Method: "fake", Seed: 1, WallTimeS: 0.1},
		}
	})
}

// answerNoPlan is the solver's honest "nothing fits", with the reason the sender reads.
func (w *fakeWorker) answerNoPlan(reason string) {
	w.respond(func(job service.SolverJob) any {
		return service.SolveOutput{
			Schema: "harmotrek-solve-output/1", PlanID: job.PlanID, Status: service.SolverNoFeasiblePlan,
			Reason: &reason, Plans: []service.SolvedPlan{},
			Metadata: service.SolverRunMetadata{Method: "fake", Seed: 1},
		}
	})
}

// keepSilent makes the fake worker take jobs and never answer, so a suggestion hits its
// deadline the way a dead solver's does.
func (w *fakeWorker) keepSilent() {
	w.respond(func(service.SolverJob) any { return nil })
}

// placePool is the place ids in the enqueued instance, minus the base.
func placePool(t *testing.T, job service.SolverJob) []string {
	t.Helper()
	var instance struct {
		Places []struct {
			ID   string `json:"id"`
			Kind string `json:"kind"`
		} `json:"places"`
	}
	require.NoError(t, json.Unmarshal(job.Instance, &instance), "the job carries a parseable instance")
	ids := make([]string, 0, len(instance.Places))
	for _, place := range instance.Places {
		if place.Kind != "base" {
			ids = append(ids, place.ID)
		}
	}
	return ids
}

// enqueuedInstance is the spip-instance/1 the fake worker took, decoded for assertions.
func enqueuedInstance(t *testing.T, worker *fakeWorker) map[string]any {
	t.Helper()
	job := worker.lastJob(t)
	var instance map[string]any
	require.NoError(t, json.Unmarshal(job.Instance, &instance), "the enqueued job carries an instance")
	return instance
}

// suggestByButton is the "Gợi ý phương án" button of UC-07-0001.
func suggestByButton(t *testing.T, app *testApp, user planUser, body map[string]any) *planPost {
	t.Helper()
	recorder := authorizedJSON(t, app, user.token, http.MethodPost, "/api/v1/trips/"+user.tripID+"/plans/suggest", body)
	return &planPost{recorder: recorder, app: app, user: user}
}

// suggestByTool is the same suggestion as the Harness's tool call, on the run token.
func suggestByTool(t *testing.T, app *testApp, token, body string) *planResponse {
	t.Helper()
	return callAgentSuggest(t, app, token, body)
}

// TestUC_07_0001_Basic_SuggestByButton covers the basic flow: a member presses Gợi ý
// phương án and gets the solver's checked plan.
func TestUC_07_0001_Basic_SuggestByButton(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-button", "Hương")
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())

	plan := suggested.plan(t)
	assertPlaceTimesOnTripDates(t, plan, "2026-12-20")
	assertPlaceValues(t, plan)
}

// TestUC_07_0001_Basic_SuggestByTool is flow 1.1: the same suggestion asked from the
// hội thoại reaches the tool route with the run token, never a user token.
func TestUC_07_0001_Basic_SuggestByTool(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-tool", "Kiên")
	worker.answerFeasible()

	// The Harness asks for a plan from inside the run, on the token Gin signed.
	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Gợi ý phương án 2 ngày"), func() {
		call := poller.next(t)
		answer := suggestByTool(t, app, call.Token, `{"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, answer.toolReply))
	})
	requestID := requestIDFromRunStarted(t, sent)
	require.Equal(t, "completed", waitForRequest(t, app, member, requestID))

	instance := enqueuedInstance(t, worker)
	assert.Equal(t, "spip-instance/1", instance["schema"])
	config := instance["config"].(map[string]any)
	require.InDelta(t, 900.0, config["money_budget"], 1e-9, "the tool's budget reaches the solver in money units")

	var plans int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM itinerary_plans WHERE request_id = ?", requestID).Scan(&plans).Error)
	assert.Equal(t, int64(1), plans, "the plan is stored against the run that asked for it")
}

// TestUC_07_0001_Extra_BaseIsNotMandatory reproduces the real solver blocker: the hotel is
// the route's start/end, not a mandatory POI; an explicitly requested place stays mandatory.
func TestUC_07_0001_Extra_BaseIsNotMandatory(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-base-mandatory", "Mai")
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20",
		"must_visit": []string{placeIDNamed(t, app, "0 km")},
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())

	instance := enqueuedInstance(t, worker)
	baseCount, requestedCount := 0, 0
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["kind"] == "base" {
			baseCount++
			assert.Equal(t, false, place["mandatory"], "the start/end hotel is not a mandatory POI visit")
		}
		if place["name"] == "0 km" {
			requestedCount++
			assert.Equal(t, true, place["mandatory"], "the request's must_visit place remains mandatory")
		}
	}
	assert.Equal(t, 1, baseCount)
	assert.Equal(t, 1, requestedCount)
}

// TestUC_07_0001_Exception_NoFeasiblePlan is the exception flow: nothing fits, and the
// member is told why instead of getting a half-made plan.
func TestUC_07_0001_Exception_NoFeasiblePlan(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-unfeasible", "Lan")
	worker.answerNoPlan("ngân sách không đủ cho 2 ngày")

	suggested := suggestByButton(t, app, member, map[string]any{"days": 2, "budget_vnd": 20000, "start_date": "2026-12-20"})
	assert.Equal(t, http.StatusConflict, suggested.code())
	assert.Equal(t, "NO_FEASIBLE_PLAN", suggested.envelope(t).Code)
	assert.Contains(t, suggested.envelope(t).Message, "ngân sách không đủ cho 2 ngày",
		"the sender learns what to relax")

	// The attempt keeps its itinerary_plans row so the reason is auditable, but no plan
	// with days is stored and nothing enters the kept list.
	var kept int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM itinerary_plans WHERE trip_id = ? AND kept_by IS NOT NULL",
		member.tripID).Scan(&kept).Error)
	assert.Zero(t, kept, "an infeasible request keeps nothing")
	var items int64
	require.NoError(t, app.DB.Raw(`SELECT count(*) FROM itinerary_items i
		JOIN itinerary_plans p ON p.itinerary_id = i.itinerary_id WHERE p.trip_id = ?`, member.tripID).Scan(&items).Error)
	assert.Zero(t, items, "and stores no half-made plan")
}

// TestUC_07_0001_Exception_RemovedMemberOrEndedTrip refuses the suggestion at step 1.
func TestUC_07_0001_Exception_RemovedMemberOrEndedTrip(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "plan-leader", "Minh")
	member := addTripMember(t, app, leader, "plan-removed", "Ngọc")
	stranger := seedFriendUser(t, app, "plan-stranger", "Phúc")
	worker.answerFeasible()

	removed := authorizedJSON(t, app, member.token, http.MethodPost,
		"/api/v1/trips/"+leader.tripID+"/plans/suggest", map[string]any{"days": 2, "budget_vnd": 900000, "start_date": "2026-12-20"})
	require.Equal(t, http.StatusOK, removed.Code, "a member may ask while they are in the nhóm")

	require.NoError(t, app.DB.Exec(`UPDATE group_members SET left_at = greatest(joined_at, now())
		WHERE user_id = ? AND group_id = ? AND left_at IS NULL`, member.id, leader.groupID).Error)
	gone := authorizedJSON(t, app, member.token, http.MethodPost,
		"/api/v1/trips/"+leader.tripID+"/plans/suggest", map[string]any{"days": 2, "budget_vnd": 900000, "start_date": "2026-12-20"})
	assert.Equal(t, http.StatusNotFound, gone.Code, "a removed member cannot even see the chuyến đi")
	assert.Equal(t, "TRIP_NOT_FOUND", decodeAuthResponse(t, gone).Code)

	require.NoError(t, app.DB.Exec(`UPDATE trips SET status = 'ended', ended_at = now() WHERE trip_id = ?`, leader.tripID).Error)
	ended := authorizedJSON(t, app, leader.token, http.MethodPost,
		"/api/v1/trips/"+leader.tripID+"/plans/suggest", map[string]any{"days": 2, "budget_vnd": 900000, "start_date": "2026-12-20"})
	assert.Equal(t, http.StatusConflict, ended.Code)
	assert.Equal(t, "TRIP_ENDED", decodeAuthResponse(t, ended).Code)

	outsider := authorizedJSON(t, app, stranger.token, http.MethodPost,
		"/api/v1/trips/"+leader.tripID+"/plans/suggest", map[string]any{"days": 2, "budget_vnd": 900000, "start_date": "2026-12-20"})
	assert.Equal(t, http.StatusNotFound, outsider.Code)
}

// TestUC_07_0001_Exception_SolverKeepsSilent hits the deadline: a suggestion that never
// gets an answer ends lỗi instead of hanging.
func TestUC_07_0001_Exception_SolverKeepsSilent(t *testing.T) {
	app, _, worker := newPlanApp(t, func(c *config.Config) { c.Plans.SuggestTimeout = 300 * time.Millisecond })
	member := seedRequestUser(t, app, "plan-silent", "Quyên")
	worker.keepSilent()

	suggested := suggestByButton(t, app, member, map[string]any{"days": 2, "budget_vnd": 900000, "start_date": "2026-12-20"})
	assert.Equal(t, http.StatusServiceUnavailable, suggested.code(), suggested.body())
	assert.Equal(t, "ASSISTANT_UNAVAILABLE", suggested.envelope(t).Code)
	assert.NotEqual(t, "NO_FEASIBLE_PLAN", suggested.envelope(t).Code)
}

// TestUC_07_0001_Exception_SolverTimeoutFailsToolRun keeps the run/tool path aligned with
// the button: a silent solver is an unavailable assistant, never a feasible-looking answer.
func TestUC_07_0001_Exception_SolverTimeoutFailsToolRun(t *testing.T) {
	app, poller, worker := newPlanApp(t, func(c *config.Config) { c.Plans.SuggestTimeout = 300 * time.Millisecond })
	member := seedRequestUser(t, app, "plan-tool-silent", "Bình")
	worker.keepSilent()

	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Gợi ý phương án 2 ngày"), func() {
		call := poller.next(t)
		answer := suggestByTool(t, app, call.Token, `{"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)
		assert.Equal(t, http.StatusServiceUnavailable, answer.status, answer.toolReply)
		assert.Equal(t, "ASSISTANT_UNAVAILABLE", answer.code)
		assert.NotEqual(t, "NO_FEASIBLE_PLAN", answer.code)
		require.Equal(t, http.StatusOK, poller.postEvents(t, call,
			runStarted(call.RunID), `{"type":"RUN_ERROR","message":`+quote(answer.toolReply)+`}`))
	})
	requestID := requestIDFromRunStarted(t, sent)
	assert.Equal(t, "failed", waitForRequest(t, app, member, requestID))
}

// TestUC_07_0001_Exception_MissingParameters asks for what the input needs before queueing.
func TestUC_07_0001_Exception_MissingParameters(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-invalid", "Sơn")
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{"days": 0, "budget_vnd": 0})
	assert.Equal(t, http.StatusUnprocessableEntity, suggested.code())
}

// TestUC_07_0001_Extra_InstanceCarriesTheNhomsPreferences asserts the enqueued instance:
// equal member weights, the preferences of every member, the trip's own budget and days.
func TestUC_07_0001_Extra_InstanceCarriesTheNhomsPreferences(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "plan-instance", "Tú")
	member := addTripMember(t, app, leader, "plan-instance-2", "Vy")
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements (user_id, trip_id, budget_max, travel_pace, status)
		VALUES (?, ?, 800000, 'relaxed', 'confirmed')`, member.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_place_types (user_id, trip_id, place_type)
		VALUES (?, ?, 'art')`, member.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_avoid_items (user_id, trip_id, avoid_item)
		VALUES (?, ?, 'leisure')`, member.id, leader.tripID).Error)
	worker.answerFeasible()

	suggested := suggestByButton(t, app, leader, map[string]any{"days": 2, "budget_vnd": 1200000, "start_date": "2026-12-20"})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())

	instance := enqueuedInstance(t, worker)
	party := instance["party"].(map[string]any)
	members := party["members"].([]any)
	require.Len(t, members, 2, "one party member per active nhóm member")
	assert.InDelta(t, 0.5, members[0].(map[string]any)["weight"], 1e-9)
	assert.InDelta(t, 0.5, members[1].(map[string]any)["weight"], 1e-9)

	limits := party["fatigue_limit"].(map[string]any)
	assert.InDelta(t, 710.4, limits[member.id], 1e-9, "the member's travel_pace reaches the solver")

	// A member's avoid list lowers only that member's value; the preferred type raises it
	// for the member who named it. Neither touches anybody else's place list.
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["category"] != "leisure" {
			continue
		}
		values := place["values"].(map[string]any)
		assert.InDelta(t, 0.0, values[member.id], 1e-9, "Vy ruled that place type out")
	}
	values := placeValuesOf(t, instance)
	assert.True(t, hasValueAbove(values, "art", member.id, 1.0), "the art place is worth more to Vy")
	assert.False(t, hasValueAbove(values, "art", leader.id, 1.0), "and no more to Tú, who named nothing")

	config := instance["config"].(map[string]any)
	assert.InDelta(t, 1200.0, config["money_budget"], 1e-9)
	assert.InDelta(t, 2, config["days"], 1e-9)
}

// TestUC_07_0001_Extra_OneMembersAvoidListIsNotTheNhoms is UC-07-0001 step 2 read plainly:
// a member's own avoid list lowers only that member's value of a place, so the place stays
// in the instance for the members who did not rule it out.
func TestUC_07_0001_Extra_OneMembersAvoidListIsNotTheNhoms(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "avoid-leader", "Xuân")
	member := addTripMember(t, app, leader, "avoid-member", "Yến")
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements (user_id, trip_id, travel_pace, status)
		VALUES (?, ?, 'normal', 'confirmed')`, member.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_avoid_items (user_id, trip_id, avoid_item)
		VALUES (?, ?, 'leisure')`, member.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements (user_id, trip_id, travel_pace, status)
		VALUES (?, ?, 'normal', 'confirmed')`, leader.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_place_types (user_id, trip_id, place_type)
		VALUES (?, ?, 'leisure')`, leader.id, leader.tripID).Error)
	worker.answerFeasible()

	suggested := suggestByButton(t, app, leader, map[string]any{"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20"})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())

	instance := enqueuedInstance(t, worker)
	leisurePlaces := 0
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["category"] != "leisure" {
			continue
		}
		leisurePlaces++
		values := place["values"].(map[string]any)
		assert.InDelta(t, 0.0, values[member.id], 1e-9,
			"Yến ruled the place out, so it is worth nothing to her")
		assert.Greater(t, values[leader.id].(float64), 1.0,
			"Xuân prefers that place type and never avoided it")
	}
	assert.Positive(t, leisurePlaces, "Yến's avoid list must not remove the place from the whole nhóm")
}

// TestUC_07_0001_Extra_MoneyUnitIsTheWorkersOwn proves the builder converts đồng with the
// worker's money unit rather than a copy: with a different unit in the worker's config,
// the budget, the fees and the lodging all come out in that unit.
func TestUC_07_0001_Extra_MoneyUnitIsTheWorkersOwn(t *testing.T) {
	app, _, worker := newPlanApp(t, func(c *config.Config) {
		c.Plans.WorkerMoneyUnitVND = 2000
	})
	member := seedRequestUser(t, app, "money-unit", "Anh")
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())

	instance := enqueuedInstance(t, worker)
	config := instance["config"].(map[string]any)
	assert.InDelta(t, 750.0, config["money_budget"], 1e-9, "1.500.000 đồng / 2000")

	// The seeded places store đồng; the instance goes back to money units with the same unit.
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["id"] == placeIDNamed(t, app, "Mural") {
			fee, ok := place["fee"].(float64)
			require.True(t, ok, "the fee is a number in money units")
			assert.InDelta(t, 40740.0/2000, fee, 1e-9, "40.740 đồng / 2000")
		}
	}
	baseID, ok := instance["start_base"].(string)
	require.True(t, ok, "the instance names its base")
	lodging, ok := instance["lodging_cost"].(map[string]any)[baseID].(float64)
	require.True(t, ok, "the base has a nightly cost in money units")
	assert.InDelta(t, 300000.0/2000, lodging, 1e-9, "300.000 đồng a night / 2000")
}
