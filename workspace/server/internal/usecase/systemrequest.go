package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type SystemRequestUsecase interface {
	Send(ctx context.Context, in *SendRequestInput) (*RequestStream, error)
	Cancel(ctx context.Context, in *CancelRequestInput) (*CancelRequestOutput, error)
	Retry(ctx context.Context, in *RetryRequestInput) (*RetryRequestOutput, error)
	List(ctx context.Context, in *ListRequestsInput) (*ListRequestsOutput, error)
	// Claim is the Harness asking for work: it long-polls the queue and answers nothing
	// when it is empty, so a free Harness keeps asking and a busy one stops.
	Claim(ctx context.Context) (*ClaimOutput, error)
	// ReportEvents stores one posted batch of a run's AG-UI events.
	ReportEvents(ctx context.Context, in *EventsInput) error
	// RunStatus tells the Harness whether its run is still worth working on.
	RunStatus(ctx context.Context, in *RunStatusInput) (*RunStatusOutput, error)
}

type (
	// SendRequestInput carries the AG-UI RunAgentInput exactly as the client sent it.
	SendRequestInput struct {
		UserID string
		TripID string
		Body   []byte
	}

	CancelRequestInput struct {
		UserID    string
		TripID    string
		RequestID string
	}

	RetryRequestInput struct {
		UserID    string
		TripID    string
		RequestID string
	}

	ListRequestsInput struct {
		UserID string
		TripID string
		Page   int
		Size   int
	}

	CancelRequestOutput struct{ Request model.SystemRequest }

	RetryRequestOutput struct {
		Stream  *RequestStream
		Request model.SystemRequest
	}

	ListRequestsOutput struct {
		Requests []model.SystemRequest
		Page     int
		PageSize int
	}

	// ClaimOutput is one claimed run, or a nil Message when nothing came.
	ClaimOutput struct {
		Message *service.RunMessage
	}

	EventsInput struct {
		Run       model.RunPrincipal
		RequestID string
		Body      []byte
	}

	RunStatusInput struct {
		Run       model.RunPrincipal
		RequestID string
	}

	RunStatusOutput struct {
		Status model.RequestStatus
	}
)

// RequestStream is one run's live output. ClientGone tells the run the browser left, so
// it keeps collecting the answer without waiting for a reader that will never come back.
type RequestStream struct {
	Events     <-chan []byte
	ClientGone func()
}

// SystemRequestConfig keeps the limits in config, not in the code.
type SystemRequestConfig struct {
	ToolNames   []string
	DefaultPage int
	MaxPageSize int
	// StreamBuffer holds relayed events between the Harness and the browser.
	StreamBuffer       int
	RunTimeout         time.Duration
	Context            ContextConfig
	DefaultDestination string
	SystemPrompt       string
}

type systemRequestUsecase struct {
	requests  service.SystemRequestService
	trips     service.TripService
	members   service.MemberService
	plans     service.PlanService
	places    service.PlaceService
	outlines  service.OutlineService
	harness   service.HarnessService
	journal   service.EventJournal
	runTokens service.RunTokenService
	config    SystemRequestConfig
	// stopped cancels every background step of a run when the process shuts down.
	stopped context.Context
}

func NewSystemRequestUsecase(
	requests service.SystemRequestService,
	trips service.TripService,
	members service.MemberService,
	plans service.PlanService,
	places service.PlaceService,
	outlines service.OutlineService,
	harness service.HarnessService,
	journal service.EventJournal,
	runTokens service.RunTokenService,
	config SystemRequestConfig,
	// lifetime bounds a run's background steps, so a shutdown stops them instead of
	// letting a deadline write to a database that is already closed.
	lifetime context.Context,
) SystemRequestUsecase {
	if lifetime == nil {
		lifetime = context.Background()
	}
	return &systemRequestUsecase{
		requests: requests, trips: trips, members: members, plans: plans, places: places, outlines: outlines,
		harness: harness, journal: journal, runTokens: runTokens, config: config, stopped: lifetime,
	}
}

// WithLifetime ties the runs' background steps to the process's own lifetime, so a
// shutdown stops timers instead of letting them write to a closed database.
func (u *systemRequestUsecase) WithLifetime(ctx context.Context) SystemRequestUsecase {
	u.stopped = ctx
	return u
}

