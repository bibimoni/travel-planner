package usecase

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// placeIDsField is the shortlist in the tool input, the review form and its answer.
const placeIDsField = "place_ids"

// The limits on the rest of a running chuyến đi, under the same names in the tool input, the review form and its answer.
const (
	maxStopsField = "max_stops_per_day"
	dayStartField = "day_start"
	paceField     = "pace"
)

// freeDaysField is what to do with the days of a skipped điểm đến, in the tool input, the review form and its answer.
const freeDaysField = "free_days"

// paces are the values of travel_pace, the gentlest first.
var paces = []string{"relaxed", "normal", "fast"}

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
	// rest is set for what is still ahead of a running chuyến đi, which keeps to limits.
	rest   *service.PlanPart
	limits model.PlanLimits
	// outline is the version of the khung a whole new phương án follows; base then holds no days.
	outline int
	// skipID is the điểm đến to leave out, and skipOptions what can be done with its days.
	skipID      string
	skipOptions []service.SkipOption
	freeDays    string
	// carried are the fields and place ids taken from the lịch trình in force, not said by the sender.
	carried map[string]bool
}

// source is where a value of the review form is from.
func (s suggestScope) source(key, source string) string {
	if source == service.PlanParameterSourceUser && s.carried[key] {
		return service.PlanParameterSourceSchedule
	}
	return source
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
	shownOutline := 0
	if run.PlanParametersAnswered {
		if len(scope.placeIDs) > 0 && run.PlanShortlist == nil {
			return scope, []AgentFieldError{fieldError(u.field(placeIDsField), "NOT_SHOWN", in.PlaceIDs)}, nil
		}
		// The sender's own answer decides, not what the model made of it.
		scope.placeIDs = run.PlanShortlist
		part := run.PlanPart
		if in.Outline && (part == nil || part.OutlineVersion == 0) {
			return scope, []AgentFieldError{fieldError(u.field("outline"), "NOT_SHOWN", true)}, nil
		}
		if part != nil && part.OutlineVersion > 0 {
			in.Outline, shownOutline, part = true, part.OutlineVersion, nil
		}
		if in.SkipDestination != "" && (part == nil || part.SkipDestinationID == "") {
			return scope, []AgentFieldError{fieldError(u.field("skip_destination"), "NOT_SHOWN", in.SkipDestination)}, nil
		}
		if part != nil && part.SkipDestinationID != "" {
			if part.FreeDays == "" {
				return scope, []AgentFieldError{fieldError(u.field(freeDaysField), "REQUIRED", nil)}, nil
			}
			scope.skipID, in.FreeDays = part.SkipDestinationID, part.FreeDays
		}
		if in.Rest && (part == nil || !part.Rest) {
			return scope, []AgentFieldError{fieldError(u.field("rest"), "NOT_SHOWN", true)}, nil
		}
		if part == nil && in.PlanID != "" {
			return scope, []AgentFieldError{fieldError(u.field("plan_id"), "NOT_SHOWN", in.PlanID)}, nil
		}
		if part != nil {
			in.PlanID, in.FromDay, in.ToDay, in.Rest = part.PlanID, &part.FromDay, &part.ToDay, part.Rest
		}
		if in.Rest && run.PlanLimits != nil {
			in.Limits, in.Lighter = *run.PlanLimits, false
		}
	}
	if scope.skipID == "" && in.SkipDestination != "" {
		destinations, err := u.places.Destinations(ctx)
		if err != nil {
			return scope, nil, err
		}
		destination, issue := u.namedDestination(destinations, *trip, in.SkipDestination)
		if issue != nil {
			issue.Field = "skip_destination"
			return scope, []AgentFieldError{*issue}, nil
		}
		scope.skipID = destination.ID
	}
	if scope.skipID != "" {
		in.Rest, in.Outline = true, false
		if in.FreeDays != "" && !slices.Contains(service.FreeDayChoices(), in.FreeDays) {
			issue := fieldError(u.field(freeDaysField), "NOT_ALLOWED", in.FreeDays, in.FreeDays)
			issue.Suggestions = service.FreeDayChoices()
			return scope, []AgentFieldError{issue}, nil
		}
		if len(scope.placeIDs) > 0 {
			return scope, []AgentFieldError{fieldError(u.field(placeIDsField), "NOT_WITH_SKIP", in.PlaceIDs)}, nil
		}
	}
	if in.Outline {
		if issues, err := u.outlineScope(ctx, &scope, in, shownOutline); len(issues) > 0 || err != nil {
			return scope, issues, err
		}
	} else if in.Rest {
		if issues, err := u.readRest(ctx, &scope, in, run.PlanParametersAnswered); len(issues) > 0 || err != nil {
			return scope, issues, err
		}
	} else if limited := u.limitsWithoutRest(in); limited != nil {
		return scope, limited, nil
	} else if in.PlanID != "" || in.FromDay != nil || in.ToDay != nil {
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
	return scope, u.shortlistErrors(scope, byID, scope.destinations(u.effectiveDestinationID(*trip, choices))), nil
}

// readRest finds what is still ahead of the running chuyến đi, and carries over what the nhóm asked for before.
func (u *agentToolUsecase) readRest(ctx context.Context, scope *suggestScope, in *AgentSuggestInput, answered bool) ([]AgentFieldError, error) {
	limits := in.Limits
	if in.Lighter {
		limits.MaxStopsPerDay = cmp.Or(limits.MaxStopsPerDay, u.replan.Lighter.MaxStopsPerDay)
		limits.DayStart = cmp.Or(limits.DayStart, u.replan.Lighter.DayStart)
		limits.Pace = cmp.Or(limits.Pace, u.replan.Lighter.Pace)
	}
	if issues := u.limitErrors(limits); len(issues) > 0 {
		return issues, nil
	}
	find := &RestInput{UserID: in.Run.UserID, TripID: in.Run.TripID, SkipDestinationID: scope.skipID}
	if answered {
		find.FreeDays = in.FreeDays
		// The form spoke of this lịch trình; another one needs a new look.
		find.PlanID = in.PlanID
	}
	if in.FromDay != nil {
		find.FromDay = *in.FromDay
	}
	if in.ToDay != nil {
		find.ToDay = *in.ToDay
	}
	found, err := u.runs.Rest(ctx, find)
	if err != nil {
		return nil, err
	}
	if scope.skipOptions = found.Options; slices.ContainsFunc(found.Options, func(option service.SkipOption) bool { return option.Value == in.FreeDays }) {
		scope.freeDays = in.FreeDays
	}
	scope.rest, scope.limits = &found.Part, limits
	scope.base, scope.from, scope.to = &found.Part.Plan, found.Part.From, found.Part.To
	asked, one := found.Asked, 1
	in.PlanCount = &one
	scope.carried = map[string]bool{}
	if in.BudgetVND == nil && asked.BudgetVND > 0 {
		in.BudgetVND, scope.carried["budget_vnd"] = &asked.BudgetVND, true
	}
	if in.MaxLegMinutes == nil {
		in.MaxLegMinutes, scope.carried["max_leg_minutes"] = asked.MaxLegMinutes, true
	}
	if len(in.TravelModes) == 0 {
		in.TravelModes, scope.carried["travel_modes"] = asked.TravelModes, true
	}
	if in.OwnVehicle == "" {
		in.OwnVehicle, in.OwnVehicleDays, scope.carried["own_vehicle"] = asked.OwnVehicle, asked.OwnVehicleDays, true
	}
	// Before the form, what the sender names comes on top; afterwards their own answer is complete.
	carry := func(field string, said *[]string, kept []string) {
		if answered && *said != nil {
			return
		}
		scope.carried[field] = len(*said) == 0
		for _, id := range kept {
			scope.carried[id] = !slices.Contains(*said, id)
		}
		*said = slices.Concat([]string{}, kept, *said)
	}
	carry("must_visit", &in.MustVisit, asked.MustVisit)
	carry("avoid", &in.Avoid, asked.Avoid)
	return nil, nil
}

func (u *agentToolUsecase) limitErrors(limits model.PlanLimits) []AgentFieldError {
	var issues []AgentFieldError
	if limits.MaxStopsPerDay < 0 {
		issues = append(issues, fieldError(u.field(maxStopsField), "OUT_OF_RANGE", limits.MaxStopsPerDay))
	}
	if limits.DayStart != "" {
		at, err := time.Parse(service.ClockLayout, limits.DayStart)
		if minute := at.Hour()*60 + at.Minute(); err != nil || minute < u.replan.DayStartMinute || minute >= u.replan.DayEndMinute {
			clock := func(minute int) string { return fmt.Sprintf("%02d:%02d", minute/60, minute%60) }
			issues = append(issues, fieldError(u.field(dayStartField), "OUT_OF_RANGE", limits.DayStart, clock(u.replan.DayStartMinute), clock(u.replan.DayEndMinute)))
		}
	}
	if limits.Pace != "" && !slices.Contains(paces, limits.Pace) {
		issue := fieldError(u.field(paceField), "NOT_ALLOWED", limits.Pace, limits.Pace)
		issue.Suggestions = paces
		issues = append(issues, issue)
	}
	return issues
}

// limitsWithoutRest refuses limits that would be dropped without a word.
func (u *agentToolUsecase) limitsWithoutRest(in *AgentSuggestInput) (issues []AgentFieldError) {
	for _, limit := range []struct {
		field string
		got   any
		set   bool
	}{{maxStopsField, in.Limits.MaxStopsPerDay, in.Limits.MaxStopsPerDay != 0}, {dayStartField, in.Limits.DayStart, in.Limits.DayStart != ""},
		{paceField, in.Limits.Pace, in.Limits.Pace != ""}} {
		if limit.set {
			issues = append(issues, fieldError(u.field(limit.field), "ONLY_WITH_REST", limit.got))
		}
	}
	return issues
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

func (u *agentToolUsecase) shortlistErrors(scope suggestScope, byID map[string]service.PlaceChoice, destinations []string) []AgentFieldError {
	var issues []AgentFieldError
	for _, id := range scope.placeIDs {
		choice, known := byID[id]
		rule := ""
		switch {
		case !known:
			rule, choice.Name = "UNKNOWN_PLACE", id
		case !placeUsable(choice):
			rule = "UNUSABLE_PLACE"
		case !slices.Contains(destinations, choice.DestinationID):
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

// destinations are those of the days that are planned; without a khung, that of the chuyến đi.
func (s suggestScope) destinations(own string) []string {
	if s.base == nil || s.base.Outline == nil {
		return []string{own}
	}
	var found []string
	for index, stay := range s.base.Outline.Stays {
		if first, last := s.base.Outline.Range(index); first <= s.to && last >= s.from {
			found = append(found, stay.DestinationID)
		}
	}
	return found
}

// framed tells that the days are those of a khung.
func (s suggestScope) framed() bool { return s.base != nil && s.base.Outline != nil }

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
	return s.rest != nil && slices.ContainsFunc(s.rest.Rest.Done, func(stop model.ItineraryItem) bool { return stop.PlaceID == placeID })
}

func (s suggestScope) part() *service.PlanPart {
	if s.rest != nil {
		return s.rest
	}
	if s.base == nil || s.outline > 0 {
		return nil
	}
	return &service.PlanPart{Plan: *s.base, From: s.from, To: s.to}
}

// fill adds the scope to the input the model sends back for the real solve.
func (s suggestScope) fill(prepared *AgentReadyInput) *AgentReadyInput {
	prepared.Destination, prepared.PlaceIDs = s.destination, s.placeIDs
	prepared.Rest, prepared.PlanLimits = s.rest != nil, s.limits
	prepared.Outline, prepared.FreeDays = s.outline > 0, s.freeDays
	if s.skipID != "" {
		prepared.SkipDestination = s.rest.Rest.Skip.Destination
	}
	if s.base != nil && s.outline == 0 {
		prepared.PlanID, prepared.FromDay, prepared.ToDay = s.base.ID, s.from, s.to
	}
	return prepared
}

// ask adds the scope to the review form: which days change, and the shortlist with every place that may join it.
func (s suggestScope) ask(form *model.AskUserCall, choices []service.PlaceChoice) {
	if s.base != nil {
		form.Part = &model.PlanPartRef{PlanID: s.base.ID, FromDay: s.from, ToDay: s.to, Rest: s.rest != nil, OutlineVersion: s.outline, SkipDestinationID: s.skipID}
		readOnly := []string{"days", "start_date", "end_date"}
		text := "Chỉ lập lại " + service.DayRange(s.from, s.to) + "; các ngày khác giữ nguyên. Ngân sách là của cả chuyến đi."
		if s.rest != nil {
			readOnly = append(readOnly, "plan_count")
			text = "Lập lại " + s.rest.Label() + "; những gì diễn ra trước đó giữ nguyên, các điểm bắt buộc giữ đúng giờ. Ngân sách là của cả chuyến đi. " +
				"Kết quả là một đề xuất điều chỉnh: lịch trình chỉ đổi khi Trưởng nhóm áp dụng."
		}
		if s.skipID != "" {
			text = "Bỏ " + s.rest.Rest.Skip.Destination + " khỏi phần còn lại của chuyến đi; những gì diễn ra trước đó giữ nguyên. Vé đã đặt không còn dùng sẽ được đánh dấu \"" +
				model.TransferChangeNote + "\"; hệ thống không biết vé có được hoàn tiền không. Kết quả là một đề xuất điều chỉnh: lịch trình chỉ đổi khi Trưởng nhóm áp dụng."
			// How many days are left follows from the answer below.
			form.Questions = slices.DeleteFunc(form.Questions, func(question model.AskUserQuestion) bool {
				return question.ID == "days" || question.ID == "end_date"
			})
			s.askFreeDays(form)
		}
		if s.outline > 0 {
			readOnly = append(readOnly, "budget_vnd")
			text = "Lập theo khung đã xác nhận: " + s.base.Outline.Text() + ". Muốn đổi ngày, điểm đến hay ngân sách thì sửa khung trước."
		}
		for index := range form.Questions {
			if slices.Contains(readOnly, form.Questions[index].ID) {
				form.Questions[index].ReadOnly = true
			}
			if form.Questions[index].ID == "end_date" {
				form.Questions[index].Value = s.base.EndDate.Format("2006-01-02")
			}
		}
		form.Questions = append(form.Questions, model.AskUserQuestion{
			ID: "plan_part", Prompt: "Phần được lập lại", Type: "text", ReadOnly: true,
			Value:  text,
			Source: service.PlanParameterSourceUser, SourceLabel: planParameterSourceLabel(service.PlanParameterSourceUser),
		})
	}
	if s.rest != nil {
		s.askLimits(form)
	}
	if len(s.placeIDs) == 0 {
		return
	}
	var destinations []string
	for _, choice := range choices {
		if slices.Contains(s.placeIDs, choice.ID) {
			destinations = append(destinations, choice.DestinationID)
		}
	}
	question := model.AskUserQuestion{
		ID: placeIDsField, Type: "multi_choice", Value: s.placeIDs,
		Prompt: "Địa điểm để xếp lịch (chỉ chọn trong danh sách này và các địa điểm thành viên đã yêu cầu; bỏ hết thì hệ thống tự chọn)",
		Source: service.PlanParameterSourceAssistant, SourceLabel: planParameterSourceLabel(service.PlanParameterSourceAssistant),
	}
	for _, choice := range choices {
		if slices.Contains(destinations, choice.DestinationID) && !s.keeps(choice.ID) {
			question.Options = append(question.Options, model.AskUserOption{Value: choice.ID, Label: choice.Name})
		}
	}
	form.Questions = append(form.Questions, question)
}

// askFreeDays asks what to do with the days of the skipped điểm đến; the app never decides that itself.
func (s suggestScope) askFreeDays(form *model.AskUserCall) {
	question := model.AskUserQuestion{ID: freeDaysField, Prompt: "Làm gì với những ngày trống khi không đi " + s.rest.Rest.Skip.Destination + "?",
		Type: "choice", Required: true, Source: service.PlanParameterSourceAssistant, SourceLabel: planParameterSourceLabel(service.PlanParameterSourceAssistant)}
	if s.freeDays != "" {
		question.Value = s.freeDays
	}
	for _, option := range s.skipOptions {
		question.Options = append(question.Options, model.AskUserOption{Value: option.Value, Label: option.Text})
	}
	form.Questions = append(form.Questions, question)
}

// askLimits shows the limits the assistant understood, for the sender to correct.
func (s suggestScope) askLimits(form *model.AskUserCall) {
	least := 1.0
	stops := model.AskUserQuestion{ID: maxStopsField, Prompt: "Số điểm nhiều nhất mỗi ngày", Type: "integer", Min: &least}
	start := model.AskUserQuestion{ID: dayStartField, Prompt: "Giờ sớm nhất rời khách sạn mỗi ngày", Type: "time"}
	pace := model.AskUserQuestion{ID: paceField, Prompt: "Nhịp đi cho cả nhóm (giới hạn đi bộ và vận động mỗi ngày)", Type: "choice"}
	if s.limits.MaxStopsPerDay > 0 {
		stops.Value = s.limits.MaxStopsPerDay
	}
	if s.limits.DayStart != "" {
		start.Value = s.limits.DayStart
	}
	if s.limits.Pace != "" {
		pace.Value = s.limits.Pace
	}
	for _, value := range paces {
		pace.Options = append(pace.Options, model.AskUserOption{Value: value, Label: model.PaceName(value)})
	}
	for _, question := range []model.AskUserQuestion{stops, start, pace} {
		question.Source = service.PlanParameterSourceAssistant
		question.SourceLabel = planParameterSourceLabel(question.Source)
		form.Questions = append(form.Questions, question)
	}
}
