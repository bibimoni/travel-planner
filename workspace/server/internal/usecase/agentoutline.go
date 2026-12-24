package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// outlineFormKind is the review form of a khung; its answer confirms the khung.
const outlineFormKind = "trip_outline"

type (
	// AgentDraftInput is the khung as the assistant understood the sender.
	AgentDraftInput struct {
		Run       model.RunPrincipal
		StartDate string
		BudgetVND int64
		Stays     []AgentDraftStay
		Transfers []AgentDraftTransfer
	}

	// AgentDraftStay names its điểm đến as the sender did.
	AgentDraftStay struct {
		Destination string
		Days        int
		RestDays    []int
	}

	// AgentDraftTransfer has times and a price only when the sender told them.
	AgentDraftTransfer struct {
		Mode, Code         string
		DepartAt, ArriveAt string
		PriceVND           *int64
	}

	AgentDraftOutput struct {
		Status  string
		Form    *model.AskUserCall
		Errors  []AgentFieldError
		Outline *model.TripOutline
		Detail  string
	}
)

const (
	draftConfirmedDetail = "Khung đã được người gửi xác nhận. Gọi suggest_itinerary với outline: true, check: true để lập lịch trình theo khung."
	draftReviewDetail    = "Chưa lưu gì: Gin đã gửi form khung chuyến đi cho người gửi. Chờ họ sửa và xác nhận; không hỏi lại bằng ask_user."
)

// DraftTrip shows the sender the khung the assistant drafted. In the run that answers the form it stores and confirms
// what the sender left there; what the model then sends is not looked at.
func (u *agentToolUsecase) DraftTrip(ctx context.Context, in *AgentDraftInput) (*AgentDraftOutput, error) {
	if in.Run.RequestID == "" || in.Run.TripID == "" || in.Run.UserID == "" {
		return nil, model.ErrAgentRunTokenInvalid
	}
	trip, err := u.agentTrip(ctx, in.Run)
	if err != nil {
		return nil, err
	}
	run, err := u.requests.GetRun(ctx, in.Run.RequestID)
	if err != nil {
		return nil, err
	}
	stored, err := u.outlines.Get(ctx, &OutlineInput{UserID: in.Run.UserID, TripID: in.Run.TripID})
	if err != nil && !errors.Is(err, model.ErrOutlineNotFound) {
		return nil, err
	}
	save := &SaveOutlineInput{UserID: in.Run.UserID, TripID: in.Run.TripID, Confirm: true}
	if answered := run.RunContext.Outline; answered != nil {
		save.Outline = *answered
		if stored != nil && stored.Outline.Status == model.OutlineConfirmed && stored.Outline.UpdatedBy == in.Run.UserID && stored.Outline.Version == answered.Version+1 {
			// The model asked twice in the same run.
			return &AgentDraftOutput{Status: "confirmed", Outline: &stored.Outline, Detail: draftConfirmedDetail}, nil
		}
	} else {
		outline, issues, err := u.draftedOutline(ctx, trip, in)
		if err != nil || len(issues) > 0 {
			return &AgentDraftOutput{Status: "invalid", Errors: issues}, err
		}
		if save.Outline = outline; stored != nil {
			save.Outline.Version = stored.Outline.Version
		}
	}
	checked, err := u.outlines.Check(ctx, save)
	if err != nil {
		return nil, err
	}
	if run.RunContext.Outline == nil || len(checked.Outline.Problems) > 0 {
		form, err := u.outlineForm(ctx, checked.Outline)
		return &AgentDraftOutput{Status: service.PlanParameterStatusNeedsReview, Form: form, Outline: &checked.Outline, Detail: draftReviewDetail}, err
	}
	confirmed, err := u.outlines.Save(ctx, save)
	if err != nil {
		return nil, err
	}
	return &AgentDraftOutput{Status: "confirmed", Outline: &confirmed.Outline, Detail: draftConfirmedDetail}, nil
}

