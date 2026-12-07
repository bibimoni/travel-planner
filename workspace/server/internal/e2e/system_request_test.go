package e2e

import (
	"context"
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
// cancel from a 410 or its status poll. Every UC-05-0007 flow is checked through that
// transport, with the fake poller and the real Postgres and Redis.

// TestUC_05_0007_Basic_SendPrivateRequestAndStreamAnswer is the basic flow:
// a member sends a private request, the answer streams while it is written,
// and the request ends hoàn tất with its answer stored.
func TestUC_05_0007_Basic_SendPrivateRequestAndStreamAnswer(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-basic", "An")

	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("ignored", "Hoàn Kiếm có gì đẹp?"),
		func() {
			call := poller.next(t)
			require.Equal(t, http.StatusOK, answerWith(t, poller, call, "Xin chào, mình giúp được gì?"))
		})

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Equal(t, "text/event-stream", recorder.Header().Get("Content-Type"))
	assert.Contains(t, recorder.Header().Get("Cache-Control"), "no-cache")
	requestID := requestIDFromRunStarted(t, recorder)
	assert.NotEqual(t, "ignored", requestID, "the run id is the server's own request id")

	var status, body, answer, aiStatus string
	require.NoError(t, app.DB.Raw("SELECT status::text, body FROM system_requests WHERE request_id = ?", requestID).
		Row().Scan(&status, &body))
	assert.Equal(t, "completed", status)
	assert.Equal(t, "Hoàn Kiếm có gì đẹp?", body)
	require.NoError(t, app.DB.Raw(`SELECT m.body, a.status::text FROM system_requests r
		JOIN messages m ON m.message_id = r.result_message_id
		JOIN ai_messages a ON a.message_id = m.message_id
		WHERE r.request_id = ?`, requestID).Row().Scan(&answer, &aiStatus))
	assert.Equal(t, "Xin chào, mình giúp được gì?", answer)
	assert.Equal(t, "completed", aiStatus)

	history := requestList(t, app, member)
	require.Len(t, history.Data.Requests, 1)
	assert.Equal(t, "completed", history.Data.Requests[0].Status)
	assert.Equal(t, "Xin chào, mình giúp được gì?", history.Data.Requests[0].Answer,
		"the sender reopens the chuyến đi and reads the answer again")
}

// TestUC_05_0007_Extra_EventsReachTheBrowserAsTheyArrive is the streaming rule: every AG-UI
// event of the run, in order, and one RUN_FINISHED at the end.
func TestUC_05_0007_Extra_EventsReachTheBrowserAsTheyArrive(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-stream", "Bích")

	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"), func() {
		call := poller.next(t)
		require.Equal(t, http.StatusOK, poller.postEvents(t, call,
			runStarted(call.RunID),
			`{"type":"STEP_STARTED","stepName":"thinking"}`,
			`{"type":"STEP_FINISHED","stepName":"thinking"}`,
			`{"type":"TEXT_MESSAGE_START","messageId":"answer","role":"assistant"}`,
			`{"type":"TEXT_MESSAGE_CONTENT","messageId":"answer","delta":"Hoàn Kiếm "}`,
			`{"type":"TEXT_MESSAGE_CONTENT","messageId":"answer","delta":"rất đẹp."}`,
			`{"type":"TEXT_MESSAGE_END","messageId":"answer"}`,
			runFinished(call.RunID)))
	})

	types := make([]string, 0, 8)
	for _, event := range events(t, recorder) {
		types = append(types, event["type"].(string))
	}
	assert.Equal(t, []string{
		"RUN_STARTED", "STEP_STARTED", "STEP_FINISHED", "TEXT_MESSAGE_START",
		"TEXT_MESSAGE_CONTENT", "TEXT_MESSAGE_CONTENT", "TEXT_MESSAGE_END", "RUN_FINISHED",
	}, types, "steps and deltas keep the order the Harness sent them in")
	var answer string
	require.NoError(t, app.DB.Raw(`SELECT m.body FROM system_requests r
		JOIN messages m ON m.message_id = r.result_message_id WHERE r.request_id = ?`,
		requestIDFromRunStarted(t, recorder)).Scan(&answer).Error)
	assert.Equal(t, "Hoàn Kiếm rất đẹp.", answer, "deltas are joined into one stored answer")
}

