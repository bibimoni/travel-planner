// Package service holds reusable business operations and integrations with external systems.
//
// Layer rule: imports model and repository only. Use cases call services; services call
// repositories. Each service is an exported interface plus an unexported implementation.
package service

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// The solver instance (spip-instance/1) the Rust worker solves. Field names and shapes
// are the worker's (workspace/worker/src/solver/model.rs), so a rename here breaks the
// worker instead of the compiler: keep the JSON tags literal.

const solverInstanceSchema = "spip-instance/1"

// Where the solver's member values come from when a member is only known by their
// account: the seed's own archetype weights, so a member without a yêu cầu cá nhân still
// gets a sane plan.
const neutralMemberValue = 1.0

// DefaultPlanCount re-exports common's request default without letting the usecase layer invert the DAG.
const DefaultPlanCount = common.DefaultPlanCount

type solverInstance struct {
	Schema       string             `json:"schema"`
	ID           string             `json:"id"`
	Provenance   map[string]any     `json:"provenance"`
	Config       solverConfig       `json:"config"`
	Party        solverParty        `json:"party"`
	Travel       solverTravel       `json:"travel"`
	Places       []solverPlace      `json:"places"`
	StartBase    string             `json:"start_base"`
	LodgingCost  map[string]float64 `json:"lodging_cost"`
	EndBaseFixed string             `json:"end_base_fixed"`
}

type solverConfig struct {
	Days            int       `json:"days"`
	DayStartAbs     []float64 `json:"day_start_abs"`
	DayBudget       []float64 `json:"day_budget"`
	MoneyBudget     float64   `json:"money_budget"`
	KAlternatives   int       `json:"k_alternatives"`
	MinDiversity    float64   `json:"min_diversity"`
	LambdaDay       float64   `json:"lambda_day"`
	LambdaMember    float64   `json:"lambda_member"`
	CostWeightMoney float64   `json:"cost_weight_money"`
	CostWeightTime  float64   `json:"cost_weight_time"`
	TravelMode      string    `json:"travel_mode"`
}

type solverParty struct {
	Members       []solverMember     `json:"members"`
	Normalizers   map[string]float64 `json:"normalizers"`
	FatigueLimit  map[string]float64 `json:"fatigue_limit"`
	MaxLegMinutes *float64           `json:"max_leg_minutes,omitempty"`
}

type solverMember struct {
	ID     string  `json:"id"`
	Weight float64 `json:"weight"`
}

type solverTravel struct {
	Modes   map[string]solverMode `json:"modes"`
	Buckets [][3]float64          `json:"buckets"`
	Matrix  any                   `json:"matrix"`
}

type solverMode struct {
	SpeedKMH      float64 `json:"speed_kmh"`
	CostPerKM     float64 `json:"cost_per_km"`
	CostKind      string  `json:"cost_kind"`
	FatiguePerMin float64 `json:"fatigue_per_min"`
}

type solverPlace struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Kind      string              `json:"kind"`
	Lat       float64             `json:"lat"`
	Lon       float64             `json:"lon"`
	Duration  float64             `json:"duration"`
	Fee       float64             `json:"fee"`
	FeeKind   string              `json:"fee_kind"`
	Windows   map[string][][2]int `json:"windows"`
	Capacity  *int                `json:"capacity,omitempty"`
	Mandatory bool                `json:"mandatory"`
	Values    map[string]float64  `json:"values"`
	Fatigue   float64             `json:"fatigue"`
	Category  string              `json:"category"`
	Tags      []string            `json:"tags"`
}

// Place is one ĐỊA ĐIỂM the builder may put in an instance: a seeded place, its daily
// opening schedule and the price in đồng.
type Place struct {
	PlaceID      string
	RefID        string
	Name         string
	Category     string
	Kind         string // "poi" or "base"
	Lat          float64
	Lon          float64
	CostVND      int64
	VisitMinutes int
	FeeKind      string
	// Windows are the place's opening windows in minutes after midnight, one daily schedule.
	Windows  []Window
	Fatigue  float64
	Capacity *int
	OSMTags  map[string]any
}

// Window is one opening span of a place, in minutes after the day's midnight.
type Window struct {
	Open  int
	Close int
}

// TravelMode is one way of getting around, as the solver and the seed data define it.
type TravelMode struct {
	SpeedKMH         float64
	CostPerKM        float64
	CostKind         string
	FatiguePerMinute float64
}

// ValueWeights are the per-member value weights (config, never in code).
type ValueWeights struct {
	Base            float64
	Similarity      float64
	PreferredFactor float64
}

