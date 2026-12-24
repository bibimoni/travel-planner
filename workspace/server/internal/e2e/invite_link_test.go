package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createLink(t *testing.T, app *testApp, who friendTestUser, tripID string) groupInvite {
	t.Helper()
	return read[groupInvite](t, expect(t, call(t, app, who, http.MethodPost, "/trips/"+tripID+"/invite-link", nil), http.StatusCreated, ""))
}

func openInvitations(t *testing.T, app *testApp, who friendTestUser, tripID string) []groupInvite {
	t.Helper()
	return read[[]groupInvite](t, expect(t, call(t, app, who, http.MethodGet, "/trips/"+tripID+"/invitations", nil), http.StatusOK, ""))
}

func joinByLink(t *testing.T, app *testApp, who friendTestUser, token string) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPost, "/invitations/by-token/"+token+"/accept", nil)
}

func TestUC_04_0002_Basic_ShareTheLink(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, _, trip := trio(t, app)

	link := createLink(t, app, deputy, trip.ID)

	assert.NotEmpty(t, link.Token)
	open := openInvitations(t, app, leader, trip.ID)
	require.Len(t, open, 1)
	assert.Equal(t, link.Token, open[0].Token)
}

func changeExpiry(t *testing.T, app *testApp, who friendTestUser, tripID string, expiresAt time.Time) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPatch, "/trips/"+tripID+"/invite-link", map[string]any{"expires_at": expiresAt})
}

// 1.2: the same link, and so the same QR code, gets the new deadline.
func TestUC_04_0002_Alternative_ChangeTheExpiry(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)
	chosen := time.Now().Add(48 * time.Hour).Truncate(time.Second)
	expect(t, changeExpiry(t, app, deputy, trip.ID, chosen), http.StatusNotFound, "INVITE_NOT_FOUND")
	link := createLink(t, app, leader, trip.ID)
	expect(t, changeExpiry(t, app, member, trip.ID, chosen), http.StatusForbidden, "FORBIDDEN")

	moved := read[groupInvite](t, expect(t, changeExpiry(t, app, deputy, trip.ID, chosen), http.StatusOK, ""))

	assert.Equal(t, link.Token, moved.Token)
	assert.WithinDuration(t, chosen, moved.ExpiresAt, time.Second)
	open := openInvitations(t, app, leader, trip.ID)
	require.Len(t, open, 1)
	assert.WithinDuration(t, chosen, open[0].ExpiresAt, time.Second)
}

func TestUC_04_0002_Exception_PassedExpiryKeepsTheOldOne(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	link := createLink(t, app, leader, trip.ID)

	reply := expect(t, changeExpiry(t, app, leader, trip.ID, time.Now().Add(-time.Hour)), http.StatusUnprocessableEntity, "INVALID_INPUT")

	assert.Equal(t, "INVALID", reply.Errors["expires_at"])
	open := openInvitations(t, app, leader, trip.ID)
	require.Len(t, open, 1)
	assert.WithinDuration(t, link.ExpiresAt, open[0].ExpiresAt, time.Second)
}

func TestUC_04_0002_Alternative_ExpiredOrRevokedLinkIsReplaced(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	old := createLink(t, app, leader, trip.ID)
	require.NoError(t, app.DB.Exec("UPDATE invitations SET expires_at = now() - interval '1 minute' WHERE invite_id = ?", old.ID).Error)
	assert.Empty(t, openInvitations(t, app, leader, trip.ID))

	assert.NotEqual(t, old.Token, createLink(t, app, leader, trip.ID).Token)
}

func TestUC_04_0002_Alternative_NewLinkRevokesTheOld(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	guest := seedFriendUser(t, app, "guest", "Dũng")
	old := createLink(t, app, leader, trip.ID)

	fresh := createLink(t, app, leader, trip.ID)

	assert.Len(t, openInvitations(t, app, leader, trip.ID), 1)
	expect(t, joinByLink(t, app, guest, old.Token), http.StatusGone, "INVITE_REVOKED")
	expect(t, joinByLink(t, app, guest, fresh.Token), http.StatusOK, "")
}

func TestUC_04_0002_Exception_CreationFails(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	old := createLink(t, app, leader, trip.ID)
	failWrites(t, app, "invitations", "INSERT")

	expect(t, call(t, app, leader, http.MethodPost, "/trips/"+trip.ID+"/invite-link", nil), http.StatusInternalServerError, "INTERNAL_ERROR")

	open := openInvitations(t, app, leader, trip.ID)
	require.Len(t, open, 1)
	assert.Equal(t, old.Token, open[0].Token)
}
