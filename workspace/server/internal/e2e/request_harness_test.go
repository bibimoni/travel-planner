package e2e

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeHarness stands in for the Harness: it answers POST /run with a scripted AG-UI
// SSE stream and remembers the RunAgentInput it received.
type fakeHarness struct {
	app    *testApp
	server *httptest.Server
	mutex  sync.Mutex
	run    harnessCall
	script func(ctx harnessContext) string
	calls  int
	// status, when set, is answered instead of a stream, to exercise a refusing Harness.
	status int
	// upstreamClosed receives a value when the caller ends its HTTP request, which is how
	// a cancelled run is observed from the Harness side.
	upstreamClosed chan string
}

// harnessContext is what a script may look at while answering one run.
type harnessContext struct {
	RunID  string
	Token  string
	Input  map[string]any
	CallID int
}

type harnessCall struct {
	RunID string
	Token string
	Input map[string]any
}

func newFakeHarness(t *testing.T) *fakeHarness {
	t.Helper()
	harness := &fakeHarness{}
	harness.script = func(ctx harnessContext) string {
		return runStarted(ctx.RunID) + textMessage("answer", "Xin chào, mình giúp được gì?") + runFinished(ctx.RunID)
	}
	harness.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		var input map[string]any
		require.NoError(t, json.Unmarshal(body, &input))
		runID, _ := input["runId"].(string)

		harness.mutex.Lock()
		harness.calls++
		call := harnessCall{RunID: runID, Token: r.Header.Get("X-Run-Token"), Input: input}
		harness.run = call
		script, calls := harness.script, harness.calls
		harness.mutex.Unlock()

		harness.mutex.Lock()
		refusal, closed := harness.status, harness.upstreamClosed
		harness.mutex.Unlock()
		if closed != nil {
			// A finished handler also ends r.Context(), so only a hang-up before the
			// answer is written counts as "the caller stopped this run".
			done := make(chan struct{})
			go func() {
				select {
				case <-r.Context().Done():
					select {
					case closed <- runID:
					default:
					}
				case <-done:
				}
			}()
			defer close(done)
		}
		if refusal != 0 {
			w.WriteHeader(refusal)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		// Flush before the script runs: a script may stall on purpose, and the caller's
		// client must still observe the stream opening.
		w.(http.Flusher).Flush()
		reply := script(harnessContext{RunID: runID, Token: call.Token, Input: input, CallID: calls})
		for _, event := range strings.Split(reply, "\n") {
			if event == "" {
				continue
			}
			if _, err := io.WriteString(w, "data: "+event+"\n\n"); err != nil {
				return
			}
			w.(http.Flusher).Flush()
		}
	}))
	t.Cleanup(harness.server.Close)
	return harness
}

func (h *fakeHarness) url() string { return h.server.URL }

// lastRun is the RunAgentInput the Harness received most recently.
func (h *fakeHarness) lastRun(t *testing.T) harnessCall {
	t.Helper()
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.run
}

func (h *fakeHarness) runCount() int {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.calls
}

// script changes how the Harness answers; script sees the call it is answering.
// watchUpstream returns a channel that receives the run id when the caller ends its
// request, so a test can prove a cancellation reached the Harness.
func (h *fakeHarness) watchUpstream() chan string {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.upstreamClosed = make(chan string, 4)
	return h.upstreamClosed
}

// refuseStatus makes every run answer with this HTTP status instead of a stream.
func (h *fakeHarness) refuseStatus(status int) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.status = status
}

func (h *fakeHarness) setScript(script func(ctx harnessContext) string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.script = script
}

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
	request := httptest.NewRequest(http.MethodGet, "/api/v1/agent/faq?q="+url.QueryEscape(query), nil)
	request.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var envelope struct {
		Data struct {
			Sections []string `json:"sections"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	require.NotEmpty(t, envelope.Data.Sections)
	return strings.Join(envelope.Data.Sections, "\n\n")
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
