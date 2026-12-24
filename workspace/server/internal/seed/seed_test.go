package seed_test

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
	"github.com/bibimoni/travel-planner/workspace/server/internal/seed"
)

const (
	dataDir        = "../../../seed/places"
	activitiesCSV  = "../../../seed/compendium/activities.csv"
	countPlaces    = 142
	countHotels    = 15
	countHeldBack  = 39
	countActivePoi = 101
	wholeTableRows = 1111
)

func testContext(t *testing.T) (context.Context, *gorm.DB) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	schema := "seed_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize())
	require.NoError(t, err)
	require.NoError(t, admin.Close(ctx))
	t.Cleanup(func() {
		admin, err := pgx.Connect(context.Background(), dsn)
		require.NoError(t, err)
		_, err = admin.Exec(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
		require.NoError(t, err)
		require.NoError(t, admin.Close(context.Background()))
	})
	isolated := withSearchPath(t, dsn, schema+",public")
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	migration, err := migrate.New((&url.URL{Scheme: "file", Path: migrations}).String(), isolated)
	require.NoError(t, err)
	require.NoError(t, migration.Up())
	_, _ = migration.Close()
	db, err := database.NewPostgres(ctx, isolated, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	return ctx, db
}

func withSearchPath(t *testing.T, rawDSN, searchPath string) string {
	t.Helper()
	parsed, err := url.Parse(rawDSN)
	require.NoError(t, err)
	query := parsed.Query()
	query.Set("search_path", searchPath)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func shippedPlaces(t *testing.T) config.Places {
	t.Helper()
	configPath, err := filepath.Abs("../../../config/api/config.yaml")
	require.NoError(t, err)
	workerConfig, err := filepath.Abs("../../../config/worker/config.yaml")
	require.NoError(t, err)
	t.Setenv("HARMOTREK_DATABASE__URL", "postgres://unused")
	t.Setenv("HARMOTREK_PLANS__WORKER_CONFIG_PATH", workerConfig)
	cfg, err := config.Load(configPath, "missing.env")
	require.NoError(t, err)
	return cfg.Places
}

func shippedOptions(t *testing.T, apply bool) seed.ImportOptions {
	t.Helper()
	places := shippedPlaces(t)
	return seed.ImportOptions{Apply: apply, ActivityRules: places.ActivityRules, LegacyDestinationRadiusKM: places.LegacyDestinationRadiusKM}
}

func TestReadKeepsRealFactsAndActivityTable(t *testing.T) {
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	assert.Len(t, state.Destinations, 3)
	assert.Len(t, state.Places, countPlaces)
	assert.Len(t, state.Hotels, countHotels)
	assert.NotEmpty(t, state.AIActivities)

	byName := map[string]seed.Place{}
	for _, place := range state.Places {
		byName[place.Name] = place
	}
	require.Contains(t, byName, "Cầu Thê Húc")
	assert.Equal(t, "attraction", byName["Cầu Thê Húc"].OSMTags["tourism"])
	assert.NotEmpty(t, byName["Cầu Thê Húc"].Wikidata)
	for _, held := range []string{"fpt", "Voi", "Cầu"} {
		place, ok := byName[held]
		require.True(t, ok, held)
		assert.Empty(t, place.Hours.Spans, "%s has no invented opening hours", held)
		assert.Nil(t, place.Fee.AmountVND, "%s has no invented fee", held)
	}
	assert.Equal(t, "https://dinhdoclap.gov.vn", byName["Dinh Độc Lập"].Website)
	dinh := byName["Dinh Độc Lập"]
	assert.Equal(t, "prepared", dinh.Hours.State)
	assert.Equal(t, "2026-12-23", dinh.Hours.CheckedOn)
	assert.Len(t, dinh.Hours.Spans[6], 1, "Dinh opens on Sunday too")
	assert.Equal(t, 80000, int(*dinh.Fee.AmountVND))
	for _, place := range state.Places {
		if place.Name != "Bảo tàng Hồ Chí Minh" {
			continue
		}
		switch place.Destination {
		case "Hà Nội":
			assert.Equal(t, "prepared", place.Hours.State)
			assert.Equal(t, "prepared", place.Fee.State)
			assert.Equal(t, 0, int(*place.Fee.AmountVND), "Vietnamese adults enter free")
		case "TP. Hồ Chí Minh":
			assert.Equal(t, "unknown", place.Hours.State, "Bến Nhà Rồng is temporarily closed, no visitor hours")
			assert.Equal(t, "unknown", place.Fee.State)
			assert.NotEmpty(t, place.Hours.Source)
		case "Đà Nẵng":
			assert.Equal(t, "prepared", place.Hours.State, "the Quân khu 5 branch has its own hours")
			assert.Equal(t, "unknown", place.Fee.State)
			assert.Equal(t, "https://baotanghochiminh.vn/bao-tang-ho-chi-minh-chi-nhanh-quan-khu-5.htm", place.Hours.Source)
		}
	}
	daNangMuseum := byName["Bảo tàng Đà Nẵng"]
	assert.False(t, daNangMuseum.HeldBack, "an official prepared source is a source")
	assert.Equal(t, "prepared", daNangMuseum.Hours.State)
	museum := byName["Bảo tàng Hà Nội"]
	assert.Empty(t, museum.Hours.Spans[0], "Bảo tàng Hà Nội is closed on Monday")

	var revolution, parkActive, parkHeld int
	for _, place := range state.Places {
		switch place.Name {
		case "Bảo tàng Cách mạng Việt Nam":
			revolution++
		case "Bảo tàng Lịch sử Quốc gia Việt Nam":
			assert.False(t, place.HeldBack)
		case "Công viên Bến Bạch Đằng":
			if place.HeldBack {
				parkHeld++
				assert.NotEmpty(t, place.HoldBackReason)
			} else {
				parkActive++
			}
		}
	}
	assert.Equal(t, 1, revolution, "the second museum row carries its source name")
	assert.Equal(t, 1, parkActive)
	assert.Equal(t, 1, parkHeld, "the duplicate park row is held back with its reason")

	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	assert.Len(t, activities, wholeTableRows)
	byCode := map[string]seed.Activity{}
	for _, activity := range activities {
		byCode[activity.Code] = activity
	}
	assert.InDelta(t, 3.5, byCode["09106"].MET, 1e-9)
	assert.InDelta(t, 12.8, byCode["19144"].MET, 1e-9)
	assert.True(t, byCode["09106"].Estimated)
}

func TestTemporarilyClosedVenuesImportClosed(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	_, err = seed.NewImporter(db).Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	closed := map[string]bool{}
	for _, name := range []string{"Bảo tàng Hồ Chí Minh", "Nhà thờ Đức Bà Sài Gòn"} {
		var placeID, status string
		require.NoError(t, db.Raw(`SELECT place_id, operating_status::text FROM places
			WHERE destination_id = (SELECT destination_id FROM destinations WHERE name = 'TP. Hồ Chí Minh')
			AND name = ?`, name).Row().Scan(&placeID, &status))
		assert.Equal(t, "closed", status, "%s is temporarily closed on its official page", name)
		closed[placeID] = true
	}
	catalog, err := repository.NewPlaceRepository(db).List(ctx)
	require.NoError(t, err)
	for _, row := range catalog {
		assert.False(t, closed[row.PlaceID], "a closed venue is in no plan or search: %s", row.Name)
	}
}

func TestImportPreviewWritesNothingAndApplyIsIdempotent(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)

	preview, err := importer.Import(ctx, state, activities, shippedOptions(t, false))
	require.NoError(t, err)
	assert.False(t, preview.Applied)
	assert.Len(t, preview.Added, countPlaces+countHotels)
	assert.Len(t, preview.HeldBack, countHeldBack)
	assert.Empty(t, preview.MissingActivities)
	assert.Equal(t, wholeTableRows, preview.ActivitiesLoaded)
	for _, table := range []string{"places", "activities", "destinations", "place_activities"} {
		var count int64
		require.NoError(t, db.Raw("SELECT count(*) FROM "+table).Scan(&count).Error)
		assert.Zero(t, count, "preview must not write %s", table)
	}

	applied, err := importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.True(t, applied.Applied)
	assert.Len(t, applied.Added, countPlaces+countHotels)
	assert.Len(t, applied.HeldBack, countHeldBack)
	assert.Equal(t, wholeTableRows, applied.ActivitiesLoaded)

	var activePois, heldBack, hotels int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM places WHERE is_base = false AND held_back = false AND operating_status = 'active'`).Scan(&activePois).Error)
	require.NoError(t, db.Raw(`SELECT count(*) FROM places WHERE held_back = true`).Scan(&heldBack).Error)
	require.NoError(t, db.Raw(`SELECT count(*) FROM places WHERE is_base = true`).Scan(&hotels).Error)
	assert.Equal(t, int64(countActivePoi), activePois)
	assert.Equal(t, int64(countHeldBack), heldBack)
	assert.Equal(t, int64(countHotels), hotels)
	var activityRows int64
	require.NoError(t, db.Raw("SELECT count(*) FROM activities").Scan(&activityRows).Error)
	assert.Equal(t, int64(wholeTableRows), activityRows)

	var held int
	require.NoError(t, db.Raw(`SELECT count(*) FROM places WHERE name IN ('fpt','Voi','Cầu') AND held_back`).Scan(&held).Error)
	assert.Equal(t, 3, held)

	for _, name := range []string{"fpt", "Cầu Thê Húc"} {
		var row struct {
			HeldBack bool
			Fee      *int64
			Windows  int
		}
		require.NoError(t, db.Raw(`SELECT held_back, cost AS fee,
			(SELECT count(*) FROM place_opening_windows w WHERE w.place_id = places.place_id) AS windows
			FROM places WHERE name = ? LIMIT 1`, name).Scan(&row).Error)
		if name == "fpt" {
			assert.True(t, row.HeldBack)
		}
		assert.Nil(t, row.Fee, "%s has no invented fee", name)
		assert.Zero(t, row.Windows, "%s has no invented hours", name)
	}

	second, err := importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.Empty(t, second.Added)
	assert.Empty(t, second.Changed)
	assert.Empty(t, second.Removed)
	assert.Zero(t, second.ActivitiesLoaded)
	var placesAfter int64
	require.NoError(t, db.Raw("SELECT count(*) FROM places").Scan(&placesAfter).Error)
	assert.Equal(t, int64(countPlaces+countHotels), placesAfter)
}

func TestActivitiesComeFromRulesThenAIWithOrigin(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	_, err = seed.NewImporter(db).Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)

	var museum struct {
		Code         string
		Minutes      int
		Origin       string
		NearestMatch bool
	}
	require.NoError(t, db.Raw(`SELECT a.activity_code AS code, a.minutes, a.origin, a.nearest_match
		FROM place_activities a JOIN places p USING (place_id)
		WHERE p.name = 'Bảo tàng Phụ nữ Việt Nam'`).Scan(&museum).Error)
	assert.Equal(t, "09106", museum.Code)
	assert.Equal(t, 60, museum.Minutes)
	assert.Equal(t, "rule", museum.Origin)
	assert.True(t, museum.NearestMatch, "the nearest entry is marked as such")

	var attraction struct {
		Code   string
		Origin string
	}
	require.NoError(t, db.Raw(`SELECT a.activity_code AS code, a.origin
		FROM place_activities a JOIN places p USING (place_id)
		WHERE p.name = 'Đoan Môn'`).Scan(&attraction).Error)
	assert.Equal(t, "09106", attraction.Code)
	assert.Equal(t, "ai", attraction.Origin, "kind attraction is chosen by the AI and marked")
}

func TestImportStopsWhenActivityRowDiffers(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	var before int64
	require.NoError(t, db.Raw("SELECT count(*) FROM places WHERE held_back = false").Scan(&before).Error)
	require.NoError(t, db.Exec("UPDATE activities SET met = met + 1 WHERE code = '09106'").Error)

	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "09106")
	assert.Contains(t, err.Error(), "differs from the file")
	var after int64
	require.NoError(t, db.Raw("SELECT count(*) FROM places WHERE held_back = false").Scan(&after).Error)
	assert.Equal(t, before, after, "the import stops before changing places")
}

func TestConfirmedValuesSurviveImportAndUnknownCodeIsRefused(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)

	placeID := placeIDNamed(t, db, "Bảo tàng Phụ nữ Việt Nam")
	require.NoError(t, db.Exec(`UPDATE places SET hours_state = 'confirmed', hours_source = 'team', hours_checked_on = '2026-12-23',
		fee_state = 'confirmed', fee_source = 'team', fee_checked_on = '2026-12-23', cost = 123000 WHERE place_id = ?`, placeID).Error)
	require.NoError(t, db.Exec(`DELETE FROM place_opening_windows WHERE place_id = ?`, placeID).Error)
	require.NoError(t, db.Exec(`INSERT INTO place_opening_windows (place_id, weekday, open_minute, close_minute) VALUES (?, 0, 500, 600)`, placeID).Error)
	require.NoError(t, db.Exec(`DELETE FROM place_activities WHERE place_id = ?`, placeID).Error)
	require.NoError(t, db.Exec(`INSERT INTO place_activities (place_id, activity_code, minutes, origin, nearest_match)
		VALUES (?, '17190', 15, 'confirmed', false)`, placeID).Error)

	report, err := importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.NotContains(t, report.Changed, "Bảo tàng Phụ nữ Việt Nam")

	var kept struct {
		HoursState string
		FeeState   string
		Cost       int64
		Windows    int
		Code       string
		Minutes    int
		Origin     string
	}
	require.NoError(t, db.Raw(`SELECT hours_state, fee_state, cost,
		(SELECT count(*) FROM place_opening_windows WHERE place_id = ?) AS windows
		FROM places WHERE place_id = ?`, placeID, placeID).Scan(&kept).Error)
	assert.Equal(t, "confirmed", kept.HoursState)
	assert.Equal(t, "confirmed", kept.FeeState)
	assert.Equal(t, int64(123000), kept.Cost)
	assert.Equal(t, 1, kept.Windows)
	require.NoError(t, db.Raw(`SELECT activity_code AS code, minutes, origin FROM place_activities WHERE place_id = ?`, placeID).
		Scan(&kept).Error)
	assert.Equal(t, "17190", kept.Code)
	assert.Equal(t, 15, kept.Minutes)
	assert.Equal(t, "confirmed", kept.Origin)

	broken := state
	broken.AIActivities = map[string][]seed.ActivityChoice{}
	for key, value := range state.AIActivities {
		broken.AIActivities[key] = value
	}
	for key, picks := range broken.AIActivities {
		if len(picks) > 0 {
			broken.AIActivities[key] = []seed.ActivityChoice{{Code: "99999", Minutes: 30}}
			break
		}
	}
	_, err = importer.Import(ctx, broken, activities, shippedOptions(t, true))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "99999")
	assert.Contains(t, err.Error(), "not in the table")

	// A held-back place a person confirmed is not held back again.
	require.NoError(t, db.Exec(`UPDATE places SET held_back = false, verification_status = 'verified'
		WHERE name = 'fpt'`).Error)
	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	var held bool
	require.NoError(t, db.Raw(`SELECT held_back FROM places WHERE name = 'fpt'`).Scan(&held).Error)
	assert.False(t, held, "a person's confirmation is not overwritten")
}

func placeIDNamed(t *testing.T, db *gorm.DB, name string) string {
	t.Helper()
	var id string
	require.NoError(t, db.Raw("SELECT place_id FROM places WHERE name = ? LIMIT 1", name).Scan(&id).Error)
	require.NotEmpty(t, id, name)
	return id
}

func TestHeldBackPlaceIsAbsentFromTheCatalogUntilConfirmed(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	_, err = seed.NewImporter(db).Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	catalog, err := repository.NewPlaceRepository(db).List(ctx)
	require.NoError(t, err)
	names := map[string]bool{}
	for _, row := range catalog {
		names[row.Name] = true
	}
	for _, hidden := range []string{"fpt", "Voi", "Cầu"} {
		assert.False(t, names[hidden], "held-back %s must be in no plan and no search", hidden)
	}
	assert.Len(t, catalog, countActivePoi+countHotels)
	require.NoError(t, db.Exec(`UPDATE places SET held_back = false, verification_status = 'verified' WHERE name = 'fpt'`).Error)
	catalog, err = repository.NewPlaceRepository(db).List(ctx)
	require.NoError(t, err)
	found := false
	for _, row := range catalog {
		found = found || row.Name == "fpt"
	}
	assert.True(t, found, "a person's confirmation lets the place into the catalog")
}

func TestMigrationRemovesInventedValuesAndKeepsEnteredRows(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	schema := "seed_mig_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize())
	require.NoError(t, err)
	require.NoError(t, admin.Close(ctx))
	t.Cleanup(func() {
		admin, err := pgx.Connect(context.Background(), dsn)
		require.NoError(t, err)
		_, err = admin.Exec(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
		require.NoError(t, err)
		require.NoError(t, admin.Close(context.Background()))
	})
	isolated := withSearchPath(t, dsn, schema+",public")
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	migration, err := migrate.New((&url.URL{Scheme: "file", Path: migrations}).String(), isolated)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = migration.Close() })
	require.NoError(t, migration.Migrate(13))
	db, err := database.NewPostgres(ctx, isolated, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })

	var seededRef, placedRef, seededID, placedID string
	require.NoError(t, db.Raw(`INSERT INTO reference_objects (ref_id) VALUES (gen_random_uuid()) RETURNING ref_id`).Scan(&seededRef).Error)
	require.NoError(t, db.Raw(`INSERT INTO places (ref_id, name, location, opening_hours, cost, visit_duration_min, osm_tags)
		VALUES (?, 'Old seeded', ST_SetSRID(ST_MakePoint(105.85, 21.03), 4326)::geography,
		'[{"open_minute":480,"close_minute":600}]'::jsonb, 40000, 45,
		'{"source_instance_id":"old","capacity":4,"fee_kind":"per_person","is_base":false}'::jsonb)
		RETURNING place_id`, seededRef).Scan(&seededID).Error)
	require.NoError(t, db.Exec(`INSERT INTO place_revisions (place_id, revision_no, changes) VALUES (?, 1, '{"note":"kept"}'::jsonb)`, seededID).Error)
	require.NoError(t, db.Raw(`INSERT INTO reference_objects (ref_id) VALUES (gen_random_uuid()) RETURNING ref_id`).Scan(&placedRef).Error)
	require.NoError(t, db.Raw(`INSERT INTO places (ref_id, name, location, cost, osm_tags, opening_hours, visit_duration_min)
		VALUES (?, 'Person entered', ST_SetSRID(ST_MakePoint(105.86, 21.04), 4326)::geography, 50000, '{}'::jsonb,
		'[{"open_minute":480,"close_minute":600}]'::jsonb, 45)
		RETURNING place_id`, placedRef).Scan(&placedID).Error)
	var itineraryID string
	require.NoError(t, db.Raw(`INSERT INTO itineraries (type) VALUES ('plan') RETURNING itinerary_id`).Scan(&itineraryID).Error)
	require.NoError(t, db.Exec(`INSERT INTO itinerary_items (itinerary_id, day_no, seq_no, place_id)
		VALUES (?, 1, 1, ?), (?, 1, 2, ?)`, itineraryID, seededID, itineraryID, placedID).Error)

	require.NoError(t, migration.Up())
	var seededHU, seededFU, placedHU, placedFU bool
	require.NoError(t, db.Raw(`SELECT hours_unknown, fee_unknown FROM itinerary_items
		WHERE itinerary_id = ? AND place_id = ?`, itineraryID, seededID).Row().Scan(&seededHU, &seededFU))
	assert.True(t, seededHU, "an old plan on a place whose invented hours were cleared is marked unknown")
	assert.True(t, seededFU, "an old plan on a place whose invented fee was cleared is marked unknown")
	require.NoError(t, db.Raw(`SELECT hours_unknown, fee_unknown FROM itinerary_items
		WHERE itinerary_id = ? AND place_id = ?`, itineraryID, placedID).Row().Scan(&placedHU, &placedFU))
	assert.False(t, placedHU, "a person-entered hours value is known")
	assert.False(t, placedFU, "a person-entered fee is known")

	var seeded struct {
		Name         string
		Cost         *int64
		SeedImported bool
		OSMTags      string
	}
	require.NoError(t, db.Raw(`SELECT name, cost, seed_imported, osm_tags::text AS osm_tags FROM places WHERE place_id = ?`, seededID).Scan(&seeded).Error)
	assert.Equal(t, "Old seeded", seeded.Name)
	assert.Nil(t, seeded.Cost, "the invented fee is gone")
	assert.True(t, seeded.SeedImported)
	assert.NotContains(t, seeded.OSMTags, "capacity")
	assert.Equal(t, int64(1), countRows(t, db, `SELECT count(*) FROM place_revisions WHERE place_id = ?`, seededID))
	var placedCost int64
	var placedDuration int
	require.NoError(t, db.Raw(`SELECT cost, visit_duration_min FROM places WHERE place_id = ?`, placedID).
		Row().Scan(&placedCost, &placedDuration))
	assert.Equal(t, int64(50000), placedCost, "a person's own place keeps its data")
	assert.Equal(t, 45, placedDuration, "a person-entered dwell time is preserved")
	var placedFeeState, placedFeeSource string
	var placedFeeChecked *time.Time
	require.NoError(t, db.Raw(`SELECT fee_state, fee_source, fee_checked_on FROM places WHERE place_id = ?`, placedID).
		Row().Scan(&placedFeeState, &placedFeeSource, &placedFeeChecked))
	assert.Equal(t, "confirmed", placedFeeState, "a person-entered fee is confirmed, not unknown")
	assert.NotEmpty(t, placedFeeSource)
	assert.NotNil(t, placedFeeChecked)
	var placedWindows int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM place_opening_windows WHERE place_id = ?`, placedID).Scan(&placedWindows).Error)
	assert.Equal(t, int64(7), placedWindows, "person-entered hours move to every weekday")
	var hoursState string
	require.NoError(t, db.Raw(`SELECT hours_state FROM places WHERE place_id = ?`, placedID).Scan(&hoursState).Error)
	assert.Equal(t, "confirmed", hoursState, "person hours are not overwritten by a later import")
	var oldColumns int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM information_schema.columns
		WHERE table_schema = ? AND table_name = 'places' AND column_name = 'opening_hours'`, schema).Scan(&oldColumns).Error)
	assert.Zero(t, oldColumns, "the old JSON hours column is gone")
	assert.NotContains(t, seeded.OSMTags, "fee_kind")
	assert.NotContains(t, seeded.OSMTags, "is_base")

	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)
	preview, err := importer.Import(ctx, state, activities, shippedOptions(t, false))
	require.NoError(t, err)
	assert.NotEmpty(t, preview.Added, "a migrated old-seed database needs the new catalog")
	assert.Equal(t, int64(2), countRows(t, db, `SELECT count(*) FROM places`), "preview writes nothing")
	applied, err := importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.NotEmpty(t, applied.Added)
	assert.Equal(t, int64(1), countRows(t, db, `SELECT count(*) FROM places WHERE name = 'Person entered'`),
		"the import never deletes a person-entered place")
	second, err := importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.Empty(t, second.Added)
	assert.Empty(t, second.Changed)
	assert.Empty(t, second.Removed)
}

func TestMigrationDownCopiesSharedHoursBackAndUpAgain(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	schema := "seed_down_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize())
	require.NoError(t, err)
	require.NoError(t, admin.Close(ctx))
	t.Cleanup(func() {
		admin, err := pgx.Connect(context.Background(), dsn)
		require.NoError(t, err)
		_, err = admin.Exec(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
		require.NoError(t, err)
		require.NoError(t, admin.Close(context.Background()))
	})
	isolated := withSearchPath(t, dsn, schema+",public")
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	migration, err := migrate.New((&url.URL{Scheme: "file", Path: migrations}).String(), isolated)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = migration.Close() })
	require.NoError(t, migration.Migrate(13))
	db, err := database.NewPostgres(ctx, isolated, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })

	var ref, placeID string
	require.NoError(t, db.Raw(`INSERT INTO reference_objects (ref_id) VALUES (gen_random_uuid()) RETURNING ref_id`).Scan(&ref).Error)
	require.NoError(t, db.Raw(`INSERT INTO places (ref_id, name, location, cost, osm_tags, opening_hours, visit_duration_min)
		VALUES (?, 'Person entered', ST_SetSRID(ST_MakePoint(105.86, 21.04), 4326)::geography, 50000, '{}'::jsonb,
		'[{"open_minute":480,"close_minute":600},{"open_minute":780,"close_minute":900}]'::jsonb, 45)
		RETURNING place_id`, ref).Scan(&placeID).Error)

	require.NoError(t, migration.Migrate(14))
	assert.Equal(t, int64(14), countRows(t, db, `SELECT count(*) FROM place_opening_windows WHERE place_id = ?`, placeID))

	// A place whose weekdays differ cannot fit the old one-list column: make one window
	// weekday-only and add a Monday-only window.
	require.NoError(t, db.Exec(`DELETE FROM place_opening_windows WHERE place_id = ? AND open_minute = 780 AND weekday IN (5, 6)`, placeID).Error)
	require.NoError(t, db.Exec(`INSERT INTO place_opening_windows (place_id, weekday, open_minute, close_minute) VALUES (?, 0, 1000, 1100)`, placeID).Error)

	require.NoError(t, migration.Steps(-1))
	var hours *string
	require.NoError(t, db.Raw(`SELECT opening_hours::text FROM places WHERE place_id = ?`, placeID).Scan(&hours).Error)
	require.NotNil(t, hours, "the shared daily window comes back")
	require.JSONEq(t, `[{"open_minute":480,"close_minute":600}]`, *hours,
		"only windows open every weekday are safe for the old single daily list")
	var oldCost int64
	var oldDuration int
	require.NoError(t, db.Raw(`SELECT cost, visit_duration_min FROM places WHERE place_id = ?`, placeID).Row().Scan(&oldCost, &oldDuration))
	assert.Equal(t, int64(50000), oldCost)
	assert.Equal(t, 45, oldDuration)

	require.NoError(t, migration.Up())
	assert.Equal(t, int64(7), countRows(t, db, `SELECT count(*) FROM place_opening_windows WHERE place_id = ? AND open_minute = 480 AND close_minute = 600`, placeID))
	assert.Equal(t, int64(0), countRows(t, db, `SELECT count(*) FROM place_opening_windows WHERE place_id = ? AND (open_minute <> 480 OR close_minute <> 600)`, placeID))
}

func TestPersonEditsSurviveImportAndNewDataStillApplies(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)

	museum := placeIDNamed(t, db, "Bảo tàng Hà Nội")
	var hcmMuseum string
	require.NoError(t, db.Raw(`SELECT p.place_id FROM places p JOIN destinations d USING (destination_id)
		WHERE d.name = 'TP. Hồ Chí Minh' AND p.name = 'Bảo tàng Hồ Chí Minh'`).Scan(&hcmMuseum).Error)
	heldPlace := placeIDNamed(t, db, "Chùa Trấn Quốc")
	fpt := placeIDNamed(t, db, "fpt")
	hoursPlace := placeIDNamed(t, db, "Bảo tàng Phụ nữ Việt Nam")
	feePlace := placeIDNamed(t, db, "Nhà tù Hỏa Lò")
	actPlace := placeIDNamed(t, db, "Đoan Môn")
	var hanoiHotel, hcmHotel string
	require.NoError(t, db.Raw(`SELECT hotel_place_id FROM destinations WHERE name = 'Hà Nội'`).Scan(&hanoiHotel).Error)
	require.NoError(t, db.Raw(`SELECT hotel_place_id FROM destinations WHERE name = 'TP. Hồ Chí Minh'`).Scan(&hcmHotel).Error)
	var hanoiHotelRef string
	require.NoError(t, db.Raw(`SELECT ref_id FROM places WHERE place_id = ?`, hanoiHotel).Scan(&hanoiHotelRef).Error)

	require.NoError(t, db.Exec(`UPDATE places SET operating_status = 'closed' WHERE place_id = ?`, museum).Error)
	require.NoError(t, db.Exec(`UPDATE places SET operating_status = 'active' WHERE place_id = ?`, hcmMuseum).Error)
	require.NoError(t, db.Exec(`UPDATE places SET held_back = true WHERE place_id = ?`, heldPlace).Error)
	require.NoError(t, db.Exec(`UPDATE places SET held_back = false WHERE place_id = ?`, fpt).Error)
	require.NoError(t, db.Exec(`UPDATE destinations SET hotel_place_id = ? WHERE name = 'Hà Nội'`, hcmHotel).Error)
	require.NoError(t, db.Exec(`UPDATE places SET hours_state = 'confirmed', hours_source = 'team',
		hours_checked_on = '2026-12-23' WHERE place_id = ?`, hoursPlace).Error)
	require.NoError(t, db.Exec(`DELETE FROM place_opening_windows WHERE place_id = ?`, hoursPlace).Error)
	require.NoError(t, db.Exec(`INSERT INTO place_opening_windows (place_id, weekday, open_minute, close_minute)
		VALUES (?, 0, 500, 600)`, hoursPlace).Error)
	require.NoError(t, db.Exec(`UPDATE places SET fee_state = 'confirmed', fee_source = 'team',
		fee_checked_on = '2026-12-23', cost = 123000 WHERE place_id = ?`, feePlace).Error)
	require.NoError(t, db.Exec(`DELETE FROM place_activities WHERE place_id = ?`, actPlace).Error)
	require.NoError(t, db.Exec(`INSERT INTO place_activities (place_id, activity_code, minutes, origin, nearest_match)
		VALUES (?, '17190', 15, 'confirmed', false)`, actPlace).Error)

	preview, err := importer.Import(ctx, state, activities, shippedOptions(t, false))
	require.NoError(t, err)
	assert.Contains(t, preview.KeptPersonValues, "Hà Nội (điểm đến): hotel_place_id")
	touched := []string{"Bảo tàng Hà Nội", "Bảo tàng Hồ Chí Minh", "Chùa Trấn Quốc", "fpt",
		"Bảo tàng Phụ nữ Việt Nam", "Nhà tù Hỏa Lò", "Đoan Môn"}
	for round := 1; round <= 2; round++ {
		report, err := importer.Import(ctx, state, activities, shippedOptions(t, true))
		require.NoError(t, err)
		for _, name := range touched {
			assert.NotContains(t, report.Changed, name, "round %d: a person's edit is not changed by the import", round)
		}
		var status string
		require.NoError(t, db.Raw(`SELECT operating_status::text FROM places WHERE place_id = ?`, museum).Scan(&status).Error)
		assert.Equal(t, "closed", status)
		require.NoError(t, db.Raw(`SELECT operating_status::text FROM places WHERE place_id = ?`, hcmMuseum).Scan(&status).Error)
		assert.Equal(t, "active", status)
		var held bool
		require.NoError(t, db.Raw(`SELECT held_back FROM places WHERE place_id = ?`, heldPlace).Scan(&held).Error)
		assert.True(t, held, "a person's held-back stays")
		require.NoError(t, db.Raw(`SELECT held_back FROM places WHERE place_id = ?`, fpt).Scan(&held).Error)
		assert.False(t, held, "a person's unheld place stays unheld even without verified")
		var hotel string
		require.NoError(t, db.Raw(`SELECT hotel_place_id FROM destinations WHERE name = 'Hà Nội'`).Scan(&hotel).Error)
		assert.Equal(t, hcmHotel, hotel, "a person's destination hotel stays")
		var hoursState, feeState string
		var cost int64
		var windows int64
		require.NoError(t, db.Raw(`SELECT hours_state, (SELECT count(*) FROM place_opening_windows WHERE place_id = ?) FROM places WHERE place_id = ?`,
			hoursPlace, hoursPlace).Row().Scan(&hoursState, &windows))
		assert.Equal(t, "confirmed", hoursState)
		assert.Equal(t, int64(1), windows)
		require.NoError(t, db.Raw(`SELECT fee_state, cost FROM places WHERE place_id = ?`, feePlace).Row().Scan(&feeState, &cost))
		assert.Equal(t, "confirmed", feeState)
		assert.Equal(t, int64(123000), cost)
		var code, origin string
		var minutes int
		require.NoError(t, db.Raw(`SELECT activity_code, minutes, origin FROM place_activities WHERE place_id = ?`, actPlace).
			Row().Scan(&code, &minutes, &origin))
		assert.Equal(t, []any{"17190", 15, "confirmed"}, []any{code, minutes, origin})
	}

	// Newer source data still closes, holds back and corrects untouched places.
	newer := state
	newer.Places = append([]seed.Place(nil), state.Places...)
	for i := range newer.Places {
		switch newer.Places[i].Name {
		case "Chùa Một Cột":
			newer.Places[i].OperatingStatus = "closed"
		case "Thảo Cầm Viên Sài Gòn":
			newer.Places[i].HeldBack = true
		case "Dinh Độc Lập":
			fee := newer.Places[i].Fee
			amount := int64(85000)
			fee.AmountVND = &amount
			newer.Places[i].Fee = fee
		}
	}
	newer.Destinations = append([]seed.Destination(nil), state.Destinations...)
	for i := range newer.Destinations {
		if newer.Destinations[i].Name == "TP. Hồ Chí Minh" {
			newer.Destinations[i].HotelRefID = hanoiHotelRef
		}
	}
	report, err := importer.Import(ctx, newer, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.Contains(t, report.Changed, "Chùa Một Cột")
	assert.Contains(t, report.Changed, "Thảo Cầm Viên Sài Gòn")
	assert.Contains(t, report.Changed, "Dinh Độc Lập")
	var status string
	require.NoError(t, db.Raw(`SELECT operating_status::text FROM places WHERE name = 'Chùa Một Cột'`).Scan(&status).Error)
	assert.Equal(t, "closed", status)
	var held bool
	require.NoError(t, db.Raw(`SELECT held_back FROM places WHERE name = 'Thảo Cầm Viên Sài Gòn'`).Scan(&held).Error)
	assert.True(t, held)
	var cost int64
	require.NoError(t, db.Raw(`SELECT cost FROM places WHERE name = 'Dinh Độc Lập'`).Scan(&cost).Error)
	assert.Equal(t, int64(85000), cost)
	var hcmHot string
	require.NoError(t, db.Raw(`SELECT hotel_place_id FROM destinations WHERE name = 'TP. Hồ Chí Minh'`).Scan(&hcmHot).Error)
	assert.Equal(t, hanoiHotel, hcmHot)
	report, err = importer.Import(ctx, newer, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.Empty(t, report.Changed)
	assert.Contains(t, report.KeptPersonValues, "Bảo tàng Hà Nội: operating_status")
	assert.Contains(t, report.KeptPersonValues, "fpt: held_back")
	assert.Contains(t, report.KeptPersonValues, "Hà Nội (điểm đến): hotel_place_id")
}

func TestPersonGroupEditsSurviveNewerDataForEveryFieldKind(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)

	hoursEdited := placeIDNamed(t, db, "Bảo tàng Phụ nữ Việt Nam")
	hoursControl := placeIDNamed(t, db, "Bảo tàng Hà Nội")
	feeEdited := placeIDNamed(t, db, "Nhà tù Hỏa Lò")
	feeControl := placeIDNamed(t, db, "Đoan Môn")
	locEdited := placeIDNamed(t, db, "Đền Ngọc Sơn")
	locControl := placeIDNamed(t, db, "Nhà thờ Lớn")
	heldEdited := placeIDNamed(t, db, "fpt")
	heldControl := placeIDNamed(t, db, "Chùa Một Cột")
	actEdited := placeIDNamed(t, db, "Bắc Bộ Phủ")
	actControl := placeIDNamed(t, db, "Nhà hát Lớn")
	siteEdited := placeIDNamed(t, db, "Phủ Chủ Tịch")
	siteControl := placeIDNamed(t, db, "Chùa Trấn Quốc")
	confirmPlace := placeIDNamed(t, db, "Dinh Độc Lập")
	confirmControl := placeIDNamed(t, db, "Bảo tàng Dân tộc học Việt Nam")
	confirmUnknown := placeIDNamed(t, db, "Bảo tàng Lịch sử Quân sự Việt Nam")
	categoryEdited := placeIDNamed(t, db, "Nhà thờ Tân Định")
	categoryControl := placeIDNamed(t, db, "Chợ Bến Thành")

	// A person edits only one member of each group (or confirms state only); the
	// untouched control beside each edited row stays import-owned.
	require.NoError(t, db.Exec(`UPDATE place_opening_windows SET open_minute = 500, close_minute = 550 WHERE place_id = ? AND weekday = 0`, hoursEdited).Error)
	require.NoError(t, db.Exec(`UPDATE places SET cost = 123000 WHERE place_id = ?`, feeEdited).Error)
	require.NoError(t, db.Exec(`UPDATE places SET location = ST_SetSRID(ST_MakePoint(ST_X(location::geometry), 10.5), 4326)::geography WHERE place_id = ?`, locEdited).Error)
	require.NoError(t, db.Exec(`UPDATE places SET held_back = false WHERE place_id = ?`, heldEdited).Error)
	require.NoError(t, db.Exec(`DELETE FROM place_activities WHERE place_id = ?`, actEdited).Error)
	require.NoError(t, db.Exec(`INSERT INTO place_activities (place_id, activity_code, minutes, origin, nearest_match)
		VALUES (?, '17190', 15, 'confirmed', false)`, actEdited).Error)
	require.NoError(t, db.Exec(`UPDATE places SET website = 'https://team.example' WHERE place_id = ?`, siteEdited).Error)
	require.NoError(t, db.Exec(`UPDATE places SET category = 'team-category' WHERE place_id = ?`, categoryEdited).Error)
	require.NoError(t, db.Exec(`UPDATE places SET hours_state = 'confirmed', fee_state = 'confirmed' WHERE place_id = ?`, confirmPlace).Error)
	require.NoError(t, db.Exec(`UPDATE places SET hours_state = 'confirmed', fee_state = 'confirmed' WHERE place_id = ?`, confirmUnknown).Error)

	newer := state
	newer.Places = append([]seed.Place(nil), state.Places...)
	newer.AIActivities = map[string][]seed.ActivityChoice{}
	for key, value := range state.AIActivities {
		newer.AIActivities[key] = append([]seed.ActivityChoice(nil), value...)
	}
	newerHours := func(p *seed.Place) {
		p.Hours.State = model.PlaceFactPrepared
		p.Hours.Source = "https://new.example/hours"
		p.Hours.CheckedOn = "2027-02-01"
		for day := range p.Hours.Spans {
			p.Hours.Spans[day] = []seed.Span{{OpenMinute: 600, CloseMinute: 660}}
		}
	}
	newerFee := func(p *seed.Place) {
		amount := int64(99000)
		p.Fee = seed.FeeFact{State: model.PlaceFactPrepared, Source: "https://new.example/fee", CheckedOn: "2027-02-01", AmountVND: &amount}
	}
	for i := range newer.Places {
		switch newer.Places[i].Name {
		case "Bảo tàng Phụ nữ Việt Nam", "Bảo tàng Hà Nội", "Dinh Độc Lập", "Bảo tàng Dân tộc học Việt Nam":
			newerHours(&newer.Places[i])
		}
		switch newer.Places[i].Name {
		case "Nhà tù Hỏa Lò", "Đoan Môn", "Dinh Độc Lập", "Bảo tàng Dân tộc học Việt Nam":
			newerFee(&newer.Places[i])
		}
		switch newer.Places[i].Name {
		case "Đền Ngọc Sơn", "Nhà thờ Lớn":
			newer.Places[i].Lat, newer.Places[i].Lon = 10.9, 106.9
		}
		switch newer.Places[i].Name {
		case "fpt":
			newer.Places[i].HeldBack = false
		case "Chùa Một Cột":
			newer.Places[i].HeldBack = true
		}
		switch newer.Places[i].Name {
		case "Phủ Chủ Tịch", "Chùa Trấn Quốc":
			newer.Places[i].Website = "https://new.example/site"
		case "Bảo tàng Lịch sử Quân sự Việt Nam":
			newer.Places[i].Hours = seed.HoursFact{State: model.PlaceFactUnknown}
			newer.Places[i].Fee = seed.FeeFact{State: model.PlaceFactUnknown}
		}
		if newer.Places[i].Name == "Nhà thờ Tân Định" || newer.Places[i].Name == "Chợ Bến Thành" {
			newer.Places[i].Category = "newer-category"
		}
	}
	newer.AIActivities["way/704153616"] = []seed.ActivityChoice{{Code: "17190", Minutes: 25}}
	newer.AIActivities["way/37933050"] = []seed.ActivityChoice{{Code: "17190", Minutes: 25}}

	for round := 1; round <= 2; round++ {
		report, err := importer.Import(ctx, newer, activities, shippedOptions(t, true))
		require.NoError(t, err, "round %d", round)
		if round == 1 {
			for _, name := range []string{"Bảo tàng Phụ nữ Việt Nam", "Nhà tù Hỏa Lò", "Đền Ngọc Sơn",
				"fpt", "Bắc Bộ Phủ", "Phủ Chủ Tịch", "Dinh Độc Lập"} {
				assert.NotContains(t, report.Changed, name, "person-owned place stays")
			}
			for _, name := range []string{"Bảo tàng Hà Nội", "Đoan Môn", "Nhà thờ Lớn", "Chùa Một Cột",
				"Nhà hát Lớn", "Chùa Trấn Quốc", "Bảo tàng Dân tộc học Việt Nam"} {
				assert.Contains(t, report.Changed, name, "untouched control takes newer data")
			}
		}

		var hoursState, hoursSource, hoursChecked string
		require.NoError(t, db.Raw(`SELECT hours_state, hours_source, hours_checked_on::text FROM places WHERE place_id = ?`, hoursEdited).Row().Scan(&hoursState, &hoursSource, &hoursChecked))
		assert.Equal(t, "prepared", hoursState)
		assert.Equal(t, "https://baotangphunu.org.vn/tham-quan/", hoursSource)
		assert.Equal(t, "2026-12-23", hoursChecked)
		var fakeWindows int64
		require.NoError(t, db.Raw(`SELECT count(*) FROM place_opening_windows WHERE place_id = ? AND open_minute = 600 AND close_minute = 660`, hoursEdited).Scan(&fakeWindows).Error)
		assert.Zero(t, fakeWindows, "round %d: a newer hours block does not replace an edited weekday", round)
		require.NoError(t, db.Raw(`SELECT count(*) FROM place_opening_windows WHERE place_id = ? AND open_minute = 500 AND close_minute = 550`, hoursEdited).Scan(&fakeWindows).Error)
		assert.Equal(t, int64(1), fakeWindows, "the person's edited weekday stays")
		require.NoError(t, db.Raw(`SELECT count(*) FROM place_opening_windows WHERE place_id = ? AND open_minute = 600 AND close_minute = 660`, hoursControl).Scan(&fakeWindows).Error)
		assert.Positive(t, fakeWindows, "control hours take newer data")

		var cost int64
		var feeState, feeSource, feeChecked string
		require.NoError(t, db.Raw(`SELECT cost, fee_state, fee_source, fee_checked_on::text FROM places WHERE place_id = ?`, feeEdited).Row().Scan(&cost, &feeState, &feeSource, &feeChecked))
		assert.Equal(t, []any{int64(123000), "prepared", "https://hoalo.vn/Home/Ve", "2026-12-23"}, []any{cost, feeState, feeSource, feeChecked})
		require.NoError(t, db.Raw(`SELECT cost, fee_state, fee_source, fee_checked_on::text FROM places WHERE place_id = ?`, feeControl).Row().Scan(&cost, &feeState, &feeSource, &feeChecked))
		assert.Equal(t, []any{int64(99000), "prepared", "https://new.example/fee", "2027-02-01"}, []any{cost, feeState, feeSource, feeChecked})

		var lat, lon float64
		require.NoError(t, db.Raw(`SELECT ST_Y(location::geometry), ST_X(location::geometry) FROM places WHERE place_id = ?`, locEdited).Row().Scan(&lat, &lon))
		assert.InDelta(t, 10.5, lat, 1e-6)
		originalLon := 105.8586174
		for _, place := range state.Places {
			if place.Name == "Đền Ngọc Sơn" {
				originalLon = place.Lon
			}
		}
		assert.InDelta(t, originalLon, lon, 1e-6, "round %d: moving latitude keeps longitude as the person left it", round)
		require.NoError(t, db.Raw(`SELECT ST_Y(location::geometry), ST_X(location::geometry) FROM places WHERE place_id = ?`, locControl).Row().Scan(&lat, &lon))
		assert.InDelta(t, 10.9, lat, 1e-6)
		assert.InDelta(t, 106.9, lon, 1e-6)

		var held bool
		var verification string
		require.NoError(t, db.Raw(`SELECT held_back, verification_status::text FROM places WHERE place_id = ?`, heldEdited).Row().Scan(&held, &verification))
		assert.Equal(t, []any{false, "unverified"}, []any{held, verification})
		require.NoError(t, db.Raw(`SELECT held_back, verification_status::text FROM places WHERE place_id = ?`, heldControl).Row().Scan(&held, &verification))
		assert.Equal(t, []any{true, "unverified"}, []any{held, verification})

		var code, origin string
		var minutes int
		require.NoError(t, db.Raw(`SELECT activity_code, minutes, origin FROM place_activities WHERE place_id = ?`, actEdited).Row().Scan(&code, &minutes, &origin))
		assert.Equal(t, []any{"17190", 15, "confirmed"}, []any{code, minutes, origin})
		require.NoError(t, db.Raw(`SELECT activity_code, minutes, origin FROM place_activities WHERE place_id = ?`, actControl).Row().Scan(&code, &minutes, &origin))
		assert.Equal(t, []any{"17190", 25, "ai"}, []any{code, minutes, origin})

		var website string
		require.NoError(t, db.Raw(`SELECT website FROM places WHERE place_id = ?`, siteEdited).Scan(&website).Error)
		assert.Equal(t, "https://team.example", website)
		require.NoError(t, db.Raw(`SELECT website FROM places WHERE place_id = ?`, siteControl).Scan(&website).Error)
		assert.Equal(t, "https://new.example/site", website)

		require.NoError(t, db.Raw(`SELECT cost, fee_state, fee_source, fee_checked_on::text FROM places WHERE place_id = ?`, confirmPlace).Row().Scan(&cost, &feeState, &feeSource, &feeChecked))
		assert.Equal(t, []any{int64(80000), "confirmed", "https://dinhdoclap.gov.vn/gio-tham-quan/", "2026-12-23"}, []any{cost, feeState, feeSource, feeChecked})
		require.NoError(t, db.Raw(`SELECT fee_state, cost FROM places WHERE place_id = ?`, confirmControl).Row().Scan(&feeState, &cost))
		assert.Equal(t, []any{"prepared", int64(99000)}, []any{feeState, cost})

		var category string
		require.NoError(t, db.Raw(`SELECT category FROM places WHERE place_id = ?`, categoryEdited).Scan(&category).Error)
		assert.Equal(t, "team-category", category)
		require.NoError(t, db.Raw(`SELECT category FROM places WHERE place_id = ?`, categoryControl).Scan(&category).Error)
		assert.Equal(t, "newer-category", category)

		var unknownHours, unknownHoursSource, unknownFee, unknownFeeSource string
		var unknownCost int64
		require.NoError(t, db.Raw(`SELECT hours_state, hours_source, fee_state, fee_source, cost FROM places WHERE place_id = ?`, confirmUnknown).
			Row().Scan(&unknownHours, &unknownHoursSource, &unknownFee, &unknownFeeSource, &unknownCost))
		assert.Equal(t, []any{"confirmed", "https://btlsqsvn.mod.gov.vn/api/v1/abouts/open_time?lang=vn",
			"confirmed", "https://btlsqsvn.mod.gov.vn/api/v1/ticket_types", int64(40000)},
			[]any{unknownHours, unknownHoursSource, unknownFee, unknownFeeSource, unknownCost},
			"a confirmed row stays whole when the newer file says unknown")
	}
}

// placeGroups lists what the import owns or leaves alone together, as the database stores it.
var placeGroups = map[string]string{
	"name": "name", "category": "category", "kind": "kind", "destination": "destination_id", "province": "province",
	"position": "ST_AsText(location)", "website": "website", "tags": "osm_tags", "status": "operating_status",
	"held back": "held_back, verification_status",
	"fee":       "cost, fee_state, fee_source, fee_checked_on",
	"hours": `hours_state, hours_source, hours_checked_on, (SELECT string_agg(concat_ws(' ', weekday, open_minute, close_minute), ',' ORDER BY weekday, open_minute)
		FROM place_opening_windows w WHERE w.place_id = p.place_id)`,
	"activities": `(SELECT string_agg(concat_ws(' ', activity_code, minutes, origin, nearest_match), ',' ORDER BY activity_code)
		FROM place_activities a WHERE a.place_id = p.place_id)`,
}

func storedGroups(t *testing.T, db *gorm.DB, refID string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for group, columns := range placeGroups {
		var value string
		require.NoError(t, db.Raw(`SELECT jsonb_build_array(`+columns+`)::text FROM places p WHERE ref_id = ?`, refID).Scan(&value).Error)
		out[group] = value
	}
	return out
}

// newerCatalog changes every imported value of every place.
func newerCatalog(state seed.State) seed.State {
	newer := state
	newer.Places = append([]seed.Place(nil), state.Places...)
	newer.AIActivities = map[string][]seed.ActivityChoice{}
	for i := range newer.Places {
		place := &newer.Places[i]
		amount := int64(99000)
		place.Name += " (mới)"
		place.Category, place.Kind, place.Province, place.Website = "newer", "newer", "Tỉnh mới", "https://new.example"
		place.OSMTags = map[string]string{"newer": "yes"}
		place.Lat, place.Lon = place.Lat+0.01, place.Lon+0.01
		place.Destination = map[bool]string{true: "Hà Nội", false: "Đà Nẵng"}[place.Destination == "Đà Nẵng"]
		place.HeldBack = !place.HeldBack
		place.OperatingStatus = map[bool]string{true: model.PlaceOperatingActive, false: model.PlaceOperatingClosed}[place.OperatingStatus == model.PlaceOperatingClosed]
		place.Fee = seed.FeeFact{State: model.PlaceFactPrepared, Source: "https://new.example/fee", CheckedOn: "2027-02-01", AmountVND: &amount}
		place.Hours = seed.HoursFact{State: model.PlaceFactPrepared, Source: "https://new.example/hours", CheckedOn: "2027-02-01"}
		for day := range place.Hours.Spans {
			place.Hours.Spans[day] = []seed.Span{{OpenMinute: 601, CloseMinute: 661}}
		}
		newer.AIActivities[place.OSMKey] = []seed.ActivityChoice{{Code: "17190", Minutes: 7}}
	}
	return newer
}

func TestOneEditedMemberKeepsItsWholeGroupAndOnlyThatGroup(t *testing.T) {
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)

	set := func(assignment string) string { return "UPDATE places SET " + assignment + " WHERE place_id = @id" }
	edits := []struct{ group, sql string }{
		{"name", set("name = 'team'")}, {"category", set("category = NULL")}, {"kind", set("kind = 'team'")},
		{"destination", set("destination_id = (SELECT destination_id FROM destinations WHERE name = 'TP. Hồ Chí Minh')")},
		{"province", set("province = 'team'")}, {"website", set("website = 'https://team.example'")},
		{"tags", set(`osm_tags = osm_tags || '{"team":"yes"}'`)}, {"status", set("operating_status = 'closed'")},
		{"position", set("location = ST_MakePoint(ST_X(location::geometry), 10.5)::geography")},
		{"position", set("location = ST_MakePoint(106.5, ST_Y(location::geometry))::geography")},
		{"held back", set("held_back = NOT held_back")},
		{"held back", set("verification_status = CASE verification_status WHEN 'verified' THEN 'unverified' ELSE 'verified' END::verification_status")},
		{"fee", set("cost = 1234")}, {"fee", set("fee_state = 'confirmed'")},
		{"fee", set("fee_source = 'team'")}, {"fee", set("fee_checked_on = '2026-12-24'")},
		{"hours", set("hours_state = 'confirmed'")}, {"hours", set("hours_source = 'team'")},
		{"hours", set("hours_checked_on = '2026-12-24'")},
		{"hours", "UPDATE place_opening_windows SET open_minute = 1 WHERE place_id = @id AND weekday = 2"},
		{"hours", "DELETE FROM place_opening_windows WHERE place_id = @id AND weekday = 2"},
		{"activities", "UPDATE place_activities SET minutes = minutes + 1 WHERE place_id = @id"},
		{"activities", "UPDATE place_activities SET origin = 'confirmed' WHERE place_id = @id"},
	}
	var rows []seed.Place
	for _, place := range state.Places {
		if place.Destination == "Hà Nội" && place.Hours.State == model.PlaceFactPrepared && place.Fee.State == model.PlaceFactPrepared {
			rows = append(rows, place)
		}
	}
	require.Greater(t, len(rows), 1)
	// Each edit runs on its own database, so one place with prepared hours and fee serves them all.
	target, control := rows[0], rows[1]
	for _, edit := range edits {
		t.Run(edit.group+": "+edit.sql, func(t *testing.T) {
			ctx, db := testContext(t)
			importer := seed.NewImporter(db)
			_, err := importer.Import(ctx, state, activities, shippedOptions(t, true))
			require.NoError(t, err)
			imported := storedGroups(t, db, target.RefID)
			var id string
			require.NoError(t, db.Raw(`SELECT place_id FROM places WHERE ref_id = ?`, target.RefID).Scan(&id).Error)
			require.NoError(t, db.Exec(edit.sql, map[string]any{"id": id}).Error)
			edited := storedGroups(t, db, target.RefID)
			require.NotEqual(t, imported[edit.group], edited[edit.group], "the edit does something")

			newer := newerCatalog(state)
			if edit.group == "status" { // only two values: the newer file must disagree with the person
				at := slices.IndexFunc(newer.Places, func(place seed.Place) bool { return place.RefID == target.RefID })
				newer.Places[at].OperatingStatus = target.OperatingStatus
			}
			untouched := storedGroups(t, db, control.RefID)
			for round := 1; round <= 2; round++ {
				report, err := importer.Import(ctx, newer, activities, shippedOptions(t, true))
				require.NoError(t, err)
				require.Empty(t, report.Failed)
				after, controlAfter := storedGroups(t, db, target.RefID), storedGroups(t, db, control.RefID)
				for group := range placeGroups {
					if group == edit.group {
						assert.Equal(t, edited[group], after[group], "round %d: %s stays as the person left it", round, group)
					} else {
						assert.NotEqual(t, edited[group], after[group], "round %d: %s takes the newer data", round, group)
					}
					assert.NotEqual(t, untouched[group], controlAfter[group], "round %d: an untouched place takes the newer %s", round, group)
				}
			}
		})
	}
}

func TestImportWaitsForAnEditInProgress(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	museum := placeIDNamed(t, db, "Bảo tàng Hà Nội")

	edit := db.Begin()
	require.NoError(t, edit.Error)
	defer edit.Rollback()
	require.NoError(t, edit.Exec(`UPDATE places SET website = 'https://team.example' WHERE place_id = ?`, museum).Error)
	done := make(chan error, 1)
	options := shippedOptions(t, true)
	go func() {
		_, err := importer.Import(ctx, newerCatalog(state), activities, options)
		done <- err
	}()
	require.Eventually(t, func() bool {
		var waiting int64
		return edit.Raw(`SELECT count(*) FROM pg_locks WHERE relation = 'places'::regclass AND NOT granted`).Scan(&waiting).Error == nil && waiting > 0
	}, 5*time.Second, 10*time.Millisecond, "the import waits for the person's edit")
	require.NoError(t, edit.Commit().Error)
	require.NoError(t, <-done)
	var website string
	require.NoError(t, db.Raw(`SELECT website FROM places WHERE place_id = ?`, museum).Scan(&website).Error)
	assert.Equal(t, "https://team.example", website)
}

func TestBadRowsOnInsertRemoveAndDestinationPathsAreContained(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)

	// A snapshot with a missing key keeps that field as the person left it.
	require.NoError(t, db.Exec(`UPDATE import_snapshots SET values = jsonb_set(values, '{values}',
		((values->'values') - 'website')) WHERE entity = 'place' AND entity_id = (SELECT place_id FROM places WHERE name = 'Phủ Chủ Tịch')`).Error)

	// A failing remove path closes the other removed place and reports the failed row.
	require.NoError(t, db.Exec(`CREATE OR REPLACE FUNCTION fail_close() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN IF OLD.name = 'Chùa Quán Sứ' THEN RAISE EXCEPTION 'bad close'; END IF; RETURN NEW; END $$`).Error)
	require.NoError(t, db.Exec(`CREATE TRIGGER fail_close BEFORE UPDATE ON places FOR EACH ROW EXECUTE FUNCTION fail_close()`).Error)
	removed := state
	removed.Places = nil
	for _, place := range state.Places {
		if place.Name != "Chùa Quán Sứ" && place.Name != "Đền Bạch Mã" {
			removed.Places = append(removed.Places, place)
		}
	}
	report, err := importer.Import(ctx, removed, activities, shippedOptions(t, true))
	require.NoError(t, err, "a failing close is contained")
	assert.Contains(t, report.Failed, "Chùa Quán Sứ: update place Chùa Quán Sứ: ERROR: bad close (SQLSTATE P0001)")
	assert.Contains(t, report.Removed, "Đền Bạch Mã")
	var status string
	require.NoError(t, db.Raw(`SELECT operating_status::text FROM places WHERE name = 'Chùa Quán Sứ'`).Scan(&status).Error)
	assert.Equal(t, "active", status)
	require.NoError(t, db.Raw(`SELECT operating_status::text FROM places WHERE name = 'Đền Bạch Mã'`).Scan(&status).Error)
	assert.Equal(t, "closed", status)
	require.NoError(t, db.Exec(`DROP TRIGGER fail_close ON places`).Error)

	// A failing destination update does not block the other destination update.
	require.NoError(t, db.Exec(`CREATE OR REPLACE FUNCTION fail_destination() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN IF OLD.name = 'Hà Nội' THEN RAISE EXCEPTION 'bad destination'; END IF; RETURN NEW; END $$`).Error)
	require.NoError(t, db.Exec(`CREATE TRIGGER fail_destination BEFORE UPDATE ON destinations FOR EACH ROW EXECUTE FUNCTION fail_destination()`).Error)
	moved := state
	moved.Destinations = append([]seed.Destination(nil), state.Destinations...)
	moved.Destinations[0].Province = "Hà Nội mới"
	moved.Destinations[1].Province = "TP.HCM mới"
	moved.Places = append([]seed.Place(nil), state.Places...)
	for i := range moved.Places {
		if moved.Places[i].Name == "Phủ Chủ Tịch" {
			moved.Places[i].Website = "https://new.example/site"
		}
	}
	report, err = importer.Import(ctx, moved, activities, shippedOptions(t, true))
	require.NoError(t, err, "a failing destination update is contained")
	assert.Contains(t, report.Failed, "Hà Nội (điểm đến): update destination Hà Nội: ERROR: bad destination (SQLSTATE P0001)")
	assert.NotContains(t, report.Changed, "Phủ Chủ Tịch", "a missing snapshot key keeps the person's field")
	assert.Contains(t, report.KeptPersonValues, "Phủ Chủ Tịch: website")
	var website *string
	require.NoError(t, db.Raw(`SELECT website FROM places WHERE name = 'Phủ Chủ Tịch'`).Scan(&website).Error)
	assert.Nil(t, website)
	var province string
	require.NoError(t, db.Raw(`SELECT province FROM destinations WHERE name = 'TP. Hồ Chí Minh'`).Scan(&province).Error)
	assert.Equal(t, "TP.HCM mới", province)
	require.NoError(t, db.Exec(`DROP TRIGGER fail_destination ON destinations`).Error)

	// A failing insert row is contained while another row still changes.
	require.NoError(t, db.Exec(`CREATE OR REPLACE FUNCTION fail_insert_place() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN IF NEW.name = 'Chùa Quán Sứ' THEN RAISE EXCEPTION 'bad insert'; END IF; RETURN NEW; END $$`).Error)
	require.NoError(t, db.Exec(`CREATE TRIGGER fail_insert_place BEFORE INSERT ON places FOR EACH ROW EXECUTE FUNCTION fail_insert_place()`).Error)
	require.NoError(t, db.Exec(`DELETE FROM places WHERE name = 'Chùa Quán Sứ'`).Error)
	inserted := state
	inserted.Places = append([]seed.Place(nil), state.Places...)
	for i := range inserted.Places {
		if inserted.Places[i].Name == "Chùa Sét" {
			inserted.Places[i].Name = "Chùa Sét (đổi tên)"
		}
	}
	report, err = importer.Import(ctx, inserted, activities, shippedOptions(t, true))
	require.NoError(t, err, "a failing insert is contained")
	assert.Contains(t, report.Failed, "Chùa Quán Sứ: insert place Chùa Quán Sứ: ERROR: bad insert (SQLSTATE P0001)")
	assert.Contains(t, report.Changed, "Chùa Sét (đổi tên)")
	var count int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM places WHERE name = 'Chùa Quán Sứ'`).Scan(&count).Error)
	assert.Zero(t, count)
}