// TestUC_05_0007_Alternative_ClarifyingQuestionIsAnAnswer covers 3.1: when days, hours
// or budget are missing the assistant asks back, and that answer is stored like any other.
func TestUC_05_0007_Alternative_ClarifyingQuestionIsAnAnswer(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-clarify", "Bình")

	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Lên lịch Hoàn Kiếm giúp mình"),
		answered(t, poller, "Bạn đi mấy ngày, từ mấy giờ đến mấy giờ và ngân sách bao nhiêu?"))

	requestID := requestIDFromRunStarted(t, recorder)
	assert.Equal(t, "completed", waitForRequest(t, app, member, requestID))
	var answer string
	require.NoError(t, app.DB.Raw(`SELECT m.body FROM system_requests r
		JOIN messages m ON m.message_id = r.result_message_id WHERE r.request_id = ?`, requestID).Scan(&answer).Error)
	assert.Contains(t, answer, "mấy ngày", "a clarifying question is an answer, not an error")
}

// TestUC_05_0007_Alternative_FAQTool covers 3.3: the assistant calls the faq tool with
// the run token and quotes the help and policy pages, with their links.
func TestUC_05_0007_Alternative_FAQTool(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-faq", "Chi")

	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Giữ phương án thế nào?"), func() {
		call := poller.next(t)
		// The tool call is made the way the real Harness makes it: over HTTP, run token only.
		sections := callFAQTool(t, app, call.Token, "giữ phương án")
		require.Equal(t, http.StatusOK, poller.postEvents(t, call,
			runStarted(call.RunID),
			`{"type":"TOOL_CALL_START","toolCallId":"call-1","toolCallName":"faq"}`,
			`{"type":"TOOL_CALL_ARGS","toolCallId":"call-1","delta":"{\"q\":\"giữ phương án\"}"}`,
			`{"type":"TOOL_CALL_END","toolCallId":"call-1"}`,
			`{"type":"TEXT_MESSAGE_START","messageId":"answer","role":"assistant"}`,
			`{"type":"TEXT_MESSAGE_CONTENT","messageId":"answer","delta":`+quote(sections)+`}`,
			`{"type":"TEXT_MESSAGE_END","messageId":"answer"}`,
			runFinished(call.RunID)))
	})

	requestID := requestIDFromRunStarted(t, recorder)
	require.Equal(t, "completed", waitForRequest(t, app, member, requestID))
	var toolName, toolStatus, answer string
	require.NoError(t, app.DB.Raw(`SELECT t.tool_name, t.status FROM system_requests r
		JOIN tool_calls t ON t.message_id = r.result_message_id WHERE r.request_id = ?`, requestID).
		Row().Scan(&toolName, &toolStatus))
	assert.Equal(t, "faq", toolName)
	assert.Equal(t, "completed", toolStatus)
	require.NoError(t, app.DB.Raw(`SELECT m.body FROM system_requests r
		JOIN messages m ON m.message_id = r.result_message_id WHERE r.request_id = ?`, requestID).Scan(&answer).Error)
	assert.NotEmpty(t, answer, "the quoted pages reach the sender")
}

func TestUC_05_0007_Extra_FAQOutcomes(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-faq-outcomes", "Mai")

	for _, query := range []string{"", "?q=", "?q=%20%20"} {
		answer := callFAQDuringRun(t, app, poller, member, query)
		require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
		outcome := answer.outcome(t)
		assert.Equal(t, "needs_input", outcome.Status)
		require.Len(t, outcome.Missing, 1)
		assert.Equal(t, "q", outcome.Missing[0].Field)
		assert.Equal(t, "text", outcome.Missing[0].Type)
		assert.NotEmpty(t, outcome.Missing[0].Question)
	}

	answer := callFAQDuringRun(t, app, poller, member, "?q=khong-co-muc-nay")
	require.Equal(t, http.StatusOK, answer.status, answer.toolReply)
	outcome := answer.outcome(t)
	assert.Equal(t, "ok", outcome.Status)
	assert.NotNil(t, outcome.Entries)
	assert.Empty(t, outcome.Entries, "no match is an empty result, not HTTP 404")
}

