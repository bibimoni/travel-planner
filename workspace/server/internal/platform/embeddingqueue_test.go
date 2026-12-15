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

func TestEmbeddingQueueIsBoundedAndRecoversExpiredJobs(t *testing.T) {
	client := redisClient(t)
	ctx := context.Background()
	config := platform.EmbeddingQueueConfig{
		Name: "test:embeddings:queue", ProcessingName: "test:embeddings:processing",
		DeadName: "test:embeddings:dead", Capacity: 1, MaxAttempts: 3, VisibilityTimeout: 30 * time.Millisecond,
	}
	queue := platform.NewRedisEmbeddingQueue(client, config)
	require.NoError(t, queue.EnqueuePlace(ctx, "11111111-1111-1111-1111-111111111111"))
	assert.ErrorIs(t, queue.EnqueuePreference(ctx, "22222222-2222-2222-2222-222222222222"), service.ErrEmbeddingQueueFull)

	taken, err := queue.Dequeue(ctx, 1)
	require.NoError(t, err)
	require.Len(t, taken, 1)
	assert.Equal(t, "place", string(taken[0].Job.Kind))
	time.Sleep(50 * time.Millisecond)

	recovered, err := queue.Dequeue(ctx, 1)
	require.NoError(t, err)
	require.Len(t, recovered, 1, "an expired processing lease returns the job")
	assert.Equal(t, taken[0].Job.ID, recovered[0].Job.ID)
	require.NoError(t, queue.Acknowledge(ctx, recovered[0]))
	assert.Zero(t, client.LLen(ctx, config.ProcessingName).Val())
	require.NoError(t, queue.EnqueuePreference(ctx, "22222222-2222-2222-2222-222222222222"))
}
