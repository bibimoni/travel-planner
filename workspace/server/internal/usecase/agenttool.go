package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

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
	// SearchPlaces supports UC-07-0001 alternative 1.1: the assistant looks up places before it names any.
	SearchPlaces(ctx context.Context, in *AgentPlacesInput) (*AgentPlacesOutput, error)
	// DraftTrip supports UC-07-0001 alternative 1.1 for a chuyến đi over several điểm đến: the khung comes first.
	DraftTrip(ctx context.Context, in *AgentDraftInput) (*AgentDraftOutput, error)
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
		Run            model.RunPrincipal
		Days           *int
		PlanCount      *int
		BudgetVND      *int64
		MaxLegMinutes  *float64
		StartDate      string
		MustVisit      []string
		Avoid          []string
		TravelModes    []string
		OwnVehicle     string
		OwnVehicleDays []int
		Destination    string
		PlaceIDs       []string
		PlanID         string
		FromDay        *int
		ToDay          *int
		// Rest plans what is still ahead of a running chuyến đi again and sends it as a đề xuất điều chỉnh. Lighter
		// fills the limits the sender gave no number for.
		Rest    bool
		Lighter bool
		// Outline plans every điểm đến of the confirmed khung.
		Outline bool
		// SkipDestination names a điểm đến a running chuyến đi leaves out; FreeDays is what the sender wants with its days.
		SkipDestination string
		FreeDays        string
		Limits          model.PlanLimits
		Inferred        *service.ConditionSet
		ExternalFactors map[string]any
		Check           bool
		// Confirmed is legacy wire input; only an answered plan_parameters run confirms.
		Confirmed bool
	}

	AgentReadyInput struct {
		Days            int      `json:"days"`
		PlanCount       int      `json:"plan_count"`
		BudgetVND       int64    `json:"budget_vnd"`
		MaxLegMinutes   *float64 `json:"max_leg_minutes,omitempty"`
		StartDate       string   `json:"start_date"`
		MustVisit       []string `json:"must_visit"`
		Avoid           []string `json:"avoid"`
		TravelModes     []string `json:"travel_modes,omitempty"`
		OwnVehicle      string   `json:"own_vehicle,omitempty"`
		OwnVehicleDays  []int    `json:"own_vehicle_days,omitempty"`
		Destination     string   `json:"destination,omitempty"`
		PlaceIDs        []string `json:"place_ids,omitempty"`
		PlanID          string   `json:"plan_id,omitempty"`
		FromDay         int      `json:"from_day,omitempty"`
		ToDay           int      `json:"to_day,omitempty"`
		Rest            bool     `json:"rest,omitempty"`
		Outline         bool     `json:"outline,omitempty"`
		SkipDestination string   `json:"skip_destination,omitempty"`
		FreeDays        string   `json:"free_days,omitempty"`
		model.PlanLimits
		Inferred        *service.ConditionSet `json:"inferred,omitempty"`
		ExternalFactors map[string]any        `json:"external_factors,omitempty"`
	}

	AgentSuggestOutput struct {
		Status             string
		Form               *model.AskUserCall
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
		// Adjustment is the đề xuất điều chỉnh a new rest of the trip became, with status proposed.
		Adjustment *model.Adjustment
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
			messages: map[string]string{"UNKNOWN_PLACE": "Không tìm thấy '%s'.",
				"AMBIGUOUS_PLACE":     "Có nhiều địa điểm cùng tên '%s': %s. Hãy nói rõ địa điểm bạn muốn hoặc chọn một địa điểm khác.",
				"OUTSIDE_DESTINATION": "Địa điểm bắt buộc '%s' không thuộc điểm đến '%s' của chuyến đi. Hãy bỏ chọn hoặc chọn địa điểm khác."}},
		{field: "avoid", valueType: "place",
			messages: map[string]string{"UNKNOWN_PLACE": "Không tìm thấy '%s'.",
				"AMBIGUOUS_PLACE": "Có nhiều địa điểm cùng tên '%s': %s. Hãy nói rõ địa điểm bạn muốn hoặc chọn một địa điểm khác."}},
		{field: "plan_count", question: "Bạn muốn mấy phương án?", valueType: "integer", min: 1, max: maxPlanCount,
			messages: map[string]string{"OUT_OF_RANGE": fmt.Sprintf("Số phương án phải từ 1 đến %d.", maxPlanCount)}},
		{field: "travel_modes", valueType: "multi_choice", options: []string{model.TravelWalk, model.TravelMotorbike, model.TravelCar},
			messages: map[string]string{"NOT_ALLOWED": "Không có cách đi '%s'. Hãy chọn trong: walk (đi bộ), motorbike (xe máy công nghệ), car (ô tô công nghệ)."}},
		{field: "own_vehicle", valueType: "choice", options: []string{model.TravelOwnMotorbike, model.TravelOwnCar},
			messages: map[string]string{"NOT_ALLOWED": "Không có xe riêng '%s'. Hãy chọn own_motorbike (xe máy của nhóm) hoặc own_car (ô tô của nhóm)."}},
		{field: "own_vehicle_days", valueType: "integer",
			messages: map[string]string{"OUT_OF_RANGE": "Ngày đi xe riêng phải nằm trong chuyến đi (từ 1), và cần có own_vehicle."}},
		{field: "destination", valueType: "text",
			messages: map[string]string{"UNKNOWN_DESTINATION": "Hệ thống chưa có điểm đến '%s'.",
				"OTHER_DESTINATION": "Chuyến đi ở '%s', nên không thể lập phương án ở '%s'."}},
		{field: "plan_id", valueType: "text",
			messages: map[string]string{"REQUIRED": "Cần plan_id của phương án có các ngày khác được giữ nguyên.",
				"UNKNOWN_PLAN": "Không tìm thấy phương án '%s' trong chuyến đi.",
				"NOT_SHOWN":    "Người gửi đã xác nhận lập cả chuyến đi, không phải một phần; hãy kiểm tra lại với check: true trong một yêu cầu mới."}},
		{field: "from_day", valueType: "integer",
			messages: map[string]string{"REQUIRED": "Cần cho biết lập lại từ ngày nào.",
				"OUT_OF_RANGE": "Các ngày lập lại phải nằm trong %d ngày của phương án, và from_day không sau to_day."}},
		{field: "place_ids", valueType: "place",
			messages: map[string]string{
				"UNKNOWN_PLACE":       "Không có địa điểm nào mang id '%s'. Chỉ dùng id mà search_places trả về.",
				"UNUSABLE_PLACE":      "Địa điểm '%s' đã ngừng hoạt động hoặc đang chờ xác minh nên không dùng được.",
				"OUTSIDE_DESTINATION": "Địa điểm '%s' không thuộc điểm đến của chuyến đi.",
				"ALREADY_PLANNED":     "Địa điểm '%s' đã có trong một ngày được giữ nguyên của phương án.",
				"NOT_WITH_SKIP":       "Khi bỏ một điểm đến thì không chọn trước địa điểm.",
				"NOT_SHOWN":           "Người gửi chưa xem danh sách này; hãy kiểm tra lại với check: true trong một yêu cầu mới."}},
		{field: "rest", valueType: "confirm",
			messages: map[string]string{"NOT_SHOWN": "Người gửi chưa xác nhận lập lại phần còn lại của chuyến; hãy kiểm tra lại với check: true trong một yêu cầu mới."}},
		{field: "skip_destination", valueType: "text",
			messages: map[string]string{"NOT_SHOWN": "Người gửi chưa xác nhận bỏ điểm đến này; hãy kiểm tra lại với check: true trong một yêu cầu mới."}},
		{field: freeDaysField, valueType: "choice", options: service.FreeDayChoices(),
			messages: map[string]string{"REQUIRED": "Người gửi chưa chọn làm gì với những ngày trống.", "NOT_ALLOWED": "Không có lựa chọn '%s' cho những ngày trống."}},
		{field: "outline", valueType: "confirm",
			messages: map[string]string{"NOT_CONFIRMED": "Chuyến đi chưa có khung đã xác nhận; hãy gọi draft_trip trước.",
				"NOT_SHOWN": "Người gửi chưa xem phương án theo khung này; hãy kiểm tra lại với check: true trong một yêu cầu mới."}},
		{field: maxStopsField, valueType: "integer", min: 1,
			messages: map[string]string{"OUT_OF_RANGE": "Số điểm mỗi ngày phải từ 1.", "ONLY_WITH_REST": onlyWithRest}},
		{field: dayStartField, valueType: "time",
			messages: map[string]string{"OUT_OF_RANGE": "Giờ bắt đầu mỗi ngày phải có dạng HH:MM và nằm từ %s đến trước %s.", "ONLY_WITH_REST": onlyWithRest}},
		{field: paceField, valueType: "choice", options: paces,
			messages: map[string]string{"NOT_ALLOWED": "Không có nhịp đi '%s'. Hãy chọn relaxed (nhẹ nhàng), normal (vừa phải) hoặc fast (nhanh).", "ONLY_WITH_REST": onlyWithRest}},
	}
}

