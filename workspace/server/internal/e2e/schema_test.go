package e2e

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSchemaFoundationsE2E(t *testing.T) {
	app := newTestHarness(t)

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
