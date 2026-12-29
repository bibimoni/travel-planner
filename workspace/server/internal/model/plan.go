package model

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// PlanStatus mirrors the plan_status enum in migrations/. Keeping marks a plan giữ.
type PlanStatus string

const (
	PlanSuggested PlanStatus = "suggested"
	PlanKept      PlanStatus = "kept"
)

// Itinerary type values of the itineraries table; this slice writes only plans.
const ItineraryTypePlan = "plan"

// MaxPlanNameLen bounds the optional name a member gives a kept phương án.
const MaxPlanNameLen = 120

// HoursUnknownNote and FeeUnknownNote are what a member reads when a place has no real value.
const (
	HoursUnknownNote = "chưa rõ giờ mở cửa"
	FeeUnknownNote   = "chưa rõ"
	// PlanTotalUnknownFeeNote tells a member the total leaves an unknown stop fee out.
	PlanTotalUnknownFeeNote = "chưa gồm phí chưa rõ"
	// PlanShortfallNote takes the found and the requested count; it never claims that no other plan exists.
	PlanShortfallNote = "Tìm được %d/%d phương án: hệ thống chưa tìm thêm được phương án nào ghé địa điểm khác với điều kiện hiện tại. Để có thêm lựa chọn, bạn có thể thử tăng ngân sách, thêm ngày, hoặc bớt địa điểm bắt buộc và địa điểm cần tránh."
)

// MaxPlanDays is the longest chuyến đi the instance builder plans; the worker
// dead-letters a longer instance, so the two limits are the same report rule.
const MaxPlanDays = 7

// PlanRequest is what a member asked for when they pressed Gợi ý phương án: the days,
// the money budget in đồng, and any places they named for this suggestion only.
type PlanRequest struct {
	Days          int
	PlanCount     int
	BudgetVND     int64
	MaxLegMinutes *float64
	// HotelPlaceID is the base hotel the member chose for this suggestion; empty uses the điểm đến's hotel.
	HotelPlaceID string
	// MustVisit places are mandatory for the whole nhóm; Avoid place ids are removed from
	// the instance. Personal avoid keyword lists never remove a place from the nhóm.
	MustVisit []string
	Avoid     []string
	// PlaceIDs are the only places the solver chooses from, next to those the members asked for; empty means all.
	PlaceIDs []string
	// TravelModes are the ways the solver may choose from on every chặng; empty means the configured ones.
	TravelModes []string
	// OwnVehicle is what the nhóm drives itself on OwnVehicleDays, or on every day when none is named.
	OwnVehicle     string
	OwnVehicleDays []int
	// Limits make the days lighter than the nhóm's own preferences do.
	Limits PlanLimits
	// AskedBy is whose choice MaxLegMinutes, MustVisit and Avoid were.
	AskedBy string
}

// PlanLimits are what a member who wants lighter days asks for; a zero field limits nothing.
type PlanLimits struct {
	MaxStopsPerDay int `json:"max_stops_per_day,omitempty"`
	// DayStart is the time, HH:MM, nobody leaves the hotel before.
	DayStart string `json:"day_start,omitempty"`
	// Pace is the travel_pace whose energy limit nobody passes.
	Pace string `json:"pace,omitempty"`
}

// PlanPreference is one member's YÊU CẦU CÁ NHÂN for the trip, flattened from the
// requirement row and its three multi-valued tables.
type PlanPreference struct {
	UserID       string
	PlaceTypes   []string
	Activities   []string
	AvoidItems   []string
	TravelPace   string
	BudgetMaxVND int64
}

// PlanMember is one person the plan must serve: their active stint in the nhóm, plus
// whatever preference the builder found for them (profile, then trip requirement).
type PlanMember struct {
	UserID      string
	DisplayName string
	Role        MemberRole
	// Pace is travel_pace, used to pick the fatigue limit.
	Pace string
	// PlaceTypes, Activities and Avoid hold the member's declared preference keywords.
	PlaceTypes []string
	Activities []string
	Avoid      []string
	// MustVisit and Preferred are this member's explicit place choices for the trip.
	MustVisit []string
	Preferred []string
}

// PlaceFact tells where the hours or the fee of a place are from; the zero value means nobody knows them.
type PlaceFact struct {
	State  string
	Source string
	// CheckedOn is the day somebody looked, as YYYY-MM-DD.
	CheckedOn string
}

