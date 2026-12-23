package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func archive(t *testing.T, app *testApp, who friendTestUser, tripID string) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPost, "/trips/"+tripID+"/archive", nil)
}

func TestUC_03_0006_Basic_ArchiveAnEndedTrip(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, _, trip := trio(t, app)
	endTrip(t, app, leader, trip.ID)
	expect(t, archive(t, app, deputy, trip.ID), http.StatusForbidden, "FORBIDDEN")

	archived := read[groupTrip](t, expect(t, archive(t, app, leader, trip.ID), http.StatusOK, ""))

	assert.True(t, archived.Archived)
	expect(t, inviteTo(t, app, leader, trip.ID, deputy), http.StatusConflict, "TRIP_ARCHIVED")
	expect(t, leave(t, app, deputy, trip.ID), http.StatusConflict, "TRIP_ARCHIVED")
}

func TestUC_03_0006_Exception_NotEndedOrLedgerOpen(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)
	expect(t, archive(t, app, leader, trip.ID), http.StatusConflict, "TRIP_NOT_ENDED")

	endTrip(t, app, leader, trip.ID)
	require.NoError(t, app.DB.Exec("INSERT INTO ledgers (trip_id) VALUES (?)", trip.ID).Error)
	expect(t, archive(t, app, leader, trip.ID), http.StatusConflict, "LEDGER_NOT_SETTLED")

	require.NoError(t, app.DB.Exec("UPDATE ledgers SET status = 'settled', settled_at = now() WHERE trip_id = ?", trip.ID).Error)
	expect(t, archive(t, app, leader, trip.ID), http.StatusOK, "")
}

func TestUC_03_0006_Exception_CancelKeepsTheTripActive(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)

	assert.False(t, openTrip(t, app, leader, trip.ID).Archived)
}

func TestUC_03_0006_Exception_SaveFails(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)
	endTrip(t, app, leader, trip.ID)
	failWrites(t, app, "trips", "UPDATE")

	expect(t, archive(t, app, leader, trip.ID), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.False(t, openTrip(t, app, leader, trip.ID).Archived)
}

// Ending is UC-08-0006 (run_end_test.go); this is what it does to the nhóm before archiving.
func TestUC_03_0006_Extra_EndTellsEveryMemberAndFreezesTheTrip(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)
	expect(t, call(t, app, deputy, http.MethodPost, "/trips/"+trip.ID+"/end", nil), http.StatusForbidden, "FORBIDDEN")

	endTrip(t, app, leader, trip.ID)

	for _, who := range []friendTestUser{leader, deputy, member} {
		assert.Equal(t, int64(1), notificationCountOfType(t, app, who.id, "trip.ended"))
	}
	expect(t, call(t, app, leader, http.MethodPost, "/trips/"+trip.ID+"/end", nil), http.StatusConflict, "TRIP_ENDED")
	expect(t, call(t, app, leader, http.MethodPatch, "/trips/"+trip.ID, map[string]any{"name": "x"}), http.StatusConflict, "TRIP_ENDED")
	expect(t, removeMember(t, app, leader, trip.ID, member), http.StatusConflict, "TRIP_ENDED")
	expect(t, call(t, app, leader, http.MethodPost, "/trips/"+trip.ID+"/invite-link", linkDays(7)), http.StatusConflict, "TRIP_ENDED")
}
