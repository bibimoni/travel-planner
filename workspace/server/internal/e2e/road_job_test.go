package e2e

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// expectedPairs counts the pairs of usable places inside one điểm đến, for the three ways of travelling.
func expectedPairs(t *testing.T, app *testApp) int {
	t.Helper()
	return int(countRows(t, app, `SELECT 3 * count(*) FROM places a JOIN places b USING (destination_id)
		WHERE a.place_id <> b.place_id AND NOT a.held_back AND NOT b.held_back
		AND a.operating_status = 'active' AND b.operating_status = 'active'`))
}

func TestRoadJobComputesOnlyWhatIsMissing(t *testing.T) {
	app, _, _ := newPlanApp(t)
	noRoads(t, app)
	fake := newFakeValhalla(t)
	app.config.Roads.BlockPairs = 500
	roads := roadsWith(app, fake)
	all := expectedPairs(t, app)
	require.Positive(t, all)

	// The router dies during the second điểm đến or mode: what was finished stays.
	fake.failAfter = 10
	stored := 0
	require.Error(t, roads.Compute(context.Background(), testMap, func(run service.RoadRun) { stored += run.Computed }))
	require.Positive(t, stored)
	assert.Equal(t, int64(stored), countRows(t, app, "SELECT count(*) FROM road_pairs"))

	fake.failAfter = 0
	assert.Equal(t, all-stored, computeRoads(t, roads, testMap), "the next run continues")
	assert.Equal(t, int64(all), countRows(t, app, "SELECT count(*) FROM road_pairs"))
	assert.Zero(t, countRows(t, app, `SELECT count(*) FROM road_pairs JOIN places a ON a.place_id = from_place_id
		JOIN places b ON b.place_id = to_place_id WHERE a.destination_id <> b.destination_id`))
	for _, pairs := range fake.asked {
		assert.LessOrEqual(t, pairs, 500)
	}

	fake.asked = nil
	assert.Zero(t, computeRoads(t, roads, testMap))
	assert.Empty(t, fake.asked, "nothing is missing for this map")

	// A place that moved loses its old roads and only it is asked again.
	moved := placeIDNamed(t, app, "Đền Ngọc Sơn")
	require.NoError(t, app.DB.Exec(`UPDATE places SET name = name, location = location WHERE place_id = ?`, moved).Error)
	assert.Equal(t, int64(all), countRows(t, app, "SELECT count(*) FROM road_pairs"), "an import without a new position keeps them")
	require.NoError(t, app.DB.Exec(`UPDATE places SET location = ST_SetSRID(ST_MakePoint(105.9, 21.1), 4326)::geography WHERE place_id = ?`, moved).Error)
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM road_pairs WHERE ? IN (from_place_id, to_place_id)", moved))
	lost := all - int(countRows(t, app, "SELECT count(*) FROM road_pairs"))
	assert.Equal(t, lost, computeRoads(t, roads, testMap))
	asked := 0
	for _, pairs := range fake.asked {
		asked += pairs
	}
	assert.LessOrEqual(t, asked, lost+3, "at most its own pair with itself per mode is asked as well")

	assert.Equal(t, all, computeRoads(t, roads, "test-map-2"), "a new map computes everything again")
	assert.Equal(t, int64(all), countRows(t, app, "SELECT count(*) FROM road_pairs WHERE map_version = 'test-map-2'"))
}

func TestRoadFileCarriesTheRoadsToAnotherDatabase(t *testing.T) {
	app, _, _ := newPlanApp(t)
	ctx := context.Background()
	noRoads(t, app)
	roads := roadsWith(app, newFakeValhalla(t))
	_, err := roads.Export(ctx)
	require.Error(t, err, "a file with holes would say that there is no road")

	all := computeRoads(t, roads, testMap)
	hotel, place := hotelOf(t, app, "Hà Nội"), placeIDNamed(t, app, "Đền Ngọc Sơn")
	setRoad(t, app, hotel, place, -1, 0)
	file, err := roads.Export(ctx)
	require.NoError(t, err)
	encoded, err := json.Marshal(file)
	require.NoError(t, err)
	t.Logf("the road file has %d pairs in %d bytes", all, len(encoded))
	content := `SELECT md5(string_agg(concat_ws(' ', from_place_id, to_place_id, mode, round(minutes::numeric, 6), km, map_version, path), ',' ORDER BY from_place_id, to_place_id, mode)) FROM road_pairs`
	digest := func() (sum string) {
		require.NoError(t, app.DB.Raw(content).Scan(&sum).Error)
		return sum
	}
	before := digest()

	require.NoError(t, app.DB.Exec("DELETE FROM road_pairs").Error)
	var read service.RoadFile
	require.NoError(t, json.Unmarshal(encoded, &read))
	report, err := roads.Import(ctx, read)
	require.NoError(t, err)
	assert.Equal(t, all, report.Pairs)
	assert.Empty(t, report.Skipped)
	assert.Equal(t, before, digest())
	assert.Equal(t, int64(2), countRows(t, app, "SELECT count(*) FROM road_pairs WHERE minutes IS NULL AND km IS NULL"))
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM road_pairs WHERE minutes IS NOT NULL AND path IS NULL"))

	// A database filled before there were paths gets them from the file of the same map.
	for _, computedAt := range []string{"computed_at", "computed_at + interval '1 day'"} {
		require.NoError(t, app.DB.Exec("UPDATE road_pairs SET path = NULL, computed_at = "+computedAt).Error)
		newest := countRows(t, app, "SELECT extract(epoch FROM max(computed_at))::bigint FROM road_pairs")
		_, err = roads.Import(ctx, read)
		require.NoError(t, err)
		assert.Equal(t, before, digest())
		assert.Equal(t, newest, countRows(t, app, "SELECT extract(epoch FROM max(computed_at))::bigint FROM road_pairs"),
			"filling a path does not make the road older")
	}
	require.NoError(t, app.DB.Exec("UPDATE road_pairs SET computed_at = computed_at - interval '1 day'").Error)

	// Roads computed here after the file was written are not overwritten by it at the next start.
	computeRoads(t, roads, "test-map-2")
	_, err = roads.Import(ctx, read)
	require.NoError(t, err)
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM road_pairs WHERE map_version <> 'test-map-2'"))
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM road_pairs WHERE minutes IS NOT NULL AND path IS NULL"))

	// A place that is elsewhere now does not get the roads of its old position.
	require.NoError(t, app.DB.Exec(`UPDATE places SET location = ST_SetSRID(ST_MakePoint(105.9, 21.1), 4326)::geography WHERE place_id = ?`, place).Error)
	report, err = roads.Import(ctx, read)
	require.NoError(t, err)
	assert.Len(t, report.Skipped, 1)
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM road_pairs WHERE ? IN (from_place_id, to_place_id)", place))

	read.Destinations[0].Modes["walk"].Seconds[0] = nil
	_, err = roads.Import(ctx, read)
	assert.Error(t, err)
}

