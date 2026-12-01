package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_02_0007_Basic_ListFriendsAndRequests(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "list.caller", "List Caller")
	friend := seedFriendUser(t, app, "list.friend", "List Friend")
	outgoing := seedFriendUser(t, app, "list.outgoing", "List Outgoing")
	incoming := seedFriendUser(t, app, "list.incoming", "List Incoming")
	makeFriends(t, app, caller, friend)
	sendFriendRequest(t, app, caller, outgoing)
	sendFriendRequest(t, app, incoming, caller)

	friendsResponse := authorizedJSON(t, app, caller.token, http.MethodGet, "/api/v1/friends", nil)
	require.Equal(t, http.StatusOK, friendsResponse.Code, friendsResponse.Body.String())
	friends := decodeFriendList(t, friendsResponse)
	require.Len(t, friends.Data, 1)
	assert.Equal(t, friend.id, friends.Data[0].User.ID)
	assert.Equal(t, friend.displayName, friends.Data[0].User.DisplayName)
	assert.False(t, friends.Data[0].Since.IsZero())
	assert.NotContains(t, friendsResponse.Body.String(), friend.email)
	assert.NotContains(t, friendsResponse.Body.String(), "password")

	requests := getFriendRequests(t, app, caller)
	require.Len(t, requests.Data.Sent, 1)
	require.Len(t, requests.Data.Received, 1)
	assert.Equal(t, outgoing.id, requests.Data.Sent[0].User.ID)
	assert.Equal(t, incoming.id, requests.Data.Received[0].User.ID)
	assert.False(t, requests.Data.Sent[0].RequestedAt.IsZero())
	assert.False(t, requests.Data.Received[0].RequestedAt.IsZero())
}

func TestUC_02_0007_Alternative_UnfriendFromList(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "list.remove.caller", "List Remove Caller")
	friend := seedFriendUser(t, app, "list.remove.friend", "List Remove Friend")
	makeFriends(t, app, caller, friend)
	require.Len(t, getFriends(t, app, caller).Data, 1)

	removed := authorizedJSON(t, app, caller.token, http.MethodDelete, "/api/v1/friends/"+friend.id, nil)
	require.Equal(t, http.StatusOK, removed.Code, removed.Body.String())
	assert.Empty(t, getFriends(t, app, caller).Data)
}

func TestUC_02_0007_Alternative_RespondFromRequests(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "list.respond.caller", "List Respond Caller")
	sender := seedFriendUser(t, app, "list.respond.sender", "List Respond Sender")
	sendFriendRequest(t, app, sender, caller)
	requests := getFriendRequests(t, app, caller)
	require.Len(t, requests.Data.Received, 1)

	accepted := authorizedJSON(t, app, caller.token, http.MethodPost, "/api/v1/friends/requests/"+requests.Data.Received[0].User.ID+"/accept", nil)
	require.Equal(t, http.StatusOK, accepted.Code, accepted.Body.String())
	assert.Empty(t, getFriendRequests(t, app, caller).Data.Received)
	require.Len(t, getFriends(t, app, caller).Data, 1)
}

func TestUC_02_0007_Alternative_RevokeFromRequests(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "list.revoke.caller", "List Revoke Caller")
	recipient := seedFriendUser(t, app, "list.revoke.recipient", "List Revoke Recipient")
	sendFriendRequest(t, app, caller, recipient)
	requests := getFriendRequests(t, app, caller)
	require.Len(t, requests.Data.Sent, 1)

	revoked := authorizedJSON(t, app, caller.token, http.MethodDelete, "/api/v1/friends/requests/"+requests.Data.Sent[0].User.ID, nil)
	require.Equal(t, http.StatusOK, revoked.Code, revoked.Body.String())
	assert.Empty(t, getFriendRequests(t, app, caller).Data.Sent)
}

func TestUC_02_0007_Exception_EmptyAndPrivateLists(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "empty.list.caller", "Empty List Caller")
	otherA := seedFriendUser(t, app, "empty.list.other.a", "Other A")
	otherB := seedFriendUser(t, app, "empty.list.other.b", "Other B")
	makeFriends(t, app, otherA, otherB)

	friends := authorizedJSON(t, app, caller.token, http.MethodGet, "/api/v1/friends", nil)
	require.Equal(t, http.StatusOK, friends.Code, friends.Body.String())
	assert.JSONEq(t, `{"success":true,"data":[]}`, friends.Body.String())
	requests := authorizedJSON(t, app, caller.token, http.MethodGet, "/api/v1/friends/requests", nil)
	require.Equal(t, http.StatusOK, requests.Code, requests.Body.String())
	assert.JSONEq(t, `{"success":true,"data":{"sent":[],"received":[]}}`, requests.Body.String())
}