// PlaceTagRule adds Tag when any configured category or exact OSM key/value matches.
type PlaceTagRule struct {
	Tag        string
	Categories []string
	OSMTags    map[string][]string
}

// InstanceDefaults is every tunable the builder needs, read from config.
type InstanceDefaults struct {
	// CandidateSize caps ordinary POIs; the base and required places are always retained.
	CandidateSize int
	// Days caps a suggestion; 0 falls back to model.MaxPlanDays.
	Days                int
	DayStartMinute      int
	DayEndMinute        int
	MoneyUnitVND        int64
	MinDiversity        float64
	LambdaDay           float64
	LambdaMember        float64
	CostWeightMoney     float64
	CostWeightTime      float64
	TravelMode          string
	Modes               map[string]TravelMode
	Buckets             [][3]float64
	PaceFatigueLimit    map[string]float64
	NeutralFatigueLimit float64
	ValueWeights        ValueWeights
	PlaceTagRules       []PlaceTagRule
	Conditions          ConditionLimits
	// LodgingVND is what a night at the trip's base costs.
	LodgingVND int64
	// StartBaseRefID is the ref id of the seed's one lodging place.
	StartBaseRefID string
}

// InstanceInput is everything one suggestion is built from.
type InstanceInput struct {
	InstanceID string
	// StartDate is the trip's first day; the plan's times are placed on it.
	StartDate time.Time
	Members   []PlanMember
	Request   model.PlanRequest
	Places    []Place
	// Scores is keyed by member id, then place id; absent pairs stay neutral.
	Scores          map[string]map[string]float64
	Inferred        *ConditionSet
	ExternalFactors map[string]any
	Declared        DeclaredValues
	StartBase       string
	EndBaseFixed    string
	Defaults        InstanceDefaults
}

// PlanMember is one person the plan serves, with the preferences the builder resolved
// for them (trip yêu cầu cá nhân first, then their profile).
type PlanMember struct {
	UserID        string
	Pace          string
	MaxLegMinutes *float64
	MustVisit     []string
	Preferred     []string
}

