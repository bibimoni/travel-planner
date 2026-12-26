package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

func TestUC_08_0003_Basic_PreviewThenSend(t *testing.T) {
	app, trip := startRunning(t)
	setClock(t, app, "08:30")

	options := offered(t, app, trip.member, trip.planID, 2)

	require.Len(t, options, 3)
	assert.Equal(t, []string{"Hồ 08:15-09:15", "Chùa 10:00-11:00", "Đền 11:15-12:15"}, stopsOf(options["later"].Stops))
	assert.Equal(t, []string{"Hồ 08:15-09:15", "Đền 10:45-11:45"}, stopsOf(options["drop"].Stops))
	assert.Equal(t, int64(-2*20000), options["drop"].CostDeltaVND, "two people no longer pay Chùa")
	assert.Equal(t, []string{"Hồ 08:15-09:15", "Quán 09:30-10:15", "Đền 10:45-11:45"}, stopsOf(options["replace"].Stops))
	assert.Equal(t, trip.place["Quán"], options["replace"].PlaceID)
	assert.Equal(t, int64(2*(40000-20000)), options["replace"].CostDeltaVND)
	assert.Empty(t, openLive(t, app, trip.leader).Adjustments, "only the member who asked has seen them")
	assertUntouched(t, app, trip)

	sent := read[adjustment](t, expect(t, send(t, app, trip.member, trip.planID, options["replace"], "Mình đau chân"), http.StatusCreated, ""))

	assert.Equal(t, []string{"pending", "weather", "Mình đau chân", "Linh"}, []string{sent.Status, sent.Reason, sent.Note, sent.Author.DisplayName})
	assert.True(t, sent.Posted)
	assert.Equal(t, options["replace"].Stops, sent.Stops, "the nhóm gets what the member confirmed")
	assert.Equal(t, options["replace"].Changes, sent.Changes)
	assert.Equal(t, tripDate(0), sent.Date)
	notices := app.Matrix.Notices(trip.room)[trip.told:]
	require.Len(t, notices, 1)
	for _, part := range []string{"Linh", "Chùa", "Quán", "/trips/" + trip.leader.tripID + "/live?adjustment=" + sent.ID} {
		assert.Contains(t, notices[0], part)
	}
	assert.NotContains(t, notices[0], "đau chân")
	live := openLive(t, app, trip.leader)
	require.Len(t, live.Adjustments, 1)
	assert.Equal(t, sent, live.Adjustments[0])
	assert.Equal(t, trip.planID, live.PlanID, "the lịch trình in force has not changed")
	assert.Equal(t, today("08:30"), live.ServerTime.Format(time.RFC3339), "one clock for following and adjusting")
	assert.Equal(t, original, itinerary(t, app, trip.member))
}

func ask(t *testing.T, app *testApp, who planUser, body any) groupReply {
	t.Helper()
	return call(t, app, who.asFriend(), "QUERY", "/trips/"+who.tripID+"/adjustments/alternatives", body)
}

func TestUC_08_0003_Alternative_UnsureWhatToChange(t *testing.T) {
	app, trip := startRunning(t)
	setClock(t, app, "09:20")

	// 3.1: naming no stop is answered with a question, for this member only.
	asked := read[alternatives](t, expect(t, ask(t, app, trip.member, nil), http.StatusOK, ""))

	assert.NotEmpty(t, asked.Question)
	assert.Empty(t, asked.Alternatives)
	assert.Equal(t, original[1:], stopsOf(asked.Stops), "only the stops still ahead can change")
	assertUntouched(t, app, trip)

	// Back at step 3 with the stop they picked.
	assert.NotEmpty(t, offered(t, app, trip.member, asked.PlanID, asked.Stops[0].Seq))
}

