package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// WholeOutline is the part that plans every day of a khung for the first time.
func WholeOutline(outline model.Outline) *PlanPart {
	return &PlanPart{Plan: model.Plan{StartDate: outline.StartDate, EndDate: outline.EndDate(), Outline: &outline}, From: 1, To: outline.DayCount()}
}

// fresh tells that no phương án exists yet.
func (p PlanPart) fresh() bool { return p.Plan.ID == "" }

// stayPart are the days of one stay that are planned, by one solve of their own.
type stayPart struct {
	index int
	part  PlanPart
	plans []model.Plan
	err   error
}

// suggestStays plans each stay the part reaches by itself, and joins the n-th answers into the n-th phương án. In a new
// phương án a stay that fails keeps the others; it names itself and its reason, and can be planned again alone.
func (s *planService) suggestStays(ctx context.Context, in SuggestParams) ([]model.Plan, error) {
	whole := *in.Part
	outline := whole.Plan.Outline.Clone()
	members, err := s.preferences.ForTrip(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	before := outline.Asked
	outline.BudgetVND, outline.Asked = in.Request.BudgetVND, &model.OutlineAsked{MaxLegMinutes: in.Request.MaxLegMinutes,
		MustVisit: uniqueIDs(in.Request.MustVisit, members, true), Avoid: in.Request.Avoid, TravelModes: in.Request.TravelModes,
		OwnVehicle: in.Request.OwnVehicle}
	for _, day := range in.Request.OwnVehicleDays {
		outline.Asked.OwnVehicleDays = append(outline.Asked.OwnVehicleDays, day+whole.From-1)
	}
	if whole.fresh() {
		asked := askedSuggestion{Request: &in.Request, StartDate: dateString(in.StartDate), DestinationID: in.DestinationID, Declared: in.Declared}
		if in.Inferred != nil {
			effects := in.Inferred.effectsOnly()
			asked.Conditions = &effects
		}
		if outline.Asked.Suggestion, err = json.Marshal(asked); err != nil {
			return nil, fmt.Errorf("encode what the khung is planned with: %w", err)
		}
	} else if before != nil {
		outline.Asked.Suggestion = before.Suggestion
	}
	whole.Plan.Outline = &outline
	stays := staysOf(whole)
	if len(stays) == 1 && !whole.fresh() {
		stay := stays[0]
		if stay.whole() {
			outline.Stays[stay.index].Failed = ""
		}
		if stay.part.Elsewhere, err = s.elsewhere(ctx, outline, stays, stay, in.Request, members, nil); err != nil {
			return nil, err
		}
		return s.solve(ctx, stay.params(in))
	}
	if err := s.shareBudget(whole, stays, in.Request.BudgetVND, len(members)); err != nil {
		return nil, err
	}
	if whole.fresh() {
		if err := s.checkRequiredStays(ctx, outline, outline.Asked.MustVisit); err != nil {
			return nil, err
		}
	}

	// Two stays in the same điểm đến follow each other, so that the second leaves out what the first visits.
	solving, cancel := context.WithTimeout(ctx, s.config.SuggestTimeout)
	defer cancel()
	var working sync.WaitGroup
	for first := range stays {
		destination := outline.Stays[stays[first].index].DestinationID
		if slices.ContainsFunc(stays[:first], func(before *stayPart) bool { return outline.Stays[before.index].DestinationID == destination }) {
			continue
		}
		working.Go(func() {
			visited := []string{}
			for _, stay := range stays[first:] {
				if outline.Stays[stay.index].DestinationID != destination {
					continue
				}
				if stay.part.Elsewhere, stay.err = s.elsewhere(solving, outline, stays, stay, in.Request, members, visited); stay.err != nil {
					continue
				}
				stay.plans, stay.err = s.solve(solving, stay.params(in))
				for _, plan := range stay.plans {
					for _, stop := range allStops(plan) {
						visited = append(visited, stop.PlaceID)
					}
				}
			}
		})
	}
	working.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.joinStays(ctx, in, whole, stays, members)
}

// staysOf cuts a part where one stay ends and the next begins.
func staysOf(whole PlanPart) (stays []*stayPart) {
	for index := range whole.Plan.Outline.Stays {
		first, last := whole.Plan.Outline.Range(index)
		first, last = max(first, whole.From), min(last, whole.To)
		if first > last {
			continue
		}
		part := whole
		part.From, part.To = first, last
		if whole.Rest != nil && first > whole.From {
			part.Rest = &RestOfTrip{Skip: whole.Rest.Skip}
		}
		// The days of the other stays are being planned as well, so they are neither kept nor counted here.
		part.Plan.Days = slices.DeleteFunc(slices.Clone(whole.Plan.Days), func(day model.PlanDay) bool {
			return day.Day >= whole.From && day.Day <= whole.To && (day.Day < first || day.Day > last)
		})
		stays = append(stays, &stayPart{index: index, part: part})
	}
	return stays
}

// whole tells that every day of the stay is planned, so that nothing of an earlier failure is left.
func (p *stayPart) whole() bool {
	first, last := p.part.Plan.Outline.Range(p.index)
	return p.part.From == first && p.part.To == last
}

// params are those of the whole suggestion, for the days and the hotel of this stay alone. Only the joined phương án
// belongs to the request.
func (p *stayPart) params(in SuggestParams) SuggestParams {
	stay, whole := p.part.Plan.Outline.Stays[p.index], in.Part
	if p.part.ShareVND > 0 {
		in.RequestID = ""
	}
	in.Part, in.HotelPlaceID, in.DestinationID = &p.part, stay.HotelPlaceID, stay.DestinationID
	in.StartDate = p.part.Plan.StartDate.AddDate(0, 0, p.part.From-1)
	in.Request.Days, in.Request.HotelPlaceID = p.part.To-p.part.From+1, stay.HotelPlaceID
	in.Request.OwnVehicle, in.Request.OwnVehicleDays = VehicleWithin(p.part.From-whole.From+1, p.part.To-whole.From+1,
		in.Request.OwnVehicle, in.Request.OwnVehicleDays)
	return in
}

// shareBudget splits what the kept days and the tickets leave: what the nhóm gave a stay of a new khung, and the rest by
// the number of days.
func (s *planService) shareBudget(whole PlanPart, stays []*stayPart, budgetVND int64, people int) error {
	request := model.PlanRequest{BudgetVND: budgetVND}
	if _, err := whole.keep(&request, people, s.config.Defaults.LodgingVND); err != nil {
		return err
	}
	left, days := request.BudgetVND, 0
	for _, stay := range stays {
		if given := whole.Plan.Outline.Stays[stay.index].BudgetVND; whole.fresh() && given > 0 {
			stay.part.ShareVND = given
			left -= given
		} else {
			days += stay.part.To - stay.part.From + 1
		}
	}
	for _, stay := range stays {
		if stay.part.ShareVND == 0 {
			stay.part.ShareVND = left * int64(stay.part.To-stay.part.From+1) / int64(days)
		}
	}
	return nil
}

// elsewhere are the places this stay neither plans nor misses: those somebody asked for in another điểm đến, the ones
// required during another stay in the same one, and what that stay visits.
func (s *planService) elsewhere(ctx context.Context, outline model.Outline, stays []*stayPart, stay *stayPart, request model.PlanRequest, members []model.PlanMember, visited []string) ([]string, error) {
	required := uniqueIDs(request.MustVisit, members, true)
	rows, err := s.places.ByIDs(ctx, unique(slices.Concat(required, uniqueIDs(request.PlaceIDs, members, false))))
	if err != nil {
		return nil, err
	}
	destination := outline.Stays[stay.index].DestinationID
	// A required place goes to the first stay there that has a day which is not a ngày nghỉ.
	serves := slices.IndexFunc(stays, func(other *stayPart) bool {
		return outline.Stays[other.index].DestinationID == destination && other.ordinaryDays() > 0
	})
	ids := slices.Clone(visited)
	for _, row := range rows {
		// One the lịch trình already has stays where it is.
		planned := slices.IndexFunc(stays, func(other *stayPart) bool { return visitsPlace(other.part.ahead(), row.PlaceID) })
		if planned < 0 {
			planned = serves
		}
		if row.DestinationID != destination || (slices.Contains(required, row.PlaceID) && planned >= 0 && stays[planned] != stay) {
			ids = append(ids, row.PlaceID)
		}
	}
	return ids, nil
}

func (p *stayPart) ordinaryDays() (days int) {
	for day := p.part.From; day <= p.part.To; day++ {
		if !p.part.Plan.Outline.RestDay(day) {
			days++
		}
	}
	return days
}

// checkRequiredStays refuses a required place in a điểm đến the khung never stays in.
func (s *planService) checkRequiredStays(ctx context.Context, outline model.Outline, required []string) error {
	rows, err := s.places.ByIDs(ctx, required)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if !slices.ContainsFunc(outline.Stays, func(stay model.Stay) bool { return stay.DestinationID == row.DestinationID }) {
			return requiredPlaceInfeasible(row.Name, "không nằm trong điểm đến nào của khung chuyến đi")
		}
	}
	return nil
}

