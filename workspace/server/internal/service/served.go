package service

import (
	"cmp"
	"context"
	"math"
	"slices"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// withServed measures how well each plan with a khung serves every member: its stays are solved one by one, so only the
// whole chuyến đi shows whether somebody always comes last.
func (s *planService) withServed(ctx context.Context, tripID string, plans []model.Plan) error {
	if !slices.ContainsFunc(plans, func(plan model.Plan) bool { return plan.Outline != nil }) {
		return nil
	}
	rows, err := s.places.List(ctx)
	if err != nil {
		return err
	}
	members, err := s.preferences.ForTrip(ctx, tripID)
	if err != nil {
		return err
	}
	destinations, ids := map[string][]string{}, []string{}
	for _, row := range rows {
		if !row.IsBase && row.VisitMinutes > 0 {
			destinations[row.DestinationID] = append(destinations[row.DestinationID], row.PlaceID)
			ids = append(ids, row.PlaceID)
		}
	}
	stored, err := s.scores.ScoreCandidates(ctx, tripID, ids, s.config.EmbeddingModel, s.config.Defaults.ValueWeights.Similarity)
	if err != nil {
		return err
	}
	scores := map[[2]string]float64{}
	for _, score := range stored {
		scores[[2]string{score.UserID, score.PlaceID}] = score.Score
	}
	for index := range plans {
		if plans[index].Outline == nil {
			continue
		}
		plans[index].Served = nil
		for _, member := range members {
			liked := PlanMember{Preferred: slices.Concat(member.Preferred, member.MustVisit)}
			worth := func(placeID string) float64 {
				score := neutralMemberValue
				if known, ok := scores[[2]string{member.UserID, placeID}]; ok {
					score = known
				}
				return s.config.Defaults.ValueWeights.valueFor(liked, Place{PlaceID: placeID}, score, nil, nil, [2]float64{})
			}
			plans[index].Served = append(plans[index].Served, model.MemberServed{UserID: member.UserID, Name: member.DisplayName,
				Percent: servedPercent(plans[index], destinations, worth)})
		}
	}
	return nil
}

// servedPercent compares the visited places with as many of this member's favourites in the same điểm đến; 100 is the
// plan they would make alone, without looking at time, money or roads.
func servedPercent(plan model.Plan, destinations map[string][]string, worth func(placeID string) float64) int {
	got, best := 0.0, 0.0
	for index, stay := range plan.Outline.Stays {
		first, last := plan.Outline.Range(index)
		visited := []string{}
		for _, stop := range allStops(plan) {
			if stop.DayNo >= first && stop.DayNo <= last {
				visited = append(visited, stop.PlaceID)
				got += worth(stop.PlaceID)
			}
		}
		// A place that has closed since still counts among the choices.
		choices := []float64{}
		for _, id := range unique(slices.Concat(destinations[stay.DestinationID], visited)) {
			choices = append(choices, worth(id))
		}
		slices.SortFunc(choices, func(a, b float64) int { return cmp.Compare(b, a) })
		for _, value := range choices[:min(len(visited), len(choices))] {
			best += value
		}
	}
	if best <= 0 {
		return 0
	}
	return int(math.Round(100 * got / best))
}
