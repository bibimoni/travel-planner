package repository_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// Checks the least-privilege setup: the runtime login (harmotrek_api, member of harmotrek_rw)
// can read and write rows, but cannot change the schema or create roles.
//
//	TEST_API_DATABASE_URL=postgres://harmotrek_api:...@host/harmotrek go test ./internal/repository
func TestAPIRoleIsLeastPrivilege(t *testing.T) {
	dsn := os.Getenv("TEST_API_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_API_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, dsn, zerolog.Nop())
	require.NoError(t, err)

	// Rows: allowed.
	repo := repository.NewTripRepository(db)
	trip, err := repo.Create(ctx, repository.CreateTripParams{Name: "Quyền tối thiểu", ConversationID: "!priv-room:test"})
	require.NoError(t, err)
	t.Cleanup(func() {
		db.Exec(`DELETE FROM trips WHERE trip_id = ?`, trip.ID)
		db.Exec(`DELETE FROM conversations WHERE group_id = ?`, trip.GroupID)
		db.Exec(`DELETE FROM groups WHERE group_id = ?`, trip.GroupID)
	})

	// Schema and roles: denied with insufficient_privilege (42501).
	denied := map[string]string{
		"create table":   `CREATE TABLE hacked (id int)`,
		"drop table":     `DROP TABLE trips`,
		"alter table":    `ALTER TABLE trips ADD COLUMN hacked int`,
		"truncate":       `TRUNCATE trips CASCADE`,
		"create role":    `CREATE ROLE hacked`,
		"migration rows": `DELETE FROM schema_migrations`,
	}
	for name, stmt := range denied {
		t.Run(name, func(t *testing.T) {
			err := db.Exec(stmt).Error
			var pgErr *pgconn.PgError
			if assert.True(t, errors.As(err, &pgErr), "want a PostgreSQL error, got %v", err) {
				assert.Equal(t, "42501", pgErr.Code, pgErr.Message)
			}
		})
	}
}
