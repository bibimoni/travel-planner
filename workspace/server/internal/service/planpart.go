package service

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// PlanPart are the days From to To of a phương án that are planned again.
type PlanPart struct {
	Plan     model.Plan
	From, To int
	// Rest is set when the part is what is still ahead of a running chuyến đi.
	Rest *RestOfTrip
	// ShareVND is what these days may cost when the other days are being planned as well; 0 gives them all that is left.
	ShareVND int64
	// Elsewhere are the places that belong to other stays of the khung.
	Elsewhere []string
}

// RestOfTrip tells where the rest begins: on day From, after the stops the nhóm reached or already has to leave for.
type RestOfTrip struct {
	Done []model.ItineraryItem
	// Leave is when the nhóm can start for anything new on that day; zero when it begins as any other day.
	Leave time.Time
	// Skip is set when a điểm đến is taken out of the khung.
	Skip *SkippedStay `json:"skip,omitempty"`
}

// ahead are the stops of the lịch trình that the rest may still move or drop.
func (p PlanPart) ahead() (stops []model.ItineraryItem) {
	for _, stop := range allStops(p.Plan) {
		if stop.DayNo >= p.From && stop.DayNo <= p.To && (stop.DayNo > p.From || p.Rest == nil || !visitsPlace(p.Rest.Done, stop.PlaceID)) {
			stops = append(stops, stop)
		}
	}
	return stops
}

func visitsPlace(stops []model.ItineraryItem, placeID string) bool {
	return slices.ContainsFunc(stops, func(stop model.ItineraryItem) bool { return stop.PlaceID == placeID })
}

// KeptDays is what stays of a phương án when a part of it is planned again. It travels in the instance's provenance,
// so whichever replica collects the answer puts the same days back.
type KeptDays struct {
	StartDate time.Time       `json:"start_date"`
	EndDate   time.Time       `json:"end_date"`
	From      int             `json:"from"`
	Days      []model.PlanDay `json:"days"`
	CostVND   int64           `json:"cost_vnd"`
	Notes     []string        `json:"notes"`
	// Rest is the state of a running chuyến đi; Fixed are the required stops still ahead, which keep their times.
	Rest  *RestOfTrip           `json:"rest,omitempty"`
	Fixed []model.ItineraryItem `json:"fixed,omitempty"`
	// Required are the required places the kept days serve.
	Required []string `json:"required,omitempty"`
	// Outline is the khung of the whole phương án; nil without one.
	Outline *model.Outline `json:"outline,omitempty"`
}

// keep takes the days outside the part out of the budget, counted as the solver counts: the fees of every person,
// the high fares and one night per day.
func (p PlanPart) keep(request *model.PlanRequest, people int, lodgingVND int64) (*KeptDays, error) {
	kept := &KeptDays{StartDate: p.Plan.StartDate, EndDate: p.Plan.EndDate, From: p.From, Rest: p.Rest, Outline: p.Plan.Outline}
	if p.ShareVND == 0 {
		kept.Notes = []string{partNote(p)}
	}
	for _, day := range p.Plan.Days {
		if day.Day < p.From || day.Day > p.To {
			kept.Notes = append(kept.Notes, dayNotes(p.Plan.Notes, day.Day)...)
		}
		if day.Day >= p.From && day.Day <= p.To {
			if day.Day != p.From || p.Rest == nil || len(p.Rest.Done) == 0 {
				continue
			}
			// With stops of the day still ahead, the way back leaves from another place and is planned again.
			if len(p.Rest.Done) < len(day.Items) {
				day.Return = nil
			}
			day.Items = p.Rest.Done
		}
		kept.Days = append(kept.Days, day)
	}
	nights := p.Plan.DayCount() - (p.To - p.From + 1)
	kept.CostVND = model.Plan{Days: kept.Days, People: people, LodgingVND: int64(nights) * lodgingVND, Outline: p.Plan.Outline}.Cost()
	if p.ShareVND > 0 {
		kept.CostVND = request.BudgetVND - p.ShareVND
	}
	if slices.Contains(p.Plan.Notes, longWalkNote) {
		kept.Notes = append(kept.Notes, longWalkNote)
	}
	if request.BudgetVND <= kept.CostVND {
		return nil, &model.InfeasiblePlan{Reason: "BUDGET_TOO_LOW", Relax: []model.PlanRelaxation{},
			Detail: "Các ngày giữ nguyên đã tốn khoảng " + model.FormatVND(kept.CostVND) + " VND, nên không còn ngân sách cho " + DayRange(p.From, p.To) + "."}
	}
	request.BudgetVND -= kept.CostVND
	return kept, nil
}

// partNote tells a member which days of the phương án are new.
func partNote(p PlanPart) string {
	if p.Rest != nil {
		return fmt.Sprintf("Lập lại %s; những gì diễn ra trước đó giữ nguyên.", p.Label())
	}
	return fmt.Sprintf("Chỉ lập lại %s; các ngày khác giữ nguyên như phương án trước.", DayRange(p.From, p.To))
}

// Label names the part as a member reads it, with the time when its first day has already begun.
func (p PlanPart) Label() string {
	if p.Rest == nil || p.Rest.Leave.IsZero() {
		return DayRange(p.From, p.To)
	}
	return "từ " + clock(p.Rest.Leave) + " " + DayRange(p.From, p.To)
}

