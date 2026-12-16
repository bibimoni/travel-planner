package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type systemRequestRow struct {
	RequestID      string              `gorm:"column:request_id;type:uuid;primaryKey;default:gen_random_uuid()"`
	SenderID       string              `gorm:"column:sender_id;type:uuid"`
	ConversationID string              `gorm:"column:conversation_id"`
	RetryOfID      *string             `gorm:"column:retry_of_id;type:uuid"`
	ResultMessage  *string             `gorm:"column:result_message_id"`
	Visibility     string              `gorm:"column:visibility"`
	Kind           string              `gorm:"column:kind"`
	Body           *string             `gorm:"column:body"`
	Status         model.RequestStatus `gorm:"column:status"`
	Result         []byte              `gorm:"column:result"`
	RunContext     string              `gorm:"column:run_context"`
	CreatedAt      time.Time           `gorm:"column:created_at;default:now()"`
	FinishedAt     *time.Time          `gorm:"column:finished_at"`
}

func (systemRequestRow) TableName() string { return "system_requests" }

func (r systemRequestRow) toModel(messages []model.InputMessage) model.SystemRequest {
	request := model.SystemRequest{
		ID: r.RequestID, SenderID: r.SenderID, ConversationID: r.ConversationID, Visibility: r.Visibility,
		Kind: r.Kind, Status: r.Status, Result: r.Result, Input: messages,
		CreatedAt: r.CreatedAt, FinishedAt: r.FinishedAt,
	}
	_ = json.Unmarshal([]byte(r.RunContext), &request.RunContext)
	if len(request.RunContext.Recent) == 0 && len(request.RunContext.NewTurn) == 0 {
		request.RunContext.Recent = messages
	}
	if r.Body != nil {
		request.Body = *r.Body
	}
	if r.RetryOfID != nil {
		request.RetryOfID = *r.RetryOfID
	}
	if r.ResultMessage != nil {
		request.ResultMessageID = *r.ResultMessage
	}
	return request
}

type CreateSystemRequestParams struct {
	SenderID       string
	ConversationID string
	RetryOfID      string
	Visibility     string
	Kind           string
	Body           string
	// Input is the AG-UI history to replay on a retry; it is stored with the request.
	Input         []model.InputMessage
	RunContext    model.RequestRunContext
	CloseQuestion *CloseQuestionParams
}

// CloseQuestionParams makes consuming the sender's latest open question atomic with its next run.
type CloseQuestionParams struct {
	RequestID  string
	ToolCallID string
	Result     string
	Status     string
}

type StoreContextSummaryParams struct {
	ConversationID      string
	SenderID            string
	BaseRevision        int64
	Summary             string
	LastFoldedRequestID string
}

type ToolCallRecord struct {
	ID     string
	Name   string
	Args   []byte
	Result string
	Status string
}

// AnswerTurn is one completed exchange: what was asked, what was answered, and the tool calls.
type AnswerTurn struct {
	RequestID string
	SenderID  string
	Asked     string
	Model     string
	Answer    string
	ToolCalls []ToolCallRecord
}

type FinishSystemRequestParams struct {
	ID     string
	Status model.RequestStatus
	// AnswerStatus is written to the answer message; empty leaves it streaming.
	AnswerStatus string
	// Failure is the reason stored in result for a run that ended lỗi.
	Failure         string
	PendingQuestion string
}