// TestUC_05_0007_Alternative_RetryStartsANewRun covers 4.2: a failed request is retried
// on its original text, and the retry is its own run linked to the original.
func TestUC_05_0007_Alternative_RetryStartsANewRun(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-retry", "Dung")

	first := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Gợi ý 2 ngày Hoàn Kiếm"), func() {
		call := poller.next(t)
		require.Equal(t, http.StatusOK, poller.postEvents(t, call,
			runStarted(call.RunID), `{"type":"RUN_ERROR","message":"hết thời gian chờ"}`, runFinished(call.RunID)))
	})
	originalID := requestIDFromRunStarted(t, first)
	require.Equal(t, "failed", waitForRequest(t, app, member, originalID))

	// The retry answers with its own run's stream, exactly like a first send.
	retried := sendRequest(t, app, member.token, member.tripID, nil, answered(t, poller, "Đây là phương án 2 ngày."))
	require.Equal(t, http.StatusOK, retried.Code, retried.Body.String())
	retryID := requestIDFromRunStarted(t, retried)
	assert.NotEqual(t, originalID, retryID, "each retry is its own run")

	var retryOf, body string
	require.NoError(t, app.DB.Raw("SELECT retry_of_id, body FROM system_requests WHERE request_id = ?", retryID).
		Row().Scan(&retryOf, &body))
	assert.Equal(t, originalID, retryOf, "the retry points at the original")
	assert.Equal(t, "Gợi ý 2 ngày Hoàn Kiếm", body, "the retry keeps the original text")

	history := requestList(t, app, member)
	require.Len(t, history.Data.Requests, 2)
	assert.Equal(t, originalID, history.Data.Requests[1].RetryOfID)
	assert.Equal(t, "Đây là phương án 2 ngày.", history.Data.Requests[1].Answer)
}

// TestUC_05_0007_Exception_RetryRefusedUnlessFailedOrCancelled keeps the retry honest.
func TestUC_05_0007_Exception_RetryRefusedUnlessFailedOrCancelled(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-retry-refused", "Em")

	var requestID string
	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"), func() {
		call := poller.next(t)
		requestID = call.RunID
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, "Đã trả lời"))
	})
	require.Equal(t, "completed", waitForRequest(t, app, member, requestIDFromRunStarted(t, sent)))
	assert.NotEmpty(t, requestID)

	retried := authorizedJSON(t, app, member.token, http.MethodPost,
		"/api/v1/trips/"+member.tripID+"/system-requests/"+requestID+"/retry", nil)

	assert.Equal(t, http.StatusConflict, retried.Code, retried.Body.String())
	assert.Equal(t, "REQUEST_NOT_RETRYABLE", decodeAuthResponse(t, retried).Code)
}

// TestUC_05_0007_Exception_SessionExpired covers the expired-session exception:
// no request is accepted and nothing is stored.
func TestUC_05_0007_Exception_SessionExpired(t *testing.T) {
	app, _ := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-expired", "Phúc")

	unverified := sendRequest(t, app, "not-a-token", member.tripID, runAgentInput("", "Câu hỏi"))
	assert.Equal(t, http.StatusUnauthorized, unverified.Code)
	assert.Equal(t, "UNAUTHENTICATED", decodeAuthResponse(t, unverified).Code)

	_, _ = loginForTest(t, app, member.email)
	loggedOut, cookie := loginForTest(t, app, member.email)
	postJSON(t, app, http.MethodPost, "/api/v1/auth/logout", nil, cookie)
	again := sendRequest(t, app, loggedOut.Data.AccessToken, member.tripID, runAgentInput("", "Câu hỏi"))
	assert.Equal(t, http.StatusUnauthorized, again.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, again).Code)

	var count int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM system_requests").Scan(&count).Error)
	assert.Zero(t, count, "a refused request leaves nothing behind")
}

