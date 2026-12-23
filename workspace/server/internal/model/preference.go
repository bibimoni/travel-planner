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

// PaceName is a travel_pace as members read it; empty for one that does not exist.
func PaceName(pace string) string {
	return map[string]string{"relaxed": "Nhẹ nhàng", "normal": "Vừa phải", "fast": "Nhanh"}[pace]
}