func TestUnknownDestinationHotelRefKeepsExistingHotel(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	var before string
	require.NoError(t, db.Raw(`SELECT hotel_place_id::text FROM destinations WHERE name = 'TP. Hồ Chí Minh'`).Scan(&before).Error)
	require.NotEmpty(t, before)

	broken := state
	broken.Destinations = append([]seed.Destination(nil), state.Destinations...)
	for i := range broken.Destinations {
		if broken.Destinations[i].Name == "TP. Hồ Chí Minh" {
			broken.Destinations[i].HotelRefID = "aaaaaaaa-0000-5000-8000-000000000099"
		}
	}
	report, err := importer.Import(ctx, broken, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.Contains(t, report.Failed, "TP. Hồ Chí Minh (điểm đến): hotel aaaaaaaa-0000-5000-8000-000000000099 was not imported")
	var after string
	require.NoError(t, db.Raw(`SELECT hotel_place_id::text FROM destinations WHERE name = 'TP. Hồ Chí Minh'`).Scan(&after).Error)
	assert.Equal(t, before, after, "an unknown hotel ref must not clear the existing hotel")
}

func TestOneBadRowDoesNotAbortTheWholeImport(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	require.NoError(t, db.Exec(`CREATE OR REPLACE FUNCTION fail_one_place() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN IF OLD.name = 'Đoan Môn' THEN RAISE EXCEPTION 'bad row'; END IF; RETURN NEW; END $$`).Error)
	require.NoError(t, db.Exec(`CREATE TRIGGER fail_one_place BEFORE UPDATE ON places FOR EACH ROW EXECUTE FUNCTION fail_one_place()`).Error)

	changed := state
	changed.Places = append([]seed.Place(nil), state.Places...)
	for i := range changed.Places {
		switch changed.Places[i].Name {
		case "Đoan Môn":
			changed.Places[i].Name = "Đoan Môn (đổi tên)"
		case "Chùa Hà":
			changed.Places[i].Name = "Chùa Hà (đổi tên)"
		}
	}
	report, err := importer.Import(ctx, changed, activities, shippedOptions(t, true))
	require.NoError(t, err, "one bad row must not abort the import transaction")
	require.NotEmpty(t, report.Failed)
	assert.Contains(t, report.Failed[0], "Đoan Môn")
	assert.Contains(t, report.Changed, "Chùa Hà (đổi tên)")
	var humanName, otherName string
	require.NoError(t, db.Raw(`SELECT name FROM places WHERE name = 'Đoan Môn'`).Scan(&humanName).Error)
	assert.Equal(t, "Đoan Môn", humanName)
	require.NoError(t, db.Raw(`SELECT name FROM places WHERE name = 'Chùa Hà (đổi tên)'`).Scan(&otherName).Error)
	assert.Equal(t, "Chùa Hà (đổi tên)", otherName)
}

func TestImportReportsPlacesWithoutActivitiesOrDuration(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	var target seed.Place
	for _, place := range state.Places {
		if place.Name == "Đoan Môn" {
			target = place
			break
		}
	}
	require.NotEmpty(t, target.OSMKey)
	broken := state
	broken.AIActivities = map[string][]seed.ActivityChoice{}
	for key, value := range state.AIActivities {
		if key != target.OSMKey {
			broken.AIActivities[key] = value
		}
	}
	report, err := seed.NewImporter(db).Import(ctx, broken, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.Contains(t, report.MissingActivities, "Đoan Môn")
	assert.Contains(t, report.NoVisitTime, "Đoan Môn")
	var inserted int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM places WHERE name = 'Đoan Môn'`).Scan(&inserted).Error)
	assert.Zero(t, inserted, "a place with neither activities nor a duration is left out of the catalog")
}

func TestImportTakesAdvisoryLock(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	conn, err := sqlDB.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()
	tx, err := conn.BeginTx(ctx, nil)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('harmotrek-place-import', 0))")
	require.NoError(t, err)

	options := shippedOptions(t, false)
	appName := "seed_lock_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	var searchPath string
	require.NoError(t, db.Raw(`SELECT current_schema()`).Scan(&searchPath).Error)
	parsed, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	require.NoError(t, err)
	query := parsed.Query()
	query.Set("application_name", appName)
	parsed.RawQuery = query.Encode()
	lockDB, err := database.NewPostgres(ctx, withSearchPath(t, parsed.String(), searchPath+",public"), time.Second, database.PoolConfig{})
	require.NoError(t, err)
	lockSQLDB, err := lockDB.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, lockSQLDB.Close()) })
	done := make(chan error, 1)
	go func() {
		_, importErr := seed.NewImporter(lockDB).Import(ctx, state, activities, options)
		done <- importErr
	}()
	require.Eventually(t, func() bool {
		var waiting int64
		return db.Raw(`SELECT count(*) FROM pg_locks l JOIN pg_stat_activity a ON a.pid = l.pid
			WHERE l.locktype = 'advisory' AND NOT l.granted AND a.application_name = ?`, appName).Scan(&waiting).Error == nil && waiting > 0
	}, 2*time.Second, 10*time.Millisecond, "the import waits on the advisory lock")
	select {
	case importErr := <-done:
		t.Fatalf("import did not wait for the other import's advisory lock: %v", importErr)
	default:
	}
	require.NoError(t, tx.Rollback())
	select {
	case importErr := <-done:
		require.NoError(t, importErr)
	case <-time.After(10 * time.Second):
		t.Fatal("import did not continue after the lock was released")
	}
}

func TestImportUpgradeFromMigration13AppliesNewSourceExceptPersonClosed(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	schema := "seed_upgrade_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize())
	require.NoError(t, err)
	require.NoError(t, admin.Close(ctx))
	t.Cleanup(func() {
		admin, err := pgx.Connect(context.Background(), dsn)
		require.NoError(t, err)
		_, err = admin.Exec(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
		require.NoError(t, err)
		require.NoError(t, admin.Close(context.Background()))
	})
	isolated := withSearchPath(t, dsn, schema+",public")
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	migration, err := migrate.New((&url.URL{Scheme: "file", Path: migrations}).String(), isolated)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = migration.Close() })
	require.NoError(t, migration.Migrate(13))
	db, err := database.NewPostgres(ctx, isolated, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })

	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	byName := map[string]seed.Place{}
	for _, place := range state.Places {
		byName[place.Name] = place
	}
	// Old seed rows at migration 13: one now closed upstream, one now held back, one a
	// person closed before any import owned the row.
	for _, row := range []struct {
		name   string
		closed bool
	}{
		{"Nhà thờ Đức Bà Sài Gòn", false},
		{"fpt", false},
		{"Chùa Một Cột", true},
	} {
		place, ok := byName[row.name]
		require.True(t, ok, row.name)
		status := "active"
		if row.closed {
			status = "closed"
		}
		require.NoError(t, db.Exec(`INSERT INTO reference_objects (ref_id) VALUES (?)`, place.RefID).Error)
		require.NoError(t, db.Exec(`INSERT INTO places (ref_id, name, category, location, opening_hours, osm_tags,
			cost, visit_duration_min, operating_status)
			VALUES (?, ?, ?, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, '[]'::jsonb,
			'{"source_instance_id":"old-seed"}'::jsonb, 1000, 30, ?::operating_status)`,
			place.RefID, place.Name, place.Category, place.Lon, place.Lat, status).Error)
	}
	require.NoError(t, migration.Up())
	report, err := seed.NewImporter(db).Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.Contains(t, report.Changed, "Nhà thờ Đức Bà Sài Gòn")
	assert.Contains(t, report.Changed, "fpt")
	assert.Contains(t, report.KeptPersonValues, "Chùa Một Cột: operating_status")
	var status string
	require.NoError(t, db.Raw(`SELECT operating_status::text FROM places WHERE name = 'Nhà thờ Đức Bà Sài Gòn'`).Scan(&status).Error)
	assert.Equal(t, "closed", status, "newer source data closes an untouched old row")
	var held bool
	require.NoError(t, db.Raw(`SELECT held_back FROM places WHERE name = 'fpt'`).Scan(&held).Error)
	assert.True(t, held, "newer source data holds back an untouched old row")
	require.NoError(t, db.Raw(`SELECT operating_status::text FROM places WHERE name = 'Chùa Một Cột'`).Scan(&status).Error)
	assert.Equal(t, "closed", status, "a place a person closed before the upgrade stays closed")

	second, err := seed.NewImporter(db).Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.Empty(t, second.Changed)
	assert.Contains(t, second.KeptPersonValues, "Chùa Một Cột: operating_status")
}

func TestImportAssignsNearestDestinationToLegacyPlaces(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	schema := "seed_legacy_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize())
	require.NoError(t, err)
	require.NoError(t, admin.Close(ctx))
	t.Cleanup(func() {
		admin, err := pgx.Connect(context.Background(), dsn)
		require.NoError(t, err)
		_, err = admin.Exec(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
		require.NoError(t, err)
		require.NoError(t, admin.Close(context.Background()))
	})
	isolated := withSearchPath(t, dsn, schema+",public")
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	migration, err := migrate.New((&url.URL{Scheme: "file", Path: migrations}).String(), isolated)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = migration.Close() })
	require.NoError(t, migration.Migrate(13))
	db, err := database.NewPostgres(ctx, isolated, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	for _, place := range []struct {
		name     string
		lat, lon float64
	}{
		{"Person near Hà Nội", 21.03, 105.85},
		{"Person far away", 0, 0},
	} {
		var ref string
		require.NoError(t, db.Raw(`INSERT INTO reference_objects (ref_id) VALUES (gen_random_uuid()) RETURNING ref_id`).Scan(&ref).Error)
		require.NoError(t, db.Exec(`INSERT INTO places (ref_id, name, location, osm_tags)
			VALUES (?, ?, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, '{}'::jsonb)`,
			ref, place.name, place.lon, place.lat).Error)
	}
	require.NoError(t, migration.Up())
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	placesCfg := shippedPlaces(t)
	options := seed.ImportOptions{Apply: false, ActivityRules: placesCfg.ActivityRules, LegacyDestinationRadiusKM: placesCfg.LegacyDestinationRadiusKM}
	preview, err := seed.NewImporter(db).Import(ctx, state, activities, options)
	require.NoError(t, err)
	assert.Contains(t, preview.Unassigned, "Person far away")
	assert.NotContains(t, preview.Unassigned, "Person near Hà Nội")

	options.Apply = true
	applied, err := seed.NewImporter(db).Import(ctx, state, activities, options)
	require.NoError(t, err)
	assert.Contains(t, applied.Unassigned, "Person far away")
	var nearDestination string
	require.NoError(t, db.Raw(`SELECT d.name FROM places p JOIN destinations d USING (destination_id)
		WHERE p.name = 'Person near Hà Nội'`).Scan(&nearDestination).Error)
	assert.Equal(t, "Hà Nội", nearDestination)
	var farDestination *string
	require.NoError(t, db.Raw(`SELECT destination_id::text FROM places WHERE name = 'Person far away'`).Scan(&farDestination).Error)
	assert.Nil(t, farDestination)
	second, err := seed.NewImporter(db).Import(ctx, state, activities, options)
	require.NoError(t, err)
	assert.Empty(t, second.Added)
	assert.Empty(t, second.Changed)
	assert.Empty(t, second.Removed)
}

func TestMigrationSplitsOvernightHoursAndKeepsUnreadableOnes(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	schema := "seed_hours_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize())
	require.NoError(t, err)
	require.NoError(t, admin.Close(ctx))
	t.Cleanup(func() {
		admin, err := pgx.Connect(context.Background(), dsn)
		require.NoError(t, err)
		_, err = admin.Exec(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
		require.NoError(t, err)
		require.NoError(t, admin.Close(context.Background()))
	})
	isolated := withSearchPath(t, dsn, schema+",public")
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	migration, err := migrate.New((&url.URL{Scheme: "file", Path: migrations}).String(), isolated)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = migration.Close() })
	require.NoError(t, migration.Migrate(13))
	db, err := database.NewPostgres(ctx, isolated, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	var ref, placeID string
	require.NoError(t, db.Raw(`INSERT INTO reference_objects (ref_id) VALUES (gen_random_uuid()) RETURNING ref_id`).Scan(&ref).Error)
	require.NoError(t, db.Raw(`INSERT INTO places (ref_id, name, location, osm_tags, opening_hours)
		VALUES (?, 'Overnight place', ST_SetSRID(ST_MakePoint(105.85, 21.03), 4326)::geography, '{}'::jsonb,
		'[{"open_minute":1320,"close_minute":120},{"open_minute":480,"close_minute":600},{"open_minute":"bad","close_minute":600},{"open_minute":600,"close_minute":600},{"close_minute":600},{"open_minute":600},{"open_minute":99999999999,"close_minute":600}]'::jsonb)
		RETURNING place_id`, ref).Scan(&placeID).Error)
	var badRef, badID string
	require.NoError(t, db.Raw(`INSERT INTO reference_objects (ref_id) VALUES (gen_random_uuid()) RETURNING ref_id`).Scan(&badRef).Error)
	require.NoError(t, db.Raw(`INSERT INTO places (ref_id, name, location, osm_tags, opening_hours)
		VALUES (?, 'Bad hours shape', ST_SetSRID(ST_MakePoint(105.86, 21.04), 4326)::geography, '{}'::jsonb,
		'"oops"'::jsonb) RETURNING place_id`, badRef).Scan(&badID).Error)
	require.NoError(t, migration.Up())
	var overnightCount int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM place_opening_windows WHERE place_id = ? AND weekday = 0
		AND ((open_minute = 1320 AND close_minute = 1440) OR (open_minute = 0 AND close_minute = 120)
		OR (open_minute = 480 AND close_minute = 600))`, placeID).Scan(&overnightCount).Error)
	assert.Equal(t, int64(3), overnightCount, "every weekday gets the normal, overnight tail and next-day head windows")
	var total int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM place_opening_windows WHERE place_id = ?`, placeID).Scan(&total).Error)
	assert.Equal(t, int64(21), total)
	var unreadable int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM legacy_unreadable_hours WHERE place_id IN (?, ?)`, placeID, badID).Scan(&unreadable).Error)
	assert.Equal(t, int64(6), unreadable, "malformed, out-of-range, missing-key and zero-length items are kept in the migration list")
}

