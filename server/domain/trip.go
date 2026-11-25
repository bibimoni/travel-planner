// Package domain holds the entities and errors shared by every layer.
// It imports nothing from the other packages in this module.
package domain

import "time"

// TripStatus mirrors the trip_status enum in the migration.
type TripStatus string

const (
	TripPlanning   TripStatus = "planning"    // đang lên kế hoạch
	TripNotStarted TripStatus = "not_started" // chưa bắt đầu
	TripInProgress TripStatus = "in_progress" // đang diễn ra
	TripEnded      TripStatus = "ended"       // đã kết thúc
)

// Trip is a CHUYẾN ĐI. Every trip owns exactly one group (NHÓM).
type Trip struct {
	ID          string
	GroupID     string
	Name        string
	Description string
	Status      TripStatus
	CreatedAt   time.Time
}
