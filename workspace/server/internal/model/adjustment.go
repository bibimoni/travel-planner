package model

import (
	"slices"
	"time"
)

// AdjustmentStatus mirrors the adjustment_status enum in migrations/. There is no "refused" (UC-08-0004).
type AdjustmentStatus string

const (
	AdjustmentPending AdjustmentStatus = "pending"
	AdjustmentApplied AdjustmentStatus = "applied"
	AdjustmentExpired AdjustmentStatus = "expired"
)

// AdjustmentKind is what an alternative does to one stop of the lịch trình.
type AdjustmentKind string

const (
	AdjustLater   AdjustmentKind = "later"
	AdjustDrop    AdjustmentKind = "drop"
	AdjustReplace AdjustmentKind = "replace"
	// AdjustTravel changes how the nhóm gets to a stop, or back to the hotel.
	AdjustTravel AdjustmentKind = "travel"
	// AdjustReplan plans what is still ahead again, from the assistant only.
	AdjustReplan AdjustmentKind = "replan"
	// AdjustWarning is never a choice: it marks a change that says what no longer fits.
	AdjustWarning AdjustmentKind = "warning"
	// AdjustRefit drops the fewest stops that make the lịch trình fit the members there are now (UC-08-0003 1.2).
	AdjustRefit AdjustmentKind = "refit"
)

// The reasons Gin itself gives a proposal the assistant made; members choose from the list the API accepts.
const (
	AdjustReasonTired = "tired"
	AdjustReasonOther = "other"
)

// MaxAdjustmentNoteLen bounds the private note of a đề xuất điều chỉnh.
const MaxAdjustmentNoteLen = 500

// AdjustmentChoice names one alternative: what to do with which stop, and by which place to replace it.
type AdjustmentChoice struct {
	Kind AdjustmentKind
	Day  int
	// Seq is the stop; for AdjustTravel, one past the last stop means the chặng back to the hotel.
	Seq     int
	PlaceID string
	// Mode is the new way of travelling, for AdjustTravel only.
	Mode string
}

// AdjustmentChange is one difference from the lịch trình in force, in words.
type AdjustmentChange struct {
	Kind AdjustmentKind `json:"kind"`
	Text string         `json:"text"`
}

// Alternative is one checked way to change the lịch trình; it is stored only when a member sends it.
type Alternative struct {
	AdjustmentChoice
	// Revision changes with the lịch trình and with the outcome, so nobody sends what they did not see.
	Revision string
	Summary  string
	Changes  []AdjustmentChange
	// Plan is the whole lịch trình with the change.
	Plan Plan
}

// Adjustment is a ĐỀ XUẤT ĐIỀU CHỈNH of a chuyến đi.
type Adjustment struct {
	ID     string
	Status AdjustmentStatus
	Author Person
	// Reason is one of the reasons the API accepts.
	Reason string
	// Note is for the author and the Trưởng nhóm only.
	Note    string
	Summary string
	Changes []AdjustmentChange
	// Day is the number of the day that changes, the first one when more do.
	Day int
	// BasePlanID is the lịch trình it was made from; Plan is the copy that carries the change, in a list only what changes.
	BasePlanID string
	Plan       Plan
	CreatedAt  time.Time
	// PostedAt is nil while the hội thoại has not been told.
	PostedAt  *time.Time
	AppliedBy *Person
	AppliedAt *time.Time
}

// Replans tells whether these changes plan every day from the first changed one on again.
func Replans(changes []AdjustmentChange) bool {
	return slices.ContainsFunc(changes, func(change AdjustmentChange) bool { return change.Kind == AdjustReplan })
}