// Send stores the private request, queues the run for the Harness and relays its AG-UI
// events. The browser subscribes before the run is queued, so no event can be missed.
func (u *systemRequestUsecase) Send(ctx context.Context, in *SendRequestInput) (*RequestStream, error) {
	var body struct {
		Messages []model.InputMessage `json:"messages"`
		Answer   *struct {
			ToolCallID string         `json:"tool_call_id"`
			Answers    map[string]any `json:"answers"`
		} `json:"answer"`
	}
	decoder := json.NewDecoder(bytes.NewReader(in.Body))
	decoder.UseNumber()
	if err := decoder.Decode(&body); err != nil {
		return nil, fmt.Errorf("%w: %w", model.ErrMalformed, err)
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		return nil, model.ErrMalformed
	}
	if body.Answer != nil && len(body.Messages) > 0 {
		return nil, model.InvalidFields{"messages": model.RuleNotAllowed}
	}
	asked := ""
	if body.Answer == nil {
		var err error
		asked, err = model.NewSystemRequestDraft(body.Messages)
		if err != nil {
			return nil, err
		}
	}
	trip, err := u.writableTrip(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	previous, err := u.requests.ListBySender(ctx, trip.ConversationID, in.UserID)
	if err != nil {
		return nil, err
	}

	var closed *questionCompletion
	if body.Answer != nil {
		if body.Answer.ToolCallID == "" {
			return nil, model.InvalidFields{"answer.tool_call_id": model.RuleRequired}
		}
		closed, err = answeredQuestion(previous, body.Answer.ToolCallID, body.Answer.Answers)
		if err != nil {
			return nil, err
		}
		asked = closed.resultJSON()
	} else if request, toolCallID, open := latestOpenQuestion(previous); open {
		closed, err = skippedQuestion(request, toolCallID)
		if err != nil {
			return nil, err
		}
	}
	// The sender's own history is rebuilt here, never taken from the client: another
	// member's private requests and fields must never reach this run.
	previous = ownHistory(previous, in.UserID)
	summary, err := u.requests.ContextSummary(ctx, trip.ConversationID, in.UserID)
	if err != nil {
		return nil, err
	}
	tripBlock, err := u.tripBlock(ctx, trip, in.UserID, previous)
	if err != nil {
		return nil, err
	}
	built := buildRequestContext(u.config.SystemPrompt, tripBlock, previous, closed, asked, body.Answer == nil, summary, u.config.Context)
	if built.OverLimit {
		return nil, model.InvalidFields{"messages": model.RuleTooLong}
	}
	var request model.SystemRequest
	if closed != nil {
		request, err = u.requests.CreateAnswer(ctx, in.UserID, trip.ConversationID, asked, built.Input, built.Run, service.CloseQuestionParams{
			RequestID: closed.requestID, ToolCallID: closed.toolCallID,
			Result: closed.resultJSON(), Status: closed.status,
		})
	} else {
		request, err = u.requests.Create(ctx, in.UserID, trip.ConversationID, "", asked, built.Input, built.Run)
	}
	if err != nil {
		return nil, err
	}
	return u.run(ctx, request, in.UserID, trip, tripBlock)
}

func (u *systemRequestUsecase) run(ctx context.Context, request model.SystemRequest, userID string, trip model.Trip, tripBlock string) (*RequestStream, error) {
	token, err := u.runTokens.Sign(ctx, service.RunToken{
		RequestID: request.ID, UserID: userID, TripID: trip.ID, Tools: u.config.ToolNames,
	})
	if err != nil {
		u.fail(ctx, request.ID, "")
		return nil, model.ErrAssistantUnavailable
	}
	// The run has its own lifetime: a browser leaving never cancels claiming or answering.
	runCtx, stopRun := context.WithCancel(u.stopped)
	live, err := u.harness.Subscribe(runCtx, request.ID)
	if err != nil {
		stopRun()
		u.fail(ctx, request.ID, "")
		return nil, model.ErrAssistantUnavailable
	}
	events := make(chan []byte, u.config.StreamBuffer)
	gone := make(chan struct{})
	var once sync.Once
	clientGone := func() { once.Do(func() { close(gone) }) }
	go u.relay(runCtx, stopRun, request, live, events, gone)
	go func() {
		select {
		case <-ctx.Done():
			clientGone()
		case <-runCtx.Done():
		}
	}()

	deadline := time.Now().Add(u.config.RunTimeout)
	if err := u.harness.Queue(runCtx, service.RunMessage{
		RunID: request.ID, RunToken: token, Input: u.runBody(request, tripBlock), Deadline: deadline,
	}); err != nil {
		logger.Get(ctx).Error().Err(err).Msg("queue system request run")
		stopRun()
		u.fail(ctx, request.ID, "")
		return nil, model.ErrAssistantUnavailable
	}
	go u.harness.Await(runCtx, request.ID, deadline, func(context.Context) {
		u.expire(request.ID, RelayTimeoutReason)
	})

	// Busy versus unavailable is decided only after the configured claim timeout. In
	// particular, the sender never claims on the Harness's behalf or borrows its request
	// context for queue work, which used to cancel the real poller.
	claimed, claimErr := u.harness.WaitClaim(u.stopped, request.ID)
	if claimErr != nil || !claimed {
		failure := model.ErrAssistantBusy
		if claimErr != nil || !u.harness.Alive(context.WithoutCancel(ctx)) {
			failure = model.ErrAssistantUnavailable
		}
		if err := u.harness.Discard(context.WithoutCancel(ctx), request.ID); err != nil {
			logger.Get(ctx).Error().Err(err).Msg("discard unclaimed system request")
		}
		stopRun()
		u.fail(context.WithoutCancel(ctx), request.ID, failure.Error())
		return nil, failure
	}
	return &RequestStream{Events: events, ClientGone: clientGone}, nil
}

// runBody is the AG-UI RunAgentInput the Harness receives: the stored history, and the
// run and thread ids the client already used.
func (u *systemRequestUsecase) runBody(request model.SystemRequest, tripBlock string) []byte {
	messages := append([]model.InputMessage{}, request.RunContext.Recent...)
	messages = append(messages, request.RunContext.NewTurn...)
	payload := map[string]any{
		"threadId": request.ConversationID, "runId": request.ID, "state": map[string]any{},
		"messages": messages, "tools": u.config.ToolNames, "context": []any{},
		"forwardedProps": map[string]any{}, "trip_context": tripBlock,
		"max_input_tokens": u.config.Context.MaxInputTokens,
	}
	if request.RunContext.Summary != "" {
		payload["context_summary"] = request.RunContext.Summary
	}
	if len(request.RunContext.Fold) > 0 {
		payload["previous_summary"] = request.RunContext.Summary
		payload["context_summary_revision"] = request.RunContext.SummaryRevision
		payload["fold"] = request.RunContext.Fold
		payload["recent"] = request.RunContext.Recent
		payload["last_folded_request_id"] = request.RunContext.LastFoldedRequestID
		payload["summary_max_tokens"] = u.config.Context.SummaryMaxTokens
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return []byte("{}")
	}
	return body
}

// relay forwards a run's events to the browser. Once the browser has left it keeps
// reading, because the run keeps arriving through the same channel and the events still
// have to be stored; that is also when the stream ends for the browser.
func (u *systemRequestUsecase) relay(ctx context.Context, stop context.CancelFunc, request model.SystemRequest, in <-chan []byte, out chan<- []byte, gone <-chan struct{}) {
	defer close(out)
	defer stop()
	clientGone := false
	for event := range in {
		if isTerminal(event) {
			// ReportEvents owns persistence; this replica may own only the browser.
			_ = u.harness.Release(context.WithoutCancel(ctx), request.ID)
			if !clientGone {
				select {
				case out <- event:
				case <-ctx.Done():
				}
			}
			return
		}
		if clientGone {
			continue
		}
		select {
		case out <- event:
		case <-gone:
			// The browser left: stop waiting on its buffer, never on the run.
			clientGone = true
		case <-ctx.Done():
			return
		}
	}
}

// RelayTimeoutReason is what the sender is told when the run outlived its deadline.
const RelayTimeoutReason = "The assistant ran out of time."

// isTerminal reports whether an event ends the run for the browser.
func isTerminal(event []byte) bool {
	switch service.EventType(event) {
	case "RUN_FINISHED", "RUN_ERROR":
		return true
	}
	return false
}

// answerTurn accumulates one run's answer text, tool calls and failure as its events arrive.
type answerTurn struct {
	request         model.SystemRequest
	answer          string
	failure         string
	finished        bool
	pendingQuestion string
	toolCalls       []service.ToolCallRecord
}

func (t *answerTurn) collect(event []byte) {
	switch service.EventType(event) {
	case "RUN_ERROR":
		var payload struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(event, &payload)
		t.failure = payload.Message
		t.finished = true
	case "RUN_FINISHED":
		t.finished = true
	case "TEXT_MESSAGE_CONTENT":
		var payload struct {
			Delta string `json:"delta"`
		}
		_ = json.Unmarshal(event, &payload)
		t.answer += payload.Delta
	case "TOOL_CALL_START":
		var payload struct {
			ToolCallID string `json:"toolCallId"`
			ToolName   string `json:"toolCallName"`
		}
		_ = json.Unmarshal(event, &payload)
		if payload.ToolCallID != "" {
			t.toolCalls = append(t.toolCalls, service.ToolCallRecord{
				ID: payload.ToolCallID, Name: payload.ToolName, Status: "started",
			})
		}
	case "TOOL_CALL_ARGS":
		var payload struct {
			ToolCallID string `json:"toolCallId"`
			Delta      string `json:"delta"`
		}
		_ = json.Unmarshal(event, &payload)
		if call := t.find(payload.ToolCallID); call != nil {
			call.Args = append(call.Args, payload.Delta...)
		}
	case "TOOL_CALL_END":
		var payload struct {
			ToolCallID string `json:"toolCallId"`
		}
		_ = json.Unmarshal(event, &payload)
		if call := t.find(payload.ToolCallID); call != nil && call.Status == "started" {
			call.Status = "completed"
			if call.Name == "ask_user" && !t.asksGinForm() {
				t.pendingQuestion = call.ID
			}
		}
	case "TOOL_CALL_RESULT":
		var payload struct {
			ToolCallID string `json:"toolCallId"`
			Content    string `json:"content"`
		}
		_ = json.Unmarshal(event, &payload)
		if call := t.find(payload.ToolCallID); call != nil {
			call.Result = payload.Content
			if slices.Contains(formTools, call.Name) {
				t.askForm(call)
			}
		}
	}
}

// formTools are the tools whose result may carry a form of Gin's own.
var formTools = []string{"suggest_itinerary", "draft_trip"}

// ginFormSuffix marks the ask_user question Gin issues for such a form.
const ginFormSuffix = "-form"

// askForm turns a review form in a tool result into the run's pending
// ask_user question. The Harness pauses the run on that result, so the sender gets Gin's
// own form, prefilled values included, instead of a copy the model retyped.
func (t *answerTurn) askForm(call *service.ToolCallRecord) {
	var result struct {
		Form json.RawMessage `json:"form"`
	}
	if json.Unmarshal([]byte(call.Result), &result) != nil ||
		len(result.Form) == 0 || string(result.Form) == "null" {
		return
	}
	id := call.ID + ginFormSuffix
	t.toolCalls = append(t.toolCalls, service.ToolCallRecord{
		ID: id, Name: "ask_user", Args: result.Form, Result: `{"status":"pending"}`, Status: "completed",
	})
	t.pendingQuestion = id
}

// asksGinForm reports whether this run already asks Gin's own review form. A model that
// still retypes the form afterwards must not replace it with a copy that lost its values.
func (t *answerTurn) asksGinForm() bool {
	return strings.HasSuffix(t.pendingQuestion, ginFormSuffix)
}

func (t *answerTurn) find(toolCallID string) *service.ToolCallRecord {
	for i := range t.toolCalls {
		if t.toolCalls[i].ID == toolCallID {
			return &t.toolCalls[i]
		}
	}
	return nil
}

// complete stores the answer and the terminal status. A cancel that arrived first wins:
// the result only lands while the request is still processing, so a run that finished
// before the cancel still delivers its answer.
func (u *systemRequestUsecase) complete(ctx context.Context, request model.SystemRequest, turn *answerTurn) bool {
	if turn.answer != "" || len(turn.toolCalls) > 0 {
		err := u.requests.SaveAnswer(ctx, service.AnswerTurn{
			RequestID: request.ID, SenderID: request.SenderID, Asked: request.Body,
			Answer: turn.answer, ToolCalls: turn.toolCalls,
		})
		if err != nil {
			logger.Get(ctx).Error().Err(err).Msg("store system request answer")
			turn.failure = "The assistant's answer could not be stored."
		}
	}
	status, answerStatus := model.RequestCompleted, model.AIMessageCompleted
	failure := turn.failure
	pendingQuestion := turn.pendingQuestion
	if failure != "" {
		// A run error leaves the request lỗi, with the reason the sender may see.
		status, answerStatus, failure = model.RequestFailed, model.AIMessageFailed, turn.failure
		pendingQuestion = ""
	}
	finished, err := u.requests.Finish(ctx, service.FinishRequestParams{
		ID: request.ID, Status: status, AnswerStatus: answerStatus, Failure: failure,
		PendingQuestion: pendingQuestion,
	})
	if err != nil {
		logger.Get(ctx).Error().Err(err).Msg("finish system request")
		return false
	}
	if !finished {
		logger.Get(ctx).Info().Str("request_id", request.ID).Msg("run finished after the request was cancelled")
	}
	return finished
}

// Claim hands one queued run to the Harness, with the token that run must report back.
func (u *systemRequestUsecase) Claim(ctx context.Context) (*ClaimOutput, error) {
	message, ok, err := u.harness.Claim(ctx)
	if err != nil {
		// A Harness that hung up has nowhere to receive an error; its next poll retries.
		if errors.Is(err, context.Canceled) && ctx.Err() != nil {
			return &ClaimOutput{}, nil
		}
		logger.Get(ctx).Error().Err(err).Msg("claim harness run")
		return nil, err
	}
	if !ok {
		return &ClaimOutput{}, nil
	}
	open, err := u.requests.StatusIn(ctx, message.RunID, model.RequestProcessing)
	if err != nil {
		_ = u.harness.Release(context.WithoutCancel(ctx), message.RunID)
		return nil, err
	}
	if !open || !time.Now().Before(message.Deadline) {
		// A cancel/timeout can race a blocked claim. Never hand out that stale run.
		if err := u.harness.Release(ctx, message.RunID); err != nil {
			return nil, err
		}
		return &ClaimOutput{}, nil
	}
	// The claiming replica also guards the deadline in case the browser's replica stops.
	go u.harness.Await(u.stopped, message.RunID, message.Deadline, func(context.Context) {
		u.expire(message.RunID, RelayTimeoutReason)
	})
	return &ClaimOutput{Message: &message}, nil
}

// ReportEvents stores a posted batch. The run token already proved the run is processing
// and belongs to this sender in this chuyến đi, so nothing here trusts the body for that.
func (u *systemRequestUsecase) ReportEvents(ctx context.Context, in *EventsInput) error {
	events, err := service.DecodeRunEvents(in.Body)
	if err != nil {
		return model.ErrMalformed
	}
	// A run that stopped processing takes no more events: the Harness reads this as "kill
	// the child", so a cancelled or timed-out run never writes after its terminal state.
	open, err := u.requests.OpenFor(ctx, in.RequestID, in.Run.UserID, in.Run.TripID)
	if err != nil {
		return err
	}
	if !open {
		return model.ErrRunGone
	}
	terminal := false
	for _, event := range events {
		terminal = terminal || isTerminal(event)
	}
	accepted, history, err := u.journal.Append(ctx, in.RequestID, events, terminal)
	if err != nil {
		return err
	}
	if !accepted {
		return nil
	}
	for _, event := range events {
		if service.EventType(event) == "CUSTOM" {
			if err := u.storeContextSummary(ctx, in, event); err != nil {
				return err
			}
		}
	}
	if !terminal {
		// Nonterminal fanout happened in the journal's atomic append. A batch that lost
		// the terminal race is already represented by the winner and must not be repeated.
		return nil
	}
	turn, err := u.turn(in.Run, in.RequestID)
	if err != nil {
		return err
	}
	for _, event := range history {
		turn.collect(event)
	}
	// Finish before publishing the terminal event, so a cancel caused by seeing that
	// event cannot steal a result that already arrived.
	if !u.complete(ctx, turn.request, turn) {
		_ = u.harness.Release(context.WithoutCancel(ctx), in.RequestID)
		return nil
	}
	_ = u.harness.Release(context.WithoutCancel(ctx), in.RequestID)
	if err := u.harness.Deliver(ctx, in.RequestID, events); err != nil {
		logger.Get(ctx).Error().Err(err).Msg("publish run events")
	}
	return nil
}

func (u *systemRequestUsecase) storeContextSummary(ctx context.Context, in *EventsInput, event []byte) error {
	var custom struct {
		Name  string `json:"name"`
		Value struct {
			Summary             string `json:"summary"`
			LastFoldedRequestID string `json:"last_folded_request_id"`
			BaseRevision        int64  `json:"base_revision"`
		} `json:"value"`
	}
	if err := json.Unmarshal(event, &custom); err != nil || custom.Name != "context_summary" {
		return nil
	}
	request, err := u.requests.Get(ctx, in.RequestID, in.Run.UserID)
	if err != nil {
		return err
	}
	if custom.Value.Summary == "" || custom.Value.LastFoldedRequestID == "" ||
		len(request.RunContext.Fold) == 0 ||
		custom.Value.LastFoldedRequestID != request.RunContext.LastFoldedRequestID ||
		custom.Value.BaseRevision != request.RunContext.SummaryRevision {
		return fmt.Errorf("context_summary does not match run %s", in.RequestID)
	}
	_, err = u.requests.StoreContextSummary(ctx, service.StoreContextSummaryParams{
		ConversationID: request.ConversationID, SenderID: request.SenderID,
		Summary: custom.Value.Summary, BaseRevision: custom.Value.BaseRevision,
		LastFoldedRequestID: custom.Value.LastFoldedRequestID,
	})
	return err
}

// RunStatus answers the Harness's cancel poll: only "still processing" keeps a child alive.
func (u *systemRequestUsecase) RunStatus(ctx context.Context, in *RunStatusInput) (*RunStatusOutput, error) {
	open, err := u.requests.OpenFor(ctx, in.RequestID, in.Run.UserID, in.Run.TripID)
	if err != nil {
		return nil, err
	}
	if !open {
		// Gone, not Unauthorized: a running Harness reads this as "kill the child".
		return nil, model.ErrRunGone
	}
	return &RunStatusOutput{Status: model.RequestProcessing}, nil
}

// turn verifies the run token before attaching the shared journal to its stored request.
func (u *systemRequestUsecase) turn(run model.RunPrincipal, requestID string) (*answerTurn, error) {
	if requestID != run.RequestID {
		return nil, model.ErrAgentRunTokenInvalid
	}
	request, err := u.requests.Get(context.WithoutCancel(context.Background()), requestID, run.UserID)
	if err != nil {
		return nil, err
	}
	return &answerTurn{request: request}, nil
}

// expire ends a run the Harness never finished, unless it already finished.
func (u *systemRequestUsecase) expire(requestID, reason string) {
	// The run's deadline can pass long after the process stopped serving; a shutdown must
	// not turn into a database write.
	ctx := context.Background()
	if u.stopped != nil && u.stopped.Err() != nil {
		return
	}
	owned, history, err := u.journal.Close(ctx, requestID)
	if err != nil {
		logger.Get(ctx).Error().Err(err).Str("request_id", requestID).Msg("close expired run journal")
		return
	}
	if !owned {
		// A terminal poster may have crashed after reserving its batch but before writing
		// Postgres. The deadline still closes that row; if it won earlier, this is a no-op.
		closed, err := u.requests.Finish(ctx, service.FinishRequestParams{
			ID: requestID, Status: model.RequestFailed, AnswerStatus: model.AIMessageFailed, Failure: reason,
		})
		if err != nil {
			logger.Get(ctx).Error().Err(err).Str("request_id", requestID).Msg("expire reserved system request")
			return
		}
		if !closed {
			return
		}
		_ = u.harness.Release(ctx, requestID)
		failureEvent, _ := json.Marshal(map[string]string{"type": "RUN_ERROR", "runId": requestID, "message": reason})
		if err := u.harness.Deliver(ctx, requestID, [][]byte{failureEvent}); err != nil {
			logger.Get(ctx).Error().Err(err).Msg("publish reserved run failure")
		}
		return
	}
	request, err := u.requests.GetRun(ctx, requestID)
	if err != nil {
		logger.Get(ctx).Error().Err(err).Str("request_id", requestID).Msg("read expired system request")
		return
	}
	turn := &answerTurn{request: request, failure: reason, finished: true}
	for _, event := range history {
		turn.collect(event)
	}
	turn.failure, turn.finished = reason, true
	closed := u.complete(ctx, request, turn)
	_ = u.harness.Release(ctx, requestID)
	if !closed {
		return
	}
	failureEvent, _ := json.Marshal(map[string]string{
		"type": "RUN_ERROR", "threadId": request.ConversationID, "runId": requestID, "message": reason,
	})
	if err := u.harness.Deliver(ctx, requestID, [][]byte{failureEvent}); err != nil {
		logger.Get(ctx).Error().Err(err).Msg("publish run failure")
	}
}

// Cancel marks a running request cancelled.
func (u *systemRequestUsecase) Cancel(ctx context.Context, in *CancelRequestInput) (*CancelRequestOutput, error) {
	if _, err := u.member(ctx, in.TripID, in.UserID); err != nil {
		return nil, err
	}
	request, err := u.ownRequest(ctx, in.RequestID, in.UserID)
	if err != nil {
		return nil, err
	}
	finished, err := u.requests.Finish(ctx, service.FinishRequestParams{
		ID: request.ID, Status: model.RequestCancelled, AnswerStatus: model.AIMessageCancelled,
	})
	if err != nil {
		return nil, err
	}
	if !finished {
		return nil, model.ErrRequestNotCancellable
	}
	// The database decided the request is cancelled; the Harness learns it from its next
	// status poll or from a 410, and the browsers are told the stream is over. A browser
	// disconnect never takes this path, so it still leaves the run alone.
	if _, _, err := u.journal.Close(ctx, request.ID); err != nil {
		logger.Get(ctx).Error().Err(err).Msg("close cancelled run journal")
	}
	_ = u.harness.Release(ctx, request.ID)
	event, err := json.Marshal(map[string]any{
		"type": "RUN_FINISHED", "threadId": request.ConversationID,
		"runId": request.ID, "result": "cancelled",
	})
	if err == nil {
		if err := u.harness.Deliver(ctx, request.ID, [][]byte{event}); err != nil {
			logger.Get(ctx).Error().Err(err).Msg("publish run cancel")
		}
	}
	request.Status = model.RequestCancelled
	return &CancelRequestOutput{Request: request}, nil
}

// Retry runs a failed or cancelled request again on its original text and history.
func (u *systemRequestUsecase) Retry(ctx context.Context, in *RetryRequestInput) (*RetryRequestOutput, error) {
	trip, err := u.writableTrip(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	original, err := u.ownRequest(ctx, in.RequestID, in.UserID)
	if err != nil {
		return nil, err
	}
	if original.Status != model.RequestFailed && original.Status != model.RequestCancelled {
		return nil, model.ErrRequestNotRetryable
	}
	previous, err := u.requests.ListBySender(ctx, trip.ConversationID, in.UserID)
	if err != nil {
		return nil, err
	}
	tripBlock, err := u.tripBlock(ctx, trip, in.UserID, ownHistory(previous, in.UserID))
	if err != nil {
		return nil, err
	}
	request, err := u.requests.Create(ctx, in.UserID, trip.ConversationID, original.ID, original.Body, original.Input, original.RunContext)
	if err != nil {
		return nil, err
	}
	stream, err := u.run(ctx, request, in.UserID, trip, tripBlock)
	if err != nil {
		return nil, err
	}
	return &RetryRequestOutput{Stream: stream, Request: request}, nil
}

// List returns the sender's own requests in the chuyến đi, oldest first.
func (u *systemRequestUsecase) List(ctx context.Context, in *ListRequestsInput) (*ListRequestsOutput, error) {
	page, size := in.Page, in.Size
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = u.config.DefaultPage
	}
	fields := model.InvalidFields{}
	if page < 1 {
		fields["page"] = model.RuleInvalid
	}
	if size < 1 || size > u.config.MaxPageSize {
		fields["page_size"] = model.RuleInvalid
	}
	if len(fields) > 0 {
		return nil, fields
	}
	trip, err := u.member(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	requests, err := u.requests.ListBySender(ctx, trip.ConversationID, in.UserID)
	if err != nil {
		return nil, err
	}
	// One person's own history is short; paging slices it in memory.
	start := min((page-1)*size, len(requests))
	end := min(start+size, len(requests))
	return &ListRequestsOutput{Requests: requests[start:end], Page: page, PageSize: size}, nil
}

type questionCompletion struct {
	requestID      string
	toolCallID     string
	result         model.AskUserResult
	status         string
	planParameters bool
	// shortlist is what the sender left of the shortlist; nil when the form showed none.
	shortlist []string
	part      *model.PlanPartRef
	// limits are the ones the sender left in a form about the rest of a running chuyến đi.
	limits *model.PlanLimits
	// outline is the khung with the sender's answers.
	outline *model.Outline
}

func (q *questionCompletion) resultJSON() string {
	encoded, _ := json.Marshal(q.result)
	return string(encoded)
}

func latestOpenQuestion(previous []model.SystemRequest) (model.SystemRequest, string, bool) {
	for i := len(previous) - 1; i >= 0; i-- {
		var result struct {
			Pending string `json:"pending_question"`
		}
		if json.Unmarshal(previous[i].Result, &result) == nil && result.Pending != "" {
			return previous[i], result.Pending, true
		}
	}
	return model.SystemRequest{}, "", false
}

func answeredQuestion(previous []model.SystemRequest, toolCallID string, answers map[string]any) (*questionCompletion, error) {
	request, openID, open := latestOpenQuestion(previous)
	if !open || openID != toolCallID {
		return nil, model.ErrQuestionClosed
	}
	for _, call := range request.ToolCalls {
		if call.ID != toolCallID || call.Name != "ask_user" {
			continue
		}
		parsed, err := model.ParseAskUser(call.Args)
		if err != nil {
			return nil, model.InvalidFields{"answer": model.RuleInvalid}
		}
		result, err := model.AnswerAskUser(parsed, answers)
		if err != nil {
			return nil, err
		}
		status := "answered"
		if len(result.Answers) == 0 {
			status = "skipped"
		}
		return &questionCompletion{requestID: request.ID, toolCallID: toolCallID, result: result, status: status,
			planParameters: parsed.Kind == "plan_parameters", shortlist: answeredShortlist(parsed, result), part: answeredPart(parsed, result),
			limits: answeredLimits(parsed, result), outline: answeredOutline(parsed, result)}, nil
	}
	return nil, model.ErrQuestionClosed
}

// answeredPart is what the form was about, with the sender's answer about the days of a skipped điểm đến.
func answeredPart(form model.AskUserCall, result model.AskUserResult) *model.PlanPartRef {
	if form.Part == nil || form.Part.SkipDestinationID == "" {
		return form.Part
	}
	part := *form.Part
	part.FreeDays, _ = result.Answers[freeDaysField].(string)
	return &part
}

// answeredShortlist reads the shortlist from the sender's own answer, or as the form showed it when they left it alone.
func answeredShortlist(form model.AskUserCall, result model.AskUserResult) []string {
	for _, question := range form.Questions {
		if question.ID != placeIDsField {
			continue
		}
		if chosen, ok := result.Answers[placeIDsField].([]string); ok {
			return chosen
		}
		shown, _ := question.Value.([]any)
		ids := make([]string, 0, len(shown))
		for _, value := range shown {
			if id, ok := value.(string); ok {
				ids = append(ids, id)
			}
		}
		return ids
	}
	return nil
}

// answeredLimits reads the limits from the sender's own answers, or as the form showed those they left alone.
func answeredLimits(form model.AskUserCall, result model.AskUserResult) *model.PlanLimits {
	if form.Part == nil || !form.Part.Rest {
		return nil
	}
	limits := &model.PlanLimits{}
	for _, question := range form.Questions {
		value := question.Value
		if answer, ok := result.Answers[question.ID]; ok {
			value = answer
		}
		switch question.ID {
		case maxStopsField:
			switch stops := value.(type) {
			case int64:
				limits.MaxStopsPerDay = int(stops)
			case float64:
				limits.MaxStopsPerDay = int(stops)
			}
		case dayStartField:
			limits.DayStart, _ = value.(string)
		case paceField:
			limits.Pace, _ = value.(string)
		}
	}
	return limits
}

func skippedQuestion(request model.SystemRequest, toolCallID string) (*questionCompletion, error) {
	for _, call := range request.ToolCalls {
		if call.ID != toolCallID || call.Name != "ask_user" {
			continue
		}
		parsed, err := model.ParseAskUser(call.Args)
		if err != nil {
			return nil, fmt.Errorf("parse stored ask_user call: %w", err)
		}
		return &questionCompletion{
			requestID: request.ID, toolCallID: toolCallID,
			result: model.SkipAskUser(parsed), status: "skipped",
		}, nil
	}
	return nil, model.ErrQuestionClosed
}

func (u *systemRequestUsecase) tripBlock(ctx context.Context, trip model.Trip, senderID string, previous []model.SystemRequest) (string, error) {
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return "", err
	}
	kept, err := u.plans.ListKept(ctx, trip.ID)
	if err != nil {
		return "", err
	}
	destinations, err := u.places.Destinations(ctx)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(destinations))
	for _, choice := range destinations {
		names = append(names, choice.Destination.Name)
	}
	destinationName := ""
	if trip.DestinationID != "" {
		destination, err := u.places.Destination(ctx, trip.DestinationID)
		if err != nil {
			return "", err
		}
		destinationName = destination.Name
	} else {
		for _, name := range names {
			if name == u.config.DefaultDestination {
				destinationName = name
				break
			}
		}
	}
	var outline *model.TripOutline
	stored, err := u.outlines.Get(ctx, trip)
	switch {
	case err == nil:
		outline = &stored
	case !errors.Is(err, model.ErrOutlineNotFound):
		return "", err
	}
	return buildTripBlock(trip, len(members), kept, previous, senderID,
		tripBlockClock{now: time.Now(), destination: destinationName, destinations: names, outline: outline}), nil
}

