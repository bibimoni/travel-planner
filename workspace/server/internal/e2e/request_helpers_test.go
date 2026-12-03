package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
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
			ID        string `json:"id"`
			RetryOfID string `json:"retry_of_id"`
			Status    string `json:"status"`
			Body      string `json:"body"`
			Answer    string `json:"answer"`
		} `json:"requests"`
		Page     int      `json:"page"`
		PageSize int      `json:"page_size"`
		Sections []string `json:"sections"`
	} `json:"data"`
}

// newRequestApp starts the app against a fake Harness and returns the Harness too.
func newRequestApp(t *testing.T, adjust ...func(*config.Config)) (*testApp, *fakeHarness) {
	t.Helper()
	harness := newFakeHarness(t)
	faqPath, err := filepath.Abs("../../../config/api/faq.md")
	require.NoError(t, err)
	app := newTestApp(t, append([]func(*config.Config){func(c *config.Config) {
		c.Harness.URL = harness.url()
		c.Requests.FAQPath = faqPath
	}}, adjust...)...)
	// The fake Harness calls Gin's tool endpoints the way the real one does: over HTTP.
	harness.app = app
	seedTerms(t, app, testTermsVersion)
	return app, harness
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

// sendRequest posts a run and returns the raw SSE response, headers included.
func sendRequest(t *testing.T, app *testApp, token, tripID string, body any) *httptest.ResponseRecorder {
	t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/trips/"+tripID+"/system-requests", strings.NewReader(string(encoded)))
	request.Header.Set(common.HeaderContentType, common.ContentTypeJSON)
	request.Header.Set(common.HeaderAuthorization, common.AuthorizationSchemeBearer+" "+token)
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	return recorder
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

// historyOf is the AG-UI message list the Harness received for the last run.
func historyOf(t *testing.T, harness *fakeHarness) []map[string]any {
	t.Helper()
	raw, ok := harness.lastRun(t).Input["messages"].([]any)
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

// sendRequestWithContext posts a run whose request context the caller owns, so a test can
// hang up the way a closing browser does.
func sendRequestWithContext(t *testing.T, ctx context.Context, app *testApp, token, tripID string, body any) error {
	t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/trips/"+tripID+"/system-requests",
		strings.NewReader(string(encoded))).WithContext(ctx)
	request.Header.Set(common.HeaderContentType, common.ContentTypeJSON)
	request.Header.Set(common.HeaderAuthorization, common.AuthorizationSchemeBearer+" "+token)
	app.Handler.ServeHTTP(httptest.NewRecorder(), request)
	return nil
}
