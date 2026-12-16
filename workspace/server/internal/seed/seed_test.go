package seed_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/seed"
)

const (
	seedFile     = "../../../seed/hoankiem/pilot_hoankiem_n60_d2_p4.json"
	moneyUnitVND = int64(1000) // config/worker/config.yaml solver.money_unit_vnd
	placesInSeed = 61
)

type seededRow struct {
	RefID        string
	Name         string
	OpeningHours string
	OSMTags      string
	Cost         *int64
	VisitMin     *int
	Lat          float64
	Lon          float64
}

// The importer needs the source's real predicates, not just its synthetic category.
func TestReadKeepsOSMPredicates(t *testing.T) {
	state, err := seed.Read(seedFile, moneyUnitVND)
	require.NoError(t, err)
	for _, place := range state.Places {
		if place.Name == "Cầu Thê Húc" {
			assert.Equal(t, "attraction", place.OSMTags["tourism"])
			assert.Equal(t, "yes", place.OSMTags["wheelchair"])
			return
		}
	}
	t.Fatal("Cầu Thê Húc is missing from the seed")
}

// Integration test on the migrated database (TEST_DATABASE_URL), like internal/repository.
func TestSeedIsIdempotentAndMatchesTheSource(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, dsn, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })

	state, err := seed.Read(seedFile, moneyUnitVND)
	require.NoError(t, err)
	require.Len(t, state.Places, placesInSeed)
	source := sourcePlaces(t, state)

	// Every assertion below is about what the import writes, so start from no rows:
	// the tests share one database.
	require.NoError(t, deleteSeededPlaces(t, db, state))

	importer := seed.NewImporter(db)
	changed, err := importer.Import(ctx, state)
	require.NoError(t, err)
	assert.Equal(t, placesInSeed, changed, "a first import writes every row")

	changed, err = importer.Import(ctx, state)
	require.NoError(t, err)
	assert.Zero(t, changed, "a second import changes nothing")

	rows := readBack(t, db, state)
	require.Len(t, rows, placesInSeed, "importing twice leaves one row per OSM id")

	for _, place := range state.Places {
		original, ok := source[place.OSMID]
		require.True(t, ok, "the source has no place with OSM id %d", place.OSMID)
		row, ok := rows[place.RefID]
		require.True(t, ok, "missing row for %s", original.Name)

		require.NotNil(t, row.Cost)
		assert.Equal(t, int64(original.Fee*float64(moneyUnitVND)), *row.Cost, "fee of %s", original.Name)
		require.NotNil(t, row.VisitMin)
		assert.Equal(t, max(original.Duration, 1), *row.VisitMin, "duration of %s", original.Name)

		var spans []seed.Span
		require.NoError(t, json.Unmarshal([]byte(row.OpeningHours), &spans), original.Name)
		require.Len(t, spans, len(original.Windows["1"]), "windows of %s", original.Name)
		for index, window := range original.Windows["1"] {
			assert.Equal(t, window[0], spans[index].OpenMinute, "window open of %s", original.Name)
			assert.Equal(t, window[1], spans[index].CloseMinute, "window close of %s", original.Name)
		}

		assert.InDelta(t, original.Lat, row.Lat, 1e-9, "latitude of %s", original.Name)
		assert.InDelta(t, original.Lon, row.Lon, 1e-9, "longitude of %s", original.Name)
		var tags map[string]any
		require.NoError(t, json.Unmarshal([]byte(row.OSMTags), &tags))
		assert.Equal(t, original.Meta.OSMType, tags["osm_type"], original.Name)
		assert.Equal(t, float64(original.Meta.OSMID), tags["osm_id"], original.Name)
		if key, value, ok := strings.Cut(original.Meta.CategoryRaw, "="); ok {
			assert.Equal(t, value, tags[key], original.Name)
		}
		if original.Meta.OSMWheelchair != "" {
			assert.Equal(t, original.Meta.OSMWheelchair, tags["wheelchair"], original.Name)
		}
		assert.Equal(t, state.Provenance.License, place.ODbLLicense)
		assert.Equal(t, "https://opendatacommons.org/licenses/odbl/1-0/", place.ODbLLicenseURL)
	}
}

