package usecase

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// AgentToolUsecase answers the Harness's tool calls. The caller is always the run token's
// sender in the run token's chuyến đi, so nothing here trusts a request body for identity.
type AgentToolUsecase interface {
	FAQ(ctx context.Context, in *AgentFAQInput) (*AgentFAQOutput, error)
	// SuggestItinerary is UC-07-0001 alternative 1.1: the tool asks for the same
	// suggestion the Gợi ý phương án button asks for, for the run's own sender.
	SuggestItinerary(ctx context.Context, in *AgentSuggestInput) (*AgentSuggestOutput, error)
}

type AgentInferred = service.ConditionSet

type (
	AgentFAQInput struct {
		Run   model.RunPrincipal
		Query string
	}

	AgentFAQOutput struct {
		Status  string
		Missing []AgentMissingField
		Entries []string
	}

	AgentSuggestInput struct {
		Run             model.RunPrincipal
		Days            *int
		PlanCount       *int
		BudgetVND       *int64
		MaxLegMinutes   *float64
		StartDate       string
		MustVisit       []string
		Avoid           []string
		Inferred        *service.ConditionSet
		ExternalFactors map[string]any
		Check           bool
	}

	AgentReadyInput struct {
		Days            int
		PlanCount       int
		BudgetVND       int64
		MaxLegMinutes   *float64
		StartDate       string
		MustVisit       []string
		Avoid           []string
		Inferred        *service.ConditionSet
		ExternalFactors map[string]any
	}

	AgentSuggestOutput struct {
		Status             string
		Parameters         *service.PlanParameters
		Missing            []AgentMissingField
		Known              map[string]any
		Errors             []AgentFieldError
		Input              *AgentReadyInput
		Reason             string
		Detail             string
		Relax              []model.PlanRelaxation
		Plan               model.Plan
		Plans              []model.Plan
		Requested          int
		Found              int
		DiversitySatisfied bool
	}

	AgentMissingField struct {
		Field    string
		Question string
		Type     string
		Min      any
		Max      any
		Options  []string
	}

	AgentFieldError struct {
		Field       string
		Rule        string
		Message     string
		Got         any
		Suggestions []string
	}
)

// agentFieldDefinition is the single source of the tool's questions, types, bounds and messages.
type agentFieldDefinition struct {
	field     string
	question  string
	valueType string
	min       any
	max       any
	options   []string
	messages  map[string]string
}

func faqFieldTable() []agentFieldDefinition {
	return []agentFieldDefinition{{
		field: "q", question: "Bạn muốn hỏi gì về HarmoTrek?", valueType: "text",
	}}
}

func suggestFieldTable(maxDays, maxPlanCount int) []agentFieldDefinition {
	return []agentFieldDefinition{
		{field: "days", question: "Chuyến đi kéo dài mấy ngày?", valueType: "integer", min: 1, max: maxDays,
			messages: map[string]string{"OUT_OF_RANGE": fmt.Sprintf("Số ngày phải từ 1 đến %d.", maxDays)}},
		{field: "budget_vnd", question: "Ngân sách cho chuyến đi là bao nhiêu VND?", valueType: "vnd", min: 1,
			messages: map[string]string{"OUT_OF_RANGE": "Ngân sách phải lớn hơn 0 VND."}},
		{field: "start_date", question: "Chuyến đi bắt đầu ngày nào?", valueType: "date",
			messages: map[string]string{
				"INVALID_FORMAT": "Ngày bắt đầu phải có định dạng YYYY-MM-DD.",
				"BEFORE_TRIP":    "Ngày bắt đầu phải từ %s.",
				"AFTER_TRIP":     "Chuyến đi phải kết thúc chậm nhất vào %s.",
			}},
		{field: "must_visit", valueType: "place",
			messages: map[string]string{"UNKNOWN_PLACE": "Không tìm thấy '%s'."}},
		{field: "avoid", valueType: "place",
			messages: map[string]string{"UNKNOWN_PLACE": "Không tìm thấy '%s'."}},
		{field: "plan_count", question: "Bạn muốn mấy phương án?", valueType: "integer", min: 1, max: maxPlanCount,
			messages: map[string]string{"OUT_OF_RANGE": fmt.Sprintf("Số phương án phải từ 1 đến %d.", maxPlanCount)}},
	}
}

func missingField(def agentFieldDefinition) AgentMissingField {
	return AgentMissingField{
		Field: def.field, Question: def.question, Type: def.valueType,
		Min: def.min, Max: def.max, Options: def.options,
	}
}