func TestUC_08_0003_Exception_NothingFits(t *testing.T) {
	t.Run("the stop is over", func(t *testing.T) {
		app, trip := startRunning(t)
		setClock(t, app, "09:15")

		answer := read[alternatives](t, expect(t, previewStop(t, app, trip.member, trip.planID, 1), http.StatusOK, ""))

		assert.Empty(t, answer.Alternatives)
		require.Len(t, answer.Conflicts, 1)
		assert.Contains(t, answer.Conflicts[0], "Hồ")
		assertUntouched(t, app, trip)
	})
	t.Run("each way conflicts", func(t *testing.T) {
		app, trip := startRunning(t)
		// Quán is gone and Đền closes at 11:45; nobody can walk from Hồ to a Đền 5 km away in time without Chùa between.
		require.NoError(t, app.DB.Exec("UPDATE places SET operating_status = 'closed' WHERE place_id = ?", trip.place["Quán"]).Error)
		require.NoError(t, app.DB.Exec(`UPDATE places SET location = ST_SetSRID(ST_MakePoint(105.85, 21.1), 4326)::geography
			WHERE place_id = ?`, trip.place["Đền"]).Error)
		straightRoads(t, app)
		setPlaceHours(t, app, trip.place["Đền"], [2]int{420, 705})
		require.NoError(t, app.DB.Exec(`UPDATE itinerary_items SET arrive_at = arrive_at - interval '1 hour', depart_at = depart_at - interval '1 hour'
			WHERE itinerary_id = ? AND seq_no = 3`, trip.planID).Error)
		require.NoError(t, app.DB.Exec(`UPDATE itinerary_items SET depart_at = arrive_at + interval '10 minutes' WHERE itinerary_id = ? AND seq_no = 2`, trip.planID).Error)

		answer := read[alternatives](t, expect(t, previewStop(t, app, trip.member, trip.planID, 2), http.StatusOK, ""))

		assert.Empty(t, answer.Alternatives)
		require.Len(t, answer.Conflicts, 3)
		assert.Contains(t, answer.Conflicts[0], "Đền không mở cửa")
		assert.Contains(t, answer.Conflicts[1], "Không kịp đi từ Hồ")
		assert.Contains(t, answer.Conflicts[2], "thay được Chùa")
	})
}

func TestUC_08_0003_Exception_WorkingItOutFails(t *testing.T) {
	app, trip := startRunning(t)
	option := offered(t, app, trip.member, trip.planID, 2)["drop"]
	require.NoError(t, app.DB.Exec("ALTER TABLE places RENAME COLUMN hours_state TO gone").Error)

	expect(t, previewStop(t, app, trip.member, trip.planID, 2), http.StatusInternalServerError, "INTERNAL_ERROR")
	expect(t, send(t, app, trip.member, trip.planID, option, ""), http.StatusInternalServerError, "INTERNAL_ERROR")

	require.NoError(t, app.DB.Exec("ALTER TABLE places RENAME COLUMN gone TO hours_state").Error)
	failWrites(t, app, "adjustments", "INSERT")
	expect(t, send(t, app, trip.member, trip.planID, option, ""), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.Empty(t, openLive(t, app, trip.member).Adjustments)
	assertUntouched(t, app, trip)
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM itinerary_plans WHERE trip_id = ? AND itinerary_id <> ?", trip.leader.tripID, trip.planID),
		"no copy is left behind")
}

