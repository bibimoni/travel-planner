package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

const (
	PlanParameterSourceUser              = "user"
	PlanParameterSourceTrip              = "trip"
	PlanParameterSourceMemberRequirement = "member_requirement"
	PlanParameterSourcePreference        = "preference"
	PlanParameterSourceDefault           = "default"
	PlanParameterSourceInferred          = "inferred"
	PlanParameterSourceAssistant         = "assistant"
	// PlanParameterSourceSchedule is a value kept from the lịch trình in force.
	PlanParameterSourceSchedule    = "schedule"
	PlanParameterStatusNeedsReview = "needs_review"
	PlanParameterStatusNeedsInput  = "needs_input"
	PlanParameterStatusReady       = "ready"
	PlanParameterStatusConflict    = "conflict"
	PlanParameterDeclarationNone   = "none"
)

type PlanParameterValue struct {
	Value  any
	Source string
}

type PlanParameterNote struct {
	Field  string
	Value  string
	Source string
}

type PlanParameterMember struct {
	UserID            string
	Name              string
	Role              model.MemberRole
	DeclarationStatus string
	Source            string
	Fields            map[string]PlanParameterValue
	Notes             []PlanParameterNote
}

type PlanParameterPlace struct {
	PlaceID string
	Name    string
	Source  string
}

type PlanParameters struct {
	Status          string
	Members         []PlanParameterMember
	Fields          map[string]PlanParameterValue
	RequiredPlaces  []PlanParameterPlace
	PreferredPlaces []PlanParameterPlace
	Conditions      []PlanCondition
	Warnings        []PlanParameterMessage
	Unapplied       []PlanParameterMessage
	Conflicts       []PlanParameterMessage
	MissingFields   []string
	// Inferred is the normalized input the Harness replays for the actual solve.
	Inferred        *ConditionSet
	ExternalFactors map[string]any
	// NotesFingerprint invalidates a confirmed inference when membership or note text changes.
	NotesFingerprint string
}

// PlanParameterInput contains only values explicitly supplied by this request. A nil scalar
// or slice means the sender omitted it; an empty, non-nil slice is an explicit empty value.
type PlanParameterInput struct {
	Days              *int
	PlanCount         *int
	BudgetVND         *int64
	MaxLegMinutes     *float64
	StartDate         string
	MustVisit         []string
	Avoid             []string
	TravelModes       []string
	OwnVehicle        string
	OwnVehicleDays    []int
	Inferred          *ConditionSet
	ConfirmedInferred *ConditionSet
	ExternalFactors   map[string]any
}

// PlanParameterService builds the same read model for the member view and the planning tool.
type PlanParameterService interface {
	Build(ctx context.Context, trip model.Trip, input PlanParameterInput) (PlanParameters, error)
}

type planParameterService struct {
	members        repository.MemberRepository
	requirements   repository.RequirementRepository
	profiles       repository.PreferenceProfileRepository
	places         repository.PlaceRepository
	scores         repository.PreferenceScoreRepository
	embeddingModel string
	conditions     ConditionLimits
	tagRules       []PlaceTagRule
	// ways are the configured modes a plan mixes when nobody names any.
	ways []string
}

func NewPlanParameterService(
	members repository.MemberRepository,
	requirements repository.RequirementRepository,
	profiles repository.PreferenceProfileRepository,
	places repository.PlaceRepository,
	scores repository.PreferenceScoreRepository,
	embeddingModel string,
	conditions ConditionLimits,
	tagRules []PlaceTagRule,
	ways []string,
) PlanParameterService {
	return &planParameterService{members: members, requirements: requirements, profiles: profiles, places: places,
		scores: scores, embeddingModel: embeddingModel, conditions: conditions, tagRules: tagRules, ways: ways}
}

