package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func handOver(t *testing.T, app *testApp, actor friendTestUser, tripID string, who friendTestUser) groupReply {
	t.Helper()
	return call(t, app, actor, http.MethodPost, "/trips/"+tripID+"/leader", map[string]any{"user_id": who.id})
}

func TestUC_03_0005_Basic_PromoteAndDemote(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)

	expect(t, setRole(t, app, leader, trip.ID, member, "deputy"), http.StatusOK, "")
	assert.Equal(t, "deputy", openTrip(t, app, member, trip.ID).Role)
	expect(t, setRole(t, app, leader, trip.ID, member, "member"), http.StatusOK, "")

	assert.Equal(t, "member", openTrip(t, app, member, trip.ID).Role)
	assert.Equal(t, int64(2), notificationCountOfType(t, app, member.id, "group.role_changed"))
	expect(t, setRole(t, app, deputy, trip.ID, member, "deputy"), http.StatusForbidden, "FORBIDDEN")
	expect(t, setRole(t, app, leader, trip.ID, member, "leader"), http.StatusUnprocessableEntity, "INVALID_INPUT")
}

// 1.1: the two people swap, whatever role the chosen one had.
func TestUC_03_0005_Alternative_HandOverLeadership(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)

	expect(t, handOver(t, app, leader, trip.ID, member), http.StatusOK, "")

	assert.Equal(t, "leader", openTrip(t, app, member, trip.ID).Role)
	assert.Equal(t, "member", openTrip(t, app, leader, trip.ID).Role)

	expect(t, handOver(t, app, member, trip.ID, deputy), http.StatusOK, "")

	assert.Equal(t, "leader", openTrip(t, app, deputy, trip.ID).Role)
	assert.Equal(t, "deputy", openTrip(t, app, member, trip.ID).Role)
	assert.Equal(t, int64(1), countRows(t, app, "SELECT count(*) FROM group_members WHERE group_id = ? AND role = 'leader' AND left_at IS NULL", trip.GroupID))
}

func TestUC_03_0005_Alternative_DeputyHandsOverOwnRole(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)
	expect(t, handOverDeputy(t, app, leader, trip.ID, member), http.StatusForbidden, "FORBIDDEN")
	expect(t, handOverDeputy(t, app, member, trip.ID, deputy), http.StatusForbidden, "FORBIDDEN")
	reply := expect(t, handOverDeputy(t, app, deputy, trip.ID, leader), http.StatusUnprocessableEntity, "INVALID_INPUT")
	assert.Equal(t, "NOT_ALLOWED", reply.Errors["user_id"])

	expect(t, handOverDeputy(t, app, deputy, trip.ID, member), http.StatusOK, "")

	assert.Equal(t, "deputy", openTrip(t, app, member, trip.ID).Role)
	assert.Equal(t, "member", openTrip(t, app, deputy, trip.ID).Role)
	assert.Equal(t, int64(1), notificationCountOfType(t, app, member.id, "group.role_changed"))
}

func TestUC_03_0005_Extra_OnlyTheLeaderHandsOverAfterTheEnd(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)
	endTrip(t, app, leader, trip.ID)

	expect(t, handOverDeputy(t, app, deputy, trip.ID, member), http.StatusConflict, "TRIP_ENDED")

	assert.Equal(t, "deputy", openTrip(t, app, deputy, trip.ID).Role)
	expect(t, handOver(t, app, leader, trip.ID, member), http.StatusOK, "")
}

func TestUC_03_0005_Exception_CancelKeepsRoles(t *testing.T) {
	app := newGroupApp(t)
	_, _, member, trip := trio(t, app)

	assert.Equal(t, "member", openTrip(t, app, member, trip.ID).Role)
}

func TestUC_03_0005_Exception_TargetJustLeft(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)
	expect(t, leave(t, app, member, trip.ID), http.StatusOK, "")

	expect(t, setRole(t, app, leader, trip.ID, member, "deputy"), http.StatusNotFound, "MEMBER_NOT_FOUND")
	expect(t, handOver(t, app, leader, trip.ID, member), http.StatusNotFound, "MEMBER_NOT_FOUND")
}

func handOverDeputy(t *testing.T, app *testApp, actor friendTestUser, tripID string, who friendTestUser) groupReply {
	t.Helper()
	return call(t, app, actor, http.MethodPost, "/trips/"+tripID+"/deputy", map[string]any{"user_id": who.id})
}
