package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type draftOutcome struct {
	Status  string           `json:"status"`
	Form    *agentReviewForm `json:"form"`
	Errors  []agentError     `json:"errors"`
	Outline outlineView      `json:"outline"`
}

func draftReply(t *testing.T, reply *planResponse) draftOutcome {
	t.Helper()
	var envelope struct {
		Data draftOutcome `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(reply.toolReply), &envelope), reply.toolReply)
	return envelope.Data
}

// draftTrip has the member ask for a long trip; the assistant drafts it and the run pauses on Gin's form.
func draftTrip(t *testing.T, app *testApp, poller *fakePoller, who planUser, id string, fields map[string]any) (drafted draftOutcome) {
	t.Helper()
	sendRequest(t, app, who.token, who.tripID, runAgentInput("", "Đi Hà Nội 3 ngày rồi bay vào Đà Nẵng 2 ngày"), func() {
		run := poller.next(t)
		reply := callAgentTool(t, app, run.Token, "draft-trip", toolBody(t, fields))
		drafted = draftReply(t, reply)
		require.Equal(t, "needs_review", drafted.Status, reply.toolReply)
		require.Equal(t, http.StatusOK, toolPausedWith(t, poller, run, "draft_trip", id, toolBody(t, fields), reply.toolReply))
	})
	return drafted
}

func draftFields() map[string]any {
	return map[string]any{"start_date": tripDate(0), "budget_vnd": 20_000_000,
		"stays":     []map[string]any{{"destination": "Hà Nội", "days": 3}, {"destination": "da nang", "days": 2, "rest_days": []int{2}}},
		"transfers": []map[string]any{{"mode": "flight"}}}
}

func TestUC_07_0001_Alternative_ALongTripFromTheFirstWordsToTheCalendar(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	worker.answerStays(nil)
	leader := seedRequestUser(t, app, "draft-leader", "Hà")
	member := addTripMember(t, app, leader, "draft-member", "Linh")

	drafted := draftTrip(t, app, poller, member, "draft", draftFields())
	require.NotNil(t, drafted.Form)
	assert.Equal(t, "trip_outline", drafted.Form.Kind)
	assert.Equal(t, "Trợ lý gợi ý", reviewQuestion(drafted.Form, "stays.1.days").SourceLabel)
	assert.Equal(t, false, reviewQuestion(drafted.Form, "transfers.0.booked").Value)
	assert.Nil(t, reviewQuestion(drafted.Form, "transfers.0.price_vnd").Value, "nobody told a price")
	assert.Nil(t, reviewQuestion(drafted.Form, "transfers.0.depart_time").Value)
	path := "/trips/" + leader.tripID + "/outline"
	expect(t, call(t, app, leader.asFriend(), http.MethodGet, path, nil), http.StatusNotFound, "OUTLINE_NOT_FOUND")

	// The sender types the flight they booked. The model sends another khung back, which counts for nothing.
	day := tripDate(2)
	answers := map[string]any{"start_date": tripDate(0), "budget_vnd": 21_000_000, "stays.0.destination_id": destinationID(t, app, "Hà Nội"), "stays.0.days": 3,
		"stays.1.destination_id": destinationID(t, app, "Đà Nẵng"), "stays.1.days": 2, "stays.1.rest_days": []string{"2"},
		"transfers.0.mode": "flight", "transfers.0.booked": true, "transfers.0.code": "VN 181",
		"transfers.0.depart_date": day, "transfers.0.depart_time": "18:00", "transfers.0.arrive_date": day, "transfers.0.arrive_time": "19:30", "transfers.0.price_vnd": 3_000_000}
	review := map[string]any{"outline": true, "check": true, "inferred": map[string]any{"members": []any{}, "unapplied": []any{}}}
	sendRequest(t, app, member.token, member.tripID, answerInput("draft-form", answers), func() {
		run := poller.next(t)
		other := draftFields()
		other["budget_vnd"], other["stays"] = 1, []map[string]any{{"destination": "Hà Nội", "days": 1}}
		confirmed := draftReply(t, callAgentTool(t, app, run.Token, "draft-trip", toolBody(t, other)))
		require.Equal(t, "confirmed", confirmed.Status)
		assert.Equal(t, []any{1, "confirmed", 3}, []any{confirmed.Outline.Version, confirmed.Outline.Status, confirmed.Outline.Stays[0].Days})
		assert.Equal(t, day+"T18:00:00+07:00", confirmed.Outline.Transfers[0].DepartAt)
		assert.Equal(t, confirmed, draftReply(t, callAgentTool(t, app, run.Token, "draft-trip", toolBody(t, other))), "asked twice, stored once")

		checked := suggestByTool(t, app, run.Token, toolBody(t, review))
		outcome := restReply(t, checked)
		require.Equal(t, "needs_review", outcome.Status, checked.toolReply)
		for _, id := range []string{"days", "start_date", "budget_vnd"} {
			assert.True(t, reviewQuestion(outcome.Form, id).ReadOnly, id)
		}
		assert.EqualValues(t, 21_000_000, reviewQuestion(outcome.Form, "budget_vnd").Value)
		assert.Contains(t, reviewQuestion(outcome.Form, "plan_part").Value, "Hà Nội 3 ngày → máy bay → Đà Nẵng 2 ngày")
		require.Equal(t, http.StatusOK, suggestPausedWith(t, poller, run, "plan", toolBody(t, review), checked.toolReply))
	})

	var solved *planResponse
	sendRequest(t, app, member.token, member.tripID, answerInput("plan-form", map[string]any{"plan_count": 1}), func() {
		run := poller.next(t)
		// Even a model that forgets the khung gets it from the form.
		solved = suggestByTool(t, app, run.Token, `{"check": false, "days": 2}`)
		require.Equal(t, http.StatusOK, answerWith(t, poller, run, solved.toolReply))
	})
	planID := restReply(t, solved).PlanID
	require.NotEmpty(t, planID, solved.toolReply)

	plan := planByID(t, app, leader, planID)
	require.Len(t, plan.Days, 5)
	assert.True(t, plan.Days[4].Rest)
	assert.LessOrEqual(t, len(plan.Days[4].Items), 2)
	assert.LessOrEqual(t, plan.Total, int64(21_000_000))
	assert.Len(t, plan.Served, 2)
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, planID, map[string]any{"name": "Hai thành phố"}).Code)
	expect(t, finalize(t, app, leader, planID), http.StatusOK, "")
	live := openLive(t, app, member)
	assert.Equal(t, "in_progress", live.Status)
	assert.Equal(t, "VN 181", live.Transfers[0].Code)
	summaries := []string{}
	for _, event := range download(t, app, member).events {
		summaries = append(summaries, event["SUMMARY"])
	}
	assert.Contains(t, summaries, "Hà Nội → Đà Nẵng bằng máy bay VN 181")
	assert.Contains(t, summaries, "Ngày nghỉ ở Đà Nẵng")
}

func TestUC_07_0001_Exception_ADraftThatDoesNotFitIsAskedAgain(t *testing.T) {
	app, poller, _ := newPlanApp(t)
	leader := seedRequestUser(t, app, "draft-wrong", "Hà")
	member := addTripMember(t, app, leader, "draft-wrong-2", "Linh")
	sendRequest(t, app, leader.token, leader.tripID, runAgentInput("", "Đi Huế 2 ngày"), func() {
		run := poller.next(t)
		refused := draftReply(t, callAgentTool(t, app, run.Token, "draft-trip", `{"stays": [{"destination": "Huế", "days": 2}], "transfers": []}`))
		assert.Equal(t, "invalid", refused.Status)
		require.Len(t, refused.Errors, 1)
		assert.Equal(t, "stays.0.destination", refused.Errors[0].Field)
		early := restReply(t, suggestByTool(t, app, run.Token, `{"check": true, "outline": true}`))
		require.Len(t, early.Errors, 1)
		assert.Equal(t, "NOT_CONFIRMED", early.Errors[0].Rule)
		require.Equal(t, http.StatusOK, answerWith(t, poller, run, "Hệ thống chưa có Huế."))
	})

	draftTrip(t, app, poller, leader, "draft", draftFields())
	sendRequest(t, app, leader.token, leader.tripID, answerInput("draft-form", map[string]any{"start_date": tripDate(5), "budget_vnd": 20_000_000,
		"stays.0.destination_id": destinationID(t, app, "Hà Nội"), "stays.0.days": 3, "stays.1.destination_id": destinationID(t, app, "Đà Nẵng"), "stays.1.days": 1,
		"transfers.0.mode": "flight"}), func() {
		run := poller.next(t)
		reply := callAgentTool(t, app, run.Token, "draft-trip", `{}`)
		again := draftReply(t, reply)
		require.Equal(t, "needs_review", again.Status, reply.toolReply)
		require.Len(t, again.Form.Conflicts, 1)
		assert.Contains(t, again.Form.Conflicts[0].Text, "Ngày nghỉ ở Đà Nẵng")
		assert.EqualValues(t, 1, reviewQuestion(again.Form, "stays.1.days").Value, "what the sender typed is still there")
		require.Equal(t, http.StatusOK, toolPausedWith(t, poller, run, "draft_trip", "again", `{}`, reply.toolReply))
	})

	// Someone else writes a khung before this sender answers: neither overwrites the other.
	expect(t, saveOutline(t, app, member, twoCities(t, app, 0)), http.StatusOK, "")
	sendRequest(t, app, leader.token, leader.tripID, answerInput("again-form", map[string]any{"start_date": tripDate(5), "budget_vnd": 20_000_000,
		"stays.0.destination_id": destinationID(t, app, "Hà Nội"), "stays.0.days": 3, "stays.1.destination_id": destinationID(t, app, "Đà Nẵng"), "stays.1.days": 1,
		"stays.1.rest_days": []string{}, "transfers.0.mode": "flight"}), func() {
		run := poller.next(t)
		refused := callAgentTool(t, app, run.Token, "draft-trip", `{}`)
		assert.Equal(t, http.StatusConflict, refused.status)
		assert.Equal(t, "OUTLINE_CHANGED", refused.code)
		require.Equal(t, http.StatusOK, answerWith(t, poller, run, "Khung vừa được sửa."))
	})
	stored := read[outlineView](t, expect(t, call(t, app, leader.asFriend(), http.MethodGet, "/trips/"+leader.tripID+"/outline", nil), http.StatusOK, ""))
	assert.Equal(t, []any{1, string(model.OutlineDraft), tripDate(0)}, []any{stored.Version, stored.Status, stored.StartDate})
	assert.Equal(t, http.StatusUnauthorized, callAgentTool(t, app, leader.token, "draft-trip", `{}`).status, "a member's own token is no run token")
}
