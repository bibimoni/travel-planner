package platform

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestMatrixCreatesPrivateRoomAndJoinsOnlyTheRequestedUser(t *testing.T) {
	const userID = "be1fef5a-7b83-45b6-8bbc-d1693140d97d"
	const roomID = "!trip:harmotrek.local"
	const key = "test-synapse-jwt-secret"
	var joins int
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /_synapse/admin/v1/register":
			_, _ = io.WriteString(w, `{"nonce":"once"}`)
		case "POST /_synapse/admin/v1/register":
			_, _ = io.WriteString(w, `{"user_id":"@harmotrek-server:harmotrek.local"}`)
		case "POST /_matrix/client/v3/login":
			_, _ = io.WriteString(w, `{"access_token":"server-token"}`)
		case "POST /_synapse/admin/v1/users/@harmotrek-server:harmotrek.local/override_ratelimit":
			_, _ = io.WriteString(w, `{}`)
		default:
			assert.Equal(t, "Bearer server-token", r.Header.Get("Authorization"))
			switch r.Method + " " + r.URL.Path {
			case "PUT /_synapse/admin/v2/users/@" + userID + ":harmotrek.local":
				_, _ = io.WriteString(w, `{}`)
			case "POST /_matrix/client/v3/createRoom":
				var body map[string]any
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.Equal(t, "private_chat", body["preset"])
				assert.Equal(t, map[string]any{"m.federate": false}, body["creation_content"])
				_, _ = io.WriteString(w, `{"room_id":"`+roomID+`"}`)
			case "GET /_synapse/admin/v1/rooms/" + roomID:
				_, _ = io.WriteString(w, `{"creator":"@harmotrek-server:harmotrek.local"}`)
			case "POST /_synapse/admin/v1/join/" + roomID:
				joins++
				var body map[string]string
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.Equal(t, "@"+userID+":harmotrek.local", body["user_id"])
				_, _ = io.WriteString(w, `{"room_id":"`+roomID+`"}`)
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}
	}))
	defer fake.Close()

	client := NewMatrix(MatrixConfig{BaseURL: fake.URL, ServerName: "harmotrek.local", JWTSecret: key,
		RegistrationSecret: "test-registration-secret", LoginTokenTTL: time.Minute, RequestTimeout: time.Second})
	token, err := client.IssueLoginToken(t.Context(), userID)
	require.NoError(t, err)
	claims := &jwt.RegisteredClaims{}
	_, err = jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) {
		return []byte(key), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	require.NoError(t, err)
	assert.Equal(t, userID, claims.Subject)
	assert.Equal(t, time.Minute, claims.ExpiresAt.Sub(claims.IssuedAt.Time))
	room, err := client.CreateRoom(t.Context(), "Hồ Gươm")
	require.NoError(t, err)
	require.Equal(t, roomID, room)
	joined, err := client.JoinRoom(t.Context(), service.MatrixRoom{ConversationID: room, Name: "Hồ Gươm"}, userID)
	require.NoError(t, err)
	assert.Equal(t, room, joined)
	assert.Equal(t, 1, joins)
}
