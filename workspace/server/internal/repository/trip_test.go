package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// Integration test. Needs a database with migrations/ applied:
//
//	TEST_DATABASE_URL=postgres://... go test ./internal/repository
func TestTripRepository(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, dsn, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	repo := repository.NewTripRepository(db)

	creatorID := seedTripCreator(t, db)
	created, err := repo.Create(ctx, repository.CreateTripParams{Name: "Đà Lạt", ConversationID: "!it-room:test", CreatorID: creatorID})
	require.NoError(t, err)
	t.Cleanup(func() {
		db.Exec(`DELETE FROM trips WHERE trip_id = ?`, created.ID)
		db.Exec(`DELETE FROM group_members WHERE group_id = ?`, created.GroupID)
		db.Exec(`DELETE FROM conversations WHERE group_id = ?`, created.GroupID)
		db.Exec(`DELETE FROM groups WHERE group_id = ?`, created.GroupID)
		db.Exec(`DELETE FROM travelers WHERE user_id = ?`, creatorID)
		db.Exec(`DELETE FROM users WHERE user_id = ?`, creatorID)
	})
	assert.NotEmpty(t, created.GroupID)

	// The creator is the nhóm's Trưởng nhóm from the start.
	var role model.MemberRole
	require.NoError(t, db.Raw("SELECT role FROM group_members WHERE group_id = ? AND user_id = ? AND left_at IS NULL",
		created.GroupID, creatorID).Scan(&role).Error)
	assert.Equal(t, model.MemberLeader, role)
	assert.Equal(t, "!it-room:test", created.ConversationID)
	assert.Equal(t, model.TripPlanning, created.Status)

	got, err := repo.GetByID(ctx, created.ID)
	require.NoError(t, err)
	assert.True(t, got.CreatedAt.Equal(created.CreatedAt))
	got.CreatedAt = created.CreatedAt
	assert.Equal(t, created, got)

	_, err = repo.GetByID(ctx, "80000000-0000-0000-0000-000000000000")
	assert.ErrorIs(t, err, model.ErrNotFound)

	// The same room cannot belong to two groups: conflict, and the transaction rolls back.
	_, err = repo.Create(ctx, repository.CreateTripParams{Name: "Trùng phòng", ConversationID: "!it-room:test", CreatorID: creatorID})
	assert.ErrorIs(t, err, model.ErrConflict)
	var orphans int64
	db.Raw(`SELECT count(*) FROM groups g WHERE NOT EXISTS (SELECT 1 FROM trips t WHERE t.group_id = g.group_id)`).Scan(&orphans)
	assert.Zero(t, orphans, "rolled-back create must not leave orphan groups")
}

// seedTripCreator inserts a user with a traveler profile, the minimum a trip needs.
func seedTripCreator(t *testing.T, db *gorm.DB) string {
	t.Helper()
	userID, refID := uuid.NewString(), uuid.NewString()
	require.NoError(t, db.Exec("INSERT INTO users (user_id, email, password_hash, type) VALUES (?, ?, 'hash', 'traveler')",
		userID, userID+"@example.com").Error)
	require.NoError(t, db.Exec("INSERT INTO reference_objects (ref_id) VALUES (?)", refID).Error)
	require.NoError(t, db.Exec("INSERT INTO travelers (user_id, ref_id, display_name) VALUES (?, ?, 'IT')", userID, refID).Error)
	return userID
}
