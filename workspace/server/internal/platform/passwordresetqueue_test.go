package platform_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestRedisPasswordResetQueueBoundsAndDeduplicates(t *testing.T) {
	queue := platform.NewRedisPasswordResetQueue(redisClient(t), 2, 3, time.Second)
	ctx := context.Background()
	require.NoError(t, queue.Enqueue(ctx, "same@example.com"))
	assert.ErrorIs(t, queue.Enqueue(ctx, "same@example.com"), service.ErrPasswordResetQueueFull,
		"a concurrent duplicate waits for the outstanding job instead of consuming another slot")
	require.NoError(t, queue.Enqueue(ctx, "other@example.com"))
	assert.ErrorIs(t, queue.Enqueue(ctx, "overflow@example.com"), service.ErrPasswordResetQueueFull)

	first, err := queue.Dequeue(ctx)
	require.NoError(t, err)
	require.NotNil(t, first)
	assert.Equal(t, "same@example.com", first.Email)
	second, err := queue.Dequeue(ctx)
	require.NoError(t, err)
	require.NotNil(t, second)
	assert.Equal(t, "other@example.com", second.Email, "the duplicate occupied no second slot")
	empty, err := queue.Dequeue(ctx)
	require.NoError(t, err)
	assert.Nil(t, empty)
	require.NoError(t, queue.Acknowledge(ctx, *first))
	require.NoError(t, queue.Acknowledge(ctx, *second))
	require.NoError(t, queue.Enqueue(ctx, "same@example.com"), "a later request gets a fresh job after acknowledgement")
	require.NoError(t, queue.Enqueue(ctx, "overflow@example.com"), "acknowledged jobs release capacity")
}

func TestRedisPasswordResetQueueRecoversCrashWithoutRestart(t *testing.T) {
	queue := platform.NewRedisPasswordResetQueue(redisClient(t), 10, 3, 40*time.Millisecond)
	ctx := context.Background()
	require.NoError(t, queue.Enqueue(ctx, "crash-reset@example.com"))
	crashed, err := queue.Dequeue(ctx)
	require.NoError(t, err)
	require.NotNil(t, crashed)

	early, err := queue.Dequeue(ctx)
	require.NoError(t, err)
	assert.Nil(t, early)
	var recovered *service.PasswordResetDelivery
	require.Eventually(t, func() bool {
		recovered, err = queue.Dequeue(ctx)
		return err == nil && recovered != nil
	}, time.Second, 5*time.Millisecond)
	assert.Equal(t, crashed.ID, recovered.ID)
	assert.Equal(t, crashed.Email, recovered.Email)
	require.NoError(t, queue.Acknowledge(ctx, *recovered))
}

func TestRedisPasswordResetQueueRetriesAndReleasesDeadLetterIdentity(t *testing.T) {
	client := redisClient(t)
	queue := platform.NewRedisPasswordResetQueue(client, 1, 2, time.Second)
	ctx := context.Background()
	require.NoError(t, queue.Enqueue(ctx, "retry-reset@example.com"))
	for attempt := 0; attempt < 2; attempt++ {
		delivery, err := queue.Dequeue(ctx)
		require.NoError(t, err)
		require.NotNil(t, delivery)
		assert.Equal(t, attempt, delivery.Attempts)
		require.NoError(t, queue.Release(ctx, *delivery, true))
	}
	empty, err := queue.Dequeue(ctx)
	require.NoError(t, err)
	assert.Nil(t, empty)
	assert.Equal(t, int64(1), client.LLen(ctx, "auth:password-reset:dead").Val())
	require.NoError(t, queue.Enqueue(ctx, "retry-reset@example.com"), "a dead-lettered job does not block a later forgot-password request")
}