func fieldError(def agentFieldDefinition, rule string, got any, args ...any) AgentFieldError {
	format := def.messages[rule]
	if format == "" {
		format = "Giá trị không hợp lệ."
	}
	return AgentFieldError{Field: def.field, Rule: rule, Message: fmt.Sprintf(format, args...), Got: got}
}

type agentToolUsecase struct {
	faq        service.FAQService
	plans      PlanUsecase
	parameters service.PlanParameterService
	trips      service.TripService
	members    service.MemberService
	places     service.PlaceService
	fields     []agentFieldDefinition
}

func NewAgentToolUsecase(
	faq service.FAQService,
	plans PlanUsecase,
	parameters service.PlanParameterService,
	trips service.TripService,
	members service.MemberService,
	places service.PlaceService,
	maxDays, maxPlanCount int,
) AgentToolUsecase {
	return &agentToolUsecase{faq: faq, plans: plans, parameters: parameters, trips: trips, members: members, places: places,
		fields: suggestFieldTable(maxDays, maxPlanCount)}
}

// FAQ answers UC-05-0007 alternative 3.3 from the help and policy pages.
func (u *agentToolUsecase) FAQ(ctx context.Context, in *AgentFAQInput) (*AgentFAQOutput, error) {
	if in.Run.RequestID == "" || in.Run.TripID == "" {
		return nil, model.ErrAgentRunTokenInvalid
	}
	query := strings.TrimSpace(in.Query)
	if query == "" {
		return &AgentFAQOutput{Status: "needs_input", Missing: []AgentMissingField{missingField(faqFieldTable()[0])}}, nil
	}
	entries, err := u.faq.Search(ctx, query)
	if err != nil {
		return nil, err
	}
	if entries == nil {
		entries = []string{}
	}
	return &AgentFAQOutput{Status: "ok", Entries: entries}, nil
}

