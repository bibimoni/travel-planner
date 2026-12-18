package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// fakePoller stands in for the Harness's side of the reverse transport. A real Harness runs
// an endless claim loop, so the fake does too: it long-polls the claim route, hands each run
// to the test that waits for one, and starts claiming again at once. Every step is a real
// HTTP request through the router; nothing here reaches into Gin.
type fakePoller struct {
	app   *testApp
	token string

	ctx      context.Context
	cancel   context.CancelFunc
	stopOnce sync.Once
	mutex    sync.Mutex
	stored   []harnessCall
	// paused stops the loop claiming, so the busy and unavailable cases can be staged.
	paused chan struct{}
	done   chan struct{}
}

// harnessCall is one run the Harness claimed, as the Harness saw it.
type harnessCall struct {
	RunID    string
	Token    string
	Input    map[string]any
	Deadline time.Time
}

func newFakePoller(t *testing.T, app *testApp) *fakePoller {
	t.Helper()
	// A nil paused channel means "claiming"; pause() sets one, resume() clears it.
	p := &fakePoller{app: app, token: app.ServiceToken, done: make(chan struct{})}
	p.ctx, p.cancel = context.WithCancel(app.ctx)
	t.Cleanup(p.stop)
	p.start()
	return p
}

func (p *fakePoller) stop() {
	p.stopOnce.Do(func() {
		close(p.done)
		p.cancel()
	})
}

// start runs the claim loop until the app goes away: claim, keep what came, claim again.
// The first claim happens here, so the fake is already a live Harness (which is what tells
// "busy" from "unavailable") before any test queues a run.
func (p *fakePoller) start() {
	// The first claim is made synchronously, so the fake is a live Harness before any test
	// queues a run: liveness is what tells "busy" from "unavailable". Nothing is queued yet,
	// so it answers "nothing" at once.
	if call, ok, err := p.claim(); err != nil {
		return
	} else if ok {
		p.hand(call)
	}
	go func() {
		for {
			select {
			case <-p.done:
				return
			default:
			}
			p.mutex.Lock()
			paused := p.paused
			p.mutex.Unlock()
			if paused != nil {
				// Paused: no claim is made, which is what "no Harness" looks like.
				time.Sleep(2 * time.Millisecond)
				continue
			}
			call, ok, err := p.claim()
			if err != nil {
				// An app that is going away is not a Harness failure; just stop claiming.
				return
			}
			if ok {
				p.hand(call)
			}
		}
	}()
}

// pause stops the loop polling, so a test can be the only Harness for a moment.
func (p *fakePoller) pause() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.paused != nil {
		return
	}
	p.paused = make(chan struct{})
}

// resume lets the loop poll again.
func (p *fakePoller) resume() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.paused = nil
}

// claimClaimed is one blocking claim, for a test that runs the claim itself.
func (p *fakePoller) claimClaimed(t *testing.T) (harnessCall, bool) {
	t.Helper()
	call, ok, err := p.claim()
	require.NoError(t, err)
	return call, ok
}

// claimClaimedQuick answers whether a run is claimable right now, without waiting.
func (p *fakePoller) claimClaimedQuick(t *testing.T) (harnessCall, bool) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/internal/harness/runs/claim", nil)
	request.Header.Set("Authorization", "Bearer "+p.token)
	recorder := httptest.NewRecorder()
	p.app.Handler.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusNoContent, recorder.Code, "a claimed run is not claimable twice")
	return harnessCall{}, false
}

// errPollerStopped ends the claim loop: the test is over, so no claim is opened again.
var errPollerStopped = errors.New("the test is over")

