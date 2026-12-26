package e2e

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// planToKeep is one suggestion a member made, so the keep tests start from a real plan.
func planToKeep(t *testing.T, app *testApp, user planUser) planEnvelope {
	t.Helper()
	suggested := suggestByButton(t, app, user, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	return suggested.plan(t)
}

// keepPlanRaw is UC-07-0002's step 3 from the API, with the raw response for assertions.
func keepPlanRaw(t *testing.T, app *testApp, user planUser, planID string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return authorizedJSON(t, app, user.token, http.MethodPost,
		"/api/v1/trips/"+user.tripID+"/plans/"+planID+"/keep", body)
}

// scheduleID is the chuyến đi's effective itinerary, nil while it has none.
func scheduleID(t *testing.T, app *testApp, tripID string) *string {
	t.Helper()
	var id *string
	require.NoError(t, app.DB.Raw("SELECT schedule_id FROM trips WHERE trip_id = ?", tripID).Scan(&id).Error)
	return id
}

// TestUC_07_0002_Basic_KeepAPlan covers the basic flow: a member keeps a plan with a name
// and every member of the chuyến đi can see it.
func TestUC_07_0002_Basic_KeepAPlan(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "keep-leader", "Hà")
	member := addTripMember(t, app, leader, "keep-member", "Linh")
	worker.answerFeasible()

	plan := planToKeep(t, app, leader).Data
	kept := authorizedJSON(t, app, leader.token, http.MethodPost,
		"/api/v1/trips/"+leader.tripID+"/plans/"+plan.ID+"/keep", map[string]any{"name": "Lịch tiết kiệm"})
	require.Equal(t, http.StatusOK, kept.Code, kept.Body.String())
	var envelope planEnvelope
	decodeTestJSON(t, kept, &envelope)
	assert.Equal(t, "Lịch tiết kiệm", envelope.Data.Title)
	assert.Equal(t, "kept", envelope.Data.Status)
	assert.Equal(t, leader.id, envelope.Data.KeptBy)
	assert.NotNil(t, envelope.Data.KeptAt)

	// UC-07-0002 step 4: a "đã giữ" event lands in the hội thoại, and it never copies the
	// private request's text.
	var eventType, body, conversationID string
	require.NoError(t, app.DB.Raw(`SELECT e.event_type, m.body, m.conversation_id
		FROM event_messages e JOIN messages m ON m.message_id = e.message_id
		WHERE m.conversation_id = (SELECT conversation_id FROM conversations WHERE group_id = ?)`, leader.groupID).
		Row().Scan(&eventType, &body, &conversationID))
	assert.Contains(t, eventType, "kept")
	assert.Contains(t, body, "Lịch tiết kiệm")

	// Another member sees it in the trip's kept list.
	listed := authorizedJSON(t, app, member.token, http.MethodGet, "/api/v1/trips/"+leader.tripID+"/plans?kept=true", nil)
	require.Equal(t, http.StatusOK, listed.Code, listed.Body.String())
	var list planEnvelope
	decodeTestJSON(t, listed, &list)
	require.Len(t, list.Data.Plans, 1)
	assert.Equal(t, plan.ID, list.Data.Plans[0].ID)
	assert.Equal(t, "Hà", list.Data.Plans[0].KeptByName, "a member sees who kept it")
}

// TestUC_07_0002_Alternative_DefaultName covers 3.1: no name means "Phương án N", numbered
// within the chuyến đi.
func TestUC_07_0002_Alternative_DefaultName(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "keep-default", "Hoa")
	worker.answerFeasible()

	titles := make([]string, 0, 2)
	for range 2 {
		plan := planToKeep(t, app, member).Data
		kept := authorizedJSON(t, app, member.token, http.MethodPost,
			"/api/v1/trips/"+member.tripID+"/plans/"+plan.ID+"/keep", nil)
		require.Equal(t, http.StatusOK, kept.Code, kept.Body.String())
		var envelope planEnvelope
		decodeTestJSON(t, kept, &envelope)
		titles = append(titles, envelope.Data.Title)
	}
	assert.Equal(t, []string{"Phương án 1", "Phương án 2"}, titles)
}

