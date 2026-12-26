package service

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

const (
	minutesPerDay = 1440
)

// RoadKey names a road by its two places and the way of travelling.
type RoadKey struct{ From, To, Mode string }

// RoadTable holds the roads of a điểm đến; a missing pair is a chặng nobody may take.
type RoadTable struct {
	Legs map[RoadKey]RoadLeg
}

// noRoadData refuses a điểm đến whose roads were never computed.
func noRoadData(destination string) error {
	return noFeasible("chưa có dữ liệu đường đi cho %s", destination)
}

// thereAndBack tells whether a place can be reached from the hotel and left again by any of these modes.
func (r RoadTable) thereAndBack(baseID, placeID string, modes []string) bool {
	connected := func(from, to string) bool {
		return slices.ContainsFunc(modes, func(mode string) bool {
			_, ok := r.Legs[RoadKey{From: from, To: to, Mode: mode}]
			return ok
		})
	}
	return connected(baseID, placeID) && connected(placeID, baseID)
}

// waysFor are the modes the solver may choose from on every chặng, and those left out because nobody knows their price.
func (d InstanceDefaults) waysFor(request model.PlanRequest, fares map[string]Fare) (ways, withoutFare []string) {
	asked := request.TravelModes
	if len(asked) == 0 {
		asked = d.Ways
	}
	for _, mode := range asked {
		_, priced := fares[mode]
		switch {
		case mode != model.TravelWalk && !priced:
			withoutFare = append(withoutFare, mode)
		case !slices.Contains(ways, mode):
			ways = append(ways, mode)
		}
	}
	if len(ways) == 0 {
		ways = []string{d.TravelMode}
	}
	return ways, withoutFare
}

// roadMode is the mode whose roads, hours and energy a way of travelling uses.
func (d InstanceDefaults) roadMode(mode string) string { return cmp.Or(d.Modes[mode].Roads, mode) }

func (d InstanceDefaults) hourlyFactors(mode string) [][3]float64 {
	return d.Modes[d.roadMode(mode)].HourlyFactors
}

// road is the way between two places before the hourly factor; false when nobody can go there by this mode.
func (d InstanceDefaults) road(roads RoadTable, mode string, from, to Place) (RoadLeg, bool) {
	leg, ok := roads.Legs[RoadKey{From: from.PlaceID, To: to.PlaceID, Mode: d.roadMode(mode)}]
	return leg, ok
}

// clockMinute is the minute of the day on the trip's clock.
func clockMinute(at time.Time) float64 { return minuteOfDay(at.In(tripLocation)) }

// MinuteOfDay is clockMinute for the use cases.
func MinuteOfDay(at time.Time) float64 { return clockMinute(at) }

// travelMinutes is how long a road of so many minutes takes when leaving at a minute of the day: travel_min in
// the worker's model.rs, so an adjusted lịch trình is judged like a suggested one. Keep the two the same.
func (d InstanceDefaults) travelMinutes(mode string, roadMinutes, leaveMinute float64) float64 {
	factors := d.hourlyFactors(mode)
	remaining := roadMinutes
	spent := 0.0
	// Speeds change with the time of day; one leg never needs more than a day of them.
	for range len(factors) + 1 {
		clock := math.Mod(leaveMinute+spent, minutesPerDay)
		for _, bucket := range factors {
			from, to, factor := bucket[0], bucket[1], bucket[2]
			if clock < from || clock >= to {
				continue
			}
			if remaining*factor <= to-clock {
				return spent + remaining*factor
			}
			remaining -= (to - clock) / factor
			spent += to - clock
			break
		}
	}
	// More than a day away: longer than any gap within one day.
	return spent + minutesPerDay
}
