package e2e

import (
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

func TestUC_02_0004_Extra_SearchEmailPrivacy(t *testing.T) {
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

func TestUC_02_0004_Extra_ConcurrentOppositeSendsCreateOnePendingPair(t *testing.T) {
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

func TestUC_02_0004_Extra_FriendshipPairUniqueRegardlessOfDirection(t *testing.T) {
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

func TestUC_02_0004_Extra_RoutesRequireAuthentication(t *testing.T) {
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