const onlyWithRest = "Giới hạn này chỉ dùng khi lập lại phần còn lại của chuyến đang đi (rest: true)."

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
	faq                service.FAQService
	plans              PlanUsecase
	parameters         service.PlanParameterService
	trips              service.TripService
	members            service.MemberService
	places             service.PlaceService
	requests           service.SystemRequestService
	users              service.UserService
	fields             []agentFieldDefinition
	defaultDestination string
	runs               TripRunUsecase
	replan             ReplanConfig
	outlines           OutlineUsecase
	maxDays            int
}

func NewAgentToolUsecase(
	faq service.FAQService,
	plans PlanUsecase,
	parameters service.PlanParameterService,
	trips service.TripService,
	members service.MemberService,
	places service.PlaceService,
	requests service.SystemRequestService,
	users service.UserService,
	maxDays, maxPlanCount int,
	defaultDestination string,
	runs TripRunUsecase,
	replan ReplanConfig,
	outlines OutlineUsecase,
) AgentToolUsecase {
	return &agentToolUsecase{faq: faq, plans: plans, parameters: parameters, trips: trips, members: members, places: places,
		requests: requests, users: users, fields: suggestFieldTable(maxDays, maxPlanCount), defaultDestination: defaultDestination,
		runs: runs, replan: replan, outlines: outlines, maxDays: maxDays}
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
	user, err := u.users.ByID(ctx, in.Run.UserID)
	if err != nil {
		return nil, err
	}
	runRequest, err := u.requests.GetRun(ctx, in.Run.RequestID)
	if err != nil {
		return nil, err
	}
	answered := runRequest.RunContext.PlanParametersAnswered
	scope, invalid, err := u.suggestScope(ctx, &trip, in, runRequest.RunContext)
	if err != nil {
		return nil, err
	}
	if len(invalid) > 0 {
		return &AgentSuggestOutput{Status: "invalid", Errors: invalid, Known: map[string]any{}}, nil
	}
	sender := service.PlanParameterInput{
		Days: in.Days, PlanCount: in.PlanCount, BudgetVND: in.BudgetVND,
		MaxLegMinutes: in.MaxLegMinutes, StartDate: strings.TrimSpace(in.StartDate),
		TravelModes: in.TravelModes, OwnVehicle: in.OwnVehicle, OwnVehicleDays: in.OwnVehicleDays,
		Inferred: in.Inferred, ExternalFactors: in.ExternalFactors, OnlyDestinationID: scope.onlyID,
	}
	if scope.base != nil {
		// A part keeps the days and dates of its phương án, whatever the model or the declarations say.
		days := scope.base.DayCount()
		sender.Days, sender.StartDate = &days, scope.base.StartDate.Format(time.DateOnly)
	}
	parameters, err := u.parameters.Build(ctx, trip, sender)
	if err != nil {
		if issues, ok := agentConditionErrors(err); ok {
			return &AgentSuggestOutput{Status: "invalid", Errors: issues, Known: map[string]any{}}, nil
		}
		return nil, err
	}
	stored, err := u.requests.LatestConfirmedPlan(ctx, trip.ConversationID, in.Run.UserID, confirmedFingerprint(trip, scope, parameters.NotesFingerprint))
	if err != nil {
		return nil, err
	}
	if len(stored) > 0 {
		var confirmed AgentReadyInput
		if json.Unmarshal(stored, &confirmed) == nil {
			if scope.rest != nil {
				// The lịch trình in force says how the nhóm travels and what it must see, whoever asked for another plan since.
				confirmed = AgentReadyInput{PlanCount: *in.PlanCount, BudgetVND: confirmed.BudgetVND, Inferred: confirmed.Inferred, ExternalFactors: confirmed.ExternalFactors}
			}
			sender = reuseConfirmedInput(sender, confirmed)
			parameters, err = u.parameters.Build(ctx, trip, sender)
			if err != nil {
				if issues, ok := agentConditionErrors(err); ok {
					return &AgentSuggestOutput{Status: "invalid", Errors: issues, Known: map[string]any{}}, nil
				}
				return nil, err
			}
		}
	}
	known := knownParameters(parameters)
	invalid = []AgentFieldError{}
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
		// The khung has its own limits, checked before it was confirmed.
		if value < 1 || (value > u.fields[0].max.(int) && !scope.framed()) {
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
			invalid = append(invalid, fieldError(u.fields[2], "INVALID_FORMAT", sender.StartDate))
			delete(known, "start_date")
		} else if !trip.StartDate.IsZero() && parsed.Before(calendarDate(trip.StartDate)) {
			invalid = append(invalid, fieldError(u.fields[2], "BEFORE_TRIP", sender.StartDate,
				calendarDate(trip.StartDate).Format(time.DateOnly)))
		} else if days > 0 && !trip.EndDate.IsZero() &&
			parsed.AddDate(0, 0, days-1).After(calendarDate(trip.EndDate)) {
			invalid = append(invalid, fieldError(u.fields[2], "AFTER_TRIP", sender.StartDate,
				calendarDate(trip.EndDate).Format(time.DateOnly)))
		}
	}
	invalid = append(invalid, u.travelErrors(sender, days)...)
	if len(invalid) > 0 {
		return &AgentSuggestOutput{Status: "invalid", Errors: invalid, Known: known}, nil
	}
	if len(parameters.MissingFields) > 0 {
		form, formErr := u.planReviewForm(ctx, trip, in.Run.UserID, sender, parameters, scope)
		if formErr != nil {
			return nil, formErr
		}
		sender.MustVisit = in.MustVisit
		sender.Avoid = in.Avoid
		missing := make([]AgentMissingField, 0, len(parameters.MissingFields))
		for _, field := range parameters.MissingFields {
			missing = append(missing, missingField(u.field(field)))
		}
		prepared := scope.fill(readyParameters(parameters))
		if sender.MustVisit != nil {
			prepared.MustVisit = append([]string{}, sender.MustVisit...)
		}
		if sender.Avoid != nil {
			prepared.Avoid = append([]string{}, sender.Avoid...)
		}
		return &AgentSuggestOutput{Status: service.PlanParameterStatusNeedsInput, Form: form,
			Parameters: &parameters, Missing: missing, Known: known, Input: prepared}, nil
	}

	if sender.MustVisit == nil {
		sender.MustVisit = in.MustVisit
	}
	if sender.Avoid == nil {
		sender.Avoid = in.Avoid
	}
	mustVisitSet := sender.MustVisit != nil
	avoidSet := sender.Avoid != nil
	sender.MustVisit, invalid, err = u.resolvePlaces(ctx, trip, "must_visit", sender.MustVisit)
	if err != nil {
		return nil, err
	}
	var avoidErrors []AgentFieldError
	sender.Avoid, avoidErrors, err = u.resolvePlaces(ctx, trip, "avoid", sender.Avoid)
	if err != nil {
		return nil, err
	}
	invalid = append(invalid, avoidErrors...)
	if len(invalid) > 0 {
		return &AgentSuggestOutput{Status: "invalid", Errors: invalid, Known: known}, nil
	}
	if scope.rest != nil {
		// Who asks to leave a place out means it, also when the lịch trình was planned around it.
		sender.MustVisit = slices.DeleteFunc(sender.MustVisit, func(id string) bool { return slices.Contains(sender.Avoid, id) })
	}
	if answered && len(sender.MustVisit) > 0 && !scope.framed() {
		destinationIssues, err := u.requiredPlacesInDestination(ctx, trip, sender.MustVisit)
		if err != nil {
			return nil, err
		}
		if len(destinationIssues) > 0 {
			return &AgentSuggestOutput{Status: "invalid", Errors: destinationIssues, Known: known}, nil
		}
	}
	if !mustVisitSet {
		sender.MustVisit = nil
	}
	if !avoidSet {
		sender.Avoid = nil
	}
	parameters, err = u.parameters.Build(ctx, trip, sender)
	if err != nil {
		if issues, ok := agentConditionErrors(err); ok {
			return &AgentSuggestOutput{Status: "invalid", Errors: issues, Known: known}, nil
		}
		return nil, err
	}
	prepared := scope.fill(readyParameters(parameters))
	known = knownParameters(parameters)
	if parameters.Status == service.PlanParameterStatusConflict {
		form, formErr := u.planReviewForm(ctx, trip, in.Run.UserID, sender, parameters, scope)
		if formErr != nil {
			return nil, formErr
		}
		return &AgentSuggestOutput{Status: service.PlanParameterStatusConflict, Form: form,
			Parameters: &parameters, Input: prepared, Known: known}, nil
	}
	if parameters.Inferred == nil && hasParameterNotes(parameters.Members) {
		return &AgentSuggestOutput{Status: service.PlanParameterStatusNeedsReview,
			Parameters: &parameters, Input: prepared, Known: known}, nil
	}
	// Only a run answering Gin's plan_parameters form is confirmed; that run never gets the
	// form again, or the Harness would pause it on the same form forever.
	confirmed := answered && !in.Check
	reviewRequired := !answered && (user.ConfirmPlanParameters || in.Inferred != nil || len(scope.placeIDs) > 0 || scope.rest != nil)
	if in.Check || reviewRequired {
		status := service.PlanParameterStatusReady
		var form *model.AskUserCall
		if reviewRequired {
			status = service.PlanParameterStatusNeedsReview
			form, err = u.planReviewForm(ctx, trip, in.Run.UserID, sender, parameters, scope)
			if err != nil {
				return nil, err
			}
		}
		out := &AgentSuggestOutput{Status: status, Form: form, Parameters: &parameters, Input: prepared, Known: known}
		if !in.Check {
			out.Detail = unconfirmedSolveDetail
		}
		return out, nil
	}
	if confirmed {
		if err := u.requests.SaveConfirmedPlan(ctx, in.Run.RequestID, prepared, confirmedFingerprint(trip, scope, parameters.NotesFingerprint)); err != nil {
			return nil, err
		}
	}

	if scope.rest != nil && scope.rest.SkipNeedsNoPlanning() {
		return u.proposeRest(ctx, in.Run, scope, scope.rest.Plan)
	}
	out, err := u.plans.Suggest(ctx, &SuggestPlanInput{
		UserID: in.Run.UserID, TripID: in.Run.TripID, RequestID: in.Run.RequestID,
		Days: prepared.Days, PlanCount: &prepared.PlanCount, BudgetVND: prepared.BudgetVND, MaxLegMinutes: prepared.MaxLegMinutes,
		StartDate: prepared.StartDate, MustVisit: prepared.MustVisit, Avoid: prepared.Avoid,
		TravelModes: prepared.TravelModes, OwnVehicle: prepared.OwnVehicle, OwnVehicleDays: prepared.OwnVehicleDays,
		Inferred: prepared.Inferred, ExternalFactors: prepared.ExternalFactors,
		DestinationID: trip.DestinationID, PlaceIDs: scope.placeIDs, Part: scope.part(), Limits: scope.limits, OutlineVersion: scope.outline,
	})
	if err != nil {
		if outcome, ok := agentPlanOutcome(err); ok {
			return outcome, nil
		}
		return nil, err
	}
	if scope.rest != nil {
		return u.proposeRest(ctx, in.Run, scope, out.Plan)
	}
	return &AgentSuggestOutput{Status: "ok", Plan: out.Plan, Plans: out.Plans,
		Requested: out.Requested, Found: out.Found, DiversitySatisfied: out.DiversitySatisfied}, nil
}