// TestUC_05_0007_Exception_RemovedMemberOrReadOnlyTrip covers the other step-2 exception:
// a removed member and an ended chuyến đi are both refused.
func TestUC_05_0007_Exception_RemovedMemberOrReadOnlyTrip(t *testing.T) {
	app, _ := newRequestApp(t)
	leader := seedRequestUser(t, app, "requests-removed", "Giang")
	removed := addTripMember(t, app, leader, "requests-removed-member", "Hà")
	require.NoError(t, app.DB.Exec(`UPDATE group_members SET left_at = joined_at
		WHERE group_id = ? AND user_id = ?`, leader.groupID, removed.id).Error)

	refused := sendRequest(t, app, removed.token, leader.tripID, runAgentInput("", "Câu hỏi"))
	assert.Equal(t, http.StatusNotFound, refused.Code, "a removed member no longer sees the chuyến đi")
	assert.Equal(t, "TRIP_NOT_FOUND", decodeAuthResponse(t, refused).Code)

	require.NoError(t, app.DB.Exec("UPDATE trips SET status = 'ended', ended_at = now() WHERE trip_id = ?", leader.tripID).Error)
	ended := sendRequest(t, app, leader.token, leader.tripID, runAgentInput("", "Câu hỏi"))
	assert.Equal(t, http.StatusConflict, ended.Code, ended.Body.String())
	assert.Equal(t, "TRIP_ENDED", decodeAuthResponse(t, ended).Code)

	var count int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM system_requests").Scan(&count).Error)
	assert.Zero(t, count)
}

// TestUC_05_0007_Exception_NonMemberCannotSendOrRead keeps private requests private (NFR-03).
func TestUC_05_0007_Exception_NonMemberCannotSendOrRead(t *testing.T) {
	app, _ := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-outsider", "Inh")
	outsider := seedRequestUser(t, app, "requests-outsider-2", "Kim")

	sent := sendRequest(t, app, outsider.token, member.tripID, runAgentInput("", "Câu hỏi"))
	assert.Equal(t, http.StatusNotFound, sent.Code)
	assert.Equal(t, "TRIP_NOT_FOUND", decodeAuthResponse(t, sent).Code)

	listed := authorizedJSON(t, app, outsider.token, http.MethodGet, "/api/v1/trips/"+member.tripID+"/system-requests", nil)
	assert.Equal(t, http.StatusNotFound, listed.Code, "an outsider must not learn that the trip exists")
}

// TestUC_05_0007_Exception_ErrorEndsTheRequestAsFailed covers the step-3 exception:
// a run that fails leaves the request lỗi with a readable message.
func TestUC_05_0007_Exception_ErrorEndsTheRequestAsFailed(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-failed", "Lan")

	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"), func() {
		call := poller.next(t)
		require.Equal(t, http.StatusOK, poller.postEvents(t, call,
			runStarted(call.RunID), `{"type":"RUN_ERROR","message":"máy chủ mô hình không trả lời"}`, runFinished(call.RunID)))
	})

	requestID := requestIDFromRunStarted(t, recorder)
	assert.Equal(t, "failed", waitForRequest(t, app, member, requestID))
	var reason string
	require.NoError(t, app.DB.Raw("SELECT coalesce(result->>'error', '') FROM system_requests WHERE request_id = ?", requestID).
		Scan(&reason).Error)
	assert.Contains(t, reason, "máy chủ mô hình", "the sender is told why the run failed")
}

// TestUC_05_0007_Exception_TimeoutEndsTheRequestAsFailed covers the step-3 exception for a
// Harness that claims a run and then goes quiet: the run's deadline must end the request
// as lỗi instead of letting it be marked hoàn tất with no answer.
func TestUC_05_0007_Exception_TimeoutEndsTheRequestAsFailed(t *testing.T) {
	app, poller := newRequestApp(t, func(c *config.Config) {
		c.Harness.Timeout = 2 * time.Second
	})
	member := seedRequestUser(t, app, "requests-timeout", "Tuyết")

	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi chậm"), func() {
		call := poller.next(t)
		require.Equal(t, http.StatusOK, poller.postEvents(t, call, runStarted(call.RunID)))
		// The Harness never answers again: no terminal event, then its deadline passes.
	})

	requestID := requestIDFromRunStarted(t, recorder)
	assert.Equal(t, "failed", waitForRequest(t, app, member, requestID),
		"a run the Harness never finished is lỗi, not hoàn tất")
	var reason string
	require.NoError(t, app.DB.Raw("SELECT coalesce(result->>'error', '') FROM system_requests WHERE request_id = ?", requestID).
		Scan(&reason).Error)
	assert.NotEmpty(t, reason, "the sender is told why the run failed")
	last := events(t, recorder)
	assert.Equal(t, "RUN_ERROR", last[len(last)-1]["type"], "the browser is told the run ran out of time")
}

