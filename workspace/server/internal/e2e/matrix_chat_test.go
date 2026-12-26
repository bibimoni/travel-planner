package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
)

func TestUC_05_0006_Basic_OpenMatrixConversation(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	member := seedRequestUser(t, app, "matrix-member", "Thành viên")
	outsider := seedRequestUser(t, app, "matrix-outsider", "Người ngoài")
	request := func(path, token string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1"+path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		app.Handler.ServeHTTP(rec, req)
		return rec
	}
	loginPath := "/matrix/login-token"
	assert.Equal(t, http.StatusUnauthorized, request(loginPath, "").Code)
	login := request(loginPath, member.token)
	require.Equal(t, http.StatusOK, login.Code, login.Body.String())
	assert.Equal(t, "no-store", login.Header().Get("Cache-Control"))
	assert.JSONEq(t, `{"success":true,"data":{"token":"test-login-token"}}`, login.Body.String())

	joinPath := "/trips/" + member.tripID + "/matrix/join"
	assert.Equal(t, http.StatusNotFound, request(joinPath, outsider.token).Code)
	first := request(joinPath, member.token)
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	var joined struct {
		Data struct {
			RoomID   string `json:"room_id"`
			ReadOnly bool   `json:"read_only"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(first.Body.Bytes(), &joined))
	assert.NotEmpty(t, joined.Data.RoomID)
	assert.False(t, joined.Data.ReadOnly)
	assert.JSONEq(t, first.Body.String(), request(joinPath, member.token).Body.String())
}

// An account whose name never reached Matrix is repaired by signing in to the chat.
func TestUC_05_0006_Extra_SigningInCorrectsTheName(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "older", "Lan")

	expect(t, call(t, app, me, http.MethodPost, "/matrix/login-token", nil), http.StatusOK, "")

	assert.Equal(t, "Lan", app.Matrix.ProfileName(me.id))
}

func TestUC_05_0006_Extra_ChatOpensEvenIfTheNameCannotBeSent(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "older", "Lan")
	trip := createGroupTrip(t, app, me, "Huế")
	matrixDown(app, "SetProfileName")

	for _, path := range []string{"/matrix/login-token", "/trips/" + trip.ID + "/matrix/join"} {
		reply, logs := callLogged(t, app, me, http.MethodPost, path, nil)
		expect(t, reply, http.StatusOK, "")
		assertMatrixFailureLogged(t, logs)
	}
}

func TestUC_05_0006_Exception_MatrixDown(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "older", "Lan")
	trip := createGroupTrip(t, app, me, "Huế")
	matrixDown(app)

	for _, path := range []string{"/matrix/login-token", "/trips/" + trip.ID + "/matrix/join"} {
		reply, logs := callLogged(t, app, me, http.MethodPost, path, nil)
		expect(t, reply, http.StatusServiceUnavailable, "UNAVAILABLE")
		assertMatrixFailureLogged(t, logs)
	}
}

// The removal finds nobody to take out while the join is still being retried.
func TestUC_05_0006_Exception_RemovedWhileOpeningTheChat(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)
	require.NoError(t, app.Matrix.MemberRemoved(t.Context(), conversationOf(t, app, trip.ID), member.id))
	ctx, leave := context.WithCancel(t.Context())
	duringMatrixCall(app, "JoinRoom", func() error { leave(); return endStint(app, member.id) })

	reply, _ := callLoggedWith(ctx, t, app, member, http.MethodPost, "/trips/"+trip.ID+"/matrix/join", nil)

	expect(t, reply, http.StatusNotFound, "TRIP_NOT_FOUND")
	assert.NotContains(t, chatRoom(t, app, trip.ID).Members, member.id)
	assert.Contains(t, chatRoom(t, app, trip.ID).Members, leader.id)
}

func TestUC_05_0006_Extra_ChatOpensEvenIfMembershipCannotBeCheckedAgain(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "older", "Lan")
	trip := createGroupTrip(t, app, me, "Huế")
	duringMatrixCall(app, "JoinRoom", func() error { return breakMembership(app) })

	reply, logs := callLogged(t, app, me, http.MethodPost, "/trips/"+trip.ID+"/matrix/join", nil)

	expect(t, reply, http.StatusOK, "")
	assertLogged(t, logs, "take out of chat room if no longer a member")
}

func TestUC_05_0006_Extra_LiveMatrixConversation(t *testing.T) {
	synapse := os.Getenv("TEST_MATRIX_BASE_URL")
	if synapse == "" {
		t.Skip("TEST_MATRIX_BASE_URL must point to a disposable Synapse instance")
	}
	matrix := platform.NewMatrix(platform.MatrixConfig{
		BaseURL: synapse, ServerName: "harmotrek.local",
		JWTSecret: os.Getenv("TEST_MATRIX_JWT_SECRET"), RegistrationSecret: os.Getenv("TEST_MATRIX_REGISTRATION_SECRET"),
		LoginTokenTTL: time.Minute, RequestTimeout: 10 * time.Second,
	})
	faqPath, err := filepath.Abs("../../../config/api/faq.md")
	require.NoError(t, err)
	app := newTestAppWithMatrix(t, matrix, func(cfg *config.Config) {
		cfg.Requests.FAQPath = faqPath
	})
	seedTerms(t, app, testTermsVersion)
	alice := seedRequestUser(t, app, "matrix-live-alice", "An")
	bob := addTripMember(t, app, alice, "matrix-live-bob", "Bình")
	outsider := seedFriendUser(t, app, "matrix-live-outsider", "Người ngoài")
	api := httptest.NewServer(app.Handler)
	t.Cleanup(api.Close)
	joinPath := "/api/v1/trips/" + alice.tripID + "/matrix/join"
	login := func(ginToken string) string {
		reply := matrixJSON(t, http.MethodPost, api.URL+"/api/v1/matrix/login-token", ginToken, nil, http.StatusOK)
		token := reply["data"].(map[string]any)["token"]
		session := matrixJSON(t, http.MethodPost, synapse+"/_matrix/client/v3/login", "", map[string]any{
			"type": "org.matrix.login.jwt", "token": token, "refresh_token": true,
		}, http.StatusOK)
		assert.NotEmpty(t, session["refresh_token"])
		return session["access_token"].(string)
	}
	room := func(token string) string {
		reply := matrixJSON(t, http.MethodPost, api.URL+joinPath, token, nil, http.StatusOK)
		return reply["data"].(map[string]any)["room_id"].(string)
	}
	aliceToken := login(alice.token)
	bobToken := login(bob.token)
	roomID := room(alice.token)
	require.Equal(t, roomID, room(bob.token))
	require.Equal(t, roomID, room(alice.token), "reopening an already joined room succeeds")
	matrixJSON(t, http.MethodPost, api.URL+joinPath, outsider.token, nil, http.StatusNotFound)
	mxPath := synapse + "/_matrix/client/v3"
	roomPath := mxPath + "/rooms/" + url.PathEscape(roomID)
	matrixJSON(t, http.MethodPost, mxPath+"/join/"+url.PathEscape(roomID), login(outsider.token), nil, http.StatusForbidden)

	before := matrixJSON(t, http.MethodGet, mxPath+"/sync?timeout=0", bobToken, nil, http.StatusOK)
	initialToken := before["next_batch"].(string)
	body := map[string]any{"msgtype": "m.text", "body": "Hẹn nhau lúc 9 giờ tại Hồ Gươm."}
	sent := matrixJSON(t, http.MethodPut, roomPath+"/send/m.room.message/e2e-message", aliceToken, body, http.StatusOK)
	assert.Equal(t, sent, matrixJSON(t, http.MethodPut, roomPath+"/send/m.room.message/e2e-message", aliceToken, body, http.StatusOK))
	live := matrixJSON(t, http.MethodGet, mxPath+"/sync?timeout=3000&since="+url.QueryEscape(initialToken), bobToken, nil, http.StatusOK)
	require.Contains(t, matrixEvents(t, live, roomID), sent["event_id"])
	require.Contains(t, matrixEvents(t, matrixJSON(t, http.MethodGet, mxPath+"/sync?timeout=0", login(bob.token), nil, http.StatusOK), roomID), sent["event_id"])
	t.Log("Synapse delivered the message to the other member in /sync and retained it after a new login")

	const question = "Câu hỏi riêng trong bài kiểm tra Matrix"
	const answer = "Phản hồi riêng từ Harness thử nghiệm"
	poller := newFakePoller(t, app)
	stream := sendRequest(t, app, alice.token, alice.tripID, runAgentInput("", question), func() {
		call := poller.next(t)
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, answer))
	})
	require.Equal(t, http.StatusOK, stream.Code, stream.Body.String())
	require.Contains(t, stream.Body.String(), answer)
	history := requestList(t, app, alice)
	require.Len(t, history.Data.Requests, 1)
	assert.Equal(t, answer, history.Data.Requests[0].Answer)
	assert.Empty(t, requestList(t, app, bob).Data.Requests)
	group := matrixJSON(t, http.MethodGet, roomPath+"/messages?dir=b", bobToken, nil, http.StatusOK)
	serialized, err := json.Marshal(group)
	require.NoError(t, err)
	assert.NotContains(t, string(serialized), question)
	assert.NotContains(t, string(serialized), answer)

	if os.Getenv("TEST_MATRIX_BROWSER") == "1" {
		t.Run("Browser", func(t *testing.T) {
			runMatrixBrowser(t, app, poller, synapse, alice, bob)
		})
	}
}

func runMatrixBrowser(t *testing.T, app *testApp, poller *fakePoller, synapse string, alice, bob requestUser) {
	t.Helper()
	target, err := url.Parse(synapse)
	require.NoError(t, err)
	proxy := httputil.NewSingleHostReverseProxy(target)
	var once sync.Once
	const answer = "Phản hồi thử nghiệm chỉ gửi cho An"
	done := make(chan int, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/_matrix/") {
			proxy.ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/trips/"+alice.tripID+"/system-requests" {
			once.Do(func() {
				go func() {
					call := poller.next(t)
					done <- answerWith(t, poller, call, answer)
				}()
			})
		}
		app.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	frontend, err := filepath.Abs("../../../frontend")
	require.NoError(t, err)
	browserCtx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(browserCtx, "node", "e2e/matrix-conversation.mjs")
	cmd.WaitDelay = 5 * time.Second
	cmd.Dir = frontend
	cmd.Env = append(os.Environ(),
		"API_PROXY_TARGET="+server.URL,
		"MATRIX_E2E_TRIP_ID="+alice.tripID,
		"MATRIX_E2E_ALICE="+alice.email,
		"MATRIX_E2E_BOB="+bob.email,
		"MATRIX_E2E_AI_ANSWER="+answer,
	)
	output, err := cmd.CombinedOutput()
	t.Log(string(output))
	require.NoError(t, err)
	select {
	case status := <-done:
		require.Equal(t, http.StatusOK, status)
	case <-browserCtx.Done():
		t.Fatal("Harness did not finish the browser’s AI request")
	}
}

func matrixJSON(t *testing.T, method, target, token string, body any, status int) map[string]any {
	t.Helper()
	var data []byte
	var err error
	if body != nil {
		data, err = json.Marshal(body)
		require.NoError(t, err)
	}
	request, err := http.NewRequestWithContext(t.Context(), method, target, bytes.NewReader(data))
	require.NoError(t, err)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := (&http.Client{Timeout: 12 * time.Second}).Do(request)
	require.NoError(t, err)
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.Equal(t, status, response.StatusCode, "%s %s: %s", method, target, raw)
	var result map[string]any
	require.NoError(t, json.Unmarshal(raw, &result))
	return result
}

func matrixEvents(t *testing.T, sync map[string]any, roomID string) []any {
	t.Helper()
	rooms, ok := sync["rooms"].(map[string]any)
	require.True(t, ok, "sync returned no rooms")
	joined, ok := rooms["join"].(map[string]any)
	require.True(t, ok, "sync returned no joined rooms")
	room, ok := joined[roomID].(map[string]any)
	require.True(t, ok, "expected room is missing from sync")
	timeline := room["timeline"].(map[string]any)["events"].([]any)
	ids := make([]any, 0, len(timeline))
	for _, event := range timeline {
		ids = append(ids, event.(map[string]any)["event_id"])
	}
	return ids
}
