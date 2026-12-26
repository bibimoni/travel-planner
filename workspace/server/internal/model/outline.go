package model

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

// OutlineStatus mirrors the check on trip_outlines.status in migrations/.
type OutlineStatus string

const (
	OutlineDraft     OutlineStatus = "draft"
	OutlineConfirmed OutlineStatus = "confirmed"
)

// The ways to travel between two điểm đến, as config names them.
const (
	TransferFlight = "flight"
	TransferTrain  = "train"
	TransferCoach  = "coach"
)

var transferNames = map[string]string{TransferFlight: "máy bay", TransferTrain: "tàu hỏa", TransferCoach: "xe khách"}

// TransferName is what a member reads for a way to travel between two điểm đến; empty for an unknown one.
func TransferName(mode string) string { return transferNames[mode] }

// TransferModes are the ways to travel between two điểm đến, in the order a form shows them.
func TransferModes() []string { return []string{TransferFlight, TransferTrain, TransferCoach} }

// TransferChangeNote marks a transfer the chuyến đi no longer takes. The app cannot know whether it is refunded.
const TransferChangeNote = "cần đổi hoặc hủy"

// Outline is a KHUNG CHUYẾN ĐI: where the nhóm stays, how it travels in between and which days are ngày nghỉ. A phương
// án keeps the copy it was planned from.
type Outline struct {
	// Version grows with every write, so that nobody overwrites what they did not see; 0 before the first.
	Version   int       `json:"version"`
	StartDate time.Time `json:"start_date"`
	BudgetVND int64     `json:"budget_vnd"`
	Stays     []Stay    `json:"stays"`
	// Transfers[i] leads from Stays[i] to Stays[i+1].
	Transfers []Transfer `json:"transfers"`
	// Dropped are the transfers a changed lịch trình no longer takes; the nhóm still has to change or cancel them.
	Dropped []Transfer `json:"dropped,omitempty"`
	// Asked is what the phương án was planned with besides the khung; nil in the khung itself.
	Asked *OutlineAsked `json:"asked,omitempty"`
}

// Stay is one điểm đến of a khung.
type Stay struct {
	DestinationID string `json:"destination_id"`
	Destination   string `json:"destination"`
	HotelPlaceID  string `json:"hotel_place_id"`
	Hotel         string `json:"hotel"`
	Days          int    `json:"days"`
	// RestDays are the ngày nghỉ, counted from the first day of the stay.
	RestDays []int `json:"rest_days,omitempty"`
	// BudgetVND is the part of the budget the nhóm gives this stay; 0 leaves the split to the number of days.
	BudgetVND int64 `json:"budget_vnd,omitempty"`
	// Failed says why the solver planned nothing here; only in a phương án.
	Failed string `json:"failed,omitempty"`
}

// Transfer is how the nhóm travels from one điểm đến to the next. What it booked has times; anything else is a block
// with the typical minutes from config, and never a time or a price.
type Transfer struct {
	FromID   string     `json:"from_id"`
	From     string     `json:"from"`
	ToID     string     `json:"to_id"`
	To       string     `json:"to"`
	Mode     string     `json:"mode"`
	Code     string     `json:"code,omitempty"`
	DepartAt *time.Time `json:"depart_at,omitempty"`
	ArriveAt *time.Time `json:"arrive_at,omitempty"`
	// PriceVND is what the nhóm typed in, for all of them; nil when nobody knows it.
	PriceVND *int64 `json:"price_vnd,omitempty"`
	// TypicalMinutes and Source are from config.
	TypicalMinutes int    `json:"typical_minutes,omitempty"`
	Source         string `json:"source,omitempty"`
}

// None tells that the two stays are one long one in the same city, with nothing to travel in between.
func (t Transfer) None() bool { return t.FromID != "" && t.FromID == t.ToID }

// Booked tells whether the nhóm typed in the times.
func (t Transfer) Booked() bool { return t.DepartAt != nil && t.ArriveAt != nil }

// Name is the transfer in words, without its times.
func (t Transfer) Name() string {
	name := fmt.Sprintf("%s → %s bằng %s", t.From, t.To, TransferName(t.Mode))
	if t.Code != "" {
		name += " " + t.Code
	}
	return name
}

