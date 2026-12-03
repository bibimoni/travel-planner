package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

// TestUC_05_0007_Basic_SendPrivateRequestAndStreamAnswer is the basic flow:
// a member sends a private request, the answer streams while it is written,
// and the request ends hoàn tất with its answer stored.
func TestUC_05_0007_Basic_SendPrivateRequestAndStreamAnswer(t *testing.T) {
	app, _ := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-basic", "An")

	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("ignored", "Hoàn Kiếm có gì đẹp?"))

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Equal(t, "text/event-stream", recorder.Header().Get("Content-Type"))
	assert.Contains(t, recorder.Header().Get("Cache-Control"), "no-cache")
	types := make([]string, 0, 4)
	for _, event := range events(t, recorder) {
		types = append(types, event["type"].(string))
	}
	assert.Equal(t, []string{"RUN_STARTED", "TEXT_MESSAGE_START", "TEXT_MESSAGE_CONTENT", "TEXT_MESSAGE_END", "RUN_FINISHED"}, types,
		"every AG-UI event reaches the browser as it arrives")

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

// TestUC_05_0007_Alternative_ClarifyingQuestionIsAnAnswer covers 3.1: when days, hours
// or budget are missing the assistant asks back, and that answer is stored like any other.
func TestUC_05_0007_Alternative_ClarifyingQuestionIsAnAnswer(t *testing.T) {
	app, harness := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-clarify", "Bình")
	harness.setScript(func(ctx harnessContext) string {
		return runStarted(ctx.RunID) +
			textMessage("answer", "Bạn đi mấy ngày, từ mấy giờ đến mấy giờ và ngân sách bao nhiêu?") +
			runFinished(ctx.RunID)
	})

	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Lên lịch Hoàn Kiếm giúp mình"))

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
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
	app, harness := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-faq", "Chi")
	harness.setScript(func(ctx harnessContext) string {
		sections := callFAQTool(t, harness.app, ctx.Token, "giữ phương án")
		return runStarted(ctx.RunID) +
			`{"type":"TOOL_CALL_START","toolCallId":"call-1","toolCallName":"faq"}` + "\n" +
			`{"type":"TOOL_CALL_ARGS","toolCallId":"call-1","delta":"{\"q\":\"giữ phương án\"}"}` + "\n" +
			`{"type":"TOOL_CALL_END","toolCallId":"call-1"}` + "\n" +
			textMessage("answer", sections) +
			runFinished(ctx.RunID)
	})

	recorder := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Giữ phương án thế nào?"))
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	requestID := requestIDFromRunStarted(t, recorder)
	require.Equal(t, "completed", waitForRequest(t, app, member, requestID))

	var toolName, toolStatus string
	require.NoError(t, app.DB.Raw(`SELECT t.tool_name, t.status FROM system_requests r
		JOIN tool_calls t ON t.message_id = r.result_message_id WHERE r.request_id = ?`, requestID).
		Row().Scan(&toolName, &toolStatus))
	assert.Equal(t, "faq", toolName)
	assert.Equal(t, "completed", toolStatus)
}

// TestUC_05_0007_Alternative_RetryStartsANewRun covers 4.2: a failed request is retried
// on its original text, and the retry is its own run linked to the original.
func TestUC_05_0007_Alternative_RetryStartsANewRun(t *testing.T) {
	app, harness := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-retry", "Dung")
	harness.setScript(func(ctx harnessContext) string {
		return runStarted(ctx.RunID) + `{"type":"RUN_ERROR","message":"hết thời gian chờ"}` + "\n" + runFinished(ctx.RunID)
	})
	first := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Gợi ý 2 ngày Hoàn Kiếm"))
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	originalID := requestIDFromRunStarted(t, first)

	harness.setScript(func(ctx harnessContext) string {
		return runStarted(ctx.RunID) + textMessage("answer", "Đây là phương án 2 ngày.") + runFinished(ctx.RunID)
	})
	retried := authorizedJSON(t, app, member.token, http.MethodPost,
		"/api/v1/trips/"+member.tripID+"/system-requests/"+originalID+"/retry", nil)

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
}

