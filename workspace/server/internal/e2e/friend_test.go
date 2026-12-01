package e2e

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type friendBrief struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"display_name"`
	AvatarURL   *string `json:"avatar_url"`
}

type friendSearchResult struct {
	User struct {
		ID          string  `json:"id"`
		DisplayName string  `json:"display_name"`
		AvatarURL   *string `json:"avatar_url"`
	} `json:"user"`
	Relation string `json:"relation"`
}

type friendSearchEnvelope struct {
	Success bool                 `json:"success"`
	Data    []friendSearchResult `json:"data"`
}

type friendEntry struct {
	User  friendBrief `json:"user"`
	Since time.Time   `json:"since"`
}

type friendListEnvelope struct {
	Success bool          `json:"success"`
	Data    []friendEntry `json:"data"`
}

type friendRequestEntry struct {
	User        friendBrief `json:"user"`
	RequestedAt time.Time   `json:"requested_at"`
}

type friendRequestsEnvelope struct {
	Success bool `json:"success"`
	Data    struct {
		Sent     []friendRequestEntry `json:"sent"`
		Received []friendRequestEntry `json:"received"`
	} `json:"data"`
}

type friendTestUser struct {
	id          string
	token       string
	email       string
	username    string
	displayName string
}

func TestUC_02_0004_Basic_SearchRelationshipsAndSend(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "relationship.caller", "Caller Public")
	none := seedFriendUser(t, app, "relationship.none", "No Relationship")
	sent := seedFriendUser(t, app, "relationship.sent", "Outgoing Request")
	received := seedFriendUser(t, app, "relationship.received", "Incoming Request")
	friend := seedFriendUser(t, app, "relationship.friend", "Established Friend")
	avatar := "/storage/avatars/public.jpg"
	require.NoError(t, app.DB.Exec("UPDATE travelers SET avatar_url = ? WHERE user_id = ?", avatar, none.id).Error)
	sendFriendRequest(t, app, caller, sent)
	sendFriendRequest(t, app, received, caller)
	makeFriends(t, app, caller, friend)

	recorder := searchFriends(t, app, caller, "relationship")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	results := decodeFriendSearch(t, recorder)
	require.Len(t, results.Data, 4, "the caller is excluded in the database query")
	byID := make(map[string]friendSearchResult, len(results.Data))
	for _, result := range results.Data {
		byID[result.User.ID] = result
		assert.NotEqual(t, caller.id, result.User.ID)
	}
	assert.Equal(t, "none", byID[none.id].Relation)
	assert.Equal(t, "request_sent", byID[sent.id].Relation)
	assert.Equal(t, "request_received", byID[received.id].Relation)
	assert.Equal(t, "friend", byID[friend.id].Relation)
	assert.Equal(t, "No Relationship", byID[none.id].User.DisplayName)
	require.NotNil(t, byID[none.id].User.AvatarURL)
	assert.Equal(t, avatar, *byID[none.id].User.AvatarURL)

	created := authorizedJSON(t, app, caller.token, http.MethodPost, "/api/v1/friends/requests", map[string]any{"user_id": none.id})
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	var requestedAt time.Time
	var status string
	require.NoError(t, app.DB.Raw(`SELECT requested_at, status::text FROM friendships
		WHERE requester_id = ? AND addressee_id = ?`, caller.id, none.id).Row().Scan(&requestedAt, &status))
	assert.Equal(t, "pending", status)
	assert.False(t, requestedAt.IsZero())

	notifications := authorizedJSON(t, app, none.token, http.MethodGet, "/api/v1/notifications", nil)
	require.Equal(t, http.StatusOK, notifications.Code, notifications.Body.String())
	page := decodeNotificationList(t, notifications)
	require.Len(t, page.Data.Items, 1)
	assert.Equal(t, "friend_request.received", page.Data.Items[0].Type)
	assert.Equal(t, "/friends/requests", page.Data.Items[0].Link)
	assert.Contains(t, page.Data.Items[0].Body, caller.displayName)
	assert.NotContains(t, notifications.Body.String(), caller.email)
	assert.NotContains(t, notifications.Body.String(), "password")
	assert.NotContains(t, notifications.Body.String(), "google")
}

func TestUC_02_0004_Alternative_SendFromSharedTripMembers(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "member.sender", "Shared Trip Sender")
	member := seedFriendUser(t, app, "member.recipient", "Shared Trip Member")
	seedSharedTrip(t, app, caller, member)

	// The member id is already known from the shared-trip member list, so no search request is needed.
	created := authorizedJSON(t, app, caller.token, http.MethodPost, "/api/v1/friends/requests", map[string]any{"user_id": member.id})
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	requests := getFriendRequests(t, app, member)
	require.Len(t, requests.Data.Received, 1)
	assert.Equal(t, caller.id, requests.Data.Received[0].User.ID)
	assert.Equal(t, int64(1), notificationCountOfType(t, app, member.id, "friend_request.received"))
}

func TestUC_02_0004_Alternative_ResponseUsesAccept(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "respond.caller", "Responding Recipient")
	sender := seedFriendUser(t, app, "respond.sender", "Original Sender")
	sendFriendRequest(t, app, sender, caller)

	results := decodeFriendSearch(t, searchFriends(t, app, caller, sender.username))
	require.Len(t, results.Data, 1)
	require.Equal(t, "request_received", results.Data[0].Relation)
	accepted := authorizedJSON(t, app, caller.token, http.MethodPost, "/api/v1/friends/requests/"+sender.id+"/accept", nil)
	require.Equal(t, http.StatusOK, accepted.Code, accepted.Body.String())

	var rows int64
	var status string
	require.NoError(t, app.DB.Raw(`SELECT count(*), min(status::text) FROM friendships
		WHERE (requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)`,
		sender.id, caller.id, caller.id, sender.id).Row().Scan(&rows, &status))
	assert.Equal(t, int64(1), rows, "answering the incoming request does not create a second directed pair")
	assert.Equal(t, "accepted", status)
	assert.Equal(t, int64(1), notificationCountOfType(t, app, sender.id, "friend_request.accepted"))
}

func TestUC_02_0004_Exception_NoResults(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "empty.search", "Empty Search")

	recorder := searchFriends(t, app, caller, "nobody-has-this-name")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.JSONEq(t, `{"success":true,"data":[]}`, recorder.Body.String())
	var friendships int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM friendships").Scan(&friendships).Error)
	assert.Zero(t, friendships)
}

func TestUC_02_0004_Exception_ExistingRelationship(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "conflict.caller", "Conflict Caller")
	friend := seedFriendUser(t, app, "conflict.friend", "Conflict Friend")
	outgoing := seedFriendUser(t, app, "conflict.outgoing", "Conflict Outgoing")
	incoming := seedFriendUser(t, app, "conflict.incoming", "Conflict Incoming")
	makeFriends(t, app, caller, friend)
	sendFriendRequest(t, app, caller, outgoing)
	sendFriendRequest(t, app, incoming, caller)

	for _, tc := range []struct {
		name   string
		target friendTestUser
		code   string
	}{
		{name: "already friends", target: friend, code: "ALREADY_FRIENDS"},
		{name: "same direction pending", target: outgoing, code: "FRIEND_REQUEST_PENDING"},
		{name: "opposite direction pending", target: incoming, code: "FRIEND_REQUEST_PENDING"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := authorizedJSON(t, app, caller.token, http.MethodPost, "/api/v1/friends/requests", map[string]any{"user_id": tc.target.id})
			assert.Equal(t, http.StatusConflict, recorder.Code, recorder.Body.String())
			assert.Equal(t, tc.code, decodeAuthResponse(t, recorder).Code)
			assert.NotContains(t, recorder.Body.String(), "duplicate")
			assert.NotContains(t, recorder.Body.String(), "SQL")
		})
	}
	var friendships int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM friendships").Scan(&friendships).Error)
	assert.Equal(t, int64(3), friendships)
}

func TestUC_02_0004_Exception_InvalidOrSelfTarget(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "invalid.target.caller", "Invalid Target Caller")

	self := authorizedJSON(t, app, caller.token, http.MethodPost, "/api/v1/friends/requests", map[string]any{"user_id": caller.id})
	assert.Equal(t, http.StatusUnprocessableEntity, self.Code, self.Body.String())
	body := decodeAuthResponse(t, self)
	assert.Equal(t, "INVALID_INPUT", body.Code)
	assert.Equal(t, "NOT_ALLOWED", body.Errors["user_id"])

	malformed := authorizedJSON(t, app, caller.token, http.MethodPost, "/api/v1/friends/requests", map[string]any{"user_id": "not-a-uuid"})
	assert.Equal(t, http.StatusUnprocessableEntity, malformed.Code)
	assert.Equal(t, "INVALID_FORMAT", decodeAuthResponse(t, malformed).Errors["user_id"])
	missing := authorizedJSON(t, app, caller.token, http.MethodPost, "/api/v1/friends/requests", map[string]any{"user_id": uuid.NewString()})
	assert.Equal(t, http.StatusNotFound, missing.Code, missing.Body.String())
	assert.Equal(t, "NOT_FOUND", decodeAuthResponse(t, missing).Code)
	blankSearch := searchFriends(t, app, caller, "  ")
	assert.Equal(t, http.StatusUnprocessableEntity, blankSearch.Code)
	assert.Equal(t, "REQUIRED", decodeAuthResponse(t, blankSearch).Errors["q"])

	var friendships int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM friendships").Scan(&friendships).Error)
	assert.Zero(t, friendships)
}

func TestUC_02_0004_SearchEmailPrivacy(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "caller.only", "Private Caller")
	target := seedFriendUser(t, app, "public.target", "Public Display")
	const targetEmail = "private.target@example.com"
	const googleSubject = "private-google-subject"
	require.NoError(t, app.DB.Exec(`UPDATE users SET email = ?, google_sub = ?, phone = '+84 912 000 111'
		WHERE user_id = ?`, targetEmail, googleSubject, target.id).Error)

	exact := searchFriends(t, app, caller, strings.ToUpper(targetEmail))
	require.Equal(t, http.StatusOK, exact.Code, exact.Body.String())
	exactResults := decodeFriendSearch(t, exact)
	require.Len(t, exactResults.Data, 1)
	assert.Equal(t, target.id, exactResults.Data[0].User.ID)
	assert.Equal(t, target.displayName, exactResults.Data[0].User.DisplayName)
	assertSearchResultFields(t, exact)
	assert.NotContains(t, exact.Body.String(), targetEmail)
	assert.NotContains(t, exact.Body.String(), target.username)

	for _, query := range []string{strings.ToUpper(target.username), "public.tar"} {
		t.Run("username match "+query, func(t *testing.T) {
			recorder := searchFriends(t, app, caller, query)
			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
			results := decodeFriendSearch(t, recorder)
			require.Len(t, results.Data, 1)
			assert.Equal(t, target.id, results.Data[0].User.ID)
			assert.NotContains(t, recorder.Body.String(), targetEmail)
			assert.NotContains(t, recorder.Body.String(), target.username)
		})
	}
	for _, query := range []string{target.displayName, "private.target@"} {
		t.Run("non-matching query "+query, func(t *testing.T) {
			recorder := searchFriends(t, app, caller, query)
			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
			assert.Empty(t, decodeFriendSearch(t, recorder).Data)
			assert.NotContains(t, recorder.Body.String(), googleSubject)
			assert.NotContains(t, recorder.Body.String(), "+84 912 000 111")
			for _, privateField := range []string{"password", "google", "locked", "terms", "phone"} {
				assert.NotContains(t, recorder.Body.String(), privateField)
			}
		})
	}

	self := searchFriends(t, app, caller, caller.username)
	require.Equal(t, http.StatusOK, self.Code, self.Body.String())
	assert.Empty(t, decodeFriendSearch(t, self).Data)
}

func TestUC_02_0004_Extra_NotificationFailureKeepsCommittedRequest(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	caller := seedFriendUser(t, app, "notify.failure.sender", "Notify Failure Sender")
	recipient := seedFriendUser(t, app, "notify.failure.recipient", "Notify Failure Recipient")
	failNotificationInserts(t, app)

	created := authorizedJSON(t, app, caller.token, http.MethodPost, "/api/v1/friends/requests", map[string]any{"user_id": recipient.id})
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	var status string
	require.NoError(t, app.DB.Raw(`SELECT status::text FROM friendships
		WHERE requester_id = ? AND addressee_id = ?`, caller.id, recipient.id).Scan(&status).Error)
	assert.Equal(t, "pending", status)
}

func failNotificationInserts(t *testing.T, app *testHarness) {
	t.Helper()
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION fail_notification_insert() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'forced notification failure'; END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER fail_notification_insert BEFORE INSERT ON notifications
		FOR EACH ROW EXECUTE FUNCTION fail_notification_insert()`).Error)
}

