package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// requestUser is one signed-in person plus the ids the request tests need.
type requestUser struct {
	id      string
	token   string
	email   string
	tripID  string
	groupID string
}

type requestEnvelope struct {
	Success bool `json:"success"`
	Code    string
	Message string
	Data    struct {
		ID        string          `json:"id"`
		UserID    string          `json:"user_id"`
		RetryOfID string          `json:"retry_of_id"`
		Status    string          `json:"status"`
		Body      string          `json:"body"`
		Answer    string          `json:"answer"`
		Result    json.RawMessage `json:"result"`
		Role      string          `json:"role"`
		Members   []struct {
			UserID      string `json:"user_id"`
			DisplayName string `json:"display_name"`
			Role        string `json:"role"`
		} `json:"members"`
		Requests []struct {
			ID        string          `json:"id"`
			RetryOfID string          `json:"retry_of_id"`
			Status    string          `json:"status"`
			Body      string          `json:"body"`
			Answer    string          `json:"answer"`
			Result    json.RawMessage `json:"result"`
			ToolCalls []struct {
				ToolCallID string          `json:"tool_call_id"`
				ToolName   string          `json:"tool_name"`
				Args       json.RawMessage `json:"args"`
				Result     string          `json:"result"`
			} `json:"tool_calls"`
		} `json:"requests"`
		Page     int      `json:"page"`
		PageSize int      `json:"page_size"`
		Sections []string `json:"sections"`
	} `json:"data"`
}

// newRequestApp starts the app with the Harness transport's test settings and returns a
// poller standing in for the Harness: it claims runs and posts their events over HTTP.
func newRequestApp(t *testing.T, adjust ...func(*config.Config)) (*testApp, *fakePoller) {
	t.Helper()
	faqPath, err := filepath.Abs("../../../config/api/faq.md")
	require.NoError(t, err)
	app := newTestApp(t, append([]func(*config.Config){func(c *config.Config) {
		c.Requests.FAQPath = faqPath
		// Test-scale transport settings: the production claim wait would park every test.
		c.Harness.ClaimWait = testClaimWait
		c.Harness.ClaimTimeout = 2 * time.Second
	}}, adjust...)...)
	seedTerms(t, app, testTermsVersion)
	return app, newFakePoller(t, app)
}

// seedRequestUser signs a person in, creates their chuyến đi and returns both ids.
func seedRequestUser(t *testing.T, app *testApp, localPart, displayName string) requestUser {
	t.Helper()
	user := seedFriendUser(t, app, localPart, displayName)
	recorder := authorizedJSON(t, app, user.token, http.MethodPost, "/api/v1/trips", map[string]any{"name": "Hoàn Kiếm 2 ngày"})
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
	var created requestEnvelope
	decodeTestJSON(t, recorder, &created)
	var groupID string
	require.NoError(t, app.DB.Raw("SELECT group_id FROM trips WHERE trip_id = ?", created.Data.ID).Scan(&groupID).Error)
	return requestUser{id: user.id, token: user.token, email: user.email, tripID: created.Data.ID, groupID: groupID}
}

func addTripMember(t *testing.T, app *testApp, leader requestUser, localPart, displayName string) requestUser {
	t.Helper()
	member := seedFriendUser(t, app, localPart, displayName)
	recorder := authorizedJSON(t, app, leader.token, http.MethodPost, "/api/v1/trips/"+leader.tripID+"/members",
		map[string]any{"user_id": member.id})
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
	return requestUser{id: member.id, token: member.token, email: member.email, tripID: leader.tripID, groupID: leader.groupID}
}

// runAgentInput is the AG-UI body a browser sends for one private request.
func runAgentInput(runID, text string) map[string]any {
	return map[string]any{
		"threadId": "ignored-by-gin", "runId": runID,
		"messages": []map[string]any{{"id": "m1", "role": "user", "content": text}},
		"tools":    []any{}, "context": []any{}, "state": map[string]any{}, "forwardedProps": map[string]any{},
	}
}

