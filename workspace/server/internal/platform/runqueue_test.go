package platform_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestRedisRunQueueLeaseRecoveryAndRelease(t *testing.T) {
	client := redisClient(t)
	queue := platform.NewRedisRunQueue(client, 50*time.Millisecond)
	ctx := context.Background()
	message := service.RunMessage{
		RunID: uuid.NewString(), RunToken: "run-token", Input: []byte(`{"runId":"r","threadId":"t","messages":[]}`),
		Deadline: time.Now().Add(time.Minute),
	}
	require.NoError(t, queue.Enqueue(ctx, message))

	first, ok, err := queue.Claim(ctx, 0)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, message.RunID, first.RunID)
	_, duplicate, err := queue.Claim(ctx, 0)
	require.NoError(t, err)
	assert.False(t, duplicate, "a leased run is never claimed twice")

	// Expiry returns an abandoned run to pending instead of losing it on a Harness crash.
	require.Eventually(t, func() bool {
		next, found, claimErr := queue.Claim(ctx, 0)
		if claimErr != nil {
			t.Log(claimErr)
			return false
		}
		if !found {
			return false
		}
		assert.Equal(t, message.RunToken, next.RunToken)
		assert.JSONEq(t, string(message.Input), string(next.Input))
		return true
	}, time.Second, 10*time.Millisecond)

	require.NoError(t, queue.Release(ctx, first.RunID))
	_, pending, err := queue.Claim(ctx, 0)
	require.NoError(t, err)
	assert.False(t, pending, "release removes the run and its queue payload")
}

func TestRedisRunQueueDiscardRemovesAnUnclaimedRun(t *testing.T) {
	client := redisClient(t)
	queue := platform.NewRedisRunQueue(client, time.Minute)
	ctx := context.Background()
	message := service.RunMessage{RunID: uuid.NewString(), RunToken: "run-token", Input: []byte(`{}`), Deadline: time.Now().Add(time.Minute)}
	require.NoError(t, queue.Enqueue(ctx, message))
	require.NoError(t, queue.Discard(ctx, message.RunID))

	_, found, err := queue.Claim(ctx, 0)
	require.NoError(t, err)
	assert.False(t, found, "a claim-timeout discard cannot hand out a stale run")
}