func (u *agentToolUsecase) proposeRest(ctx context.Context, run model.RunPrincipal, scope suggestScope, solved model.Plan) (*AgentSuggestOutput, error) {
	sent, err := u.runs.ProposeRest(ctx, &ProposeRestInput{UserID: run.UserID, TripID: run.TripID, Part: *scope.rest, Limits: scope.limits, Solved: solved})
	if err != nil {
		return nil, err
	}
	return &AgentSuggestOutput{Status: "proposed", Adjustment: &sent.Adjustment}, nil
}

// travelErrors checks the ways of travelling a request names; days is 0 while the length of the trip is unknown.
func (u *agentToolUsecase) travelErrors(sender service.PlanParameterInput, days int) []AgentFieldError {
	invalid := []AgentFieldError{}
	refuse := func(name, rule string, got any) {
		definition := u.field(name)
		issue := AgentFieldError{Field: name, Rule: rule, Message: definition.messages[rule], Got: got, Suggestions: definition.options}
		if text, ok := got.(string); ok {
			issue.Message = fmt.Sprintf(issue.Message, text)
		}
		invalid = append(invalid, issue)
	}
	for _, mode := range sender.TravelModes {
		if !slices.Contains(u.field("travel_modes").options, mode) {
			refuse("travel_modes", "NOT_ALLOWED", mode)
		}
	}
	if sender.OwnVehicle != "" && !slices.Contains(u.field("own_vehicle").options, sender.OwnVehicle) {
		refuse("own_vehicle", "NOT_ALLOWED", sender.OwnVehicle)
	}
	for _, day := range sender.OwnVehicleDays {
		if day < 1 || (days > 0 && day > days) || sender.OwnVehicle == "" {
			refuse("own_vehicle_days", "OUT_OF_RANGE", day)
		}
	}
	return invalid
}