// BuildInstance turns the nhóm's members and the seeded places into the solver's
// instance. An input the solver cannot solve is refused here with NO_FEASIBLE_PLAN, so
// nothing is queued for a request that has no answer.
func BuildInstance(in InstanceInput) (json.RawMessage, error) {
	days := in.Request.Days
	if days <= 0 {
		days = in.Defaults.Days
	}
	if days <= 0 {
		days = model.MaxPlanDays
	}
	if days > in.Defaults.Days {
		return nil, noFeasible("tối đa %d ngày", in.Defaults.Days)
	}
	if in.Request.BudgetVND <= 0 {
		return nil, noFeasible("cần có ngân sách cho chuyến đi")
	}
	if len(in.Members) == 0 {
		return nil, noFeasible("nhóm chưa có thành viên nào")
	}
	if in.Defaults.MoneyUnitVND <= 0 {
		return nil, noFeasible("đơn vị tiền của bộ giải chưa được cấu hình")
	}
	planCount := in.Request.PlanCount
	if planCount == 0 {
		planCount = common.DefaultPlanCount
	}
	mustVisit := map[string]bool{}
	memberNames := make(map[string]string, len(in.Members))
	for _, place := range in.Request.MustVisit {
		mustVisit[place] = true
	}
	for _, member := range in.Members {
		memberNames[member.UserID] = member.UserID
		for _, place := range member.MustVisit {
			mustVisit[place] = true
		}
	}
	conditions, err := resolveConditions(conditionInput{
		inferred: in.Inferred, externalFactors: in.ExternalFactors, members: memberNames,
		required: mustVisit, places: in.Places, limits: in.Defaults.Conditions, tagRules: in.Defaults.PlaceTagRules,
	})
	if err != nil {
		return nil, err
	}
	if len(conditions.conflicts) > 0 {
		return nil, noFeasible("địa điểm bắt buộc đang bị loại do tình trạng")
	}
	// Request avoid ids and capped condition exclusions combine for the whole nhóm.
	excluded := map[string]bool{}
	for place := range conditions.excluded {
		excluded[place] = true
	}
	for _, place := range in.Request.Avoid {
		excluded[place] = true
	}
	places := make([]Place, 0, len(in.Places))
	visited := 0
	for _, place := range in.Places {
		for _, avoid := range conditions.avoidHours {
			if place.Kind != "base" && tagsMatch(avoid.tags, derivePlaceTags(place, in.Defaults.PlaceTagRules)) {
				place.Windows = cutWindows(place.Windows, avoid.from, avoid.to)
			}
		}
		if place.Kind != "base" && (len(place.Windows) == 0 || excluded[place.PlaceID]) {
			continue
		}
		if place.Kind != "base" {
			visited++
		}
		places = append(places, place)
	}
	if !slices.ContainsFunc(places, func(place Place) bool { return place.PlaceID == in.StartBase }) {
		return nil, noFeasible("chuyến đi chưa có điểm xuất phát")
	}
	if visited == 0 {
		return nil, noFeasible("không còn địa điểm nào để xếp lịch")
	}

	unit := float64(in.Defaults.MoneyUnitVND)
	weight := 1.0 / float64(len(in.Members))
	instance := solverInstance{
		Schema: solverInstanceSchema,
		ID:     in.InstanceID,
		Provenance: map[string]any{
			"builder":        "harmotrek/internal/service instance builder",
			"money_unit_vnd": in.Defaults.MoneyUnitVND,
			"timezone":       TripTimeZone,
			// The plan's times are placed on this date by the collector.
			"start_date": in.StartDate.Format(time.DateOnly),
			"declared":   in.Declared,
		},
		Config: solverConfig{
			Days:            days,
			DayStartAbs:     make([]float64, 0, days),
			DayBudget:       make([]float64, 0, days),
			MoneyBudget:     float64(in.Request.BudgetVND) / unit,
			KAlternatives:   planCount,
			MinDiversity:    in.Defaults.MinDiversity,
			LambdaDay:       in.Defaults.LambdaDay,
			LambdaMember:    in.Defaults.LambdaMember,
			CostWeightMoney: in.Defaults.CostWeightMoney,
			CostWeightTime:  in.Defaults.CostWeightTime,
			TravelMode:      in.Defaults.TravelMode,
		},
		Travel:       solverTravel{Modes: map[string]solverMode{}, Buckets: in.Defaults.Buckets},
		StartBase:    in.StartBase,
		LodgingCost:  map[string]float64{},
		EndBaseFixed: in.EndBaseFixed,
	}
	// Kept apart from the members' own choices, so that a gợi ý made again can ask for the same.
	if len(in.Request.MustVisit)+len(in.Request.Avoid) > 0 || in.Request.MaxLegMinutes != nil {
		instance.Provenance["asked_by"] = in.Request.AskedBy
		instance.Provenance["asked_max_leg_minutes"] = in.Request.MaxLegMinutes
		instance.Provenance["asked_must_visit"] = in.Request.MustVisit
		instance.Provenance["asked_avoid"] = in.Request.Avoid
	}
	if len(conditions.normalized.Members) > 0 {
		instance.Provenance["conditions"] = conditions.normalized.effectsOnly()
	}
	// Day d's absolute start is (d-1)·1440 + the trip's own day start, so the solver's
	// minutes are a whole-trip epoch and every window below is shifted onto it.
	open, length := in.Defaults.DayStartMinute, in.Defaults.DayEndMinute-in.Defaults.DayStartMinute
	for day := 1; day <= days; day++ {
		instance.Config.DayStartAbs = append(instance.Config.DayStartAbs, float64((day-1)*1440+open))
		instance.Config.DayBudget = append(instance.Config.DayBudget, float64(length))
	}
	for name, travel := range in.Defaults.Modes {
		instance.Travel.Modes[name] = solverMode{
			SpeedKMH: travel.SpeedKMH, CostPerKM: travel.CostPerKM,
			CostKind: travel.CostKind, FatiguePerMin: travel.FatiguePerMinute,
		}
	}
	instance.LodgingCost[in.StartBase] = float64(in.Defaults.LodgingVND) / unit

	instance.Party = solverParty{
		Normalizers: map[string]float64{}, FatigueLimit: map[string]float64{}, MaxLegMinutes: in.Request.MaxLegMinutes,
	}
	for _, member := range in.Members {
		instance.Party.Members = append(instance.Party.Members, solverMember{ID: member.UserID, Weight: weight})
		fatigueScale := conditions.fatigue[member.UserID]
		if fatigueScale == 0 {
			fatigueScale = 1
		}
		instance.Party.FatigueLimit[member.UserID] = in.Defaults.fatigueLimit(member.Pace) * fatigueScale
		legCap := member.MaxLegMinutes
		if conditionCap, ok := conditions.maxLegMinutes[member.UserID]; ok && (legCap == nil || conditionCap < *legCap) {
			legCap = &conditionCap
		}
		if legCap != nil && (instance.Party.MaxLegMinutes == nil || *legCap < *instance.Party.MaxLegMinutes) {
			instance.Party.MaxLegMinutes = legCap
		}
	}

	instance.Places = make([]solverPlace, 0, len(places))
	// A member's satisfaction is normalized by their own top values, so the normalizer is
	// computed after every place's value for them is known.
	topPerMember := map[string]float64{}
	for _, place := range places {
		converted := solverPlace{
			ID: place.PlaceID, Name: place.Name, Kind: place.Kind, Lat: place.Lat, Lon: place.Lon,
			Duration: float64(place.VisitMinutes), Fee: float64(place.CostVND) / unit,
			FeeKind: place.FeeKind, Capacity: place.Capacity,
			Mandatory: mustVisit[place.PlaceID],
			Values:    map[string]float64{}, Fatigue: place.Fatigue, Category: place.Category,
			Tags: derivePlaceTags(place, in.Defaults.PlaceTagRules),
		}
		if place.Kind != "base" {
			converted.Windows = dailyWindows(place.Windows, days, open)
		}
		for _, member := range in.Members {
			score := neutralMemberValue
			if memberScores, ok := in.Scores[member.UserID]; ok {
				if storedScore, ok := memberScores[place.PlaceID]; ok {
					score = storedScore
				}
			}
			value := in.Defaults.ValueWeights.valueFor(member, place, score, converted.Tags, conditions.valueFactors[member.UserID],
				in.Defaults.Conditions.Effects["value_factor"].Absolute)
			converted.Values[member.UserID] = value
			topPerMember[member.UserID] += value
		}
		instance.Places = append(instance.Places, converted)
	}
	for memberID, total := range topPerMember {
		if total <= 0 {
			total = neutralMemberValue
		}
		instance.Party.Normalizers[memberID] = total
	}
	encoded, err := json.Marshal(instance)
	if err != nil {
		return nil, fmt.Errorf("encode solver instance: %w", err)
	}
	return encoded, nil
}

