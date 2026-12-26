package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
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
	// ViewerID is the member who reads the result: of the others they see only what those shared. It is empty
	// for the planning tool, which needs every note (UC-07-0001 4.2).
	ViewerID          string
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
	// OnlyDestinationID is the điểm đến the sender named for this suggestion; declared places elsewhere are left out.
	OnlyDestinationID string
}

// PlanParameterService builds the same read model for the member view and the planning tool.
type PlanParameterService interface {
	Build(ctx context.Context, trip model.Trip, input PlanParameterInput) (PlanParameters, error)
	// WithoutDeparted turns what an earlier gợi ý asked for into what to ask for the members who remain
	// (UC-07-0001 1.2): nothing of the declaration of somebody who left is in it.
	WithoutDeparted(ctx context.Context, trip model.Trip, earlier SuggestParams) (SuggestParams, error)
	// Declared is what the form takes from the declarations of the members there are now.
	Declared(ctx context.Context, trip model.Trip) (DeclaredValues, error)
	// BudgetsBelow lists who has declared a budget lower than this cost, with that budget.
	BudgetsBelow(ctx context.Context, trip model.Trip, members []model.Member, costVND int64) (map[string]int64, error)
	// Fit is each member's mức đáp ứng for this phương án now: of the others the viewer sees only what those shared.
	Fit(ctx context.Context, trip model.Trip, members []model.Member, plan model.Plan, costVND int64, viewerID string) ([]model.MemberFit, error)
	// Needs is what these members declared that a change of the lịch trình must respect, without its Cost.
	Needs(ctx context.Context, trip model.Trip, members []model.Member) (RefitNeeds, error)
	// DeclaredMemberLeft tells whether one of these people has left the nhóm since and had declared.
	DeclaredMemberLeft(ctx context.Context, trip model.Trip, before []model.Member) (bool, error)
}

// DeclaredValues are the budget and days the declarations fill the form with, empty where nobody declared any.
type DeclaredValues struct {
	BudgetVND int64  `json:"budget_vnd,omitempty"`
	StartDate string `json:"start_date,omitempty"`
	Days      int    `json:"days,omitempty"`
	// Notes holds a fingerprint of each member's notes, so that what was inferred from them is not used once they change.
	Notes map[string]string `json:"notes,omitempty"`
}

// declaredLimits is what the confirmed declarations together allow: the lowest budget, the days everybody has and every required and preferred place.
type declaredLimits struct {
	budget    *int64
	dates     []model.DateRange
	hasDates  bool
	required  []string
	preferred []string
}

func (d declaredLimits) with(requirement model.PersonalRequirement) declaredLimits {
	if requirement.BudgetMax != nil && (d.budget == nil || *requirement.BudgetMax < *d.budget) {
		d.budget = requirement.BudgetMax
	}
	if len(requirement.Dates) > 0 {
		dates := mergeAdjacentDates(requirement.Dates)
		if d.hasDates {
			dates = intersectDates(d.dates, dates)
		}
		d.dates = dates
		d.hasDates = true
	}
	d.required = append(d.required, requirement.RequiredPlaceIDs...)
	d.preferred = append(d.preferred, requirement.PreferredPlaceIDs...)
	return d
}

func (d declaredLimits) values() DeclaredValues {
	var out DeclaredValues
	if d.budget != nil {
		out.BudgetVND = *d.budget
	}
	if len(d.dates) > 0 {
		out.StartDate, out.Days = dateString(d.dates[0].StartDate), daysIn(d.dates[0])
	}
	return out
}