func assertSearchResultFields(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	var envelope struct {
		Data []map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	require.NotEmpty(t, envelope.Data)
	for _, result := range envelope.Data {
		assert.ElementsMatch(t, []string{"user", "relation"}, mapKeys(result))
		user, ok := result["user"].(map[string]any)
		require.True(t, ok)
		assert.ElementsMatch(t, []string{"id", "display_name", "avatar_url"}, mapKeys(user))
	}
}

func TestUC_02_0004_ConcurrentOppositeSendsCreateOnePendingPair(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	first := seedFriendUser(t, app, "race.first", "Race First")
	second := seedFriendUser(t, app, "race.second", "Race Second")

	start := make(chan struct{})
	type result struct {
		response *httptest.ResponseRecorder
	}
	results := make(chan result, 2)
	var wait sync.WaitGroup
	for _, request := range []struct {
		caller friendTestUser
		target friendTestUser
	}{{first, second}, {second, first}} {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			response := authorizedJSON(t, app, request.caller.token, http.MethodPost, "/api/v1/friends/requests", map[string]any{"user_id": request.target.id})
			results <- result{response: response}
		}()
	}
	close(start)
	wait.Wait()
	close(results)

	var statuses []int
	var conflict *httptest.ResponseRecorder
	for result := range results {
		statuses = append(statuses, result.response.Code)
		if result.response.Code == http.StatusConflict {
			conflict = result.response
		}
	}
	assert.ElementsMatch(t, []int{http.StatusCreated, http.StatusConflict}, statuses)
	require.NotNil(t, conflict)
	assert.Equal(t, "FRIEND_REQUEST_PENDING", decodeAuthResponse(t, conflict).Code)
	assert.NotContains(t, conflict.Body.String(), "duplicate key")
	assert.NotContains(t, conflict.Body.String(), "SQLSTATE")
	assert.NotContains(t, conflict.Body.String(), "friendships_pair_unique")
	var pending int64
	require.NoError(t, app.DB.Raw(`SELECT count(*) FROM friendships WHERE status = 'pending' AND
		(requester_id = ? AND addressee_id = ? OR requester_id = ? AND addressee_id = ?)`,
		first.id, second.id, second.id, first.id).Scan(&pending).Error)
	assert.Equal(t, int64(1), pending, "the canonical pair index permits only one winner")
	assert.Equal(t, int64(1), notificationCountOfType(t, app, first.id, "friend_request.received")+
		notificationCountOfType(t, app, second.id, "friend_request.received"), "only the winning send notifies")
}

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

