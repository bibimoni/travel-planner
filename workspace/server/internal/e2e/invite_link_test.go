package e2e

import (
	"net/http"
	"testing"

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