// span is the days to plan on: the declared ones, else the trip's own. It is empty when nobody chose any, or
// when the declared ones have no day in common.
func (d declaredLimits) span(trip model.Trip) (model.DateRange, string) {
	if !d.hasDates {
		return model.DateRange{StartDate: trip.StartDate, EndDate: trip.EndDate}, PlanParameterSourceTrip
	}
	if len(d.dates) == 0 {
		return model.DateRange{}, PlanParameterSourceMemberRequirement
	}
	return d.dates[0], PlanParameterSourceMemberRequirement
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

	var declared declaredLimits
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
		visible := func(field string) bool {
			return input.ViewerID == "" || input.ViewerID == member.UserID || confirmed && slices.Contains(requirement.SharedFields, field)
		}
		if requirementErr == nil {
			view.DeclarationStatus = string(requirement.Status)
		}
		if confirmed {
			view.Source = PlanParameterSourceMemberRequirement
			view.Fields = preferenceFields(model.PreferenceProfile{
				PlaceTypes: requirement.PlaceTypes, Activities: requirement.Activities,
				Avoid: requirement.Avoid, TravelPace: requirement.TravelPace,
			}, PlanParameterSourceMemberRequirement)
			declared = declared.with(requirement)
			if visible("required_place_ids") {
				collectPlaces(required, requirement.RequiredPlaceIDs, PlanParameterSourceMemberRequirement)
			}
			if visible("preferred_place_ids") {
				collectPlaces(preferred, requirement.PreferredPlaceIDs, PlanParameterSourceMemberRequirement)
			}
		} else {
			if profile.RespondedAt != nil {
				view.Source = PlanParameterSourcePreference
			}
			view.Fields = preferenceFields(profile, view.Source)
		}
		view.Notes = slices.DeleteFunc(memberNotes(requirement, profile), func(note PlanParameterNote) bool { return !visible(note.Field) })
		maps.DeleteFunc(view.Fields, func(field string, _ PlanParameterValue) bool { return !visible(field) })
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

	if declared.budget != nil {
		parameters.Fields["budget_vnd"] = PlanParameterValue{Value: *declared.budget, Source: PlanParameterSourceMemberRequirement}
	}
	if span, source := declared.span(trip); !span.StartDate.IsZero() {
		parameters.Fields["start_date"] = PlanParameterValue{Value: dateString(span.StartDate), Source: source}
		if !span.EndDate.IsZero() {
			parameters.Fields["end_date"] = PlanParameterValue{Value: dateString(span.EndDate), Source: source}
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
	elsewhere := []PlanParameterMessage{}
	if input.OnlyDestinationID != "" {
		for _, row := range rows {
			_, isRequired := required[row.PlaceID]
			_, isPreferred := preferred[row.PlaceID]
			if !isRequired && !isPreferred || !inOtherDestination(row, input.OnlyDestinationID) || slices.Contains(input.MustVisit, row.PlaceID) {
				continue
			}
			delete(required, row.PlaceID)
			delete(preferred, row.PlaceID)
			elsewhere = append(elsewhere, PlanParameterMessage{PlaceID: row.PlaceID,
				Text: "“" + row.Name + "” trong khai báo nằm ở nơi khác nên không được đưa vào lần gợi ý này."})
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
	parameters.Conditions, parameters.Warnings = resolved.conditions, append(resolved.warnings, elsewhere...)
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

// declared merges the confirmed declarations of these people.
func (s *planParameterService) declared(ctx context.Context, trip model.Trip, members []model.Member) (declaredLimits, error) {
	var limits declaredLimits
	for _, member := range members {
		requirement, err := s.requirements.Get(ctx, member.UserID, trip.ID)
		if err != nil && !errors.Is(err, model.ErrNotFound) {
			return declaredLimits{}, err
		}
		if requirement.Status == model.RequirementConfirmed {
			limits = limits.with(requirement)
		}
	}
	return limits, nil
}

func (s *planParameterService) Declared(ctx context.Context, trip model.Trip) (DeclaredValues, error) {
	members, err := s.members.List(ctx, trip.GroupID)
	if err != nil {
		return DeclaredValues{}, err
	}
	_, values, err := s.formValues(ctx, trip, members)
	return values, err
}

func (s *planParameterService) formValues(ctx context.Context, trip model.Trip, members []model.Member) (declaredLimits, DeclaredValues, error) {
	limits, err := s.declared(ctx, trip, members)
	if err != nil {
		return declaredLimits{}, DeclaredValues{}, err
	}
	values := limits.values()
	values.Notes = make(map[string]string, len(members))
	for _, member := range members {
		requirement, requirementErr := s.requirements.Get(ctx, member.UserID, trip.ID)
		if requirementErr != nil && !errors.Is(requirementErr, model.ErrNotFound) {
			return declaredLimits{}, DeclaredValues{}, requirementErr
		}
		profile, err := s.profiles.Get(ctx, member.UserID)
		if err != nil {
			return declaredLimits{}, DeclaredValues{}, err
		}
		values.Notes[member.UserID] = planNotesFingerprint([]PlanParameterMember{
			{UserID: member.UserID, Notes: memberNotes(requirement, profile)}})
	}
	return limits, values, nil
}

// memberNotes are the words the planning tool may infer conditions from: those of a confirmed declaration, or the
// profile note when no declaration, not even a draft, exists.
func memberNotes(requirement model.PersonalRequirement, profile model.PreferenceProfile) []PlanParameterNote {
	switch {
	case requirement.Status == model.RequirementConfirmed:
		return requirementNotes(requirement)
	case requirement.Status == "" && strings.TrimSpace(profile.FreeText) != "":
		return []PlanParameterNote{{Field: "preference", Value: profile.FreeText, Source: PlanParameterSourcePreference}}
	}
	return []PlanParameterNote{}
}

func (s *planParameterService) BudgetsBelow(ctx context.Context, trip model.Trip, members []model.Member, costVND int64) (map[string]int64, error) {
	below := map[string]int64{}
	for _, member := range members {
		limits, err := s.declared(ctx, trip, []model.Member{member})
		if err != nil {
			return nil, err
		}
		if limits.budget != nil && *limits.budget < costVND {
			below[member.UserID] = *limits.budget
		}
	}
	return below, nil
}

// Fit checks the wishes a phương án can be held against. shortcut: kinds of place, activities, things to avoid and
// notes are free words and are not counted; count them once they are matched to places.
func (s *planParameterService) Fit(ctx context.Context, trip model.Trip, members []model.Member, plan model.Plan, costVND int64, viewerID string) ([]model.MemberFit, error) {
	visited := map[string]bool{}
	for _, stop := range allStops(plan) {
		visited[stop.PlaceID] = true
	}
	fits := make([]model.MemberFit, 0, len(members))
	for _, member := range members {
		requirement, err := s.requirements.Get(ctx, member.UserID, trip.ID)
		if err != nil && !errors.Is(err, model.ErrNotFound) {
			return nil, err
		}
		fit := model.MemberFit{Person: model.Person{UserID: member.UserID, DisplayName: member.DisplayName, AvatarURL: member.AvatarURL}}
		count := func(field, placeID string, met bool) {
			if member.UserID != viewerID && !slices.Contains(requirement.SharedFields, field) {
				return
			}
			fit.Total++
			if met {
				fit.Met++
			} else {
				fit.Unmet = append(fit.Unmet, model.UnmetWish{Field: field, PlaceID: placeID})
			}
		}
		if requirement.Status == model.RequirementConfirmed {
			if len(requirement.Dates) > 0 {
				count("dates", "", allCovered(requirement.Dates, plan))
			}
			if requirement.BudgetMax != nil {
				count("budget_max", "", costVND <= *requirement.BudgetMax)
			}
			for _, placeID := range requirement.RequiredPlaceIDs {
				count("required_place_ids", placeID, visited[placeID])
			}
			for _, placeID := range requirement.PreferredPlaceIDs {
				count("preferred_place_ids", placeID, visited[placeID])
			}
		}
		fits = append(fits, fit)
	}
	return fits, nil
}

// allCovered tells whether the member is free on every day of the phương án.
func allCovered(free []model.DateRange, plan model.Plan) bool {
	for day := plan.StartDate; !day.After(plan.EndDate); day = day.AddDate(0, 0, 1) {
		if !slices.ContainsFunc(free, func(span model.DateRange) bool { return covers(span, day) }) {
			return false
		}
	}
	return true
}

func (s *planParameterService) Needs(ctx context.Context, trip model.Trip, members []model.Member) (RefitNeeds, error) {
	limits, err := s.declared(ctx, trip, members)
	return RefitNeeds{Budget: limits.budget, Required: limits.required, Preferred: limits.preferred}, err
}

func (s *planParameterService) DeclaredMemberLeft(ctx context.Context, trip model.Trip, before []model.Member) (bool, error) {
	members, err := s.members.List(ctx, trip.GroupID)
	if err != nil {
		return false, err
	}
	for _, person := range before {
		if slices.ContainsFunc(members, func(member model.Member) bool { return member.UserID == person.UserID }) {
			continue
		}
		requirement, err := s.requirements.Get(ctx, person.UserID, trip.ID)
		if err != nil && !errors.Is(err, model.ErrNotFound) {
			return false, err
		}
		if requirement.Status == model.RequirementConfirmed {
			return true, nil
		}
	}
	return false, nil
}

// WithoutDeparted fills in again what the form had taken from the declarations. A value somebody typed stays,
// as long as it is inside the days that are open now.
func (s *planParameterService) WithoutDeparted(ctx context.Context, trip model.Trip, earlier SuggestParams) (SuggestParams, error) {
	asked := earlier
	members, err := s.members.List(ctx, trip.GroupID)
	if err != nil {
		return SuggestParams{}, err
	}
	remaining, values, err := s.formValues(ctx, trip, members)
	if err != nil {
		return SuggestParams{}, err
	}
	stays := make(map[string]bool, len(members))
	for _, member := range members {
		stays[member.UserID] = true
	}
	was, request := earlier.Declared, &asked.Request
	asked.Declared = values
	if was.BudgetVND > 0 && request.BudgetVND == was.BudgetVND {
		request.BudgetVND = asked.Declared.BudgetVND
	}
	// Nobody reviews this gợi ý first, so it must not start on a day that has passed.
	today := dateString(time.Now().In(tripLocation))
	remaining.dates = upcoming(remaining.dates, today)
	// A khung has the days the nhóm confirmed, so only one that has begun is refused.
	if asked.Part == nil {
		// Somebody moved the trip since: its own length counts then, not the earlier one.
		moved := !remaining.hasDates && !trip.StartDate.IsZero() &&
			!covers(model.DateRange{StartDate: trip.StartDate, EndDate: trip.EndDate}, asked.StartDate)
		trip.StartDate, trip.EndDate = fromToday(model.DateRange{StartDate: trip.StartDate, EndDate: trip.EndDate}, today)
		now, _ := remaining.span(trip)
		if dateString(asked.StartDate) == was.StartDate {
			asked.StartDate = now.StartDate
		} else if chosen := slices.IndexFunc(remaining.dates, func(open model.DateRange) bool { return covers(open, asked.StartDate) }); chosen >= 0 {
			now = remaining.dates[chosen]
		}
		open := daysIn(now)
		if was.Days > 0 && request.Days == was.Days && open == 0 {
			request.Days = 0
		}
		if open > 0 {
			if !covers(now, asked.StartDate) {
				asked.StartDate = now.StartDate
				if moved {
					request.Days = open
				}
			}
			// Only ever shorter: more days cost more, and nobody asked for them.
			request.Days = min(request.Days, daysIn(model.DateRange{StartDate: asked.StartDate, EndDate: now.EndDate}))
		}
	}
	if dateString(asked.StartDate) < today {
		asked.StartDate = time.Time{}
	}
	missing := []string{}
	for name, isMissing := range map[string]bool{
		"ngân sách": request.BudgetVND <= 0, "ngày đi": asked.StartDate.IsZero(), "số ngày": request.Days <= 0,
	} {
		if isMissing {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return SuggestParams{}, model.NoFeasiblePlan("cần chọn lại " + strings.Join(missing, ", ") +
			", vì giá trị trước đó đã qua hoặc lấy từ khai báo của người vừa rời nhóm.")
	}

	if !stays[request.AskedBy] {
		asked.Request = model.PlanRequest{Days: request.Days, PlanCount: request.PlanCount, BudgetVND: request.BudgetVND}
		asked.HotelPlaceID = ""
	}
	if asked.Inferred != nil {
		kept := ConditionSet{}
		for _, member := range asked.Inferred.Members {
			if stays[member.Member] && was.Notes[member.Member] == values.Notes[member.Member] {
				kept.Members = append(kept.Members, member)
			}
		}
		asked.Inferred = &kept
	}
	return asked, nil
}

// upcoming keeps what is left of these ranges from today on.
func upcoming(ranges []model.DateRange, today string) []model.DateRange {
	left := []model.DateRange{}
	for _, open := range ranges {
		if start, end := fromToday(open, today); !start.IsZero() {
			left = append(left, model.DateRange{StartDate: start, EndDate: end})
		}
	}
	return left
}

// fromToday is the range without the days that have passed, empty when all have.
func fromToday(open model.DateRange, today string) (start, end time.Time) {
	if open.EndDate.IsZero() || dateString(open.EndDate) < today {
		return time.Time{}, time.Time{}
	}
	if dateString(open.StartDate) < today {
		open.StartDate, _ = time.Parse(time.DateOnly, today)
	}
	return open.StartDate, open.EndDate
}

func covers(open model.DateRange, day time.Time) bool {
	return dateString(open.StartDate) <= dateString(day) && dateString(day) <= dateString(open.EndDate)
}

// daysIn is how many days the span covers, 0 when it has no end or no start.
func daysIn(span model.DateRange) int {
	if span.StartDate.IsZero() || span.EndDate.IsZero() {
		return 0
	}
	return int(span.EndDate.Sub(span.StartDate).Hours()/24) + 1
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

// mergeAdjacentDates joins sorted ranges that touch: days picked one by one are one stay.
func mergeAdjacentDates(ranges []model.DateRange) []model.DateRange {
	sorted := append([]model.DateRange(nil), ranges...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].StartDate.Before(sorted[j].StartDate) })
	merged := sorted[:0]
	for _, span := range sorted {
		if n := len(merged); n > 0 && !span.StartDate.After(merged[n-1].EndDate.AddDate(0, 0, 1)) {
			if span.EndDate.After(merged[n-1].EndDate) {
				merged[n-1].EndDate = span.EndDate
			}
			continue
		}
		merged = append(merged, span)
	}
	return merged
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