func countRows(t *testing.T, db *gorm.DB, query string, args ...any) int64 {
	t.Helper()
	var count int64
	require.NoError(t, db.Raw(query, args...).Scan(&count).Error)
	return count
}

func TestImportPreviewListsChangedAndRemovedSeededPlaces(t *testing.T) {
	ctx, db := testContext(t)
	state, err := seed.Read(dataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(activitiesCSV)
	require.NoError(t, err)
	importer := seed.NewImporter(db)
	_, err = importer.Import(ctx, state, activities, shippedOptions(t, true))
	require.NoError(t, err)

	changed := state
	changed.Places = append([]seed.Place(nil), state.Places...)
	changeIndex, removeIndex := -1, -1
	for index, place := range changed.Places {
		if place.Name == "Đoan Môn" {
			changeIndex = index
		}
		if place.Name == "Chùa Hà" {
			removeIndex = index
		}
	}
	require.GreaterOrEqual(t, changeIndex, 0)
	require.GreaterOrEqual(t, removeIndex, 0)
	removedRef := changed.Places[removeIndex].RefID
	changed.Places[changeIndex].Name = "Đoan Môn (đổi tên)"
	changed.Places = append(changed.Places[:removeIndex], changed.Places[removeIndex+1:]...)

	preview, err := importer.Import(ctx, changed, activities, shippedOptions(t, false))
	require.NoError(t, err)
	assert.Equal(t, []string{"Đoan Môn (đổi tên)"}, preview.Changed)
	assert.Equal(t, []string{"Chùa Hà"}, preview.Removed)
	var oldName string
	require.NoError(t, db.Raw(`SELECT name FROM places WHERE name = 'Đoan Môn'`).Scan(&oldName).Error)
	assert.Equal(t, "Đoan Môn", oldName, "preview writes nothing")

	applied, err := importer.Import(ctx, changed, activities, shippedOptions(t, true))
	require.NoError(t, err)
	assert.Equal(t, preview.Changed, applied.Changed)
	assert.Equal(t, preview.Removed, applied.Removed)
	var newName, status string
	require.NoError(t, db.Raw(`SELECT name FROM places WHERE name = 'Đoan Môn (đổi tên)'`).Scan(&newName).Error)
	assert.Equal(t, "Đoan Môn (đổi tên)", newName)
	require.NoError(t, db.Raw(`SELECT operating_status::text FROM places WHERE ref_id = ?`, removedRef).Scan(&status).Error)
	assert.Equal(t, "closed", status)
}

func TestReadRefusesAPlaceWithAnUnknownDestination(t *testing.T) {
	dir := t.TempDir()
	document := `{"schema":"harmotrek-places/1","provenance":{"license":"ODbL 1.0"},
		"destinations":[{"name":"Hà Nội","province":"Hà Nội","hotel_osm_id":"node/1"}],
		"places":[{"osm_id":"node/2","name":"Một nơi","lat":21.0,"lon":105.8,"destination":"Sài Gòn","province":"HCM","category":"culture","kind":"museum","hours":{"state":"unknown"},"fee":{"state":"unknown"}}],
		"hotels":[]}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "places.json"), []byte(document), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ai-activities.json"), []byte(`{"places":{}}`), 0o600))
	_, err := seed.Read(dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown destination")
}
