package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func runStarted(runID string) string {
	return `{"type":"RUN_STARTED","threadId":"t","runId":"` + runID + `"}`
}

func runFinished(runID string) string {
	return `{"type":"RUN_FINISHED","threadId":"t","runId":"` + runID + `"}`
}

// textMessage is one whole assistant answer as AG-UI deltas plus start/end.
func textMessage(messageID, text string) string {
	return `{"type":"TEXT_MESSAGE_START","messageId":"` + messageID + `","role":"assistant"}` + "\n" +
		`{"type":"TEXT_MESSAGE_CONTENT","messageId":"` + messageID + `","delta":` + quote(text) + `}` + "\n" +
		`{"type":"TEXT_MESSAGE_END","messageId":"` + messageID + `"}`
}

func quote(text string) string {
	encoded, _ := json.Marshal(text)
	return string(encoded)
}

// callFAQTool calls GET /api/v1/agent/faq the way the Harness tool would, with the run
// token, and returns the sections it got back.
func callFAQTool(t *testing.T, app *testApp, token, query string) string {
	t.Helper()
	answer := requestFAQTool(t, app, token, "?q="+url.QueryEscape(query))
	outcome := answer.outcome(t)
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	require.NotEmpty(t, outcome.Entries)
	return strings.Join(outcome.Entries, "\n\n")
}

// requestFAQTool calls the FAQ endpoint with an explicitly shaped query string.
func requestFAQTool(t *testing.T, app *testApp, token, query string) *planResponse {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/agent/faq"+query, nil)
	request.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	return &planResponse{status: recorder.Code, toolReply: recorder.Body.String()}
}

func callFAQDuringRun(t *testing.T, app *testApp, poller *fakePoller, member requestUser, query string) *planResponse {
	t.Helper()
	var answer *planResponse
	sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Hỏi FAQ"), func() {
		call := poller.next(t)
		answer = requestFAQTool(t, app, call.Token, query)
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, answer.toolReply))
	})
	return answer
}

// probeAgentFAQ calls the agent FAQ route as given and returns status and code, so a
// script can replay what the Harness would see with a tampered or stale token.
func probeAgentFAQ(t *testing.T, app *testApp, token string) (int, string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/agent/faq?q=giữ", nil)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	var envelope struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(recorder.Body.Bytes(), &envelope)
	return recorder.Code, envelope.Code
}

// manyDeltas is one answer written as n separate TEXT_MESSAGE_CONTENT events, so a test
// can produce materially more events than the relay's buffer holds.
func manyDeltas(messageID string, n int) string {
	events := make([]string, 0, n+2)
	events = append(events, `{"type":"TEXT_MESSAGE_START","messageId":"`+messageID+`","role":"assistant"}`)
	for i := 0; i < n; i++ {
		events = append(events, `{"type":"TEXT_MESSAGE_CONTENT","messageId":"`+messageID+`","delta":`+
			quote("chunk-"+strconv.Itoa(i)+" ")+`}`)
	}
	events = append(events, `{"type":"TEXT_MESSAGE_END","messageId":"`+messageID+`"}`)
	return strings.Join(events, "\n")
}
