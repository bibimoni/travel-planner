package service

import (
	"testing"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/stretchr/testify/assert"
)

// The expected minutes were printed by the worker's own Instance::travel_min for these places and speeds.
func TestTravelMinutesMatchTheWorker(t *testing.T) {
	defaults := InstanceDefaults{TravelMode: "walk", Modes: map[string]TravelMode{"walk": {SpeedKMH: 4.5,
		HourlyFactors: [][3]float64{{0, 510, 1.25}, {510, 570, 1}, {570, 960, 1.15}, {960, 1200, 1}, {1200, 1440, 1.05}}}}}
	km := model.DistanceKM(21.0383547, 105.8467606, 21.0225802, 105.8455674)
	assert.InDelta(t, 1.758413080304521, km, 1e-9)
	road, ok := defaults.road(RoadTable{}, "walk", Place{Lat: 21.0383547, Lon: 105.8467606}, Place{Lat: 21.0225802, Lon: 105.8455674})
	assert.True(t, ok)
	for leave, minutes := range map[float64]float64{
		480: 29.306884671742015, 505: 24.445507737393612, 565: 26.21233389800265, 600: 26.96233389800265,
		955: 24.09768165043709, 1195: 24.367783124263294, 1435: 28.354503719361063,
	} {
		assert.InDelta(t, minutes, defaults.travelMinutes("walk", road.Minutes, leave), 1e-6, "leaving at minute %v", leave)
	}
}
