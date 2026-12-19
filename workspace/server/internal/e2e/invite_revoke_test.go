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