// withoutElsewhere takes the places of the other stays out of what this one is planned from.
func (p PlanPart) withoutElsewhere(rows []repository.PlaceRow, members []model.PlanMember, request *model.PlanRequest) []repository.PlaceRow {
	if len(p.Elsewhere) == 0 {
		return rows
	}
	here := func(ids []string) []string {
		return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return slices.Contains(p.Elsewhere, id) })
	}
	request.MustVisit, request.PlaceIDs = here(request.MustVisit), here(request.PlaceIDs)
	for index := range members {
		members[index].MustVisit, members[index].Preferred = here(members[index].MustVisit), here(members[index].Preferred)
	}
	return slices.DeleteFunc(rows, func(row repository.PlaceRow) bool { return !row.IsBase && slices.Contains(p.Elsewhere, row.PlaceID) })
}

// joinStays stores one phương án for each answer, with the days of every stay that has one.
func (s *planService) joinStays(ctx context.Context, in SuggestParams, whole PlanPart, stays []*stayPart, members []model.PlanMember) ([]model.Plan, error) {
	most, failed := 0, 0
	for _, stay := range stays {
		if stay.err == nil && len(stay.plans) == 0 {
			stay.err = model.ErrNoFeasiblePlan
		}
		if stay.err != nil {
			if stayFailure(stay.err) == "" {
				return nil, stay.err
			}
			failed++
		}
		most = max(most, len(stay.plans))
	}
	if failed == len(stays) || (failed > 0 && !whole.fresh()) {
		return nil, failedStays(whole, stays)
	}
	copies := make([]repository.SavePlanParams, 0, most)
	for answer := range most {
		plan := s.joined(whole, stays, answer, len(members))
		if !whole.fresh() {
			for _, stay := range stays {
				if stay.err != nil {
					return nil, failedStays(whole, stays)
				}
			}
		}
		copies = append(copies, repository.SavePlanParams{PlanID: uuid.NewString(), TripID: in.TripID, RequestID: in.RequestID,
			StartDate: plan.StartDate, EndDate: plan.EndDate, People: plan.People, LodgingVND: plan.LodgingVND,
			Itinerary: plan.Days, Notes: plan.Notes, Outline: plan.Outline})
	}
	primary := copies[0]
	primary.Alternatives, primary.MemberIDs = copies[1:], memberIDs(members)
	if err := s.plans.SaveCopy(ctx, primary); err != nil {
		return nil, err
	}
	if in.RequestID != "" {
		if err := s.requests.LinkPlan(ctx, in.RequestID, primary.PlanID); err != nil {
			return nil, err
		}
	}
	plans := make([]model.Plan, 0, len(copies))
	for _, stored := range copies {
		plan, err := s.plans.Get(ctx, stored.PlanID, in.TripID)
		if err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, nil
}

// joined puts the answers side by side and checks where they meet: the times of the transfers, no place twice, and the
// one budget.
func (s *planService) joined(whole PlanPart, stays []*stayPart, answer, people int) model.Plan {
	plan := whole.Plan
	outline := plan.Outline.Clone()
	plan.Outline, plan.People = &outline, people
	plan.LodgingVND = s.config.Defaults.LodgingVND * int64(plan.DayCount())
	plan.Days = slices.DeleteFunc(slices.Clone(plan.Days), func(day model.PlanDay) bool { return day.Day >= whole.From && day.Day <= whole.To })
	plan.Notes = nil
	if !whole.fresh() {
		plan.Notes = append(plan.Notes, partNote(whole))
	}
	for _, day := range plan.Days {
		plan.Notes = append(plan.Notes, dayNotes(whole.Plan.Notes, day.Day)...)
	}
	for _, stay := range stays {
		target := &outline.Stays[stay.index]
		if stay.err != nil {
			target.Failed = stayFailure(stay.err)
		} else {
			found := stay.plans[min(answer, len(stay.plans)-1)]
			days := slices.DeleteFunc(slices.Clone(found.Days), func(day model.PlanDay) bool { return day.Day < stay.part.From || day.Day > stay.part.To })
			if problem := s.joint(plan, days); problem != "" {
				target.Failed = problem
				if !whole.fresh() {
					stay.err = noFeasible("%s", problem)
				}
			} else {
				if stay.whole() {
					target.Failed = ""
				}
				plan.Days = append(plan.Days, days...)
				plan.Notes = append(plan.Notes, found.Notes...)
				continue
			}
		}
		plan.Notes = append(plan.Notes, fmt.Sprintf("Chưa lập được %s: %s Hãy lập lại riêng phần này.", target.Destination, sentence(target.Failed)))
	}
	slices.SortFunc(plan.Days, func(a, b model.PlanDay) int { return a.Day - b.Day })
	if over := plan.Cost() - outline.BudgetVND; over > 0 {
		plan.Notes = append(plan.Notes, changeWarning("Chi phí có thể vượt ngân sách "+model.FormatVND(over)+" đ"))
	}
	plan.Notes = unique(plan.Notes)
	return plan
}

// joint says why the days of one stay do not fit beside the others; empty when they do.
func (s *planService) joint(plan model.Plan, days []model.PlanDay) string {
	planned := allStops(plan)
	for _, day := range days {
		for index, stop := range day.Items {
			if visitsPlace(planned, stop.PlaceID) {
				return stop.PlaceName + " đã có ở một ngày khác của chuyến đi"
			}
			if problem := s.config.Defaults.transferWindow(plan, day, index); problem != "" {
				return problem
			}
		}
	}
	return ""
}

func sentence(text string) string { return strings.TrimSuffix(text, ".") + "." }

const noAnswerReason = "bộ lập lịch không trả lời kịp"

// stayFailure is the reason a member reads for a stay without an answer; empty for no error and for one of our own.
func stayFailure(err error) string {
	var infeasible *model.InfeasiblePlan
	var notFound *model.SolverNotFoundInTime
	var known *model.Error
	switch {
	case err == nil:
	case errors.As(err, &infeasible):
		return infeasible.Detail
	case errors.As(err, &notFound):
		return notFound.Detail
	case errors.Is(err, model.ErrAssistantUnavailable), errors.Is(err, context.DeadlineExceeded):
		return noAnswerReason
	case errors.As(err, &known) && known.Code == model.ErrNoFeasiblePlan.Code:
		return known.Message
	}
	return ""
}

// failedStays is the answer when there is nothing to show: every failed stay with its reason.
func failedStays(whole PlanPart, stays []*stayPart) error {
	failed := &model.InfeasiblePlan{Reason: model.ErrNoFeasiblePlan.Code, Relax: []model.PlanRelaxation{}}
	reasons, silent := []string{}, true
	for _, stay := range stays {
		if stay.err == nil {
			continue
		}
		var infeasible *model.InfeasiblePlan
		if errors.As(stay.err, &infeasible) {
			failed.Reason, failed.Relax = infeasible.Reason, append(failed.Relax, infeasible.Relax...)
		}
		reason := stayFailure(stay.err)
		silent = silent && reason == noAnswerReason
		reasons = append(reasons, whole.Plan.Outline.Stays[stay.index].Destination+": "+sentence(reason))
	}
	if silent && !whole.fresh() {
		return &model.SolverNotFoundInTime{Detail: strings.Join(reasons, " ") + " Lịch trình hiện tại không đổi; hãy thử lại.", Relax: failed.Relax}
	}
	if silent {
		return fmt.Errorf("%w: no stay was answered in time", model.ErrAssistantUnavailable)
	}
	failed.Detail = strings.Join(reasons, " ")
	return failed
}

// hours are when the nhóm can be out on a day of the part: the normal day, cut where the khung has it travel.
func (in InstanceInput) hours(day int, ways []string) (open, end float64) {
	open, end = in.dayStart(day, ways), float64(in.Defaults.DayEndMinute)
	if in.Kept == nil || in.Kept.Outline == nil {
		return open, end
	}
	if in.restDay(day) {
		open = max(open, float64(in.Defaults.Outline.RestDay.StartMinute))
	}
	number := in.Kept.From + day - 1
	from, until := in.Defaults.stayWindow(*in.Kept.Outline, in.Kept.Outline.StayOn(number))
	return in.Defaults.dayWithin(in.Kept.StartDate, number, from, until, open)
}

// restDay tells whether a day of the part is a ngày nghỉ.
func (in InstanceInput) restDay(day int) bool {
	return in.Kept != nil && in.Kept.Outline.RestDay(in.Kept.From+day-1)
}
