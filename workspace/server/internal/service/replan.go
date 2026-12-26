package service

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// AskedBefore is what the nhóm asked for when its lịch trình was planned; it holds for the rest of the trip until a
// member says otherwise.
type AskedBefore struct {
	// BudgetVND is for the whole chuyến đi; 0 when nobody knows it any more.
	BudgetVND     int64
	MaxLegMinutes *float64
	// MustVisit are the required places that are still ahead.
	MustVisit      []string
	Avoid          []string
	TravelModes    []string
	OwnVehicle     string
	OwnVehicleDays []int
}

func (s *planService) Asked(ctx context.Context, part PlanPart) (AskedBefore, error) {
	asked := AskedBefore{}
	for _, day := range part.Plan.Days {
		if day.Day < part.From || day.Day > part.To {
			continue
		}
		for _, leg := range allLegs(model.Plan{Days: []model.PlanDay{day}}) {
			if model.OwnVehicle(leg.Mode) && (asked.OwnVehicle == "" || asked.OwnVehicle == leg.Mode) {
				asked.OwnVehicle, asked.OwnVehicleDays = leg.Mode, append(asked.OwnVehicleDays, day.Day)
				break
			}
		}
	}
	if outline := part.Plan.Outline; outline != nil && outline.Asked != nil {
		before, ahead := outline.Asked, part.ahead()
		asked.BudgetVND, asked.MaxLegMinutes, asked.Avoid, asked.TravelModes = outline.BudgetVND, before.MaxLegMinutes, before.Avoid, before.TravelModes
		asked.MustVisit = slices.DeleteFunc(slices.Clone(before.MustVisit), func(id string) bool { return !visitsPlace(ahead, id) })
		return asked, nil
	}
	snapshot, err := s.plans.SolvedInstance(ctx, part.Plan.ID)
	if err != nil || snapshot == nil {
		return asked, err
	}
	stored, err := decodeInstance(snapshot)
	if err != nil {
		return asked, err
	}
	var instance solverInstance
	var provenance struct {
		Provenance struct {
			MustVisit []string `json:"must_visit"`
			Avoid     []string `json:"avoid"`
		} `json:"provenance"`
	}
	for _, target := range []any{&instance, &provenance} {
		if err := json.Unmarshal(snapshot, target); err != nil {
			return asked, fmt.Errorf("read what plan %s was asked with: %w", part.Plan.ID, err)
		}
	}
	required := provenance.Provenance.MustVisit
	// An instance from before the list was stored marks its required places only.
	for _, place := range instance.Places {
		if place.Mandatory {
			required = append(required, place.ID)
		}
	}
	asked.BudgetVND = stored.BudgetVND
	if stored.Kept != nil {
		asked.BudgetVND += stored.Kept.CostVND
		required = append(required, stored.Kept.Required...)
	}
	ahead := part.ahead()
	asked.MustVisit = slices.DeleteFunc(unique(required), func(id string) bool { return !visitsPlace(ahead, id) })
	asked.Avoid, asked.MaxLegMinutes = provenance.Provenance.Avoid, instance.Party.MaxLegMinutes
	asked.TravelModes = instance.Config.LegModes
	if len(asked.TravelModes) == 0 && instance.Config.TravelMode != "" {
		asked.TravelModes = []string{instance.Config.TravelMode}
	}
	return asked, nil
}

// Rest cuts the lịch trình where the rest of the trip begins. A stop counts as begun once the nhóm has to leave for it
// before the configured lead is over, so that there is time to plan, to send and to apply.
func (s *adjustmentService) Rest(plan model.Plan, from, to int, now time.Time) (PlanPart, error) {
	earliest := now.Add(s.config.ReplanLead + time.Minute - 1).Truncate(time.Minute)
	leave := earliest
	part := PlanPart{Plan: plan, From: max(from, 1), To: plan.DayCount(), Rest: &RestOfTrip{}}
	if to > 0 {
		part.To = min(to, part.To)
	}
	if tripDay(leave) > plan.EndDate.Format(time.DateOnly) {
		return PlanPart{}, model.ErrNothingAhead
	}
	// Before the first day everything is ahead.
	if today := DayOfPlan(plan, leave); today >= part.From {
		part.From = today
		for _, day := range plan.Days {
			if day.Day != today {
				continue
			}
			for _, stop := range day.Items {
				begins := stop.ArriveAt
				if stop.Travel != nil {
					begins = begins.Add(-minutesLong(stop.Travel.Minutes))
				}
				if !begins.Before(earliest) {
					break
				}
				part.Rest.Done = append(part.Rest.Done, stop)
				leave = latest(leave, stop.DepartAt)
			}
		}
		part.Rest.Leave = leave
		if tripDay(leave) != tripDay(plan.StartDate.AddDate(0, 0, today-1)) || clockMinute(leave) >= float64(s.config.Travel.DayEndMinute) ||
			s.config.Travel.leftForNext(plan, today, leave) {
			// Too late for anything new: the day ends as planned.
			part.From, part.Rest = today+1, &RestOfTrip{}
		}
	}
	if part.From > part.To {
		return PlanPart{}, model.ErrNothingAhead
	}
	return part, nil
}

