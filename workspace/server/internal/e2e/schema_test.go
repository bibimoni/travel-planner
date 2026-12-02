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
		"users_email_lower_idx",
		"friendships_requester_status_idx",
		"friendships_addressee_status_idx",
	} {
		var present bool
		require.NoError(t, app.DB.Raw(`SELECT EXISTS (
			SELECT 1 FROM pg_indexes WHERE schemaname = current_schema() AND indexname = ?
		)`, index).Scan(&present).Error)
		assert.True(t, present, "missing hot-query index %s", index)
	}
}

func TestSchemaFoundationsE2E(t *testing.T) {
	app := newTestApp(t)

	require.NoError(t, app.DB.Exec("SELECT 'deputy'::member_role").Error)
	assert.Error(t, app.DB.Exec("SELECT 'declined'::friendship_status").Error)

	require.NoError(t, app.DB.Exec(
		"INSERT INTO users (email, username, password_hash, type) VALUES (?, ?, ?, ?)",
		"one@example.com", "MixedCase", "hash", "traveler",
	).Error)
	err := app.DB.Exec(
		"INSERT INTO users (email, username, password_hash, type) VALUES (?, ?, ?, ?)",
		"two@example.com", "mixedcase", "hash", "traveler",
	).Error
	var postgresError *pgconn.PgError
	require.True(t, errors.As(err, &postgresError), "expected PostgreSQL uniqueness error, got %v", err)
	assert.Equal(t, "23505", postgresError.Code)
	assert.Equal(t, "users_username_lower_unique", postgresError.ConstraintName)
}
