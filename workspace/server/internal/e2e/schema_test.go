package e2e

import (
	"errors"
	"testing"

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
