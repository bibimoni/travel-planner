package e2e

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_02_0006_Basic_UnfriendPreservesSharedTrips(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "unfriend.sender", "Unfriend Sender")
	recipient := seedFriendUser(t, app, "unfriend.recipient", "Unfriend Recipient")
	makeFriends(t, app, sender, recipient)
	groupID, tripID := seedSharedTrip(t, app, sender, recipient)
	inviteID := uuid.NewString()
	require.NoError(t, app.DB.Exec(`INSERT INTO invitations (invite_id, group_id, sender_id, type, token, status)
		VALUES (?, ?, ?, 'direct', ?, 'active')`, inviteID, groupID, sender.id, "friend-unfriend-preserved").Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO invitation_recipients (invite_id, user_id, response_status, channel)
		VALUES (?, ?, 'pending', 'in_app')`, inviteID, recipient.id).Error)
	before := totalNotifications(t, app, sender.id)

	unfriended := authorizedJSON(t, app, recipient.token, http.MethodDelete, "/api/v1/friends/"+sender.id, nil)
	require.Equal(t, http.StatusOK, unfriended.Code, unfriended.Body.String())
	assert.Empty(t, getFriends(t, app, sender).Data)
	assert.Empty(t, getFriends(t, app, recipient).Data)
	assert.Equal(t, before, totalNotifications(t, app, sender.id), "unfriending notifies nobody")
	assertSharedTripPreserved(t, app, groupID, tripID, inviteID)

	makeFriends(t, app, sender, recipient)
	before = totalNotifications(t, app, recipient.id)
	unfriended = authorizedJSON(t, app, sender.token, http.MethodDelete, "/api/v1/friends/"+recipient.id, nil)
	require.Equal(t, http.StatusOK, unfriended.Code, unfriended.Body.String(), "either participant can end the friendship")
	assert.Empty(t, getFriends(t, app, sender).Data)
	assert.Empty(t, getFriends(t, app, recipient).Data)
	assert.Equal(t, before, totalNotifications(t, app, recipient.id))
	assertSharedTripPreserved(t, app, groupID, tripID, inviteID)
}

func TestUC_02_0006_Exception_CancelLeavesFriendship(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "cancel.unfriend.sender", "Cancel Unfriend Sender")
	recipient := seedFriendUser(t, app, "cancel.unfriend.recipient", "Cancel Unfriend Recipient")
	makeFriends(t, app, sender, recipient)

	// Cancelling confirmation is client-side: no DELETE request is sent.
	friends := getFriends(t, app, sender)
	require.Len(t, friends.Data, 1)
	assert.Equal(t, recipient.id, friends.Data[0].User.ID)
	var status string
	require.NoError(t, app.DB.Raw("SELECT status::text FROM friendships WHERE requester_id = ? AND addressee_id = ?", sender.id, recipient.id).Scan(&status).Error)
	assert.Equal(t, "accepted", status)
}
