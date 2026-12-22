package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func edit(t *testing.T, app *testApp, who friendTestUser, tripID string, body map[string]any) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPatch, "/trips/"+tripID, body)
}

func TestUC_03_0001_Basic_DeputyEdits(t *testing.T) {
	app := newGroupApp(t)
	_, deputy, member, trip := trio(t, app)

	expect(t, edit(t, app, deputy, trip.ID, map[string]any{"name": "Đà Lạt mùa hoa", "description": "3 ngày"}), http.StatusOK, "")

	seen := openTrip(t, app, member, trip.ID)
	assert.Equal(t, "Đà Lạt mùa hoa", seen.Name)
	assert.Equal(t, "3 ngày", seen.Description)
	assert.Len(t, seen.Members, 3)
}

func TestUC_03_0001_Alternative_NameAndDatesTogether(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)

	saved := read[groupTrip](t, expect(t, edit(t, app, leader, trip.ID,
		map[string]any{"name": "Huế", "start_date": "2030-05-10", "end_date": "2030-05-11"}), http.StatusOK, ""))

	for _, seen := range []groupTrip{saved, openTrip(t, app, leader, trip.ID)} {
		assert.Equal(t, []string{"Huế", "2030-05-10", "2030-05-11"}, []string{seen.Name, seen.StartDate, seen.EndDate})
	}
	assert.Equal(t, "Huế", chatRoom(t, app, trip.ID).Name)
}

// Closing the editor sends nothing, so a refused write is the only server side of it.
func TestUC_03_0001_Exception_NothingSentOrNotAllowed(t *testing.T) {
	app := newGroupApp(t)
	_, _, member, trip := trio(t, app)

	expect(t, edit(t, app, member, trip.ID, map[string]any{"name": "x"}), http.StatusForbidden, "FORBIDDEN")

	assert.Equal(t, "Đà Lạt", openTrip(t, app, member, trip.ID).Name)
}

func TestUC_03_0001_Exception_BlankName(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)

	reply := expect(t, edit(t, app, leader, trip.ID, map[string]any{"name": " "}), http.StatusUnprocessableEntity, "INVALID_INPUT")

	assert.Equal(t, "REQUIRED", reply.Errors["name"])
}

func TestUC_03_0001_Exception_SaveFails(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)
	failWrites(t, app, "trips", "UPDATE")

	expect(t, edit(t, app, leader, trip.ID, map[string]any{"name": "x"}), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.Equal(t, "Đà Lạt", openTrip(t, app, leader, trip.ID).Name)
}

func TestUC_03_0001_Exception_SomeoneElseSavedFirst(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, _, trip := trio(t, app)
	stale := openTrip(t, app, deputy, trip.ID).Revision
	expect(t, edit(t, app, leader, trip.ID, map[string]any{"name": "Huế", "revision": stale}), http.StatusOK, "")

	expect(t, edit(t, app, deputy, trip.ID, map[string]any{"name": "Hội An", "revision": stale}), http.StatusConflict, "TRIP_EDIT_CONFLICT")

	assert.Equal(t, "Huế", openTrip(t, app, deputy, trip.ID).Name)
}