func (s *planParameterService) Build(ctx context.Context, trip model.Trip, input PlanParameterInput) (PlanParameters, error) {
	members, err := s.members.List(ctx, trip.GroupID)
	if err != nil {
		return PlanParameters{}, err
	}
	ready, err := s.scores.VectorReadiness(ctx, trip.ID, s.embeddingModel)
	if err != nil {
		return PlanParameters{}, err
	}
	parameters := PlanParameters{
		Members: make([]PlanParameterMember, 0, len(members)), Fields: map[string]PlanParameterValue{},
		RequiredPlaces: []PlanParameterPlace{}, PreferredPlaces: []PlanParameterPlace{},
		Conditions: []PlanCondition{}, Warnings: []PlanParameterMessage{}, Unapplied: []PlanParameterMessage{},
		Conflicts: []PlanParameterMessage{}, MissingFields: []string{}, ExternalFactors: input.ExternalFactors,
	}
	for _, field := range []string{"days", "start_date", "end_date", "budget_vnd"} {
		parameters.Fields[field] = PlanParameterValue{Source: PlanParameterSourceDefault}
	}
	parameters.Fields["plan_count"] = PlanParameterValue{Value: DefaultPlanCount, Source: PlanParameterSourceDefault}
	parameters.Fields["max_leg_minutes"] = PlanParameterValue{Source: PlanParameterSourceDefault}
	parameters.Fields["travel_modes"] = PlanParameterValue{Value: s.ways, Source: PlanParameterSourceDefault}
	parameters.Fields["own_vehicle"] = PlanParameterValue{Source: PlanParameterSourceDefault}
	parameters.Fields["must_visit"] = PlanParameterValue{Value: []string{}, Source: PlanParameterSourceDefault}
	parameters.Fields["avoid"] = PlanParameterValue{Value: []string{}, Source: PlanParameterSourceDefault}

	var lowestBudget *int64
	var sharedDates []model.DateRange
	hasDeclaredDates := false
	required := map[string]string{}
	preferred := map[string]string{}
	for _, member := range members {
		requirement, requirementErr := s.requirements.Get(ctx, member.UserID, trip.ID)
		if requirementErr != nil && !errors.Is(requirementErr, model.ErrNotFound) {
			return PlanParameters{}, requirementErr
		}
		profile, err := s.profiles.Get(ctx, member.UserID)
		if err != nil {
			return PlanParameters{}, err
		}
		view := PlanParameterMember{
			UserID: member.UserID, Name: member.DisplayName, Role: member.Role,
			DeclarationStatus: PlanParameterDeclarationNone, Source: PlanParameterSourceDefault,
			Fields: preferenceFields(model.PreferenceProfile{}, PlanParameterSourceDefault), Notes: []PlanParameterNote{},
		}
		confirmed := requirementErr == nil && requirement.Status == model.RequirementConfirmed
		if requirementErr == nil {
			view.DeclarationStatus = string(requirement.Status)
		}
		if confirmed {
			view.Source = PlanParameterSourceMemberRequirement
			view.Fields = preferenceFields(model.PreferenceProfile{
				PlaceTypes: requirement.PlaceTypes, Activities: requirement.Activities,
				Avoid: requirement.Avoid, TravelPace: requirement.TravelPace,
			}, PlanParameterSourceMemberRequirement)
			view.Notes = requirementNotes(requirement)
			if requirement.BudgetMax != nil && (lowestBudget == nil || *requirement.BudgetMax < *lowestBudget) {
				budget := *requirement.BudgetMax
				lowestBudget = &budget
			}
			if len(requirement.Dates) > 0 {
				if !hasDeclaredDates {
					sharedDates = append([]model.DateRange(nil), requirement.Dates...)
				} else {
					sharedDates = intersectDates(sharedDates, requirement.Dates)
				}
				hasDeclaredDates = true
			}
			collectPlaces(required, requirement.RequiredPlaceIDs, PlanParameterSourceMemberRequirement)
			collectPlaces(preferred, requirement.PreferredPlaceIDs, PlanParameterSourceMemberRequirement)
		} else {
			if profile.RespondedAt != nil {
				view.Source = PlanParameterSourcePreference
			}
			view.Fields = preferenceFields(profile, view.Source)
			// A profile note is a fallback only when no trip declaration, even a draft, exists.
			if errors.Is(requirementErr, model.ErrNotFound) && strings.TrimSpace(profile.FreeText) != "" {
				view.Notes = append(view.Notes, PlanParameterNote{
					Field: "preference", Value: profile.FreeText, Source: PlanParameterSourcePreference,
				})
			}
		}
		// Only saved preferences or a declaration (even a draft) can be pending; a member
		// with neither has nothing to process and plans on neutral defaults.
		hasPreferences := requirementErr == nil ||
			(profile.RespondedAt != nil && strings.TrimSpace(profile.FreeText) != "")
		if hasPreferences && !ready[member.UserID] {
			view.Notes = append(view.Notes, PlanParameterNote{
				Field: "preference_processing", Value: "sở thích của @" + member.DisplayName + " đang được xử lý", Source: view.Source,
			})
		}
		parameters.Members = append(parameters.Members, view)
	}

	if lowestBudget != nil {
		parameters.Fields["budget_vnd"] = PlanParameterValue{Value: *lowestBudget, Source: PlanParameterSourceMemberRequirement}
	}
	if hasDeclaredDates && len(sharedDates) > 0 {
		span := sharedDates[0]
		parameters.Fields["start_date"] = PlanParameterValue{Value: dateString(span.StartDate), Source: PlanParameterSourceMemberRequirement}
		parameters.Fields["end_date"] = PlanParameterValue{Value: dateString(span.EndDate), Source: PlanParameterSourceMemberRequirement}
	} else if !hasDeclaredDates && !trip.StartDate.IsZero() {
		parameters.Fields["start_date"] = PlanParameterValue{Value: dateString(trip.StartDate), Source: PlanParameterSourceTrip}
		if !trip.EndDate.IsZero() {
			parameters.Fields["end_date"] = PlanParameterValue{Value: dateString(trip.EndDate), Source: PlanParameterSourceTrip}
		}
	}

	if input.PlanCount != nil {
		parameters.Fields["plan_count"] = PlanParameterValue{Value: *input.PlanCount, Source: PlanParameterSourceUser}
	}
	if input.MaxLegMinutes != nil {
		parameters.Fields["max_leg_minutes"] = PlanParameterValue{Value: *input.MaxLegMinutes, Source: PlanParameterSourceUser}
	}
	if len(input.TravelModes) > 0 {
		parameters.Fields["travel_modes"] = PlanParameterValue{Value: unique(input.TravelModes), Source: PlanParameterSourceUser}
	}
	if input.OwnVehicle != "" {
		parameters.Fields["own_vehicle"] = PlanParameterValue{Value: input.OwnVehicle, Source: PlanParameterSourceUser}
		if len(input.OwnVehicleDays) > 0 {
			parameters.Fields["own_vehicle_days"] = PlanParameterValue{Value: input.OwnVehicleDays, Source: PlanParameterSourceUser}
		}
	}
	if input.Days != nil {
		parameters.Fields["days"] = PlanParameterValue{Value: *input.Days, Source: PlanParameterSourceUser}
	}
	if input.BudgetVND != nil {
		parameters.Fields["budget_vnd"] = PlanParameterValue{Value: *input.BudgetVND, Source: PlanParameterSourceUser}
	}
	if start := strings.TrimSpace(input.StartDate); start != "" {
		parameters.Fields["start_date"] = PlanParameterValue{Value: start, Source: PlanParameterSourceUser}
	}
	if input.MustVisit != nil {
		parameters.Fields["must_visit"] = PlanParameterValue{Value: unique(input.MustVisit), Source: PlanParameterSourceUser}
		collectPlaces(required, input.MustVisit, PlanParameterSourceUser)
	}
	if input.Avoid != nil {
		parameters.Fields["avoid"] = PlanParameterValue{Value: unique(input.Avoid), Source: PlanParameterSourceUser}
	}

	start, hasStart := parameters.Fields["start_date"].Value.(string)
	end, hasEnd := parameters.Fields["end_date"].Value.(string)
	if input.Days == nil && hasStart && hasEnd {
		startDate, startErr := time.Parse(time.DateOnly, start)
		endDate, endErr := time.Parse(time.DateOnly, end)
		if startErr == nil && endErr == nil && !endDate.Before(startDate) {
			parameters.Fields["days"] = PlanParameterValue{
				Value: int(endDate.Sub(startDate).Hours()/24) + 1, Source: parameters.Fields["start_date"].Source,
			}
		}
	}
	if hasStart && hasEnd {
		startDate, startErr := time.Parse(time.DateOnly, start)
		endDate, endErr := time.Parse(time.DateOnly, end)
		if startErr == nil && endErr == nil && endDate.Before(startDate) {
			parameters.Fields["end_date"] = PlanParameterValue{Source: PlanParameterSourceDefault}
		}
	}

	for _, field := range []string{"days", "budget_vnd", "start_date"} {
		if parameters.Fields[field].Value == nil {
			parameters.MissingFields = append(parameters.MissingFields, field)
		}
	}
	parameters.Status = PlanParameterStatusNeedsReview
	if len(parameters.MissingFields) > 0 {
		parameters.Status = PlanParameterStatusNeedsInput
	} else {
		parameters.Status = PlanParameterStatusReady
		for _, field := range []string{"days", "budget_vnd", "start_date"} {
			if parameters.Fields[field].Source != PlanParameterSourceUser {
				parameters.Status = PlanParameterStatusNeedsReview
				break
			}
		}
	}

	rows, err := s.places.List(ctx)
	if err != nil {
		return PlanParameters{}, err
	}
	names := make(map[string]string, len(rows))
	for _, row := range rows {
		names[row.PlaceID] = row.Name
	}
	var missing []string
	for id := range required {
		if _, ok := names[id]; !ok {
			missing = append(missing, id)
		}
	}
	for id := range preferred {
		if _, ok := names[id]; !ok {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		extra, err := s.places.ByIDs(ctx, missing)
		if err != nil {
			return PlanParameters{}, err
		}
		for _, row := range extra {
			names[row.PlaceID] = row.Name
		}
	}
	parameters.RequiredPlaces = sourcedPlaces(required, names)
	parameters.PreferredPlaces = sourcedPlaces(preferred, names)
	memberNames := make(map[string]string, len(parameters.Members))
	for _, member := range parameters.Members {
		memberNames[member.UserID] = member.Name
	}
	requiredIDs := make(map[string]bool, len(required))
	for id := range required {
		requiredIDs[id] = true
	}
	inferred := input.Inferred
	if inferred == nil {
		inferred = input.ConfirmedInferred
	}
	servicePlaces, err := placesFromRows(rows, nil)
	if err != nil {
		return PlanParameters{}, err
	}
	resolved, err := resolveConditions(conditionInput{
		inferred: inferred, externalFactors: input.ExternalFactors, members: memberNames,
		required: requiredIDs, places: servicePlaces, limits: s.conditions, tagRules: s.tagRules,
	})
	if err != nil {
		return PlanParameters{}, err
	}
	parameters.Conditions, parameters.Warnings = resolved.conditions, resolved.warnings
	parameters.Unapplied, parameters.Conflicts = resolved.unapplied, resolved.conflicts
	if inferred != nil {
		parameters.Inferred = &resolved.normalized
		if parameters.Status == PlanParameterStatusReady {
			parameters.Status = PlanParameterStatusNeedsReview
		}
	}
	if len(parameters.Conflicts) > 0 {
		parameters.Status = PlanParameterStatusConflict
	}
	parameters.NotesFingerprint = planNotesFingerprint(parameters.Members)
	return parameters, nil
}

func planNotesFingerprint(members []PlanParameterMember) string {
	type note struct {
		Field string `json:"field"`
		Value string `json:"value"`
	}
	type member struct {
		ID    string `json:"id"`
		Notes []note `json:"notes"`
	}
	stable := make([]member, 0, len(members))
	for _, current := range members {
		item := member{ID: current.UserID, Notes: []note{}}
		for _, currentNote := range current.Notes {
			item.Notes = append(item.Notes, note{Field: currentNote.Field, Value: currentNote.Value})
		}
		stable = append(stable, item)
	}
	sort.Slice(stable, func(i, j int) bool { return stable[i].ID < stable[j].ID })
	encoded, _ := json.Marshal(stable)
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:])
}

