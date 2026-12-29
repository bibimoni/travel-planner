package model

import "slices"

// TrackingSettings is how one person follows any chuyến đi (UC-08-0002). Positions never reach the server.
type TrackingSettings struct {
	GPS           bool
	Hints         bool
	RadiusM       int
	RemindMinutes int
}

// What a person may choose (UC-08-0002).
var (
	trackingRadiiM        = []int{50, 100, 300}
	trackingRemindMinutes = []int{10, 15, 30}
)

// What a person who never chose gets; the database holds the defaults of the two switches.
const (
	DefaultTrackingRadiusM       = 100
	DefaultTrackingRemindMinutes = 15
)

// Validate refuses a radius or a reminder time outside the allowed sets.
func (s TrackingSettings) Validate() error {
	fields := InvalidFields{}
	if !slices.Contains(trackingRadiiM, s.RadiusM) {
		fields["radius_m"] = RuleNotAllowed
	}
	if !slices.Contains(trackingRemindMinutes, s.RemindMinutes) {
		fields["remind_minutes"] = RuleNotAllowed
	}
	if len(fields) > 0 {
		return fields
	}
	return nil
}
