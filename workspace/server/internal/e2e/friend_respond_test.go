package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_02_0005_Basic_Accept(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "accept.sender", "Accept Sender")
	recipient := seedFriendUser(t, app, "accept.recipient", "Accept Recipient")
	avatar := "/storage/avatars/sender.jpg"
	require.NoError(t, app.DB.Exec("UPDATE travelers SET avatar_url = ? WHERE user_id = ?", avatar, sender.id).Error)
	sendFriendRequest(t, app, sender, recipient)

	received := getFriendRequests(t, app, recipient)
	require.Len(t, received.Data.Received, 1)
	assert.Equal(t, sender.displayName, received.Data.Received[0].User.DisplayName)
	require.NotNil(t, received.Data.Received[0].User.AvatarURL)
	assert.Equal(t, avatar, *received.Data.Received[0].User.AvatarURL)
	accepted := authorizedJSON(t, app, recipient.token, http.MethodPost, "/api/v1/friends/requests/"+sender.id+"/accept", nil)
	require.Equal(t, http.StatusOK, accepted.Code, accepted.Body.String())

	var acceptedAt *time.Time
	var status string
	require.NoError(t, app.DB.Raw(`SELECT status::text, accepted_at FROM friendships
		WHERE requester_id = ? AND addressee_id = ?`, sender.id, recipient.id).Row().Scan(&status, &acceptedAt))
	assert.Equal(t, "accepted", status)
	require.NotNil(t, acceptedAt)
	assert.False(t, acceptedAt.IsZero())
	assert.Empty(t, getFriendRequests(t, app, recipient).Data.Received)
	require.Len(t, getFriends(t, app, sender).Data, 1)
	require.Len(t, getFriends(t, app, recipient).Data, 1)
	assert.Equal(t, int64(1), notificationCountOfType(t, app, sender.id, "friend_request.accepted"))
}

func TestUC_02_0005_Extra_NotificationFailureKeepsCommittedAcceptance(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "accept.notify.sender", "Accept Notify Sender")
	recipient := seedFriendUser(t, app, "accept.notify.recipient", "Accept Notify Recipient")
	sendFriendRequest(t, app, sender, recipient)
	failNotificationInserts(t, app)

	accepted := authorizedJSON(t, app, recipient.token, http.MethodPost, "/api/v1/friends/requests/"+sender.id+"/accept", nil)
	require.Equal(t, http.StatusOK, accepted.Code, accepted.Body.String())
	var status string
	require.NoError(t, app.DB.Raw(`SELECT status::text FROM friendships
		WHERE requester_id = ? AND addressee_id = ?`, sender.id, recipient.id).Scan(&status).Error)
	assert.Equal(t, "accepted", status)
}

func TestUC_02_0005_Alternative_DeclineThenSendAgain(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "decline.sender", "Decline Sender")
	recipient := seedFriendUser(t, app, "decline.recipient", "Decline Recipient")
	sendFriendRequest(t, app, sender, recipient)
	before := totalNotifications(t, app, sender.id)

	declined := authorizedJSON(t, app, recipient.token, http.MethodPost, "/api/v1/friends/requests/"+sender.id+"/decline", nil)
	require.Equal(t, http.StatusOK, declined.Code, declined.Body.String())
	assert.Empty(t, getFriendRequests(t, app, sender).Data.Sent)
	assert.Empty(t, getFriendRequests(t, app, recipient).Data.Received)
	assert.Equal(t, before, totalNotifications(t, app, sender.id), "declining notifies nobody")
	assert.Zero(t, notificationCountOfType(t, app, sender.id, "friend_request.accepted"))

	resent := authorizedJSON(t, app, sender.token, http.MethodPost, "/api/v1/friends/requests", map[string]any{"user_id": recipient.id})
	require.Equal(t, http.StatusCreated, resent.Code, resent.Body.String())
	require.Len(t, getFriendRequests(t, app, recipient).Data.Received, 1)
}

func TestUC_02_0005_Exception_RevokedRequest(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "gone.sender", "Gone Sender")
	recipient := seedFriendUser(t, app, "gone.recipient", "Gone Recipient")
	sendFriendRequest(t, app, sender, recipient)
	revoked := authorizedJSON(t, app, sender.token, http.MethodDelete, "/api/v1/friends/requests/"+recipient.id, nil)
	require.Equal(t, http.StatusOK, revoked.Code, revoked.Body.String())

	for _, action := range []string{"accept", "decline"} {
		recorder := authorizedJSON(t, app, recipient.token, http.MethodPost, "/api/v1/friends/requests/"+sender.id+"/"+action, nil)
		assert.Equal(t, http.StatusNotFound, recorder.Code, recorder.Body.String())
		assert.Equal(t, "FRIEND_REQUEST_NOT_FOUND", decodeAuthResponse(t, recorder).Code)
	}
	assert.Empty(t, getFriendRequests(t, app, recipient).Data.Received)
	assert.Zero(t, notificationCountOfType(t, app, sender.id, "friend_request.accepted"))
}

func TestUC_02_0005_Exception_OnlyCorrectParticipantsCanMutate(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	sender := seedFriendUser(t, app, "auth.sender", "Authorization Sender")
	recipient := seedFriendUser(t, app, "auth.recipient", "Authorization Recipient")
	outsider := seedFriendUser(t, app, "auth.outsider", "Authorization Outsider")
	sendFriendRequest(t, app, sender, recipient)

	cases := []struct {
		name   string
		actor  friendTestUser
		method string
		path   string
	}{
		{name: "sender cannot accept", actor: sender, method: http.MethodPost, path: "/api/v1/friends/requests/" + recipient.id + "/accept"},
		{name: "sender cannot decline as recipient", actor: sender, method: http.MethodPost, path: "/api/v1/friends/requests/" + recipient.id + "/decline"},
		{name: "recipient cannot revoke as sender", actor: recipient, method: http.MethodDelete, path: "/api/v1/friends/requests/" + sender.id},
		{name: "outsider cannot accept", actor: outsider, method: http.MethodPost, path: "/api/v1/friends/requests/" + sender.id + "/accept"},
		{name: "outsider cannot decline", actor: outsider, method: http.MethodPost, path: "/api/v1/friends/requests/" + sender.id + "/decline"},
		{name: "outsider cannot revoke", actor: outsider, method: http.MethodDelete, path: "/api/v1/friends/requests/" + recipient.id},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := authorizedJSON(t, app, tc.actor.token, tc.method, tc.path, nil)
			assert.Equal(t, http.StatusNotFound, recorder.Code, recorder.Body.String())
			assert.Equal(t, "FRIEND_REQUEST_NOT_FOUND", decodeAuthResponse(t, recorder).Code)
		})
	}
	require.Len(t, getFriendRequests(t, app, recipient).Data.Received, 1)
	require.Len(t, getFriendRequests(t, app, sender).Data.Sent, 1)
}