func preferenceFields(profile model.PreferenceProfile, source string) map[string]PlanParameterValue {
	return map[string]PlanParameterValue{
		"place_types": {Value: nonNil(profile.PlaceTypes), Source: source},
		"activities":  {Value: nonNil(profile.Activities), Source: source},
		"avoid":       {Value: nonNil(profile.Avoid), Source: source},
		"travel_pace": {Value: profile.TravelPace, Source: source},
	}
}

func requirementNotes(requirement model.PersonalRequirement) []PlanParameterNote {
	notes := []PlanParameterNote{}
	for _, note := range []PlanParameterNote{
		{Field: "condition", Value: requirement.Condition, Source: PlanParameterSourceMemberRequirement},
		{Field: "constraints", Value: requirement.Constraints, Source: PlanParameterSourceMemberRequirement},
	} {
		if strings.TrimSpace(note.Value) != "" {
			notes = append(notes, note)
		}
	}
	return notes
}

func intersectDates(left, right []model.DateRange) []model.DateRange {
	intersections := []model.DateRange{}
	for _, a := range left {
		for _, b := range right {
			start := a.StartDate
			if b.StartDate.After(start) {
				start = b.StartDate
			}
			end := a.EndDate
			if b.EndDate.Before(end) {
				end = b.EndDate
			}
			if !end.Before(start) {
				intersections = append(intersections, model.DateRange{StartDate: start, EndDate: end})
			}
		}
	}
	sort.Slice(intersections, func(i, j int) bool { return intersections[i].StartDate.Before(intersections[j].StartDate) })
	return intersections
}

func collectPlaces(places map[string]string, ids []string, source string) {
	for _, id := range ids {
		if current, ok := places[id]; !ok || current != PlanParameterSourceUser {
			places[id] = source
		}
	}
}

func sourcedPlaces(places map[string]string, names map[string]string) []PlanParameterPlace {
	ids := make([]string, 0, len(places))
	for id := range places {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]PlanParameterPlace, 0, len(ids))
	for _, id := range ids {
		result = append(result, PlanParameterPlace{PlaceID: id, Name: names[id], Source: places[id]})
	}
	return result
}

func unique(values []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func dateString(value time.Time) string {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}
