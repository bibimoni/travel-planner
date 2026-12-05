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

func TestPublisherSubscriber(t *testing.T) {
	for _, tc := range []struct {
		name string
		open func(t *testing.T) (service.Publisher, service.Subscriber)
	}{
		{name: "memory", open: func(t *testing.T) (service.Publisher, service.Subscriber) {
			broker := platform.NewMemoryBroker()
			return broker, broker
		}},
		{name: "redis", open: openRedisPubSub},
	} {
		t.Run(tc.name, func(t *testing.T) {
			publisher, subscriber := tc.open(t)
			ctx, cancel := context.WithCancel(context.Background())
			first, err := subscriber.Subscribe(ctx, "notifications:user-1")
			require.NoError(t, err)
			second, err := subscriber.Subscribe(ctx, "notifications:user-1")
			require.NoError(t, err)

			payload := []byte(`{"type":"friend_request.received"}`)
			require.NoError(t, publisher.Publish(ctx, "notifications:user-1", payload))
			assertReceive(t, first, payload)
			assertReceive(t, second, payload)

			cancel()
			assertClosed(t, first)
			assertClosed(t, second)
		})
	}
}

func assertReceive(t *testing.T, messages <-chan []byte, want []byte) {
	t.Helper()
	select {
	case message, ok := <-messages:
		require.True(t, ok)
		assert.Equal(t, want, message)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for published message")
	}
}

func assertClosed(t *testing.T, messages <-chan []byte) {
	t.Helper()
	select {
	case _, ok := <-messages:
		assert.False(t, ok)
	case <-time.After(2 * time.Second):
		t.Fatal("subscription did not close after cancellation")
	}
}

func openRedisPubSub(t *testing.T) (service.Publisher, service.Subscriber) {
	t.Helper()
	client := redisClient(t)
	return platform.NewRedisPublisher(client), platform.NewRedisSubscriber(client)
}