// NewPlaceFact is empty for a value nobody knows.
func NewPlaceFact(state, source string, checkedOn *time.Time) PlaceFact {
	if state == "" || state == PlaceFactUnknown {
		return PlaceFact{}
	}
	fact := PlaceFact{State: state, Source: source}
	if checkedOn != nil {
		fact.CheckedOn = checkedOn.Format(time.DateOnly)
	}
	return fact
}

// ItineraryItem is one stop of a phương án, with the times converted to the trip's own
// dates in Asia/Ho_Chi_Minh.
type ItineraryItem struct {
	DayNo     int
	SeqNo     int
	PlaceID   string
	PlaceName string
	Category  string
	ArriveAt  time.Time
	DepartAt  time.Time
	// EstCostVND is the fee for one person.
	EstCostVND   int64
	Lat          float64
	Lon          float64
	Phone        string
	HoursUnknown bool
	FeeUnknown   bool
	// HoursFrom and FeeFrom are what the catalog says now.
	HoursFrom PlaceFact
	FeeFrom   PlaceFact
	// Travel is the chặng that ends here; nil for a lịch trình from before the ways were stored.
	Travel *TravelLeg
}

// PlanDay is one day of a phương án in display order.
type PlanDay struct {
	Day       int
	StartBase string
	EndBase   string
	Items     []ItineraryItem
	// Return is the chặng back to the hotel after the last stop; nil as ItineraryItem.Travel is.
	Return *TravelLeg
}

// DayPaths are the chặng of one day as a map draws them, in the order of travel.
type DayPaths struct {
	Day  int
	Legs []LegPath
}

// LegPath is one chặng: Path holds [lat, lon] points, only the two ends when Straight. Mode is empty for a lịch trình
// from before the ways were stored.
type LegPath struct {
	FromPlaceID string
	ToPlaceID   string
	Mode        string
	Straight    bool
	Path        [][2]float64
}

// Plan is a PHƯƠNG ÁN LỊCH TRÌNH: the solver's checked plan, stored per suggestion and
// optionally kept by a member.
type Plan struct {
	ID         string
	TripID     string
	RequestID  string
	Title      string
	Status     PlanStatus
	KeptBy     string
	KeptByName string
	KeptAt     *time.Time
	StartDate  time.Time
	EndDate    time.Time
	// People and LodgingVND are what the plan was solved for: how many pay the fees, and the hotel for all nights.
	People       int
	LodgingVND   int64
	TotalCostVND int64
	Notes        []string
	Days         []PlanDay
	CreatedAt    time.Time
	// Outline is the khung the plan was made from, with its transfers and ngày nghỉ; nil without one.
	Outline *Outline
	// Served tells how well each member is served over the whole chuyến đi; only for a plan with a khung.
	Served []MemberServed
	// Invalidated is a phương án made before the nhóm lost a member who had declared: mất hiệu lực.
	Invalidated bool
	// ForGroup is one the system suggested again for the whole nhóm, not for one member.
	ForGroup bool
}

// SuggestionRun is the phương án one gợi ý of a member produced (UC-07-0001 10.2).
type SuggestionRun struct {
	RequestID string
	CreatedAt time.Time
	ForGroup  bool
	Plans     []Plan
}

