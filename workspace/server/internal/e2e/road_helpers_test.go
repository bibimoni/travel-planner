package e2e

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const testMap = "test-map-1"

// fakeValhalla answers matrices in Valhalla's concise format
// (https://valhalla.github.io/valhalla/api/matrix/): every road is 1.5 straight lines long.
type fakeValhalla struct {
	url string
	// asked holds how many pairs each request wanted.
	asked []int
	// failAfter makes every later matrix request fail when it is positive.
	failAfter int
	// Paths are asked a few at a time, so their counters are guarded.
	mutex sync.Mutex
	// routed counts the path requests; failPathsAfter makes every later one fail when it is positive.
	routed, failPathsAfter int
	// shape replaces the path of every answer when it is set.
	shape string
}

func newFakeValhalla(t *testing.T) *fakeValhalla {
	t.Helper()
	fake := &fakeValhalla{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/route" {
			fake.route(t, w, r)
			return
		}
		var asked struct {
			Sources, Targets []struct{ Lat, Lon float64 }
			Costing          string
		}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&asked))
		fake.asked = append(fake.asked, len(asked.Sources)*len(asked.Targets))
		if fake.failAfter > 0 && len(fake.asked) > fake.failAfter {
			http.Error(w, "the laptop was closed", http.StatusBadGateway)
			return
		}
		speed := map[string]float64{"pedestrian": 5, "motor_scooter": 25, "auto": 30}[asked.Costing]
		assert.NotZero(t, speed, asked.Costing)
		durations, distances := [][]float64{}, [][]float64{}
		for _, from := range asked.Sources {
			var seconds, kilometres []float64
			for _, to := range asked.Targets {
				km := 1.5 * 111 * math.Hypot(from.Lat-to.Lat, (from.Lon-to.Lon)*math.Cos(from.Lat*math.Pi/180))
				km = math.Round(km*1000) / 1000
				seconds, kilometres = append(seconds, math.Round(km/speed*3600)), append(kilometres, km)
			}
			durations, distances = append(durations, seconds), append(distances, kilometres)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"algorithm": "costmatrix", "units": "kilometers",
			"sources_to_targets": map[string]any{"durations": durations, "distances": distances}})
	}))
	t.Cleanup(server.Close)
	fake.url = server.URL
	return fake
}

// route bends every road a quarter of the way along, so the way there is not the way back reversed.
func (f *fakeValhalla) route(t *testing.T, w http.ResponseWriter, r *http.Request) {
	var asked struct {
		Locations []struct{ Lat, Lon float64 }
		Costing   string
	}
	if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&asked)) || !assert.Len(t, asked.Locations, 2) {
		return
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.routed++
	if f.failPathsAfter > 0 && f.routed > f.failPathsAfter {
		http.Error(w, "the laptop was closed", http.StatusBadGateway)
		return
	}
	from, to := asked.Locations[0], asked.Locations[1]
	shape := f.shape
	if shape == "" {
		bend := bendOf(from.Lat, from.Lon, to.Lat, to.Lon)
		shape = encodePolyline([2]float64{from.Lat, from.Lon}, bend, [2]float64{to.Lat, to.Lon})
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"trip": map[string]any{"legs": []any{map[string]any{"shape": shape}}}})
}

func bendOf(fromLat, fromLon, toLat, toLon float64) [2]float64 {
	return [2]float64{fromLat + (toLat-fromLat)/4 + 0.001, fromLon + (toLon-fromLon)/4}
}

// encodePolyline writes points as Valhalla does: https://valhalla.github.io/valhalla/decoding/ (precision 6).
func encodePolyline(points ...[2]float64) string {
	var out []byte
	var last [2]int64
	for _, point := range points {
		for axis, value := range point {
			scaled := int64(math.Round(value * 1e6))
			delta := scaled - last[axis]
			last[axis] = scaled
			bits := uint64(delta) << 1
			if delta < 0 {
				bits = ^bits
			}
			for ; bits >= 0x20; bits >>= 5 {
				out = append(out, byte((0x20|bits&0x1f)+63))
			}
			out = append(out, byte(bits+63))
		}
	}
	return string(out)
}

// roadsWith is the service of the road job, asking the fake router.
func roadsWith(testApp *testApp, fake *fakeValhalla) service.RoadService {
	cfg := testApp.config
	cfg.Roads.RouterURL = fake.url
	return app.NewRoads(cfg, testApp.DB)
}

func computeRoads(t *testing.T, roads service.RoadService, mapVersion string) (computed int) {
	t.Helper()
	require.NoError(t, roads.Compute(context.Background(), mapVersion, func(run service.RoadRun) { computed += run.Computed }))
	return computed
}

// setRoad stores one road both ways by the plans' way of travelling; negative minutes store that there is none.
func setRoad(t *testing.T, app *testApp, a, b string, minutes, km float64) {
	t.Helper()
	var storedMinutes, storedKM *float64
	if minutes >= 0 {
		storedMinutes, storedKM = &minutes, &km
	}
	for _, pair := range [][2]string{{a, b}, {b, a}} {
		require.NoError(t, app.DB.Exec(`INSERT INTO road_pairs (from_place_id, to_place_id, mode, minutes, km, map_version, computed_at)
			VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT (from_place_id, to_place_id, mode)
			DO UPDATE SET minutes = excluded.minutes, km = excluded.km, path = NULL`,
			pair[0], pair[1], app.config.Plans.Defaults.TravelMode, storedMinutes, storedKM, testMap, time.Now()).Error)
	}
}

// straightRoads gives every two places of one điểm đến, or less than 100 km apart, that have no road one as long as the
// straight line between them (model.DistanceKM), at the configured speed of each way of travelling. Tests move places of
// other cities next to each other. Call it again after moving a place.
func straightRoads(t *testing.T, app *testApp) {
	t.Helper()
	for mode := range app.config.Roads.Modes {
		require.NoError(t, app.DB.Exec(`INSERT INTO road_pairs (from_place_id, to_place_id, mode, minutes, km, map_version, computed_at)
			SELECT a.place_id, b.place_id, ?, 60 * line.km / ?, line.km, ?, now()
			FROM places a JOIN places b ON b.place_id <> a.place_id
				AND (b.destination_id = a.destination_id OR ST_DWithin(a.location, b.location, 100000))
			CROSS JOIN LATERAL (SELECT 2 * 6371.0088 * asin(sqrt(
				sin(radians(ST_Y(b.location::geometry) - ST_Y(a.location::geometry)) / 2) ^ 2 +
				cos(radians(ST_Y(a.location::geometry))) * cos(radians(ST_Y(b.location::geometry))) *
				sin(radians(ST_X(b.location::geometry) - ST_X(a.location::geometry)) / 2) ^ 2)) AS km) line
			ON CONFLICT DO NOTHING`,
			mode, app.config.Plans.Defaults.TravelModes[mode].SpeedKMH, testMap).Error)
	}
}

// noRoads is a database the road job never ran on.
func noRoads(t *testing.T, app *testApp) {
	t.Helper()
	require.NoError(t, app.DB.Exec("DELETE FROM road_pairs").Error)
}
