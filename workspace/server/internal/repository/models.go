package repository

import (
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// Row structs: one per table, GORM tags only here. They are unexported so no other
// layer can depend on the table shape; toModel converts them to model entities.

type groupRow struct {
	GroupID   string    `gorm:"column:group_id;type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time `gorm:"column:created_at;default:now()"`
}

func (groupRow) TableName() string { return "groups" }

type conversationRow struct {
	ConversationID string    `gorm:"column:conversation_id;primaryKey"`
	GroupID        string    `gorm:"column:group_id;type:uuid"`
	CreatedAt      time.Time `gorm:"column:created_at;default:now()"`
}

func (conversationRow) TableName() string { return "conversations" }

type tripRow struct {
	TripID        string           `gorm:"column:trip_id;type:uuid;primaryKey;default:gen_random_uuid()"`
	GroupID       string           `gorm:"column:group_id;type:uuid"`
	Name          string           `gorm:"column:name"`
	Description   *string          `gorm:"column:description"`
	Status        model.TripStatus `gorm:"column:status;default:planning"`
	CoverURL      *string          `gorm:"column:cover_url"`
	StartDate     *time.Time       `gorm:"column:start_date;type:date"`
	EndDate       *time.Time       `gorm:"column:end_date;type:date"`
	CreatedAt     time.Time        `gorm:"column:created_at;default:now()"`
	ArchivedAt    *time.Time       `gorm:"column:archived_at"`
	ScheduleID    *string          `gorm:"column:schedule_id;type:uuid"`
	DestinationID *string          `gorm:"column:destination_id;type:uuid"`

	Conversation conversationRow `gorm:"foreignKey:GroupID;references:GroupID"`
}

func (tripRow) TableName() string { return "trips" }

func (r tripRow) toModel() model.Trip {
	t := model.Trip{
		ID:             r.TripID,
		GroupID:        r.GroupID,
		ConversationID: r.Conversation.ConversationID,
		Name:           r.Name,
		Status:         r.Status,
		CreatedAt:      r.CreatedAt,
		ArchivedAt:     r.ArchivedAt,
	}
	if r.Description != nil {
		t.Description = *r.Description
	}
	if r.CoverURL != nil {
		t.CoverURL = *r.CoverURL
	}
	if r.StartDate != nil {
		t.StartDate = *r.StartDate
	}
	if r.EndDate != nil {
		t.EndDate = *r.EndDate
	}
	if r.ScheduleID != nil {
		t.ScheduleID = *r.ScheduleID
	}
	if r.DestinationID != nil {
		t.DestinationID = *r.DestinationID
	}
	return t
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

type messageRow struct {
	MessageID      string    `gorm:"column:message_id;primaryKey"`
	ConversationID string    `gorm:"column:conversation_id"`
	Type           string    `gorm:"column:type"`
	Body           *string   `gorm:"column:body"`
	SentAt         time.Time `gorm:"column:sent_at"`
}

func (messageRow) TableName() string { return "messages" }

type memberMessageRow struct {
	MessageID string `gorm:"column:message_id;primaryKey"`
	AuthorID  string `gorm:"column:author_id;type:uuid"`
}

func (memberMessageRow) TableName() string { return "member_messages" }

type systemMessageRow struct {
	MessageID string `gorm:"column:message_id;primaryKey"`
	Type      string `gorm:"column:type"`
}

func (systemMessageRow) TableName() string { return "system_messages" }

type eventMessageRow struct {
	MessageID string `gorm:"column:message_id;primaryKey"`
	EventType string `gorm:"column:event_type"`
}

func (eventMessageRow) TableName() string { return "event_messages" }

type aiMessageRow struct {
	MessageID     string     `gorm:"column:message_id;primaryKey"`
	AGUIMessageID string     `gorm:"column:agui_message_id"`
	Model         *string    `gorm:"column:model"`
	Status        string     `gorm:"column:status"`
	FinishedAt    *time.Time `gorm:"column:finished_at"`
}

func (aiMessageRow) TableName() string { return "ai_messages" }

type toolCallRow struct {
	MessageID  string  `gorm:"column:message_id;primaryKey"`
	ToolCallID string  `gorm:"column:tool_call_id;primaryKey"`
	ToolName   string  `gorm:"column:tool_name"`
	Args       []byte  `gorm:"column:args"`
	Result     *string `gorm:"column:result"`
	Status     string  `gorm:"column:status"`
}

func (toolCallRow) TableName() string { return "tool_calls" }