// Replan is the đề xuất that puts a newly solved rest in the place of the old one; model.ErrAdjustmentInvalid names what
// makes it impossible.
func (s *adjustmentService) Replan(ctx context.Context, current, solved model.Plan, part PlanPart, limits model.PlanLimits, places []Place, now time.Time) (model.Alternative, error) {
	chosen := model.Alternative{AdjustmentChoice: model.AdjustmentChoice{Kind: model.AdjustReplan}, Plan: solved}
	chosen.Plan.Title = current.Title
	add := func(kind model.AdjustmentKind, text string) {
		chosen.Changes = append(chosen.Changes, model.AdjustmentChange{Kind: kind, Text: text})
	}
	var warnings []string
	for number := part.From; number <= part.To; number++ {
		before, after := dayNumber(current, number), dayNumber(solved, number)
		if slices.Equal(dayLines(before), dayLines(after)) {
			chosen.Plan.Notes = append(chosen.Plan.Notes, dayNotes(current.Notes, number)...)
			continue
		}
		if chosen.Day == 0 {
			chosen.Day = number
		}
		stops := strings.Join(dayLines(after), ", ")
		if stops == "" {
			stops = "không ghé điểm nào"
		}
		add(model.AdjustReplan, fmt.Sprintf("Ngày %d: %s", number, stops))
		warnings = append(warnings, s.dayWarnings(after)...)
	}
	chosen.Summary = "Lập lại " + part.Label() + limitsText(limits)
	if skip := part.Rest.Skip; skip != nil {
		chosen.Summary = skipSummary(*skip) + limitsText(limits)
		// With nothing left to plan, the last day is the one that changes.
		chosen.Day = cmp.Or(chosen.Day, max(1, min(part.From, solved.DayCount())))
		dropped, missing := ticketChanges(current, solved)
		warnings = append(dropped, warnings...)
		chosen.Changes = slices.Insert(chosen.Changes, 0, model.AdjustmentChange{Kind: model.AdjustDrop, Text: chosen.Summary})
		for _, text := range missing {
			add(model.AdjustTravel, text)
		}
	}
	if chosen.Day == 0 {
		return chosen, model.AdjustmentInvalid("phần còn lại vẫn như lịch trình hiện tại")
	}
	after := allStops(solved)
	for _, stop := range part.ahead() {
		if !visitsPlace(after, stop.PlaceID) {
			add(model.AdjustDrop, "Bỏ "+stopLabel(stop))
		}
	}
	for _, warning := range append(warnings, vehicleWarnings(solved.Days)...) {
		add(model.AdjustWarning, warning)
		chosen.Plan.Notes = append(chosen.Plan.Notes, changeWarning(warning))
	}
	return chosen, s.Check(ctx, current, chosen.Plan, places, now)
}

func dayNumber(plan model.Plan, number int) model.PlanDay {
	index := slices.IndexFunc(plan.Days, func(day model.PlanDay) bool { return day.Day == number })
	if index < 0 {
		return model.PlanDay{Day: number}
	}
	return plan.Days[index]
}

func dayLines(day model.PlanDay) []string {
	lines := make([]string, 0, len(day.Items))
	for _, stop := range day.Items {
		lines = append(lines, fmt.Sprintf("%s (%s–%s)", stop.PlaceName, clock(stop.ArriveAt), clock(stop.DepartAt)))
	}
	return lines
}

// limitsText tells the nhóm which limits the new rest follows.
func limitsText(limits model.PlanLimits) string {
	var parts []string
	if limits.MaxStopsPerDay > 0 {
		parts = append(parts, fmt.Sprintf("tối đa %d điểm mỗi ngày", limits.MaxStopsPerDay))
	}
	if limits.DayStart != "" {
		parts = append(parts, "ra khỏi khách sạn từ "+limits.DayStart)
	}
	if limits.Pace != "" {
		parts = append(parts, "nhịp "+strings.ToLower(model.PaceName(limits.Pace)))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

// leavesTooLate names a new or changed chặng that had to start before now.
func (s *adjustmentService) leavesTooLate(current, changed model.Plan, now time.Time) string {
	before := allStops(current)
	for _, stop := range allStops(changed) {
		if stop.Travel == nil || slices.ContainsFunc(before, func(old model.ItineraryItem) bool {
			return old.PlaceID == stop.PlaceID && old.ArriveAt.Equal(stop.ArriveAt) && old.Travel != nil && old.Travel.Mode == stop.Travel.Mode
		}) {
			continue
		}
		if late := hadToLeave(stop, now); late != "" {
			return late
		}
	}
	return ""
}

// hadToLeave says that the way to a stop had to start before now.
func hadToLeave(stop model.ItineraryItem, now time.Time) string {
	// A lịch trình from before the ways were stored has no way to it.
	if stop.Travel == nil {
		return ""
	}
	if leave := stop.ArriveAt.Add(-minutesLong(stop.Travel.Minutes)); leave.Before(now) {
		return "phải đi đến " + stopLabel(stop) + " từ " + clock(leave) + ", đã quá giờ"
	}
	return ""
}