func TestFriendshipPairUniqueRegardlessOfDirection(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	first := seedFriendUser(t, app, "constraint.first", "Constraint First")
	second := seedFriendUser(t, app, "constraint.second", "Constraint Second")
	require.NoError(t, app.DB.Exec("INSERT INTO friendships (requester_id, addressee_id) VALUES (?, ?)", first.id, second.id).Error)

	err := app.DB.Exec("INSERT INTO friendships (requester_id, addressee_id) VALUES (?, ?)", second.id, first.id).Error
	var postgresError *pgconn.PgError
	require.True(t, errors.As(err, &postgresError), "expected PostgreSQL uniqueness error, got %v", err)
	assert.Equal(t, "23505", postgresError.Code)
	assert.Equal(t, "friendships_pair_unique", postgresError.ConstraintName)

	err = app.DB.Exec("INSERT INTO friendships (requester_id, addressee_id) VALUES (?, ?)", first.id, first.id).Error
	require.True(t, errors.As(err, &postgresError), "expected self-friendship check error, got %v", err)
	assert.Equal(t, "23514", postgresError.Code)
	assert.Equal(t, "friendships_not_self", postgresError.ConstraintName)
}

func TestFriendsRequireAuthentication(t *testing.T) {
	app := newTestHarness(t)
	otherID := uuid.NewString()
	for _, tc := range []struct {
		method string
		path   string
		body   any
	}{
		{method: "QUERY", path: "/api/v1/users/search", body: map[string]any{"q": "someone"}},
		{method: http.MethodGet, path: "/api/v1/friends"},
		{method: http.MethodGet, path: "/api/v1/friends/requests"},
		{method: http.MethodPost, path: "/api/v1/friends/requests", body: map[string]any{"user_id": otherID}},
		{method: http.MethodPost, path: "/api/v1/friends/requests/" + otherID + "/accept"},
		{method: http.MethodPost, path: "/api/v1/friends/requests/" + otherID + "/decline"},
		{method: http.MethodDelete, path: "/api/v1/friends/requests/" + otherID},
		{method: http.MethodDelete, path: "/api/v1/friends/" + otherID},
	} {
		recorder := postJSON(t, app, tc.method, tc.path, tc.body)
		assert.Equal(t, http.StatusUnauthorized, recorder.Code, tc.method+" "+tc.path)
		assert.Equal(t, "UNAUTHENTICATED", decodeAuthResponse(t, recorder).Code)
	}
}

