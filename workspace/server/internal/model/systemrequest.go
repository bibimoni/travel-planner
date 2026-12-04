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
	RequestKindQuestion      = "question"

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
	ID        string          `json:"id"`
	Role      string          `json:"role"`
	Content   string          `json:"content"`
	ToolCalls []InputToolCall `json:"tool_calls,omitempty"`
}

// InputToolCall is the tool-call part of an assistant message in the history.
type InputToolCall struct {
	ID   string          `json:"tool_call_id"`
	Name string          `json:"name"`
	Args json.RawMessage `json:"args,omitempty"`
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
	Result     json.RawMessage
	Input      []InputMessage
	CreatedAt  time.Time
	FinishedAt *time.Time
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
