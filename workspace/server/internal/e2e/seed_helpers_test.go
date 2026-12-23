package e2e

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/seed"
)

const (
	seedDataDir        = "../../../seed/places"
	seedActivitiesPath = "../../../seed/compendium/activities.csv"
)

func readSeed(t *testing.T) (seed.State, []seed.Activity) {
	t.Helper()
	state, err := seed.Read(seedDataDir)
	require.NoError(t, err)
	activities, err := seed.ReadActivities(seedActivitiesPath)
	require.NoError(t, err)
	return state, activities
}

func importSeed(t *testing.T, app *testApp, state seed.State, apply bool, hooks ...func(context.Context, string)) seed.Report {
	t.Helper()
	_, activities := readSeed(t)
	report, err := seed.NewImporter(app.DB, hooks...).Import(context.Background(), state, activities, seed.ImportOptions{
		Apply: apply, ActivityRules: app.config.Places.ActivityRules,
		LegacyDestinationRadiusKM: app.config.Places.LegacyDestinationRadiusKM,
	})
	require.NoError(t, err)
	return report
}

func singlePlaceState(state seed.State, index int) seed.State {
	one := state
	one.Places = append([]seed.Place(nil), state.Places[index])
	one.Hotels = nil
	return one
}

// setPlaceHours writes weekday opening windows for every day of the week and marks the
// place with a test-owned source; the imported seed rows had no invented hours.
func setPlaceHours(t *testing.T, app *testApp, placeID string, spans ...[2]int) {
	t.Helper()
	require.NoError(t, app.DB.Exec(`UPDATE places SET hours_state = 'prepared', hours_source = 'test',
		hours_checked_on = '2026-12-23' WHERE place_id = ?`, placeID).Error)
	require.NoError(t, app.DB.Exec(`DELETE FROM place_opening_windows WHERE place_id = ?`, placeID).Error)
	for weekday := 0; weekday < 7; weekday++ {
		for _, span := range spans {
			require.NoError(t, app.DB.Exec(`INSERT INTO place_opening_windows
				(place_id, weekday, open_minute, close_minute) VALUES (?, ?, ?, ?)`,
				placeID, weekday, span[0], span[1]).Error)
		}
	}
}

// setPlaceVisitMinutes makes one activity give the place its dwell time.
func setPlaceVisitMinutes(t *testing.T, app *testApp, placeID string, minutes int) {
	t.Helper()
	require.NoError(t, app.DB.Exec(`DELETE FROM place_activities WHERE place_id = ?`, placeID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO place_activities
		(place_id, activity_code, minutes, origin, nearest_match) VALUES (?, '09106', ?, 'rule', false)`,
		placeID, minutes).Error)
}
