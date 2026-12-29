// Package model holds the entities and domain errors shared by every layer.
// It is the bottom layer: it imports only the standard library.
package model

import (
	"crypto/sha256"
	"encoding/hex"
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
	// CoverURL is empty when the trip has no cover photo.
	CoverURL string
	// StartDate and EndDate are the trip's planned days, zero when nobody chose them yet.
	StartDate time.Time
	EndDate   time.Time
	// ScheduleID is the phương án the chuyến đi follows, empty until one is chốt.
	ScheduleID string
	// DestinationID is the điểm đến the trip stays in, empty until chosen.
	DestinationID string
	CreatedAt     time.Time
	ArchivedAt    *time.Time
}

// Revision changes with the editable fields, so an edit based on stale text can be refused (UC-03-0001).
func (t Trip) Revision() string {
	sum := sha256.Sum256([]byte(t.Name + "\x00" + t.Description + "\x00" + t.CoverURL + "\x00" + t.DestinationID + "\x00" +
		t.StartDate.Format(time.DateOnly) + "\x00" + t.EndDate.Format(time.DateOnly)))
	return hex.EncodeToString(sum[:8])
}

// TripSummary is one row of a person's own list of chuyến đi.
type TripSummary struct {
	Trip
	Role        MemberRole
	MemberCount int
	// Left tells that the person is no longer a member; only a list that asks for those trips has them.
	Left bool
}

// ParseTripState accepts an empty filter or one of the trip states.
func ParseTripState(state string) (TripStatus, error) {
	switch s := TripStatus(state); s {
	case "", TripPlanning, TripNotStarted, TripInProgress, TripEnded:
		return s, nil
	}
	return "", InvalidFields{"state": RuleNotAllowed}
}

const MaxTripNameLen = 200

// TripDraft is a validated request to create a trip.
type TripDraft struct {
	Name          string
	Description   string
	CoverURL      string
	DestinationID string
	// StartDate and EndDate are zero when the creator chose no days yet.
	StartDate time.Time
	EndDate   time.Time
}

// WithDates adds the planned days, written YYYY-MM-DD: both or neither, the end not before the start.
func (d TripDraft) WithDates(start, end string) (TripDraft, error) {
	if start == "" && end == "" {
		return d, nil
	}
	invalid := InvalidFields{}
	parse := func(field, value string) time.Time {
		day, err := time.Parse(time.DateOnly, value)
		switch {
		case value == "":
			invalid[field] = RuleRequired
		case err != nil:
			invalid[field] = RuleFormat
		}
		return day
	}
	d.StartDate, d.EndDate = parse("start_date", start), parse("end_date", end)
	if len(invalid) == 0 && d.EndDate.Before(d.StartDate) {
		invalid["end_date"] = RuleInvalid
	}
	if len(invalid) > 0 {
		return TripDraft{}, invalid
	}
	return d, nil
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
