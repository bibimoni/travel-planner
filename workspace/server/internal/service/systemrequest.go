package service

import (
	"context"
	"encoding/json"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// SystemRequestService owns the yêu cầu hệ thống records and the messages they produce.
// It is one aggregate: the request, its stored answer and its tool calls land together.
type SystemRequestService interface {
	Create(ctx context.Context, senderID, conversationID, retryOfID, body string, history []model.InputMessage, run model.RequestRunContext) (model.SystemRequest, error)
	CreateAnswer(ctx context.Context, senderID, conversationID, body string, history []model.InputMessage, run model.RequestRunContext, close CloseQuestionParams) (model.SystemRequest, error)
	Get(ctx context.Context, requestID, senderID string) (model.SystemRequest, error)
	// GetRun lets a timeout recover a run without guessing its sender from a token.
	GetRun(ctx context.Context, requestID string) (model.SystemRequest, error)
	ListBySender(ctx context.Context, conversationID, senderID string) ([]model.SystemRequest, error)
	ContextSummary(ctx context.Context, conversationID, senderID string) (model.ContextSummary, error)
	StoreContextSummary(ctx context.Context, p StoreContextSummaryParams) (bool, error)
	// OpenFor reports whether this request, sent by this person, in this chuyến đi, is
	// still processing; a finished run's token dies with it.
	OpenFor(ctx context.Context, requestID, senderID, tripID string) (bool, error)
	StatusIn(ctx context.Context, requestID string, statuses ...model.RequestStatus) (bool, error)
	// LinkPlan records the plan this request produced.
	LinkPlan(ctx context.Context, requestID, planID string) error
	SaveConfirmedPlan(ctx context.Context, requestID string, input any, notesFingerprint string) error
	LatestConfirmedPlan(ctx context.Context, conversationID, senderID, notesFingerprint string) (json.RawMessage, error)
	SaveAnswer(ctx context.Context, turn AnswerTurn) error
	Finish(ctx context.Context, p FinishRequestParams) (bool, error)
}

// AnswerTurn, ToolCallRecord and FinishRequestParams are the request aggregate's write shapes.
type (
	AnswerTurn                = repository.AnswerTurn
	ToolCallRecord            = repository.ToolCallRecord
	CloseQuestionParams       = repository.CloseQuestionParams
	FinishRequestParams       = repository.FinishSystemRequestParams
	StoreContextSummaryParams = repository.StoreContextSummaryParams
)

type systemRequestService struct {
	requests repository.SystemRequestRepository
}

func NewSystemRequestService(requests repository.SystemRequestRepository) SystemRequestService {
	return &systemRequestService{requests: requests}
}

func (s *systemRequestService) Create(ctx context.Context, senderID, conversationID, retryOfID, body string, history []model.InputMessage, run model.RequestRunContext) (model.SystemRequest, error) {
	visibility := model.RequestVisibilityPrivate
	if run.Public {
		visibility = model.RequestVisibilityPublic
	}
	return s.requests.Create(ctx, repository.CreateSystemRequestParams{
		SenderID: senderID, ConversationID: conversationID, RetryOfID: retryOfID,
		Visibility: visibility, Kind: model.RequestKindQuestion,
		Body: body, Input: history, RunContext: run,
	})
}

func (s *systemRequestService) CreateAnswer(ctx context.Context, senderID, conversationID, body string, history []model.InputMessage, run model.RequestRunContext, close CloseQuestionParams) (model.SystemRequest, error) {
	return s.requests.Create(ctx, repository.CreateSystemRequestParams{
		SenderID: senderID, ConversationID: conversationID,
		Visibility: model.RequestVisibilityPrivate, Kind: model.RequestKindQuestion,
		Body: body, Input: history, RunContext: run, CloseQuestion: &close,
	})
}

func (s *systemRequestService) Get(ctx context.Context, requestID, senderID string) (model.SystemRequest, error) {
	return s.requests.Get(ctx, requestID, senderID)
}

func (s *systemRequestService) GetRun(ctx context.Context, requestID string) (model.SystemRequest, error) {
	return s.requests.GetRun(ctx, requestID)
}

func (s *systemRequestService) ListBySender(ctx context.Context, conversationID, senderID string) ([]model.SystemRequest, error) {
	return s.requests.ListBySender(ctx, conversationID, senderID)
}

func (s *systemRequestService) ContextSummary(ctx context.Context, conversationID, senderID string) (model.ContextSummary, error) {
	return s.requests.ContextSummary(ctx, conversationID, senderID)
}

func (s *systemRequestService) StoreContextSummary(ctx context.Context, p StoreContextSummaryParams) (bool, error) {
	return s.requests.StoreContextSummary(ctx, p)
}

func (s *systemRequestService) OpenFor(ctx context.Context, requestID, senderID, tripID string) (bool, error) {
	return s.requests.OpenFor(ctx, requestID, senderID, tripID)
}

func (s *systemRequestService) SaveConfirmedPlan(ctx context.Context, requestID string, input any, notesFingerprint string) error {
	confirmed, err := json.Marshal(struct {
		Input            any    `json:"input"`
		NotesFingerprint string `json:"notes_fingerprint"`
	}{Input: input, NotesFingerprint: notesFingerprint})
	if err != nil {
		return err
	}
	return s.requests.SaveConfirmedPlan(ctx, requestID, confirmed)
}

func (s *systemRequestService) LatestConfirmedPlan(ctx context.Context, conversationID, senderID, notesFingerprint string) (json.RawMessage, error) {
	return s.requests.LatestConfirmedPlan(ctx, conversationID, senderID, notesFingerprint)
}

func (s *systemRequestService) StatusIn(ctx context.Context, requestID string, statuses ...model.RequestStatus) (bool, error) {
	return s.requests.StatusIn(ctx, requestID, statuses...)
}

func (s *systemRequestService) LinkPlan(ctx context.Context, requestID, planID string) error {
	return s.requests.LinkPlan(ctx, requestID, planID)
}

func (s *systemRequestService) SaveAnswer(ctx context.Context, turn AnswerTurn) error {
	return s.requests.SaveAnswer(ctx, turn)
}

func (s *systemRequestService) Finish(ctx context.Context, p FinishRequestParams) (bool, error) {
	return s.requests.Finish(ctx, p)
}
