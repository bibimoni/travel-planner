package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_08_0006_Basic_EndExpiresWhatWasPending(t *testing.T) {
	app, trip := startRunning(t)
	expect(t, openChat(t, app, trip.leader.asFriend(), trip.leader.tripID), http.StatusOK, "")
	pending := propose(t, app, trip.member, 2, "drop")
	told := len(app.Matrix.Notices(trip.room))
	readOnlyWhenTold := true
	app.Matrix.FailWhen(func(call, _ string) error {
		if call == "RoomClosed" {
			readOnlyWhenTold = false
		}
		if call == "SendNotice" {
			assert.True(t, readOnlyWhenTold, "the message goes out before the room is closed")
		}
		return nil
	})

	endTrip(t, app, trip.leader.asFriend(), trip.leader.tripID)

	for _, who := range []planUser{trip.leader, trip.member} {
		live := openLive(t, app, who)
		assert.Equal(t, "ended", live.Status)
		assert.Equal(t, original, itinerary(t, app, who), "it can still be looked back on")
		assert.Equal(t, map[string]string{pending.ID: "expired"}, statuses(t, app, who))
		assert.Equal(t, int64(1), notificationCountOfType(t, app, who.id, "trip.ended"))
	}
	assert.NotZero(t, countRows(t, app, "SELECT count(*) FROM trips WHERE trip_id = ? AND ended_at IS NOT NULL", trip.leader.tripID))
	notices := app.Matrix.Notices(trip.room)[told:]
	require.Len(t, notices, 1)
	assert.Contains(t, notices[0], "đã kết thúc")
	assert.True(t, chatRoom(t, app, trip.leader.tripID).ReadOnly)
}

func TestUC_08_0006_Basic_EndBeforeItStarts(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)

	endTrip(t, app, leader, trip.ID)

	assert.Equal(t, "ended", openTrip(t, app, leader, trip.ID).Status)
}

func TestUC_08_0006_Alternative_TellingPeopleFails(t *testing.T) {
	app, trip := startRunning(t)
	pending := propose(t, app, trip.member, 2, "drop")
	matrixDown(app)
	failNotificationInserts(t, app)

	reply, logs := callLogged(t, app, trip.leader.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/end", nil)

	expect(t, reply, http.StatusOK, "")
	assertMatrixFailureLogged(t, logs)
	assertLogged(t, logs, "notify trip.ended")
	assert.Equal(t, "ended", openLive(t, app, trip.member).Status)
	assert.Equal(t, map[string]string{pending.ID: "expired"}, statuses(t, app, trip.member))
}

func TestUC_08_0006_Alternative_AFailedNoticeIsSentAgain(t *testing.T) {
	app, trip := startRunning(t)
	require.NoError(t, app.DB.Exec(`CREATE SEQUENCE notice_tries`).Error)
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION fail_first_notice() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN IF nextval('notice_tries') = 1 THEN RAISE EXCEPTION 'forced write failure'; END IF; RETURN NEW; END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER fail_first_notice BEFORE INSERT ON notifications
		FOR EACH ROW EXECUTE FUNCTION fail_first_notice()`).Error)

	endTrip(t, app, trip.leader.asFriend(), trip.leader.tripID)

	for _, who := range []planUser{trip.leader, trip.member} {
		assert.Equal(t, int64(1), notificationCountOfType(t, app, who.id, "trip.ended"))
	}
}

func TestUC_08_0006_Exception_EndedInAnotherSession(t *testing.T) {
	app, trip := startRunning(t)
	endTrip(t, app, trip.leader.asFriend(), trip.leader.tripID)
	told := len(app.Matrix.Notices(trip.room))

	expect(t, call(t, app, trip.leader.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/end", nil), http.StatusConflict, "TRIP_ENDED")

	assert.Len(t, app.Matrix.Notices(trip.room), told)
	assert.Equal(t, int64(1), notificationCountOfType(t, app, trip.member.id, "trip.ended"))
}

func TestUC_08_0006_Exception_CancelAtTheConfirmation(t *testing.T) {
	app, trip := startRunning(t)
	pending := propose(t, app, trip.member, 2, "drop")

	// The confirmation is the web app's; going back sends nothing.
	assert.Equal(t, "in_progress", openLive(t, app, trip.leader).Status)
	assert.Equal(t, map[string]string{pending.ID: "pending"}, statuses(t, app, trip.leader))
}

func TestUC_08_0006_Extra_AllOfItOrNothing(t *testing.T) {
	app, trip := startRunning(t)
	pending := propose(t, app, trip.member, 2, "drop")
	failWrites(t, app, "adjustments", "UPDATE")

	expect(t, call(t, app, trip.leader.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/end", nil), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.Equal(t, "in_progress", openLive(t, app, trip.leader).Status)
	assert.Equal(t, map[string]string{pending.ID: "pending"}, statuses(t, app, trip.leader))
	assert.Zero(t, notificationCountOfType(t, app, trip.member.id, "trip.ended"))
}
