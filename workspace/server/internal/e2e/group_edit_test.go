package e2e

import (
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestUC_03_0001_Extra_ListDestinationsAndEditDestination(t *testing.T) {
	app, _, _ := newPlanApp(t)
	leader, deputy, member, trip := trio(t, app)

	type hotelChoice struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	type destinationChoice struct {
		ID           string        `json:"id"`
		Name         string        `json:"name"`
		Province     string        `json:"province"`
		HotelPlaceID string        `json:"hotel_place_id"`
		Hotels       []hotelChoice `json:"hotels"`
	}
	listed := read[[]destinationChoice](t, expect(t, call(t, app, leader, http.MethodGet, "/destinations", nil), http.StatusOK, ""))
	require.Len(t, listed, 3)
	names := map[string]destinationChoice{}
	for _, choice := range listed {
		names[choice.Name] = choice
		assert.Greater(t, len(choice.Hotels), 1, "%s has hotels to choose from", choice.Name)
		assert.True(t, slices.ContainsFunc(choice.Hotels, func(hotel hotelChoice) bool { return hotel.ID == choice.HotelPlaceID }),
			"the usual hotel of %s is one of them", choice.Name)
	}
	require.Contains(t, names, "Đà Nẵng")
	daNang := names["Đà Nẵng"]

	expect(t, call(t, app, friendTestUser{}, http.MethodGet, "/destinations", nil), http.StatusUnauthorized, "UNAUTHENTICATED")
	expect(t, edit(t, app, member, trip.ID, map[string]any{"destination_id": daNang.ID}), http.StatusForbidden, "FORBIDDEN")
	updated := openTrip(t, app, deputy, trip.ID)
	expect(t, edit(t, app, deputy, trip.ID, map[string]any{"destination_id": daNang.ID, "revision": updated.Revision}), http.StatusOK, "")
	assert.Equal(t, daNang.ID, openTrip(t, app, leader, trip.ID).DestinationID)

	bad := expect(t, edit(t, app, leader, trip.ID, map[string]any{"destination_id": "11111111-1111-1111-1111-111111111111"}),
		http.StatusUnprocessableEntity, "INVALID_INPUT")
	assert.Equal(t, "INVALID", bad.Errors["destination_id"])
}

func TestUC_03_0001_Extra_ChangingDestinationKeepsPlansAndLocksAfterFinalize(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "edit-destination-lock", "Hà")
	worker.answerFeasible()
	plan := keptPlan(t, app, leader, "Phố cổ", 10).Data
	daNang := destinationID(t, app, "Đà Nẵng")
	before := openTrip(t, app, leader.asFriend(), leader.tripID)
	expect(t, edit(t, app, leader.asFriend(), leader.tripID,
		map[string]any{"destination_id": daNang, "revision": before.Revision}), http.StatusOK, "")
	after := openTrip(t, app, leader.asFriend(), leader.tripID)
	assert.Equal(t, daNang, after.DestinationID)
	assert.Equal(t, before.StartDate, after.StartDate, "changing destination does not move dates")
	assert.Equal(t, before.EndDate, after.EndDate)
	listed := authorizedJSON(t, app, leader.token, http.MethodGet, "/api/v1/trips/"+leader.tripID+"/plans", nil)
	assert.Equal(t, http.StatusOK, listed.Code, listed.Body.String())
	assert.Contains(t, listed.Body.String(), plan.ID, "existing plans stay when the destination changes")

	expect(t, finalize(t, app, leader, plan.ID), http.StatusOK, "")
	locked := openTrip(t, app, leader.asFriend(), leader.tripID)
	expect(t, edit(t, app, leader.asFriend(), leader.tripID,
		map[string]any{"destination_id": destinationID(t, app, "Hà Nội"), "revision": locked.Revision}),
		http.StatusConflict, "TRIP_DATES_LOCKED")
	assert.Equal(t, daNang, openTrip(t, app, leader.asFriend(), leader.tripID).DestinationID)
}
