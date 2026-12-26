package service_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// The shipped road data takes a bridge over sông Hàn: north of cầu Sông Hàn the straight line crosses open water.
func TestShippedRoadsCrossTheHanRiverByTheBridge(t *testing.T) {
	const (
		westMuseum = "de9a2320-045f-5896-8186-b9eb009bb5ad" // Bảo tàng Đà Nẵng, west bank
		eastMuseum = "b06a4466-7e25-5760-8f36-98b2f64aebc6" // Art in Paradise, east bank
		bridgeLat  = 16.0722                                // cầu Sông Hàn, the nearest bridge
		bridgeLon  = 108.2270
	)
	content, err := os.ReadFile("../../../seed/roads/roads.json")
	require.NoError(t, err)
	var file service.RoadFile
	require.NoError(t, json.Unmarshal(content, &file))
	at := slices.IndexFunc(file.Destinations, func(d service.RoadFileDestination) bool { return d.Name == "Đà Nẵng" })
	require.GreaterOrEqual(t, at, 0)
	danang := file.Destinations[at]
	index := func(ref string) int {
		i := slices.IndexFunc(danang.Places, func(p service.RoadFilePlace) bool { return p.Ref == ref })
		require.GreaterOrEqual(t, i, 0, ref)
		return i
	}
	west, east := index(westMuseum), index(eastMuseum)
	a, b := danang.Places[west], danang.Places[east]
	straight := model.DistanceKM(a.Lat, a.Lon, b.Lat, b.Lon)
	overBridge := model.DistanceKM(a.Lat, a.Lon, bridgeLat, bridgeLon) + model.DistanceKM(bridgeLat, bridgeLon, b.Lat, b.Lon)
	require.Greater(t, overBridge, straight*1.1, "the pair must tell a bridge from a straight line")

	require.Len(t, danang.Modes, 3)
	for mode, table := range danang.Modes {
		for _, pair := range [][2]int{{west, east}, {east, west}} {
			km := table.KM[pair[0]][pair[1]]
			require.NotNil(t, km, mode)
			assert.GreaterOrEqual(t, *km, overBridge, "%s goes by the bridge", mode)
			assert.Less(t, *km, 2*overBridge, "%s does not go a long way round", mode)
		}
	}
}