// unconfirmedSolveDetail tells the model the sender has the form, so it waits instead of retrying.
const unconfirmedSolveDetail = "Chưa lập phương án: Gin đã gửi form này cho người gửi để xác nhận. " +
	"Chờ họ trả lời; không hỏi lại form bằng ask_user."

func reuseConfirmedInput(sender service.PlanParameterInput, confirmed AgentReadyInput) service.PlanParameterInput {
	if sender.Days == nil {
		sender.Days = &confirmed.Days
	}
	if sender.PlanCount == nil {
		sender.PlanCount = &confirmed.PlanCount
	}
	if sender.BudgetVND == nil {
		sender.BudgetVND = &confirmed.BudgetVND
	}
	if sender.MaxLegMinutes == nil && confirmed.MaxLegMinutes != nil {
		minutes := *confirmed.MaxLegMinutes
		sender.MaxLegMinutes = &minutes
	}
	if sender.StartDate == "" {
		sender.StartDate = confirmed.StartDate
	}
	if sender.MustVisit == nil && confirmed.MustVisit != nil {
		sender.MustVisit = append([]string{}, confirmed.MustVisit...)
	}
	if sender.Avoid == nil && confirmed.Avoid != nil {
		sender.Avoid = append([]string{}, confirmed.Avoid...)
	}
	if sender.TravelModes == nil {
		sender.TravelModes = confirmed.TravelModes
	}
	if sender.OwnVehicle == "" {
		sender.OwnVehicle, sender.OwnVehicleDays = confirmed.OwnVehicle, confirmed.OwnVehicleDays
	}
	if sender.Inferred == nil && confirmed.Inferred != nil {
		sender.ConfirmedInferred = confirmed.Inferred
	}
	if sender.ExternalFactors == nil && confirmed.ExternalFactors != nil {
		sender.ExternalFactors = confirmed.ExternalFactors
	}
	return sender
}