func (p *fakePoller) claim() (harnessCall, bool, error) {
	// A long poll keeps running after the test returns and would touch a closed database,
	// so the request carries the test's own lifetime.
	if p.ctx != nil && p.ctx.Err() != nil {
		return harnessCall{}, false, errPollerStopped
	}
	ctx, cancel := context.WithCancel(context.Background())
	if p.ctx != nil {
		stop := context.AfterFunc(p.ctx, cancel)
		defer stop()
	}
	defer cancel()
	request := httptest.NewRequest(http.MethodPost, "/internal/harness/runs/claim", nil).WithContext(ctx)
	request.Header.Set("Authorization", "Bearer "+p.token)
	recorder := httptest.NewRecorder()
	p.app.Handler.ServeHTTP(recorder, request)
	if recorder.Code == http.StatusNoContent {
		return harnessCall{}, false, nil
	}
	if recorder.Code != http.StatusOK {
		return harnessCall{}, false, claimStatus(recorder.Code)
	}
	var envelope struct {
		Data struct {
			RunInput map[string]any `json:"run_input"`
			RunToken string         `json:"run_token"`
			Deadline string         `json:"deadline"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		return harnessCall{}, false, err
	}
	runID, _ := envelope.Data.RunInput["runId"].(string)
	deadline, err := time.Parse(time.RFC3339Nano, envelope.Data.Deadline)
	if err != nil {
		return harnessCall{}, false, err
	}
	return harnessCall{RunID: runID, Token: envelope.Data.RunToken, Input: envelope.Data.RunInput, Deadline: deadline}, true, nil
}

// hand keeps a claimed run until the test asks for it: a claim is never given up.
func (p *fakePoller) hand(call harnessCall) {
	if call.RunID == "" {
		return
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.stored = append(p.stored, call)
}

// take is the next claimed run, without waiting: the caller already knows it was claimed.
func (p *fakePoller) take() harnessCall {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if len(p.stored) == 0 {
		return harnessCall{}
	}
	call := p.stored[0]
	p.stored = p.stored[1:]
	return call
}

// next is the next run the Harness claimed, in claim order.
func (p *fakePoller) next(t *testing.T) harnessCall {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		p.mutex.Lock()
		if len(p.stored) > 0 {
			call := p.stored[0]
			p.stored = p.stored[1:]
			p.mutex.Unlock()
			return call
		}
		p.mutex.Unlock()
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("the Harness never claimed a run")
	return harnessCall{}
}

// claimedCount is how many runs the harness took, for tests that expect none.
func (p *fakePoller) claimedCount() int {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return len(p.stored)
}

// postEvents writes a batch of AG-UI events for one run and returns the status.
func (p *fakePoller) postEvents(t *testing.T, call harnessCall, events ...string) int {
	t.Helper()
	raw := make([]json.RawMessage, 0, len(events))
	for _, event := range events {
		// A builder may hand over several lines of events at once; each line is one event.
		for _, line := range strings.Split(event, "\n") {
			if strings.TrimSpace(line) != "" {
				raw = append(raw, json.RawMessage(line))
			}
		}
	}
	encoded, err := json.Marshal(raw)
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, "/internal/harness/runs/"+call.RunID+"/events", bytes.NewReader(encoded))
	request.Header.Set("Authorization", "Bearer "+call.Token)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	p.app.Handler.ServeHTTP(recorder, request)
	return recorder.Code
}

// runStatus reads one run's state with its own token, the way a quiet child's cancel poll does.
func (p *fakePoller) runStatus(t *testing.T, call harnessCall) int {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/internal/harness/runs/"+call.RunID, nil)
	request.Header.Set("Authorization", "Bearer "+call.Token)
	recorder := httptest.NewRecorder()
	p.app.Handler.ServeHTTP(recorder, request)
	return recorder.Code
}

type claimStatus int

func (e claimStatus) Error() string { return "unexpected claim status " + http.StatusText(int(e)) }

// answered drives the whole answer for a run from inside a test: claim it, then post its
// events. A refused request never gets here, so a nil drive is how a test says so.
func answered(t *testing.T, poller *fakePoller, text string) func() {
	t.Helper()
	return func() {
		call := poller.next(t)
		require.Equal(t, http.StatusOK, poller.postEvents(t, call,
			runStarted(call.RunID),
			`{"type":"TEXT_MESSAGE_START","messageId":"answer","role":"assistant"}`,
			`{"type":"TEXT_MESSAGE_CONTENT","messageId":"answer","delta":`+quote(text)+`}`,
			`{"type":"TEXT_MESSAGE_END","messageId":"answer"}`,
			runFinished(call.RunID)))
	}
}