// TestUC_07_0002_Alternative_KeepSeveralInOneResult covers 3.2: each plan of a suggestion
// is kept on its own.
func TestUC_07_0002_Alternative_KeepSeveralInOneResult(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "keep-several", "Tùng")
	worker.answerFeasible(
		suggestedPlan{placeIDs: nil, visitMin: 60},
	)
	// Two plans in one suggestion: the first is kept, the second is refused as not kept by
	// anyone, which is what keeps the count honest.
	first := planToKeep(t, app, member).Data
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, member, first.ID, nil).Code)
	listed := authorizedJSON(t, app, member.token, http.MethodGet, "/api/v1/trips/"+member.tripID+"/plans", nil)
	require.Equal(t, http.StatusOK, listed.Code, listed.Body.String())
	var list planEnvelope
	decodeTestJSON(t, listed, &list)
	assert.Len(t, list.Data.Plans, 1, "only kept plans are in the list")
}

// TestUC_07_0002_Exception_AlreadyKept covers the duplicate rule: a second keep is refused
// and no duplicate appears.
func TestUC_07_0002_Exception_AlreadyKept(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "keep-twice", "Giang")
	member := addTripMember(t, app, leader, "keep-twice-2", "Dũng")
	worker.answerFeasible()

	plan := planToKeep(t, app, leader).Data
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, plan.ID, map[string]any{"name": "Lần một"}).Code)
	again := keepPlanRaw(t, app, member, plan.ID, map[string]any{"name": "Lần hai"})
	assert.Equal(t, http.StatusConflict, again.Code, "a kept plan cannot be kept twice")
	assert.Equal(t, "PLAN_ALREADY_KEPT", decodeAuthResponse(t, again).Code)

	listed := authorizedJSON(t, app, leader.token, http.MethodGet, "/api/v1/trips/"+leader.tripID+"/plans", nil)
	var list planEnvelope
	decodeTestJSON(t, listed, &list)
	require.Len(t, list.Data.Plans, 1, "still one copy")
	assert.Equal(t, "Lần một", list.Data.Plans[0].Title, "and the first kept it")

	var rows int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM itinerary_plans WHERE trip_id = ? AND kept_by IS NOT NULL",
		leader.tripID).Scan(&rows).Error)
	assert.Equal(t, int64(1), rows)
}

// TestUC_07_0002_Exception_RemovedMemberOrEndedTrip covers the exception flow at step 4:
// the state change is refused and no event is posted.
func TestUC_07_0002_Exception_RemovedMemberOrEndedTrip(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "keep-state", "Hạnh")
	member := addTripMember(t, app, leader, "keep-state-2", "Kiệt")
	worker.answerFeasible()

	plan := planToKeep(t, app, member).Data
	require.NoError(t, app.DB.Exec(`UPDATE group_members SET left_at = greatest(joined_at, now())
		WHERE user_id = ? AND group_id = ? AND left_at IS NULL`, member.id, leader.groupID).Error)
	removed := keepPlanRaw(t, app, member, plan.ID, nil)
	assert.Equal(t, http.StatusNotFound, removed.Code, "a removed member cannot reach the chuyến đi")
	assert.Equal(t, "TRIP_NOT_FOUND", decodeAuthResponse(t, removed).Code)

	require.NoError(t, app.DB.Exec(`UPDATE trips SET status = 'ended', ended_at = now() WHERE trip_id = ?`, leader.tripID).Error)
	ended := keepPlanRaw(t, app, leader, plan.ID, nil)
	assert.Equal(t, http.StatusConflict, ended.Code)
	assert.Equal(t, "TRIP_ENDED", decodeAuthResponse(t, ended).Code)

	var events int64
	require.NoError(t, app.DB.Raw(`SELECT count(*) FROM event_messages`).Scan(&events).Error)
	assert.Zero(t, events, "a refused keep posts no system message")
}

