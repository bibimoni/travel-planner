package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

// The Harness dials out to Gin: it claims a run, streams AG-UI events back and learns a
// cancel from a 410 or from its status poll. These are the transport's own rules, tested
// through the real routes; the UC-05-0007 flows are in system_request_test.go.

// TestHarnessTransport_ClaimIsLongPollAnd204WhenEmpty proves the claim long-polls: with
// nothing queued it waits, then answers 204 so the Harness can ask again.
func TestHarnessTransport_ClaimIsLongPollAnd204WhenEmpty(t *testing.T) {
	app, poller := newRequestApp(t)
	poller.pause()

	start := time.Now()
	request := httptest.NewRequest(http.MethodPost, "/internal/harness/runs/claim", nil)
	request.Header.Set("Authorization", "Bearer "+poller.token)
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusNoContent, recorder.Code)
	assert.GreaterOrEqual(t, time.Since(start), 900*time.Millisecond,
		"an empty claim waits before answering, so a free Harness does not spin")
}

// TestHarnessTransport_AQueuedRunIsClaimedExactlyOnce covers the queue rule behind the long
// poll: a claimed run is off the queue, so no second claim can run it again.
func TestHarnessTransport_AQueuedRunIsClaimedExactlyOnce(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "transport-once", "An")

	var claimed harnessCall
	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"), func() {
		claimed = poller.next(t)
		require.Equal(t, http.StatusOK, poller.postEvents(t, claimed, runStarted(claimed.RunID), runFinished(claimed.RunID)))
	})
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Equal(t, requestIDFromRunStarted(t, recorder), claimed.RunID)
	// A claimed run is never handed out twice, so no other Harness can run it again.
	poller.claimClaimedQuick(t)
}

// TestHarnessTransport_ClaimAuthentication covers who may claim: the service token and
// nothing else. A run token is one run's credential and must never drain the queue.
func TestHarnessTransport_ClaimAuthentication(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "transport-claim-auth", "Bình")
	var claimed harnessCall
	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"), func() {
		claimed = poller.next(t)
		require.Equal(t, http.StatusOK, answerWith(t, poller, claimed, "Xong"))
	})
	require.Equal(t, http.StatusOK, sent.Code, sent.Body.String())

	for _, testCase := range []struct {
		name  string
		token string
	}{
		{name: "no token", token: ""},
		{name: "a user token", token: member.token},
		{name: "a run token", token: claimed.Token},
		{name: "a wrong service token", token: "not-the-service-token"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/internal/harness/runs/claim", nil)
			if testCase.token != "" {
				request.Header.Set("Authorization", "Bearer "+testCase.token)
			}
			recorder := httptest.NewRecorder()
			app.Handler.ServeHTTP(recorder, request)
			assert.Equal(t, http.StatusUnauthorized, recorder.Code, "only the service token may claim")
			assert.Equal(t, "HARNESS_SERVICE_TOKEN_INVALID", decodeAuthResponse(t, recorder).Code)
		})
	}
}

// TestHarnessTransport_ServiceTokenCannotPostEventsOrReadRuns is the mirror: the service
// token opens the claim route and nothing else, so a leaked one cannot touch a run.
func TestHarnessTransport_ServiceTokenCannotPostEventsOrReadRuns(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "transport-service-scope", "Chi")
	var claimed harnessCall
	sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"), func() {
		claimed = poller.next(t)
		require.Equal(t, http.StatusOK, answerWith(t, poller, claimed, "Xong"))
	})

	body, err := json.Marshal([]string{runStarted(claimed.RunID)})
	require.NoError(t, err)
	post := httptest.NewRequest(http.MethodPost, "/internal/harness/runs/"+claimed.RunID+"/events", strings.NewReader(string(body)))
	post.Header.Set("Authorization", "Bearer "+poller.token)
	postRecorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(postRecorder, post)
	assert.Equal(t, http.StatusUnauthorized, postRecorder.Code, "events belong to the run token")
	assert.Equal(t, "RUN_TOKEN_INVALID", decodeAuthResponse(t, postRecorder).Code)

	get := httptest.NewRequest(http.MethodGet, "/internal/harness/runs/"+claimed.RunID, nil)
	get.Header.Set("Authorization", "Bearer "+poller.token)
	getRecorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(getRecorder, get)
	assert.Equal(t, http.StatusUnauthorized, getRecorder.Code)
	assert.Equal(t, "RUN_TOKEN_INVALID", decodeAuthResponse(t, getRecorder).Code)
}

