package e2e

import (
	"errors"
	"net/http"
	"net/url"
	"path/filepath"
	"testing"

	migrate "github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHotAuthAndFriendIndexesE2E(t *testing.T) {
	app := newTestApp(t)
	for _, index := range []string{
		"login_sessions_refresh_token_hash_idx",
		"login_sessions_user_idx",
		"users_email_lower_unique",
		"friendships_requester_status_idx",
		"friendships_addressee_status_idx",
	} {
		var present bool
		require.NoError(t, app.DB.Raw(`SELECT EXISTS (
			SELECT 1 FROM pg_indexes WHERE schemaname = current_schema() AND indexname = ?
		)`, index).Scan(&present).Error)
		assert.True(t, present, "missing hot-query index %s", index)
	}
	for _, index := range []string{"users_email_lower_idx", "users_username_lower_unique"} {
		var present bool
		require.NoError(t, app.DB.Raw(`SELECT EXISTS (
			SELECT 1 FROM pg_indexes WHERE schemaname = current_schema() AND indexname = ?
		)`, index).Scan(&present).Error)
		assert.False(t, present, "obsolete index %s", index)
	}
}

func TestSchemaFoundationsE2E(t *testing.T) {
	app := newTestApp(t)

	require.NoError(t, app.DB.Exec("SELECT 'deputy'::member_role").Error)
	assert.Error(t, app.DB.Exec("SELECT 'declined'::friendship_status").Error)

	var usernameColumns int64
	require.NoError(t, app.DB.Raw(`SELECT count(*) FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'users' AND column_name = 'username'`).Scan(&usernameColumns).Error)
	assert.Zero(t, usernameColumns)

	require.NoError(t, app.DB.Exec(
		"INSERT INTO users (email, password_hash, type) VALUES (?, ?, ?)",
		"MixedCase@example.com", "hash", "traveler",
	).Error)
	err := app.DB.Exec(
		"INSERT INTO users (email, password_hash, type) VALUES (?, ?, ?)",
		"mixedcase@example.com", "hash", "traveler",
	).Error
	var postgresError *pgconn.PgError
	require.True(t, errors.As(err, &postgresError), "expected PostgreSQL uniqueness error, got %v", err)
	assert.Equal(t, "23505", postgresError.Code)
	assert.Equal(t, "users_email_lower_unique", postgresError.ConstraintName)
}

func TestAdjustmentsMigrationKeepsOlderRowsE2E(t *testing.T) {
	app, trip := startRunning(t)
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	migration, err := migrate.New((&url.URL{Scheme: "file", Path: migrations}).String(), app.dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = migration.Close() })
	latest, _, err := migration.Version()
	require.NoError(t, err)
	stored := func() (counts []int64) {
		for _, table := range []string{"itinerary_plans", "itineraries", "itinerary_items", "reference_objects"} {
			counts = append(counts, countRows(t, app, "SELECT count(*) FROM "+table))
		}
		return counts
	}
	expect(t, apply(t, app, trip.leader, propose(t, app, trip.member, 2, "drop").ID), http.StatusOK, "")
	inForce, before := openLive(t, app, trip.leader).PlanID, stored()
	propose(t, app, trip.member, 2, "drop")

	require.NoError(t, migration.Migrate(12))

	assert.Equal(t, before, stored(), "the copy nobody applied is gone, all of it")
	assert.Equal(t, int64(1), countRows(t, app, "SELECT count(*) FROM trips WHERE schedule_id = ?", inForce))

	// Before 000013, a proposal could point at a kept phương án, and so could another one.
	for range 2 {
		require.NoError(t, app.DB.Exec("INSERT INTO adjustments (trip_id, plan_id) VALUES (?, ?)", trip.leader.tripID, trip.planID).Error)
	}
	require.NoError(t, migration.Migrate(latest))

	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM adjustments WHERE status = 'pending'"))
	assert.Empty(t, viewPlan(t, app, trip.leader, trip.planID), "the kept phương án can still be opened")
	assert.Equal(t, inForce, openLive(t, app, trip.leader).PlanID)
}
