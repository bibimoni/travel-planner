package model

import (
	"slices"
	"time"
)

// WarningKind is what a cảnh báo hành trình is about.
type WarningKind string

const (
	// WarnBooking is a booked transfer the nhóm may miss.
	WarnBooking WarningKind = "booking"
	// WarnUnfit is a stop that no longer fits: closed, or reached too late to visit.
	WarnUnfit   WarningKind = "unfit"
	WarnLate    WarningKind = "late"
	WarnStorm   WarningKind = "storm"
	WarnRain    WarningKind = "rain"
	WarnHoliday WarningKind = "holiday"
)

// WarningSource is where a problem was learned.
type WarningSource string

const (
	FromTraffic  WarningSource = "traffic"
	FromWeather  WarningSource = "weather"
	FromEstimate WarningSource = "estimate"
)

// Warning is a CẢNH BÁO HÀNH TRÌNH: what one look at a running chuyến đi found. It never changes the lịch trình.
type Warning struct {
	ID     string
	TripID string
	// PlanID is the lịch trình it was told for.
	PlanID    string
	Problems  []WarningProblem
	CreatedAt time.Time
	// NotifiedAt and PostedAt are nil while the thông báo or the message in the hội thoại is still to be sent.
	NotifiedAt *time.Time
	PostedAt   *time.Time
}

// Urgent tells whether a booking or a required place is at risk.
func (w Warning) Urgent() bool { return UrgentProblems(w.Problems) }

// UrgentProblems tells whether one of them is about a booking or a required place.
func UrgentProblems(problems []WarningProblem) bool {
	return slices.ContainsFunc(problems, func(problem WarningProblem) bool { return problem.Urgent })
}

// WarningProblem is one thing that may no longer work.
type WarningProblem struct {
	// Key names the problem, so that the nhóm hears of it once.
	Key    string      `json:"key"`
	Kind   WarningKind `json:"kind"`
	Text   string      `json:"text"`
	Urgent bool        `json:"urgent,omitempty"`
	// Source is what it comes from: live traffic, the forecast, or road times that are only an estimate; empty otherwise.
	Source WarningSource `json:"source,omitempty"`
	// Day, Seq, PlaceID and ArriveAt are the stop; a holiday has only its day.
	Day      int       `json:"day"`
	Seq      int       `json:"seq,omitempty"`
	PlaceID  string    `json:"place_id,omitempty"`
	ArriveAt time.Time `json:"arrive_at"`
	// Until is when nothing can be done about it any more.
	Until   time.Time       `json:"until"`
	Options []WarningOption `json:"options,omitempty"`
	// Solved is set when a complete look at a changed lịch trình no longer finds it. It stays stored as told.
	Solved bool `json:"solved,omitempty"`
	// Leg is the slow chặng a problem of live traffic comes from.
	Leg *WarningLeg `json:"leg,omitempty"`
	// PlanID is the lịch trình the problem and its options were last worked out from.
	PlanID string `json:"plan_id,omitempty"`
}

// WarningLeg names a chặng by the places it joins and the way it is travelled; the hotel is "".
type WarningLeg struct {
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	Mode string `json:"mode"`
}

// Leg is the chặng of a day that leads to its stop item, one past the last for the way back.
func (d PlanDay) Leg(item int) (leg WarningLeg) {
	if item > 0 {
		leg.From = d.Items[item-1].PlaceID
	}
	way := d.Return
	if item < len(d.Items) {
		leg.To, way = d.Items[item].PlaceID, d.Items[item].Travel
	}
	if way != nil {
		leg.Mode = way.Mode
	}
	return leg
}

// HasLeg tells whether the lịch trình still travels this chặng that way on that day.
func (p Plan) HasLeg(day int, leg WarningLeg) bool {
	for _, planned := range p.Days {
		for item := 0; planned.Day == day && item <= len(planned.Items); item++ {
			if planned.Leg(item) == leg {
				return true
			}
		}
	}
	return false
}

// WarningOption is a checked alternative as it was when the warning was made; a member sends it as a đề xuất.
type WarningOption struct {
	Kind         AdjustmentKind `json:"kind"`
	Day          int            `json:"day"`
	Seq          int            `json:"seq"`
	PlaceID      string         `json:"place_id,omitempty"`
	Mode         string         `json:"travel_mode,omitempty"`
	Revision     string         `json:"revision"`
	Summary      string         `json:"summary"`
	CostDeltaVND int64          `json:"cost_delta_vnd"`
}

// How the live sources did when a chuyến đi was last looked at.
const (
	TrafficLive     = "live"
	TrafficEstimate = "estimate"

	WeatherAvailable   = "available"
	WeatherUnavailable = "unavailable"
	WeatherNotNeeded   = "not_needed"
)

// TripWatch is the last look at a running chuyến đi.
type TripWatch struct {
	// CheckedAt is nil before the first one.
	CheckedAt *time.Time
	Traffic   string
	Weather   string
}

// DayFacts are what is known of a day without any outside service.
type DayFacts struct {
	Sunrise time.Time
	Sunset  time.Time
	Holiday string
}
