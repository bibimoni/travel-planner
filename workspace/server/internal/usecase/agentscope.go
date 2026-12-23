package usecase

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// placeIDsField is the shortlist in the tool input, the review form and its answer.
const placeIDsField = "place_ids"

type (
	// AgentPlacesInput is one search; Destination is a name, empty for that of the chuyến đi.
	AgentPlacesInput struct {
		Run         model.RunPrincipal
		Query       string
		Destination string
		Category    string
	}

	AgentPlacesOutput struct {
		Status      string
		Errors      []AgentFieldError
		Destination string
		Found       service.PlaceSearch
	}
)

// suggestScope is what a suggestion is narrowed to: the shortlist, and the days of a phương án that change.
type suggestScope struct {
	destination string
	placeIDs    []string
	base        *model.Plan
	from, to    int
}

// SearchPlaces looks only in the system's own catalog, among the places a plan can use.
func (u *agentToolUsecase) SearchPlaces(ctx context.Context, in *AgentPlacesInput) (*AgentPlacesOutput, error) {
	if in.Run.RequestID == "" || in.Run.TripID == "" || in.Run.UserID == "" {
		return nil, model.ErrAgentRunTokenInvalid
	}
	trip, err := u.agentTrip(ctx, in.Run)
	if err != nil {
		return nil, err
	}
	query, category := strings.TrimSpace(in.Query), strings.TrimSpace(in.Category)
	if query == "" && category == "" {
		return nil, model.InvalidFields{"q": model.RuleRequired}
	}
	if utf8.RuneCountInString(query) > u.searchMaxLength {
		return nil, model.InvalidFields{"q": model.RuleTooLong}
	}
	destinations, err := u.places.Destinations(ctx)
	if err != nil {
		return nil, err
	}
	destination, issue := u.namedDestination(destinations, trip, in.Destination)
	if issue != nil {
		return &AgentPlacesOutput{Status: "invalid", Errors: []AgentFieldError{*issue}}, nil
	}
	found, err := u.places.Search(ctx, service.PlaceQuery{Destination: destination, Text: query, Category: category})
	if err != nil {
		return nil, err
	}
	return &AgentPlacesOutput{Status: "ok", Destination: destination.Name, Found: found}, nil
}

// namedDestination finds a điểm đến by name; without a name it is that of the chuyến đi, or the default one.
func (u *agentToolUsecase) namedDestination(destinations []service.DestinationChoice, trip model.Trip, name string) (model.Destination, *AgentFieldError) {
	names := make([]string, 0, len(destinations))
	for _, choice := range destinations {
		destination := choice.Destination
		names = append(names, destination.Name)
		switch {
		case name != "" && !destinationMatchesHint(destination.Name, name),
			name == "" && trip.DestinationID != "" && destination.ID != trip.DestinationID,
			name == "" && trip.DestinationID == "" && destination.Name != u.defaultDestination:
			continue
		}
		return destination, nil
	}
	issue := fieldError(u.field("destination"), "UNKNOWN_DESTINATION", name, name)
	issue.Suggestions = names
	return model.Destination{}, &issue
}

// suggestScope reads and checks what the suggestion is narrowed to. A chuyến đi without a điểm đến gets the one the
// phương án or the request names, for this suggestion only.
func (u *agentToolUsecase) suggestScope(ctx context.Context, trip *model.Trip, in *AgentSuggestInput, run model.RequestRunContext) (suggestScope, []AgentFieldError, error) {
	scope := suggestScope{placeIDs: slices.Compact(slices.Sorted(slices.Values(in.PlaceIDs)))}
	if run.PlanParametersAnswered {
		if len(scope.placeIDs) > 0 && run.PlanShortlist == nil {
			return scope, []AgentFieldError{fieldError(u.field(placeIDsField), "NOT_SHOWN", in.PlaceIDs)}, nil
		}
		// The sender's own answer decides, not what the model made of it.
		scope.placeIDs = run.PlanShortlist
		part := run.PlanPart
		if part == nil && in.PlanID != "" {
			return scope, []AgentFieldError{fieldError(u.field("plan_id"), "NOT_SHOWN", in.PlanID)}, nil
		}
		if part != nil {
			in.PlanID, in.FromDay, in.ToDay = part.PlanID, &part.FromDay, &part.ToDay
		}
	}
	if in.PlanID != "" || in.FromDay != nil || in.ToDay != nil {
		if issue, err := u.readPart(ctx, &scope, in); issue != nil || err != nil {
			return scope, issue, err
		}
	}
	if scope.base == nil && in.Destination == "" && len(scope.placeIDs) == 0 {
		return scope, nil, nil
	}
	choices, err := u.places.AllChoices(ctx)
	if err != nil {
		return scope, nil, err
	}
	byID := make(map[string]service.PlaceChoice, len(choices))
	for _, choice := range choices {
		byID[choice.ID] = choice
	}
	if scope.base != nil && trip.DestinationID == "" {
		for _, day := range scope.base.Days {
			for _, stop := range day.Items {
				if trip.DestinationID == "" {
					trip.DestinationID = byID[stop.PlaceID].DestinationID
				}
			}
		}
	}
	if in.Destination != "" {
		destinations, err := u.places.Destinations(ctx)
		if err != nil {
			return scope, nil, err
		}
		destination, issue := u.namedDestination(destinations, *trip, in.Destination)
		if issue != nil {
			return scope, []AgentFieldError{*issue}, nil
		}
		if trip.DestinationID != "" && trip.DestinationID != destination.ID {
			own, err := u.places.Destination(ctx, trip.DestinationID)
			if err != nil {
				return scope, nil, err
			}
			return scope, []AgentFieldError{fieldError(u.field("destination"), "OTHER_DESTINATION", in.Destination, own.Name, destination.Name)}, nil
		}
		trip.DestinationID, scope.destination = destination.ID, destination.Name
	}
	return scope, u.shortlistErrors(scope, byID, u.effectiveDestinationID(*trip, choices)), nil
}