type SystemRequestRepository interface {
	Create(ctx context.Context, p CreateSystemRequestParams) (model.SystemRequest, error)
	// Get returns the sender's own request; another sender's id is model.ErrRequestNotFound.
	Get(ctx context.Context, id, senderID string) (model.SystemRequest, error)
	GetRun(ctx context.Context, id string) (model.SystemRequest, error)
	// ListBySender returns the sender's own requests of one hội thoại, oldest first.
	ListBySender(ctx context.Context, conversationID, senderID string) ([]model.SystemRequest, error)
	ContextSummary(ctx context.Context, conversationID, senderID string) (model.ContextSummary, error)
	// StoreContextSummary accepts only the next revision of the snapshot this run used.
	StoreContextSummary(ctx context.Context, p StoreContextSummaryParams) (bool, error)
	// OpenFor reports whether this request, sent by this person, in this chuyến đi, is
	// still processing.
	OpenFor(ctx context.Context, id, senderID, tripID string) (bool, error)
	// StatusIn reports whether the request still has one of the given statuses.
	StatusIn(ctx context.Context, id string, statuses ...model.RequestStatus) (bool, error)
	// LinkPlan records the one phương án this request produced, so anyone holding the
	// request can read the plan back.
	LinkPlan(ctx context.Context, requestID, planID string) error
	SaveConfirmedPlan(ctx context.Context, requestID string, confirmed json.RawMessage) error
	LatestConfirmedPlan(ctx context.Context, conversationID, senderID, notesFingerprint string) (json.RawMessage, error)
	// SaveAnswer stores the exchange as member and AI messages and links it to the request.
	SaveAnswer(ctx context.Context, turn AnswerTurn) error
	// Finish sets the terminal status and answer status; the first terminal write wins.
	Finish(ctx context.Context, p FinishSystemRequestParams) (bool, error)
}

type systemRequestRepository struct {
	db *gorm.DB
}

func NewSystemRequestRepository(db *gorm.DB) SystemRequestRepository {
	return &systemRequestRepository{db: db}
}

func (r *systemRequestRepository) Create(ctx context.Context, p CreateSystemRequestParams) (model.SystemRequest, error) {
	row := systemRequestRow{
		SenderID: p.SenderID, ConversationID: p.ConversationID, Visibility: p.Visibility,
		Kind: p.Kind, Body: nullable(p.Body), Status: model.RequestProcessing,
		RunContext: encodeRunContext(p.RunContext),
	}
	if p.RetryOfID != "" {
		row.RetryOfID = &p.RetryOfID
	}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if p.CloseQuestion != nil {
			if err := closeLatestQuestion(tx, p); err != nil {
				return err
			}
		}
		// input_messages is not in the generated schema; the repository adds it so a retry
		// can replay the original history without trusting the client again.
		if err := tx.Omit("input_messages").Create(&row).Error; err != nil {
			return fmt.Errorf("insert system request: %w", err)
		}
		if err := tx.Exec(
			"UPDATE system_requests SET input_messages = ?::jsonb WHERE request_id = ?",
			encodeInput(p.Input), row.RequestID).Error; err != nil {
			return fmt.Errorf("store input history: %w", err)
		}
		return nil
	})
	if err != nil {
		return model.SystemRequest{}, err
	}
	return model.SystemRequest{
		ID: row.RequestID, SenderID: row.SenderID, ConversationID: row.ConversationID,
		RetryOfID: p.RetryOfID, Visibility: p.Visibility, Kind: p.Kind, Body: p.Body,
		Status: model.RequestProcessing, Input: p.Input, RunContext: p.RunContext, CreatedAt: time.Now(),
	}, nil
}

// closeLatestQuestion locks the one latest open row so only one answer or typed skip wins.
func closeLatestQuestion(tx *gorm.DB, p CreateSystemRequestParams) error {
	close := p.CloseQuestion
	var open struct {
		RequestID       string `gorm:"column:request_id"`
		ResultMessageID string `gorm:"column:result_message_id"`
	}
	err := tx.Table("system_requests").Select("request_id, result_message_id").
		Where("sender_id = ? AND conversation_id = ? AND status = ? AND result->>'pending_question' IS NOT NULL",
			p.SenderID, p.ConversationID, model.RequestCompleted).
		Order("created_at DESC").Order("request_id DESC").Limit(1).
		Clauses(clause.Locking{Strength: "UPDATE"}).Take(&open).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrQuestionClosed
		}
		return fmt.Errorf("lock latest open question: %w", err)
	}
	if open.RequestID != close.RequestID {
		return model.ErrQuestionClosed
	}
	result := tx.Exec(`UPDATE system_requests SET result = result - 'pending_question'
		WHERE request_id = ? AND result->>'pending_question' = ?`, close.RequestID, close.ToolCallID)
	if result.Error != nil {
		return fmt.Errorf("close question %s: %w", close.ToolCallID, result.Error)
	}
	if result.RowsAffected != 1 {
		return model.ErrQuestionClosed
	}
	answer := tx.Table("tool_calls").Where(
		"message_id = ? AND tool_call_id = ? AND tool_name = 'ask_user'", open.ResultMessageID, close.ToolCallID).
		Updates(map[string]any{"result": close.Result, "status": close.Status})
	if answer.Error != nil {
		return fmt.Errorf("store question answer %s: %w", close.ToolCallID, answer.Error)
	}
	if answer.RowsAffected != 1 {
		return model.ErrQuestionClosed
	}
	return nil
}

