package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
)

// The slice-4 spec fixes the schema: "no new tables beyond bdbd7f7". A solver run's state
// therefore lives on rows the report already has (itinerary_plans, system_requests), never
// in a table this feature invented.
func TestSchemaAddsNoTableBeyondTheSpecifiedSet(t *testing.T) {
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

	var tables []string
	require.NoError(t, db.Raw(`SELECT tablename FROM pg_tables
		WHERE schemaname = 'public' AND tablename <> 'schema_migrations'`).Scan(&tables).Error)
	assert.NotContains(t, tables, "plan_solves",
		"a solve's state belongs on itinerary_plans and system_requests, not a new table")

	// The columns the plan feature needs, on the tables that already exist.
	for table, columns := range map[string][]string{
		"itinerary_plans": {"solve_status", "solve_deadline_at", "solve_reason", "solve_output", "solve_finished_at", "title", "kept_seq"},
		"trips":           {"start_date", "end_date"},
		"system_requests": {"itinerary_id"},
	} {
		var found []string
		require.NoError(t, db.Raw(`SELECT column_name FROM information_schema.columns
			WHERE table_schema = 'public' AND table_name = ?`, table).Scan(&found).Error)
		for _, column := range columns {
			assert.Contains(t, found, column, "%s.%s", table, column)
		}
	}
}
