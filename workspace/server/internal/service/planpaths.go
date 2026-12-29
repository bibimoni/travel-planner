package service

import (
	"context"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func (s *planService) Paths(ctx context.Context, plan model.Plan) ([]model.DayPaths, error) {
	days := plan.Days
	// The same days as the phương án answer lists.
	if plan.Outline != nil {
		days = plan.EveryDay()
	}
	ends, err := s.legEndPositions(ctx, days)
	if err != nil {
		return nil, err
	}
	out := make([]model.DayPaths, 0, len(days))
	var keys []RoadKey
	for _, day := range days {
		shown := model.DayPaths{Day: day.Day, Legs: []model.LegPath{}}
		// The chặng back to the hotel is one past the last stop.
		for i := 0; len(day.Items) > 0 && i <= len(day.Items); i++ {
			leg := model.LegPath{FromPlaceID: day.StartBase, ToPlaceID: day.EndBase}
			travel := day.Return
			if i > 0 {
				leg.FromPlaceID = day.Items[i-1].PlaceID
			}
			if i < len(day.Items) {
				leg.ToPlaceID, travel = day.Items[i].PlaceID, day.Items[i].Travel
			}
			// A lịch trình from before the ways were stored does not know its hotel.
			from, fromKnown := ends[leg.FromPlaceID]
			to, toKnown := ends[leg.ToPlaceID]
			if !fromKnown || !toKnown {
				continue
			}
			leg.Straight, leg.Path = true, [][2]float64{from, to}
			if travel != nil {
				leg.Mode = travel.Mode
				keys = append(keys, s.roadKey(leg))
			}
			shown.Legs = append(shown.Legs, leg)
		}
		out = append(out, shown)
	}
	paths, err := s.roads.Paths(ctx, keys)
	if err != nil {
		return nil, err
	}
	for _, day := range out {
		for i, leg := range day.Legs {
			points, ok := paths[s.roadKey(leg)]
			if leg.Mode == "" || !ok {
				continue
			}
			// Two places on one spot can give a single point, and a line needs two.
			if len(points) == 1 {
				points = [][2]float64{points[0], points[0]}
			}
			day.Legs[i].Straight, day.Legs[i].Path = false, points
		}
	}
	return out, nil
}

func (s *planService) roadKey(leg model.LegPath) RoadKey {
	return RoadKey{From: leg.FromPlaceID, To: leg.ToPlaceID, Mode: s.config.Defaults.roadMode(leg.Mode)}
}

// legEndPositions are [lat, lon] of the stops, as the phương án answers them, and of the hotels, whatever their state now.
func (s *planService) legEndPositions(ctx context.Context, days []model.PlanDay) (map[string][2]float64, error) {
	ends := map[string][2]float64{}
	var hotels []string
	for _, day := range days {
		for _, stop := range day.Items {
			ends[stop.PlaceID] = [2]float64{stop.Lat, stop.Lon}
		}
		for _, hotel := range []string{day.StartBase, day.EndBase} {
			if hotel != "" {
				hotels = append(hotels, hotel)
			}
		}
	}
	rows, err := s.places.ByIDs(ctx, hotels)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		ends[row.PlaceID] = [2]float64{row.Lat, row.Lon}
	}
	return ends, nil
}
