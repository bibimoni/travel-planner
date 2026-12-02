package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	created, err := repo.Create(ctx, repository.CreateTripParams{Name: "Đà Lạt", ConversationID: "!it-room:test"})
	require.NoError(t, err)
	t.Cleanup(func() {
		db.Exec(`DELETE FROM trips WHERE trip_id = ?`, created.ID)
		db.Exec(`DELETE FROM conversations WHERE group_id = ?`, created.GroupID)
		db.Exec(`DELETE FROM groups WHERE group_id = ?`, created.GroupID)
	})
	assert.NotEmpty(t, created.GroupID)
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
	_, err = repo.Create(ctx, repository.CreateTripParams{Name: "Trùng phòng", ConversationID: "!it-room:test"})
	assert.ErrorIs(t, err, model.ErrConflict)
	var orphans int64
	db.Raw(`SELECT count(*) FROM groups g WHERE NOT EXISTS (SELECT 1 FROM trips t WHERE t.group_id = g.group_id)`).Scan(&orphans)
	assert.Zero(t, orphans, "rolled-back create must not leave orphan groups")
}
