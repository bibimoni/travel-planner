// Package service holds reusable business operations and integrations with external systems.
//
// Layer rule: imports model and repository only. Use cases call services; services call
// repositories. Each service is an exported interface plus an unexported implementation.
package service

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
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

const minutesPerHour = 60.0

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
	// LegModes are the ways the solver chooses from on every chặng, when there are several.
	LegModes []string `json:"leg_modes,omitempty"`
	// DayVehicles maps a day, from 1, to the own vehicle all its chặng use.
	DayVehicles map[string]string `json:"day_vehicles,omitempty"`
	// DayMaxStops is the most stops of each day; empty means no limit.
	DayMaxStops []int `json:"day_max_stops,omitempty"`
	// RestDays are the ngày nghỉ, from 1: weak on purpose, so the solver's fairness between days leaves them out.
	RestDays []int `json:"rest_days,omitempty"`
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
	Modes map[string]solverMode `json:"modes"`
	// Matrix and MatrixKM hold road minutes and km per mode, keyed "from|to".
	Matrix   map[string]map[string]float64 `json:"matrix"`
	MatrixKM map[string]map[string]float64 `json:"matrix_km"`
}

type solverMode struct {
	SpeedKMH      float64      `json:"speed_kmh"`
	CostPerKM     float64      `json:"cost_per_km"`
	FatiguePerMin float64      `json:"fatigue_per_min"`
	Buckets       [][3]float64 `json:"buckets"`
	// The fare of one vehicle at the high end of its range, which is what the budget has to cover.
	BaseFare     float64      `json:"base_fare,omitempty"`
	BaseKM       float64      `json:"base_km,omitempty"`
	CostPerMin   float64      `json:"cost_per_min,omitempty"`
	RideFee      float64      `json:"ride_fee,omitempty"`
	FeeShare     float64      `json:"fee_share,omitempty"`
	FeeShareFrom float64      `json:"fee_share_from,omitempty"`
	FareBuckets  [][3]float64 `json:"fare_buckets,omitempty"`
	Seats        int          `json:"seats,omitempty"`
	MaxMinutes   float64      `json:"max_minutes,omitempty"`
	// Roads names the mode whose roads this one uses, when it is another one.
	Roads string `json:"roads,omitempty"`
}

type solverPlace struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name"`
	Kind        string                  `json:"kind"`
	Lat         float64                 `json:"lat"`
	Lon         float64                 `json:"lon"`
	Duration    float64                 `json:"duration"`
	Fee         float64                 `json:"fee"`
	FeeKind     string                  `json:"fee_kind"`
	Windows     map[string][][2]float64 `json:"windows"`
	Capacity    *int                    `json:"capacity,omitempty"`
	Mandatory   bool                    `json:"mandatory"`
	Values      map[string]float64      `json:"values"`
	Fatigue     float64                 `json:"fatigue"`
	Recovers    bool                    `json:"recovers,omitempty"`
	RecoveryCap *float64                `json:"recovery_cap,omitempty"`
	Category    string                  `json:"category"`
	Tags        []string                `json:"tags"`
}

// Place is one ĐỊA ĐIỂM the builder may put in an instance: its real data, weekday opening
// windows and the energy worked out when the plan is made.
type Place struct {
	PlaceID        string
	DestinationID  string
	RefID          string
	Name           string
	Category       string
	Kind           string // "poi" or "base"
	PlaceKind      string // OSM kind: museum, place_of_worship, attraction, restaurant, ...
	Lat            float64
	Lon            float64
	CostVND        int64
	VisitMinutes   int
	FeeKind        string
	FeeState       string
	HoursState     string
	HoursFrom      model.PlaceFact
	FeeFrom        model.PlaceFact
	WeekdayWindows [model.DaysPerWeek][]Window
	Fatigue        float64
	Capacity       *int
	OSMTags        map[string]any
}

// Window is one opening span of a place, in minutes after the day's midnight.
type Window struct {
	Open  int
	Close int
}

