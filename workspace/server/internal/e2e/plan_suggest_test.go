package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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
		requested := requestedPlanCount(job)
		for index := range plans {
			if plans[index].placeIDs == nil {
				ids := placePoolIDs(job, len(plans))
				plans[index].placeIDs = []string{ids[index]}
			}
			if plans[index].visitMin == 0 {
				plans[index].visitMin = 60
			}
		}
		return service.SolveOutput{
			Schema: "harmotrek-solve-output/1", PlanID: job.PlanID, Status: service.SolverFeasible,
			Plans: solvedPlansOf(job, plans), Requested: requested, Found: len(plans),
			DiversitySatisfied: len(plans) == requested,
			Metadata:           service.SolverRunMetadata{Method: "fake", Seed: 1, WallTimeS: 0.1},
		}
	})
}

func requestedPlanCount(job service.SolverJob) int {
	var instance struct {
		Config struct {
			KAlternatives int `json:"k_alternatives"`
		} `json:"config"`
	}
	_ = json.Unmarshal(job.Instance, &instance)
	return max(instance.Config.KAlternatives, 1)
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

// callSuggestDuringRun makes one real tool HTTP call while its run is processing.
func callSuggestDuringRun(t *testing.T, app *testApp, poller *fakePoller, member planUser, body string) *planResponse {
	t.Helper()
	var answer *planResponse
	sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Lên lịch giúp tôi"), func() {
		call := poller.next(t)
		answer = suggestByTool(t, app, call.Token, body)
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, answer.toolReply))
	})
	return answer
}

// sendConfirmedSuggest pauses a run on Gin's review form, then drives the same tool in the
// run that answers it.
func sendConfirmedSuggest(t *testing.T, app *testApp, poller *fakePoller, member planUser, body string,
	drive func(call harnessCall, body string)) *httptest.ResponseRecorder {
	t.Helper()
	input := map[string]any{}
	require.NoError(t, json.Unmarshal([]byte(body), &input))
	delete(input, "confirmed")
	input["check"] = true
	encodedCheck, err := json.Marshal(input)
	require.NoError(t, err)
	answers := map[string]any{}
	const questionID = "review-form"
	reviewRun := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Lên lịch giúp tôi"), func() {
		call := poller.next(t)
		reviewed := suggestByTool(t, app, call.Token, string(encodedCheck))
		require.Equal(t, http.StatusOK, reviewed.status, reviewed.toolReply)
		outcome := reviewed.outcome(t)
		require.Equal(t, "needs_review", outcome.Status, reviewed.toolReply)
		require.NotNil(t, outcome.Form, reviewed.toolReply)
		for _, question := range outcome.Form.Questions {
			if question.Required && !question.ReadOnly {
				require.NotNil(t, question.Value, "required review question %s has its Gin prefill", question.ID)
				answers[question.ID] = question.Value
			}
		}
		require.Equal(t, http.StatusOK, suggestPausedWith(t, poller, call, "review", string(encodedCheck), reviewed.toolReply))
	})
	require.Equal(t, http.StatusOK, reviewRun.Code, reviewRun.Body.String())
	require.Equal(t, "completed", waitForRequest(t, app, member, requestIDFromRunStarted(t, reviewRun)))

	input["check"] = false
	encodedSolve, err := json.Marshal(input)
	require.NoError(t, err)
	return sendRequest(t, app, member.token, member.tripID, answerInput(questionID, answers), func() {
		drive(poller.next(t), string(encodedSolve))
	})
}

func callConfirmedSuggestDuringRun(t *testing.T, app *testApp, poller *fakePoller, member planUser, body string) *planResponse {
	t.Helper()
	var answer *planResponse
	sendConfirmedSuggest(t, app, poller, member, body, func(call harnessCall, body string) {
		answer = suggestByTool(t, app, call.Token, body)
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, answer.toolReply))
	})
	return answer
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
	sent := sendConfirmedSuggest(t, app, poller, member,
		`{"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`, func(call harnessCall, body string) {
			answer := suggestByTool(t, app, call.Token, body)
			require.Equal(t, http.StatusOK, answerWith(t, poller, call, answer.toolReply))
		})
	requestID := requestIDFromRunStarted(t, sent)
	require.Equal(t, "completed", waitForRequest(t, app, member, requestID))

	instance := enqueuedInstance(t, worker)
	assert.Equal(t, "spip-instance/1", instance["schema"])
	config := instance["config"].(map[string]any)
	require.InDelta(t, 900.0, config["money_budget"], 1e-9, "the tool's budget reaches the solver in money units")
	assert.Equal(t, 1.0, config["k_alternatives"], "a missing plan_count defaults to one")
	assert.Equal(t, 0.05, config["min_diversity"], "Gin forwards the worker's diversity floor")

	var plans int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM itinerary_plans WHERE request_id = ?", requestID).Scan(&plans).Error)
	assert.Equal(t, int64(1), plans, "the plan is stored against the run that asked for it")
}

// TestUC_07_0001_Extra_InstanceCarriesMaxLegMinutes proves the button's resolved group cap
// reaches the worker's party, rather than stopping in Gin's request model.
func TestUC_07_0001_Extra_InstanceCarriesMaxLegMinutes(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-max-leg", "Lê")
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20", "max_leg_minutes": 15.0,
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())

	party := enqueuedInstance(t, worker)["party"].(map[string]any)
	assert.InDelta(t, 15.0, party["max_leg_minutes"], 1e-9)
}

