package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// tired is a running chuyến đi of three days at 09:30 of the first: A 08:10-09:10, B 09:20-10:20 (the nhóm is there),
// C 10:30-11:30; D 08:10-09:10, E 09:20-10:20; F 08:10-09:10. The leader requires A and E.
type tired struct {
	leader, member planUser
	poller         *fakePoller
	worker         *fakeWorker
	planID, hotel  string
	id             map[string]string
}

const tiredBudget = 5000000

func startTired(t *testing.T) (*testApp, tired) {
	t.Helper()
	app, poller, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "rest-leader", "Hà")
	trip := tired{leader: leader, member: addTripMember(t, app, leader, "rest-member", "Linh"), poller: poller, worker: worker,
		hotel: hotelOf(t, app, "Hà Nội"), id: map[string]string{}}
	require.NoError(t, app.DB.Exec("UPDATE places SET cost = 40000 WHERE is_base = false").Error)
	for letter, name := range map[string]string{"A": "Đền Ngọc Sơn", "B": "Nhà hát Lớn", "C": "Bảo tàng Hà Nội", "D": "Đoan Môn",
		"E": "Nhà tù Hỏa Lò", "F": "Bảo tàng Lịch sử Quân sự Việt Nam"} {
		trip.id[letter] = placeIDNamed(t, app, name)
		require.NotEmpty(t, trip.id[letter], name)
		setPlaceHours(t, app, trip.id[letter], [2]int{420, 1320})
	}
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements (user_id, trip_id, status) VALUES (?, ?, 'confirmed')`, leader.id, leader.tripID).Error)
	for _, letter := range []string{"A", "E"} {
		require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_places (user_id, trip_id, place_id, level) VALUES (?, ?, ?, 'required')`,
			leader.id, leader.tripID, trip.id[letter]).Error)
	}
	worker.answerDays(trip.hotel, []string{trip.id["A"], trip.id["B"], trip.id["C"]}, []string{trip.id["D"], trip.id["E"]}, []string{trip.id["F"]})
	plan := suggestedTravel(t, app, leader, map[string]any{"days": 3, "budget_vnd": tiredBudget, "start_date": tripDate(0)})
	trip.planID = plan.ID
	expect(t, call(t, app, leader.asFriend(), http.MethodPost, "/trips/"+leader.tripID+"/plans/"+plan.ID+"/keep", map[string]any{"name": "Phố cổ"}), http.StatusOK, "")
	expect(t, finalize(t, app, leader, plan.ID), http.StatusOK, "")
	setClock(t, app, "09:30")
	return app, trip
}

// answerRest solves the rest: straight back to the hotel today, E at its own time tomorrow, F later on the last day.
func (trip tired) answerRest() {
	ride := service.SolvedLeg{Mode: "car", Minutes: 10, KM: 5}
	visit := func(letter string, start float64) service.SolvedVisit {
		return service.SolvedVisit{PlaceID: trip.id[letter], Arrive: start, Start: start, Depart: start + 60, Travel: ride}
	}
	trip.worker.respond(func(job service.SolverJob) any {
		return service.SolveOutput{Schema: "harmotrek-solve-output/1", PlanID: job.PlanID, Status: service.SolverFeasible,
			Requested: 1, Found: 1, DiversitySatisfied: true, Plans: []service.SolvedPlan{{Days: []service.SolvedDay{
				{Day: 1, StartBase: trip.id["B"], EndBase: trip.hotel, ReturnTravel: ride},
				{Day: 2, StartBase: trip.hotel, EndBase: trip.hotel, ReturnTravel: ride, Visits: []service.SolvedVisit{visit("E", 1440+560)}},
				{Day: 3, StartBase: trip.hotel, EndBase: trip.hotel, ReturnTravel: ride, Visits: []service.SolvedVisit{visit("F", 2880+600)}},
			}, Objective: service.SolvedObjective{Money: 700, MoneyUnitVND: 1000}}}}
	})
}

type restOutcome struct {
	Status     string           `json:"status"`
	Form       *agentReviewForm `json:"form"`
	Errors     []agentError     `json:"errors"`
	Input      map[string]any   `json:"input"`
	PlanID     string           `json:"plan_id"`
	Adjustment *struct {
		adjustment
		Days []struct {
			Day   int              `json:"day"`
			Items []adjustmentStop `json:"items"`
		} `json:"days"`
	} `json:"adjustment"`
}

