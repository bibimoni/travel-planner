package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// Integration test. Needs a database with migrations/ applied:
//
//	TEST_DATABASE_URL=postgres://... go test ./internal/repository
func TestNotificationRepository(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, dsn, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	repo := repository.NewNotificationRepository(db)
	userID, otherID := uuid.NewString(), uuid.NewString()
	for _, user := range []struct{ id, email, username string }{
		{userID, userID + "@example.com", "notification.user"},
		{otherID, otherID + "@example.com", "notification.other"},
	} {
		require.NoError(t, db.Exec("INSERT INTO users (user_id, email, username, password_hash, type) VALUES (?, ?, ?, 'hash', 'traveler')", user.id, user.email, user.username).Error)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM notifications WHERE user_id IN ?", []string{userID, otherID})
		db.Exec("DELETE FROM users WHERE user_id IN ?", []string{userID, otherID})
	})

	created, err := repo.CreateBatch(ctx, []repository.CreateNotificationParams{
		{UserID: userID, Type: "test.one", Title: "One", Link: "/conversations/one"},
		{UserID: userID, Type: "test.two", Title: "Two", Body: "Public body", Link: "/conversations/one"},
		{UserID: userID, Type: "test.three", Title: "Three", Link: "/friends"},
		{UserID: otherID, Type: "test.other", Title: "Other", Link: "/conversations/one"},
	})
	require.NoError(t, err)
	require.Len(t, created, 4)
	for index, notification := range created {
		require.NoError(t, db.Exec("UPDATE notifications SET created_at = ? WHERE notification_id = ?", time.Now().Add(time.Duration(index)*time.Second), notification.ID).Error)
	}
	emails, err := repo.Emails(ctx, []string{userID, otherID})
	require.NoError(t, err)
	assert.Equal(t, userID+"@example.com", emails[userID])
	assert.Equal(t, otherID+"@example.com", emails[otherID])

	page, total, err := repo.List(ctx, userID, false, 2, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	require.Len(t, page, 2)
	assert.Equal(t, "Three", page[0].Title)
	assert.Equal(t, "Two", page[1].Title)
	unread, total, err := repo.List(ctx, userID, true, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, unread, 3)
	count, err := repo.UnreadCount(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)

	opened, err := repo.Open(ctx, userID, created[0].ID)
	require.NoError(t, err)
	assert.NotNil(t, opened.ReadAt)
	firstReadAt := opened.ReadAt
	reopened, err := repo.Open(ctx, userID, created[0].ID)
	require.NoError(t, err)
	assert.Equal(t, firstReadAt, reopened.ReadAt, "opening an already read notification preserves its original read time")
	_, err = repo.Open(ctx, otherID, created[1].ID)
	assert.ErrorIs(t, err, model.ErrNotificationNotFound)

	marked, err := repo.MarkReadByLink(ctx, userID, "/conversations/one")
	require.NoError(t, err)
	assert.Equal(t, int64(1), marked)
	remaining, err := repo.UnreadCount(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), remaining)
	otherCount, err := repo.UnreadCount(ctx, otherID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), otherCount)
}
