package model

import "time"

// PreferenceProfile is the caller's lasting sở thích, independent of any chuyến đi.
type PreferenceProfile struct {
	UserID      string
	FreeText    string
	PlaceTypes  []string
	Activities  []string
	Avoid       []string
	TravelPace  string
	RespondedAt *time.Time
}