// SuggestionRuns groups phương án by the yêu cầu that produced them, newest first.
func SuggestionRuns(plans []Plan) []SuggestionRun {
	byRequest := make(map[string]int, len(plans))
	var runs []SuggestionRun
	for _, plan := range plans {
		at, seen := byRequest[plan.RequestID]
		if !seen {
			at = len(runs)
			byRequest[plan.RequestID] = at
			runs = append(runs, SuggestionRun{RequestID: plan.RequestID, CreatedAt: plan.CreatedAt, ForGroup: plan.ForGroup})
		}
		runs[at].Plans = append(runs[at].Plans, plan)
		if plan.CreatedAt.Before(runs[at].CreatedAt) {
			runs[at].CreatedAt = plan.CreatedAt
		}
	}
	slices.SortStableFunc(runs, func(a, b SuggestionRun) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return runs
}

// EveryDay are the days of the plan from the first to the last, those without a stop included.
func (p Plan) EveryDay() []PlanDay {
	planned := map[int]PlanDay{}
	for _, day := range p.Days {
		planned[day.Day] = day
	}
	days := make([]PlanDay, 0, p.DayCount())
	for number := 1; number <= p.DayCount(); number++ {
		day := planned[number]
		day.Day = number
		days = append(days, day)
	}
	return days
}

// MemberServed compares the places of a phương án with the ones that suit this member best.
type MemberServed struct {
	UserID string
	Name   string
	// Percent is what the visited places are worth to them, of what as many of their own favourites would be.
	Percent int
}

// Fares is what all chặng of the plan cost the nhóm, from low to high.
func (p Plan) Fares() (low, high int64) {
	add := func(leg *TravelLeg) {
		if leg != nil {
			low, high = low+leg.FareLowVND, high+leg.FareHighVND
		}
	}
	for _, day := range p.Days {
		for _, stop := range day.Items {
			add(stop.Travel)
		}
		add(day.Return)
	}
	return low, high
}

// Cost is the total a member reads, for the whole nhóm as the budget counts it: the fees of every person, the high end
// of the fares, the hotel and the tickets the nhóm typed in.
func (p Plan) Cost() int64 {
	_, total := p.Fares()
	total += p.LodgingVND + p.Outline.TransferCost()
	for _, day := range p.Days {
		for _, stop := range day.Items {
			total += stop.EstCostVND * int64(p.People)
		}
	}
	return total
}

// PlanReasonMustVisitUnschedulable is the reason a required place cannot be put in any plan.
const PlanReasonMustVisitUnschedulable = "MUST_VISIT_UNSCHEDULABLE"

// DayCount is how many days the plan spans, days without a stop included.
func (p Plan) DayCount() int { return int(p.EndDate.Sub(p.StartDate).Hours()/24) + 1 }

// Kept reports whether this phương án is in the chuyến đi's kept list.
func (p Plan) Kept() bool { return p.Status == PlanKept }

// DefaultPlanName is "Phương án N", numbered in the order the chuyến đi's plans were kept.
func DefaultPlanName(number int) string { return "Phương án " + strconv.Itoa(number) }

// NewPlanName validates the optional name a member gives when keeping a phương án.
func NewPlanName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if len([]rune(name)) > MaxPlanNameLen {
		return "", InvalidFields{"name": RuleTooLong}
	}
	return name, nil
}

// NewPlanRequest validates a Gợi ý phương án before anything is queued: the solver needs
// days and a budget, and this slice never plans beyond model.MaxPlanDays.
func NewPlanRequest(raw PlanRequest, maxDays, maxPlanCount int) (PlanRequest, error) {
	if maxDays <= 0 {
		maxDays = MaxPlanDays
	}
	fields := InvalidFields{}
	if raw.Days < 1 {
		fields["days"] = RuleRequired
	} else if raw.Days > maxDays {
		fields["days"] = RuleInvalid
	}
	if raw.PlanCount < 1 || raw.PlanCount > maxPlanCount {
		fields["plan_count"] = RuleInvalid
	}
	if raw.BudgetVND <= 0 {
		fields["budget_vnd"] = RuleRequired
	}
	for _, mode := range raw.TravelModes {
		if TravelName(mode) == "" || OwnVehicle(mode) {
			fields["travel_modes"] = RuleNotAllowed
		}
	}
	if raw.OwnVehicle != "" && !OwnVehicle(raw.OwnVehicle) {
		fields["own_vehicle"] = RuleNotAllowed
	}
	for _, day := range raw.OwnVehicleDays {
		if day < 1 || day > raw.Days || raw.OwnVehicle == "" {
			fields["own_vehicle_days"] = RuleInvalid
		}
	}
	if len(fields) > 0 {
		return PlanRequest{}, fields
	}
	return PlanRequest{
		TravelModes: raw.TravelModes, OwnVehicle: raw.OwnVehicle, OwnVehicleDays: raw.OwnVehicleDays,
		Days: raw.Days, PlanCount: raw.PlanCount, BudgetVND: raw.BudgetVND, MaxLegMinutes: raw.MaxLegMinutes,
		Limits: raw.Limits, HotelPlaceID: raw.HotelPlaceID, MustVisit: raw.MustVisit, Avoid: raw.Avoid, AskedBy: raw.AskedBy, PlaceIDs: raw.PlaceIDs,
	}, nil
}

// MemberFit is MỨC ĐÁP ỨNG: how many wishes of a member's confirmed declaration a phương án meets, counting only
// what the reader may see. A member with none is in the list with Total 0.
type MemberFit struct {
	Person
	Met   int
	Total int
	Unmet []UnmetWish
}

// UnmetWish names the declaration field a phương án does not meet, and the place it leaves out if it is about one.
type UnmetWish struct {
	Field   string
	PlaceID string
}
