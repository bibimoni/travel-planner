package repository_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

const (
	apiRuntimeRole = "harmotrek_api"
	migratorRole   = "harmotrek_migrator"
)

type apiRoleStatus struct {
	currentUser  string
	superuser    bool
	owner        bool
	migrator     bool
	publicCreate bool
}

func (s apiRoleStatus) validate() error {
	if s.currentUser == apiRuntimeRole && !s.superuser && !s.owner && !s.migrator && !s.publicCreate {
		return nil
	}
	return fmt.Errorf("unsafe principal: current_user=%q expected_api_role=%q superuser=%t database_schema_or_table_owner=%t migrator=%t public_create_privilege=%t",
		s.currentUser, apiRuntimeRole, s.superuser, s.owner, s.migrator, s.publicCreate)
}

func withAPIRuntimeRoleGuard(ctx context.Context, db *gorm.DB, mutation func() error) error {
	var status apiRoleStatus
	err := db.WithContext(ctx).Raw(`SELECT
		current_user,
		COALESCE((SELECT bool_or(rolsuper) FROM pg_roles WHERE rolname IN (current_user, session_user)), TRUE),
		EXISTS (SELECT 1 FROM pg_database WHERE datname = current_database()
			AND pg_get_userbyid(datdba) IN (current_user, session_user))
			OR EXISTS (SELECT 1 FROM pg_namespace WHERE nspname = 'public'
				AND pg_get_userbyid(nspowner) IN (current_user, session_user))
			OR EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
				WHERE n.nspname = 'public' AND pg_get_userbyid(c.relowner) IN (current_user, session_user)),
		session_user = ? OR current_user = ?
			OR pg_has_role(session_user, ?, 'MEMBER') OR pg_has_role(current_user, ?, 'MEMBER'),
		COALESCE(has_schema_privilege(current_user, 'public', 'CREATE'), TRUE)
			OR COALESCE(has_schema_privilege(session_user, 'public', 'CREATE'), TRUE)`,
		migratorRole, migratorRole, migratorRole, migratorRole).
		Row().Scan(&status.currentUser, &status.superuser, &status.owner, &status.migrator, &status.publicCreate)
	if err != nil {
		return fmt.Errorf("read API runtime role status: %w", err)
	}
	if err := status.validate(); err != nil {
		return err
	}
	if mutation != nil {
		return mutation()
	}
	return nil
}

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
	db, err := database.NewPostgres(ctx, dsn, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	if err := withAPIRuntimeRoleGuard(ctx, db, nil); err != nil {
		t.Fatalf("API runtime role guard failed before any mutation: %v", err)
	}

	// Rows: allowed.
	repo := repository.NewTripRepository(db)
	creatorID := seedTripCreator(t, db)
	trip, err := repo.Create(ctx, repository.CreateTripParams{
		Name: "Quyền tối thiểu", ConversationID: "!priv-room:test", CreatorID: creatorID,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		db.Exec(`DELETE FROM trips WHERE trip_id = ?`, trip.ID)
		db.Exec(`DELETE FROM group_members WHERE group_id = ?`, trip.GroupID)
		db.Exec(`DELETE FROM conversations WHERE group_id = ?`, trip.GroupID)
		db.Exec(`DELETE FROM groups WHERE group_id = ?`, trip.GroupID)
		db.Exec(`DELETE FROM travelers WHERE user_id = ?`, creatorID)
		db.Exec(`DELETE FROM users WHERE user_id = ?`, creatorID)
	})

	// Schema and roles: denied with insufficient_privilege (42501).
	denied := []struct {
		name      string
		statement string
	}{
		{name: "create table", statement: `CREATE TABLE hacked (id int)`},
		{name: "drop table", statement: `DROP TABLE trips`},
		{name: "alter table", statement: `ALTER TABLE trips ADD COLUMN hacked int`},
		{name: "truncate", statement: `TRUNCATE trips CASCADE`},
		{name: "create role", statement: `CREATE ROLE hacked`},
		{name: "migration rows", statement: `DELETE FROM schema_migrations`},
	}
	for _, statement := range denied {
		t.Run(statement.name, func(t *testing.T) {
			assertDeniedAndRolledBack(t, ctx, db, statement.statement)
		})
	}
}

func TestAPIRuntimeRoleGuardRejectsMigratorBeforeMutation(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	// The repository integration recipe aliases TEST_DATABASE_URL to runtime but exports the migrator DSN separately.
	if dsn != "" && dsn == os.Getenv("TEST_API_DATABASE_URL") && os.Getenv("MIGRATE_DATABASE_URL") != "" {
		dsn = os.Getenv("MIGRATE_DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, dsn, time.Second, database.PoolConfig{})
	require.NoError(t, err)

	var currentUser string
	require.NoError(t, db.WithContext(ctx).Raw(`SELECT current_user`).Row().Scan(&currentUser))
	require.NotEqual(t, apiRuntimeRole, currentUser)

	mutationAttempts := 0
	err = withAPIRuntimeRoleGuard(ctx, db, func() error {
		mutationAttempts++
		return nil
	})
	require.Error(t, err)
	assert.Zero(t, mutationAttempts, "wrong credentials must fail before any mutating callback")
	assert.Contains(t, err.Error(), fmt.Sprintf("current_user=%q", currentUser))
	assert.Contains(t, err.Error(), `expected_api_role="harmotrek_api"`)
	assert.Contains(t, err.Error(), "superuser=")
	assert.Contains(t, err.Error(), "migrator=true")
	assert.Contains(t, err.Error(), "public_create_privilege=")
}

func assertDeniedAndRolledBack(t *testing.T, ctx context.Context, db *gorm.DB, statement string) {
	t.Helper()
	tx := db.WithContext(ctx).Begin()
	require.NoError(t, tx.Error)
	defer func() {
		assert.NoError(t, tx.Rollback().Error, "denied statement transaction must roll back")
	}()

	// A fixed savepoint is safe because every statement uses its own transaction.
	require.NoError(t, tx.Exec(`SAVEPOINT api_privilege_denied`).Error)
	err := tx.Exec(statement).Error
	// Reset an aborted transaction before assertions, including FailNow paths.
	require.NoError(t, tx.Exec(`ROLLBACK TO SAVEPOINT api_privilege_denied`).Error)
	require.Error(t, err, "statement unexpectedly succeeded; its changes were rolled back")
	var pgErr *pgconn.PgError
	if assert.True(t, errors.As(err, &pgErr), "want a PostgreSQL error, got %v", err) {
		assert.Equal(t, "42501", pgErr.Code, pgErr.Message)
	}
}