func seedFriendUser(t *testing.T, app *testHarness, username, displayName string) friendTestUser {
	t.Helper()
	email := username + "@example.com"
	id := seedAuthUser(t, app, authUserFixture{Email: email, Username: username, DisplayName: displayName,
		Password: "Password1", TermsVersion: testTermsVersion})
	login, _ := loginForTest(t, app, username)
	return friendTestUser{id: id, token: login.Data.AccessToken, email: email, username: username, displayName: displayName}
}

func sendFriendRequest(t *testing.T, app *testHarness, sender, recipient friendTestUser) {
	t.Helper()
	recorder := authorizedJSON(t, app, sender.token, http.MethodPost, "/api/v1/friends/requests", map[string]any{"user_id": recipient.id})
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
}

func makeFriends(t *testing.T, app *testHarness, sender, recipient friendTestUser) {
	t.Helper()
	sendFriendRequest(t, app, sender, recipient)
	recorder := authorizedJSON(t, app, recipient.token, http.MethodPost, "/api/v1/friends/requests/"+sender.id+"/accept", nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
}

func searchFriends(t *testing.T, app *testHarness, caller friendTestUser, query string) *httptest.ResponseRecorder {
	t.Helper()
	return authorizedJSON(t, app, caller.token, "QUERY", "/api/v1/users/search", map[string]any{"q": query})
}

func decodeFriendSearch(t *testing.T, recorder *httptest.ResponseRecorder) friendSearchEnvelope {
	t.Helper()
	var envelope friendSearchEnvelope
	decodeFriendJSON(t, recorder, &envelope)
	return envelope
}

func getFriends(t *testing.T, app *testHarness, caller friendTestUser) friendListEnvelope {
	t.Helper()
	recorder := authorizedJSON(t, app, caller.token, http.MethodGet, "/api/v1/friends", nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	return decodeFriendList(t, recorder)
}

func decodeFriendList(t *testing.T, recorder *httptest.ResponseRecorder) friendListEnvelope {
	t.Helper()
	var envelope friendListEnvelope
	decodeFriendJSON(t, recorder, &envelope)
	return envelope
}

func getFriendRequests(t *testing.T, app *testHarness, caller friendTestUser) friendRequestsEnvelope {
	t.Helper()
	recorder := authorizedJSON(t, app, caller.token, http.MethodGet, "/api/v1/friends/requests", nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var envelope friendRequestsEnvelope
	decodeFriendJSON(t, recorder, &envelope)
	return envelope
}

func decodeFriendJSON(t *testing.T, recorder *httptest.ResponseRecorder, target any) {
	t.Helper()
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), target), recorder.Body.String())
}

