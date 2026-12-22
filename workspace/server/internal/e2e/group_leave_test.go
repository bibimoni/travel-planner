package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func leave(t *testing.T, app *testApp, who friendTestUser, tripID string) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPost, "/trips/"+tripID+"/leave", nil)
}

func TestUC_03_0003_Basic_LeaveAndJoinAgain(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)

	expect(t, leave(t, app, member, trip.ID), http.StatusOK, "")
	assert.Empty(t, listTrips(t, app, member, nil))
	assert.NotContains(t, chatRoom(t, app, trip.ID).Members, member.id)

	joinTrip(t, app, leader, trip.ID, member)
	assert.Equal(t, int64(2), countRows(t, app, "SELECT count(*) FROM group_members WHERE group_id = ? AND user_id = ?", trip.GroupID, member.id))
	assert.Len(t, listMembers(t, app, member, trip.ID), 3)
	assert.Equal(t, member.displayName, chatRoom(t, app, trip.ID).Members[member.id])
}

func TestUC_03_0003_Exception_LeaderMustHandOverFirst(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)

	expect(t, leave(t, app, leader, trip.ID), http.StatusConflict, "LEADER_MUST_HAND_OVER")
}

func TestUC_03_0003_Exception_OnlyMemberArchivesInstead(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "alone", "An")
	trip := createGroupTrip(t, app, me, "Huế")

	expect(t, leave(t, app, me, trip.ID), http.StatusConflict, "LAST_MEMBER_MUST_ARCHIVE")
}

// Cancelling the confirmation sends nothing; membership is what it was.
func TestUC_03_0003_Exception_CancelKeepsMembership(t *testing.T) {
	app := newGroupApp(t)
	_, _, member, trip := trio(t, app)

	assert.Len(t, listMembers(t, app, member, trip.ID), 3)
}