// TravelMode is one way of getting around; its fatigue comes from its Compendium activity code.
type TravelMode struct {
	SpeedKMH float64
	// MaxMinutes ends a chặng of this mode when the nhóm may go another way too; 0 means no limit.
	MaxMinutes float64
	// Seats is how many people one vehicle takes; 0 means everybody.
	Seats int
	// Roads names the mode whose roads, hours and energy this one uses; empty means its own.
	Roads string
	// HourlyFactors are [from minute, to minute, factor] over a day, on top of the road time.
	HourlyFactors [][3]float64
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
	Days            int
	DayStartMinute  int
	DayEndMinute    int
	MoneyUnitVND    int64
	MinDiversity    float64
	LambdaDay       float64
	LambdaMember    float64
	CostWeightMoney float64
	CostWeightTime  float64
	TravelMode      string
	// Ways are the modes the solver mixes when the nhóm names none; empty means TravelMode only.
	Ways              []string
	Modes             map[string]TravelMode
	ModeActivityCodes map[string]string
	PaceFatigueLimit  map[string]float64
	// PaceMaxStops is the most stops of a day for a pace; a pace without one has no limit.
	PaceMaxStops            map[string]int
	NeutralFatigueLimit     float64
	ValueWeights            ValueWeights
	PlaceTagRules           []PlaceTagRule
	Conditions              ConditionLimits
	LodgingVND              int64
	DefaultDestination      string
	MealKinds               []string
	MealCreditKcal          float64
	UnknownHoursOpenMinute  int
	UnknownHoursCloseMinute int
	CategoryVarietyShare    float64
	MinPlacesPerDay         int
	Outline                 OutlineRules
}