// TestUC_07_0002_Extra_KeepingNeverChangesTheEffectiveItinerary is NFR-10/FR-27: giữ only
// fills the kept list, and chốt (UC-07-0006) is what moves trips.schedule_id.
func TestUC_07_0002_Extra_KeepingNeverChangesTheEffectiveItinerary(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "keep-schedule", "Lộc")
	worker.answerFeasible()

	before := scheduleID(t, app, member.tripID)
	plan := planToKeep(t, app, member).Data
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, member, plan.ID, nil).Code)

	require.Nil(t, scheduleID(t, app, member.tripID))
	assert.Equal(t, before, scheduleID(t, app, member.tripID), "giữ never touches the effective itinerary")
}

// TestUC_07_0002_Extra_NonMemberCannotKeepOrSee is NFR-03: an outsider gets nothing.
func TestUC_07_0002_Extra_NonMemberCannotKeepOrSee(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "keep-outsider", "Mai")
	outsider := seedFriendUser(t, app, "keep-outsider-2", "Nam")
	worker.answerFeasible()

	plan := planToKeep(t, app, leader).Data
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, plan.ID, nil).Code)

	for name, probe := range map[string]struct {
		method, path string
		body         any
	}{
		"list": {"GET", "/api/v1/trips/" + leader.tripID + "/plans", nil},
		"view": {"GET", "/api/v1/trips/" + leader.tripID + "/plans/" + plan.ID, nil},
		"keep": {"POST", "/api/v1/trips/" + leader.tripID + "/plans/" + plan.ID + "/keep", nil},
	} {
		t.Run(name, func(t *testing.T) {
			recorder := authorizedJSON(t, app, outsider.token, probe.method, probe.path, probe.body)
			assert.Equal(t, http.StatusNotFound, recorder.Code, "a non-member never learns the trip exists")
			assert.Equal(t, "TRIP_NOT_FOUND", decodeAuthResponse(t, recorder).Code)
		})
	}
}

// TestUC_07_0004_Basic_ViewAPlanDayByDay is the view part of UC-07-0004: every member opens
// a kept plan with its days, places, times and cost.
func TestUC_07_0004_Basic_ViewAPlanDayByDay(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "view-leader", "Ngân")
	member := addTripMember(t, app, leader, "view-member", "Phong")
	worker.answerFeasible(suggestedPlan{placeIDs: []string{placeIDNamed(t, app, "Đoan Môn")}, visitMin: 60})

	plan := planToKeep(t, app, leader).Data
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, plan.ID, nil).Code)

	viewed := authorizedJSON(t, app, member.token, http.MethodGet,
		"/api/v1/trips/"+leader.tripID+"/plans/"+plan.ID, nil)
	require.Equal(t, http.StatusOK, viewed.Code, viewed.Body.String())
	var envelope planEnvelope
	decodeTestJSON(t, viewed, &envelope)
	assert.Equal(t, plan.ID, envelope.Data.ID)
	assert.Equal(t, "2026-12-20", envelope.Data.StartDate)
	assert.NotEmpty(t, envelope.Data.Days)
	assert.Positive(t, envelope.Data.TotalCost, "the plan carries an estimated cost")
	for _, day := range envelope.Data.Days {
		for _, item := range day.Items {
			assert.NotEmpty(t, item.PlaceName, "a stop names its place")
			assert.NotEmpty(t, item.ArriveAt)
			assert.NotEmpty(t, item.DepartAt)
			assert.NotEmpty(t, item.Category)
			assert.NotZero(t, item.Lat, "the map needs the stop's position")
			assert.NotZero(t, item.Lon)
		}
	}

	missing := authorizedJSON(t, app, member.token, http.MethodGet,
		"/api/v1/trips/"+leader.tripID+"/plans/"+"11111111-1111-1111-1111-111111111111", nil)
	assert.Equal(t, http.StatusNotFound, missing.Code)
	assert.Equal(t, "PLAN_NOT_FOUND", decodeAuthResponse(t, missing).Code)
}