func restReply(t *testing.T, reply *planResponse) restOutcome {
	t.Helper()
	var envelope struct {
		Data restOutcome `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(reply.toolReply), &envelope), reply.toolReply)
	return envelope.Data
}

// askRest has the member ask in the hội thoại, shows the form to seen, and answers it. The model sends its own input back.
func (trip tired) askRest(t *testing.T, app *testApp, fields map[string]any, seen func(restOutcome), answers map[string]any, between func()) *planResponse {
	t.Helper()
	fields["check"], fields["inferred"] = true, map[string]any{"members": []any{}, "unapplied": []any{}}
	reviewed := sendRequest(t, app, trip.member.token, trip.member.tripID, runAgentInput("", "Mệt rồi, mấy ngày sau nhẹ thôi"), func() {
		run := trip.poller.next(t)
		checked := suggestByTool(t, app, run.Token, toolBody(t, fields))
		outcome := restReply(t, checked)
		require.Equal(t, "needs_review", outcome.Status, checked.toolReply)
		require.NotNil(t, outcome.Form, checked.toolReply)
		seen(outcome)
		require.Equal(t, http.StatusOK, suggestPausedWith(t, trip.poller, run, "rest", toolBody(t, fields), checked.toolReply))
	})
	require.Equal(t, "completed", waitForRequest(t, app, trip.member, requestIDFromRunStarted(t, reviewed)))
	if between != nil {
		between()
	}
	fields["check"] = false
	var solved *planResponse
	sendRequest(t, app, trip.member.token, trip.member.tripID, answerInput("rest-form", answers), func() {
		run := trip.poller.next(t)
		solved = suggestByTool(t, app, run.Token, toolBody(t, fields))
		require.Equal(t, http.StatusOK, answerWith(t, trip.poller, run, solved.toolReply))
	})
	return solved
}

// proposeRest is the whole way from the member's words to the đề xuất.
func (trip tired) proposeRest(t *testing.T, app *testApp) restOutcome {
	t.Helper()
	trip.answerRest()
	reply := trip.askRest(t, app, map[string]any{"rest": true, "lighter": true}, func(restOutcome) {}, map[string]any{"budget_vnd": tiredBudget}, nil)
	outcome := restReply(t, reply)
	require.Equal(t, "proposed", outcome.Status, reply.toolReply)
	require.NotNil(t, outcome.Adjustment)
	return outcome
}

func TestUC_08_0003_Alternative_TheRestOfTheTripIsPlannedAgainLighter(t *testing.T) {
	app, trip := startTired(t)
	before := planDays(t, app, trip.leader, trip.planID)
	room := conversationOf(t, app, trip.leader.tripID)
	told, jobs := len(app.Matrix.Notices(room)), trip.worker.tookJobs()
	trip.answerRest()

	reply := trip.askRest(t, app, map[string]any{"rest": true, "lighter": true}, func(outcome restOutcome) {
		for id, value := range map[string]any{"max_stops_per_day": 3.0, "day_start": "09:30", "pace": "relaxed", "budget_vnd": float64(tiredBudget)} {
			question := reviewQuestion(outcome.Form, id)
			require.NotNil(t, question, id)
			assert.EqualValues(t, value, question.Value, id)
			assert.False(t, question.ReadOnly, id)
		}
		assert.Contains(t, reviewQuestion(outcome.Form, "plan_part").Value, "từ 10:20 ngày 1 đến ngày 3")
		for _, id := range []string{"budget_vnd", "must_visit"} {
			assert.Equal(t, "Lịch trình đang dùng", reviewQuestion(outcome.Form, id).SourceLabel, "%s was not said by the sender", id)
		}
	}, map[string]any{"budget_vnd": tiredBudget, "max_stops_per_day": 2, "day_start": "09:00"}, func() {
		assert.Equal(t, jobs, trip.worker.tookJobs(), "nothing is solved before the member saw the limits")
	})
	outcome := restReply(t, reply)
	require.Equal(t, "proposed", outcome.Status, reply.toolReply)
	assert.Empty(t, outcome.PlanID, "it is no phương án to keep")

	// The solver gets only what is ahead, with the member's own numbers.
	instance := enqueuedInstance(t, trip.worker)
	settings := instance["config"].(map[string]any)
	assert.EqualValues(t, 3, settings["days"])
	assert.Equal(t, []any{0.0, 2.0, 2.0}, settings["day_max_stops"], "today already had two")
	starts := settings["day_start_abs"].([]any)
	assert.InDelta(t, 620, starts[0], 1e-9, "today goes on when the nhóm leaves B")
	assert.LessOrEqual(t, starts[1], 1440.0+540, "the required stop is still reached in time")
	assert.InDelta(t, 2880+540, starts[2], 1e-9)
	assert.Equal(t, trip.id["B"], instance["start_base"])
	assert.Equal(t, trip.hotel, instance["end_base_fixed"])
	fixed := conditionInstancePlace(t, instance, trip.id["E"])
	assert.Equal(t, true, fixed["mandatory"])
	window := fixed["windows"].(map[string]any)["2"].([]any)[0].([]any)
	assert.InDelta(t, 2000, window[0], 1e-9, "required: on its own time")
	assert.InDelta(t, 2060, window[1], 1e-9)
	assert.NotContains(t, placePool(t, trip.worker.lastJob(t)), trip.id["A"], "what is over does not come again")
	base := planByID(t, app, trip.leader, trip.planID)
	spent := int64(0)
	for _, stop := range base.Days[0].Items[:2] {
		spent += stop.Cost*2 + stop.Travel.High
	}
	nights := int64(3) * app.config.Plans.Defaults.LodgingVND
	money := settings["money_budget"].(float64) * 1000
	assert.LessOrEqual(t, money, float64(tiredBudget-spent), "what is spent counts")
	assert.GreaterOrEqual(t, money, float64(tiredBudget-spent-nights))

	// Everybody sees the đề xuất, and nothing has changed yet.
	proposal := outcome.Adjustment
	assert.Equal(t, "tired", proposal.Reason)
	assert.Contains(t, proposal.Summary, "tối đa 2 điểm mỗi ngày")
	assert.Contains(t, proposal.Summary, "09:00")
	require.Len(t, proposal.Days, 3)
	assert.Equal(t, 1, proposal.Day)
	dropped := []string{}
	for _, change := range proposal.Changes {
		if change.Kind == "drop" {
			dropped = append(dropped, change.Text)
		}
	}
	assert.Len(t, dropped, 2, "C and D")
	live := openLive(t, app, trip.leader)
	assert.Equal(t, trip.planID, live.PlanID)
	require.Len(t, live.Adjustments, 1)
	assert.Equal(t, before, planDays(t, app, trip.leader, trip.planID))
	require.Len(t, app.Matrix.Notices(room), told+1)

	// Only the Trưởng nhóm applies it.
	expect(t, apply(t, app, trip.member, proposal.ID), http.StatusForbidden, "FORBIDDEN")
	expect(t, apply(t, app, trip.leader, proposal.ID), http.StatusOK, "")
	live = openLive(t, app, trip.member)
	assert.NotEqual(t, trip.planID, live.PlanID)
	assert.Equal(t, []string{"Đền Ngọc Sơn 08:10-09:10", "Nhà hát Lớn 09:20-10:20"}, itinerary(t, app, trip.member), "past and current stops stay")
	applied, original := planByID(t, app, trip.leader, live.PlanID), planByID(t, app, trip.leader, trip.planID)
	assert.Equal(t, original.Days[0].Items[:2], applied.Days[0].Items)
	assert.Equal(t, nights, applied.Lodging, "the hotel of every night still counts, although today goes on from a stop")
	assert.Equal(t, nights, original.Lodging)
	require.NotNil(t, applied.Days[0].Return, "the way back to the hotel is part of the day")
	require.Len(t, applied.Days[1].Items, 1)
	assert.Equal(t, original.Days[1].Items[1].PlaceID, applied.Days[1].Items[0].PlaceID)
	assert.Equal(t, []string{"09:20", "10:20"}, []string{live.Days[1].Items[0].ArriveAt[11:16], live.Days[1].Items[0].DepartAt[11:16]})
}

func TestUC_08_0004_Exception_ARestThatNoLongerFits(t *testing.T) {
	t.Run("the time has passed", func(t *testing.T) {
		app, trip := startTired(t)
		proposal := trip.proposeRest(t, app).Adjustment
		app.now = app.now.AddDate(0, 0, 2)
		expect(t, apply(t, app, trip.leader, proposal.ID), http.StatusConflict, "ADJUSTMENT_INVALID")
		assert.Equal(t, trip.planID, openLive(t, app, trip.leader).PlanID)
	})
	t.Run("the lịch trình changed before", func(t *testing.T) {
		app, trip := startTired(t)
		proposal := trip.proposeRest(t, app).Adjustment
		other := propose(t, app, trip.member, 3, "drop")
		expect(t, apply(t, app, trip.leader, other.ID), http.StatusOK, "")
		expect(t, apply(t, app, trip.leader, proposal.ID), http.StatusConflict, "ADJUSTMENT_EXPIRED")

		// The limits hold for the lịch trình now in force, which came from an adjustment.
		again := trip.proposeRest(t, app)
		assert.Equal(t, "pending", again.Adjustment.Status)
	})
	t.Run("the lịch trình changed while the form was open", func(t *testing.T) {
		app, trip := startTired(t)
		jobs := trip.worker.tookJobs()
		reply := trip.askRest(t, app, map[string]any{"rest": true, "max_stops_per_day": 1}, func(restOutcome) {}, map[string]any{"budget_vnd": tiredBudget}, func() {
			expect(t, apply(t, app, trip.leader, propose(t, app, trip.member, 3, "drop").ID), http.StatusOK, "")
		})
		assert.Contains(t, reply.toolReply, "ITINERARY_CHANGED")
		assert.Equal(t, jobs, trip.worker.tookJobs())
	})
}

func TestUC_08_0003_Exception_TheRestIsChecked(t *testing.T) {
	app, trip := startTired(t)
	jobs := trip.worker.tookJobs()
	duringRun(t, app, trip.poller, trip.member, func(token string) {
		for name, tc := range map[string]struct {
			fields      map[string]any
			field, rule string
		}{
			"limits for no rest": {map[string]any{"max_stops_per_day": 2, "days": 3}, "max_stops_per_day", "ONLY_WITH_REST"},
			"less than one stop": {map[string]any{"rest": true, "max_stops_per_day": -1}, "max_stops_per_day", "OUT_OF_RANGE"},
			"no such time":       {map[string]any{"rest": true, "day_start": "9 giờ"}, "day_start", "OUT_OF_RANGE"},
			"in the night":       {map[string]any{"rest": true, "day_start": "23:00"}, "day_start", "OUT_OF_RANGE"},
			"no such pace":       {map[string]any{"rest": true, "pace": "lazy"}, "pace", "NOT_ALLOWED"},
		} {
			tc.fields["check"] = true
			outcome := restReply(t, suggestByTool(t, app, token, toolBody(t, tc.fields)))
			require.Equal(t, "invalid", outcome.Status, name)
			require.Len(t, outcome.Errors, 1, name)
			assert.Equal(t, [2]string{tc.field, tc.rule}, [2]string{outcome.Errors[0].Field, outcome.Errors[0].Rule}, name)
			assert.NotContains(t, outcome.Errors[0].Message, "%!", name)
		}
		setClock(t, app, "09:30")
		app.now = app.now.AddDate(0, 0, 3)
		assert.Contains(t, suggestByTool(t, app, token, toolBody(t, map[string]any{"check": true, "rest": true, "lighter": true})).toolReply, model.ErrNothingAhead.Code)
	})
	assert.Equal(t, jobs, trip.worker.tookJobs())

}

func TestUC_08_0003_Exception_NoRestBeforeTheTripRuns(t *testing.T) {
	app, poller, _ := newPlanApp(t)
	member := seedRequestUser(t, app, "rest-not-running", "Mai")
	duringRun(t, app, poller, member, func(token string) {
		assert.Contains(t, suggestByTool(t, app, token, toolBody(t, map[string]any{"check": true, "rest": true, "lighter": true})).toolReply, "TRIP_NOT_RUNNING")
	})
}

func TestUC_08_0003_Alternative_AMemberPlansTheRestWithoutTheAssistant(t *testing.T) {
	app, trip := startTired(t)
	trip.answerRest()
	jobs := trip.worker.tookJobs()
	rest := func(who planUser, body map[string]any) groupReply {
		return call(t, app, who.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/adjustments/rest", body)
	}
	missing := expect(t, rest(trip.member, map[string]any{"lighter": true}), http.StatusUnprocessableEntity, "INVALID_INPUT")
	assert.Equal(t, "REQUIRED", missing.Errors["plan_id"])
	wrong := expect(t, rest(trip.member, map[string]any{"plan_id": trip.planID, "day_start": "23:00", "pace": "lazy", "max_stops_per_day": -1, "free_days": "fly"}), http.StatusUnprocessableEntity, "INVALID_INPUT")
	assert.Equal(t, map[string]string{"day_start": "INVALID", "pace": "INVALID", "max_stops_per_day": "INVALID", "free_days": "NOT_ALLOWED"}, wrong.Errors)
	outsider := seedRequestUser(t, app, "rest-outsider", "Mai")
	expect(t, rest(outsider, map[string]any{"plan_id": trip.planID}), http.StatusNotFound, "TRIP_NOT_FOUND")
	assert.Equal(t, jobs, trip.worker.tookJobs())

	proposal := read[adjustment](t, expect(t, rest(trip.member, map[string]any{"plan_id": trip.planID, "lighter": true, "max_stops_per_day": 2}), http.StatusCreated, ""))
	assert.Equal(t, "tired", proposal.Reason)
	settings := enqueuedInstance(t, trip.worker)["config"].(map[string]any)
	assert.Equal(t, []any{0.0, 2.0, 2.0}, settings["day_max_stops"], "the member's number, not the usual one")
	assert.LessOrEqual(t, settings["money_budget"].(float64)*1000, float64(tiredBudget), "the budget asked for before still counts")
	assert.Equal(t, true, conditionInstancePlace(t, enqueuedInstance(t, trip.worker), trip.id["E"])["mandatory"])
	assert.Equal(t, trip.planID, openLive(t, app, trip.leader).PlanID, "nothing changes before the Trưởng nhóm applies it")
	expect(t, apply(t, app, trip.leader, proposal.ID), http.StatusOK, "")
	expect(t, rest(trip.member, map[string]any{"plan_id": trip.planID}), http.StatusConflict, "ITINERARY_CHANGED")
}