func (u *systemRequestUsecase) member(ctx context.Context, tripID, userID string) (model.Trip, error) {
	trip, err := u.trips.Get(ctx, tripID)
	if err != nil {
		return model.Trip{}, err
	}
	_, err = u.members.TripRole(ctx, trip.ID, userID)
	if errors.Is(err, model.ErrNotFound) {
		return model.Trip{}, model.ErrTripNotFound
	}
	if err != nil {
		return model.Trip{}, err
	}
	return trip, nil
}

// writableTrip also refuses an ended chuyến đi: its hội thoại is read-only.
func (u *systemRequestUsecase) writableTrip(ctx context.Context, tripID, userID string) (model.Trip, error) {
	trip, err := u.member(ctx, tripID, userID)
	if err != nil {
		return model.Trip{}, err
	}
	if trip.Status == model.TripEnded {
		return model.Trip{}, model.ErrTripEnded
	}
	return trip, nil
}

func (u *systemRequestUsecase) ownRequest(ctx context.Context, requestID, senderID string) (model.SystemRequest, error) {
	if _, err := uuid.Parse(requestID); err != nil {
		return model.SystemRequest{}, model.InvalidFields{"request_id": model.RuleFormat}
	}
	return u.requests.Get(ctx, requestID, senderID)
}

// fail ends a run that never produced a stream.
func (u *systemRequestUsecase) fail(ctx context.Context, requestID, reason string) {
	_, err := u.requests.Finish(ctx, service.FinishRequestParams{
		ID: requestID, Status: model.RequestFailed, AnswerStatus: model.AIMessageFailed, Failure: reason,
	})
	if err != nil {
		logger.Get(ctx).Error().Err(err).Msg("fail system request")
	}
}