func (r *systemRequestRepository) Get(ctx context.Context, id, senderID string) (model.SystemRequest, error) {
	rows, err := r.find(ctx, "request_id = ? AND sender_id = ?", id, senderID)
	if err != nil {
		return model.SystemRequest{}, err
	}
	if len(rows) == 0 {
		return model.SystemRequest{}, fmt.Errorf("request %s: %w", id, model.ErrRequestNotFound)
	}
	return rows[0], nil
}

func (r *systemRequestRepository) GetRun(ctx context.Context, id string) (model.SystemRequest, error) {
	rows, err := r.find(ctx, "request_id = ?", id)
	if err != nil {
		return model.SystemRequest{}, err
	}
	if len(rows) == 0 {
		return model.SystemRequest{}, fmt.Errorf("request %s: %w", id, model.ErrRequestNotFound)
	}
	return rows[0], nil
}

func (r *systemRequestRepository) ListBySender(ctx context.Context, conversationID, senderID string) ([]model.SystemRequest, error) {
	return r.find(ctx, "conversation_id = ? AND sender_id = ?", conversationID, senderID)
}

func (r *systemRequestRepository) ContextSummary(ctx context.Context, conversationID, senderID string) (model.ContextSummary, error) {
	var row struct {
		Summary             string `gorm:"column:summary"`
		Revision            int64  `gorm:"column:revision"`
		LastFoldedRequestID string `gorm:"column:last_folded_request_id"`
	}
	err := r.db.WithContext(ctx).Table("context_summaries").
		Where("conversation_id = ? AND sender_id = ?", conversationID, senderID).Take(&row).Error
	if err == gorm.ErrRecordNotFound {
		return model.ContextSummary{}, nil
	}
	if err != nil {
		return model.ContextSummary{}, fmt.Errorf("read context summary: %w", err)
	}
	return model.ContextSummary{Text: row.Summary, Revision: row.Revision, LastFoldedRequestID: row.LastFoldedRequestID}, nil
}

func (r *systemRequestRepository) StoreContextSummary(ctx context.Context, p StoreContextSummaryParams) (bool, error) {
	result := r.db.WithContext(ctx).Exec(`INSERT INTO context_summaries
		(conversation_id, sender_id, summary, revision, last_folded_request_id, updated_at)
		VALUES (?, ?, ?, ?, ?, now())
		ON CONFLICT (conversation_id, sender_id) DO UPDATE SET
		summary = EXCLUDED.summary, revision = EXCLUDED.revision,
		last_folded_request_id = EXCLUDED.last_folded_request_id, updated_at = now()
		WHERE context_summaries.revision = ?`,
		p.ConversationID, p.SenderID, p.Summary, p.BaseRevision+1, p.LastFoldedRequestID, p.BaseRevision)
	if result.Error != nil {
		return false, fmt.Errorf("store context summary: %w", result.Error)
	}
	return result.RowsAffected == 1, nil
}

// find reads requests together with the history column the migration added.
func (r *systemRequestRepository) find(ctx context.Context, condition string, args ...any) ([]model.SystemRequest, error) {
	var rows []systemRequestRow
	err := r.db.WithContext(ctx).Table("system_requests").Where(condition, args...).
		Order("created_at").Order("request_id").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("read system requests: %w", err)
	}
	histories, err := r.histories(ctx, rows)
	if err != nil {
		return nil, err
	}
	answers, err := r.answers(ctx, rows)
	if err != nil {
		return nil, err
	}
	tools, err := r.toolCalls(ctx, rows)
	if err != nil {
		return nil, err
	}
	requests := make([]model.SystemRequest, 0, len(rows))
	for _, row := range rows {
		request := row.toModel(histories[row.RequestID])
		// The answer text lives in its AI message, not in a copy on the request.
		request.Answer = answers[row.RequestID]
		request.ToolCalls = tools[row.RequestID]
		requests = append(requests, request)
	}
	return requests, nil
}