func (u *agentToolUsecase) readPart(ctx context.Context, scope *suggestScope, in *AgentSuggestInput) ([]AgentFieldError, error) {
	// The history writes a phương án as !id.
	planID := strings.TrimPrefix(strings.TrimSpace(in.PlanID), "!")
	if planID == "" {
		return []AgentFieldError{fieldError(u.field("plan_id"), "REQUIRED", nil)}, nil
	}
	if in.FromDay == nil {
		return []AgentFieldError{fieldError(u.field("from_day"), "REQUIRED", nil)}, nil
	}
	found, err := u.plans.Get(ctx, &GetPlanInput{UserID: in.Run.UserID, TripID: in.Run.TripID, PlanID: planID})
	var malformed model.InvalidFields
	if errors.Is(err, model.ErrPlanNotFound) || errors.As(err, &malformed) {
		return []AgentFieldError{fieldError(u.field("plan_id"), "UNKNOWN_PLAN", in.PlanID, in.PlanID)}, nil
	}
	if err != nil {
		return nil, err
	}
	scope.base, scope.from, scope.to = &found.Plan, *in.FromDay, *in.FromDay
	if in.ToDay != nil {
		scope.to = *in.ToDay
	}
	if days := found.Plan.DayCount(); scope.from < 1 || scope.to < scope.from || scope.to > days {
		return []AgentFieldError{fieldError(u.field("from_day"), "OUT_OF_RANGE", []int{scope.from, scope.to}, days)}, nil
	}
	return nil, nil
}

func (u *agentToolUsecase) shortlistErrors(scope suggestScope, byID map[string]service.PlaceChoice, destinationID string) []AgentFieldError {
	var issues []AgentFieldError
	for _, id := range scope.placeIDs {
		choice, known := byID[id]
		rule := ""
		switch {
		case !known:
			rule, choice.Name = "UNKNOWN_PLACE", id
		case !placeUsable(choice):
			rule = "UNUSABLE_PLACE"
		case choice.DestinationID != destinationID:
			rule = "OUTSIDE_DESTINATION"
		case scope.keeps(id):
			rule = "ALREADY_PLANNED"
		default:
			continue
		}
		issues = append(issues, fieldError(u.field(placeIDsField), rule, id, choice.Name))
	}
	return issues
}

// keeps tells whether a day outside the part already visits this place.
func (s suggestScope) keeps(placeID string) bool {
	if s.base == nil {
		return false
	}
	for _, day := range s.base.Days {
		for _, stop := range day.Items {
			if stop.PlaceID == placeID && (day.Day < s.from || day.Day > s.to) {
				return true
			}
		}
	}
	return false
}

func (s suggestScope) part() *service.PlanPart {
	if s.base == nil {
		return nil
	}
	return &service.PlanPart{Plan: *s.base, From: s.from, To: s.to}
}

// fill adds the scope to the input the model sends back for the real solve.
func (s suggestScope) fill(prepared *AgentReadyInput) *AgentReadyInput {
	prepared.Destination, prepared.PlaceIDs = s.destination, s.placeIDs
	if s.base != nil {
		prepared.PlanID, prepared.FromDay, prepared.ToDay = s.base.ID, s.from, s.to
	}
	return prepared
}

// ask adds the scope to the review form: which days change, and the shortlist with every place that may join it.
func (s suggestScope) ask(form *model.AskUserCall, choices []service.PlaceChoice) {
	if s.base != nil {
		form.Part = &model.PlanPartRef{PlanID: s.base.ID, FromDay: s.from, ToDay: s.to}
		for index := range form.Questions {
			if slices.Contains([]string{"days", "start_date", "end_date"}, form.Questions[index].ID) {
				form.Questions[index].ReadOnly = true
			}
			if form.Questions[index].ID == "end_date" {
				form.Questions[index].Value = s.base.EndDate.Format("2006-01-02")
			}
		}
		form.Questions = append(form.Questions, model.AskUserQuestion{
			ID: "plan_part", Prompt: "Phần được lập lại", Type: "text", ReadOnly: true,
			Value:  "Chỉ lập lại " + service.DayRange(s.from, s.to) + "; các ngày khác giữ nguyên. Ngân sách là của cả chuyến đi.",
			Source: service.PlanParameterSourceUser, SourceLabel: planParameterSourceLabel(service.PlanParameterSourceUser),
		})
	}
	if len(s.placeIDs) == 0 {
		return
	}
	destinationID := ""
	for _, choice := range choices {
		if slices.Contains(s.placeIDs, choice.ID) {
			destinationID = choice.DestinationID
		}
	}
	question := model.AskUserQuestion{
		ID: placeIDsField, Type: "multi_choice", Value: s.placeIDs,
		Prompt: "Địa điểm để xếp lịch (chỉ chọn trong danh sách này và các địa điểm thành viên đã yêu cầu; bỏ hết thì hệ thống tự chọn)",
		Source: service.PlanParameterSourceAssistant, SourceLabel: planParameterSourceLabel(service.PlanParameterSourceAssistant),
	}
	for _, choice := range choices {
		if choice.DestinationID == destinationID && !s.keeps(choice.ID) {
			question.Options = append(question.Options, model.AskUserOption{Value: choice.ID, Label: choice.Name})
		}
	}
	form.Questions = append(form.Questions, question)
}