// InstanceInput is everything one suggestion is built from.
type InstanceInput struct {
	InstanceID string
	// StartDate is the trip's first day; the plan's times are placed on it.
	StartDate time.Time
	Members   []PlanMember
	Request   model.PlanRequest
	Places    []Place
	Roads     RoadTable
	// Fares hold the price of every way that has one, for this nhóm; a way without a fare cannot be used.
	Fares map[string]Fare
	// Scores is keyed by member id, then place id; absent pairs stay neutral.
	Scores map[string]map[string]float64
	// ActivityMETs is the stored Compendium table, keyed by its five-digit code.
	ActivityMETs    map[string]float64
	Inferred        *ConditionSet
	ExternalFactors map[string]any
	Declared        DeclaredValues
	// DestinationID is the điểm đến that was asked for when the chuyến đi has none itself.
	DestinationID string
	StartBase     string
	EndBaseFixed  string
	Defaults      InstanceDefaults
	// Kept are the other days when only a part of a phương án is planned.
	Kept *KeptDays
	// earliestMinute is when the members' conditions let the day start, as a minute of the clock.
	earliestMinute float64
	// paceMaxStops is the most stops of a day the members' paces allow, 0 without a limit.
	paceMaxStops int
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
	in.earliestMinute = conditions.earliestMinute
	in.paceMaxStops = in.slowestPaceStops(len(mustVisit))
	// Request avoid ids and capped condition exclusions combine for the whole nhóm.
	excluded := map[string]bool{}
	for place := range conditions.excluded {
		excluded[place] = true
	}
	for _, place := range in.Request.Avoid {
		excluded[place] = true
	}
	places := make([]selectedPlace, 0, len(in.Places))
	visited := 0
	type blockedRequired struct {
		name, reason string
	}
	var blocked []blockedRequired
	hotel := in.place(in.EndBaseFixed)
	for _, place := range in.Places {
		if place.Kind == "base" {
			places = append(places, selectedPlace{place: place})
			continue
		}
		if excluded[place.PlaceID] {
			if mustVisit[place.PlaceID] {
				blocked = append(blocked, blockedRequired{place.Name, "đang bị loại theo điều kiện của chuyến đi"})
			}
			continue
		}
		if stop, day, ok := in.Kept.fixed(place.PlaceID); ok {
			visited++
			places = append(places, selectedPlace{place: place, fixed: &stop, fixedDay: day})
			continue
		}
		if place.VisitMinutes <= 0 {
			if mustVisit[place.PlaceID] {
				blocked = append(blocked, blockedRequired{place.Name, "chưa có thời lượng tham quan"})
			}
			continue
		}
		placeTags := derivePlaceTags(place, in.Defaults.PlaceTagRules)
		windows := make([][]Window, days+1)
		anyOpen := false
		openWithoutConditions, restOnly := false, false
		for day := 1; day <= days; day++ {
			baseWindows := in.Defaults.placeDayWindows(place, tripWeekday(in.StartDate, day))
			if in.restDay(day) && (mustVisit[place.PlaceID] || !in.Defaults.easyNear(hotel, place)) {
				restOnly = restOnly || len(baseWindows) > 0
				continue
			}
			if len(baseWindows) > 0 {
				openWithoutConditions = true
			}
			dayWindows := baseWindows
			for _, avoid := range conditions.avoidHours {
				if tagsMatch(avoid.tags, placeTags) {
					dayWindows = cutWindows(dayWindows, avoid.from, avoid.to)
				}
			}
			windows[day] = dayWindows
			if len(dayWindows) > 0 {
				anyOpen = true
			}
		}
		if !anyOpen {
			if mustVisit[place.PlaceID] {
				reason := "bị loại theo điều kiện của chuyến đi"
				switch {
				case restOnly && !openWithoutConditions:
					reason = "chỉ có thể đến vào ngày nghỉ"
				case !openWithoutConditions:
					reason = "đóng cửa vào các ngày của chuyến đi"
				}
				blocked = append(blocked, blockedRequired{place.Name, reason})
			}
			continue
		}
		visited++
		places = append(places, selectedPlace{place: place, windows: windows})
	}
	if len(blocked) > 0 {
		details := make([]string, 0, len(blocked))
		relax := make([]model.PlanRelaxation, 0, len(blocked))
		for _, item := range blocked {
			details = append(details, "Địa điểm bắt buộc '"+item.name+"' "+item.reason+"; "+mustVisitAdvice(item.name)+".")
			relax = append(relax, model.PlanRelaxation{Field: "must_visit", Drop: item.name})
		}
		return nil, &model.InfeasiblePlan{Reason: model.PlanReasonMustVisitUnschedulable, Detail: strings.Join(details, " "), Relax: relax}
	}
	if !slices.ContainsFunc(places, func(selected selectedPlace) bool { return selected.place.PlaceID == in.StartBase }) {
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
			// The collector shows the range of every fare from the prices the solver had.
			"fares": in.Fares,
			// The plan's times are placed on this date by the collector.
			"start_date": in.StartDate.Format(time.DateOnly),
			// The collector names the chosen places the solver left out, and puts the kept days back.
			"shortlist": in.Request.PlaceIDs,
			"kept":      in.Kept,
			// What planning the rest of the running trip again has to respect as well.
			"must_visit": slices.Sorted(maps.Keys(mustVisit)),
			"avoid":      in.Request.Avoid,
			// Kept apart from the members' own choices, so that a gợi ý made again can ask for the same.
			"asked":          in.Request,
			"destination_id": in.DestinationID,
			"declared":       in.Declared,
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
		},
		Travel:       solverTravel{Modes: map[string]solverMode{}},
		StartBase:    in.StartBase,
		LodgingCost:  map[string]float64{},
		EndBaseFixed: in.EndBaseFixed,
	}
	if len(conditions.normalized.Members) > 0 {
		instance.Provenance["conditions"] = conditions.normalized.effectsOnly()
	}
	// Day d's absolute start is (d-1)·1440 + the trip's own day start, so the solver's
	// minutes are a whole-trip epoch and every window below is shifted onto it.
	ways, _ := in.Defaults.waysFor(in.Request, in.Fares)
	instance.Config.TravelMode = ways[0]
	if len(ways) > 1 {
		instance.Config.LegModes = ways
	}
	limited := in.maxStops() > 0
	for day := 1; day <= days; day++ {
		if in.restDay(day) {
			limited, instance.Config.RestDays = true, append(instance.Config.RestDays, day)
		}
	}
	for day := 1; day <= days; day++ {
		open, end := in.hours(day, ways)
		instance.Config.DayStartAbs = append(instance.Config.DayStartAbs, float64((day-1)*minutesPerDay)+open)
		instance.Config.DayBudget = append(instance.Config.DayBudget, end-open)
		if limited {
			instance.Config.DayMaxStops = append(instance.Config.DayMaxStops, in.dayMaxStops(day, visited))
		}
	}
	used := slices.Clone(ways)
	if vehicle := in.Request.OwnVehicle; vehicle != "" {
		if _, ok := in.Fares[vehicle]; !ok {
			return nil, noFeasible("chưa có chi phí nhiên liệu cho %s", model.TravelName(vehicle))
		}
		used = append(used, vehicle)
		instance.Config.DayVehicles = map[string]string{}
		for day := 1; day <= days; day++ {
			if len(in.Request.OwnVehicleDays) == 0 || slices.Contains(in.Request.OwnVehicleDays, day) {
				instance.Config.DayVehicles[strconv.Itoa(day)] = vehicle
			}
		}
	}
	for _, name := range used {
		travel, ok := in.Defaults.Modes[name]
		if !ok {
			return nil, fmt.Errorf("travel mode %s is not configured", name)
		}
		fatiguePerMin, code, ok := in.Defaults.fatiguePerMinute(name, in.ActivityMETs)
		if !ok {
			return nil, fmt.Errorf("travel mode %s uses activity code %q which is not in the Compendium table", name, code)
		}
		fare := in.Fares[name]
		mode := solverMode{
			SpeedKMH: travel.SpeedKMH, FatiguePerMin: fatiguePerMin,
			Buckets: in.Defaults.hourlyFactors(name), Roads: travel.Roads, Seats: travel.Seats,
			BaseFare: fare.BaseVND / unit, BaseKM: fare.BaseKM, CostPerKM: fare.PerKMVND / unit,
			CostPerMin: fare.PerMinuteVND / unit, RideFee: fare.FeeVND[1] / unit,
		}
		// The share applies from a day on; the solver counts minutes from the start of the first one.
		if from, err := time.ParseInLocation(time.DateOnly, fare.FeeShareFrom, tripLocation); err == nil && fare.FeeShare > 0 {
			first := time.Date(in.StartDate.Year(), in.StartDate.Month(), in.StartDate.Day(), 0, 0, 0, 0, tripLocation)
			if since := from.Sub(first).Minutes(); since < float64(days*minutesPerDay) {
				mode.FeeShare, mode.FeeShareFrom = fare.FeeShare, max(since, 0)
			}
		}
		for _, row := range fare.Hourly {
			mode.FareBuckets = append(mode.FareBuckets, [3]float64{row[0], row[1], row[3]})
		}
		if len(ways) > 1 {
			mode.MaxMinutes = travel.MaxMinutes
		}
		instance.Travel.Modes[name] = mode
	}
	instance.Travel.Matrix, instance.Travel.MatrixKM = roadMatrices(in.Roads, places, instance.Travel.Modes)
	instance.LodgingCost[in.EndBaseFixed] = float64(in.Defaults.LodgingVND) / unit

	instance.Party = solverParty{
		Normalizers: map[string]float64{}, FatigueLimit: map[string]float64{}, MaxLegMinutes: in.Request.MaxLegMinutes,
	}
	for _, member := range in.Members {
		instance.Party.Members = append(instance.Party.Members, solverMember{ID: member.UserID, Weight: weight})
		fatigueScale := conditions.fatigue[member.UserID]
		if fatigueScale == 0 {
			fatigueScale = 1
		}
		fatigueLimit := in.Defaults.fatigueLimit(member.Pace)
		if pace := in.Request.Limits.Pace; pace != "" {
			fatigueLimit = min(fatigueLimit, in.Defaults.fatigueLimit(pace))
		}
		instance.Party.FatigueLimit[member.UserID] = fatigueLimit * fatigueScale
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
	for _, selected := range places {
		place := selected.place
		fatigue, recovers := in.Defaults.visitEnergy(place)
		var recoveryCap *float64
		if recovers {
			recoveryCap = &in.Defaults.MealCreditKcal
		}
		converted := solverPlace{
			ID: place.PlaceID, Name: place.Name, Kind: place.Kind, Lat: place.Lat, Lon: place.Lon,
			Duration: float64(place.VisitMinutes), Fee: float64(place.CostVND) / unit,
			FeeKind: place.FeeKind, Capacity: place.Capacity,
			Mandatory: mustVisit[place.PlaceID],
			Values:    map[string]float64{}, Fatigue: fatigue, Recovers: recovers, RecoveryCap: recoveryCap,
			Category: place.Category, Tags: derivePlaceTags(place, in.Defaults.PlaceTagRules),
		}
		if stop := selected.fixed; stop != nil {
			// The solver cannot move it. A second less keeps a way that was just in time possible although stored times are
			// whole seconds; KeptDays.join gives the stop its exact time back.
			open := float64((selected.fixedDay-1)*minutesPerDay) + clockMinute(stop.ArriveAt)
			length := stop.DepartAt.Sub(stop.ArriveAt)
			converted.Duration = max(length-time.Second, 0).Minutes()
			converted.Windows = map[string][][2]float64{strconv.Itoa(selected.fixedDay): {{open, open + length.Minutes()}}}
		} else if place.Kind != "base" {
			converted.Windows = tripWindows(selected.windows, days, in.Defaults.DayStartMinute, in.Defaults.DayEndMinute)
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

// roadMatrices keeps the roads between the chosen places, for the ways of travelling the instance has.
func roadMatrices(roads RoadTable, places []selectedPlace, modes map[string]solverMode) (minutes, km map[string]map[string]float64) {
	minutes, km = map[string]map[string]float64{}, map[string]map[string]float64{}
	for name, travel := range modes {
		mode := cmp.Or(travel.Roads, name)
		if _, done := minutes[mode]; done {
			continue
		}
		minutes[mode], km[mode] = map[string]float64{}, map[string]float64{}
		for _, from := range places {
			for _, to := range places {
				if leg, ok := roads.Legs[RoadKey{From: from.place.PlaceID, To: to.place.PlaceID, Mode: mode}]; ok {
					key := from.place.PlaceID + "|" + to.place.PlaceID
					minutes[mode][key], km[mode][key] = leg.Minutes, leg.KM
				}
			}
		}
	}
	return minutes, km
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

// visitEnergy is the kcal a visit costs; a meal gives energy back instead.
func (d InstanceDefaults) visitEnergy(place Place) (kcal float64, meal bool) {
	if place.Kind != "base" && slices.Contains(d.MealKinds, place.PlaceKind) {
		return -d.MealCreditKcal, true
	}
	return place.Fatigue, false
}

func (d InstanceDefaults) fatigueLimit(pace string) float64 {
	if limit, ok := d.PaceFatigueLimit[strings.ToLower(strings.TrimSpace(pace))]; ok {
		return limit
	}
	return d.NeutralFatigueLimit
}

type selectedPlace struct {
	place   Place
	windows [][]Window // day 1..days, in minutes after that day's midnight
	// fixed is the stop that keeps its time on fixedDay, in place of windows.
	fixed    *model.ItineraryItem
	fixedDay int
}

// dayStart is the minute of the clock the nhóm can leave at on a day of the part: later when somebody asked for it,
// but in time for the required stops, and never before the running day goes on.
func (in InstanceInput) dayStart(day int, ways []string) float64 {
	normal := float64(in.Defaults.DayStartMinute)
	open := max(normal, float64(limitedStart(in.Request.Limits)), in.earliestMinute)
	if in.Kept == nil {
		return open
	}
	if rest := in.Kept.Rest; day == 1 && rest != nil && !rest.Leave.IsZero() {
		if len(rest.Done) > 0 {
			return clockMinute(rest.Leave)
		}
		normal = max(normal, clockMinute(rest.Leave))
		open = max(open, normal)
	}
	hotel := in.place(in.EndBaseFixed)
	for _, stop := range in.Kept.Fixed {
		if stop.DayNo-in.Kept.From+1 != day {
			continue
		}
		arrive := clockMinute(stop.ArriveAt)
		for _, mode := range ways {
			if road, ok := in.Defaults.road(in.Roads, mode, hotel, stopPlace(stop)); ok {
				early := max(arrive-road.Minutes, 0)
				open = min(open, arrive-in.Defaults.travelMinutes(mode, road.Minutes, early))
			}
		}
	}
	return max(open, normal)
}

// limitedStart is the minute of the clock of the limit, 0 without one; a wrong time is refused before it gets here.
func limitedStart(limits model.PlanLimits) int {
	at, err := time.Parse(ClockLayout, limits.DayStart)
	if err != nil {
		return 0
	}
	return at.Hour()*60 + at.Minute()
}

// maxStops is what somebody asked for, else what the pace of the nhóm allows; 0 without a limit.
func (in InstanceInput) maxStops() int {
	return cmp.Or(in.Request.Limits.MaxStopsPerDay, in.paceMaxStops)
}

// slowestPaceStops is the lowest limit of any member's pace, raised so that every required place still fits.
func (in InstanceInput) slowestPaceStops(required int) int {
	paces := []string{in.Request.Limits.Pace}
	for _, member := range in.Members {
		paces = append(paces, member.Pace)
	}
	slowest := 0
	for _, pace := range paces {
		if most := in.Defaults.PaceMaxStops[strings.ToLower(strings.TrimSpace(pace))]; most > 0 && (slowest == 0 || most < slowest) {
			slowest = most
		}
	}
	if slowest == 0 {
		return 0
	}
	return max(slowest, (required+in.Request.Days-1)/in.Request.Days)
}

// dayMaxStops counts the stops the running day already had, and never forbids a required one.
func (in InstanceInput) dayMaxStops(day, places int) int {
	most, required := in.maxStops(), 0
	if in.Kept == nil {
		return most
	}
	if rest := in.Defaults.Outline.RestDay.MaxStops; in.restDay(day) && (most == 0 || rest < most) {
		most = rest
	}
	if most == 0 {
		// The solver takes a limit for every day or for none: this day has as many as there are places.
		return places
	}
	if day == 1 && in.Kept.Rest != nil {
		most -= len(in.Kept.Rest.Done)
	}
	for _, stop := range in.Kept.Fixed {
		if stop.DayNo-in.Kept.From+1 == day {
			required++
		}
	}
	return max(most, required, 0)
}

func (in InstanceInput) place(id string) Place {
	index := slices.IndexFunc(in.Places, func(place Place) bool { return place.PlaceID == id })
	if index < 0 {
		return Place{}
	}
	return in.Places[index]
}

func tripWeekday(start time.Time, day int) int {
	if start.IsZero() {
		return (day - 1) % model.DaysPerWeek
	}
	return model.WeekdayIndex(int(start.AddDate(0, 0, day-1).Weekday()))
}

// placeDayWindows is the place's opening windows on one weekday, clamped to the trip's
// day horizon; unknown hours become a daytime-only window from config so the plan never
// assumes a venue is open at night.
func (d InstanceDefaults) placeDayWindows(place Place, weekday int) []Window {
	var windows []Window
	if place.HoursState == model.PlaceFactUnknown {
		windows = []Window{{Open: d.UnknownHoursOpenMinute, Close: d.UnknownHoursCloseMinute}}
	} else {
		if weekday < 0 || weekday >= model.DaysPerWeek {
			return nil
		}
		windows = place.WeekdayWindows[weekday]
	}
	clipped := make([]Window, 0, len(windows))
	for _, window := range windows {
		open := max(window.Open, d.DayStartMinute)
		close := min(window.Close, d.DayEndMinute)
		if open < close {
			clipped = append(clipped, Window{Open: open, Close: close})
		}
	}
	return clipped
}

// tripWindows shifts each day's clock windows onto the solver's whole-trip epoch, clamped
// to the trip's own day horizon.
func tripWindows(byDay [][]Window, days, dayStart, dayEnd int) map[string][][2]float64 {
	out := make(map[string][][2]float64, days)
	for day := 1; day <= days; day++ {
		if day >= len(byDay) {
			continue
		}
		shift := (day - 1) * 1440
		spans := make([][2]float64, 0, len(byDay[day]))
		for _, window := range byDay[day] {
			open := max(window.Open, dayStart)
			close := min(window.Close, dayEnd)
			if open >= close {
				continue
			}
			spans = append(spans, [2]float64{float64(open + shift), float64(close + shift)})
		}
		if len(spans) > 0 {
			out[strconv.Itoa(day)] = spans
		}
	}
	return out
}

// noFeasible is the solver's own vocabulary for "this input has no plan". The client gets
// the NO_FEASIBLE_PLAN code and, as its message, what to relax.
func noFeasible(format string, args ...any) error {
	return model.NoFeasiblePlan(fmt.Sprintf(format, args...) + ".")
}
