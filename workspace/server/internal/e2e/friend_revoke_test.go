package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_02_0008_Basic_Revoke(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "revoke.sender", "Revoke Sender")
	recipient := seedFriendUser(t, app, "revoke.recipient", "Revoke Recipient")
	sendFriendRequest(t, app, sender, recipient)
	before := totalNotifications(t, app, recipient.id)

	revoked := authorizedJSON(t, app, sender.token, http.MethodDelete, "/api/v1/friends/requests/"+recipient.id, nil)
	require.Equal(t, http.StatusOK, revoked.Code, revoked.Body.String())
	assert.Empty(t, getFriendRequests(t, app, sender).Data.Sent)
	assert.Empty(t, getFriendRequests(t, app, recipient).Data.Received)
	assert.Equal(t, before, totalNotifications(t, app, recipient.id), "revoking sends no new notification")
	stale := authorizedJSON(t, app, recipient.token, http.MethodPost, "/api/v1/friends/requests/"+sender.id+"/accept", nil)
	assert.Equal(t, http.StatusNotFound, stale.Code)
	assert.Equal(t, "FRIEND_REQUEST_NOT_FOUND", decodeAuthResponse(t, stale).Code)
}

func TestUC_02_0008_Exception_CancelLeavesRequest(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "cancel.revoke.sender", "Cancel Revoke Sender")
	recipient := seedFriendUser(t, app, "cancel.revoke.recipient", "Cancel Revoke Recipient")
	sendFriendRequest(t, app, sender, recipient)

	// Cancelling confirmation is client-side: no DELETE request is sent.
	require.Len(t, getFriendRequests(t, app, sender).Data.Sent, 1)
	require.Len(t, getFriendRequests(t, app, recipient).Data.Received, 1)
}

func TestUC_02_0008_Exception_AlreadyAccepted(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "revoke.accepted.sender", "Revoke Accepted Sender")
	recipient := seedFriendUser(t, app, "revoke.accepted.recipient", "Revoke Accepted Recipient")
	makeFriends(t, app, sender, recipient)

	revoked := authorizedJSON(t, app, sender.token, http.MethodDelete, "/api/v1/friends/requests/"+recipient.id, nil)
	assert.Equal(t, http.StatusConflict, revoked.Code, revoked.Body.String())
	assert.Equal(t, "ALREADY_FRIENDS", decodeAuthResponse(t, revoked).Code)
	require.Len(t, getFriends(t, app, sender).Data, 1)
}

func TestUC_02_0008_Exception_AlreadyDeclined(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "revoke.declined.sender", "Revoke Declined Sender")
	recipient := seedFriendUser(t, app, "revoke.declined.recipient", "Revoke Declined Recipient")
	sendFriendRequest(t, app, sender, recipient)
	declined := authorizedJSON(t, app, recipient.token, http.MethodPost, "/api/v1/friends/requests/"+sender.id+"/decline", nil)
	require.Equal(t, http.StatusOK, declined.Code, declined.Body.String())
	before := totalNotifications(t, app, recipient.id)

	stale := authorizedJSON(t, app, sender.token, http.MethodDelete, "/api/v1/friends/requests/"+recipient.id, nil)
	assert.Equal(t, http.StatusNotFound, stale.Code, stale.Body.String())
	assert.Equal(t, "FRIEND_REQUEST_NOT_FOUND", decodeAuthResponse(t, stale).Code)
	assert.Empty(t, getFriendRequests(t, app, sender).Data.Sent)
	assert.Empty(t, getFriendRequests(t, app, recipient).Data.Received)
	assert.Equal(t, before, totalNotifications(t, app, recipient.id))
}