// SuggestItinerary validates with Gin's field table, optionally stopping at ready, and
// queues only a complete real request through the same use case as the button.
func (u *agentToolUsecase) SuggestItinerary(ctx context.Context, in *AgentSuggestInput) (*AgentSuggestOutput, error) {
	if in.Run.RequestID == "" || in.Run.TripID == "" || in.Run.UserID == "" {
		return nil, model.ErrAgentRunTokenInvalid
	}
	trip, err := u.agentTrip(ctx, in.Run)
	if err != nil {
		return nil, err
	}
	sender := service.PlanParameterInput{
		Days: in.Days, PlanCount: in.PlanCount, BudgetVND: in.BudgetVND,
		MaxLegMinutes: in.MaxLegMinutes, StartDate: strings.TrimSpace(in.StartDate),
		Inferred: in.Inferred, ExternalFactors: in.ExternalFactors,
	}
	parameters, err := u.parameters.Build(ctx, trip, sender)
	if err != nil {
		if issues, ok := agentConditionErrors(err); ok {
			return &AgentSuggestOutput{Status: "invalid", Errors: issues, Known: map[string]any{}}, nil
		}
		return nil, err
	}
	known := knownParameters(parameters)
	invalid := []AgentFieldError{}
	if in.PlanCount != nil && (*in.PlanCount < 1 || *in.PlanCount > u.fields[5].max.(int)) {
		issue := fieldError(u.fields[5], "OUT_OF_RANGE", *in.PlanCount)
		if *in.PlanCount > u.fields[5].max.(int) {
			issue.Suggestions = []string{strconv.Itoa(u.fields[5].max.(int))}
		}
		invalid = append(invalid, issue)
		delete(known, "plan_count")
	}
	days := 0
	if value, ok := parameters.Fields["days"].Value.(int); ok {
		days = value
		if value < 1 || value > u.fields[0].max.(int) {
			invalid = append(invalid, fieldError(u.fields[0], "OUT_OF_RANGE", value))
			delete(known, "days")
		}
	}
	if budget, ok := parameters.Fields["budget_vnd"].Value.(int64); ok && budget <= 0 {
		invalid = append(invalid, fieldError(u.fields[1], "OUT_OF_RANGE", budget))
		delete(known, "budget_vnd")
	}
	if sender.StartDate != "" {
		parsed, parseErr := time.ParseInLocation(time.DateOnly, sender.StartDate, tripLocation())
		if parseErr != nil {
			invalid = append(invalid, fieldError(u.fields[2], "INVALID_FORMAT", in.StartDate))
			delete(known, "start_date")
		} else if !trip.StartDate.IsZero() && parsed.Before(calendarDate(trip.StartDate)) {
			invalid = append(invalid, fieldError(u.fields[2], "BEFORE_TRIP", in.StartDate,
				calendarDate(trip.StartDate).Format(time.DateOnly)))
		} else if days > 0 && !trip.EndDate.IsZero() &&
			parsed.AddDate(0, 0, days-1).After(calendarDate(trip.EndDate)) {
			invalid = append(invalid, fieldError(u.fields[2], "AFTER_TRIP", in.StartDate,
				calendarDate(trip.EndDate).Format(time.DateOnly)))
		}
	}
	if len(invalid) > 0 {
		return &AgentSuggestOutput{Status: "invalid", Errors: invalid, Known: known}, nil
	}
	if len(parameters.MissingFields) > 0 {
		missing := make([]AgentMissingField, 0, len(parameters.MissingFields))
		for _, field := range parameters.MissingFields {
			missing = append(missing, missingField(u.field(field)))
		}
		return &AgentSuggestOutput{Status: service.PlanParameterStatusNeedsInput,
			Parameters: &parameters, Missing: missing, Known: known}, nil
	}

	sender.MustVisit, invalid, err = u.resolvePlaces(ctx, "must_visit", in.MustVisit)
	if err != nil {
		return nil, err
	}
	var avoidErrors []AgentFieldError
	sender.Avoid, avoidErrors, err = u.resolvePlaces(ctx, "avoid", in.Avoid)
	if err != nil {
		return nil, err
	}
	invalid = append(invalid, avoidErrors...)
	if len(invalid) > 0 {
		return &AgentSuggestOutput{Status: "invalid", Errors: invalid, Known: known}, nil
	}
	if in.MustVisit == nil {
		sender.MustVisit = nil
	}
	if in.Avoid == nil {
		sender.Avoid = nil
	}
	parameters, err = u.parameters.Build(ctx, trip, sender)
	if err != nil {
		if issues, ok := agentConditionErrors(err); ok {
			return &AgentSuggestOutput{Status: "invalid", Errors: issues, Known: known}, nil
		}
		return nil, err
	}
	prepared := readyParameters(parameters)
	known = knownParameters(parameters)
	if in.Check {
		return &AgentSuggestOutput{Status: parameters.Status, Parameters: &parameters, Input: prepared, Known: known}, nil
	}
	if parameters.Status == service.PlanParameterStatusConflict {
		return &AgentSuggestOutput{Status: service.PlanParameterStatusConflict, Parameters: &parameters, Input: prepared, Known: known}, nil
	}

	out, err := u.plans.Suggest(ctx, &SuggestPlanInput{
		UserID: in.Run.UserID, TripID: in.Run.TripID, RequestID: in.Run.RequestID,
		Days: prepared.Days, PlanCount: &prepared.PlanCount, BudgetVND: prepared.BudgetVND, MaxLegMinutes: prepared.MaxLegMinutes,
		StartDate: prepared.StartDate, MustVisit: prepared.MustVisit, Avoid: prepared.Avoid,
		Inferred: prepared.Inferred, ExternalFactors: prepared.ExternalFactors,
	})
	if err != nil {
		if outcome, ok := agentPlanOutcome(err); ok {
			return outcome, nil
		}
		return nil, err
	}
	return &AgentSuggestOutput{Status: "ok", Plan: out.Plan, Plans: out.Plans,
		Requested: out.Requested, Found: out.Found, DiversitySatisfied: out.DiversitySatisfied}, nil
}

func agentConditionErrors(err error) ([]AgentFieldError, bool) {
	var validation *service.ConditionValidationError
	if !errors.As(err, &validation) {
		return nil, false
	}
	issues := make([]AgentFieldError, 0, len(validation.Issues))
	for _, issue := range validation.Issues {
		issues = append(issues, AgentFieldError{Field: issue.Field, Rule: issue.Rule, Message: issue.Message, Got: issue.Got})
	}
	return issues, true
}

func (u *agentToolUsecase) field(name string) agentFieldDefinition {
	for _, definition := range u.fields {
		if definition.field == name {
			return definition
		}
	}
	return agentFieldDefinition{field: name}
}

func knownParameters(parameters service.PlanParameters) map[string]any {
	known := map[string]any{"plan_count": parameters.Fields["plan_count"].Value}
	for _, field := range []string{"days", "budget_vnd", "start_date", "max_leg_minutes"} {
		if value := parameters.Fields[field].Value; value != nil {
			known[field] = value
		}
	}
	return known
}

func readyParameters(parameters service.PlanParameters) *AgentReadyInput {
	prepared := &AgentReadyInput{
		Days: parameters.Fields["days"].Value.(int), PlanCount: parameters.Fields["plan_count"].Value.(int),
		BudgetVND: parameters.Fields["budget_vnd"].Value.(int64), StartDate: parameters.Fields["start_date"].Value.(string),
		MustVisit: append([]string{}, parameters.Fields["must_visit"].Value.([]string)...),
		Avoid:     append([]string{}, parameters.Fields["avoid"].Value.([]string)...),
		Inferred:  parameters.Inferred, ExternalFactors: parameters.ExternalFactors,
	}
	if value := parameters.Fields["max_leg_minutes"].Value; value != nil {
		minutes := value.(float64)
		prepared.MaxLegMinutes = &minutes
	}
	return prepared
}