func hasParameterNotes(members []service.PlanParameterMember) bool {
	for _, member := range members {
		if len(member.Notes) > 0 {
			return true
		}
	}
	return false
}

// planReviewForm shows the sender the parameters, and of the other members only what those shared.
func (u *agentToolUsecase) planReviewForm(ctx context.Context, trip model.Trip, viewerID string, sender service.PlanParameterInput,
	parameters service.PlanParameters, scope suggestScope) (*model.AskUserCall, error) {
	sender.ViewerID = viewerID
	visible, err := u.parameters.Build(ctx, trip, sender)
	if err != nil {
		return nil, err
	}
	// The trợ lý may shorten a quote, so while some note is unshared only words found in a visible one are shown.
	unshared := noteCount(visible.Members) < noteCount(parameters.Members)
	hidden := func(quote string) bool { return unshared && !quotes(visible.Members, "", quote) }
	conflicts := slices.Clone(parameters.Conflicts)
	for i, conflict := range conflicts {
		if conflict.PlaceID != "" && !containsPlace(visible.RequiredPlaces, conflict.PlaceID) {
			conflicts[i].Text = "Một địa điểm bắt buộc chưa được chia sẻ bị loại do tình trạng của thành viên."
		}
	}
	warnings := slices.Clone(parameters.Warnings)
	for i, warning := range warnings {
		if warning.PlaceID != "" && !slices.Contains(visible.Warnings, warning) {
			warnings[i].Text = "Một địa điểm chưa được chia sẻ nằm ở nơi khác nên không được đưa vào lần gợi ý này."
		}
	}
	choices, err := u.places.Choices(ctx)
	if err != nil {
		return nil, err
	}
	placeOptions := make([]model.AskUserOption, 0, len(choices))
	for _, choice := range choices {
		placeOptions = append(placeOptions, model.AskUserOption{Value: choice.ID, Label: choice.Name})
	}
	form := &model.AskUserCall{Kind: "plan_parameters", Reason: "Kiểm tra và chỉnh sửa tham số trước khi hệ thống lập phương án.",
		Questions: []model.AskUserQuestion{}, Places: []model.AskUserPlace{},
		Warnings: reviewNotices(warnings, hidden), Unapplied: reviewNotices(parameters.Unapplied, hidden),
		Conflicts: reviewNotices(conflicts, hidden)}
	for _, definition := range []struct {
		id, prompt, valueType string
		required, readOnly    bool
	}{
		{id: "days", prompt: "Số ngày", valueType: "integer", required: true},
		{id: "plan_count", prompt: "Số phương án muốn nhận", valueType: "integer", required: true},
		{id: "budget_vnd", prompt: "Ngân sách (VND)", valueType: "vnd", required: true},
		{id: "start_date", prompt: "Ngày bắt đầu", valueType: "date", required: true},
		{id: "end_date", prompt: "Ngày kết thúc", valueType: "date", readOnly: true},
		{id: "max_leg_minutes", prompt: "Thời gian di chuyển dài nhất mỗi chặng (phút)", valueType: "number"},
		{id: "must_visit", prompt: "Địa điểm bắt buộc", valueType: "multi_choice"},
		{id: "avoid", prompt: "Địa điểm cần tránh", valueType: "multi_choice"},
		{id: "travel_modes", prompt: "Cách di chuyển được dùng", valueType: "multi_choice"},
		{id: "own_vehicle", prompt: "Xe riêng của nhóm (đi cả ngày)", valueType: "choice"},
	} {
		field := parameters.Fields[definition.id]
		question := model.AskUserQuestion{ID: definition.id, Prompt: definition.prompt, Type: definition.valueType,
			Required: definition.required, ReadOnly: definition.readOnly, Value: field.Value,
			Source: scope.source(definition.id, field.Source)}
		question.SourceLabel = planParameterSourceLabel(question.Source)
		if definition.valueType == "multi_choice" {
			question.Options = placeOptions
		}
		if modes := u.field(definition.id).options; len(modes) > 0 {
			question.Options = make([]model.AskUserOption, 0, len(modes))
			for _, mode := range modes {
				question.Options = append(question.Options, model.AskUserOption{Value: mode, Label: model.TravelName(mode)})
			}
		}
		if definition.id == "days" || definition.id == "plan_count" || definition.id == "budget_vnd" {
			fieldDefinition := u.field(definition.id)
			question.Min, question.Max = reviewBound(fieldDefinition.min), reviewBound(fieldDefinition.max)
		}
		form.Questions = append(form.Questions, question)
	}
	scope.ask(form, choices)
	for memberIndex, member := range visible.Members {
		for _, definition := range []struct{ id, label string }{
			{id: "place_types", label: "Loại địa điểm"}, {id: "activities", label: "Hoạt động"},
			{id: "avoid", label: "Điều cần tránh"}, {id: "travel_pace", label: "Nhịp di chuyển"},
		} {
			field, present := member.Fields[definition.id]
			if !present {
				continue
			}
			form.Questions = append(form.Questions, model.AskUserQuestion{
				ID:     fmt.Sprintf("members.%d.fields.%s", memberIndex, definition.id),
				Prompt: member.Name + " — " + definition.label, Type: "text", ReadOnly: true,
				Value: memberParameterValue(definition.id, field.Value), Source: field.Source,
				SourceLabel: planParameterSourceLabel(field.Source),
			})
		}
		for noteIndex, note := range member.Notes {
			form.Questions = append(form.Questions, model.AskUserQuestion{
				ID:     fmt.Sprintf("members.%d.notes.%d", memberIndex, noteIndex),
				Prompt: member.Name + " — Ghi chú", Type: "text", ReadOnly: true, Value: note.Value,
				Source: note.Source, SourceLabel: planParameterSourceLabel(note.Source),
			})
		}
	}
	places := map[string]int{}
	for _, place := range append(append([]service.PlanParameterPlace{}, visible.RequiredPlaces...), visible.PreferredPlaces...) {
		view := model.AskUserPlace{PlaceID: place.PlaceID, Name: place.Name, Source: scope.source(place.PlaceID, place.Source)}
		view.SourceLabel = planParameterSourceLabel(view.Source)
		if index, ok := places[place.PlaceID]; ok {
			form.Places[index].Required = form.Places[index].Required || containsPlace(visible.RequiredPlaces, place.PlaceID)
			form.Places[index].Preferred = form.Places[index].Preferred || containsPlace(visible.PreferredPlaces, place.PlaceID)
			continue
		}
		view.Required = containsPlace(visible.RequiredPlaces, place.PlaceID)
		view.Preferred = containsPlace(visible.PreferredPlaces, place.PlaceID)
		places[place.PlaceID] = len(form.Places)
		form.Places = append(form.Places, view)
	}
	if parameters.Inferred != nil {
		for memberIndex, member := range parameters.Inferred.Members {
			for conditionIndex, condition := range member.Conditions {
				for effectIndex, effect := range condition.Effects {
					text, memberName := conditionEffectText(parameters.Conditions, member.Member, condition.Quote, effect.Kind)
					prompt := fmt.Sprintf("%s — %s", memberName, text)
					if member.Member == viewerID || quotes(visible.Members, member.Member, condition.Quote) {
						prompt += fmt.Sprintf(" Tình trạng: “%s”.", condition.Quote)
					}
					question := model.AskUserQuestion{ID: fmt.Sprintf("inferred.members.%d.conditions.%d.effects.%d.level", memberIndex, conditionIndex, effectIndex),
						Prompt: prompt, Type: "text", ReadOnly: true, Value: text,
						Source: service.PlanParameterSourceInferred, SourceLabel: planParameterSourceLabel(service.PlanParameterSourceInferred)}
					if effect.Level != "" {
						question.Type, question.ReadOnly, question.Value = "choice", false, effect.Level
						question.Options = []model.AskUserOption{{Value: "nhẹ", Label: "Nhẹ"}, {Value: "vừa", Label: "Vừa"}, {Value: "nặng", Label: "Nặng"}}
					}
					form.Questions = append(form.Questions, question)
				}
			}
		}
	}
	return form, nil
}