func (u *agentToolUsecase) draftedOutline(ctx context.Context, trip model.Trip, in *AgentDraftInput) (outline model.Outline, issues []AgentFieldError, err error) {
	destinations, err := u.places.Destinations(ctx)
	if err != nil {
		return outline, nil, err
	}
	refuse := func(field, rule, message string, got any) {
		issues = append(issues, AgentFieldError{Field: field, Rule: rule, Message: message, Got: got})
	}
	outline.BudgetVND, outline.StartDate = max(in.BudgetVND, 0), trip.StartDate
	if in.StartDate != "" {
		if outline.StartDate, err = time.Parse(time.DateOnly, in.StartDate); err != nil {
			refuse("start_date", "INVALID_FORMAT", "Ngày bắt đầu phải có định dạng YYYY-MM-DD.", in.StartDate)
		}
	}
	if len(in.Stays) == 0 {
		refuse("stays", "REQUIRED", "Cần ít nhất một điểm đến và số ngày ở đó.", nil)
	}
	for index, stay := range in.Stays {
		destination, issue := u.namedDestination(destinations, model.Trip{}, stay.Destination)
		if issue != nil {
			issue.Field = fmt.Sprintf("stays.%d.destination", index)
			issues = append(issues, *issue)
			continue
		}
		outline.Stays = append(outline.Stays, model.Stay{DestinationID: destination.ID, Days: max(stay.Days, 1), RestDays: stay.RestDays})
	}
	for index, drafted := range in.Transfers {
		if index >= len(in.Stays)-1 {
			break
		}
		field := fmt.Sprintf("transfers.%d.", index)
		if drafted.Mode != "" && model.TransferName(drafted.Mode) == "" {
			refuse(field+"mode", "NOT_ALLOWED", "Cách đi phải là flight, train hoặc coach.", drafted.Mode)
		}
		transfer := model.Transfer{Mode: drafted.Mode, Code: drafted.Code, PriceVND: drafted.PriceVND}
		for _, end := range []struct {
			name, text string
			at         **time.Time
		}{{"depart_at", drafted.DepartAt, &transfer.DepartAt}, {"arrive_at", drafted.ArriveAt, &transfer.ArriveAt}} {
			if end.text == "" {
				continue
			}
			at, err := time.ParseInLocation(transferInputLayout, end.text, tripLocation())
			if err != nil {
				refuse(field+end.name, "INVALID_FORMAT", "Giờ đi và giờ đến phải có dạng YYYY-MM-DDTHH:MM, giờ Việt Nam.", end.text)
				continue
			}
			*end.at = &at
		}
		outline.Transfers = append(outline.Transfers, transfer)
	}
	return outline, issues, nil
}

const transferInputLayout = "2006-01-02T15:04"

