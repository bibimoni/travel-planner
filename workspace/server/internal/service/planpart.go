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
}

// keep takes the days outside the part out of the budget, counted as the solver counts: the fees of every person,
// the high fares and one night per day.
func (p PlanPart) keep(request *model.PlanRequest, people int, lodgingVND int64) (*KeptDays, error) {
	kept := &KeptDays{StartDate: p.Plan.StartDate, EndDate: p.Plan.EndDate, From: p.From,
		Notes: []string{fmt.Sprintf("Chỉ lập lại %s; các ngày khác giữ nguyên như phương án trước.", DayRange(p.From, p.To))}}
	for _, day := range p.Plan.Days {
		if day.Day >= p.From && day.Day <= p.To {
			continue
		}
		kept.Days = append(kept.Days, day)
		for _, stop := range day.Items {
			kept.CostVND += stop.EstCostVND * int64(people)
		}
	}
	_, fares := model.Plan{Days: kept.Days}.Fares()
	nights := p.Plan.DayCount() - (p.To - p.From + 1)
	kept.CostVND += fares + int64(nights)*lodgingVND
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

// DayRange names the days of a part as a member reads them.
func DayRange(from, to int) string {
	if from == to {
		return fmt.Sprintf("ngày %d", from)
	}
	return fmt.Sprintf("ngày %d đến ngày %d", from, to)
}

func (k *KeptDays) visits(placeID string) bool {
	return slices.ContainsFunc(allStops(model.Plan{Days: k.Days}), func(stop model.ItineraryItem) bool { return stop.PlaceID == placeID })
}

func (k *KeptDays) without(ids []string) []string {
	return slices.DeleteFunc(slices.Clone(ids), k.visits)
}

// withoutVisited leaves out what the kept days already visit: no place comes twice, and a required one is served there.
func (k *KeptDays) withoutVisited(rows []repository.PlaceRow, members []model.PlanMember, request *model.PlanRequest) ([]repository.PlaceRow, []model.PlanMember) {
	request.MustVisit = k.without(request.MustVisit)
	for index := range members {
		members[index].MustVisit = k.without(members[index].MustVisit)
		members[index].Preferred = k.without(members[index].Preferred)
	}
	return slices.DeleteFunc(rows, func(row repository.PlaceRow) bool { return !row.IsBase && k.visits(row.PlaceID) }), members
}

// join puts the solved days between the kept ones, under their day numbers in the whole phương án.
func (k *KeptDays) join(solved []model.PlanDay) []model.PlanDay {
	days := slices.Clone(k.Days)
	for _, day := range solved {
		day.Day += k.From - 1
		day.Items = slices.Clone(day.Items)
		for index := range day.Items {
			day.Items[index].DayNo = day.Day
		}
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