// TestHarnessTransport_EventsAndStatusAreScopedToTheirRun is the run token's own scope: it
// opens only its own run, so the id in the path must be the id in the token.
func TestHarnessTransport_EventsAndStatusAreScopedToTheirRun(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "transport-scope", "Dung")
	var claimed harnessCall
	sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"), func() {
		claimed = poller.next(t)
		// A live run's own events are accepted: the refusals below must be about the id.
		assert.Equal(t, http.StatusOK, poller.postEvents(t, claimed, runStarted(claimed.RunID)))
		foreign := claimed
		foreign.RunID = "11111111-1111-1111-1111-111111111111"
		assert.Equal(t, http.StatusGone, poller.postEvents(t, foreign, runStarted(foreign.RunID)),
			"a run token cannot post into another run")
		assert.Equal(t, http.StatusGone, poller.runStatus(t, foreign))
		require.Equal(t, http.StatusOK, answerWith(t, poller, claimed, "Xong"))
	})
}

// TestHarnessTransport_CancelMakesEventsGone covers how a running Harness learns a cancel:
// its next batch is refused with 410 and its status poll says the run stopped, while the
// browser waiting on the stream is told the run finished as đã hủy.
func TestHarnessTransport_CancelMakesEventsGone(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "transport-cancel", "Em")
	var claimed harnessCall
	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi dài"), func() {
		claimed = poller.next(t)
		require.Equal(t, http.StatusOK, poller.postEvents(t, claimed, runStarted(claimed.RunID)))
		cancelled := authorizedJSON(t, app, member.token, http.MethodPost,
			"/api/v1/trips/"+member.tripID+"/system-requests/"+claimed.RunID+"/cancel", nil)
		require.Equal(t, http.StatusOK, cancelled.Code, cancelled.Body.String())
	})
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	assert.Equal(t, http.StatusGone, poller.postEvents(t, claimed, textMessage("answer", "quá muộn")),
		"a cancelled run's events are refused so the Harness kills its child")
	assert.Equal(t, http.StatusGone, poller.runStatus(t, claimed))
	streamed := events(t, recorder)
	last := streamed[len(streamed)-1]
	assert.Equal(t, "RUN_FINISHED", last["type"])
	assert.Equal(t, "cancelled", last["result"], "the browser is told the run was cancelled")
}

// TestHarnessTransport_BusyVersusUnavailable covers the two failures of an unclaimed run:
// a Harness that polled recently means busy, no Harness at all means unavailable.
func TestHarnessTransport_BusyVersusUnavailable(t *testing.T) {
	t.Run("busy while a Harness is polling", func(t *testing.T) {
		// The sender waits harness.claim_timeout, so this subtest uses the shortest one the
		// config validation allows; the fake holds no run, so the wait is unavoidable.
		app, poller := newRequestApp(t, func(c *config.Config) { c.Harness.ClaimTimeout = time.Second })
		poller.pause()
		// A Harness that is alive but full: it polled in this window and takes no work.
		_, err := app.Redis.Set(t.Context(), "harness:liveness", "1", time.Minute).Result()
		require.NoError(t, err)
		member := seedRequestUser(t, app, "transport-busy", "Giang")

		sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"))
		assert.Equal(t, http.StatusServiceUnavailable, sent.Code, sent.Body.String())
		assert.Equal(t, "ASSISTANT_BUSY", decodeAuthResponse(t, sent).Code)
		assert.Equal(t, "failed", waitForRequest(t, app, member, newestRequestID(t, app, member)))
	})

	t.Run("unavailable when no Harness ever polls", func(t *testing.T) {
		app, poller := newRequestApp(t, func(c *config.Config) { c.Harness.ClaimTimeout = time.Second })
		poller.pause()
		// No Harness has stamped its liveness in this test.
		require.NoError(t, app.Redis.Del(t.Context(), "harness:liveness").Err())
		member := seedRequestUser(t, app, "transport-unavailable", "Hà")

		sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"))
		assert.Equal(t, http.StatusServiceUnavailable, sent.Code, sent.Body.String())
		assert.Equal(t, "ASSISTANT_UNAVAILABLE", decodeAuthResponse(t, sent).Code)
	})
}