func notificationCountOfType(t *testing.T, app *testHarness, userID, eventType string) int64 {
	t.Helper()
	var count int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM notifications WHERE user_id = ? AND type = ?", userID, eventType).Scan(&count).Error)
	return count
}

func totalNotifications(t *testing.T, app *testHarness, userID string) int64 {
	t.Helper()
	var count int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM notifications WHERE user_id = ?", userID).Scan(&count).Error)
	return count
}

func seedSharedTrip(t *testing.T, app *testHarness, owner, member friendTestUser) (groupID, tripID string) {
	t.Helper()
	created := authorizedJSON(t, app, owner.token, http.MethodPost, "/api/v1/trips", map[string]any{
		"name": "Shared friend trip", "description": "Must survive unfriending",
	})
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	var envelope struct {
		Data struct {
			ID      string `json:"id"`
			GroupID string `json:"group_id"`
		} `json:"data"`
	}
	decodeFriendJSON(t, created, &envelope)
	groupID, tripID = envelope.Data.GroupID, envelope.Data.ID
	joinedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, app.DB.Exec(`INSERT INTO group_members (group_id, user_id, joined_at, role) VALUES
		(?, ?, ?, 'leader'), (?, ?, ?, 'member')`, groupID, owner.id, joinedAt, groupID, member.id, joinedAt).Error)
	return groupID, tripID
}

func assertSharedTripPreserved(t *testing.T, app *testHarness, groupID, tripID, inviteID string) {
	t.Helper()
	var tripName, tripStatus string
	require.NoError(t, app.DB.Raw("SELECT name, status::text FROM trips WHERE trip_id = ?", tripID).Row().Scan(&tripName, &tripStatus))
	assert.Equal(t, "Shared friend trip", tripName)
	assert.Equal(t, "planning", tripStatus)
	var activeMembers int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM group_members WHERE group_id = ? AND left_at IS NULL", groupID).Scan(&activeMembers).Error)
	assert.Equal(t, int64(2), activeMembers)
	var inviteStatus, responseStatus string
	require.NoError(t, app.DB.Raw(`SELECT i.status::text, r.response_status::text FROM invitations i
		JOIN invitation_recipients r ON r.invite_id = i.invite_id WHERE i.invite_id = ?`, inviteID).
		Row().Scan(&inviteStatus, &responseStatus))
	assert.Equal(t, "active", inviteStatus)
	assert.Equal(t, "pending", responseStatus)
}