func TestRoadJobStoresThePathOfEveryRoad(t *testing.T) {
	app, _, _ := newPlanApp(t)
	ctx := context.Background()
	noRoads(t, app)
	fake := newFakeValhalla(t)
	roads := roadsWith(app, fake)
	all := expectedPairs(t, app)
	pathless := "SELECT count(*) FROM road_pairs WHERE minutes IS NOT NULL AND path IS NULL"

	// The router dies among the paths of the first điểm đến and mode: its times and the paths so far stay.
	fake.failPathsAfter = 20
	require.Error(t, roads.Compute(ctx, testMap, func(service.RoadRun) {}))
	timed := countRows(t, app, "SELECT count(*) FROM road_pairs")
	require.Greater(t, timed, int64(20))
	done := countRows(t, app, "SELECT count(*) FROM road_pairs WHERE path IS NOT NULL")
	assert.Equal(t, int64(20), done)
	_, err := roads.Export(ctx)
	require.Error(t, err)

	fake.failPathsAfter, fake.routed = 0, 0
	assert.Equal(t, all-int(timed), computeRoads(t, roads, testMap), "stored times are not asked again")
	assert.Zero(t, countRows(t, app, pathless))
	assert.Equal(t, all-int(done), fake.routed, "nor are stored paths")

	// Roads stored without a path are completed; a pair without a road asks for none.
	hotel, place := hotelOf(t, app, "Hà Nội"), placeIDNamed(t, app, "Đền Ngọc Sơn")
	require.NoError(t, app.DB.Exec("UPDATE road_pairs SET path = NULL WHERE ? = from_place_id", place).Error)
	missing := countRows(t, app, pathless)
	setRoad(t, app, hotel, hotelOf(t, app, "Đà Nẵng"), -1, 0)
	require.NoError(t, app.DB.Exec("UPDATE road_pairs SET minutes = NULL, km = NULL, path = NULL WHERE from_place_id = ? AND to_place_id = ?", place, hotel).Error)
	fake.asked, fake.routed = nil, 0
	assert.Zero(t, computeRoads(t, roads, testMap))
	assert.Empty(t, fake.asked, "no time is missing")
	assert.Equal(t, int(missing)-3, fake.routed)

	// A path nobody can read stops the run instead of counting as done.
	require.NoError(t, app.DB.Exec("UPDATE road_pairs SET path = NULL WHERE ? = from_place_id", place).Error)
	fake.shape = "_"
	require.Error(t, roads.Compute(ctx, testMap, func(service.RoadRun) {}))
	assert.Positive(t, countRows(t, app, pathless))
}

// seed/roads/roads.json is what a fresh database gets, so every place of the catalog needs its roads in it.
func TestTheShippedRoadFileFitsTheCatalog(t *testing.T) {
	app, _, _ := newPlanApp(t)
	noRoads(t, app)
	content, err := os.ReadFile("../../../seed/roads/roads.json")
	require.NoError(t, err)
	var file service.RoadFile
	require.NoError(t, json.Unmarshal(content, &file))
	report, err := roadsWith(app, newFakeValhalla(t)).Import(context.Background(), file)
	require.NoError(t, err)
	assert.Empty(t, report.Skipped)
	assert.Equal(t, expectedPairs(t, app), report.Pairs, "a place without roads is in no plan")
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM road_pairs WHERE minutes IS NOT NULL AND path IS NULL"), "every road has its path")
}