func TestUC_08_0003_Exception_ReadingItBackFails(t *testing.T) {
	app, trip := startRunning(t)
	option := offered(t, app, trip.member, trip.planID, 2)["drop"]
	restore := spoilAdjustments(t, app, "INSERT")

	expect(t, send(t, app, trip.member, trip.planID, option, ""), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM adjustments"), "an error means that nothing was sent")
	assertUntouched(t, app, trip)
	restore()
	expect(t, send(t, app, trip.member, trip.planID, option, ""), http.StatusCreated, "")
	assert.Len(t, openLive(t, app, trip.member).Adjustments, 1, "trying again makes no second proposal")
}

func TestUC_08_0003_Exception_CancelBeforeSending(t *testing.T) {
	app, trip := startRunning(t)

	require.NotEmpty(t, offered(t, app, trip.member, trip.planID, 2))

	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM adjustments"))
	assert.Equal(t, int64(1), countRows(t, app, "SELECT count(*) FROM itinerary_plans WHERE trip_id = ?", trip.leader.tripID))
	assertUntouched(t, app, trip)
}

func TestUC_08_0003_Exception_TheMessageDoesNotArrive(t *testing.T) {
	app, trip := startRunning(t)
	option := offered(t, app, trip.member, trip.planID, 2)["drop"]
	matrixDown(app)

	sent := read[adjustment](t, expect(t, send(t, app, trip.member, trip.planID, option, ""), http.StatusCreated, ""))

	assert.False(t, sent.Posted, "the sender learns that the nhóm has not been told")
	assert.Equal(t, "pending", sent.Status)
	again := func(who planUser) groupReply {
		return call(t, app, who.asFriend(), http.MethodPost, "/trips/"+who.tripID+"/adjustments/"+sent.ID+"/post", nil)
	}
	reply, logs := callLogged(t, app, trip.member.asFriend(), http.MethodPost, "/trips/"+trip.member.tripID+"/adjustments/"+sent.ID+"/post", nil)
	expect(t, reply, http.StatusServiceUnavailable, "UNAVAILABLE")
	assertMatrixFailureLogged(t, logs)
	app.Matrix.FailWhen(nil)
	expect(t, again(trip.leader), http.StatusForbidden, "FORBIDDEN")

	assert.True(t, read[adjustment](t, expect(t, again(trip.member), http.StatusOK, "")).Posted)
	assert.True(t, read[adjustment](t, expect(t, again(trip.member), http.StatusOK, "")).Posted)

	assert.Len(t, app.Matrix.Notices(trip.room), trip.told+1, "posted once")
	proposals := openLive(t, app, trip.leader).Adjustments
	require.Len(t, proposals, 1, "posting again makes no second proposal")
	assert.True(t, proposals[0].Posted)
}

func TestUC_08_0003_Extra_TheItineraryChangedSinceThePreview(t *testing.T) {
	app, trip := startRunning(t)
	stale := offered(t, app, trip.member, trip.planID, 3)["drop"]
	applied := propose(t, app, trip.leader, 2, "drop")
	expect(t, apply(t, app, trip.leader, applied.ID), http.StatusOK, "")

	expect(t, previewStop(t, app, trip.member, trip.planID, 3), http.StatusConflict, "ITINERARY_CHANGED")
	expect(t, send(t, app, trip.member, trip.planID, stale, ""), http.StatusConflict, "ITINERARY_CHANGED")

	// The same lịch trình, but the outcome is no longer the one the member saw.
	planID := openLive(t, app, trip.member).PlanID
	seen := offered(t, app, trip.member, planID, 2)["later"]
	setClock(t, app, "11:20")
	expect(t, send(t, app, trip.member, planID, seen, ""), http.StatusConflict, "ITINERARY_CHANGED")
	assert.Len(t, openLive(t, app, trip.member).Adjustments, 1)
}

func TestUC_08_0003_Extra_AgainstAnApplyAtTheSameTime(t *testing.T) {
	app, trip := startRunning(t)
	first := propose(t, app, trip.leader, 2, "drop")
	option := offered(t, app, trip.member, trip.planID, 3)["drop"]
	slowUpdates(t, app, "trips")

	applied, sent := overlap(
		func() groupReply { return apply(t, app, trip.leader, first.ID) },
		func() groupReply { return send(t, app, trip.member, trip.planID, option, "") })

	assert.Equal(t, http.StatusOK, applied.Status, applied.Code)
	assert.Equal(t, "ITINERARY_CHANGED", sent.Code, "no proposal is made from a lịch trình nobody follows")
	assert.Equal(t, map[string]string{first.ID: "applied"}, statuses(t, app, trip.leader))
}

func TestUC_08_0003_Extra_AgainstDeletingThePlanInForce(t *testing.T) {
	app, trip := startRunning(t)
	option := offered(t, app, trip.member, trip.planID, 2)["drop"]
	slowWrites(t, app, "itinerary_plans", "INSERT")

	sent, deleted := overlap(
		func() groupReply { return send(t, app, trip.member, trip.planID, option, "") },
		func() groupReply { return deletePlan(t, app, trip.leader, trip.planID) })

	assert.Equal(t, http.StatusCreated, sent.Status, sent.Code)
	assert.Equal(t, "PLAN_SCHEDULED", deleted.Code, "neither waits for the other forever")
}

func TestUC_08_0003_Extra_OnlySoManyPending(t *testing.T) {
	app, trip := startRunning(t)
	limit := app.config.Trips.Adjustments.MaxPending
	for range limit - 1 {
		propose(t, app, trip.member, 3, "drop")
	}
	option := offered(t, app, trip.member, trip.planID, 2)["drop"]
	plans := func() int64 { return countRows(t, app, "SELECT count(*) FROM itinerary_plans") }
	before := plans()
	slowWrites(t, app, "itinerary_plans", "INSERT")

	last, refused := overlap(
		func() groupReply { return send(t, app, trip.member, trip.planID, option, "") },
		func() groupReply { return send(t, app, trip.member, trip.planID, option, "") })

	assert.Equal(t, http.StatusCreated, last.Status, last.Code)
	assert.Equal(t, "TOO_MANY_PENDING_ADJUSTMENTS", refused.Code)
	assert.Len(t, openLive(t, app, trip.member).Adjustments, limit)
	assert.Equal(t, before+1, plans(), "no copy is left behind")

	// Each member has their own, and those that expired no longer count.
	theirs := propose(t, app, trip.leader, 2, "drop")
	expect(t, apply(t, app, trip.leader, theirs.ID), http.StatusOK, "")
	propose(t, app, trip.member, 2, "drop")
}

func TestUC_08_0003_Extra_NoReplacementWithoutVisitTime(t *testing.T) {
	app, trip := startRunning(t)
	require.NoError(t, app.DB.Exec(`DELETE FROM place_activities WHERE place_id = ?`, trip.place["Quán"]).Error)
	require.NoError(t, app.DB.Exec(`UPDATE places SET visit_duration_min = NULL WHERE place_id = ?`, trip.place["Quán"]).Error)

	options := offered(t, app, trip.member, trip.planID, 2)
	assert.NotContains(t, options, "replace", "a place with no visit time is never offered as a replacement")
}

func TestUC_08_0003_Extra_ReplaceDropsTheLeftOutNote(t *testing.T) {
	app, trip := startRunning(t)
	const keptNote = "Ghi chú khác vẫn còn."
	leftOut := `["Địa điểm đã chọn 'Quán' không được xếp vào lịch trình: chưa có thời lượng tham quan.", "` + keptNote + `"]`
	require.NoError(t, app.DB.Exec(`UPDATE itinerary_plans SET notes = ?::jsonb WHERE itinerary_id = ?`, leftOut, trip.planID).Error)

	sent := propose(t, app, trip.member, 2, "replace")
	var copyID string
	require.NoError(t, app.DB.Raw("SELECT plan_id FROM adjustments WHERE adjustment_id = ?", sent.ID).Scan(&copyID).Error)
	expect(t, apply(t, app, trip.leader, sent.ID), http.StatusOK, "")
	notes := reloadPlan(t, app, trip.leader, copyID).Data.Notes
	assert.Contains(t, notes, keptNote)
	assert.NotContains(t, strings.Join(notes, " "), "Quán")
}

func TestUC_08_0003_Extra_AStopThatHasBegun(t *testing.T) {
	app, trip := startRunning(t)
	// Chùa began at 09:30 and is not over.
	setClock(t, app, "10:05")

	options := offered(t, app, trip.member, trip.planID, 2)

	assert.Equal(t, []string{"Hồ 08:15-09:15", "Chùa 10:30-11:30", "Đền 11:45-12:45"}, stopsOf(options["later"].Stops),
		"by the first half hour that is still ahead")
	replaced := options["replace"]
	assert.Equal(t, []string{"Hồ 08:15-09:15", "Quán 10:30-11:15", "Đền 11:18-12:18"}, stopsOf(replaced.Stops), "Đền waits for a longer Quán")
	require.Len(t, replaced.Changes, 2)
	assert.Equal(t, []string{"replace", "later"}, []string{replaced.Changes[0].Kind, replaced.Changes[1].Kind})
	setPlaceVisitMinutes(t, app, trip.place["Quán"], 10)
	assert.Equal(t, []string{"Hồ 08:15-09:15", "Quán 10:30-10:40", "Đền 10:45-11:45"}, stopsOf(offered(t, app, trip.member, trip.planID, 2)["replace"].Stops))
}

func TestUC_08_0003_Extra_TheRoadIsSlowerLater(t *testing.T) {
	app, trip := startRunning(t, func(cfg *config.Config) {
		cfg.Plans.Defaults.HourlyFactors = map[string][][3]float64{
			cfg.Plans.Defaults.TravelMode: {{0, 570, 1}, {570, 960, 1.15}, {960, 1440, 1}},
		}
	})
	// 1 km between Chùa and Đền: 13.3 minutes before 09:30 and 15.3 after it.
	require.NoError(t, app.DB.Exec(`UPDATE places SET location = ST_SetSRID(ST_MakePoint(105.85, 21.042), 4326)::geography WHERE place_id = ?`, trip.place["Đền"]).Error)
	straightRoads(t, app)

	options := offered(t, app, trip.member, trip.planID, 2)

	assert.Equal(t, []string{"Hồ 08:15-09:15", "Chùa 10:00-11:00", "Đền 11:16-12:16"}, stopsOf(options["later"].Stops))
}

func TestUC_08_0003_Extra_OpenLongEnoughForTheVisit(t *testing.T) {
	app, trip := startRunning(t)
	opensAt := func(minute int) {
		t.Helper()
		setPlaceHours(t, app, trip.place["Đền"], [2]int{minute, 1320})
	}
	// Later, Đền is visited 11:15-12:15 and needs its 60 minutes.
	opensAt(11*60 + 45)
	assert.NotContains(t, offered(t, app, trip.member, trip.planID, 3), "later", "half an hour of it is not a visit")
	opensAt(11*60 + 16)
	assert.NotContains(t, offered(t, app, trip.member, trip.planID, 3), "later")
	opensAt(11*60 + 15)
	assert.Contains(t, offered(t, app, trip.member, trip.planID, 3), "later")

	// As the solver plans it, one may also arrive early and wait.
	require.NoError(t, app.DB.Exec("UPDATE itinerary_items SET depart_at = depart_at + interval '20 seconds', arrive_at = arrive_at - interval '20 minutes 20 seconds' WHERE itinerary_id = ? AND place_id = ?",
		trip.planID, trip.place["Đền"]).Error)
	opensAt(11*60 + 15)
	assert.Contains(t, offered(t, app, trip.member, trip.planID, 3), "later", "arriving 10:54:40, inside from 11:15 to 12:15:20")
}

func TestUC_08_0003_Extra_OnlyWhatTheChangeTouchesIsJudged(t *testing.T) {
	app, trip := startRunning(t)
	require.NoError(t, app.DB.Exec("UPDATE places SET operating_status = 'closed' WHERE place_id IN ?", []string{trip.place["Chùa"], trip.place["Đền"]}).Error)

	// Two places closed: moving them is refused, but each can still be dropped, one proposal at a time.
	options := offered(t, app, trip.member, trip.planID, 2)
	assert.NotContains(t, options, "later")
	assert.Contains(t, options, "drop")
	assert.Contains(t, options, "replace")
}

func TestUC_08_0003_Extra_OnlyWhileTheTripIsRunning(t *testing.T) {
	app, trip := startRunning(t)
	option := offered(t, app, trip.member, trip.planID, 2)["drop"]
	refused := func(status int, code string) {
		t.Helper()
		expect(t, previewStop(t, app, trip.member, trip.planID, 2), status, code)
		expect(t, send(t, app, trip.member, trip.planID, option, ""), status, code)
	}
	for _, state := range []string{"planning", "not_started"} {
		require.NoError(t, app.DB.Exec("UPDATE trips SET status = CAST(? AS trip_status) WHERE trip_id = ?", state, trip.leader.tripID).Error)
		refused(http.StatusConflict, "TRIP_NOT_RUNNING")
	}
	require.NoError(t, app.DB.Exec("UPDATE trips SET status = 'in_progress' WHERE trip_id = ?", trip.leader.tripID).Error)
	endTrip(t, app, trip.leader.asFriend(), trip.leader.tripID)
	refused(http.StatusConflict, "TRIP_ENDED")
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM adjustments"))
}

func TestUC_08_0003_Alternative_TheLeaderAdjustsBeforeTheTripStarts(t *testing.T) {
	app, trip := startRunning(t)
	require.NoError(t, app.DB.Exec("UPDATE trips SET status = 'not_started' WHERE trip_id = ?", trip.leader.tripID).Error)

	option := offered(t, app, trip.leader, trip.planID, 2)["drop"]

	expect(t, send(t, app, trip.leader, trip.planID, option, ""), http.StatusCreated, "")
	expect(t, send(t, app, trip.leader, trip.member.id, option, ""), http.StatusConflict, "ITINERARY_CHANGED")
}

func TestUC_08_0003_Extra_WhatIsAsked(t *testing.T) {
	app, trip := startRunning(t)
	option := offered(t, app, trip.member, trip.planID, 2)["drop"]
	path := "/trips/" + trip.member.tripID + "/adjustments"
	invalid := func(reply groupReply) map[string]string {
		t.Helper()
		return expect(t, reply, http.StatusUnprocessableEntity, "INVALID_INPUT").Errors
	}
	assert.Equal(t, map[string]string{"plan_id": "REQUIRED", "seq": "REQUIRED"}, invalid(ask(t, app, trip.member, map[string]any{"day": 1})))
	assert.Equal(t, map[string]string{"seq": "INVALID"}, invalid(previewStop(t, app, trip.member, trip.planID, 9)))
	assert.Equal(t, map[string]string{"plan_id": "REQUIRED", "kind": "REQUIRED", "day": "REQUIRED", "seq": "REQUIRED", "revision": "REQUIRED", "reason": "REQUIRED"},
		invalid(call(t, app, trip.member.asFriend(), http.MethodPost, path, map[string]any{})))
	assert.Equal(t, map[string]string{"kind": "NOT_ALLOWED", "reason": "NOT_ALLOWED"}, invalid(call(t, app, trip.member.asFriend(), http.MethodPost, path,
		map[string]any{"plan_id": trip.planID, "kind": "swap", "day": 1, "seq": 2, "revision": "x", "reason": "bored"})))
	assert.Equal(t, map[string]string{"note": "TOO_LONG"}, invalid(send(t, app, trip.member, trip.planID, option, strings.Repeat("đ", 501))))
	// A place the preview never offered cannot be slipped in.
	option.Kind, option.PlaceID = "replace", trip.place["Đền"]
	expect(t, send(t, app, trip.member, trip.planID, option, ""), http.StatusConflict, "ADJUSTMENT_INVALID")
}

func TestUC_08_0003_Extra_WhoReadsWhat(t *testing.T) {
	app, trip := startRunning(t)
	other := addTripMember(t, app, trip.leader, "adjust-other", "Mai")
	outsider := planUser{token: seedFriendUser(t, app, "adjust-outsider", "Nam").token, tripID: trip.leader.tripID}
	sent := propose(t, app, trip.member, 2, "drop")
	require.Equal(t, "Mình đau chân", sent.Note)

	note := func(who planUser) string { return openLive(t, app, who).Adjustments[0].Note }
	assert.Equal(t, []string{"Mình đau chân", "Mình đau chân", ""}, []string{note(trip.member), note(trip.leader), note(other)},
		"the private note is for its author and for the Trưởng nhóm, who decides")
	assert.Equal(t, sent.Changes, openLive(t, app, other).Adjustments[0].Changes)

	expect(t, ask(t, app, outsider, nil), http.StatusNotFound, "TRIP_NOT_FOUND")
	expect(t, send(t, app, outsider, trip.planID, alternative{Kind: "drop", Day: 1, Seq: 2, Revision: "x"}, ""), http.StatusNotFound, "TRIP_NOT_FOUND")
	for _, action := range []string{"/post", "/apply"} {
		expect(t, call(t, app, outsider.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/adjustments/"+sent.ID+action, nil),
			http.StatusNotFound, "TRIP_NOT_FOUND")
	}
}

func TestUC_08_0003_Extra_AdjustmentCopyKeepsPlanNotes(t *testing.T) {
	app, trip := startRunning(t)
	require.NoError(t, app.DB.Exec(`UPDATE itinerary_plans SET notes = '["Ghi chú của phương án"]'::jsonb WHERE itinerary_id = ?`, trip.planID).Error)
	sent := propose(t, app, trip.member, 2, "drop")
	var copyID string
	require.NoError(t, app.DB.Raw("SELECT plan_id FROM adjustments WHERE adjustment_id = ?", sent.ID).Scan(&copyID).Error)
	expect(t, apply(t, app, trip.leader, sent.ID), http.StatusOK, "")
	assert.Contains(t, reloadPlan(t, app, trip.leader, copyID).Data.Notes, "Ghi chú của phương án")
}

func TestUC_08_0003_Extra_TheCopyIsNoPlanOfTheList(t *testing.T) {
	app, trip := startRunning(t)
	sent := propose(t, app, trip.member, 2, "drop")
	var copyID string
	require.NoError(t, app.DB.Raw("SELECT plan_id FROM adjustments WHERE adjustment_id = ?", sent.ID).Scan(&copyID).Error)
	plans := "/trips/" + trip.leader.tripID + "/plans"
	listed := func() (ids []string) {
		for _, plan := range read[struct {
			Plans []struct{ ID string }
		}](t, call(t, app, trip.leader.asFriend(), http.MethodGet, plans, nil)).Plans {
			ids = append(ids, plan.ID)
		}
		return ids
	}

	expect(t, call(t, app, trip.leader.asFriend(), http.MethodGet, plans+"/"+copyID, nil), http.StatusNotFound, "PLAN_NOT_FOUND")
	expect(t, finalize(t, app, trip.leader, copyID), http.StatusConflict, "TRIP_ALREADY_FINALIZED")
	expect(t, deletePlan(t, app, trip.leader, copyID), http.StatusNotFound, "PLAN_NOT_FOUND")
	keep := func() groupReply {
		return call(t, app, trip.leader.asFriend(), http.MethodPost, plans+"/"+copyID+"/keep", map[string]any{})
	}
	expect(t, keep(), http.StatusNotFound, "PLAN_NOT_FOUND")

	// In force, it can be opened through the trip's schedule_id, but it still joins no list and takes no number.
	expect(t, apply(t, app, trip.leader, sent.ID), http.StatusOK, "")
	assert.Equal(t, copyID, openTrip(t, app, trip.member.asFriend(), trip.member.tripID).ScheduleID)
	expect(t, call(t, app, trip.leader.asFriend(), http.MethodGet, plans+"/"+copyID, nil), http.StatusOK, "")
	expect(t, keep(), http.StatusNotFound, "PLAN_NOT_FOUND")
	assert.Equal(t, []string{trip.planID}, listed())
	expect(t, deletePlan(t, app, trip.leader, trip.planID), http.StatusConflict, "PLAN_SCHEDULED")

	suggested := suggestByButton(t, app, trip.leader, map[string]any{"days": 2, "budget_vnd": 1500000, "start_date": tripDate(30)}).plan(t).Data
	expect(t, call(t, app, trip.leader.asFriend(), http.MethodPost, plans+"/"+suggested.ID+"/keep", map[string]any{}), http.StatusOK, "")
	var title string
	require.NoError(t, app.DB.Raw("SELECT title FROM itinerary_plans WHERE itinerary_id = ?", suggested.ID).Scan(&title).Error)
	assert.Equal(t, "Phương án 2", title)
}

// TestUC_08_0003_Alternative_AskingThroughTheAssistant is flow 1.1: the trợ lý previews, the sender sends.
func TestUC_08_0003_Alternative_AskingThroughTheAssistant(t *testing.T) {
	app, poller, trip := startRunningWithPoller(t)
	setClock(t, app, "09:35")
	ask := func(token, body string) *httptest.ResponseRecorder {
		return authorizedJSON(t, app, token, http.MethodPost, "/api/v1/agent/adjust-itinerary", json.RawMessage(body))
	}
	type answer struct {
		alternatives
		ServerTime string `json:"server_time"`
		SendLink   string `json:"send_link"`
	}
	read := func(recorder *httptest.ResponseRecorder) answer {
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		var envelope struct{ Data answer }
		decodeTestJSON(t, recorder, &envelope)
		return envelope.Data
	}

	sendRequest(t, app, trip.member.token, trip.member.tripID, runAgentInput("", "Cả nhóm đang trễ, đổi lịch giúp mình"), func() {
		call := poller.next(t)
		stops := read(ask(call.Token, `{}`))
		assert.Equal(t, today("09:35"), stops.ServerTime)
		require.Len(t, stops.Stops, 2, "the current stop and the one after it")
		assert.Equal(t, trip.planID, stops.PlanID)
		found := read(ask(call.Token, fmt.Sprintf(`{"plan_id":%q,"day":1,"seq":3}`, trip.planID)))
		assert.NotEmpty(t, found.Alternatives)
		assert.Equal(t, "/trips/"+trip.member.tripID+"/live/report", found.SendLink)
		assert.Equal(t, http.StatusForbidden, ask(call.Token, `{"refit":true}`).Code, "only the Trưởng nhóm")
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, "{}"))
	})
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM adjustments"), "the trợ lý never sends one")
	assert.Equal(t, http.StatusUnauthorized, ask(trip.member.token, `{}`).Code, "a run token only")
}

