package model

import (
	"encoding/json"
	"strings"
	"time"
)

// RequestStatus mirrors the request_status values this slice produces.
// Slice 4 builds private requests only, so visibility is always private.
type RequestStatus string

const (
	RequestProcessing RequestStatus = "processing"
	RequestCompleted  RequestStatus = "completed"
	RequestCancelled  RequestStatus = "cancelled"
	RequestFailed     RequestStatus = "failed"
)

const (
	RequestVisibilityPrivate = "private"
	RequestVisibilityPublic  = "public"
	RequestKindQuestion      = "question"
	// RequestKindSuggestion is a gợi ý phương án asked from the button, outside any hội thoại.
	RequestKindSuggestion = "plan_suggestion"
	// RequestKindResuggestion is the gợi ý the system makes again for the whole nhóm (UC-07-0001 1.2).
	RequestKindResuggestion = "plan_resuggestion"

	// MaxRequestInputMessages bounds the history a caller may replay into one run.
	MaxRequestInputMessages = 200

	// ai_messages.status values, including the one that marks a finished answer.
	AIMessageStreaming = "streaming"
	AIMessageCompleted = "completed"
	AIMessageFailed    = "failed"
	AIMessageCancelled = "cancelled"
)

// InputMessage is one AG-UI message of the replayed history, stored with its request.
type InputMessage struct {
	ID         string          `json:"id"`
	Role       string          `json:"role"`
	Content    string          `json:"content"`
	ToolCalls  []InputToolCall `json:"toolCalls,omitempty"`
	ToolCallID string          `json:"toolCallId,omitempty"`
}

// InputToolCall is AG-UI's function-shaped tool call inside an assistant message.
type InputToolCall struct {
	ID       string                `json:"id"`
	Type     string                `json:"type"`
	Function InputToolCallFunction `json:"function"`
}

type InputToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// SystemRequest is a YÊU CẦU HỆ THỐNG. ID is the AG-UI runId.
type SystemRequest struct {
	ID              string
	SenderID        string
	ConversationID  string
	RetryOfID       string
	ResultMessageID string
	Visibility      string
	Kind            string
	Body            string
	Status          RequestStatus
	// Answer is the stored answer text of a completed run, read back from its AI message.
	Answer     string
	ToolCalls  []StoredToolCall
	Result     json.RawMessage
	Input      []InputMessage
	RunContext RequestRunContext
	CreatedAt  time.Time
	FinishedAt *time.Time
}

// StoredToolCall is the persisted AG-UI call and, when available, its tool answer.
type StoredToolCall struct {
	ID     string
	Name   string
	Args   json.RawMessage
	Result string
	Status string
}

// NewSystemRequestDraft takes the last user message as the request text, the way
// AG-UI replayed history always ends with what was just asked.
func NewSystemRequestDraft(messages []InputMessage) (string, error) {
	if len(messages) == 0 {
		return "", InvalidFields{"messages": RuleRequired}
	}
	if len(messages) > MaxRequestInputMessages {
		return "", InvalidFields{"messages": RuleTooLong}
	}
	last := messages[len(messages)-1]
	if last.Role != "user" {
		return "", InvalidFields{"messages": RuleInvalid}
	}
	if body := strings.TrimSpace(last.Content); body != "" {
		return body, nil
	}
	return "", InvalidFields{"messages": RuleRequired}
}

// InputMessageJSON encodes the replayed history for storage.
func InputMessageJSON(messages []InputMessage) ([]byte, error) { return json.Marshal(messages) }
