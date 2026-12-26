package model

// State of a place's hours or fee provenance (matches the check constraints on places).
const (
	PlaceFactUnknown   = "unknown"
	PlaceFactOSM       = "osm"
	PlaceFactPrepared  = "prepared"
	PlaceFactConfirmed = "confirmed"
)

// Origin of one place activity row (matches the check constraint on place_activities).
const (
	ActivityOriginRule      = "rule"
	ActivityOriginAI        = "ai"
	ActivityOriginConfirmed = "confirmed"
)

// DefaultFeeKind is the model's fee convention when the source gives no fee kind.
const DefaultFeeKind = "per_person"

// Operating status of a place row (matches the operating_status enum on places).
const (
	PlaceOperatingActive = "active"
	PlaceOperatingClosed = "closed"
)

// Verification state of a place row (matches the verification_status enum on places).
const (
	PlaceVerificationVerified   = "verified"
	PlaceVerificationUnverified = "unverified"
)

// BodyMassKG is the report's fixed body mass: every member counts as 60 kg.
const BodyMassKG = 60.0

// Weekday indices used by opening windows: 0 is Monday, 6 is Sunday.
const DaysPerWeek = 7

// Destination is a ĐIỂM ĐẾN: a city a trip stays in, with its default hotel.
type Destination struct {
	ID           string
	Name         string
	Province     string
	HotelPlaceID string
}

// WeekdayIndex turns a Go Sunday=0 weekday into the Monday=0 index stored in the database.
func WeekdayIndex(weekday int) int { return (weekday + 6) % 7 }