// valueFor clamps only the matching condition product, never base, score or preferred_factor.
func (w ValueWeights) valueFor(member PlanMember, place Place, score float64, placeTags []string, factors []conditionValueFactor, absolute [2]float64) float64 {
	if place.Kind == "base" {
		return 0
	}
	value := w.Base * score
	if slices.Contains(member.Preferred, place.PlaceID) {
		value *= w.PreferredFactor
	}
	if len(factors) == 0 {
		return value
	}
	conditionFactor := 1.0
	for _, factor := range factors {
		if tagsMatch(factor.tags, placeTags) {
			conditionFactor *= factor.value
		}
	}
	conditionFactor = min(max(conditionFactor, absolute[0]), absolute[1])
	return value * conditionFactor
}

// derivePlaceTags keeps the solver vocabulary closed: only configured exact matches add
// a tag, and sorting makes the instance deterministic regardless of YAML/map order.
func derivePlaceTags(place Place, rules []PlaceTagRule) []string {
	found := map[string]bool{}
	for _, rule := range rules {
		matches := slices.Contains(rule.Categories, place.Category)
		if !matches {
			for key, accepted := range rule.OSMTags {
				value, ok := place.OSMTags[key].(string)
				if ok && slices.Contains(accepted, value) {
					matches = true
					break
				}
			}
		}
		if matches && rule.Tag != "" {
			found[rule.Tag] = true
		}
	}
	tags := make([]string, 0, len(found))
	for tag := range found {
		tags = append(tags, tag)
	}
	slices.Sort(tags)
	return tags
}

func (d InstanceDefaults) fatigueLimit(pace string) float64 {
	if limit, ok := d.PaceFatigueLimit[strings.ToLower(strings.TrimSpace(pace))]; ok {
		return limit
	}
	return d.NeutralFatigueLimit
}

// dailyWindows shifts the place's single daily schedule onto every day of the trip: the
// solver numbers each day's minutes from the whole-trip epoch.
func dailyWindows(windows []Window, days, dayStart int) map[string][][2]int {
	byDay := make(map[string][][2]int, days)
	for day := 1; day <= days; day++ {
		shift := (day - 1) * 1440
		spans := make([][2]int, 0, len(windows))
		for _, window := range windows {
			span := [2]int{window.Open + shift, window.Close + shift}
			// A window that closes before the day starts can never be used on that day.
			if span[1] <= dayStart+shift {
				continue
			}
			spans = append(spans, span)
		}
		if len(spans) > 0 {
			byDay[strconv.Itoa(day)] = spans
		}
	}
	return byDay
}

// noFeasible is the solver's own vocabulary for "this input has no plan". The client gets
// the NO_FEASIBLE_PLAN code and, as its message, what to relax.
func noFeasible(format string, args ...any) error {
	return model.NoFeasiblePlan(fmt.Sprintf(format, args...) + ".")
}