// TestUC_07_0001_Alternative_ToolInstanceCarriesMaxLegMinutes covers flow 1.1 for the
// same worker-input contract through the run-token tool.
func TestUC_07_0001_Alternative_ToolInstanceCarriesMaxLegMinutes(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-tool-max-leg", "Nam")
	worker.answerFeasible()

	answer := callConfirmedSuggestDuringRun(t, app, poller, member,
		`{"days":2,"budget_vnd":900000,"start_date":"2026-12-20","max_leg_minutes":12.5}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)

	party := enqueuedInstance(t, worker)["party"].(map[string]any)
	assert.InDelta(t, 12.5, party["max_leg_minutes"], 1e-9)
}

func TestUC_07_0001_Alternative_ThreePlansUseOneSolveJob(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-three", "Lam")
	worker.answerFeasible(suggestedPlan{}, suggestedPlan{}, suggestedPlan{})

	var answer *planResponse
	sent := sendConfirmedSuggest(t, app, poller, member,
		`{"days":2,"plan_count":3,"budget_vnd":900000,"start_date":"2026-12-20"}`, func(call harnessCall, body string) {
			answer = suggestByTool(t, app, call.Token, body)
			require.Equal(t, http.StatusOK, answerWith(t, poller, call, answer.toolReply))
		})
	requestID := requestIDFromRunStarted(t, sent)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	outcome := answer.outcome(t)
	assert.Equal(t, "ok", outcome.Status)
	assert.Equal(t, 3, outcome.Requested)
	assert.Equal(t, 3, outcome.Found)
	assert.True(t, outcome.DiversitySatisfied)
	require.Len(t, outcome.Plans, 3)
	assert.NotEqual(t, outcome.Plans[0].PlanID, outcome.Plans[1].PlanID)
	assert.NotEqual(t, outcome.Plans[1].PlanID, outcome.Plans[2].PlanID)
	assert.Equal(t, 1, worker.tookJobs(), "all alternatives come from one solve job")
	job := worker.lastJob(t)
	assert.Equal(t, job.PlanID, outcome.PlanID, "the top-level plan is the queued solve's primary")

	instance := enqueuedInstance(t, worker)
	config := instance["config"].(map[string]any)
	assert.Equal(t, 3.0, config["k_alternatives"])
	assert.Equal(t, 0.05, config["min_diversity"])
	var ids []string
	require.NoError(t, app.DB.Raw(`SELECT p.itinerary_id FROM itinerary_plans p
		JOIN itineraries i ON i.itinerary_id = p.itinerary_id
		WHERE p.request_id = ? ORDER BY i.created_at, p.itinerary_id`, requestID).Scan(&ids).Error)
	require.Len(t, ids, 3, "each alternative is its own phương án sharing the request id")
	assert.Equal(t, job.PlanID, ids[0], "the primary itinerary predates its alternatives")
	assert.Equal(t, ids, outcome.planIDs(), "the primary and alternatives keep their insertion order")
	var solved int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM itinerary_plans WHERE request_id = ? AND solve_status = 'solved'", requestID).Scan(&solved).Error)
	assert.Equal(t, int64(3), solved)
}

func TestUC_07_0001_Extra_SequentialSolvesOnlyReturnTheirOwnPlans(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-isolation", "Linh")
	var first, second *planResponse
	var firstJob, secondJob service.SolverJob

	sent := sendConfirmedSuggest(t, app, poller, member,
		`{"days":2,"plan_count":1,"budget_vnd":900000,"start_date":"2026-12-20"}`, func(call harnessCall, body string) {
			worker.answerFeasible()
			first = suggestByTool(t, app, call.Token, body)
			firstJob = worker.lastJob(t)
			worker.answerFeasible(suggestedPlan{}, suggestedPlan{})
			second = suggestByTool(t, app, call.Token, `{"check":false,"days":2,"plan_count":3,"budget_vnd":900000,"start_date":"2026-12-20"}`)
			secondJob = worker.lastJob(t)
			require.Equal(t, http.StatusOK, answerWith(t, poller, call, second.toolReply))
		})
	requestID := requestIDFromRunStarted(t, sent)
	require.NotEqual(t, firstJob.PlanID, secondJob.PlanID)
	require.Equal(t, http.StatusOK, first.status, first.toolReply)
	require.Equal(t, http.StatusOK, second.status, second.toolReply)

	firstOutcome := first.outcome(t)
	assert.Equal(t, 1, firstOutcome.Found)
	assert.Equal(t, firstJob.PlanID, firstOutcome.PlanID)
	secondOutcome := second.outcome(t)
	assert.Equal(t, "ok", secondOutcome.Status)
	assert.Equal(t, 3, secondOutcome.Requested)
	assert.Equal(t, 2, secondOutcome.Found)
	assert.False(t, secondOutcome.DiversitySatisfied)
	assert.Equal(t, secondJob.PlanID, secondOutcome.PlanID)

	var currentIDs []string
	require.NoError(t, app.DB.Raw(`SELECT p.itinerary_id FROM itinerary_plans p
		JOIN itineraries i ON i.itinerary_id = p.itinerary_id
		WHERE p.input_snapshot->>'id' = ? ORDER BY i.created_at, p.itinerary_id`, secondJob.PlanID).Scan(&currentIDs).Error)
	require.Len(t, currentIDs, 2)
	assert.Equal(t, secondJob.PlanID, currentIDs[0])
	assert.Equal(t, currentIDs, secondOutcome.planIDs(), "a reused request id never leaks an earlier solve")
	assert.NotContains(t, secondOutcome.planIDs(), firstOutcome.PlanID)
	assert.Equal(t, 2, worker.tookJobs())
	var stored int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM itinerary_plans WHERE request_id = ?", requestID).Scan(&stored).Error)
	assert.Equal(t, int64(3), stored, "both sequential solves share the run's request id")
}

func TestUC_07_0001_Exception_PlanCountAboveCapSuggestsTheCap(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-cap", " Hà")
	worker.answerFeasible()

	answer := callSuggestDuringRun(t, app, poller, member,
		`{"days":2,"plan_count":4,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	outcome := answer.outcome(t)
	assert.Equal(t, "invalid", outcome.Status)
	require.Len(t, outcome.Errors, 1)
	assert.Equal(t, "plan_count", outcome.Errors[0].Field)
	assert.Equal(t, []string{"3"}, outcome.Errors[0].Suggestions)
	assert.Zero(t, worker.tookJobs(), "an invalid count is never silently cut or queued")

	direct := suggestByButton(t, app, member, map[string]any{
		"days": 2, "plan_count": 4, "budget_vnd": 900000, "start_date": "2026-12-20",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, direct.code())
}

func TestUC_07_0001_Alternative_DiversityShortfallIsReported(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-shortfall", "Yến")
	worker.answerFeasible(suggestedPlan{}, suggestedPlan{})

	answer := callConfirmedSuggestDuringRun(t, app, poller, member,
		`{"days":2,"plan_count":3,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	outcome := answer.outcome(t)
	assert.Equal(t, "ok", outcome.Status, "a shortfall is not infeasible while any plan exists")
	assert.Equal(t, 3, outcome.Requested)
	assert.Equal(t, 2, outcome.Found)
	assert.False(t, outcome.DiversitySatisfied)
	assert.Len(t, outcome.Plans, 2)
	assert.Equal(t, 1, worker.tookJobs())
	var stored int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM itinerary_plans WHERE trip_id = ?", member.tripID).Scan(&stored).Error)
	assert.Equal(t, int64(2), stored)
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

// TestUC_07_0001_Alternative_SenderLooksBackAtEarlierSuggestions is flow 10.2: each member reads their own gợi ý,
// newest first, whether it came from the button or the hội thoại.
func TestUC_07_0001_Alternative_SenderLooksBackAtEarlierSuggestions(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "plan-history", "Lan")
	member := addTripMember(t, app, leader, "plan-history-other", "Vũ")
	worker.answerFeasible()
	body := map[string]any{"days": 2, "budget_vnd": 900000, "start_date": "2026-12-20"}

	first := suggestByButton(t, app, leader, body)
	require.Equal(t, http.StatusOK, first.code(), first.body())
	asked := callConfirmedSuggestDuringRun(t, app, poller, leader, `{"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	require.Equal(t, http.StatusOK, asked.status, asked.toolReply)

	history := func(user planUser) []struct {
		CreatedAt string `json:"created_at"`
		Plans     []struct {
			ID string `json:"id"`
		} `json:"plans"`
	} {
		recorder := authorizedJSON(t, app, user.token, http.MethodGet, "/api/v1/trips/"+leader.tripID+"/plans/history", nil)
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		var answer struct {
			Data struct {
				Runs []struct {
					CreatedAt string `json:"created_at"`
					Plans     []struct {
						ID string `json:"id"`
					} `json:"plans"`
				} `json:"runs"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &answer))
		return answer.Data.Runs
	}

	runs := history(leader)
	require.Len(t, runs, 2, "one gợi ý from the hội thoại, one from the button")
	assert.Equal(t, first.plan(t).Data.ID, runs[1].Plans[0].ID, "the earlier one comes last")
	assert.Empty(t, history(member), "another member's gợi ý stay private")

	var chat int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM system_requests WHERE sender_id = ? AND conversation_id IS NULL",
		leader.id).Scan(&chat).Error)
	assert.Equal(t, int64(1), chat, "the button's yêu cầu is in no hội thoại")
}

// TestUC_07_0001_Alternative_LosingADeclaredMemberSuggestsAgain is flow 1.2 with UC-03-0004 3.1: the earlier
// phương án turn mất hiệu lực, those who remain all see the new one, and the old one cannot be chốt.
func TestUC_07_0001_Alternative_LosingADeclaredMemberSuggestsAgain(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "plan-again", "Lan")
	declared := addTripMember(t, app, leader, "plan-again-declared", "Vũ")
	silent := addTripMember(t, app, leader, "plan-again-silent", "Minh")
	staying := addTripMember(t, app, leader, "plan-again-staying", "Hà")
	room := conversationOf(t, app, leader.tripID)
	worker.answerFeasible()
	putDeclaration(t, app, declared, map[string]any{"budget_max": 2000000, "status": "confirmed"})
	first := suggestByButton(t, app, leader, map[string]any{"days": 2, "budget_vnd": 900000, "start_date": tripDate(20)})
	require.Equal(t, http.StatusOK, first.code(), first.body())
	plans := "/api/v1/trips/" + leader.tripID + "/plans"
	old := first.plan(t).Data.ID
	kept := authorizedJSON(t, app, leader.token, http.MethodPost, plans+"/"+old+"/keep", map[string]any{})
	require.Equal(t, http.StatusOK, kept.Code, kept.Body.String())
	second := suggestByButton(t, app, leader, map[string]any{"days": 2, "budget_vnd": 900000, "start_date": tripDate(20)})
	require.Equal(t, http.StatusOK, second.code(), second.body())
	spare := second.plan(t).Data.ID

	type run struct {
		ForGroup bool `json:"for_group"`
		Plans    []struct {
			ID          string `json:"id"`
			Invalidated bool   `json:"invalidated"`
		} `json:"plans"`
	}
	history := func(user planUser) []run {
		recorder := authorizedJSON(t, app, user.token, http.MethodGet, plans+"/history", nil)
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		var answer struct {
			Data struct {
				Runs []run `json:"runs"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &answer))
		return answer.Data.Runs
	}
	removed := authorizedJSON(t, app, leader.token, http.MethodDelete,
		"/api/v1/trips/"+leader.tripID+"/members/"+silent.id, nil)
	require.Equal(t, http.StatusOK, removed.Code, removed.Body.String())
	assert.False(t, history(leader)[0].Plans[0].Invalidated, "they had declared nothing")

	told := len(app.Matrix.Notices(room))
	left := authorizedJSON(t, app, declared.token, http.MethodPost, "/api/v1/trips/"+leader.tripID+"/leave", nil)
	require.Equal(t, http.StatusOK, left.Code, left.Body.String())
	require.Eventually(t, func() bool { return len(app.Matrix.Notices(room)) > told }, 30*time.Second, 200*time.Millisecond)

	assert.Contains(t, app.Matrix.Notices(room)[told], "mất hiệu lực")
	assert.Contains(t, app.Matrix.Notices(room)[told], "/trips/"+leader.tripID+"/itinerary")
	seen := history(staying)
	require.Len(t, seen, 1, "the new gợi ý is for everyone, the earlier one only for who asked")
	assert.True(t, seen[0].ForGroup)

	runs := history(leader)
	require.Len(t, runs, 3)
	assert.True(t, runs[0].ForGroup)
	assert.False(t, runs[0].Plans[0].Invalidated)
	assert.Equal(t, old, runs[2].Plans[0].ID)
	assert.True(t, runs[2].Plans[0].Invalidated)

	late := authorizedJSON(t, app, leader.token, http.MethodPost, plans+"/"+spare+"/keep", map[string]any{})
	assert.Equal(t, http.StatusConflict, late.Code, late.Body.String())
	assert.Contains(t, late.Body.String(), "PLAN_INVALID")

	chosen := authorizedJSON(t, app, leader.token, http.MethodPost, plans+"/"+old+"/finalize", nil)
	assert.Equal(t, http.StatusConflict, chosen.Code, chosen.Body.String())
	assert.Contains(t, chosen.Body.String(), "PLAN_INVALID")
}

// TestUC_07_0001_Alternative_SuggestingAgainKeepsPlaceChoices is the input of flow 1.2: the places of those who
// remain, plus those asked for in the latest gợi ý unless the one who asked is who left.
func TestUC_07_0001_Alternative_SuggestingAgainKeepsPlaceChoices(t *testing.T) {
	for name, leaverAsked := range map[string]bool{"asked by one who stays": false, "asked by the one who leaves": true} {
		t.Run(name, func(t *testing.T) {
			app, _, worker := newPlanApp(t)
			leader := seedRequestUser(t, app, "plan-places", "Lan")
			leaver := addTripMember(t, app, leader, "plan-places-leaver", "Vũ")
			worker.answerFeasible()
			var places []string
			require.NoError(t, app.DB.Raw(`SELECT place_id FROM places
				WHERE osm_tags->>'is_base' IS DISTINCT FROM 'true' ORDER BY name LIMIT 4`).Scan(&places).Error)
			stayerMust, leaverMust, askedMust, askedAvoid := places[0], places[1], places[2], places[3]
			for member, place := range map[requestUser]string{leader: stayerMust, leaver: leaverMust} {
				putDeclaration(t, app, member, map[string]any{
					"budget_max": 2000000, "required_place_ids": []string{place}, "status": "confirmed",
				})
			}
			asker := leader
			if leaverAsked {
				asker = leaver
			}
			first := suggestByButton(t, app, asker, map[string]any{"days": 2, "budget_vnd": 900000,
				"start_date": tripDate(20), "must_visit": []string{askedMust}, "avoid": []string{askedAvoid}})
			require.Equal(t, http.StatusOK, first.code(), first.body())

			left := authorizedJSON(t, app, leaver.token, http.MethodPost, "/api/v1/trips/"+leader.tripID+"/leave", nil)
			require.Equal(t, http.StatusOK, left.Code, left.Body.String())
			var instance string
			require.Eventually(t, func() bool {
				var found []string
				require.NoError(t, app.DB.Raw(`SELECT p.input_snapshot::text FROM itinerary_plans p
					JOIN system_requests r ON r.request_id = p.request_id
					WHERE p.trip_id = ? AND r.kind = 'plan_resuggestion'`, leader.tripID).Scan(&found).Error)
				if len(found) > 0 {
					instance = found[0]
				}
				return instance != ""
			}, 30*time.Second, 200*time.Millisecond)

			var again struct {
				Places []struct {
					ID        string `json:"id"`
					Mandatory bool   `json:"mandatory"`
				} `json:"places"`
			}
			require.NoError(t, json.Unmarshal([]byte(instance), &again))
			required := map[string]bool{}
			for _, place := range again.Places {
				required[place.ID] = place.Mandatory
			}
			assert.True(t, required[stayerMust], "a remaining member's required place")
			assert.False(t, required[leaverMust], "the departed member's declaration is not used")
			assert.Equal(t, !leaverAsked, required[askedMust])
			_, offered := required[askedAvoid]
			assert.Equal(t, leaverAsked, offered, "an avoided place is left out")
		})
	}
}

// suggestedAgain is the instance of the gợi ý the system made after a member left.
func suggestedAgain(t *testing.T, app *testApp, tripID string) map[string]any {
	t.Helper()
	var found []string
	require.Eventually(t, func() bool {
		require.NoError(t, app.DB.Raw(`SELECT p.input_snapshot::text FROM itinerary_plans p
			JOIN system_requests r ON r.request_id = p.request_id
			WHERE p.trip_id = ? AND r.kind = 'plan_resuggestion'`, tripID).Scan(&found).Error)
		return len(found) > 0
	}, 30*time.Second, 200*time.Millisecond)
	var instance map[string]any
	require.NoError(t, json.Unmarshal([]byte(found[0]), &instance))
	return instance
}

func leaveTrip(t *testing.T, app *testApp, member requestUser, tripID string) {
	t.Helper()
	left := authorizedJSON(t, app, member.token, http.MethodPost, "/api/v1/trips/"+tripID+"/leave", nil)
	require.Equal(t, http.StatusOK, left.Code, left.Body.String())
}

// TestUC_07_0001_Alternative_SuggestingAgainForgetsTheDepartedDeclaration is the post-condition of UC-03-0003 and
// UC-03-0004: the budget and days the form took from the departed member are taken from those who remain.
func TestUC_07_0001_Alternative_SuggestingAgainForgetsTheDepartedDeclaration(t *testing.T) {
	days := func(span ...string) (spans []map[string]any) {
		for i := 0; i < len(span); i += 2 {
			spans = append(spans, map[string]any{"start_date": span[i], "end_date": span[i+1]})
		}
		return spans
	}
	for name, tc := range map[string]struct {
		asked     map[string]any
		changed   int
		budgetVND float64
		start     string
		days      int
	}{
		"values from the declarations": {
			asked:     map[string]any{"days": 2, "budget_vnd": 900000, "start_date": tripDate(20)},
			budgetVND: 3000000, start: tripDate(19), days: 2,
		},
		"values somebody typed": {
			asked:     map[string]any{"days": 1, "budget_vnd": 800000, "start_date": tripDate(21)},
			budgetVND: 800000, start: tripDate(21), days: 1,
		},
		"a typed start with the declared number of days": {
			asked:     map[string]any{"days": 2, "budget_vnd": 800000, "start_date": tripDate(21)},
			budgetVND: 800000, start: tripDate(21), days: 2,
		},
		"typed days in another open range": {
			asked:     map[string]any{"days": 3, "budget_vnd": 800000, "start_date": tripDate(36)},
			budgetVND: 800000, start: tripDate(36), days: 3,
		},
		"a declaration changed since": {
			asked:     map[string]any{"days": 2, "budget_vnd": 900000, "start_date": tripDate(20)},
			changed:   700000,
			budgetVND: 700000, start: tripDate(19), days: 2,
		},
	} {
		t.Run(name, func(t *testing.T) {
			app, _, worker := newPlanApp(t)
			leader := seedRequestUser(t, app, "plan-forget", "Lan")
			leaver := addTripMember(t, app, leader, "plan-forget-leaver", "Vũ")
			worker.answerFeasible()
			putDeclaration(t, app, leader, map[string]any{"budget_max": 3000000, "dates": days(tripDate(-9), tripDate(-7), tripDate(19), tripDate(22), tripDate(35), tripDate(38)), "status": "confirmed"})
			putDeclaration(t, app, leaver, map[string]any{"budget_max": 900000, "dates": days(tripDate(20), tripDate(21)), "status": "confirmed"})
			first := suggestByButton(t, app, leader, tc.asked)
			require.Equal(t, http.StatusOK, first.code(), first.body())
			if tc.changed > 0 {
				putDeclaration(t, app, leader, map[string]any{"budget_max": tc.changed, "status": "confirmed"})
			}

			leaveTrip(t, app, leaver, leader.tripID)

			again := suggestedAgain(t, app, leader.tripID)
			config, provenance := again["config"].(map[string]any), again["provenance"].(map[string]any)
			assert.InDelta(t, tc.budgetVND, config["money_budget"].(float64)*provenance["money_unit_vnd"].(float64), 1)
			assert.EqualValues(t, tc.days, config["days"])
			assert.Equal(t, tc.start, provenance["start_date"])
		})
	}
}

// TestUC_07_0001_Alternative_SuggestingAgainKeepsConfirmedLimits: the ràng buộc of 4.2 hold for the new gợi ý too,
// except the ones that belong to somebody who is gone.
func TestUC_07_0001_Alternative_SuggestingAgainKeepsConfirmedLimits(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "plan-limits", "Lan")
	silent := addTripMember(t, app, leader, "plan-limits-silent", "Minh")
	recovered := addTripMember(t, app, leader, "plan-limits-recovered", "Hà")
	putDeclaration(t, app, recovered, map[string]any{"condition": "đau gối", "status": "confirmed"})
	leaver := addTripMember(t, app, leader, "plan-limits-leaver", "Vũ")
	worker.answerFeasible()
	putDeclaration(t, app, leaver, map[string]any{"budget_max": 2000000, "status": "confirmed"})
	tired := func(member requestUser, scale float64) map[string]any {
		return map[string]any{"member": member.id, "conditions": []map[string]any{{"quote": "đau gối", "label": "Đau gối",
			"effects": []map[string]any{{"kind": "fatigue_scale", "level": "vừa", "value": scale, "why": "Đi nhẹ."}}}}}
	}
	body, err := json.Marshal(map[string]any{
		"check": true, "days": 2, "budget_vnd": 900000, "start_date": tripDate(20), "max_leg_minutes": 25,
		"inferred": map[string]any{"members": []any{tired(leader, 0.7), tired(silent, 0.6), tired(leaver, 0.6), tired(recovered, 0.6)}, "unapplied": []any{}},
	})
	require.NoError(t, err)
	checked := callSuggestDuringRun(t, app, poller, leader, string(body))
	require.Equal(t, http.StatusOK, checked.status, checked.toolReply)
	solved := replayConditionInput(t, app, poller, leader, checked)
	require.Equal(t, http.StatusOK, solved.status, solved.toolReply)

	// Somebody who had declared nothing leaves without a new gợi ý; their condition must not break the next one.
	leaveTrip(t, app, silent, leader.tripID)
	putDeclaration(t, app, recovered, map[string]any{"condition": "", "status": "confirmed"})
	leaveTrip(t, app, leaver, leader.tripID)

	again := suggestedAgain(t, app, leader.tripID)
	party := again["party"].(map[string]any)
	assert.EqualValues(t, 25, party["max_leg_minutes"])
	limits := party["fatigue_limit"].(map[string]any)
	assert.Len(t, limits, 2)
	assert.InDelta(t, 1031.8*0.7, limits[leader.id], 1e-9)
	assert.InDelta(t, 1031.8, limits[recovered.id], 1e-9, "the note behind the condition is gone")
	assert.NotContains(t, fmt.Sprint(again), "đau gối", "the words of a note are not stored with the phương án")
}

// TestUC_07_0001_Exception_TheLeaderLearnsWhyNothingWasSuggestedAgain is the exception of flow 1.2.
func TestUC_07_0001_Exception_TheLeaderLearnsWhyNothingWasSuggestedAgain(t *testing.T) {
	for name, tc := range map[string]struct {
		leaverBudget int
		reason       string
	}{
		"the solver finds nothing":             {leaverBudget: 2000000, reason: "ngân sách quá thấp"},
		"the budget was the departed member's": {leaverBudget: 900000, reason: "cần chọn lại ngân sách"},
	} {
		t.Run(name, func(t *testing.T) {
			app, _, worker := newPlanApp(t)
			leader := seedRequestUser(t, app, "plan-why", "Lan")
			leaver := addTripMember(t, app, leader, "plan-why-leaver", "Vũ")
			staying := addTripMember(t, app, leader, "plan-why-staying", "Hà")
			room := conversationOf(t, app, leader.tripID)
			worker.answerFeasible()
			putDeclaration(t, app, leaver, map[string]any{"budget_max": tc.leaverBudget, "status": "confirmed"})
			first := suggestByButton(t, app, leader, map[string]any{"days": 2, "budget_vnd": 900000, "start_date": tripDate(20)})
			require.Equal(t, http.StatusOK, first.code(), first.body())
			worker.answerNoPlan("ngân sách quá thấp")
			told := len(app.Matrix.Notices(room))

			leaveTrip(t, app, leaver, leader.tripID)

			require.Eventually(t, func() bool { return len(app.Matrix.Notices(room)) > told }, 30*time.Second, 200*time.Millisecond)
			assert.NotContains(t, app.Matrix.Notices(room)[told], tc.reason, "the reason is for the Trưởng nhóm only")
			var bodies []string
			require.NoError(t, app.DB.Raw(`SELECT body FROM notifications WHERE user_id = ? AND type = 'plan.resuggest_failed'`,
				leader.id).Scan(&bodies).Error)
			require.Len(t, bodies, 1)
			assert.Contains(t, bodies[0], tc.reason)
			assert.Zero(t, notificationCountOfType(t, app, staying.id, "plan.resuggest_failed"))
		})
	}
}

// departureCase is a chuyến đi with one gợi ý, a member who stays and one who has declared and can leave.
type departureCase struct {
	app            *testApp
	worker         *fakeWorker
	leader, leaver requestUser
	room           string
}

func newDepartureCase(t *testing.T, name string) departureCase {
	t.Helper()
	app, _, worker := newPlanApp(t)
	c := departureCase{app: app, worker: worker, leader: seedRequestUser(t, app, name, "Lan")}
	c.leaver = addTripMember(t, app, c.leader, name+"-leaver", "Vũ")
	c.room = conversationOf(t, app, c.leader.tripID)
	worker.answerFeasible()
	putDeclaration(t, app, c.leader, map[string]any{"budget_max": 3000000, "status": "confirmed"})
	putDeclaration(t, app, c.leaver, map[string]any{"budget_max": 900000, "status": "confirmed"})
	first := suggestByButton(t, app, c.leader, map[string]any{"days": 2, "budget_vnd": 900000, "start_date": tripDate(20)})
	require.Equal(t, http.StatusOK, first.code(), first.body())
	return c
}

// notices waits for the message about the new gợi ý and returns every such message.
func (c departureCase) notices(t *testing.T) []string {
	t.Helper()
	var found []string
	require.Eventually(t, func() bool {
		found = nil
		for _, notice := range c.app.Matrix.Notices(c.room) {
			if strings.Contains(notice, "mất hiệu lực") {
				found = append(found, notice)
			}
		}
		return len(found) > 0
	}, 30*time.Second, 200*time.Millisecond)
	return found
}

func TestUC_07_0001_Extra_SuggestingAgainGoesOnWhenTheLeaverHasGone(t *testing.T) {
	c := newDepartureCase(t, "plan-gone")
	ctx, disconnect := context.WithCancel(t.Context())
	duringMatrixCall(c.app, "MemberRemoved", func() error { disconnect(); return nil })

	callLoggedWith(ctx, t, c.app, c.leaver.asFriend(), http.MethodPost, "/trips/"+c.leader.tripID+"/leave", nil)

	assert.Contains(t, c.notices(t)[0], "đã gợi ý lại")
}

func TestUC_07_0001_Extra_SuggestingAgainFollowsTheTripsNewDays(t *testing.T) {
	c := newDepartureCase(t, "plan-moved")
	expect(t, call(t, c.app, c.leader.asFriend(), http.MethodPatch, "/trips/"+c.leader.tripID,
		map[string]any{"start_date": tripDate(30), "end_date": tripDate(32)}), http.StatusOK, "")

	leaveTrip(t, c.app, c.leaver, c.leader.tripID)

	again := suggestedAgain(t, c.app, c.leader.tripID)
	assert.Equal(t, tripDate(30), again["provenance"].(map[string]any)["start_date"])
	assert.EqualValues(t, 3, again["config"].(map[string]any)["days"])
}

func TestUC_07_0001_Exception_TheEarlierDaysHavePassed(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "plan-passed", "Lan")
	leaver := addTripMember(t, app, leader, "plan-passed-leaver", "Vũ")
	worker.answerFeasible()
	putDeclaration(t, app, leaver, map[string]any{"budget_max": 2000000, "status": "confirmed"})
	first := suggestByButton(t, app, leader, map[string]any{"days": 2, "budget_vnd": 900000, "start_date": tripDate(-3)})
	require.Equal(t, http.StatusOK, first.code(), first.body())

	leaveTrip(t, app, leaver, leader.tripID)

	require.Eventually(t, func() bool {
		return notificationCountOfType(t, app, leader.id, "plan.resuggest_failed") == 1
	}, 30*time.Second, 200*time.Millisecond)
	assert.Equal(t, 1, worker.tookJobs(), "nothing is solved for days nobody can take")
}

func TestUC_07_0001_Extra_TwoDeparturesAnnounceOneNewSuggestion(t *testing.T) {
	c := newDepartureCase(t, "plan-two")
	second := addTripMember(t, c.app, c.leader, "plan-two-second", "Minh")
	putDeclaration(t, c.app, second, map[string]any{"budget_max": 1000000, "status": "confirmed"})
	solve := c.worker.augment
	var once sync.Once
	c.worker.respond(func(job service.SolverJob) any {
		// The second member leaves while the gợi ý caused by the first is being solved.
		once.Do(func() { leaveTrip(t, c.app, second, c.leader.tripID) })
		return solve(job)
	})

	leaveTrip(t, c.app, c.leaver, c.leader.tripID)

	again := suggestedAgain(t, c.app, c.leader.tripID)
	budget := again["config"].(map[string]any)["money_budget"].(float64) * again["provenance"].(map[string]any)["money_unit_vnd"].(float64)
	assert.InDelta(t, 3000000, budget, 1, "neither departed member's budget is used")
	assert.Len(t, c.notices(t), 1)
	assert.Equal(t, int64(1), countRows(t, c.app, `SELECT count(DISTINCT request_id) FROM itinerary_plans
		JOIN system_requests USING (request_id) WHERE trip_id = ? AND kind = 'plan_resuggestion'`, c.leader.tripID))
}

func TestUC_07_0001_Extra_AFailedSuggestionReplacedByALaterOneStaysSilent(t *testing.T) {
	c := newDepartureCase(t, "plan-late")
	second := addTripMember(t, c.app, c.leader, "plan-late-second", "Minh")
	putDeclaration(t, c.app, second, map[string]any{"budget_max": 1000000, "status": "confirmed"})
	feasible := c.worker.augment
	c.worker.answerNoPlan("ngân sách quá thấp")
	refuse := c.worker.augment
	var solves int
	c.worker.respond(func(job service.SolverJob) any {
		solves++
		if solves > 1 {
			return feasible(job)
		}
		leaveTrip(t, c.app, second, c.leader.tripID)
		return refuse(job)
	})

	leaveTrip(t, c.app, c.leaver, c.leader.tripID)

	suggestedAgain(t, c.app, c.leader.tripID)
	notices := c.notices(t)
	require.Len(t, notices, 1)
	assert.Contains(t, notices[0], "đã gợi ý lại")
	assert.Zero(t, notificationCountOfType(t, c.app, c.leader.id, "plan.resuggest_failed"))
}

func TestUC_07_0001_Exception_ASuggestionThatCannotBeFiledIsNotAnnounced(t *testing.T) {
	c := newDepartureCase(t, "plan-unfiled")
	failWrites(t, c.app, "system_requests", "INSERT")

	leaveTrip(t, c.app, c.leaver, c.leader.tripID)

	assert.Contains(t, c.notices(t)[0], "chưa lập được phương án mới")
	assert.Equal(t, int64(1), notificationCountOfType(t, c.app, c.leader.id, "plan.resuggest_failed"))
}

func TestUC_07_0001_Exception_SomebodyLeavesWhileASuggestionIsBuilt(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "plan-build", "Lan")
	leaver := addTripMember(t, app, leader, "plan-build-leaver", "Vũ")
	worker.answerFeasible()
	slowUpdates(t, app, "group_members")

	left, suggested := overlap(
		func() groupReply { return leave(t, app, leaver.asFriend(), leader.tripID) },
		func() groupReply {
			return call(t, app, leader.asFriend(), http.MethodPost, "/trips/"+leader.tripID+"/plans/suggest",
				map[string]any{"days": 2, "budget_vnd": 900000, "start_date": tripDate(20)})
		})

	require.Equal(t, http.StatusOK, left.Status, left.Code)
	assert.Equal(t, "GROUP_CHANGED", suggested.Code, "the accepted parameters counted the one who left")
	assert.Zero(t, worker.tookJobs())
}

func TestUC_07_0001_Extra_FailedSuggestionsDoNotPushOutTheHistory(t *testing.T) {
	app, poller, worker := newPlanApp(t, func(c *config.Config) { c.Plans.HistoryRuns = 1 })
	leader := seedRequestUser(t, app, "plan-crowded", "Lan")
	worker.answerFeasible()
	first := suggestByButton(t, app, leader, map[string]any{"days": 2, "budget_vnd": 900000, "start_date": "2026-12-20"})
	require.Equal(t, http.StatusOK, first.code(), first.body())
	worker.answerNoPlan("ngân sách quá thấp")
	callConfirmedSuggestDuringRun(t, app, poller, leader, `{"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)

	seen := authorizedJSON(t, app, leader.token, http.MethodGet, "/api/v1/trips/"+leader.tripID+"/plans/history", nil)

	require.Equal(t, http.StatusOK, seen.Code, seen.Body.String())
	assert.Contains(t, seen.Body.String(), first.plan(t).Data.ID)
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

	sent := sendConfirmedSuggest(t, app, poller, member,
		`{"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`, func(call harnessCall, body string) {
			answer := suggestByTool(t, app, call.Token, body)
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

// TestUC_07_0001_Extra_InstanceUsesNeutralValuesAndPlaceChoices proves the enqueued
// values: category/activity/avoid keywords add no bonus, preferred gets the configured
// multiplier for its member only, and a personal required place remains mandatory.
func TestUC_07_0001_Extra_InstanceUsesNeutralValuesAndPlaceChoices(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "plan-instance", "Tú")
	member := addTripMember(t, app, leader, "plan-instance-2", "Vy")
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements (user_id, trip_id, budget_max, travel_pace, status)
		VALUES (?, ?, 800000, 'relaxed', 'confirmed')`, member.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_place_types (user_id, trip_id, place_type)
		VALUES (?, ?, 'art')`, member.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_activities (user_id, trip_id, activity)
		VALUES (?, ?, 'history')`, member.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_avoid_items (user_id, trip_id, avoid_item)
		VALUES (?, ?, 'leisure')`, member.id, leader.tripID).Error)
	preferredID := placeIDNamed(t, app, "Mural")
	requiredID := placeIDNamed(t, app, "0 km")
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_places (user_id, trip_id, place_id, level)
		VALUES (?, ?, ?, 'preferred'), (?, ?, ?, 'required')`,
		member.id, leader.tripID, preferredID, member.id, leader.tripID, requiredID).Error)
	worker.answerFeasible()

	suggested := suggestByButton(t, app, leader, map[string]any{"days": 2, "budget_vnd": 1200000, "start_date": "2026-12-20"})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())

	instance := enqueuedInstance(t, worker)
	party := instance["party"].(map[string]any)
	members := party["members"].([]any)
	require.Len(t, members, 2, "one party member per active nhóm member")
	assert.InDelta(t, 0.5, members[0].(map[string]any)["weight"], 1e-9)
	assert.InDelta(t, 0.5, members[1].(map[string]any)["weight"], 1e-9)
	assert.InDelta(t, 710.4, party["fatigue_limit"].(map[string]any)[member.id], 1e-9)

	poiCount := 0
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["kind"] == "base" {
			continue
		}
		poiCount++
		values := place["values"].(map[string]any)
		assert.InDelta(t, 1.0, values[leader.id], 1e-9, "every POI is neutral for Tú")
		expected := 1.0
		if place["id"] == preferredID {
			expected = 2.0 // plans.defaults.value_weights.preferred_factor
		}
		assert.InDelta(t, expected, values[member.id], 1e-9,
			"only Vy's explicit preferred place is boosted; keyword lists have no effect")
		assert.Equal(t, place["id"] == requiredID, place["mandatory"], "required stays mandatory")
	}
	assert.Positive(t, poiCount)

	config := instance["config"].(map[string]any)
	assert.InDelta(t, 1200.0, config["money_budget"], 1e-9)
	assert.InDelta(t, 2, config["days"], 1e-9)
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

func TestUC_07_0001_Extra_AgentCheckNeedsDays(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "agent-needs-days", "An")
	worker.answerFeasible()

	answer := callSuggestDuringRun(t, app, poller, member,
		`{"check":true,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	outcome := answer.outcome(t)
	assert.Equal(t, "needs_input", outcome.Status)
	require.Len(t, outcome.Missing, 1)
	assert.Equal(t, "days", outcome.Missing[0].Field)
	assert.Equal(t, "Chuyến đi kéo dài mấy ngày?", outcome.Missing[0].Question)
	assert.Equal(t, "integer", outcome.Missing[0].Type)
	assert.Equal(t, float64(1), outcome.Missing[0].Min)
	assert.Equal(t, float64(7), outcome.Missing[0].Max)
	assert.Equal(t, "2026-12-20", outcome.Known["start_date"])
	assert.Zero(t, worker.tookJobs(), "check must not queue a solve")
}

func TestUC_07_0001_Extra_AgentCheckNeedsBudgetAndStartDate(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "agent-needs-budget", "Bình")
	worker.answerFeasible()

	answer := callSuggestDuringRun(t, app, poller, member, `{"check":true,"days":2}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	outcome := answer.outcome(t)
	assert.Equal(t, "needs_input", outcome.Status)
	require.Len(t, outcome.Missing, 2)
	assert.Equal(t, "budget_vnd", outcome.Missing[0].Field)
	assert.Equal(t, "vnd", outcome.Missing[0].Type)
	assert.Contains(t, outcome.Missing[0].Question, "Ngân sách")
	assert.Equal(t, "start_date", outcome.Missing[1].Field)
	assert.Equal(t, "date", outcome.Missing[1].Type)
	assert.Equal(t, float64(2), outcome.Known["days"])
	assert.Zero(t, worker.tookJobs())

	require.NoError(t, app.DB.Exec("UPDATE trips SET start_date = '2026-12-20', end_date = '2026-12-21' WHERE trip_id = ?", member.tripID).Error)
	answer = callSuggestDuringRun(t, app, poller, member, `{"check":true,"days":2}`)
	outcome = answer.outcome(t)
	assert.Equal(t, "needs_input", outcome.Status)
	require.Len(t, outcome.Missing, 1, "a dated trip must ask only for the missing budget")
	assert.Equal(t, "budget_vnd", outcome.Missing[0].Field)
	assert.Equal(t, "2026-12-20", outcome.Known["start_date"])
}

func TestUC_07_0001_Extra_AgentCheckRejectsDatesAndUnknownPlaces(t *testing.T) {
	for name, tc := range map[string]struct {
		body, field, rule string
	}{
		"bad format":    {`{"check":true,"days":2,"budget_vnd":900000,"start_date":"20-12-2026"}`, "start_date", "INVALID_FORMAT"},
		"before trip":   {`{"check":true,"days":2,"budget_vnd":900000,"start_date":"2026-12-01"}`, "start_date", "BEFORE_TRIP"},
		"beyond trip":   {`{"check":true,"days":4,"budget_vnd":900000,"start_date":"2026-12-20"}`, "start_date", "AFTER_TRIP"},
		"unknown place": {`{"check":true,"days":2,"budget_vnd":900000,"start_date":"2026-12-20","must_visit":["Nha hat Ho Guom 2"]}`, "must_visit", "UNKNOWN_PLACE"},
	} {
		t.Run(name, func(t *testing.T) {
			app, poller, worker := newPlanApp(t)
			member := seedRequestUser(t, app, "agent-invalid-"+tc.field, "Chi")
			require.NoError(t, app.DB.Exec("UPDATE trips SET start_date = '2026-12-15', end_date = '2026-12-22' WHERE trip_id = ?", member.tripID).Error)
			worker.answerFeasible()

			answer := callSuggestDuringRun(t, app, poller, member, tc.body)
			require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
			outcome := answer.outcome(t)
			assert.Equal(t, "invalid", outcome.Status)
			require.Len(t, outcome.Errors, 1)
			assert.Equal(t, tc.field, outcome.Errors[0].Field)
			assert.Equal(t, tc.rule, outcome.Errors[0].Rule)
			assert.NotEmpty(t, outcome.Errors[0].Message)
			if tc.rule == "UNKNOWN_PLACE" {
				require.NotEmpty(t, outcome.Errors[0].Suggestions)
				assert.Equal(t, "Nhà hát Hồ Gươm", outcome.Errors[0].Suggestions[0])
				assert.LessOrEqual(t, len(outcome.Errors[0].Suggestions), 3)
			}
			assert.Zero(t, worker.tookJobs())
		})
	}
}

func TestUC_07_0001_Extra_AgentCheckReadyResolvesPlaceNamesWithoutQueueing(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "agent-ready", "Danh")
	putSettingsRaw(t, app, member.token, map[string]any{"confirm_plan_parameters": false})
	worker.answerFeasible()

	answer := callSuggestDuringRun(t, app, poller, member,
		`{"check":true,"days":2,"budget_vnd":900000,"start_date":"2026-12-20","must_visit":["nHa hAt hO gUoM"]}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	outcome := answer.outcome(t)
	assert.Equal(t, "ready", outcome.Status)
	assert.Equal(t, 2, outcome.Input.Days)
	assert.Equal(t, 1, outcome.Input.PlanCount)
	assert.Equal(t, int64(900000), outcome.Input.BudgetVND)
	assert.Equal(t, "2026-12-20", outcome.Input.StartDate)
	require.Equal(t, []string{placeIDNamed(t, app, "Nhà hát Hồ Gươm")}, outcome.Input.MustVisit)
	assert.Zero(t, worker.tookJobs(), "ready is validation only")
}

func TestUC_07_0001_Extra_AgentInfeasibleReturnsRelaxation(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "agent-infeasible", "Ha")
	worker.respond(func(job service.SolverJob) any {
		reason := "budget prevents every mandatory route"
		return map[string]any{
			"schema": "harmotrek-solve-output/1", "plan_id": job.PlanID, "status": "no_feasible_plan",
			"reason": reason, "constraint": "budget",
			"relax": []map[string]any{{"field": "budget_vnd", "to": 620000}},
			"plans": []any{}, "metadata": map[string]any{"method": "fake", "seed": 1},
		}
	})

	answer := callConfirmedSuggestDuringRun(t, app, poller, member,
		`{"days":2,"budget_vnd":20000,"start_date":"2026-12-20"}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	outcome := answer.outcome(t)
	assert.Equal(t, "infeasible", outcome.Status)
	assert.Equal(t, "BUDGET_TOO_LOW", outcome.Reason)
	assert.Contains(t, outcome.Detail, "620.000")
	require.Equal(t, []agentRelax{{Field: "budget_vnd", To: 620000}}, outcome.Relax)
	assert.Equal(t, 1, worker.tookJobs(), "the real call did ask the solver")
}

func TestUC_07_0001_Extra_AgentOKHasTypedOutcome(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "agent-ok", "Linh")
	worker.answerFeasible()

	answer := callConfirmedSuggestDuringRun(t, app, poller, member,
		`{"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	outcome := answer.outcome(t)
	assert.Equal(t, "ok", outcome.Status)
	assert.Equal(t, 1, outcome.Requested)
	assert.Equal(t, 1, outcome.Found)
	assert.True(t, outcome.DiversitySatisfied)
	assert.Len(t, outcome.Plans, 1)
	assert.Equal(t, 1, worker.tookJobs())
}

// TestUC_07_0001_Extra_AgentCheckExposesMergedParameters proves the tool and the standalone
// view share one read model, while explicit sender values still take priority and retain the
// Wave 1 plan-count and leg-cap fields.
func TestUC_07_0001_Extra_AgentCheckExposesMergedParameters(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "agent-parameters", "Tham số")
	required := placeIDNamed(t, app, "0 km")
	declaration := fullDeclaration(required)
	declaration["dates"] = []map[string]any{{"start_date": "2027-01-10", "end_date": "2027-01-12"}}
	declaration["budget_max"] = int64(1_100_000)
	putDeclaration(t, app, member, declaration)

	answer := callSuggestDuringRun(t, app, poller, member, `{"check":true}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	review := toolPlanParameters(t, answer)
	assert.Equal(t, "needs_review", review.Status)
	assert.Empty(t, review.MissingFields)
	assertParameter(t, review.Fields, "days", "member_requirement", float64(3))
	assertParameter(t, review.Fields, "start_date", "member_requirement", "2027-01-10")
	assertParameter(t, review.Fields, "budget_vnd", "member_requirement", float64(1_100_000))
	assert.Equal(t, review, getPlanParameters(t, app, member).Data, "the tool check and GET expose the same base shape")
	assert.Zero(t, worker.tookJobs())

	answer = callSuggestDuringRun(t, app, poller, member,
		`{"check":true,"days":2,"plan_count":2,"budget_vnd":900000,"start_date":"2027-01-11","max_leg_minutes":12.5,"must_visit":["0 km"]}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	ready := toolPlanParameters(t, answer)
	assert.Equal(t, "needs_review", ready.Status)
	assertParameter(t, ready.Fields, "days", "user", float64(2))
	assertParameter(t, ready.Fields, "plan_count", "user", float64(2))
	assertParameter(t, ready.Fields, "budget_vnd", "user", float64(900000))
	assertParameter(t, ready.Fields, "start_date", "user", "2027-01-11")
	assertParameter(t, ready.Fields, "max_leg_minutes", "user", 12.5)
	require.Len(t, ready.RequiredPlaces, 1)
	assert.Equal(t, required, ready.RequiredPlaces[0].PlaceID)
	assert.Equal(t, "user", ready.RequiredPlaces[0].Source)
	outcome := answer.outcome(t)
	assert.Equal(t, 2, outcome.Input.PlanCount)
	require.NotNil(t, outcome.Input.MaxLegMinutes)
	assert.InDelta(t, 12.5, *outcome.Input.MaxLegMinutes, 1e-9)
	assert.Zero(t, worker.tookJobs())
}

// TestUC_07_0001_Alternative_AgentSolveUsesMergedDefaults proves derived values reach the
// existing solve path when the caller proceeds after review, not just the display payload.
func TestUC_07_0001_Alternative_AgentSolveUsesMergedDefaults(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "agent-merged-solve", "Dữ liệu nhóm")
	declaration := fullDeclaration()
	declaration["dates"] = []map[string]any{{"start_date": "2027-01-10", "end_date": "2027-01-11"}}
	declaration["budget_max"] = int64(800000)
	putDeclaration(t, app, member, declaration)
	worker.answerFeasible()

	answer := callConfirmedSuggestDuringRun(t, app, poller, member, `{"inferred":{"members":[],"unapplied":[]}}`)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	assert.Equal(t, "ok", answer.outcome(t).Status)
	instance := enqueuedInstance(t, worker)
	assert.Equal(t, "2027-01-10", instance["provenance"].(map[string]any)["start_date"])
	config := instance["config"].(map[string]any)
	assert.InDelta(t, 2, config["days"], 1e-9)
	assert.InDelta(t, 800, config["money_budget"], 1e-9)
	assert.Equal(t, 1, worker.tookJobs())
}

func conditionToolBody(t *testing.T, memberID string, check bool, effects []map[string]any, unapplied []map[string]any) string {
	t.Helper()
	if unapplied == nil {
		unapplied = []map[string]any{}
	}
	body := map[string]any{
		"check": check, "days": 2, "budget_vnd": 900000, "start_date": "2026-12-20",
		"inferred": map[string]any{
			"members": []map[string]any{{"member": memberID, "conditions": []map[string]any{{
				"quote": "đau gối, chịu nóng kém", "label": "Đau gối và sợ nóng", "effects": effects,
			}}}},
			"unapplied": unapplied,
		},
	}
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	return string(encoded)
}

func replayConditionInput(t *testing.T, app *testApp, poller *fakePoller, member planUser, checked *planResponse) *planResponse {
	t.Helper()
	var envelope struct {
		Data struct {
			Input map[string]any `json:"input"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(checked.toolReply), &envelope), checked.toolReply)
	require.NotEmpty(t, envelope.Data.Input, "Gin returns the normalized solve input")
	envelope.Data.Input["check"] = false
	body, err := json.Marshal(envelope.Data.Input)
	require.NoError(t, err)
	return callConfirmedSuggestDuringRun(t, app, poller, member, string(body))
}

func conditionInstancePlace(t *testing.T, instance map[string]any, placeID string) map[string]any {
	t.Helper()
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["id"] == placeID {
			return place
		}
	}
	t.Fatalf("place %s is absent from the enqueued instance", placeID)
	return nil
}

func assertPlainConditionText(t *testing.T, review planParametersBody) {
	t.Helper()
	for _, condition := range review.Conditions {
		for _, effect := range condition.Effects {
			assert.NotContains(t, effect.Text, effect.Kind, "the sentence is plain language, not an internal field name")
			assert.NotRegexp(t, `[0-9]`, effect.Text, "effect numbers stay out of the user-facing sentence")
		}
	}
	for _, messages := range [][]planParameterMessageBody{review.Warnings, review.Unapplied, review.Conflicts} {
		for _, message := range messages {
			assert.NotEmpty(t, message.Text)
			for _, internal := range []string{"fatigue_scale", "value_factor", "avoid_hours", "max_leg_minutes", "tags_any"} {
				assert.NotContains(t, message.Text, internal)
			}
		}
	}
}

// TestUC_07_0001_Alternative_ConditionEffectsReachTheEnqueuedInstance is the scripted-LLM
// acceptance path for all five kinds: check once, replay Gin's own input, then inspect the real job.
func TestUC_07_0001_Alternative_ConditionEffectsReachTheEnqueuedInstance(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "conditions-all", "Khánh")
	valued := placeIDNamed(t, app, "Mural")
	excluded := placeIDNamed(t, app, "Rose")
	require.NoError(t, app.DB.Exec(`UPDATE places SET osm_tags = osm_tags || '{"highway":"steps"}'::jsonb WHERE place_id = ?`, valued).Error)
	require.NoError(t, app.DB.Exec(`UPDATE places SET osm_tags = osm_tags || '{"wheelchair":"no"}'::jsonb WHERE place_id = ?`, excluded).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements (user_id, trip_id, budget_max, travel_pace, status)
		VALUES (?, ?, 900000, 'normal', 'confirmed')`, member.id, member.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_places (user_id, trip_id, place_id, level) VALUES (?, ?, ?, 'preferred')`, member.id, member.tripID, valued).Error)
	worker.answerFeasible()

	body := conditionToolBody(t, member.id, true, []map[string]any{
		{"kind": "fatigue_scale", "level": "vừa", "value": 0.7, "why": "Đi lại nhẹ nhàng hơn."},
		{"kind": "value_factor", "match": map[string]any{"tags_any": []string{"steep"}}, "level": "nhẹ", "value": 0.75, "why": "Hạn chế nơi nhiều bậc."},
		{"kind": "exclude", "match": map[string]any{"tags_any": []string{"no_wheelchair"}}, "why": "Không đi nơi không thể tiếp cận."},
		{"kind": "avoid_hours", "match": map[string]any{"tags_any": []string{"outdoor"}}, "hours": []int{11, 16}, "when": map[string]any{"factor": "heat"}, "why": "Tránh nắng giữa trưa."},
		{"kind": "max_leg_minutes", "level": "nặng", "value": 15, "why": "Mỗi chặng cần ngắn."},
	}, nil)
	var raw map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &raw))
	raw["max_leg_minutes"] = 20.0
	bodyBytes, err := json.Marshal(raw)
	require.NoError(t, err)
	checked := callSuggestDuringRun(t, app, poller, member, string(bodyBytes))
	require.Equal(t, http.StatusOK, checked.status, checked.toolReply)
	review := toolPlanParameters(t, checked)
	assert.Equal(t, "needs_review", review.Status, "inferred conditions are visible before solving")
	require.Len(t, review.Conditions, 1)
	assert.Equal(t, "đau gối, chịu nóng kém", review.Conditions[0].Quote)
	assert.Equal(t, "Đau gối và sợ nóng", review.Conditions[0].Label)
	require.Len(t, review.Conditions[0].Effects, 5)
	assert.Empty(t, review.Warnings)
	assertPlainConditionText(t, review)
	assert.Zero(t, worker.tookJobs())

	solved := replayConditionInput(t, app, poller, member, checked)
	require.Equal(t, http.StatusOK, solved.status, solved.toolReply)
	assert.Equal(t, "ok", solved.outcome(t).Status)
	instance := enqueuedInstance(t, worker)
	party := instance["party"].(map[string]any)
	assert.InDelta(t, 1031.8*0.7, party["fatigue_limit"].(map[string]any)[member.id], 1e-9)
	assert.InDelta(t, 15, party["max_leg_minutes"], 1e-9, "the condition beats the looser request cap")
	place := conditionInstancePlace(t, instance, valued)
	assert.InDelta(t, 1.5, place["values"].(map[string]any)[member.id], 1e-9, "the preferred factor survives the condition product clamp")
	windows := place["windows"].(map[string]any)
	assert.Equal(t, []any{[]any{611.0, 660.0}, []any{960.0, 1244.0}}, windows["1"], "the hot hours split day one's window")
	assert.Equal(t, []any{[]any{2051.0, 2100.0}, []any{2400.0, 2684.0}}, windows["2"], "the same cut is shifted onto day two")
	for _, raw := range instance["places"].([]any) {
		assert.NotEqual(t, excluded, raw.(map[string]any)["id"], "an inaccessible place is absent for the whole group")
	}
}

// TestUC_07_0001_Alternative_ConditionRangesValidateAndDefault proves midpoint filling,
// level warnings and absolute refusal for every quantified effect, without queueing a job.
func TestUC_07_0001_Alternative_ConditionRangesValidateAndDefault(t *testing.T) {
	for name, tc := range map[string]struct {
		kind  string
		level string
		want  float64
	}{
		"fatigue midpoint": {"fatigue_scale", "vừa", 0.7},
		"value midpoint":   {"value_factor", "vừa", 0.575},
		"leg midpoint":     {"max_leg_minutes", "vừa", 32.5},
	} {
		t.Run(name, func(t *testing.T) {
			app, poller, worker := newPlanApp(t)
			member := seedRequestUser(t, app, "condition-midpoint", "Giữa mức")
			effect := map[string]any{"kind": tc.kind, "level": tc.level}
			if tc.kind == "value_factor" {
				effect["match"] = map[string]any{"tags_any": []string{"steep"}}
			}
			checked := callSuggestDuringRun(t, app, poller, member, conditionToolBody(t, member.id, true, []map[string]any{effect}, nil))
			require.Equal(t, http.StatusOK, checked.status, checked.toolReply)
			var inferred struct {
				Members []struct {
					Conditions []struct {
						Effects []struct {
							Value *float64 `json:"value"`
						} `json:"effects"`
					} `json:"conditions"`
				} `json:"members"`
			}
			require.NoError(t, json.Unmarshal(checked.outcome(t).Input.Inferred, &inferred), checked.toolReply)
			require.NotNil(t, inferred.Members[0].Conditions[0].Effects[0].Value)
			assert.InDelta(t, tc.want, *inferred.Members[0].Conditions[0].Effects[0].Value, 1e-9)
			assert.Zero(t, worker.tookJobs())
		})
	}

	for name, tc := range map[string]struct {
		effect map[string]any
		valid  bool
	}{
		"outside level warns":      {map[string]any{"kind": "fatigue_scale", "level": "nhẹ", "value": 0.7}, true},
		"fatigue outside absolute": {map[string]any{"kind": "fatigue_scale", "level": "nặng", "value": 0.01}, false},
		"value outside absolute":   {map[string]any{"kind": "value_factor", "match": map[string]any{"tags_any": []string{"steep"}}, "level": "nặng", "value": 1.2}, false},
		"leg cap outside absolute": {map[string]any{"kind": "max_leg_minutes", "level": "nặng", "value": 2}, false},
	} {
		t.Run(name, func(t *testing.T) {
			app, poller, worker := newPlanApp(t)
			member := seedRequestUser(t, app, "condition-range", "Biên mức")
			checked := callSuggestDuringRun(t, app, poller, member, conditionToolBody(t, member.id, true, []map[string]any{tc.effect}, nil))
			require.Equal(t, http.StatusOK, checked.status, checked.toolReply)
			review := toolPlanParameters(t, checked)
			if tc.valid {
				assert.Equal(t, "needs_review", review.Status)
				require.Len(t, review.Warnings, 1)
				assert.Contains(t, review.Warnings[0].Text, "nhẹ")
				assertPlainConditionText(t, review)
			} else {
				outcome := checked.outcome(t)
				assert.Equal(t, "invalid", outcome.Status)
				require.Len(t, outcome.Errors, 1)
				assert.Equal(t, "inferred", outcome.Errors[0].Field)
				assert.NotRegexp(t, `fatigue_scale|value_factor|max_leg_minutes`, outcome.Errors[0].Message)
			}
			assert.Zero(t, worker.tookJobs())
		})
	}
}

// TestUC_07_0001_Alternative_UnknownConditionTagBecomesUnapplied proves an unknown tag is
// neither guessed nor silently applied, while the sender's raw unapplied note is preserved.
func TestUC_07_0001_Alternative_UnknownConditionTagBecomesUnapplied(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "condition-unknown-tag", "Rõ ghi chú")
	worker.answerFeasible()
	unapplied := []map[string]any{{"quote": "thích không gian thiền", "why": "Chưa có cách áp dụng ghi chú này."}}
	checked := callSuggestDuringRun(t, app, poller, member, conditionToolBody(t, member.id, true, []map[string]any{{
		"kind": "value_factor", "match": map[string]any{"tags_any": []string{"not_a_place_tag"}}, "level": "vừa", "value": 0.5,
	}}, unapplied))
	require.Equal(t, http.StatusOK, checked.status, checked.toolReply)
	review := toolPlanParameters(t, checked)
	assert.Equal(t, "needs_review", review.Status)
	require.Len(t, review.Unapplied, 2)
	assert.Contains(t, review.Unapplied[0].Text+review.Unapplied[1].Text, "thích không gian thiền")
	assert.Contains(t, review.Unapplied[0].Text+review.Unapplied[1].Text, "đau gối, chịu nóng kém")
	assertPlainConditionText(t, review)

	solved := replayConditionInput(t, app, poller, member, checked)
	assert.Equal(t, "ok", solved.outcome(t).Status, solved.toolReply)
	instance := enqueuedInstance(t, worker)
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["kind"] == "base" {
			continue
		}
		values := place["values"].(map[string]any)
		assert.InDelta(t, 1.0, values[member.id], 1e-9, "the unknown tag has no effect")
	}
}

// TestUC_07_0001_Exception_ExcludedRequiredPlaceIsAVisibleConflict rejects both check and
// solve before a worker job exists, and names the place in ordinary language.
func TestUC_07_0001_Exception_ExcludedRequiredPlaceIsAVisibleConflict(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "condition-conflict", "Xung đột")
	required := placeIDNamed(t, app, "Rose")
	require.NoError(t, app.DB.Exec(`UPDATE places SET osm_tags = osm_tags || '{"wheelchair":"no"}'::jsonb WHERE place_id = ?`, required).Error)
	body := conditionToolBody(t, member.id, true, []map[string]any{{
		"kind": "exclude", "match": map[string]any{"tags_any": []string{"no_wheelchair"}},
	}}, nil)
	var raw map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &raw))
	raw["must_visit"] = []string{"Rose"}
	encoded, err := json.Marshal(raw)
	require.NoError(t, err)
	checked := callSuggestDuringRun(t, app, poller, member, string(encoded))
	require.Equal(t, http.StatusOK, checked.status, checked.toolReply)
	review := toolPlanParameters(t, checked)
	assert.Equal(t, "conflict", review.Status)
	require.Len(t, review.Conflicts, 1)
	assert.Equal(t, required, review.Conflicts[0].PlaceID)
	assert.Contains(t, review.Conflicts[0].Text, "Rose")
	assertPlainConditionText(t, review)

	blocked := callSuggestDuringRun(t, app, poller, member, strings.Replace(string(encoded), `"check":true`, `"check":false`, 1))
	assert.Equal(t, "conflict", blocked.outcome(t).Status, blocked.toolReply)
	assert.Zero(t, worker.tookJobs())
}

// TestUC_07_0001_Alternative_ConditionCapsWarnAndStillSolve enforces both configured safety
// caps on the actual job: fatigue cannot fall below the floor and exclusions cannot take over.
func TestUC_07_0001_Alternative_ConditionCapsWarnAndStillSolve(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "condition-caps", "An toàn")
	require.NoError(t, app.DB.Exec(`UPDATE places SET osm_tags = osm_tags || '{"wheelchair":"no"}'::jsonb
		WHERE osm_tags->>'is_base' IS DISTINCT FROM 'true'`).Error)
	worker.answerFeasible()
	checked := callSuggestDuringRun(t, app, poller, member, conditionToolBody(t, member.id, true, []map[string]any{
		{"kind": "fatigue_scale", "level": "nặng", "value": 0.1},
		{"kind": "exclude", "match": map[string]any{"tags_any": []string{"no_wheelchair"}}},
	}, nil))
	review := toolPlanParameters(t, checked)
	assert.GreaterOrEqual(t, len(review.Warnings), 2, "one warning for each cap")
	assertPlainConditionText(t, review)

	solved := replayConditionInput(t, app, poller, member, checked)
	assert.Equal(t, "ok", solved.outcome(t).Status, solved.toolReply)
	instance := enqueuedInstance(t, worker)
	party := instance["party"].(map[string]any)
	assert.InDelta(t, 1031.8*0.25, party["fatigue_limit"].(map[string]any)[member.id], 1e-9)
	remaining := 0
	for _, raw := range instance["places"].([]any) {
		if raw.(map[string]any)["kind"] != "base" {
			remaining++
		}
	}
	assert.Equal(t, 45, remaining, "only one quarter of the sixty seeded places may be excluded")
}

// TestUC_07_0001_Extra_TheReviewFormHidesWhatOthersDidNotShare is flow 1.1 going through step 3.
func TestUC_07_0001_Extra_TheReviewFormHidesWhatOthersDidNotShare(t *testing.T) {
	app, poller, _ := newPlanApp(t)
	sender := seedRequestUser(t, app, "form-private", "Lan")
	other := addTripMember(t, app, sender, "form-private-other", "Vũ")
	putDeclaration(t, app, other, fullDeclaration(placeIDNamed(t, app, "0 km")))

	checked := callSuggestDuringRun(t, app, poller, sender, conditionToolBody(t, other.id, true, []map[string]any{
		{"kind": "fatigue_scale", "level": "nhẹ", "value": 0.9},
	}, []map[string]any{{"quote": "ít cầu thang", "why": "Chưa có cách áp dụng."}}))

	form := checked.outcome(t).Form
	require.NotNil(t, form, checked.toolReply)
	shown, err := json.Marshal(form)
	require.NoError(t, err)
	assert.NotContains(t, strings.ToLower(string(shown)), "đau gối")
	assert.NotContains(t, string(shown), "cầu thang")
	assert.Empty(t, form.Places)
	assert.Contains(t, string(shown), "cường độ nhẹ nhàng", "the effect to confirm is still shown")

	require.NoError(t, app.DB.Exec(`UPDATE places SET osm_tags = osm_tags || '{"wheelchair":"no"}' WHERE place_id = ?`,
		placeIDNamed(t, app, "0 km")).Error)
	excluding := callSuggestDuringRun(t, app, poller, sender, conditionToolBody(t, other.id, true, []map[string]any{
		{"kind": "exclude", "match": map[string]any{"tags_any": []string{"no_wheelchair"}}},
	}, nil))
	form = excluding.outcome(t).Form
	require.NotNil(t, form, excluding.toolReply)
	require.Len(t, form.Conflicts, 1)
	assert.NotContains(t, form.Conflicts[0].Text, "0 km", "which place another member requires is theirs to share")
}

func TestUC_07_0001_Alternative_ConfirmationFormIsCompleteAndSingular(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "confirm-form", "Ngọc")
	preferred := placeIDNamed(t, app, "Mural")
	putDeclaration(t, app, member, fullDeclaration())
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_places (user_id, trip_id, place_id, level)
		VALUES (?, ?, ?, 'preferred')`, member.id, member.tripID, preferred).Error)

	initial := callSuggestDuringRun(t, app, poller, member,
		`{"check":true,"days":2,"budget_vnd":900000,"start_date":"2027-01-10"}`)
	assert.Equal(t, "needs_review", initial.outcome(t).Status, initial.toolReply)
	assert.Nil(t, initial.outcome(t).Form, "notes are inferred once before the review form is shown")
	assert.Zero(t, worker.tookJobs())

	checked := callSuggestDuringRun(t, app, poller, member, conditionToolBody(t, member.id, true, []map[string]any{
		{"kind": "fatigue_scale", "level": "nhẹ", "value": 0.7},
	}, []map[string]any{{"quote": "muốn không gian thiền", "why": "Chưa có cách áp dụng ghi chú này."}}))
	outcome := checked.outcome(t)
	assert.Equal(t, "needs_review", outcome.Status, checked.toolReply)
	require.NotNil(t, outcome.Form, checked.toolReply)
	assert.Equal(t, "plan_parameters", outcome.Form.Kind)
	require.NotNil(t, reviewQuestion(outcome.Form, "days"))
	assert.Equal(t, float64(2), reviewQuestion(outcome.Form, "days").Value)
	assert.Equal(t, "user", reviewQuestion(outcome.Form, "days").Source)
	assert.Equal(t, "Tôi vừa nói", reviewQuestion(outcome.Form, "days").SourceLabel)
	require.NotNil(t, reviewQuestion(outcome.Form, "plan_count"))
	assert.Equal(t, float64(1), reviewQuestion(outcome.Form, "plan_count").Value)
	assert.Equal(t, "Mặc định", reviewQuestion(outcome.Form, "plan_count").SourceLabel)
	for _, id := range []string{"days", "plan_count", "budget_vnd", "start_date", "end_date", "max_leg_minutes", "must_visit", "avoid", "members.0.fields.travel_pace"} {
		assert.NotNil(t, reviewQuestion(outcome.Form, id), "prefilled form includes %s", id)
	}
	require.Len(t, outcome.Form.Places, 1)
	assert.Equal(t, preferred, outcome.Form.Places[0].PlaceID)
	assert.True(t, outcome.Form.Places[0].Preferred)
	assert.Equal(t, "Yêu cầu của chuyến đi", outcome.Form.Places[0].SourceLabel)
	assert.NotEmpty(t, outcome.Form.Warnings)
	assert.NotEmpty(t, outcome.Form.Unapplied)
	var levelQuestion *agentReviewQuestion
	for index := range outcome.Form.Questions {
		question := &outcome.Form.Questions[index]
		assert.NotContains(t, question.Prompt, "fatigue_scale")
		assert.NotContains(t, question.Prompt, "0.7")
		if question.Type == "choice" && strings.Contains(question.Prompt, "đau gối, chịu nóng kém") {
			levelQuestion = question
		}
	}
	require.NotNil(t, levelQuestion, "a quote-bearing plain sentence has a level picker: %#v", outcome.Form.Questions)
	assert.Equal(t, "nhẹ", levelQuestion.Value)
	assert.Len(t, levelQuestion.Options, 3)
	assert.ElementsMatch(t, []string{"nhẹ", "vừa", "nặng"}, []string{
		levelQuestion.Options[0].Value, levelQuestion.Options[1].Value, levelQuestion.Options[2].Value,
	})

	var requestID string
	var issued json.RawMessage
	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Cho mình xem lại tham số"), func() {
		call := poller.next(t)
		args := conditionToolBody(t, member.id, true, []map[string]any{
			{"kind": "fatigue_scale", "level": "nhẹ", "value": 0.7},
		}, nil)
		answer := suggestByTool(t, app, call.Token, args)
		require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
		require.NotNil(t, answer.outcome(t).Form)
		var envelope struct {
			Data struct {
				Form json.RawMessage `json:"form"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal([]byte(answer.toolReply), &envelope))
		issued = envelope.Data.Form
		requestID = call.RunID
		require.Equal(t, http.StatusOK, suggestPausedWith(t, poller, call, "confirm-parameters", args, answer.toolReply))
	})
	require.Equal(t, http.StatusOK, sent.Code, sent.Body.String())
	assert.Equal(t, "completed", waitForRequest(t, app, member, requestID))
	requests := requestList(t, app, member).Data.Requests
	require.NotEmpty(t, requests)
	stored := requests[len(requests)-1]
	assert.Equal(t, requestID, stored.ID)
	require.Len(t, stored.ToolCalls, 2, "one check produces exactly one structured form")
	assert.Equal(t, "suggest_itinerary", stored.ToolCalls[0].ToolName)
	assert.Equal(t, "ask_user", stored.ToolCalls[1].ToolName, "Gin asks its own form; the model relays nothing")
	assert.Equal(t, "confirm-parameters-form", pendingQuestionOf(t, stored))
	assert.JSONEq(t, string(issued), string(stored.ToolCalls[1].Args), "the stored question is Gin's form verbatim")
	assert.Zero(t, worker.tookJobs(), "review never queues a solve")
}

func TestUC_07_0001_Alternative_MissingParameterFormReplaySolvesOnce(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "confirm-missing-replay", "Điền biểu mẫu")
	worker.answerFeasible()

	body := map[string]any{}
	require.NoError(t, json.Unmarshal([]byte(conditionToolBody(t, member.id, true, []map[string]any{{
		"kind": "fatigue_scale", "level": "vừa",
	}}, nil)), &body))
	for _, field := range []string{"days", "budget_vnd", "start_date"} {
		delete(body, field)
	}
	body["plan_count"] = 2
	body["max_leg_minutes"] = 12.5
	body["must_visit"] = []string{"Nhà hát Hồ Gươm"}
	body["avoid"] = []string{"Rose"}
	body["external_factors"] = map[string]any{"heat": 0.8}
	encoded, err := json.Marshal(body)
	require.NoError(t, err)

	answers := map[string]any{"days": 3, "plan_count": 2, "budget_vnd": 1_200_000, "start_date": "2026-12-20"}
	var replay map[string]any
	first := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Lên lịch giúp tôi"), func() {
		call := poller.next(t)
		checked := suggestByTool(t, app, call.Token, string(encoded))
		require.Equal(t, http.StatusOK, checked.status, checked.toolReply)
		outcome := checked.outcome(t)
		assert.Equal(t, "needs_input", outcome.Status)
		require.NotNil(t, outcome.Form, checked.toolReply)
		assert.ElementsMatch(t, []string{"days", "budget_vnd", "start_date"}, []string{
			outcome.Missing[0].Field, outcome.Missing[1].Field, outcome.Missing[2].Field,
		})

		var envelope struct {
			Data struct {
				Input map[string]any `json:"input"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal([]byte(checked.toolReply), &envelope), checked.toolReply)
		replay = envelope.Data.Input
		require.NotNil(t, replay, "a plan_parameters form needs its prior input for the answered replay")
		assert.Zero(t, replay["days"])
		assert.Zero(t, replay["budget_vnd"])
		assert.Empty(t, replay["start_date"])
		assert.Equal(t, float64(2), replay["plan_count"])
		assert.Equal(t, 12.5, replay["max_leg_minutes"])
		assert.Equal(t, []any{"Nhà hát Hồ Gươm"}, replay["must_visit"])
		assert.Equal(t, []any{"Rose"}, replay["avoid"])
		assert.Equal(t, map[string]any{"heat": 0.8}, replay["external_factors"])
		rawInferred, err := json.Marshal(replay["inferred"])
		require.NoError(t, err)
		var inferred service.ConditionSet
		require.NoError(t, json.Unmarshal(rawInferred, &inferred))
		require.Len(t, inferred.Members, 1)
		value := inferred.Members[0].Conditions[0].Effects[0].Value
		require.NotNil(t, value)
		assert.InDelta(t, 0.7, *value, 1e-9, "Gin fills the condition midpoint before the form")
		assert.Zero(t, worker.tookJobs())

		require.Equal(t, http.StatusOK, suggestPausedWith(t, poller, call, "missing-parameters", string(encoded), checked.toolReply))
	})
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	assert.Equal(t, "completed", waitForRequest(t, app, member, requestIDFromRunStarted(t, first)))

	answered := sendRequest(t, app, member.token, member.tripID, answerInput("missing-parameters-form", answers), func() {
		call := poller.next(t)
		for field, value := range answers {
			replay[field] = value
		}
		replay["check"] = false
		payload, err := json.Marshal(replay)
		require.NoError(t, err)
		solved := suggestByTool(t, app, call.Token, string(payload))
		require.Equal(t, http.StatusOK, solved.status, solved.toolReply)
		assert.Equal(t, "ok", solved.outcome(t).Status, solved.toolReply)
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, solved.toolReply))
	})
	require.Equal(t, http.StatusOK, answered.Code, answered.Body.String())
	assert.Equal(t, "completed", waitForRequest(t, app, member, requestIDFromRunStarted(t, answered)))
	assert.Equal(t, 1, worker.tookJobs(), "the answered form confirms without a model flag and queues exactly one solve")

	instance := enqueuedInstance(t, worker)
	config := instance["config"].(map[string]any)
	assert.InDelta(t, 3, config["days"], 1e-9)
	assert.InDelta(t, 2, config["k_alternatives"], 1e-9)
	assert.InDelta(t, 1200, config["money_budget"], 1e-9)
	assert.Equal(t, "2026-12-20", instance["provenance"].(map[string]any)["start_date"])
	party := instance["party"].(map[string]any)
	assert.InDelta(t, 12.5, party["max_leg_minutes"], 1e-9)
	assert.InDelta(t, 1031.8*0.7, party["fatigue_limit"].(map[string]any)[member.id], 1e-9)
	assert.True(t, conditionInstancePlace(t, instance, placeIDNamed(t, app, "Nhà hát Hồ Gươm"))["mandatory"].(bool))
	avoided := placeIDNamed(t, app, "Rose")
	for _, raw := range instance["places"].([]any) {
		assert.NotEqual(t, avoided, raw.(map[string]any)["id"])
	}
}