// outlineForm lets the sender correct everything the khung holds; what they leave alone stays as drafted.
func (u *agentToolUsecase) outlineForm(ctx context.Context, outline model.TripOutline) (*model.AskUserCall, error) {
	destinations, err := u.places.Destinations(ctx)
	if err != nil {
		return nil, err
	}
	form := &model.AskUserCall{Kind: outlineFormKind, Reason: "Xem và sửa khung chuyến đi: " + outline.Text() + ". Chỉ khung đã xác nhận mới được lập lịch trình.",
		Outline: &outline.Outline}
	for _, problem := range outline.Problems {
		form.Conflicts = append(form.Conflicts, model.AskUserNotice{Text: problem.Text})
	}
	ask := func(question model.AskUserQuestion) {
		question.Source, question.SourceLabel = service.PlanParameterSourceAssistant, planParameterSourceLabel(service.PlanParameterSourceAssistant)
		form.Questions = append(form.Questions, question)
	}
	least := func(value float64) *float64 { return &value }
	start := model.AskUserQuestion{ID: "start_date", Prompt: "Ngày bắt đầu", Type: "date", Required: true}
	if !outline.StartDate.IsZero() {
		start.Value = outline.StartDate.Format(time.DateOnly)
	}
	ask(start)
	budget := model.AskUserQuestion{ID: "budget_vnd", Prompt: "Ngân sách cả chuyến, gồm vé và khách sạn (VND)", Type: "vnd", Required: true, Min: least(1)}
	if outline.BudgetVND > 0 {
		budget.Value = outline.BudgetVND
	}
	ask(budget)
	cities := make([]model.AskUserOption, 0, len(destinations))
	for _, choice := range destinations {
		cities = append(cities, model.AskUserOption{Value: choice.Destination.ID, Label: choice.Destination.Name})
	}
	days := make([]model.AskUserOption, 0, u.maxDays)
	for day := 1; day <= u.maxDays; day++ {
		days = append(days, model.AskUserOption{Value: strconv.Itoa(day), Label: fmt.Sprintf("Ngày %d ở đây", day)})
	}
	for index, stay := range outline.Stays {
		id, name := fmt.Sprintf("stays.%d.", index), fmt.Sprintf("Chặng ở %d (%s)", index+1, stay.Destination)
		rest := []string{}
		for _, day := range stay.RestDays {
			rest = append(rest, strconv.Itoa(day))
		}
		ask(model.AskUserQuestion{ID: id + "destination_id", Prompt: name + ": điểm đến", Type: "choice", Required: true, Options: cities, Value: stay.DestinationID})
		ask(model.AskUserQuestion{ID: id + "days", Prompt: name + ": số ngày", Type: "integer", Required: true, Min: least(1), Max: least(float64(u.maxDays)), Value: stay.Days})
		ask(model.AskUserQuestion{ID: id + "rest_days", Prompt: name + ": ngày nghỉ", Type: "multi_choice", Options: days, Value: rest})
		if index >= len(outline.Transfers) || outline.Transfers[index].None() {
			continue
		}
		transfer := outline.Transfers[index]
		id, name = fmt.Sprintf("transfers.%d.", index), transfer.From+" → "+transfer.To
		modes := make([]model.AskUserOption, 0, len(model.TransferModes()))
		for _, mode := range model.TransferModes() {
			modes = append(modes, model.AskUserOption{Value: mode, Label: model.TransferName(mode)})
		}
		mode := model.AskUserQuestion{ID: id + "mode", Prompt: name + ": đi bằng", Type: "choice", Required: true, Options: modes}
		if transfer.Mode != "" {
			mode.Value = transfer.Mode
		}
		ask(mode)
		prompt := name + ": nhóm đã đặt vé và biết giờ"
		if transfer.TypicalMinutes > 0 {
			prompt += fmt.Sprintf(" (chưa đặt thì tính tạm %d phút, chưa có giá)", transfer.TypicalMinutes)
		}
		ask(model.AskUserQuestion{ID: id + "booked", Prompt: prompt, Type: "confirm", Value: transfer.Booked()})
		code := model.AskUserQuestion{ID: id + "code", Prompt: name + ": số hiệu chuyến", Type: "text"}
		if transfer.Code != "" {
			code.Value = transfer.Code
		}
		ask(code)
		for _, end := range []struct {
			name, label string
			at          *time.Time
		}{{"depart", "đi", transfer.DepartAt}, {"arrive", "đến", transfer.ArriveAt}} {
			date := model.AskUserQuestion{ID: id + end.name + "_date", Prompt: name + ": ngày " + end.label, Type: "date"}
			clock := model.AskUserQuestion{ID: id + end.name + "_time", Prompt: name + ": giờ " + end.label, Type: "time"}
			if end.at != nil {
				local := end.at.In(tripLocation())
				date.Value, clock.Value = local.Format(time.DateOnly), local.Format(service.ClockLayout)
			}
			ask(date)
			ask(clock)
		}
		price := model.AskUserQuestion{ID: id + "price_vnd", Prompt: name + ": tiền vé cả nhóm (VND)", Type: "vnd", Min: least(0)}
		if transfer.PriceVND != nil {
			price.Value = *transfer.PriceVND
		}
		ask(price)
	}
	return form, nil
}

