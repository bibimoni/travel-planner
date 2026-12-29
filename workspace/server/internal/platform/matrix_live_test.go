package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// livePerson is someone signed in to Synapse with their own token, so the test sees what they see.
type livePerson struct {
	client *Matrix
	token  string
}

func signInLive(t *testing.T, client *Matrix, userID string) livePerson {
	t.Helper()
	loginToken, err := client.IssueLoginToken(t.Context(), userID)
	require.NoError(t, err)
	session, err := client.request(t.Context(), http.MethodPost, matrixClientPath+"/login", "",
		map[string]string{"type": matrixLoginType, "token": loginToken})
	require.NoError(t, err)
	return livePerson{client: client, token: session.AccessToken}
}

func (p livePerson) write(ctx context.Context, roomID string) error {
	_, err := p.client.request(ctx, http.MethodPut, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+
		"/send/m.room.message/"+uuid.NewString(), p.token, map[string]string{"msgtype": "m.text", "body": "Xin chào"})
	return err
}

// inside maps everyone in the room, except the server's user, to the name this person sees.
func (p livePerson) inside(t *testing.T, roomID string) map[string]string {
	t.Helper()
	room, err := p.client.request(t.Context(), http.MethodGet, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+
		"/members?membership=join", p.token, nil)
	require.NoError(t, err)
	people := map[string]string{}
	for _, person := range room.Chunk {
		if person.StateKey != testServerUser {
			people[person.StateKey] = person.Content.DisplayName
		}
	}
	return people
}

func (p livePerson) roomName(t *testing.T, roomID string) string {
	t.Helper()
	state, err := p.client.request(t.Context(), http.MethodGet, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+
		"/state/m.room.name", p.token, nil)
	require.NoError(t, err)
	var room struct{ Name string }
	require.NoError(t, json.Unmarshal(state.raw, &room))
	return room.Name
}

func TestLiveSynapseKeepsTheRoomInStep(t *testing.T) {
	baseURL := os.Getenv("TEST_SYNAPSE_URL")
	if baseURL == "" {
		t.Skip("TEST_SYNAPSE_URL not set")
	}
	cfg := MatrixConfig{BaseURL: baseURL, ServerName: "harmotrek.local",
		JWTSecret:          os.Getenv("TEST_SYNAPSE_JWT_SECRET"),
		RegistrationSecret: os.Getenv("TEST_SYNAPSE_REGISTRATION_SECRET"),
		LoginTokenTTL:      time.Minute, RequestTimeout: 10 * time.Second, MaxAttempts: 4, RetryWait: 500 * time.Millisecond}
	ctx := t.Context()
	// Start with the message limit a fresh Synapse puts on the server's user.
	_, err := NewMatrix(cfg).adminRequest(ctx, http.MethodDelete, synapseAdminPath+"/v1/users/"+url.PathEscape(testServerUser)+"/override_ratelimit", nil)
	require.NoError(t, err)
	client := NewMatrix(cfg)
	lan := service.ChatMember{UserID: lanID, DisplayName: "Lan"}
	minh := service.ChatMember{UserID: minhID, DisplayName: "Minh"}
	room, err := client.CreateRoom(ctx, "Đà Lạt")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, client.DeleteRoom(context.Background(), room))
		_, err := client.roomInfo(context.Background(), room)
		assert.True(t, matrixStatus(err, http.StatusNotFound), "the room is still there: %v", err)
	})

	require.NoError(t, client.MemberJoined(ctx, room, lan))
	require.NoError(t, client.MemberJoined(ctx, room, minh))
	asLan, asMinh := signInLive(t, client, lanID), signInLive(t, client, minhID)
	assert.Equal(t, map[string]string{lanMXID: "Lan", minhMXID: "Minh"}, asLan.inside(t, room))
	lan.DisplayName = "Lan Anh"
	require.NoError(t, client.SetProfileName(ctx, lan))
	// Synapse answers before it has carried a new name into the rooms.
	assert.Eventually(t, func() bool { return asLan.inside(t, room)[lanMXID] == "Lan Anh" }, 5*time.Second, 50*time.Millisecond)
	require.NoError(t, asMinh.write(ctx, room))

	require.NoError(t, client.MemberRemoved(ctx, room, minhID))
	assert.Equal(t, map[string]string{lanMXID: "Lan Anh"}, asLan.inside(t, room))
	assert.True(t, matrixStatus(asMinh.write(ctx, room), http.StatusForbidden), "a removed person cannot write")

	require.NoError(t, client.RoomClosed(ctx, room))
	assert.True(t, matrixStatus(asLan.write(ctx, room), http.StatusForbidden), "the room is read-only")

	// Lan is missing, Minh should not be here, the name is old and the room is closed though the trip is not over.
	require.NoError(t, client.MemberRemoved(ctx, room, lanID))
	require.NoError(t, client.MemberJoined(ctx, room, minh))
	trip := service.MatrixRoom{ConversationID: room, Name: "Đà Lạt 2027"}
	for range 2 {
		require.NoError(t, client.ReconcileRoom(ctx, trip, []service.ChatMember{lan}))
		assert.Equal(t, map[string]string{lanMXID: "Lan Anh"}, asLan.inside(t, room))
		assert.Equal(t, "Đà Lạt 2027", asLan.roomName(t, room))
		require.NoError(t, asLan.write(ctx, room))
	}

	// The trip ended but its room was left writable. An operator's run makes far more changes than the
	// ten in a row Synapse allows by default.
	trip.ReadOnly = true
	started := time.Now()
	for day := range 12 {
		trip.Name = fmt.Sprintf("Đà Lạt ngày %d", day)
		require.NoError(t, client.ReconcileRoom(ctx, trip, []service.ChatMember{lan}))
	}
	assert.True(t, matrixStatus(asLan.write(ctx, room), http.StatusForbidden), "the room is read-only")
	assert.Less(t, time.Since(started), cfg.RequestTimeout, "the server's user is rate limited")
	assert.Equal(t, "Đà Lạt ngày 11", asLan.roomName(t, room))
	assert.Equal(t, map[string]string{lanMXID: "Lan Anh"}, asLan.inside(t, room), "history stays readable")
}