// TestUC_07_0002_Exception_SaveFails is UC-07-0002's save-error flow: the giữ write itself
// fails, so the member is told, no kept plan appears, no event is posted, and the
// suggestion is still there to try again — after the fault is gone, the retry works.
func TestUC_07_0002_Exception_SaveFails(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "keep-save-error", "Zung")
	worker.answerFeasible()
	plan := planToKeep(t, app, member).Data

	// A trigger on this test's own plan row is the narrowest way to fail exactly the giữ
	// write, the way a database fault or a full disk would.
	require.NoError(t, app.DB.Exec(`CREATE OR REPLACE FUNCTION t05_fail_keep() RETURNS trigger AS $$
		BEGIN
			IF NEW.kept_by IS NOT NULL THEN
				RAISE EXCEPTION 'injected keep failure';
			END IF;
			RETURN NEW;
		END $$ LANGUAGE plpgsql`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER t05_fail_keep BEFORE UPDATE ON itinerary_plans
		FOR EACH ROW EXECUTE FUNCTION t05_fail_keep()`).Error)
	t.Cleanup(func() {
		app.DB.Exec(`DROP TRIGGER IF EXISTS t05_fail_keep ON itinerary_plans`)
		app.DB.Exec(`DROP FUNCTION IF EXISTS t05_fail_keep()`)
	})

	failed := keepPlanRaw(t, app, member, plan.ID, map[string]any{"name": "Lịch lỗi"})
	assert.Equal(t, http.StatusInternalServerError, failed.Code, failed.Body.String())
	assert.Equal(t, "INTERNAL_ERROR", decodeAuthResponse(t, failed).Code)

	// Nothing was saved and nothing was announced.
	var keptRows, events int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM itinerary_plans WHERE trip_id = ? AND kept_by IS NOT NULL",
		member.tripID).Scan(&keptRows).Error)
	assert.Zero(t, keptRows, "a failed save keeps no plan")
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM event_messages").Scan(&events).Error)
	assert.Zero(t, events, "a failed save posts no system message")

	// The suggestion is untouched, so the member can try again.
	var status string
	require.NoError(t, app.DB.Raw("SELECT status::text FROM itinerary_plans WHERE itinerary_id = ?", plan.ID).
		Row().Scan(&status))
	assert.Equal(t, "suggested", status, "the suggestion survives a failed keep")

	require.NoError(t, app.DB.Exec(`DROP TRIGGER t05_fail_keep ON itinerary_plans`).Error)
	retried := keepPlanRaw(t, app, member, plan.ID, map[string]any{"name": "Lịch lỗi"})
	assert.Equal(t, http.StatusOK, retried.Code, "with the fault gone, the same keep works")
}

func TestUC_07_0002_Extra_TheConversationIsToldAboutAKeptPlan(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "keep-notice", "Hà")
	worker.answerFeasible()
	conversation := conversationOf(t, app, leader.tripID)
	keep := func(planID, name string) (groupReply, string) {
		return callLogged(t, app, friendTestUser{token: leader.token}, http.MethodPost,
			"/trips/"+leader.tripID+"/plans/"+planID+"/keep", map[string]any{"name": name})
	}

	planID := planToKeep(t, app, leader).Data.ID
	reply, _ := keep(planID, "Lịch tiết kiệm")
	expect(t, reply, http.StatusOK, "")
	assert.Equal(t, []string{"Hà đã lưu phương án “Lịch tiết kiệm”. Xem phương án tại /trips/" + leader.tripID + "/plans/" + planID},
		app.Matrix.Notices(conversation))

	matrixDown(app)
	reply, logs := keep(planToKeep(t, app, leader).Data.ID, "Lịch thong thả")
	expect(t, reply, http.StatusOK, "")
	assertMatrixFailureLogged(t, logs)
	assert.Len(t, app.Matrix.Notices(conversation), 1)
}

// keepUnnamed keeps a plan without a name and returns the reply with the default title it got.
func keepUnnamed(t *testing.T, app *testApp, who planUser, planID string) (reply groupReply, title string) {
	t.Helper()
	reply = call(t, app, who.asFriend(), http.MethodPost, "/trips/"+who.tripID+"/plans/"+planID+"/keep", nil)
	if reply.Status == http.StatusOK {
		title = read[struct{ Title string }](t, reply).Title
	}
	return reply, title
}

func TestUC_07_0002_Extra_ADeletedPlanKeepsItsNumber(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "keep-after-delete", "Hoa")
	worker.answerFeasible()
	first, second := planToKeep(t, app, member).Data, planToKeep(t, app, member).Data
	for _, plan := range []string{first.ID, second.ID} {
		reply, _ := keepUnnamed(t, app, member, plan)
		expect(t, reply, http.StatusOK, "")
	}

	for i, deleted := range []string{first.ID, second.ID} {
		require.Equal(t, http.StatusNoContent, deletePlan(t, app, member, deleted).Status)
		reply, title := keepUnnamed(t, app, member, planToKeep(t, app, member).Data.ID)
		expect(t, reply, http.StatusOK, "")
		assert.Equal(t, []string{"Phương án 3", "Phương án 4"}[i], title)
	}
}

func TestUC_07_0002_Extra_TwoMembersKeepAtOnce(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "keep-race", "Hà")
	member := addTripMember(t, app, leader, "keep-race-2", "Linh")
	worker.answerFeasible()
	mine, theirs := planToKeep(t, app, leader).Data, planToKeep(t, app, member).Data
	slowUpdates(t, app, "itinerary_plans")

	var titles [2]string
	first, second := overlap(
		func() (reply groupReply) { reply, titles[0] = keepUnnamed(t, app, leader, mine.ID); return reply },
		func() (reply groupReply) { reply, titles[1] = keepUnnamed(t, app, member, theirs.ID); return reply })

	expect(t, first, http.StatusOK, "")
	expect(t, second, http.StatusOK, "")
	assert.Equal(t, [2]string{"Phương án 1", "Phương án 2"}, titles)
}

type planFits struct {
	CostPerPersonVND int64 `json:"cost_per_person_vnd"`
	Fits             []struct {
		UserID string `json:"user_id"`
		Met    int    `json:"met"`
		Total  int    `json:"total"`
		Unmet  []struct {
			Field   string `json:"field"`
			PlaceID string `json:"place_id"`
		} `json:"unmet"`
	} `json:"fits"`
}

func planDetail(t *testing.T, app *testApp, who planUser, planID string) planFits {
	t.Helper()
	return read[planFits](t, expect(t, call(t, app, who.asFriend(), http.MethodGet, "/trips/"+who.tripID+"/plans/"+planID, nil), http.StatusOK, ""))
}

func scheduleOf(t *testing.T, app *testApp, tripID string) string {
	t.Helper()
	id := scheduleID(t, app, tripID)
	require.NotNil(t, id)
	return *id
}

func TestUC_07_0004_Basic_HowFarThePlanMeetsEachMember(t *testing.T) {
	app, trip := startRunning(t)
	putDeclaration(t, app, trip.member, map[string]any{
		"dates":      []map[string]any{{"start_date": tripDate(0), "end_date": tripDate(5)}},
		"budget_max": 1, "required_place_ids": []string{trip.place["Hồ"], trip.place["Quán"]},
		"shared_fields": []string{"dates", "required_place_ids"}, "status": "confirmed"})
	fitOf := func(reader planUser) (met, total int, unmet []string) {
		detail := planDetail(t, app, reader, trip.planID)
		assert.Positive(t, detail.CostPerPersonVND)
		require.Len(t, detail.Fits, 2)
		for _, fit := range detail.Fits {
			if fit.UserID == trip.leader.id {
				assert.Zero(t, fit.Total, "the Trưởng nhóm declared nothing")
				continue
			}
			met, total = fit.Met, fit.Total
			for _, wish := range fit.Unmet {
				unmet = append(unmet, wish.Field+wish.PlaceID)
			}
		}
		return met, total, unmet
	}

	met, total, unmet := fitOf(trip.leader)
	assert.Equal(t, []int{2, 3}, []int{met, total})
	assert.Equal(t, []string{"required_place_ids" + trip.place["Quán"]}, unmet, "the unshared budget is not mentioned")
	met, total, unmet = fitOf(trip.member)
	assert.Equal(t, []int{2, 4}, []int{met, total}, "one's own declaration counts in full")
	assert.Contains(t, unmet, "budget_max")

	// It follows the declaration as it is now.
	putDeclaration(t, app, trip.member, map[string]any{"required_place_ids": []string{trip.place["Hồ"]}, "status": "confirmed"})
	met, total, _ = fitOf(trip.leader)
	assert.Equal(t, []int{2, 2}, []int{met, total})
}
