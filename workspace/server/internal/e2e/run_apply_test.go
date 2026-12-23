package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_08_0004_Basic_ApplyAProposal(t *testing.T) {
	app, trip := startRunning(t)
	setClock(t, app, "09:20")
	chosen := propose(t, app, trip.member, 2, "replace")
	other := propose(t, app, trip.member, 3, "drop")
	told := len(app.Matrix.Notices(trip.room))
	before := download(t, app, trip.member)

	// Steps 1 and 2: the link opens /live, where the Trưởng nhóm sees the reason, the scope and the changes.
	proposals := openLive(t, app, trip.leader).Adjustments
	require.Len(t, proposals, 2)
	assert.Equal(t, []string{other.ID, chosen.ID}, []string{proposals[0].ID, proposals[1].ID}, "newest first")
	assert.Equal(t, "weather", proposals[1].Reason)
	assert.NotEmpty(t, proposals[1].Changes)

	applied := read[adjustment](t, expect(t, apply(t, app, trip.leader, chosen.ID), http.StatusOK, ""))

	assert.Equal(t, "applied", applied.Status)
	require.NotNil(t, applied.AppliedBy)
	assert.Equal(t, trip.leader.id, applied.AppliedBy.UserID)
	assert.NotEmpty(t, applied.AppliedAt)
	live := openLive(t, app, trip.member)
	assert.NotEqual(t, trip.planID, live.PlanID)
	assert.Equal(t, "Phố cổ", live.Title)
	assert.Len(t, live.Days, 2)
	assert.Equal(t, []string{"Hồ 08:15-09:15", "Quán 09:30-10:15", "Đền 10:45-11:45"}, itinerary(t, app, trip.member), "what was over stays")
	assert.Equal(t, map[string]string{chosen.ID: "applied", other.ID: "expired"}, statuses(t, app, trip.member))
	notices := app.Matrix.Notices(trip.room)[told:]
	require.Len(t, notices, 1)
	for _, part := range []string{"Linh", "Quán"} {
		assert.Contains(t, notices[0], part)
	}
	assert.NotContains(t, notices[0], "đau chân")
	after := download(t, app, trip.member)
	assert.Equal(t, []string{before.uids()[0], before.uids()[2]}, []string{after.uids()[0], after.uids()[2]}, "the calendar keeps its events")
	assert.Equal(t, "Quán", after.events[1]["SUMMARY"])
	seen := openTrip(t, app, trip.member.asFriend(), trip.member.tripID)
	assert.Equal(t, []string{"in_progress", tripDate(0), tripDate(1)}, []string{seen.Status, seen.StartDate, seen.EndDate})

	// The lịch trình can be adjusted again from there.
	again := propose(t, app, trip.member, 3, "later")
	expect(t, apply(t, app, trip.leader, again.ID), http.StatusOK, "")
	assert.Equal(t, []string{"Hồ 08:15-09:15", "Quán 09:30-10:15", "Đền 11:15-12:15"}, itinerary(t, app, trip.member))
}

func TestUC_08_0004_Exception_NoLongerValid(t *testing.T) {
	refused := func(t *testing.T, app *testApp, trip running, proposal adjustment, reason string) {
		t.Helper()
		told := len(app.Matrix.Notices(trip.room))
		reply := authorizedJSON(t, app, trip.leader.token, http.MethodPost, "/api/v1/trips/"+trip.leader.tripID+"/adjustments/"+proposal.ID+"/apply", nil)
		require.Equal(t, http.StatusConflict, reply.Code, reply.Body.String())
		var body planEnvelope
		decodeTestJSON(t, reply, &body)
		assert.Equal(t, "ADJUSTMENT_INVALID", body.Code)
		assert.Contains(t, body.Message, reason)
		assert.Equal(t, original, itinerary(t, app, trip.leader))
		assert.Equal(t, map[string]string{proposal.ID: "pending"}, statuses(t, app, trip.leader))
		assert.Len(t, app.Matrix.Notices(trip.room), told)
	}
	t.Run("the new place closed down", func(t *testing.T) {
		app, trip := startRunning(t)
		proposal := propose(t, app, trip.member, 2, "replace")
		require.NoError(t, app.DB.Exec("UPDATE places SET operating_status = 'closed' WHERE place_id = ?", trip.place["Quán"]).Error)
		refused(t, app, trip, proposal, "Quán đã ngừng hoạt động")
	})
	t.Run("its opening hours changed", func(t *testing.T) {
		app, trip := startRunning(t)
		proposal := propose(t, app, trip.member, 2, "later")
		setPlaceHours(t, app, trip.place["Đền"], [2]int{420, 700})
		refused(t, app, trip, proposal, "Đền không mở cửa")
	})
	t.Run("the moment has passed", func(t *testing.T) {
		app, trip := startRunning(t)
		proposal := propose(t, app, trip.member, 2, "later")
		setClock(t, app, "10:01")
		refused(t, app, trip, proposal, "đã quá giờ")
	})
	t.Run("the stop is over", func(t *testing.T) {
		app, trip := startRunning(t)
		proposal := propose(t, app, trip.member, 2, "drop")
		setClock(t, app, "10:30")
		refused(t, app, trip, proposal, "đã qua")
	})
}