// answers reads the stored answer text of the given requests, keyed by request id.
func (r *systemRequestRepository) answers(ctx context.Context, rows []systemRequestRow) (map[string]string, error) {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.ResultMessage != nil {
			ids = append(ids, row.RequestID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	var answers []struct {
		RequestID string  `gorm:"column:request_id"`
		Body      *string `gorm:"column:body"`
	}
	err := r.db.WithContext(ctx).Table("system_requests").
		Select("system_requests.request_id, messages.body").
		Joins("JOIN messages ON messages.message_id = system_requests.result_message_id").
		Where("system_requests.request_id IN ?", ids).Find(&answers).Error
	if err != nil {
		return nil, fmt.Errorf("read request answers: %w", err)
	}
	texts := make(map[string]string, len(answers))
	for _, answer := range answers {
		if answer.Body != nil {
			texts[answer.RequestID] = *answer.Body
		}
	}
	return texts, nil
}

func (r *systemRequestRepository) toolCalls(ctx context.Context, rows []systemRequestRow) (map[string][]model.StoredToolCall, error) {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.ResultMessage != nil {
			ids = append(ids, row.RequestID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	var stored []struct {
		RequestID string  `gorm:"column:request_id"`
		ID        string  `gorm:"column:tool_call_id"`
		Name      string  `gorm:"column:tool_name"`
		Args      []byte  `gorm:"column:args"`
		Result    *string `gorm:"column:result"`
		Status    string  `gorm:"column:status"`
	}
	err := r.db.WithContext(ctx).Table("system_requests").
		Select("system_requests.request_id, tool_calls.tool_call_id, tool_calls.tool_name, tool_calls.args, tool_calls.result, tool_calls.status").
		Joins("JOIN tool_calls ON tool_calls.message_id = system_requests.result_message_id").
		Where("system_requests.request_id IN ?", ids).
		Order("tool_calls.tool_call_id").Find(&stored).Error
	if err != nil {
		return nil, fmt.Errorf("read request tool calls: %w", err)
	}
	calls := map[string][]model.StoredToolCall{}
	for _, call := range stored {
		item := model.StoredToolCall{ID: call.ID, Name: call.Name, Args: call.Args, Status: call.Status}
		if call.Result != nil {
			item.Result = *call.Result
		}
		calls[call.RequestID] = append(calls[call.RequestID], item)
	}
	return calls, nil
}

// histories reads the replayed histories of the given requests, keyed by request id.
func (r *systemRequestRepository) histories(ctx context.Context, rows []systemRequestRow) (map[string][]model.InputMessage, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.RequestID)
	}
	var stored []struct {
		RequestID     string `gorm:"column:request_id"`
		InputMessages []byte `gorm:"column:input_messages"`
	}
	err := r.db.WithContext(ctx).Table("system_requests").
		Select("request_id, input_messages").Where("request_id IN ?", ids).Find(&stored).Error
	if err != nil {
		return nil, fmt.Errorf("read request histories: %w", err)
	}
	histories := make(map[string][]model.InputMessage, len(stored))
	for _, entry := range stored {
		// A history that cannot be read back only costs context, never the request itself.
		var messages []model.InputMessage
		if len(entry.InputMessages) > 0 {
			_ = json.Unmarshal(entry.InputMessages, &messages)
		}
		histories[entry.RequestID] = messages
	}
	return histories, nil
}

// OpenFor reports whether this request, sent by this person, in this chuyến đi, is still
// processing. It is one query on purpose: a run token is only as narrow as the row it is
// checked against, so sender and trip are matched here and never taken on trust.
func (r *systemRequestRepository) OpenFor(ctx context.Context, id, senderID, tripID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("system_requests").
		Joins("JOIN conversations ON conversations.conversation_id = system_requests.conversation_id").
		Joins("JOIN trips ON trips.group_id = conversations.group_id").
		Where("system_requests.request_id = ? AND system_requests.sender_id = ? AND trips.trip_id = ? AND system_requests.status = ?",
			id, senderID, tripID, model.RequestProcessing).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("read open run %s: %w", id, err)
	}
	return count == 1, nil
}

func (r *systemRequestRepository) LinkPlan(ctx context.Context, requestID, planID string) error {
	if err := r.db.WithContext(ctx).Table("system_requests").Where("request_id = ?", requestID).
		Update("itinerary_id", planID).Error; err != nil {
		return fmt.Errorf("link plan %s to request %s: %w", planID, requestID, mapErr(err))
	}
	return nil
}

// SaveConfirmedPlan keeps the exact reviewed input on its request without a schema change.
func (r *systemRequestRepository) SaveConfirmedPlan(ctx context.Context, requestID string, confirmed json.RawMessage) error {
	result := r.db.WithContext(ctx).Exec(`UPDATE system_requests
		SET result = jsonb_set(COALESCE(result, '{}'::jsonb), '{confirmed_plan_parameters}', ?::jsonb, true)
		WHERE request_id = ?`, confirmed, requestID)
	if result.Error != nil {
		return fmt.Errorf("store confirmed plan parameters: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return model.ErrRequestNotFound
	}
	return nil
}

// LatestConfirmedPlan reuses only the sender's own snapshot with the same note fingerprint.
func (r *systemRequestRepository) LatestConfirmedPlan(ctx context.Context, conversationID, senderID, notesFingerprint string) (json.RawMessage, error) {
	var confirmed string
	err := r.db.WithContext(ctx).Table("system_requests").
		Select("(result->'confirmed_plan_parameters'->'input')::text").
		Where("conversation_id = ? AND sender_id = ? AND result->'confirmed_plan_parameters'->>'notes_fingerprint' = ?",
			conversationID, senderID, notesFingerprint).
		Order("created_at DESC").Order("request_id DESC").Limit(1).Scan(&confirmed).Error
	if err != nil {
		return nil, fmt.Errorf("read confirmed plan parameters: %w", err)
	}
	if confirmed == "" {
		return nil, nil
	}
	return json.RawMessage(confirmed), nil
}

func (r *systemRequestRepository) StatusIn(ctx context.Context, id string, statuses ...model.RequestStatus) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("system_requests").
		Where("request_id = ? AND status IN ?", id, statuses).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("read status of %s: %w", id, err)
	}
	return count == 1, nil
}