// TestUC_05_0007_Exception_RetryRefusedUnlessFailedOrCancelled keeps the retry honest.
func TestUC_05_0007_Exception_RetryRefusedUnlessFailedOrCancelled(t *testing.T) {
	app, _ := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-retry-refused", "Em")
	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"))
	requestID := requestIDFromRunStarted(t, sent)
	require.Equal(t, "completed", waitForRequest(t, app, member, requestID))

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
	app, harness := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-failed", "Lan")
	harness.setScript(func(ctx harnessContext) string {
		return runStarted(ctx.RunID) + `{"type":"RUN_ERROR","message":"máy chủ mô hình không trả lời"}` + "\n" + runFinished(ctx.RunID)
	})

	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"))
	require.Equal(t, http.StatusOK, sent.Code, sent.Body.String())
	requestID := requestIDFromRunStarted(t, sent)

	assert.Equal(t, "failed", waitForRequest(t, app, member, requestID))
}

// TestUC_05_0007_Exception_TimeoutEndsTheRequestAsFailed covers the step-3 exception for a
// Harness that stops answering: the run's deadline must end the request as lỗi instead of
// letting it be marked hoàn tất with no answer.
func TestUC_05_0007_Exception_TimeoutEndsTheRequestAsFailed(t *testing.T) {
	app, harness := newRequestApp(t, func(c *config.Config) { c.Harness.Timeout = 300 * time.Millisecond })
	member := seedRequestUser(t, app, "requests-timeout", "Tuyết")
	// A Harness that accepts the run, writes nothing, and never closes.
	harness.setScript(func(ctx harnessContext) string {
		time.Sleep(3 * time.Second)
		return runStarted(ctx.RunID) + textMessage("answer", "quá muộn") + runFinished(ctx.RunID)
	})

	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi chậm"))
	require.Equal(t, http.StatusOK, sent.Code, sent.Body.String())
	// A stalled Harness emits nothing, so the run id comes from the request row.
	requestID := newestRequestID(t, app, member)

	assert.Equal(t, "failed", waitForRequest(t, app, member, requestID),
		"a run the Harness never finished is lỗi, not hoàn tất")
	var reason string
	require.NoError(t, app.DB.Raw("SELECT coalesce(result->>'error', '') FROM system_requests WHERE request_id = ?", requestID).
		Scan(&reason).Error)
	assert.NotEmpty(t, reason, "the sender is told why the run failed")
}

