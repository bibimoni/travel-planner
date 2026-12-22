package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func removeMember(t *testing.T, app *testApp, actor friendTestUser, tripID string, who friendTestUser) groupReply {
	t.Helper()
	return call(t, app, actor, http.MethodDelete, "/trips/"+tripID+"/members/"+who.id, nil)
}

func TestUC_03_0004_Basic_DeputyRemovesAMember(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)

	expect(t, removeMember(t, app, deputy, trip.ID, member), http.StatusOK, "")

	assert.Len(t, listMembers(t, app, leader, trip.ID), 2)
	assert.NotContains(t, chatRoom(t, app, trip.ID).Members, member.id)
	assert.Equal(t, int64(1), notificationCountOfType(t, app, member.id, "group.member_removed"))
	expect(t, removeMember(t, app, leader, trip.ID, member), http.StatusNotFound, "MEMBER_NOT_FOUND")
}

func TestUC_03_0004_Alternative_LeaderRemovesADeputy(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, _, trip := trio(t, app)

	expect(t, removeMember(t, app, leader, trip.ID, deputy), http.StatusOK, "")
}

// 4.1: the stint is closed, and planning inputs read active members only.
func TestUC_03_0004_Alternative_RemovedMembersStintIsClosed(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)

	expect(t, removeMember(t, app, leader, trip.ID, member), http.StatusOK, "")

	assert.Equal(t, int64(1), countRows(t, app, "SELECT count(*) FROM group_members WHERE user_id = ? AND left_at IS NOT NULL", member.id))
}

func TestUC_03_0004_Exception_DeputyCannotRemoveAPeer(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)
	expect(t, setRole(t, app, leader, trip.ID, member, "deputy"), http.StatusOK, "")

	expect(t, removeMember(t, app, deputy, trip.ID, leader), http.StatusForbidden, "CANNOT_REMOVE_PEER")
	expect(t, removeMember(t, app, deputy, trip.ID, member), http.StatusForbidden, "CANNOT_REMOVE_PEER")
}

func TestUC_03_0004_Exception_CancelKeepsTheList(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)

	assert.Len(t, listMembers(t, app, leader, trip.ID), 3)
}

func TestUC_03_0004_Exception_SaveFails(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)
	failWrites(t, app, "group_members", "UPDATE")

	expect(t, removeMember(t, app, leader, trip.ID, member), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.Len(t, listMembers(t, app, leader, trip.ID), 3)
}