func (r *systemRequestRepository) SaveAnswer(ctx context.Context, turn AnswerTurn) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			ConversationID string              `gorm:"column:conversation_id"`
			Status         model.RequestStatus `gorm:"column:status"`
		}
		if err := tx.Table("system_requests").Select("conversation_id, status").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("request_id = ?", turn.RequestID).First(&row).Error; err != nil {
			return fmt.Errorf("read request %s: %w", turn.RequestID, err)
		}
		if row.ConversationID == "" {
			return fmt.Errorf("request %s has no hội thoại: %w", turn.RequestID, model.ErrConflict)
		}
		askedID, answerID := turn.RequestID+":asked", turn.RequestID+":answer"
		now := time.Now()
		messages := messageRow{
			MessageID: askedID, ConversationID: row.ConversationID, Type: "member", Body: &turn.Asked, SentAt: now,
		}
		if err := tx.Create(&messages).Error; err != nil {
			return fmt.Errorf("insert member message: %w", mapErr(err))
		}
		memberMessage := memberMessageRow{MessageID: askedID, AuthorID: turn.SenderID}
		if err := tx.Create(&memberMessage).Error; err != nil {
			return fmt.Errorf("insert member message row: %w", err)
		}
		answer := messageRow{MessageID: answerID, ConversationID: row.ConversationID, Type: "system", Body: &turn.Answer, SentAt: now}
		if err := tx.Create(&answer).Error; err != nil {
			return fmt.Errorf("insert answer message: %w", mapErr(err))
		}
		if err := tx.Create(&systemMessageRow{MessageID: answerID, Type: "ai"}).Error; err != nil {
			return fmt.Errorf("insert system message: %w", err)
		}
		// An answer written while its request is still processing streams; one that arrives
		// after the request already ended (a cancel or a failure won the race) is born in
		// that request's terminal state, so nothing is left `streaming` forever.
		answerStatus, finishedAt := model.AIMessageStreaming, (*time.Time)(nil)
		if row.Status != model.RequestProcessing {
			answerStatus = terminalAnswerStatus(row.Status)
			now := time.Now()
			finishedAt = &now
		}
		if err := tx.Create(&aiMessageRow{
			MessageID: answerID, AGUIMessageID: answerID, Model: nullable(turn.Model),
			Status: answerStatus, FinishedAt: finishedAt,
		}).Error; err != nil {
			return fmt.Errorf("insert ai message: %w", err)
		}
		for _, call := range turn.ToolCalls {
			if err := tx.Create(&toolCallRow{
				MessageID: answerID, ToolCallID: call.ID, ToolName: call.Name,
				Args: call.Args, Result: nullable(call.Result), Status: call.Status,
			}).Error; err != nil {
				return fmt.Errorf("insert tool call: %w", err)
			}
		}
		return tx.Table("system_requests").Where("request_id = ?", turn.RequestID).
			Update("result_message_id", answerID).Error
	})
}

