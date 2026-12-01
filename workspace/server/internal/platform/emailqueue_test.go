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
			assert.Equal(t, messages[:2], got)
			got, err = queue.Dequeue(ctx, 2)
			require.NoError(t, err)
			assert.Equal(t, messages[2:], got)
			got, err = queue.Dequeue(ctx, 2)
			require.NoError(t, err)
			assert.Empty(t, got)
		})
	}
}

func openRedisEmailQueue(t *testing.T) service.EmailQueue {
	t.Helper()
	return platform.NewRedisEmailQueue(redisClient(t))
}
