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
	TripID      string           `gorm:"column:trip_id;type:uuid;primaryKey;default:gen_random_uuid()"`
	GroupID     string           `gorm:"column:group_id;type:uuid"`
	Name        string           `gorm:"column:name"`
	Description *string          `gorm:"column:description"`
	Status      model.TripStatus `gorm:"column:status;default:planning"`
	CreatedAt   time.Time        `gorm:"column:created_at;default:now()"`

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
	}
	if r.Description != nil {
		t.Description = *r.Description
	}
	return t
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