// newStreamRecorder is a recorder whose body takes a whole stream without a reader, so the
// run's relay never waits on a buffer that the test is not draining.
func newStreamRecorder() *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	// bytes.Buffer keeps its bytes in an unexported []byte; only its capacity is raised, so
	// every write lands in place and the recorder stays an ordinary ResponseRecorder.
	buffer := (*struct{ buf []byte })(unsafe.Pointer(recorder.Body))
	roomy := make([]byte, len(buffer.buf), 1<<20)
	copy(roomy, buffer.buf)
	buffer.buf = roomy
	return recorder
}

// sendRequest posts a run and returns the SSE response once the run has ended, which is
// what a browser reading the stream to its last event sees. drive is the Harness's side of
// the run, played while the browser waits; it may be nil for a request that is refused.
func sendRequest(t *testing.T, app *testApp, token, tripID string, body any, drive ...func()) *httptest.ResponseRecorder {
	t.Helper()
	target := "/api/v1/trips/" + tripID + "/system-requests"
	payload, err := json.Marshal(body)
	require.NoError(t, err)
	if body == nil {
		// A retry carries no body: it replays the original request's own text.
		target = retryPath(t, app, token, tripID)
	}
	request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(string(payload)))
	if body != nil {
		request.Header.Set(common.HeaderContentType, common.ContentTypeJSON)
	}
	request.Header.Set(common.HeaderAuthorization, common.AuthorizationSchemeBearer+" "+token)
	recorder := newStreamRecorder()
	if len(drive) == 0 || drive[0] == nil {
		app.Handler.ServeHTTP(recorder, request)
		return recorder
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		app.Handler.ServeHTTP(recorder, request)
	}()
	drive[0]()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the run's stream never ended")
	}
	return recorder
}

// retryPath is the retry route of the sender's newest failed or cancelled request, so a
// test can drive a retry through sendRequest like any other run.
func retryPath(t *testing.T, app *testApp, token, tripID string) string {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/trips/"+tripID+"/system-requests", nil)
	request.Header.Set(common.HeaderAuthorization, common.AuthorizationSchemeBearer+" "+token)
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	var envelope requestEnvelope
	decodeTestJSON(t, recorder, &envelope)
	for i := len(envelope.Data.Requests) - 1; i >= 0; i-- {
		status := envelope.Data.Requests[i].Status
		if status == "failed" || status == "cancelled" {
			return "/api/v1/trips/" + tripID + "/system-requests/" + envelope.Data.Requests[i].ID + "/retry"
		}
	}
	t.Fatal("no failed or cancelled request to retry")
	return ""
}

// events decodes the SSE data lines the app relayed.
func events(t *testing.T, recorder *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	decoded := make([]map[string]any, 0, 8)
	for _, line := range strings.Split(recorder.Body.String(), "\n") {
		data, ok := strings.CutPrefix(line, "data: ")
		if !ok {
			continue
		}
		var event map[string]any
		require.NoError(t, json.Unmarshal([]byte(data), &event), data)
		decoded = append(decoded, event)
	}
	return decoded
}

// requestIDFromRunStarted reads the run id the app relayed in RUN_STARTED.
func requestIDFromRunStarted(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	for _, event := range events(t, recorder) {
		if event["type"] == "RUN_STARTED" {
			id, _ := event["runId"].(string)
			require.NotEmpty(t, id, "RUN_STARTED must carry the run id")
			return id
		}
	}
	t.Fatalf("no RUN_STARTED in %s", recorder.Body.String())
	return ""
}