// TestHarnessTransport_ReplicasShareTheWholeAnswerTurn proves every replica appends to one
// answer: the terminal replica has seen no text deltas, and tool args/end arrive elsewhere.
func TestHarnessTransport_ReplicasShareTheWholeAnswerTurn(t *testing.T) {
	browser, browserPoller := newRequestApp(t)
	browserPoller.stop()
	claimant := newReplicaApp(t, browser)
	poller := newFakePoller(t, claimant)
	middle := newReplicaApp(t, browser)
	terminal := newReplicaApp(t, browser)
	member := seedRequestUser(t, browser, "transport-replica-turn", "Kha")

	recorder := sendRequest(t, browser, member.token, member.tripID, runAgentInput("", "Câu hỏi"), func() {
		call := poller.next(t)
		require.Equal(t, http.StatusOK, poller.postEvents(t, call,
			runStarted(call.RunID),
			`{"type":"TEXT_MESSAGE_START","messageId":"answer","role":"assistant"}`,
			`{"type":"TEXT_MESSAGE_CONTENT","messageId":"answer","delta":"Xin "}`,
			`{"type":"TOOL_CALL_START","toolCallId":"call-shared","toolCallName":"faq"}`))
		require.Equal(t, http.StatusOK, (&fakePoller{app: middle}).postEvents(t, call,
			`{"type":"TEXT_MESSAGE_CONTENT","messageId":"answer","delta":"chào"}`,
			`{"type":"TOOL_CALL_ARGS","toolCallId":"call-shared","delta":"{\"q\":"}`,
			`{"type":"TOOL_CALL_ARGS","toolCallId":"call-shared","delta":"\"giữ\"}"}`,
			`{"type":"TEXT_MESSAGE_END","messageId":"answer"}`))
		// This replica has received no text delta and did not see the tool start or args.
		require.Equal(t, http.StatusOK, (&fakePoller{app: terminal}).postEvents(t, call,
			`{"type":"TOOL_CALL_END","toolCallId":"call-shared"}`, runFinished(call.RunID)))
	})
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	requestID := requestIDFromRunStarted(t, recorder)
	assert.Equal(t, "completed", waitForRequest(t, browser, member, requestID))
	var answer, args, toolStatus string
	require.NoError(t, browser.DB.Raw(`SELECT m.body, t.args::text, t.status
		FROM system_requests r JOIN messages m ON m.message_id = r.result_message_id
		JOIN tool_calls t ON t.message_id = m.message_id WHERE r.request_id = ?`, requestID).
		Row().Scan(&answer, &args, &toolStatus))
	assert.Equal(t, "Xin chào", answer, "deltas from different replicas form one answer")
	assert.JSONEq(t, `{"q":"giữ"}`, args, "argument deltas from another replica are not dropped")
	assert.Equal(t, "completed", toolStatus, "the terminal replica closes the same tool call")

	var answers, tools, terminalEvents int64
	require.NoError(t, browser.DB.Raw("SELECT count(*) FROM ai_messages WHERE message_id = ?", requestID+":answer").Scan(&answers).Error)
	require.NoError(t, browser.DB.Raw("SELECT count(*) FROM tool_calls WHERE message_id = ?", requestID+":answer").Scan(&tools).Error)
	for _, event := range events(t, recorder) {
		if event["type"] == "RUN_FINISHED" || event["type"] == "RUN_ERROR" {
			terminalEvents++
		}
	}
	assert.Equal(t, int64(1), answers, "one final AI answer is stored")
	assert.Equal(t, int64(1), tools, "one final tool call is stored")
	assert.Equal(t, int64(1), terminalEvents, "one terminal event reaches the browser")
}

// TestHarnessTransport_TwoReplicasShareOneRun proves the transport is stateless across api
// processes: one replica queues and streams a run, another hands it to the Harness and
// takes its events back, and the browser keeps watching on the first.
func TestHarnessTransport_TwoReplicasShareOneRun(t *testing.T) {
	first, firstPoller := newRequestApp(t)
	firstPoller.stop()
	second := newReplicaApp(t, first)
	// Replica one serves only the browser; replica two has the Harness, which claims there.
	poller := newFakePoller(t, second)
	member := seedRequestUser(t, first, "transport-replicas", "Inh")

	recorder := sendRequest(t, first, member.token, member.tripID, runAgentInput("", "Câu hỏi"), func() {
		call := poller.next(t)
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, "Chào bạn"))
	})

	types := make([]string, 0, 4)
	for _, event := range events(t, recorder) {
		types = append(types, event["type"].(string))
	}
	assert.Equal(t, []string{"RUN_STARTED", "TEXT_MESSAGE_START", "TEXT_MESSAGE_CONTENT", "TEXT_MESSAGE_END", "RUN_FINISHED"}, types,
		"the browser's replica sees the answer a second replica received")
	requestID := requestIDFromRunStarted(t, recorder)
	assert.Equal(t, "completed", waitForRequest(t, first, member, requestID))
	assert.Equal(t, "completed", waitForRequest(t, second, member, requestID), "both replicas read the same run")
}