func (u *agentToolUsecase) agentTrip(ctx context.Context, run model.RunPrincipal) (model.Trip, error) {
	trip, err := u.trips.Get(ctx, run.TripID)
	if err != nil {
		return model.Trip{}, err
	}
	if _, err := u.members.TripRole(ctx, trip.ID, run.UserID); errors.Is(err, model.ErrNotFound) {
		return model.Trip{}, model.ErrTripNotFound
	} else if err != nil {
		return model.Trip{}, err
	}
	if trip.Status == model.TripEnded {
		return model.Trip{}, model.ErrTripEnded
	}
	return trip, nil
}

func (u *agentToolUsecase) resolvePlaces(ctx context.Context, field string, names []string) ([]string, []AgentFieldError, error) {
	if len(names) == 0 {
		return []string{}, nil, nil
	}
	choices, err := u.places.Choices(ctx)
	if err != nil {
		return nil, nil, err
	}
	def := u.fields[3]
	if field == "avoid" {
		def = u.fields[4]
	}
	ids := make([]string, 0, len(names))
	issues := []AgentFieldError{}
	for _, name := range names {
		match, ok := exactPlace(name, choices)
		if !ok {
			issue := fieldError(def, "UNKNOWN_PLACE", name, name)
			issue.Suggestions = placeSuggestions(name, choices)
			issues = append(issues, issue)
			continue
		}
		ids = append(ids, match.ID)
	}
	return ids, issues, nil
}

func exactPlace(raw string, choices []service.PlaceChoice) (service.PlaceChoice, bool) {
	normalized := normalizePlace(raw)
	for _, choice := range choices {
		if raw == choice.ID || (normalized != "" && normalized == normalizePlace(choice.Name)) {
			return choice, true
		}
	}
	return service.PlaceChoice{}, false
}

const maxPlaceSuggestions = 3

func placeSuggestions(raw string, choices []service.PlaceChoice) []string {
	type candidate struct {
		name     string
		distance int
	}
	candidates := make([]candidate, 0, len(choices))
	for _, choice := range choices {
		candidates = append(candidates, candidate{name: choice.Name, distance: editDistance(normalizePlace(raw), normalizePlace(choice.Name))})
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].distance < candidates[j].distance })
	limit := min(maxPlaceSuggestions, len(candidates))
	suggestions := make([]string, 0, limit)
	for _, choice := range candidates[:limit] {
		suggestions = append(suggestions, choice.name)
	}
	return suggestions
}

func normalizePlace(raw string) string {
	decomposed := norm.NFD.String(strings.ToLower(strings.TrimSpace(raw)))
	var normalized strings.Builder
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		switch r {
		case 'đ':
			normalized.WriteRune('d')
		default:
			normalized.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(normalized.String()), " ")
}

func editDistance(a, b string) int {
	previous := make([]int, len([]rune(b))+1)
	for j := range previous {
		previous[j] = j
	}
	for i, ra := range []rune(a) {
		current := make([]int, len(previous))
		current[0] = i + 1
		for j, rb := range []rune(b) {
			cost := 0
			if ra != rb {
				cost = 1
			}
			current[j+1] = min(current[j]+1, previous[j+1]+1, previous[j]+cost)
		}
		previous = current
	}
	return previous[len(previous)-1]
}

func agentPlanOutcome(err error) (*AgentSuggestOutput, bool) {
	var infeasible *model.InfeasiblePlan
	if errors.As(err, &infeasible) {
		return &AgentSuggestOutput{Status: "infeasible", Reason: infeasible.Reason,
			Detail: infeasible.Detail, Relax: infeasible.Relax}, true
	}
	var domain *model.Error
	if errors.As(err, &domain) && domain.Code == model.ErrNoFeasiblePlan.Code {
		detail := strings.TrimPrefix(domain.Message, "Không lập được phương án: ")
		return &AgentSuggestOutput{Status: "infeasible", Reason: model.ErrNoFeasiblePlan.Code,
			Detail: detail, Relax: []model.PlanRelaxation{}}, true
	}
	return nil, false
}

func tripLocation() *time.Location {
	location, err := time.LoadLocation(service.TripTimeZone)
	if err != nil {
		return time.UTC
	}
	return location
}

func calendarDate(value time.Time) time.Time {
	local := value.In(tripLocation())
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, local.Location())
}