// A place whose OSM id is already stored is updated, never duplicated.
func TestSeedUpdatesAChangedPlaceInPlace(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, dsn, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })

	state, err := seed.Read(seedFile, moneyUnitVND)
	require.NoError(t, err)
	require.NoError(t, deleteSeededPlaces(t, db, state))
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state)
	require.NoError(t, err)

	corrected := state
	corrected.Places = append([]seed.Place(nil), state.Places...)
	corrected.Places[1].Name = corrected.Places[1].Name + " (đổi tên)"
	corrected.Places[1].CostVND = 123000
	changed, err := importer.Import(ctx, corrected)
	require.NoError(t, err)
	assert.Equal(t, 1, changed, "only the corrected place is written")

	rows := readBack(t, db, state)
	require.Len(t, rows, placesInSeed)
	assert.Equal(t, corrected.Places[1].Name, rows[corrected.Places[1].RefID].Name)
}

// A coordinates-only correction must reach the row: the upsert's comparison has to
// include the location it overwrites, or the fix is silently dropped.
func TestSeedWritesACoordinatesOnlyCorrection(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, dsn, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })

	state, err := seed.Read(seedFile, moneyUnitVND)
	require.NoError(t, err)
	require.NoError(t, deleteSeededPlaces(t, db, state))
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state)
	require.NoError(t, err)

	corrected := state
	corrected.Places = append([]seed.Place(nil), state.Places...)
	corrected.Places[1].Lat += 0.0005
	corrected.Places[1].Lon -= 0.0005
	changed, err := importer.Import(ctx, corrected)
	require.NoError(t, err)
	assert.Equal(t, 1, changed, "a moved place is written")

	row := readBack(t, db, state)[corrected.Places[1].RefID]
	assert.InDelta(t, corrected.Places[1].Lat, row.Lat, 1e-9, "latitude follows the correction")
	assert.InDelta(t, corrected.Places[1].Lon, row.Lon, 1e-9, "longitude follows the correction")
}

// deleteSeededPlaces removes the rows this file's states describe, so a test can assert
// a real first import.
func deleteSeededPlaces(t *testing.T, db *gorm.DB, states ...seed.State) error {
	t.Helper()
	refIDs := make([]string, 0, len(states)*placesInSeed)
	for _, state := range states {
		for _, place := range state.Places {
			refIDs = append(refIDs, place.RefID)
		}
	}
	if err := db.Exec(`DELETE FROM places WHERE ref_id IN ?`, refIDs).Error; err != nil {
		return err
	}
	return db.Exec(`DELETE FROM reference_objects WHERE ref_id IN ?`, refIDs).Error
}

func readBack(t *testing.T, db *gorm.DB, state seed.State) map[string]seededRow {
	t.Helper()
	rows := make(map[string]seededRow, len(state.Places))
	var found []seededRow
	require.NoError(t, db.Raw(`
		SELECT ref_id, name, opening_hours::text AS opening_hours, osm_tags::text AS osm_tags,
		       cost, visit_duration_min AS visit_min,
		       ST_Y(location::geometry) AS lat, ST_X(location::geometry) AS lon
		FROM places`).Scan(&found).Error)
	for _, row := range found {
		rows[row.RefID] = row
	}
	return rows
}

type sourcePlace struct {
	Name     string             `json:"name"`
	Fee      float64            `json:"fee"`
	Duration int                `json:"duration"`
	Lat      float64            `json:"lat"`
	Lon      float64            `json:"lon"`
	Windows  map[string][][]int `json:"windows"`
	Meta     struct {
		OSMType       string `json:"osm_type"`
		OSMID         int64  `json:"osm_id"`
		CategoryRaw   string `json:"category_raw"`
		OSMWheelchair string `json:"osm_wheelchair"`
	} `json:"meta"`
}

func sourcePlaces(t *testing.T, state seed.State) map[int64]sourcePlace {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(seedFile))
	require.NoError(t, err)
	var document struct {
		Places []sourcePlace `json:"places"`
	}
	require.NoError(t, json.Unmarshal(raw, &document))
	byOSMID := make(map[int64]sourcePlace, len(document.Places))
	for _, place := range document.Places {
		byOSMID[place.Meta.OSMID] = place
	}
	require.Len(t, byOSMID, len(state.Places), "the source file and the read state agree")
	return byOSMID
}
