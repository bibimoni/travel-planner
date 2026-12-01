package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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