// TestUC_05_0007_Exception_CancelMarksARunningRequestCancelled covers the last step-3
// exception: the sender cancels while the run is still going, and the request ends đã hủy.
func TestUC_05_0007_Exception_CancelMarksARunningRequestCancelled(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-cancel", "Minh")

	var requestID string
	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi dài"), func() {
		call := poller.next(t)
		requestID = call.RunID
		require.Equal(t, http.StatusOK, poller.postEvents(t, call,
			runStarted(call.RunID), `{"type":"TEXT_MESSAGE_START","messageId":"answer","role":"assistant"}`))

		cancelled := authorizedJSON(t, app, member.token, http.MethodPost,
			"/api/v1/trips/"+member.tripID+"/system-requests/"+requestID+"/cancel", nil)
		require.Equal(t, http.StatusOK, cancelled.Code, cancelled.Body.String())
		var cancelEnvelope requestEnvelope
		decodeTestJSON(t, cancelled, &cancelEnvelope)
		assert.Equal(t, "cancelled", cancelEnvelope.Data.Status)

		again := authorizedJSON(t, app, member.token, http.MethodPost,
			"/api/v1/trips/"+member.tripID+"/system-requests/"+requestID+"/cancel", nil)
		assert.Equal(t, http.StatusConflict, again.Code, again.Body.String())
		assert.Equal(t, "REQUEST_NOT_CANCELLABLE", decodeAuthResponse(t, again).Code)

		// The Harness learns the cancel from its next batch, and stops.
		assert.Equal(t, http.StatusGone, poller.postEvents(t, call,
			`{"type":"TEXT_MESSAGE_CONTENT","messageId":"answer","delta":"Đã trả lời xong"}`,
			`{"type":"TEXT_MESSAGE_END","messageId":"answer"}`, runFinished(call.RunID)))
	})

	assert.Equal(t, "cancelled", waitForRequest(t, app, member, requestID),
		"a cancel that arrived first ends the request đã hủy")
	streamed := events(t, recorder)
	last := streamed[len(streamed)-1]
	assert.Equal(t, "RUN_FINISHED", last["type"])
	assert.Equal(t, "cancelled", last["result"])

	// A run that returns after its cancel must not resurrect the answer: it is not
	// stored as a completed answer, and the request keeps the cancelled state.
	var answers int64
	require.NoError(t, app.DB.Raw(`SELECT count(*) FROM system_requests r
		JOIN ai_messages a ON a.message_id = r.result_message_id
		WHERE r.request_id = ? AND a.status = 'completed'`, requestID).Scan(&answers).Error)
	assert.Zero(t, answers, "a cancelled run does not produce a completed answer")
}

// TestUC_05_0007_Extra_CompletedResultIsNotLostToALateCancel covers the delivery rule of
// UC-05-0007 step 3: a result that finished before the cancel arrived is still delivered.
func TestUC_05_0007_Extra_CompletedResultIsNotLostToALateCancel(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-late-cancel", "Nga")

	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi nhanh"),
		answered(t, poller, "Xin chào, mình giúp được gì?"))
	requestID := requestIDFromRunStarted(t, recorder)
	require.Equal(t, "completed", waitForRequest(t, app, member, requestID))

	cancelled := authorizedJSON(t, app, member.token, http.MethodPost,
		"/api/v1/trips/"+member.tripID+"/system-requests/"+requestID+"/cancel", nil)
	assert.Equal(t, http.StatusConflict, cancelled.Code, "a finished request cannot be cancelled")
	assert.Equal(t, "REQUEST_NOT_CANCELLABLE", decodeAuthResponse(t, cancelled).Code)

	var status, answer string
	require.NoError(t, app.DB.Raw(`SELECT r.status::text, m.body FROM system_requests r
		JOIN messages m ON m.message_id = r.result_message_id WHERE r.request_id = ?`, requestID).
		Row().Scan(&status, &answer))
	assert.Equal(t, "completed", status, "the result stays delivered")
	assert.Equal(t, "Xin chào, mình giúp được gì?", answer)
}