func memberParameterValue(field string, value any) any {
	if pace, ok := value.(string); ok && field == "travel_pace" && model.PaceName(pace) != "" {
		return model.PaceName(pace)
	}
	return value
}

func reviewBound(value any) *float64 {
	switch number := value.(type) {
	case int:
		bound := float64(number)
		return &bound
	case int64:
		bound := float64(number)
		return &bound
	case float64:
		return &number
	default:
		return nil
	}
}

func containsPlace(places []service.PlanParameterPlace, placeID string) bool {
	for _, place := range places {
		if place.PlaceID == placeID {
			return true
		}
	}
	return false
}

func conditionEffectText(conditions []service.PlanCondition, memberID, quote, kind string) (string, string) {
	for _, condition := range conditions {
		if condition.MemberID != memberID || condition.Quote != quote {
			continue
		}
		for _, effect := range condition.Effects {
			if effect.Kind == kind {
				return effect.Text, condition.MemberName
			}
		}
		return condition.Label, condition.MemberName
	}
	return "Điều chỉnh lịch trình theo tình trạng đã ghi nhận.", memberID
}

func planParameterSourceLabel(source string) string {
	switch source {
	case service.PlanParameterSourceUser:
		return "Tôi vừa nói"
	case service.PlanParameterSourceTrip:
		return "Chuyến đi"
	case service.PlanParameterSourceMemberRequirement:
		return "Yêu cầu của chuyến đi"
	case service.PlanParameterSourcePreference:
		return "Sở thích"
	case service.PlanParameterSourceInferred:
		return "Suy ra từ ghi chú"
	case service.PlanParameterSourceAssistant:
		return "Trợ lý gợi ý"
	case service.PlanParameterSourceSchedule:
		return "Lịch trình đang dùng"
	default:
		return "Mặc định"
	}
}