// TestUC_05_0007_Exception_CancelMarksARunningRequestCancelled covers the last step-3
// exception: the sender cancels while the run is still going, and the request ends đã hủy.
func TestUC_05_0007_Exception_CancelMarksARunningRequestCancelled(t *testing.T) {
	app, harness := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-cancel", "Minh")
	release := make(chan struct{})
	harness.setScript(func(ctx harnessContext) string {
		<-release
		return runStarted(ctx.RunID) + textMessage("answer", "Đã trả lời xong") + runFinished(ctx.RunID)
	})

	// The run stays open until the Harness is released, so the cancel arrives first.
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi dài")) }()
	requestID := runIDOfPending(t, app, member)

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

	close(release)
	<-done

	finished := waitForRequest(t, app, member, requestID)
	assert.Equal(t, "cancelled", finished, "a cancel that arrived first ends the request đã hủy")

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
	app, _ := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-late-cancel", "Nga")
	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi nhanh"))
	require.Equal(t, http.StatusOK, sent.Code, sent.Body.String())
	requestID := requestIDFromRunStarted(t, sent)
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
	app, harness := newRequestApp(t)
	leader := seedRequestUser(t, app, "requests-history", "Nam")
	member := addTripMember(t, app, leader, "requests-history-member", "Oanh")

	const leaderAnswer = "Câu trả lời riêng cho trưởng nhóm"
	harness.setScript(func(ctx harnessContext) string {
		return runStarted(ctx.RunID) + textMessage("answer", leaderAnswer) + runFinished(ctx.RunID)
	})
	leaderRun := sendRequest(t, app, leader.token, leader.tripID, runAgentInput("", "Bí mật của trưởng nhóm"))
	leaderRequest := requestIDFromRunStarted(t, leaderRun)
	require.Equal(t, "completed", waitForRequest(t, app, leader, leaderRequest))

	// A unique answer per run, so the history check can tell which answers came along.
	const firstAnswer = "Câu trả lời riêng của lượt đầu"
	harness.setScript(func(ctx harnessContext) string {
		return runStarted(ctx.RunID) + textMessage("answer", firstAnswer) + runFinished(ctx.RunID)
	})
	firstRun := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi đầu của thành viên"))
	firstRequest := requestIDFromRunStarted(t, firstRun)
	require.Equal(t, "completed", waitForRequest(t, app, member, firstRequest))

	harness.setScript(func(ctx harnessContext) string {
		return runStarted(ctx.RunID) + textMessage("answer", "Câu trả lời của lượt hai") + runFinished(ctx.RunID)
	})
	sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi thứ hai"))

	history := historyOf(t, harness)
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
	app, harness := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-disconnect", "Quân")
	release := make(chan struct{})
	harness.setScript(func(ctx harnessContext) string {
		<-release
		return runStarted(ctx.RunID) + textMessage("answer", "Kết quả sau khi rời trang") + runFinished(ctx.RunID)
	})

	// The browser leaves before the answer exists: the request must finish anyway.
	go func() { _ = sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi dài")) }()
	requestID := runIDOfPending(t, app, member)
	close(release)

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
	app, harness := newRequestApp(t, func(c *config.Config) {
		// A short heartbeat keeps the stream loop responsive, so this test measures the
		// run, not the 25 s production heartbeat.
		c.Requests.HeartbeatInterval = 50 * time.Millisecond
	})
	member := seedRequestUser(t, app, "requests-disconnect-big", "Sinh")

	release := make(chan struct{})
	const deltas = 400 // materially more than harness.stream_buffer (64)
	harness.setScript(func(ctx harnessContext) string {
		<-release
		return runStarted(ctx.RunID) + manyDeltas("answer", deltas) + runFinished(ctx.RunID)
	})

	// The browser leaves immediately: the request must still finish on its own.
	client := &disconnectingClient{started: make(chan struct{})}
	var requestID string
	go func() {
		requestID = runIDOfPending(t, app, member)
	}()
	go func() {
		_ = sendRequestThrough(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi rất dài"), client)
	}()
	<-client.started
	client.disconnect()
	for requestID == "" {
		requestID = runIDOfPending(t, app, member)
	}
	close(release)

	assert.Equal(t, "completed", waitForRequest(t, app, member, requestID))
	var answer string
	require.NoError(t, app.DB.Raw(`SELECT m.body FROM system_requests r
		JOIN messages m ON m.message_id = r.result_message_id WHERE r.request_id = ?`, requestID).Scan(&answer).Error)
	assert.Equal(t, deltas, strings.Count(answer, "chunk-"), "the whole answer is stored even with nobody reading")
}

// disconnectingClient is an http.ResponseWriter whose writes fail once the browser leaves.
type disconnectingClient struct {
	header    http.Header
	mutex     sync.Mutex
	gone      bool
	status    int
	started   chan struct{}
	startOnce sync.Once
}

func (c *disconnectingClient) Header() http.Header {
	if c.header == nil {
		c.header = make(http.Header)
	}
	return c.header
}

func (c *disconnectingClient) WriteHeader(status int) {
	c.mutex.Lock()
	c.status = status
	c.mutex.Unlock()
}

// Write reports the broken connection the way net/http does after a client hangs up.
func (c *disconnectingClient) Write(data []byte) (int, error) {
	// The browser is here for the first frame, then it is gone.
	c.startOnce.Do(func() { close(c.started) })
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.gone {
		return 0, http.ErrHandlerTimeout
	}
	return len(data), nil
}

func (c *disconnectingClient) Flush() {}

func (c *disconnectingClient) disconnect() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.gone = true
}

// sendRequestThrough posts a run and writes the SSE response into the given client, so a
// test can break the connection mid-stream.
func sendRequestThrough(t *testing.T, app *testApp, token, tripID string, body any, client *disconnectingClient) error {
	t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/trips/"+tripID+"/system-requests", strings.NewReader(string(encoded)))
	request.Header.Set(common.HeaderContentType, common.ContentTypeJSON)
	request.Header.Set(common.HeaderAuthorization, common.AuthorizationSchemeBearer+" "+token)
	app.Handler.ServeHTTP(client, request)
	return nil
}

// TestUC_05_0007_Exception_HarnessBusyAndUnavailable covers a Harness that refuses to run:
// a 503 is "busy" and any other non-200 is "unavailable", and both leave the request lỗi.
func TestUC_05_0007_Exception_HarnessBusyAndUnavailable(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		status   int
		wantCode string
	}{
		{name: "busy on 503", status: http.StatusServiceUnavailable, wantCode: "ASSISTANT_BUSY"},
		{name: "unavailable on 500", status: http.StatusInternalServerError, wantCode: "ASSISTANT_UNAVAILABLE"},
		{name: "unavailable on 401", status: http.StatusUnauthorized, wantCode: "ASSISTANT_UNAVAILABLE"},
	} {
		// Both codes are the unavailable kind, so the sender always sees 503 and can retry.
		t.Run(testCase.name, func(t *testing.T) {
			app, harness := newRequestApp(t)
			member := seedRequestUser(t, app, "requests-refused-"+strconv.Itoa(testCase.status), "Vân")
			harness.refuseStatus(testCase.status)

			sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"))
			assert.Equal(t, http.StatusServiceUnavailable, sent.Code, sent.Body.String())
			assert.Equal(t, testCase.wantCode, decodeAuthResponse(t, sent).Code)

			// A refused run still ends lỗi, so the sender can retry it on the same text.
			requests := requestList(t, app, member)
			require.Len(t, requests.Data.Requests, 1)
			assert.Equal(t, "failed", requests.Data.Requests[0].Status)
			retryable := authorizedJSON(t, app, member.token, http.MethodPost,
				"/api/v1/trips/"+member.tripID+"/system-requests/"+requests.Data.Requests[0].ID+"/retry", nil)
			require.NotEqual(t, http.StatusConflict, retryable.Code, "a refused run is retryable")
		})
	}
}

