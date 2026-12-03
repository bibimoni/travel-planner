package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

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
	HistorySize int
	// StreamBuffer holds relayed events between the Harness and the browser.
	StreamBuffer int
}

type systemRequestUsecase struct {
	cancelRuns sync.Map // request id → func() stopping that run's upstream request
	requests   service.SystemRequestService
	trips      service.TripService
	members    service.MemberService
	harness    service.HarnessService
	runTokens  service.RunTokenService
	config     SystemRequestConfig
}

func NewSystemRequestUsecase(
	requests service.SystemRequestService,
	trips service.TripService,
	members service.MemberService,
	harness service.HarnessService,
	runTokens service.RunTokenService,
	config SystemRequestConfig,
) SystemRequestUsecase {
	return &systemRequestUsecase{
		requests: requests, trips: trips, members: members,
		harness: harness, runTokens: runTokens, config: config,
	}
}

// Send stores the private request, calls the Harness and relays its AG-UI events.
func (u *systemRequestUsecase) Send(ctx context.Context, in *SendRequestInput) (*RequestStream, error) {
	var body struct {
		Messages []model.InputMessage `json:"messages"`
	}
	if err := json.Unmarshal(in.Body, &body); err != nil {
		return nil, fmt.Errorf("%w: %w", model.ErrMalformed, err)
	}
	asked, err := model.NewSystemRequestDraft(body.Messages)
	if err != nil {
		return nil, err
	}
	trip, err := u.writableTrip(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	// The sender's own history is rebuilt here, never taken from the client: another
	// member's private requests must never reach this run.
	history, err := u.history(ctx, trip, in.UserID, asked)
	if err != nil {
		return nil, err
	}
	request, err := u.requests.Create(ctx, in.UserID, trip.ConversationID, "", asked, history)
	if err != nil {
		return nil, err
	}
	return u.run(ctx, request, in.UserID, trip)
}

func (u *systemRequestUsecase) run(ctx context.Context, request model.SystemRequest, userID string, trip model.Trip) (*RequestStream, error) {
	token, err := u.runTokens.Sign(ctx, service.RunToken{
		RequestID: request.ID, UserID: userID, TripID: trip.ID, Tools: u.config.ToolNames,
	})
	if err != nil {
		u.fail(ctx, request.ID)
		return nil, model.ErrAssistantUnavailable
	}
	stream, err := u.harness.Run(ctx, service.RunRequest{
		RequestID: request.ID, RunToken: token, Body: u.runBody(request),
	})
	if err != nil {
		u.fail(ctx, request.ID)
		return nil, err
	}
	// The registry lets a cancel reach the running upstream request; it is cleared when
	// the relay ends, so a finished run leaves nothing behind.
	if stream.Cancel != nil {
		u.cancelRuns.Store(request.ID, stream.Cancel)
	}
	events := make(chan []byte, u.config.StreamBuffer)
	gone := make(chan struct{})
	var once sync.Once
	// A detached context keeps the run alive after the browser leaves; the harness
	// client still bounds it by the run timeout.
	go u.relay(context.WithoutCancel(ctx), request, stream.Events, events, gone)
	return &RequestStream{Events: events, ClientGone: func() { once.Do(func() { close(gone) }) }}, nil
}

// runBody is the AG-UI RunAgentInput sent to the Harness: the stored history, and the
// run and thread ids the client already used.
func (u *systemRequestUsecase) runBody(request model.SystemRequest) []byte {
	body, err := json.Marshal(map[string]any{
		"threadId":       request.ConversationID,
		"runId":          request.ID,
		"state":          map[string]any{},
		"messages":       request.Input,
		"tools":          u.config.ToolNames,
		"context":        []any{},
		"forwardedProps": map[string]any{},
	})
	if err != nil {
		return []byte("{}")
	}
	return body
}

func (u *systemRequestUsecase) relay(ctx context.Context, request model.SystemRequest, in <-chan []byte, out chan<- []byte, gone <-chan struct{}) {
	defer close(out)
	defer u.cancelRuns.Delete(request.ID)
	turn := &answerTurn{}
	defer u.complete(ctx, request, turn)
	for event := range in {
		turn.collect(event)
		// While the browser is there every event is delivered; once it has left the buffer
		// is dropped instead of waited on, so the stored answer still completes in full.
		select {
		case out <- event:
		case <-gone:
		case <-ctx.Done():
			return
		}
	}
}

// answerTurn accumulates one run's answer text, tool calls and failure as its events arrive.
type answerTurn struct {
	answer    string
	failure   string
	toolCalls []service.ToolCallRecord
}

func (t *answerTurn) collect(event []byte) {
	switch service.EventType(event) {
	case "RUN_ERROR":
		var payload struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(event, &payload)
		t.failure = payload.Message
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
		}
	}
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
func (u *systemRequestUsecase) complete(ctx context.Context, request model.SystemRequest, turn *answerTurn) {
	if turn.answer != "" || len(turn.toolCalls) > 0 {
		err := u.requests.SaveAnswer(ctx, service.AnswerTurn{
			RequestID: request.ID, SenderID: request.SenderID, Asked: request.Body,
			Answer: turn.answer, ToolCalls: turn.toolCalls,
		})
		if err != nil {
			logger.Get(ctx).Error().Err(err).Msg("store system request answer")
		}
	}
	status, answerStatus := model.RequestCompleted, model.AIMessageCompleted
	var failure string
	if turn.failure != "" {
		// A run error leaves the request lỗi, with the reason the sender may see.
		status, answerStatus, failure = model.RequestFailed, model.AIMessageFailed, turn.failure
	}
	finished, err := u.requests.Finish(ctx, service.FinishRequestParams{
		ID: request.ID, Status: status, AnswerStatus: answerStatus, Failure: failure,
	})
	if err != nil {
		logger.Get(ctx).Error().Err(err).Msg("finish system request")
		return
	}
	if !finished {
		logger.Get(ctx).Info().Str("request_id", request.ID).Msg("run finished after the request was cancelled")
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
	// The database decided the request is cancelled; stop the work behind it too, or the
	// Harness keeps running a question nobody is waiting for. A browser disconnect never
	// takes this path, so it still leaves the run alone.
	if cancel, ok := u.cancelRuns.Load(request.ID); ok {
		cancel.(func())()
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
	request, err := u.requests.Create(ctx, in.UserID, trip.ConversationID, original.ID, original.Body, original.Input)
	if err != nil {
		return nil, err
	}
	stream, err := u.run(ctx, request, in.UserID, trip)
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

// history is the sender's own turns of this chuyến đi, in order, ending with the new text.
func (u *systemRequestUsecase) history(ctx context.Context, trip model.Trip, senderID, asked string) ([]model.InputMessage, error) {
	previous, err := u.requests.ListBySender(ctx, trip.ConversationID, senderID)
	if err != nil {
		return nil, err
	}
	history := make([]model.InputMessage, 0, len(previous)*2+1)
	for _, request := range previous {
		history = append(history, model.InputMessage{ID: request.ID + ":asked", Role: "user", Content: request.Body})
		// Answer is the text stored in the run's AI message; a follow-up must see what the
		// assistant already said, or it answers as if the conversation had just started.
		if request.Answer != "" {
			history = append(history, model.InputMessage{ID: request.ID + ":answer", Role: "assistant", Content: request.Answer})
		}
	}
	history = append(history, model.InputMessage{ID: uuid.NewString(), Role: "user", Content: asked})
	if size := u.config.HistorySize; size > 0 && len(history) > size {
		history = history[len(history)-size:]
	}
	return history, nil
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
func (u *systemRequestUsecase) fail(ctx context.Context, requestID string) {
	_, err := u.requests.Finish(ctx, service.FinishRequestParams{
		ID: requestID, Status: model.RequestFailed, AnswerStatus: model.AIMessageFailed,
	})
	if err != nil {
		logger.Get(ctx).Error().Err(err).Msg("fail system request")
	}
}
