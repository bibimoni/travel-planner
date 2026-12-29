package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_05_0003_Basic_ListAndOpen(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)
	endTrip(t, app, leader, trip.ID)

	trips := listTrips(t, app, member, nil)

	require.Len(t, trips, 1)
	assert.Equal(t, "ended", trips[0].Status)
	assert.Equal(t, "member", trips[0].Role)
	assert.Equal(t, 3, trips[0].MemberCount)
	assert.Equal(t, trip.ID, openTrip(t, app, member, trip.ID).ID)
}

func TestUC_05_0003_Alternative_FilterByStateOrKeyword(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "list", "An")
	ended := createGroupTrip(t, app, me, "Huế")
	createGroupTrip(t, app, me, "Đà Lạt")
	endTrip(t, app, me, ended.ID)

	assert.Len(t, listTrips(t, app, me, map[string]any{"state": "planning"}), 1)
	assert.Len(t, listTrips(t, app, me, map[string]any{"state": "ended"}), 1)
	assert.Empty(t, listTrips(t, app, me, map[string]any{"state": "in_progress"}))
	assert.Len(t, listTrips(t, app, me, map[string]any{"q": "đà"}), 1)
	expect(t, call(t, app, me, "QUERY", "/trips", map[string]any{"state": "gone"}), http.StatusUnprocessableEntity, "INVALID_INPUT")
}

// 3.1: creating from the list is UC-05-0001/0002; the new trip shows up in it.
func TestUC_05_0003_Alternative_CreateFromTheList(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "list", "An")
	assert.Empty(t, listTrips(t, app, me, nil))

	createGroupTrip(t, app, me, "Huế")

	assert.Len(t, listTrips(t, app, me, nil), 1)
}

func TestUC_05_0003_Alternative_ArchivedTripIsReadOnly(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)
	endTrip(t, app, leader, trip.ID)
	expect(t, call(t, app, leader, http.MethodPost, "/trips/"+trip.ID+"/archive", nil), http.StatusOK, "")

	assert.True(t, openTrip(t, app, member, trip.ID).Archived)
	expect(t, call(t, app, leader, http.MethodPatch, "/trips/"+trip.ID, map[string]any{"name": "x"}), http.StatusConflict, "TRIP_ARCHIVED")
}

func TestUC_05_0003_Exception_RemovedMemberIsRefused(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)
	expect(t, removeMember(t, app, leader, trip.ID, member), http.StatusOK, "")

	expect(t, call(t, app, member, http.MethodGet, "/trips/"+trip.ID, nil), http.StatusNotFound, "TRIP_NOT_FOUND")
	assert.Empty(t, listTrips(t, app, member, nil))
}

func TestUC_05_0003_Exception_LoadFails(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "list", "An")
	createGroupTrip(t, app, me, "Huế")
	require.NoError(t, app.DB.Exec("ALTER TABLE conversations RENAME TO conversations_gone").Error)

	expect(t, call(t, app, me, "QUERY", "/trips", nil), http.StatusInternalServerError, "INTERNAL_ERROR")
}

func TestUC_05_0003_Extra_EveryNewRouteNeedsSignIn(t *testing.T) {
	app := newGroupApp(t)
	for _, route := range [][2]string{{"QUERY", "/trips"}, {http.MethodPost, "/trips/quick"}, {http.MethodGet, "/me/invitations"},
		{http.MethodPost, "/invitations/x/accept"}, {http.MethodGet, "/invitations/by-token/x"}} {
		expect(t, call(t, app, friendTestUser{}, route[0], route[1], nil), http.StatusUnauthorized, "UNAUTHENTICATED")
	}
}