// TestUC_05_0007_Extra_HistoryOnlyCarriesTheSendersOwnRequests keeps another member's
// private requests out of the run (NFR-04).
func TestUC_05_0007_Extra_HistoryOnlyCarriesTheSendersOwnRequests(t *testing.T) {
	app, poller := newRequestApp(t)
	leader := seedRequestUser(t, app, "requests-history", "Nam")
	member := addTripMember(t, app, leader, "requests-history-member", "Oanh")

	const leaderAnswer = "Câu trả lời riêng cho trưởng nhóm"
	sendRequest(t, app, leader.token, leader.tripID, runAgentInput("", "Bí mật của trưởng nhóm"),
		answered(t, poller, leaderAnswer))

	// A unique answer per run, so the history check can tell which answers came along.
	const firstAnswer = "Câu trả lời riêng của lượt đầu"
	sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi đầu của thành viên"),
		answered(t, poller, firstAnswer))

	var second harnessCall
	sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi thứ hai"), func() {
		second = poller.next(t)
		require.Equal(t, http.StatusOK, answerWith(t, poller, second, "Câu trả lời của lượt hai"))
	})

	history := historyOf(t, second)
	contents := make([]string, 0, len(history))
	for _, message := range history {
		contents = append(contents, message["content"].(string))
	}
	assert.NotContains(t, contents, "Bí mật của trưởng nhóm", "the leader's private request must never reach this run")
	assert.NotContains(t, contents, leaderAnswer, "nor the leader's answer")
	assert.Contains(t, contents, "Câu hỏi đầu của thành viên", "the sender's own earlier request is remembered")
	assert.Equal(t, "Câu hỏi thứ hai", contents[len(contents)-1])

	// The assistant's own earlier answer must be replayed, or every follow-up question
	// arrives with the model blind to what it already said.
	roles := make(map[string]string, len(history))
	for _, message := range history {
		roles[message["content"].(string)] = message["role"].(string)
	}
	assert.Equal(t, "assistant", roles[firstAnswer], "the sender's own earlier answer is replayed as assistant")
	assert.Equal(t, "user", roles["Câu hỏi đầu của thành viên"])

	leaderHistory := requestList(t, app, leader)
	assert.Len(t, leaderHistory.Data.Requests, 1, "the leader still sees only their own request")
}

// TestUC_05_0007_Extra_ClientDisconnectDoesNotCancelTheRun covers the delivery rule:
// the browser leaving does not stop the run and its result is still stored.
func TestUC_05_0007_Extra_ClientDisconnectDoesNotCancelTheRun(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-disconnect", "Quân")

	// The browser's own request is abandoned, which is what a hang-up looks like to Gin.
	browserCtx, hangUp := context.WithCancel(t.Context())
	var requestID string
	done := make(chan struct{})
	go func() {
		defer close(done)
		encoded, err := json.Marshal(runAgentInput("", "Câu hỏi dài"))
		require.NoError(t, err)
		request := httptest.NewRequest(http.MethodPost, "/api/v1/trips/"+member.tripID+"/system-requests",
			strings.NewReader(string(encoded))).WithContext(browserCtx)
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Authorization", "Bearer "+member.token)
		app.Handler.ServeHTTP(httptest.NewRecorder(), request)
	}()
	requestID = runIDOfPending(t, app, member)
	hangUp()
	<-done

	claimed := poller.next(t)
	require.Equal(t, requestID, claimed.RunID)
	require.Equal(t, http.StatusOK, answerWith(t, poller, claimed, "Kết quả sau khi rời trang"))
	assert.Equal(t, "completed", waitForRequest(t, app, member, requestID))
	var answer string
	require.NoError(t, app.DB.Raw(`SELECT m.body FROM system_requests r
		JOIN messages m ON m.message_id = r.result_message_id WHERE r.request_id = ?`, requestID).Scan(&answer).Error)
	assert.Equal(t, "Kết quả sau khi rời trang", answer)
}