// TestUC_08_0003_Alternative_TheSmallestChangeAfterAMemberLeft is flow 1.2: the Trưởng nhóm does not keep the lịch trình.
func TestUC_08_0003_Alternative_TheSmallestChangeAfterAMemberLeft(t *testing.T) {
	app, trip := startRunning(t)
	third := addTripMember(t, app, trip.leader, "adjust-third", "Minh")
	for name, cost := range map[string]int{"Hồ": 50000, "Chùa": 90000, "Đền": 40000} {
		require.NoError(t, app.DB.Exec("UPDATE itinerary_items SET est_cost = ? WHERE itinerary_id = ? AND place_id = ?",
			cost, trip.planID, trip.place[name]).Error)
	}
	putDeclaration(t, app, third, map[string]any{"budget_max": 9000000, "status": "confirmed"})
	expect(t, leave(t, app, third.asFriend(), third.tripID), http.StatusOK, "")
	ask := func(who planUser) groupReply {
		return call(t, app, who.asFriend(), "QUERY", "/trips/"+who.tripID+"/adjustments/alternatives", map[string]any{"refit": true})
	}
	cost := func() int64 {
		return planDetail(t, app, trip.leader, scheduleOf(t, app, trip.leader.tripID)).CostPerPersonVND
	}

	fits := read[alternatives](t, expect(t, ask(trip.leader), http.StatusOK, ""))
	assert.Empty(t, fits.Alternatives, "nobody declared a budget the lịch trình breaks")
	require.Len(t, fits.Conflicts, 1)
	expect(t, ask(trip.member), http.StatusForbidden, "FORBIDDEN")

	// Chùa costs the most, but a member who stays requires it.
	budget := cost() - 1
	putDeclaration(t, app, trip.member, map[string]any{"budget_max": budget, "required_place_ids": []string{trip.place["Chùa"]}, "status": "confirmed"})
	found := read[alternatives](t, expect(t, ask(trip.leader), http.StatusOK, "")).Alternatives
	require.Len(t, found, 1)
	assert.Equal(t, "refit", found[0].Kind)
	require.Len(t, found[0].Changes, 1, "no more than needed")
	assert.Contains(t, found[0].Changes[0].Text, "Bỏ Đền", "the cheapest stop that is enough")
	putDeclaration(t, app, trip.member, map[string]any{"preferred_place_ids": []string{trip.place["Đền"]}, "status": "confirmed"})
	found = read[alternatives](t, expect(t, ask(trip.leader), http.StatusOK, "")).Alternatives
	require.Len(t, found, 1)
	assert.Contains(t, found[0].Changes[0].Text, "Bỏ Hồ", "nobody prefers it")
	expect(t, send(t, app, trip.member, trip.planID, found[0], ""), http.StatusForbidden, "FORBIDDEN")
	sent := read[adjustment](t, expect(t, send(t, app, trip.leader, trip.planID, found[0], ""), http.StatusCreated, ""))
	assert.Greater(t, cost(), budget, "sending changes nothing yet")
	expect(t, apply(t, app, trip.leader, sent.ID), http.StatusOK, "")
	assert.LessOrEqual(t, cost(), budget)

	// A budget no change can meet is explained.
	putDeclaration(t, app, trip.member, map[string]any{"budget_max": 1, "status": "confirmed"})
	hopeless := read[alternatives](t, expect(t, ask(trip.leader), http.StatusOK, ""))
	assert.Empty(t, hopeless.Alternatives)
	assert.Len(t, hopeless.Conflicts, 1)
}