// answeredOutline is the drafted khung with the sender's own answers put in; nil for any other form.
func answeredOutline(form model.AskUserCall, result model.AskUserResult) *model.Outline {
	if form.Kind != outlineFormKind || form.Outline == nil || len(result.Answers) == 0 {
		return nil
	}
	outline := form.Outline.Clone()
	text := func(id string, now string) string {
		if value, ok := result.Answers[id].(string); ok {
			return strings.TrimSpace(value)
		}
		return now
	}
	if start, err := time.Parse(time.DateOnly, text("start_date", "")); err == nil {
		outline.StartDate = start
	}
	if budget, ok := result.Answers["budget_vnd"].(int64); ok {
		outline.BudgetVND = budget
	}
	for index := range outline.Stays {
		stay, id := &outline.Stays[index], fmt.Sprintf("stays.%d.", index)
		if chosen := text(id+"destination_id", stay.DestinationID); chosen != stay.DestinationID {
			// Another city has another hotel.
			stay.DestinationID, stay.HotelPlaceID = chosen, ""
		}
		if days, ok := result.Answers[id+"days"].(int64); ok {
			stay.Days = int(days)
		}
		if chosen, ok := result.Answers[id+"rest_days"].([]string); ok {
			stay.RestDays = nil
			for _, value := range chosen {
				if day, err := strconv.Atoi(value); err == nil {
					stay.RestDays = append(stay.RestDays, day)
				}
			}
			slices.Sort(stay.RestDays)
		}
	}
	for index := range outline.Transfers {
		transfer, id := &outline.Transfers[index], fmt.Sprintf("transfers.%d.", index)
		transfer.Mode, transfer.Code = text(id+"mode", transfer.Mode), text(id+"code", transfer.Code)
		if booked, ok := result.Answers[id+"booked"].(bool); ok && !booked {
			transfer.DepartAt, transfer.ArriveAt, transfer.PriceVND, transfer.Code = nil, nil, nil, ""
			continue
		}
		transfer.DepartAt = answeredTime(text, id+"depart", transfer.DepartAt)
		transfer.ArriveAt = answeredTime(text, id+"arrive", transfer.ArriveAt)
		if price, ok := result.Answers[id+"price_vnd"].(int64); ok {
			transfer.PriceVND = &price
		}
	}
	return &outline
}

func answeredTime(text func(id, now string) string, id string, shown *time.Time) *time.Time {
	date, clock := "", ""
	if shown != nil {
		local := shown.In(tripLocation())
		date, clock = local.Format(time.DateOnly), local.Format(service.ClockLayout)
	}
	at, err := time.ParseInLocation(transferInputLayout, text(id+"_date", date)+"T"+text(id+"_time", clock), tripLocation())
	if err != nil {
		// One half alone is no time; the check of the khung says so.
		return nil
	}
	return &at
}

// outlineScope narrows a suggestion to the confirmed khung.
func (u *agentToolUsecase) outlineScope(ctx context.Context, scope *suggestScope, in *AgentSuggestInput, shown int) ([]AgentFieldError, error) {
	stored, err := u.outlines.Get(ctx, &OutlineInput{UserID: in.Run.UserID, TripID: in.Run.TripID})
	switch {
	case errors.Is(err, model.ErrOutlineNotFound), err == nil && stored.Outline.Status != model.OutlineConfirmed:
		return []AgentFieldError{fieldError(u.field("outline"), "NOT_CONFIRMED", true)}, nil
	case err != nil:
		return nil, err
	case shown > 0 && shown != stored.Outline.Version:
		return nil, model.ErrOutlineChanged
	}
	scope.outline = stored.Outline.Version
	part := service.WholeOutline(stored.Outline.Outline)
	scope.base, scope.from, scope.to = &part.Plan, part.From, part.To
	in.BudgetVND = &stored.Outline.BudgetVND
	return nil, nil
}