// TypicalText says how long a transfer nobody booked usually takes, and that it is only that.
func (t Transfer) TypicalText() string {
	return fmt.Sprintf("Chưa đặt vé; thường mất khoảng %d phút (nguồn: %s)", t.TypicalMinutes, t.Source)
}

// OutlineAsked is what planning a part of the phương án again has to respect as well.
type OutlineAsked struct {
	MaxLegMinutes  *float64 `json:"max_leg_minutes,omitempty"`
	MustVisit      []string `json:"must_visit,omitempty"`
	Avoid          []string `json:"avoid,omitempty"`
	TravelModes    []string `json:"travel_modes,omitempty"`
	OwnVehicle     string   `json:"own_vehicle,omitempty"`
	OwnVehicleDays []int    `json:"own_vehicle_days,omitempty"`
	// Suggestion is what the first gợi ý from the khung asked for, for making it again after a member left.
	Suggestion json.RawMessage `json:"suggestion,omitempty" swaggerignore:"true"`
}

// OutlineProblem is one reason a khung cannot be confirmed yet.
type OutlineProblem struct {
	Field string `json:"field"`
	Text  string `json:"text"`
}

// TripOutline is the khung of a chuyến đi as stored.
type TripOutline struct {
	Outline
	Status    OutlineStatus
	UpdatedBy string
	UpdatedAt time.Time
	// Problems are worked out at every read; a khung with any cannot be confirmed.
	Problems []OutlineProblem
}

// DayCount is how many days the whole khung has.
func (o Outline) DayCount() (days int) {
	for _, stay := range o.Stays {
		days += stay.Days
	}
	return days
}

// EndDate is the last day of the last stay.
func (o Outline) EndDate() time.Time { return o.StartDate.AddDate(0, 0, max(o.DayCount(), 1)-1) }

// Range are the first and the last day of a stay, counted over the whole chuyến đi from 1.
func (o Outline) Range(stay int) (first, last int) {
	first = 1
	for _, before := range o.Stays[:stay] {
		first += before.Days
	}
	return first, first + o.Stays[stay].Days - 1
}

// StayOn is the stay of one day of the chuyến đi, -1 outside it.
func (o Outline) StayOn(day int) int {
	return slices.IndexFunc(o.Stays, func(stay Stay) bool {
		day -= stay.Days
		return day <= 0
	})
}

// DayOn is the day of the chuyến đi on the date of a local time, below 1 before it begins.
func (o Outline) DayOn(local time.Time) int {
	date := func(at time.Time) time.Time { return time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, time.UTC) }
	return int(date(local).Sub(date(o.StartDate)).Hours()/24) + 1
}

// RestDay tells whether a day of the chuyến đi is a ngày nghỉ.
func (o *Outline) RestDay(day int) bool {
	if o == nil {
		return false
	}
	stay := o.StayOn(day)
	if day < 1 || stay < 0 {
		return false
	}
	first, _ := o.Range(stay)
	return slices.Contains(o.Stays[stay].RestDays, day-first+1)
}

// TransferCost is what the nhóm typed in for its transfers. One it no longer takes counts as well: nobody knows
// whether it is refunded.
func (o *Outline) TransferCost() (total int64) {
	if o == nil {
		return 0
	}
	for _, transfer := range slices.Concat(o.Transfers, o.Dropped) {
		if transfer.PriceVND != nil {
			total += *transfer.PriceVND
		}
	}
	return total
}

// Text is the khung in one line.
func (o Outline) Text() string {
	parts := make([]string, 0, 2*len(o.Stays))
	for index, stay := range o.Stays {
		if index > 0 && index <= len(o.Transfers) && !o.Transfers[index-1].None() {
			parts = append(parts, TransferName(o.Transfers[index-1].Mode))
		}
		parts = append(parts, fmt.Sprintf("%s %d ngày", cmp.Or(stay.Destination, "?"), stay.Days))
	}
	return strings.Join(parts, " → ")
}

// Clone copies the khung, so that a change to one never shows in the other.
func (o Outline) Clone() Outline {
	o.Stays, o.Transfers, o.Dropped = slices.Clone(o.Stays), slices.Clone(o.Transfers), slices.Clone(o.Dropped)
	return o
}
