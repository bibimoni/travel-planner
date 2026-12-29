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

func TestUC_03_0001_Basic_EditTheDays(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)

	expect(t, edit(t, app, deputy, trip.ID, map[string]any{"start_date": "2027-03-01", "end_date": "2027-03-04"}), http.StatusOK, "")
	expect(t, edit(t, app, leader, trip.ID, map[string]any{"name": "Huế"}), http.StatusOK, "")

	seen := openTrip(t, app, member, trip.ID)
	assert.Equal(t, "2027-03-01", seen.StartDate, "an edit that sends no days keeps them")
	assert.Equal(t, "2027-03-04", seen.EndDate)

	expect(t, edit(t, app, leader, trip.ID, map[string]any{"start_date": "", "end_date": ""}), http.StatusOK, "")

	assert.Empty(t, openTrip(t, app, member, trip.ID).StartDate)
}

func TestUC_03_0001_Exception_BadDays(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)

	one := expect(t, edit(t, app, leader, trip.ID, map[string]any{"start_date": "2027-03-04"}), http.StatusUnprocessableEntity, "INVALID_INPUT")
	assert.Equal(t, "REQUIRED", one.Errors["end_date"])
	reversed := expect(t, edit(t, app, leader, trip.ID, map[string]any{"start_date": "2027-03-04", "end_date": "2027-03-01"}),
		http.StatusUnprocessableEntity, "INVALID_INPUT")
	assert.Equal(t, "INVALID", reversed.Errors["end_date"])

	assert.Empty(t, openTrip(t, app, leader, trip.ID).StartDate)
}

func TestUC_03_0001_Extra_NewDaysAlsoMakeAnOldFormStale(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, _, trip := trio(t, app)
	stale := openTrip(t, app, deputy, trip.ID).Revision
	expect(t, edit(t, app, leader, trip.ID, map[string]any{"start_date": "2027-03-01", "end_date": "2027-03-04"}), http.StatusOK, "")

	expect(t, edit(t, app, deputy, trip.ID, map[string]any{"name": "x", "revision": stale}), http.StatusConflict, "TRIP_EDIT_CONFLICT")
}

// The pre-condition only excludes an archived trip.
func TestUC_03_0001_Extra_EndedTripIsEditableUntilArchived(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)
	endTrip(t, app, leader, trip.ID)
	expect(t, edit(t, app, leader, trip.ID, map[string]any{"name": "Đà Lạt 2027"}), http.StatusOK, "")

	expect(t, archive(t, app, leader, trip.ID), http.StatusOK, "")

	expect(t, edit(t, app, leader, trip.ID, map[string]any{"name": "x"}), http.StatusConflict, "TRIP_ARCHIVED")
	assert.Equal(t, "Đà Lạt 2027", openTrip(t, app, leader, trip.ID).Name)
}

// UC-08-0004: a đề xuất điều chỉnh is the only way a chốt lịch trình changes, days included.
func TestUC_03_0001_Extra_TheDaysOfAChotPlanStay(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "edit-after-chot", "Hà")
	worker.answerFeasible()
	finalizedPlan(t, app, leader, 10)
	who := leader.asFriend()

	expect(t, edit(t, app, who, leader.tripID, map[string]any{"start_date": "2030-01-01", "end_date": "2030-01-02"}),
		http.StatusConflict, "TRIP_DATES_LOCKED")
	expect(t, edit(t, app, who, leader.tripID, map[string]any{"start_date": "", "end_date": ""}),
		http.StatusConflict, "TRIP_DATES_LOCKED")
	// A form that sends the stored days back with a new name still saves.
	expect(t, edit(t, app, who, leader.tripID, map[string]any{"name": "Hà Nội", "start_date": tripDate(10), "end_date": tripDate(11)}),
		http.StatusOK, "")

	trip := openTrip(t, app, who, leader.tripID)
	assert.Equal(t, []string{"Hà Nội", tripDate(10), tripDate(11)}, []string{trip.Name, trip.StartDate, trip.EndDate})
}