// TestUC_05_0007_Exception_CancelStopsTheHarnessRun covers what the earlier cancel test
// could not: cancelling wrote database state only, so the Harness kept working on a run
// nobody wanted until it finished or timed out.
func TestUC_05_0007_Exception_CancelStopsTheHarnessRun(t *testing.T) {
	app, harness := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-cancel-upstream", "Yến")
	closed := harness.watchUpstream()
	release := make(chan struct{})
	defer close(release)
	harness.setScript(func(ctx harnessContext) string {
		<-release // never answers on its own
		return runStarted(ctx.RunID) + textMessage("answer", "unused") + runFinished(ctx.RunID)
	})

	go func() { _ = sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi dài")) }()
	requestID := runIDOfPending(t, app, member)

	cancelled := authorizedJSON(t, app, member.token, http.MethodPost,
		"/api/v1/trips/"+member.tripID+"/system-requests/"+requestID+"/cancel", nil)
	require.Equal(t, http.StatusOK, cancelled.Code, cancelled.Body.String())

	select {
	case runID := <-closed:
		assert.Equal(t, requestID, runID, "the Harness sees its own run end")
	case <-time.After(3 * time.Second):
		t.Fatal("cancelling the request did not stop the upstream Harness run")
	}
	assert.Equal(t, "cancelled", waitForRequest(t, app, member, requestID))
}

// TestUC_05_0007_Extra_ClientDisconnectKeepsTheHarnessRun is the counterpart: a browser
// leaving must never cancel the upstream run, whose answer is still wanted.
func TestUC_05_0007_Extra_ClientDisconnectKeepsTheHarnessRun(t *testing.T) {
	app, harness := newRequestApp(t)
	member := seedRequestUser(t, app, "requests-disconnect-upstream", "Zung")
	closed := harness.watchUpstream()
	release := make(chan struct{})
	answered := make(chan struct{})
	harness.setScript(func(ctx harnessContext) string {
		<-release
		defer close(answered)
		return runStarted(ctx.RunID) + textMessage("answer", "Kết quả vẫn được lưu") + runFinished(ctx.RunID)
	})

	// The browser's own request is cancelled, which is what a hang-up looks like to Gin.
	browserCtx, hangUp := context.WithCancel(context.Background())
	go func() {
		_ = sendRequestWithContext(t, browserCtx, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"))
	}()
	requestID := runIDOfPending(t, app, member)
	hangUp()

	close(release)
	<-answered
	assert.Equal(t, "completed", waitForRequest(t, app, member, requestID))
	select {
	case runID := <-closed:
		t.Fatalf("a browser disconnect cancelled upstream run %s", runID)
	default:
	}
}
