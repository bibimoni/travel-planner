// Package model holds the entities and domain errors shared by every layer.
// It is the bottom layer: it imports only the standard library.
package model

import (
	"strings"
	"time"
	"unicode/utf8"
)

// TripStatus mirrors the trip_status enum in migrations/.
type TripStatus string

const (
	TripPlanning   TripStatus = "planning"    // đang lên kế hoạch
	TripNotStarted TripStatus = "not_started" // chưa bắt đầu
	TripInProgress TripStatus = "in_progress" // đang diễn ra
	TripEnded      TripStatus = "ended"       // đã kết thúc
)

// Trip is a CHUYẾN ĐI. It always has exactly one group (NHÓM),
// and the group always has exactly one conversation (HỘI THOẠI).
type Trip struct {
	ID             string
	GroupID        string
	ConversationID string // Matrix room_id
	Name           string
	Description    string
	Status         TripStatus
	// StartDate and EndDate are the trip's planned days, zero when nobody chose them yet.
	StartDate  time.Time
	EndDate    time.Time
	CreatedAt  time.Time
	ArchivedAt *time.Time
}

const MaxTripNameLen = 200

// TripDraft is a validated request to create a trip.
type TripDraft struct {
	Name        string
	Description string
}

// NewTripDraft trims and validates the fields a new trip needs.
func NewTripDraft(name, description string) (TripDraft, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return TripDraft{}, InvalidFields{"name": RuleRequired}
	}
	if utf8.RuneCountInString(name) > MaxTripNameLen {
		return TripDraft{}, InvalidFields{"name": RuleTooLong}
	}
	return TripDraft{Name: name, Description: strings.TrimSpace(description)}, nil
}