// TestUC_05_0007_Basic_AddMemberTemporarily checks the temporary member endpoint the
// partial group needs until slice 2's lời mời lands.
func TestUC_05_0007_Basic_AddMemberTemporarily(t *testing.T) {
	app, _ := newRequestApp(t)
	leader := seedRequestUser(t, app, "requests-add", "Sơn")
	guest := seedFriendUser(t, app, "requests-add-guest", "Tâm")

	added := authorizedJSON(t, app, leader.token, http.MethodPost, "/api/v1/trips/"+leader.tripID+"/members",
		map[string]any{"email": guest.email})
	require.Equal(t, http.StatusCreated, added.Code, added.Body.String())
	var envelope requestEnvelope
	decodeTestJSON(t, added, &envelope)
	assert.Equal(t, guest.id, envelope.Data.UserID)
	assert.Equal(t, "member", envelope.Data.Role)

	trip := authorizedJSON(t, app, guest.token, http.MethodGet, "/api/v1/trips/"+leader.tripID, nil)
	require.Equal(t, http.StatusOK, trip.Code, trip.Body.String())
	var detail requestEnvelope
	decodeTestJSON(t, trip, &detail)
	assert.Equal(t, "member", detail.Data.Role, "the new member sees the trip and their own role")
	assert.Len(t, detail.Data.Members, 2)

	twice := authorizedJSON(t, app, leader.token, http.MethodPost, "/api/v1/trips/"+leader.tripID+"/members",
		map[string]any{"email": guest.email})
	assert.Equal(t, http.StatusConflict, twice.Code, "adding the same person twice is refused")
	assert.Equal(t, "CANNOT_ADD_MEMBER", decodeAuthResponse(t, twice).Code)

	byMember := authorizedJSON(t, app, guest.token, http.MethodPost, "/api/v1/trips/"+leader.tripID+"/members",
		map[string]any{"user_id": guest.id})
	assert.Equal(t, http.StatusForbidden, byMember.Code, "only the Trưởng nhóm adds members")
}

// TestUC_05_0007_Extra_ClientDisconnectDrainsAMuchLargerStream covers the case the first
// disconnect test could not: an answer written as far more events than the relay's buffer
// holds. Once the browser is gone nothing drains the relay, so it must not park forever on
// a full buffer and leave the request processing.
func TestUC_05_0007_Extra_ClientDisconnectDrainsAMuchLargerStream(t *testing.T) {
	app, poller := newRequestApp(t, func(c *config.Config) {
		// A short heartbeat keeps the stream loop responsive, so this test measures the
		// run, not the 25 s production heartbeat.
		c.Requests.HeartbeatInterval = 50 * time.Millisecond
	})
	member := seedRequestUser(t, app, "requests-disconnect-big", "Sinh")

	browserCtx, hangUp := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		encoded, err := json.Marshal(runAgentInput("", "Câu hỏi rất dài"))
		require.NoError(t, err)
		request := httptest.NewRequest(http.MethodPost, "/api/v1/trips/"+member.tripID+"/system-requests",
			strings.NewReader(string(encoded))).WithContext(browserCtx)
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Authorization", "Bearer "+member.token)
		app.Handler.ServeHTTP(httptest.NewRecorder(), request)
	}()
	requestID := runIDOfPending(t, app, member)
	hangUp()
	<-done

	claimed := poller.next(t)
	require.Equal(t, requestID, claimed.RunID)
	const deltas = 400 // materially more than harness.stream_buffer (64)
	for _, event := range strings.Split(manyDeltas("answer", deltas), "\n") {
		require.NotEqual(t, http.StatusGone, poller.postEvents(t, claimed, event), "the run is still open")
	}
	require.Equal(t, http.StatusOK, poller.postEvents(t, claimed, runFinished(claimed.RunID)))

	assert.Equal(t, "completed", waitForRequest(t, app, member, requestID))
	var stored string
	require.NoError(t, app.DB.Raw(`SELECT m.body FROM system_requests r
		JOIN messages m ON m.message_id = r.result_message_id WHERE r.request_id = ?`, requestID).Scan(&stored).Error)
	assert.Equal(t, deltas, strings.Count(stored, "chunk-"), "the whole answer is stored even with nobody reading")
}

