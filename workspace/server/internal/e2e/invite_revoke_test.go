package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_04_0004_Basic_Revoke(t *testing.T) {
	app := newGroupApp(t)
	leader, guest, trip, inviteID := pendingInvite(t, app)
	other := seedFriendUser(t, app, "other", "Chi")
	require.Len(t, openInvitations(t, app, leader, trip.ID), 1)
	joinTrip(t, app, leader, trip.ID, other)

	expect(t, answer(t, app, leader, inviteID, "revoke"), http.StatusOK, "")

	assert.Empty(t, openInvitations(t, app, leader, trip.ID))
	assert.Equal(t, int64(1), notificationCountOfType(t, app, guest.id, "trip_invite.revoked"))
	assert.Len(t, listMembers(t, app, leader, trip.ID), 2)
	expect(t, answer(t, app, leader, inviteID, "revoke"), http.StatusGone, "INVITE_REVOKED")
}

// invitationByPerson maps each invitee still waiting to the lời mời the list shows for them.
func invitationByPerson(t *testing.T, app *testApp, who friendTestUser, tripID string) map[string]string {
	t.Helper()
	byPerson := map[string]string{}
	for _, invite := range openInvitations(t, app, who, tripID) {
		for _, recipient := range invite.Recipients {
			byPerson[recipient.UserID] = invite.ID
		}
	}
	return byPerson
}

func TestUC_04_0004_Basic_RevokesOnlyThatPerson(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	kept := seedFriendUser(t, app, "kept", "Bình")
	dropped := seedFriendUser(t, app, "dropped", "Chi")
	expect(t, inviteTo(t, app, leader, trip.ID, kept, dropped), http.StatusCreated, "")
	ids := invitationByPerson(t, app, leader, trip.ID)

	expect(t, answer(t, app, leader, ids[dropped.id], "revoke"), http.StatusOK, "")

	assert.Equal(t, map[string]string{kept.id: ids[kept.id]}, invitationByPerson(t, app, leader, trip.ID))
	assert.Zero(t, notificationCountOfType(t, app, kept.id, "trip_invite.revoked"))
	assert.Equal(t, int64(1), notificationCountOfType(t, app, dropped.id, "trip_invite.revoked"))
	expect(t, answer(t, app, dropped, ids[dropped.id], "accept"), http.StatusGone, "INVITE_REVOKED")
	expect(t, answer(t, app, kept, ids[kept.id], "accept"), http.StatusOK, "")
}

// 5: that person answered while the list was open; the others sent with them stay invited.
func TestUC_04_0004_Exception_ThatPersonJustAnswered(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	quick := seedFriendUser(t, app, "quick", "Bình")
	slow := seedFriendUser(t, app, "slow", "Chi")
	expect(t, inviteTo(t, app, leader, trip.ID, quick, slow), http.StatusCreated, "")
	ids := invitationByPerson(t, app, leader, trip.ID)
	expect(t, answer(t, app, quick, ids[quick.id], "accept"), http.StatusOK, "")

	expect(t, answer(t, app, leader, ids[quick.id], "revoke"), http.StatusConflict, "NO_PENDING_RECIPIENT")

	assert.Equal(t, map[string]string{slow.id: ids[slow.id]}, invitationByPerson(t, app, leader, trip.ID))
}

func TestUC_04_0004_Exception_NobodyPending(t *testing.T) {
	app := newGroupApp(t)
	leader, guest, _, inviteID := pendingInvite(t, app)
	expect(t, answer(t, app, guest, inviteID, "accept"), http.StatusOK, "")

	expect(t, answer(t, app, leader, inviteID, "revoke"), http.StatusConflict, "NO_PENDING_RECIPIENT")
	expect(t, answer(t, app, guest, inviteID, "revoke"), http.StatusForbidden, "FORBIDDEN")
}

func TestUC_04_0004_Exception_AlreadyExpired(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, inviteID := pendingInvite(t, app)
	require.NoError(t, app.DB.Exec("UPDATE invitations SET expires_at = now() - interval '1 minute'").Error)

	expect(t, answer(t, app, leader, inviteID, "revoke"), http.StatusGone, "INVITE_EXPIRED")

	assert.Equal(t, int64(1), countRows(t, app, "SELECT count(*) FROM invitations WHERE status = 'active'"))
}

func TestUC_04_0004_Exception_LinkIsNotRevocable(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	link := createLink(t, app, leader, trip.ID)

	expect(t, answer(t, app, leader, link.ID, "revoke"), http.StatusConflict, "LINK_NOT_REVOCABLE")

	assert.Len(t, openInvitations(t, app, leader, trip.ID), 1)
}