// DayRange names the days of a part as a member reads them.
func DayRange(from, to int) string {
	if from == to {
		return fmt.Sprintf("ngày %d", from)
	}
	return fmt.Sprintf("ngày %d đến ngày %d", from, to)
}

func (k *KeptDays) visits(placeID string) bool {
	return visitsPlace(allStops(model.Plan{Days: k.Days}), placeID)
}

func (k *KeptDays) without(ids []string) []string {
	return slices.DeleteFunc(slices.Clone(ids), k.visits)
}

// withoutVisited leaves out what the kept days already visit: no place comes twice, and a required one is served there.
func (k *KeptDays) withoutVisited(rows []repository.PlaceRow, members []model.PlanMember, request *model.PlanRequest) ([]repository.PlaceRow, []model.PlanMember) {
	for _, id := range uniqueIDs(request.MustVisit, members, true) {
		if k.visits(id) {
			k.Required = append(k.Required, id)
		}
	}
	request.MustVisit = k.without(request.MustVisit)
	for index := range members {
		members[index].MustVisit = k.without(members[index].MustVisit)
		members[index].Preferred = k.without(members[index].Preferred)
	}
	return slices.DeleteFunc(rows, func(row repository.PlaceRow) bool { return !row.IsBase && k.visits(row.PlaceID) }), members
}

// followPlan makes the rest of a running trip stay close to its lịch trình: what is required there keeps its time, what
// somebody required but the nhóm has since taken out does not come back, and the other stops are preferred.
func (k *KeptDays) followPlan(part PlanPart, members []model.PlanMember, request model.PlanRequest) {
	ahead := part.ahead()
	required := uniqueIDs(request.MustVisit, members, true)
	for _, stop := range ahead {
		if part.Rest.Skip == nil && slices.Contains(required, stop.PlaceID) {
			k.Fixed = append(k.Fixed, stop)
		}
	}
	for index := range members {
		members[index].MustVisit = slices.DeleteFunc(slices.Clone(members[index].MustVisit), func(id string) bool { return !visitsPlace(ahead, id) })
		if len(request.PlaceIDs) > 0 {
			// The sender chose what comes instead.
			continue
		}
		preferred := slices.Clone(members[index].Preferred)
		for _, stop := range ahead {
			preferred = append(preferred, stop.PlaceID)
		}
		members[index].Preferred = unique(preferred)
	}
}

// startsAt is the stop the nhóm goes on from on the first day of the rest; empty when that is the hotel.
func (k *KeptDays) startsAt() string {
	if k == nil || k.Rest == nil || len(k.Rest.Done) == 0 {
		return ""
	}
	return k.Rest.Done[len(k.Rest.Done)-1].PlaceID
}

// fixed is the required stop that keeps its time at this place, on this day of the part; ok is false for any other place.
func (k *KeptDays) fixed(placeID string) (stop model.ItineraryItem, day int, ok bool) {
	if k == nil {
		return stop, 0, false
	}
	index := slices.IndexFunc(k.Fixed, func(stop model.ItineraryItem) bool { return stop.PlaceID == placeID })
	if index < 0 {
		return stop, 0, false
	}
	return k.Fixed[index], k.Fixed[index].DayNo - k.From + 1, true
}

// join puts the solved days between the kept ones, under their day numbers in the whole phương án. A day that had
// already begun goes on after its kept stops.
func (k *KeptDays) join(solved []model.PlanDay) []model.PlanDay {
	days := slices.Clone(k.Days)
	for _, day := range solved {
		day.Day += k.From - 1
		begun := slices.IndexFunc(days, func(kept model.PlanDay) bool { return kept.Day == day.Day })
		items := slices.Clone(day.Items)
		for index := range items {
			if stop, _, ok := k.fixed(items[index].PlaceID); ok {
				stop.Travel = items[index].Travel
				items[index] = stop
			}
		}
		if begun >= 0 {
			if len(items) == 0 && days[begun].Return != nil {
				day.Return = days[begun].Return
			}
			items = slices.Concat(days[begun].Items, items)
			day.StartBase = days[begun].StartBase
			days = slices.Delete(days, begun, begun+1)
		}
		for index := range items {
			items[index].DayNo, items[index].SeqNo = day.Day, index+1
		}
		day.Items = items
		days = append(days, day)
	}
	slices.SortFunc(days, func(a, b model.PlanDay) int { return a.Day - b.Day })
	return days
}

// forWholeTrip turns the solver's advice for a part into advice for the whole trip: the member gave one budget for all
// days, and the number of days is not theirs to change here.
func (s *planService) forWholeTrip(ctx context.Context, output SolveOutput) (SolveOutput, error) {
	if len(output.Relax) == 0 {
		return output, nil
	}
	solve, err := s.plans.Solve(ctx, output.PlanID)
	if err != nil {
		return output, err
	}
	instance, err := decodeInstance(instanceSnapshot(solve))
	if err != nil || instance.Kept == nil {
		// An instance without dates is older than parts.
		return output, nil
	}
	relax := []model.PlanRelaxation{}
	for _, item := range output.Relax {
		if item.Field == "budget_vnd" && item.To != nil {
			total := *item.To + instance.Kept.CostVND
			item.To = &total
		}
		if item.Field != "days" {
			relax = append(relax, item)
		}
	}
	output.Relax = relax
	return output, nil
}