// terminalAnswerStatus is the ai_messages status that matches a request's terminal state.
func terminalAnswerStatus(status model.RequestStatus) string {
	switch status {
	case model.RequestCancelled:
		return model.AIMessageCancelled
	case model.RequestFailed:
		return model.AIMessageFailed
	default:
		// A completed request's answer is written by the run that completed it.
		return model.AIMessageCompleted
	}
}

func (r *systemRequestRepository) Finish(ctx context.Context, p FinishSystemRequestParams) (bool, error) {
	var finished bool
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{"status": p.Status, "finished_at": time.Now()}
		var outcome []byte
		if p.Failure != "" {
			// result is the stored outcome the sender reads again later.
			failure, err := json.Marshal(map[string]string{"error": p.Failure})
			if err != nil {
				return fmt.Errorf("encode failure of %s: %w", p.ID, err)
			}
			outcome = failure
		} else if p.PendingQuestion != "" {
			pending, err := json.Marshal(map[string]string{"pending_question": p.PendingQuestion})
			if err != nil {
				return fmt.Errorf("encode pending question of %s: %w", p.ID, err)
			}
			outcome = pending
		}
		result := tx.Table("system_requests").
			Where("request_id = ? AND status = ?", p.ID, model.RequestProcessing).Updates(updates)
		if result.Error != nil {
			return fmt.Errorf("finish system request %s: %w", p.ID, result.Error)
		}
		finished = result.RowsAffected == 1
		if finished && outcome != nil {
			if err := tx.Exec(`UPDATE system_requests
				SET result = (COALESCE(result, '{}'::jsonb) - 'pending_question') || ?::jsonb
				WHERE request_id = ?`, outcome, p.ID).Error; err != nil {
				return fmt.Errorf("store request outcome %s: %w", p.ID, err)
			}
		}
		// The first terminal write owns the answer status too; a later cancel or
		// completion must not relabel an answer that already has its final state.
		if !finished || p.AnswerStatus == "" {
			return nil
		}
		return tx.Table("ai_messages").Where(
			"message_id = (SELECT result_message_id FROM system_requests WHERE request_id = ?)", p.ID).
			Updates(map[string]any{"status": p.AnswerStatus, "finished_at": time.Now()}).Error
	})
	return finished, err
}

func encodeRunContext(run model.RequestRunContext) string {
	encoded, err := json.Marshal(run)
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

// encodeInput stores the replayed history as jsonb.
func encodeInput(messages []model.InputMessage) string {
	encoded, err := json.Marshal(messages)
	if err != nil || messages == nil {
		return "[]"
	}
	return string(encoded)
}