// quotes tells whether the words come from a note of this member, or of anybody when memberID is empty.
func quotes(members []service.PlanParameterMember, memberID, words string) bool {
	for _, member := range members {
		for _, note := range member.Notes {
			if (memberID == "" || member.UserID == memberID) && strings.Contains(strings.ToLower(note.Value), strings.ToLower(words)) {
				return true
			}
		}
	}
	return false
}

func noteCount(members []service.PlanParameterMember) (count int) {
	for _, member := range members {
		count += len(member.Notes)
	}
	return count
}

func reviewNotices(messages []service.PlanParameterMessage, hidden func(quote string) bool) []model.AskUserNotice {
	notices := make([]model.AskUserNotice, 0, len(messages))
	for _, message := range messages {
		if message.Quote != "" && hidden(message.Quote) && strings.Contains(message.Text, message.Quote) {
			message.Text = "Có ghi chú chưa được chia sẻ mà hệ thống chưa áp dụng được."
		}
		if message.Quote != "" && hidden(message.Quote) {
			message.Quote = ""
		}
		notices = append(notices, model.AskUserNotice{Text: message.Text, Quote: message.Quote})
	}
	return notices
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
	for _, field := range []string{"days", "budget_vnd", "start_date", "max_leg_minutes", "own_vehicle", "own_vehicle_days"} {
		if value := parameters.Fields[field].Value; value != nil {
			known[field] = value
		}
	}
	return known
}