// requestList is the caller's own history of one chuyến đi.
func requestList(t *testing.T, app *testApp, user requestUser) requestEnvelope {
	t.Helper()
	recorder := authorizedJSON(t, app, user.token, http.MethodGet, "/api/v1/trips/"+user.tripID+"/system-requests", nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var envelope requestEnvelope
	decodeTestJSON(t, recorder, &envelope)
	return envelope
}

// historyOf is the AG-UI message list the Harness received for a claimed run.
func historyOf(t *testing.T, call harnessCall) []map[string]any {
	t.Helper()
	raw, ok := call.Input["messages"].([]any)
	require.True(t, ok, "the Harness must receive a messages list")
	messages := make([]map[string]any, 0, len(raw))
	for _, entry := range raw {
		message, ok := entry.(map[string]any)
		require.True(t, ok)
		messages = append(messages, message)
	}
	return messages
}

// runIDOfPending is the newest request id still processing, read from the sender's history
// when the response body could not be read (the stream only ends with the run).
func runIDOfPending(t *testing.T, app *testApp, user requestUser) string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		requests := requestList(t, app, user).Data.Requests
		for i := len(requests) - 1; i >= 0; i-- {
			if requests[i].Status == "processing" {
				return requests[i].ID
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no request is processing")
	return ""
}

// waitForAnyRequest waits until the sender has at least one request and returns the newest.
func waitForAnyRequest(t *testing.T, app *testApp, user requestUser) string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		requests := requestList(t, app, user).Data.Requests
		if len(requests) > 0 {
			return requests[len(requests)-1].ID
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no request was created")
	return ""
}

// newestRequestID is the sender's most recent request, read from the row rather than the
// SSE stream, so a test can follow a run that never emitted RUN_STARTED.
func newestRequestID(t *testing.T, app *testApp, user requestUser) string {
	t.Helper()
	requests := requestList(t, app, user).Data.Requests
	require.NotEmpty(t, requests, "the request row must exist")
	return requests[len(requests)-1].ID
}

// waitForRequest waits until the run behind requestID reaches a final state, so a test
// that disconnects still checks what the server persisted.
func waitForRequest(t *testing.T, app *testApp, user requestUser, requestID string) string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		for _, entry := range requestList(t, app, user).Data.Requests {
			if entry.ID == requestID && entry.Status != "processing" {
				return entry.Status
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("request %s never reached a final state", requestID)
	return ""
}

// waitForAnyRequest waits until the sender has at least one request and returns the newest.

// newReplicaApp starts a second api instance on the first one's database schema and Redis,
// so a test can prove the transport works with several api processes: whichever replica
// claims, posts or streams, the others see the same run.
func newReplicaApp(t *testing.T, shared *testApp, adjust ...func(*config.Config)) *testApp {
	t.Helper()
	configPath := "../../../config/api/config.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = "/config/api/config.yaml"
	}
	cfg, err := config.Load(configPath, "missing.env")
	require.NoError(t, err)
	// The same schema and Redis as the first replica: one database, two processes.
	cfg.Database.URL = shared.dsn
	cfg.Redis.URL = shared.redisURL
	cfg.Agent.RunTokenSecret = shared.TokenSecret
	cfg.Agent.RunTokenTTL = shared.TokenTTL
	cfg.Agent.Context = shared.config.Agent.Context
	cfg.Harness = shared.config.Harness
	cfg.Requests.FAQPath = shared.config.Requests.FAQPath
	for _, change := range adjust {
		change(&cfg)
	}
	logger.Init(cfg.Log.Level, cfg.IsDevelopment())
	application, err := app.New(cfg, shared.DB, shared.Redis, app.Options{
		Mailer: shared.Mailer, ObjectStore: shared.Objects, Matrix: service.NewMatrixStub(cfg.Matrix.ServerName),
	})
	require.NoError(t, err)
	t.Cleanup(application.Auth.Close)
	replica := &testApp{
		Handler: application.Handler, DB: shared.DB, Redis: shared.Redis,
		Mailer: shared.Mailer, Objects: shared.Objects, EmailQueue: application.EmailQueue,
		Notifications: application.Notifications, Sessions: application.Sessions,
		Auth: application.Auth, Requests: application.Requests,
		TokenSecret: shared.TokenSecret, TokenTTL: shared.TokenTTL,
		ServiceToken: cfg.Harness.ServiceToken, dsn: shared.dsn, redisURL: shared.redisURL, config: cfg,
		ctx: shared.ctx,
	}
	replica.startAuthWorker(t)
	t.Cleanup(func() { replica.stopAuthWorker(t) })
	return replica
}