// TestUC_05_0007_Exception_HarnessUnavailableLeavesTheRequestRetryable covers a run no
// Harness picked up: the sender is told, and the request can be retried on the same text.
func TestUC_05_0007_Exception_HarnessUnavailableLeavesTheRequestRetryable(t *testing.T) {
	app, poller := newRequestApp(t)
	poller.pause()
	member := seedRequestUser(t, app, "requests-refused", "Vân")
	// No Harness has polled in this window: the sender is told the assistant is missing.
	require.NoError(t, app.Redis.Del(t.Context(), "harness:liveness").Err())

	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"))
	assert.Equal(t, http.StatusServiceUnavailable, sent.Code, sent.Body.String())
	assert.Equal(t, "ASSISTANT_UNAVAILABLE", decodeAuthResponse(t, sent).Code)

	// A refused run still ends lỗi, so the sender can retry it on the same text.
	requests := requestList(t, app, member)
	require.Len(t, requests.Data.Requests, 1)
	assert.Equal(t, "failed", requests.Data.Requests[0].Status)
	poller.resume()
	retryable := authorizedJSON(t, app, member.token, http.MethodPost,
		"/api/v1/trips/"+member.tripID+"/system-requests/"+requests.Data.Requests[0].ID+"/retry", nil)
	require.Equal(t, http.StatusOK, retryable.Code, "a refused run is retryable")
}

// TestUC_05_0007_Extra_CancelStopsTheHarnessChild covers what a database write alone could
// not: the Harness on the other side of the transport stops working on a cancelled run.
func TestUC_05_0007_Extra_CancelStopsTheHarnessChild(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-cancel-upstream", "Yến")

	var claimed harnessCall
	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi dài"), func() {
		claimed = poller.next(t)
		require.Equal(t, http.StatusOK, poller.postEvents(t, claimed, runStarted(claimed.RunID)))
		// The status poll is how a quiet child reads its run; it keeps answering meanwhile.
		assert.Equal(t, http.StatusOK, poller.runStatus(t, claimed))

		cancelled := authorizedJSON(t, app, member.token, http.MethodPost,
			"/api/v1/trips/"+member.tripID+"/system-requests/"+claimed.RunID+"/cancel", nil)
		require.Equal(t, http.StatusOK, cancelled.Code, cancelled.Body.String())
	})
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	assert.Equal(t, http.StatusGone, poller.runStatus(t, claimed), "the Harness sees its own run end")
	assert.Equal(t, http.StatusGone, poller.postEvents(t, claimed, textMessage("answer", "quá muộn")),
		"and cannot post into it any more")
	assert.Equal(t, "cancelled", waitForRequest(t, app, member, claimed.RunID))
}

// TestUC_05_0007_Extra_ClientDisconnectKeepsTheHarnessRun is the counterpart: a browser
// leaving must never end the run, whose answer is still wanted.
func TestUC_05_0007_Extra_ClientDisconnectKeepsTheHarnessRun(t *testing.T) {
	app, poller := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-disconnect-upstream", "Zung")

	browserCtx, hangUp := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		encoded, err := json.Marshal(runAgentInput("", "Câu hỏi"))
		require.NoError(t, err)
		request := httptest.NewRequest(http.MethodPost, "/api/v1/trips/"+member.tripID+"/system-requests",
			strings.NewReader(string(encoded))).WithContext(browserCtx)
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Authorization", "Bearer "+member.token)
		app.Handler.ServeHTTP(httptest.NewRecorder(), request)
	}()
	requestID := runIDOfPending(t, app, member)
	claimed := poller.next(t)
	require.Equal(t, http.StatusOK, poller.postEvents(t, claimed, runStarted(claimed.RunID)))
	hangUp()
	<-done

	assert.Equal(t, http.StatusOK, poller.runStatus(t, claimed), "a browser hang-up is not a cancel")
	require.Equal(t, http.StatusOK, answerWith(t, poller, claimed, "Kết quả vẫn được lưu"))
	assert.Equal(t, "completed", waitForRequest(t, app, member, requestID))
}

// answerWith writes one complete assistant answer for a claimed run.
func answerWith(t *testing.T, poller *fakePoller, call harnessCall, text string) int {
	t.Helper()
	return poller.postEvents(t, call,
		runStarted(call.RunID),
		`{"type":"TEXT_MESSAGE_START","messageId":"answer","role":"assistant"}`,
		`{"type":"TEXT_MESSAGE_CONTENT","messageId":"answer","delta":`+quote(text)+`}`,
		`{"type":"TEXT_MESSAGE_END","messageId":"answer"}`,
		runFinished(call.RunID))
}
