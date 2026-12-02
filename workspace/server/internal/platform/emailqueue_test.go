package platform_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestEmailQueue(t *testing.T) {
	messages := []service.EmailMessage{
		{To: "one@example.com", Subject: "Một", Body: "first"},
		{To: "two@example.com", Subject: "Hai", Body: "second"},
		{To: "three@example.com", Subject: "Ba", Body: "third"},
	}
	for _, tc := range []struct {
		name string
		open func(t *testing.T) service.EmailQueue
	}{
		{name: "memory", open: func(t *testing.T) service.EmailQueue { return platform.NewMemoryEmailQueue() }},
		{name: "redis", open: openRedisEmailQueue},
	} {
		t.Run(tc.name, func(t *testing.T) {
			queue := tc.open(t)
			ctx := context.Background()
			require.NoError(t, queue.Enqueue(ctx, messages...))

			got, err := queue.Dequeue(ctx, 2)
			require.NoError(t, err)
			assert.Equal(t, messages[:2], deliveryMessages(got))
			for _, delivery := range got {
				require.NoError(t, queue.Acknowledge(ctx, delivery))
			}
			got, err = queue.Dequeue(ctx, 2)
			require.NoError(t, err)
			assert.Equal(t, messages[2:], deliveryMessages(got))
			for _, delivery := range got {
				require.NoError(t, queue.Acknowledge(ctx, delivery))
			}
			got, err = queue.Dequeue(ctx, 2)
			require.NoError(t, err)
			assert.Empty(t, got)
		})
	}
}

func TestRedisEmailQueueRecoversCrashBeforeSend(t *testing.T) {
	client := redisClient(t)
	ctx := context.Background()
	crashed := platform.NewRedisEmailQueue(client, 3)
	message := service.EmailMessage{To: "crash@example.com", Subject: "Durable", Body: "keep me"}
	require.NoError(t, crashed.Enqueue(ctx, message))
	reserved, err := crashed.Dequeue(ctx, 1)
	require.NoError(t, err)
	require.Len(t, reserved, 1)

	restarted := platform.NewRedisEmailQueue(client, 3)
	recovered, err := restarted.Dequeue(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, []service.EmailMessage{message}, deliveryMessages(recovered))
	require.NoError(t, restarted.Acknowledge(ctx, recovered[0]))
}

func TestRedisEmailQueueDropsOnlyPoisonEntry(t *testing.T) {
	client := redisClient(t)
	ctx := context.Background()
	queue := platform.NewRedisEmailQueue(client, 3)
	first := service.EmailMessage{To: "first@example.com", Subject: "First"}
	second := service.EmailMessage{To: "second@example.com", Subject: "Second"}
	require.NoError(t, queue.Enqueue(ctx, first))
	require.NoError(t, client.RPush(ctx, "notifications:email:queue", "not-json").Err())
	require.NoError(t, queue.Enqueue(ctx, second))

	deliveries, err := queue.Dequeue(ctx, 3)
	require.NoError(t, err)
	assert.Equal(t, []service.EmailMessage{first, second}, deliveryMessages(deliveries))
	for _, delivery := range deliveries {
		require.NoError(t, queue.Acknowledge(ctx, delivery))
	}
	remaining, err := queue.Dequeue(ctx, 1)
	require.NoError(t, err)
	assert.Empty(t, remaining)
}

func TestRedisEmailQueueBoundsAttemptsAndDeadLetters(t *testing.T) {
	client := redisClient(t)
	ctx := context.Background()
	queue := platform.NewRedisEmailQueue(client, 3)
	require.NoError(t, queue.Enqueue(ctx, service.EmailMessage{To: "retry@example.com", Subject: "Retry"}))

	for attempt := 1; attempt <= 3; attempt++ {
		deliveries, err := queue.Dequeue(ctx, 1)
		require.NoError(t, err)
		require.Len(t, deliveries, 1)
		assert.Equal(t, attempt-1, deliveries[0].Attempts)
		require.NoError(t, queue.Release(ctx, deliveries[0], true))
	}
	deliveries, err := queue.Dequeue(ctx, 1)
	require.NoError(t, err)
	assert.Empty(t, deliveries)
	assert.Equal(t, int64(1), client.LLen(ctx, "notifications:email:dead").Val())
}

func openRedisEmailQueue(t *testing.T) service.EmailQueue {
	t.Helper()
	return platform.NewRedisEmailQueue(redisClient(t), 3)
}

func deliveryMessages(deliveries []service.EmailDelivery) []service.EmailMessage {
	messages := make([]service.EmailMessage, len(deliveries))
	for index, delivery := range deliveries {
		messages[index] = delivery.Message
	}
	return messages
}