func readyParameters(parameters service.PlanParameters) *AgentReadyInput {
	prepared := &AgentReadyInput{
		PlanCount: parameters.Fields["plan_count"].Value.(int),
		MustVisit: append([]string{}, parameters.Fields["must_visit"].Value.([]string)...),
		Avoid:     append([]string{}, parameters.Fields["avoid"].Value.([]string)...),
		Inferred:  parameters.Inferred, ExternalFactors: parameters.ExternalFactors,
	}
	if value, ok := parameters.Fields["days"].Value.(int); ok {
		prepared.Days = value
	}
	if value, ok := parameters.Fields["budget_vnd"].Value.(int64); ok {
		prepared.BudgetVND = value
	}
	if value, ok := parameters.Fields["start_date"].Value.(string); ok {
		prepared.StartDate = value
	}
	if value := parameters.Fields["max_leg_minutes"].Value; value != nil {
		minutes := value.(float64)
		prepared.MaxLegMinutes = &minutes
	}
	// The configured ways are not repeated: a later request without any gets those of its own time.
	if field := parameters.Fields["travel_modes"]; field.Source == service.PlanParameterSourceUser {
		prepared.TravelModes = field.Value.([]string)
	}
	if value, ok := parameters.Fields["own_vehicle"].Value.(string); ok {
		prepared.OwnVehicle = value
	}
	if value, ok := parameters.Fields["own_vehicle_days"].Value.([]int); ok {
		prepared.OwnVehicleDays = value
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

func (u *agentToolUsecase) resolvePlaces(ctx context.Context, trip model.Trip, field string, names []string) ([]string, []AgentFieldError, error) {
	if len(names) == 0 {
		return []string{}, nil, nil
	}
	choices, err := u.places.AllChoices(ctx)
	if err != nil {
		return nil, nil, err
	}
	usable := make([]service.PlaceChoice, 0, len(choices))
	for _, choice := range choices {
		if placeUsable(choice) {
			usable = append(usable, choice)
		}
	}
	effectiveDestination := u.effectiveDestinationID(trip, choices)
	def := u.fields[3]
	if field == "avoid" {
		def = u.fields[4]
	}
	ids := make([]string, 0, len(names))
	issues := []AgentFieldError{}
	for _, rawName := range names {
		matches := matchingPlaces(rawName, choices)
		if len(matches) == 0 {
			if name, hint := splitPlaceHint(rawName); hint != "" {
				for _, choice := range matchingPlaces(name, choices) {
					if destinationMatchesHint(choice.DestinationName, hint) {
						matches = append(matches, choice)
					}
				}
			}
		}
		if len(matches) == 0 {
			issue := fieldError(def, "UNKNOWN_PLACE", rawName, rawName)
			issue.Suggestions = placeSuggestions(rawName, usable)
			issues = append(issues, issue)
			continue
		}
		_, hint := splitPlaceHint(rawName)
		if hint == "" && len(matches) > 1 && effectiveDestination != "" {
			inside := make([]service.PlaceChoice, 0, len(matches))
			for _, match := range matches {
				if match.DestinationID == effectiveDestination {
					inside = append(inside, match)
				}
			}
			if len(inside) > 0 {
				matches = inside
			}
		}
		usableMatches := make([]service.PlaceChoice, 0, len(matches))
		for _, match := range matches {
			if placeUsable(match) {
				usableMatches = append(usableMatches, match)
			}
		}
		if len(usableMatches) > 0 {
			matches = usableMatches
		}
		if len(matches) > 1 {
			sortPlaceChoices(matches)
			sameDestination := true
			for _, match := range matches[1:] {
				if match.DestinationID != matches[0].DestinationID {
					sameDestination = false
					break
				}
			}
			if sameDestination {
				matches = matches[:1]
			} else {
				labels := make([]string, 0, len(matches))
				for _, match := range matches {
					label := match.Name
					if match.DestinationName != "" {
						label += " (" + match.DestinationName + ")"
					}
					labels = append(labels, label)
				}
				issues = append(issues, fieldError(def, "AMBIGUOUS_PLACE", rawName, strings.Join(labels, ", ")))
				continue
			}
		}
		ids = append(ids, matches[0].ID)
	}
	return ids, issues, nil
}

func placeUsable(choice service.PlaceChoice) bool {
	return choice.OperatingStatus == model.PlaceOperatingActive && !choice.HeldBack
}

func splitPlaceHint(raw string) (string, string) {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasSuffix(trimmed, ")") {
		return raw, ""
	}
	open := strings.LastIndex(trimmed, " (")
	if open <= 0 {
		return raw, ""
	}
	name := strings.TrimSpace(trimmed[:open])
	hint := strings.TrimSpace(trimmed[open+2 : len(trimmed)-1])
	if name == "" || hint == "" {
		return raw, ""
	}
	return name, hint
}

func destinationMatchesHint(destinationName, hint string) bool {
	destination := service.FoldName(destinationName)
	want := service.FoldName(hint)
	return destination != "" && want != "" && strings.Contains(destination, want)
}

func sortPlaceChoices(choices []service.PlaceChoice) {
	sort.SliceStable(choices, func(i, j int) bool {
		if choices[i].DestinationName != choices[j].DestinationName {
			return choices[i].DestinationName < choices[j].DestinationName
		}
		if choices[i].Name != choices[j].Name {
			return choices[i].Name < choices[j].Name
		}
		return choices[i].ID < choices[j].ID
	})
}

func confirmedFingerprint(trip model.Trip, scope suggestScope, notesFingerprint string) string {
	if scope.outline > 0 {
		// The days and money of a khung are no answer for another suggestion.
		return "outline:" + notesFingerprint
	}
	return trip.DestinationID + ":" + notesFingerprint
}

func (u *agentToolUsecase) requiredPlacesInDestination(ctx context.Context, trip model.Trip, ids []string) ([]AgentFieldError, error) {
	choices, err := u.places.AllChoices(ctx)
	if err != nil {
		return nil, err
	}
	destinationID := u.effectiveDestinationID(trip, choices)
	if destinationID == "" {
		return nil, nil
	}
	destinationName := ""
	byID := make(map[string]service.PlaceChoice, len(choices))
	for _, choice := range choices {
		byID[choice.ID] = choice
		if choice.DestinationID == destinationID && destinationName == "" {
			destinationName = choice.DestinationName
		}
	}
	issues := []AgentFieldError{}
	for _, id := range ids {
		choice, ok := byID[id]
		if !ok || choice.DestinationID == "" || choice.DestinationID == destinationID {
			continue
		}
		issues = append(issues, fieldError(u.fields[3], "OUTSIDE_DESTINATION", choice.Name, choice.Name, destinationName))
	}
	return issues, nil
}

func (u *agentToolUsecase) effectiveDestinationID(trip model.Trip, choices []service.PlaceChoice) string {
	if trip.DestinationID != "" {
		return trip.DestinationID
	}
	if u.defaultDestination == "" {
		return ""
	}
	for _, choice := range choices {
		if choice.DestinationName == u.defaultDestination {
			return choice.DestinationID
		}
	}
	return ""
}

func matchingPlaces(raw string, choices []service.PlaceChoice) []service.PlaceChoice {
	normalized := service.FoldName(raw)
	matches := []service.PlaceChoice{}
	for _, choice := range choices {
		if raw == choice.ID || (normalized != "" && normalized == service.FoldName(choice.Name)) {
			matches = append(matches, choice)
		}
	}
	return matches
}

const maxPlaceSuggestions = 3

func placeSuggestions(raw string, choices []service.PlaceChoice) []string {
	type candidate struct {
		name     string
		distance int
	}
	candidates := make([]candidate, 0, len(choices))
	for _, choice := range choices {
		candidates = append(candidates, candidate{name: choice.Name, distance: editDistance(service.FoldName(raw), service.FoldName(choice.Name))})
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].distance < candidates[j].distance })
	limit := min(maxPlaceSuggestions, len(candidates))
	suggestions := make([]string, 0, limit)
	for _, choice := range candidates[:limit] {
		suggestions = append(suggestions, choice.name)
	}
	return suggestions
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
	var notFound *model.SolverNotFoundInTime
	if errors.As(err, &notFound) {
		return &AgentSuggestOutput{Status: "not_found", Reason: model.ErrNotFoundInTime.Code,
			Detail: notFound.Detail, Relax: notFound.Relax}, true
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