func TestUC_08_0004_Exception_Expired(t *testing.T) {
	app, trip := startRunning(t)
	first, second := propose(t, app, trip.member, 2, "drop"), propose(t, app, trip.member, 3, "drop")
	expect(t, apply(t, app, trip.leader, first.ID), http.StatusOK, "")
	now := itinerary(t, app, trip.leader)

	expect(t, apply(t, app, trip.leader, second.ID), http.StatusConflict, "ADJUSTMENT_EXPIRED")
	expect(t, apply(t, app, trip.leader, first.ID), http.StatusConflict, "ADJUSTMENT_APPLIED")
	assert.Equal(t, now, itinerary(t, app, trip.leader))

	// A new proposal is possible, until the chuyến đi ends.
	last := propose(t, app, trip.leader, 2, "drop")
	endTrip(t, app, trip.leader.asFriend(), trip.leader.tripID)
	expect(t, apply(t, app, trip.leader, last.ID), http.StatusConflict, "ADJUSTMENT_EXPIRED")
	expect(t, call(t, app, trip.leader.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/adjustments/"+last.ID+"/post", nil), http.StatusOK, "")
	assert.Equal(t, now, itinerary(t, app, trip.leader))
}

func TestUC_08_0004_Exception_TheLeaderDoesNotApply(t *testing.T) {
	app, trip := startRunning(t)
	proposal := propose(t, app, trip.member, 2, "drop")
	told := len(app.Matrix.Notices(trip.room))

	openLive(t, app, trip.leader)

	assert.Equal(t, map[string]string{proposal.ID: "pending"}, statuses(t, app, trip.leader))
	assert.Equal(t, original, itinerary(t, app, trip.leader))
	assert.Len(t, app.Matrix.Notices(trip.room), told)
}

func TestUC_08_0004_Exception_SaveFails(t *testing.T) {
	app, trip := startRunning(t)
	first, second := propose(t, app, trip.member, 2, "drop"), propose(t, app, trip.member, 3, "drop")
	told := len(app.Matrix.Notices(trip.room))
	failWrites(t, app, "adjustments", "UPDATE")

	expect(t, apply(t, app, trip.leader, first.ID), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.Equal(t, trip.planID, openLive(t, app, trip.leader).PlanID, "all of it or nothing")
	assert.Equal(t, map[string]string{first.ID: "pending", second.ID: "pending"}, statuses(t, app, trip.leader))
	assert.Len(t, app.Matrix.Notices(trip.room), told)
}

func TestUC_08_0004_Exception_ReadingItBackFails(t *testing.T) {
	app, trip := startRunning(t)
	proposal := propose(t, app, trip.member, 2, "drop")
	told := len(app.Matrix.Notices(trip.room))
	restore := spoilAdjustments(t, app, "UPDATE")

	expect(t, apply(t, app, trip.leader, proposal.ID), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.Equal(t, trip.planID, openLive(t, app, trip.leader).PlanID, "an error means that nothing was applied")
	assert.Equal(t, map[string]string{proposal.ID: "pending"}, statuses(t, app, trip.leader))
	assert.Len(t, app.Matrix.Notices(trip.room), told)
	restore()
	expect(t, apply(t, app, trip.leader, proposal.ID), http.StatusOK, "")
}

func TestUC_08_0004_Extra_TellingTheRoomCannotUndoIt(t *testing.T) {
	app, trip := startRunning(t)
	proposal := propose(t, app, trip.member, 2, "drop")
	matrixDown(app)

	reply, logs := callLogged(t, app, trip.leader.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/adjustments/"+proposal.ID+"/apply", nil)

	expect(t, reply, http.StatusOK, "")
	assertMatrixFailureLogged(t, logs)
	assert.Len(t, itinerary(t, app, trip.member), 2)
}

func TestUC_08_0004_Extra_OnlyTheLeader(t *testing.T) {
	app, trip := startRunning(t)
	proposal := propose(t, app, trip.member, 2, "drop")
	deputy := addTripMember(t, app, trip.leader, "adjust-deputy", "Phó")
	expect(t, setRole(t, app, trip.leader.asFriend(), trip.leader.tripID, deputy.asFriend(), "deputy"), http.StatusOK, "")
	stranger := seedRequestUser(t, app, "adjust-stranger", "Nam")

	expect(t, apply(t, app, trip.member, proposal.ID), http.StatusForbidden, "FORBIDDEN")
	expect(t, apply(t, app, deputy, proposal.ID), http.StatusForbidden, "FORBIDDEN")
	expect(t, apply(t, app, stranger, proposal.ID), http.StatusNotFound, "ADJUSTMENT_NOT_FOUND")
	assert.Equal(t, "INVALID_FORMAT", expect(t, apply(t, app, trip.leader, "x"), http.StatusUnprocessableEntity, "INVALID_INPUT").Errors["adjustment_id"])
	assert.Equal(t, original, itinerary(t, app, trip.leader))
}

func TestUC_08_0004_Extra_TwoAtOnceHaveOneWinner(t *testing.T) {
	app, trip := startRunning(t)
	first, second := propose(t, app, trip.member, 2, "drop"), propose(t, app, trip.member, 3, "drop")
	told := len(app.Matrix.Notices(trip.room))
	slowUpdates(t, app, "trips")

	won, lost := overlap(
		func() groupReply { return apply(t, app, trip.leader, first.ID) },
		func() groupReply { return apply(t, app, trip.leader, second.ID) })

	assert.Equal(t, http.StatusOK, won.Status, won.Code)
	assert.Equal(t, "ADJUSTMENT_EXPIRED", lost.Code)
	assert.Equal(t, []string{"Hồ 08:15-09:15", "Đền 10:45-11:45"}, itinerary(t, app, trip.leader), "never a mix of both")
	assert.Equal(t, map[string]string{first.ID: "applied", second.ID: "expired"}, statuses(t, app, trip.leader))
	assert.Len(t, app.Matrix.Notices(trip.room), told+1)
}

func TestUC_08_0004_Extra_AgainstEnd(t *testing.T) {
	end := func(app *testApp, trip running) func() groupReply {
		return func() groupReply {
			return call(t, app, trip.leader.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/end", nil)
		}
	}
	t.Run("end first", func(t *testing.T) {
		app, trip := startRunning(t)
		proposal := propose(t, app, trip.member, 2, "drop")
		slowUpdates(t, app, "trips")

		ended, applied := overlap(end(app, trip), func() groupReply { return apply(t, app, trip.leader, proposal.ID) })

		assert.Equal(t, http.StatusOK, ended.Status, ended.Code)
		assert.Equal(t, "ADJUSTMENT_EXPIRED", applied.Code)
		assert.Equal(t, original, itinerary(t, app, trip.leader), "nothing changes after the end")
	})
	t.Run("apply first", func(t *testing.T) {
		app, trip := startRunning(t)
		proposal := propose(t, app, trip.member, 2, "drop")
		slowUpdates(t, app, "trips")

		applied, ended := overlap(func() groupReply { return apply(t, app, trip.leader, proposal.ID) }, end(app, trip))

		assert.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{applied.Status, ended.Status})
		assert.Equal(t, map[string]string{proposal.ID: "applied"}, statuses(t, app, trip.leader))
		assert.Equal(t, "ended", openLive(t, app, trip.leader).Status)
		assert.Len(t, itinerary(t, app, trip.leader), 2)
	})
}

func TestUC_08_0004_Extra_AgainstHandingOverAndDeleting(t *testing.T) {
	t.Run("no longer the leader", func(t *testing.T) {
		app, trip := startRunning(t)
		proposal := propose(t, app, trip.member, 2, "drop")
		slowUpdates(t, app, "group_members")

		handed, applied := overlap(
			func() groupReply {
				return call(t, app, trip.leader.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/leader", map[string]any{"user_id": trip.member.id})
			},
			func() groupReply { return apply(t, app, trip.leader, proposal.ID) })

		assert.Equal(t, http.StatusOK, handed.Status, handed.Code)
		assert.Equal(t, "FORBIDDEN", applied.Code)
		assert.Equal(t, original, itinerary(t, app, trip.leader))
		expect(t, apply(t, app, trip.member, proposal.ID), http.StatusOK, "")
	})
	t.Run("the plan it was chốt from", func(t *testing.T) {
		app, trip := startRunning(t)
		proposal := propose(t, app, trip.member, 2, "drop")
		slowUpdates(t, app, "trips")

		applied, deleted := overlap(
			func() groupReply { return apply(t, app, trip.leader, proposal.ID) },
			func() groupReply { return deletePlan(t, app, trip.leader, trip.planID) })

		assert.Equal(t, http.StatusOK, applied.Status, applied.Code)
		assert.Equal(t, "PLAN_SCHEDULED", deleted.Code)
	})
}

func TestUC_08_0004_Extra_ReplaceKeepsUnknownFeeFlag(t *testing.T) {
	app, trip := startRunning(t)
	setClock(t, app, "07:00")
	require.NoError(t, app.DB.Exec(`UPDATE places SET fee_state = 'unknown', fee_source = NULL,
		fee_checked_on = NULL WHERE place_id = ?`, trip.place["Quán"]).Error)
	chosen := propose(t, app, trip.member, 2, "replace")
	expect(t, apply(t, app, trip.leader, chosen.ID), http.StatusOK, "")
	live := openLive(t, app, trip.leader)
	var feeUnknown, hoursUnknown bool
	require.NoError(t, app.DB.Raw(`SELECT fee_unknown, hours_unknown FROM itinerary_items
		WHERE itinerary_id = ? AND place_id = ?`, live.PlanID, trip.place["Quán"]).Row().Scan(&feeUnknown, &hoursUnknown))
	assert.True(t, feeUnknown, "the replacement stop keeps the unknown fee it was made with")
	assert.False(t, hoursUnknown)
}
