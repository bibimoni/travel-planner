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
	// MustVisit places are mandatory for the whole nhóm; Avoid place ids are removed from
	// the instance. Personal avoid keyword lists never remove a place from the nhóm.
	MustVisit []string
	Avoid     []string
	// AskedBy is whose choice MaxLegMinutes, MustVisit and Avoid were.
	AskedBy string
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

// ItineraryItem is one stop of a phương án, with the times converted to the trip's own
// dates in Asia/Ho_Chi_Minh.
type ItineraryItem struct {
	DayNo      int
	SeqNo      int
	PlaceID    string
	PlaceName  string
	Category   string
	ArriveAt   time.Time
	DepartAt   time.Time
	EstCostVND int64
	Lat        float64
	Lon        float64
	Phone      string
}

// PlanDay is one day of a phương án in display order.
type PlanDay struct {
	Day       int
	StartBase string
	EndBase   string
	Items     []ItineraryItem
}

// Plan is a PHƯƠNG ÁN LỊCH TRÌNH: the solver's checked plan, stored per suggestion and
// optionally kept by a member.
type Plan struct {
	ID           string
	TripID       string
	RequestID    string
	Title        string
	Status       PlanStatus
	KeptBy       string
	KeptByName   string
	KeptAt       *time.Time
	StartDate    time.Time
	EndDate      time.Time
	TotalCostVND int64
	Days         []PlanDay
	CreatedAt    time.Time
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
	if len(fields) > 0 {
		return PlanRequest{}, fields
	}
	return PlanRequest{
		Days: raw.Days, PlanCount: raw.PlanCount, BudgetVND: raw.BudgetVND, MaxLegMinutes: raw.MaxLegMinutes,
		MustVisit: raw.MustVisit, Avoid: raw.Avoid, AskedBy: raw.AskedBy,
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