func TestUC_07_0001_Alternative_ConfirmationDisabledStillGuardsExceptions(t *testing.T) {
	t.Run("complete explicit input solves directly", func(t *testing.T) {
		app, poller, worker := newPlanApp(t)
		member := seedRequestUser(t, app, "confirm-off-direct", "Trực tiếp")
		putSettingsRaw(t, app, member.token, map[string]any{"confirm_plan_parameters": false})
		worker.answerFeasible()

		checked := callSuggestDuringRun(t, app, poller, member,
			`{"check":true,"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)
		assert.Equal(t, "ready", checked.outcome(t).Status, checked.toolReply)
		assert.Nil(t, checked.outcome(t).Form)
		solved := callSuggestDuringRun(t, app, poller, member,
			`{"check":false,"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)
		assert.Equal(t, "ok", solved.outcome(t).Status, solved.toolReply)
		assert.Nil(t, solved.outcome(t).Form)
		assert.Equal(t, 1, worker.tookJobs())

		missing := callSuggestDuringRun(t, app, poller, member, `{"check":false,"days":2}`)
		assert.Equal(t, "needs_input", missing.outcome(t).Status, missing.toolReply)
		assert.NotNil(t, missing.outcome(t).Form)
		assert.Equal(t, 1, worker.tookJobs())
	})

	t.Run("fresh inference and conflicts still require review", func(t *testing.T) {
		app, poller, worker := newPlanApp(t)
		member := seedRequestUser(t, app, "confirm-off-inference", "Vẫn hỏi")
		putSettingsRaw(t, app, member.token, map[string]any{"confirm_plan_parameters": false})
		body := conditionToolBody(t, member.id, false, []map[string]any{{
			"kind": "fatigue_scale", "level": "vừa", "value": 0.7,
		}}, nil)
		review := callSuggestDuringRun(t, app, poller, member, body)
		assert.Equal(t, "needs_review", review.outcome(t).Status, review.toolReply)
		assert.NotNil(t, review.outcome(t).Form)
		assert.Zero(t, worker.tookJobs())

		required := placeIDNamed(t, app, "Rose")
		require.NoError(t, app.DB.Exec(`UPDATE places SET osm_tags = osm_tags || '{"wheelchair":"no"}'::jsonb WHERE place_id = ?`, required).Error)
		conflictBody := conditionToolBody(t, member.id, false, []map[string]any{{
			"kind": "exclude", "match": map[string]any{"tags_any": []string{"no_wheelchair"}},
		}}, nil)
		var raw map[string]any
		require.NoError(t, json.Unmarshal([]byte(conflictBody), &raw))
		raw["must_visit"] = []string{"Rose"}
		encoded, err := json.Marshal(raw)
		require.NoError(t, err)
		conflict := callSuggestDuringRun(t, app, poller, member, string(encoded))
		assert.Equal(t, "conflict", conflict.outcome(t).Status, conflict.toolReply)
		assert.NotNil(t, conflict.outcome(t).Form)
		assert.Len(t, conflict.outcome(t).Form.Conflicts, 1)
		assert.Zero(t, worker.tookJobs())
	})
}

func TestUC_07_0001_Alternative_ChatEditRechecksUpdatedConfirmation(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "confirm-chat-edit", "Sửa bằng chat")
	worker.answerFeasible()

	first := callSuggestDuringRun(t, app, poller, member,
		`{"check":true,"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	assert.Equal(t, "needs_review", first.outcome(t).Status, first.toolReply)
	require.NotNil(t, first.outcome(t).Form)
	assert.NotContains(t, first.toolReply, "confirmed: true", "a check is not a refused solve")
	assert.Equal(t, float64(2), reviewQuestion(first.outcome(t).Form, "days").Value)

	edited := callSuggestDuringRun(t, app, poller, member,
		`{"check":true,"days":3,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	require.NotNil(t, edited.outcome(t).Form, edited.toolReply)
	assert.Equal(t, float64(3), reviewQuestion(edited.outcome(t).Form, "days").Value)
	assert.Zero(t, worker.tookJobs())

	bypass := callSuggestDuringRun(t, app, poller, member,
		`{"check":false,"days":3,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	assert.Equal(t, "needs_review", bypass.outcome(t).Status, bypass.toolReply)
	assert.NotNil(t, bypass.outcome(t).Form)
	assert.Contains(t, bypass.toolReply, "đã gửi form", "the bypass says Gin already showed the review form")
	assert.Contains(t, bypass.toolReply, "Gin", "the bypass names Gin as the confirmation owner")
	assert.NotContains(t, bypass.toolReply, "confirmed: true", "the model is never told to confirm itself")
	assert.Zero(t, worker.tookJobs(), "a chat edit cannot reuse an older confirmation")

	selfConfirmed := callSuggestDuringRun(t, app, poller, member,
		`{"check":false,"confirmed":true,"days":3,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	assert.Equal(t, "needs_review", selfConfirmed.outcome(t).Status, selfConfirmed.toolReply)
	assert.NotNil(t, selfConfirmed.outcome(t).Form)
	assert.Zero(t, worker.tookJobs(), "a model flag without an answered form never queues a solve")
}

func TestUC_07_0001_Alternative_ReusesConfirmedConditionsUntilNotesChange(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "confirm-reuse", "Dùng lại")
	putDeclaration(t, app, member, fullDeclaration())
	worker.answerFeasible()
	checked := callSuggestDuringRun(t, app, poller, member, conditionToolBody(t, member.id, true, []map[string]any{
		{"kind": "fatigue_scale", "level": "vừa", "value": 0.7},
	}, nil))
	require.NotNil(t, checked.outcome(t).Form, checked.toolReply)
	solved := replayConditionInput(t, app, poller, member, checked)
	require.Equal(t, "ok", solved.outcome(t).Status, solved.toolReply)
	assert.Equal(t, 1, worker.tookJobs())

	var stored string
	require.NoError(t, app.DB.Raw(`SELECT result->'confirmed_plan_parameters'->'input'->'inferred'->'members'->0->'conditions'->0->'effects'->0->>'level'
		FROM system_requests WHERE request_id = (SELECT request_id FROM itinerary_plans ORDER BY created_at DESC LIMIT 1)`).Scan(&stored).Error)
	assert.Equal(t, "vừa", stored, "the exact confirmed condition is stored with its system request")

	reused := callSuggestDuringRun(t, app, poller, member,
		`{"check":true,"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	require.NotNil(t, reused.outcome(t).Form, reused.toolReply)
	assert.NotEmpty(t, reused.outcome(t).Input.Inferred, "unchanged notes reuse the confirmed inference without another LLM pass")
	assert.Len(t, toolPlanParameters(t, reused).Conditions, 1)

	putSettingsRaw(t, app, member.token, map[string]any{"confirm_plan_parameters": false})
	direct := callSuggestDuringRun(t, app, poller, member,
		`{"check":false,"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	assert.Equal(t, "ok", direct.outcome(t).Status, direct.toolReply)
	assert.Equal(t, 2, worker.tookJobs(), "an already confirmed condition does not force review when confirmation is off")
	party := enqueuedInstance(t, worker)["party"].(map[string]any)
	assert.InDelta(t, 1031.8*0.7, party["fatigue_limit"].(map[string]any)[member.id], 1e-9)

	require.NoError(t, app.DB.Exec("UPDATE personal_requirements SET condition_text = 'Đau chân khác' WHERE user_id = ? AND trip_id = ?", member.id, member.tripID).Error)
	fresh := callSuggestDuringRun(t, app, poller, member,
		`{"check":false,"days":2,"budget_vnd":900000,"start_date":"2026-12-20"}`)
	assert.Equal(t, "needs_review", fresh.outcome(t).Status, fresh.toolReply)
	assert.Nil(t, fresh.outcome(t).Form, "changed tình trạng needs fresh inference before its next review")
	assert.Empty(t, toolPlanParameters(t, fresh).Conditions)
	assert.Equal(t, 2, worker.tookJobs(), "stale confirmed conditions never reach the solver")
}
