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

func TestRateLimiter(t *testing.T) {
	for _, tc := range []struct {
		name string
		open func(t *testing.T) service.RateLimiter
	}{
		{name: "memory", open: func(t *testing.T) service.RateLimiter { return platform.NewMemoryRateLimiter() }},
		{name: "redis", open: openRedisRateLimiter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			limiter := tc.open(t)
			ctx := context.Background()

			allowed, err := limiter.Allow(ctx, "login:a@example.com", 2, 30*time.Millisecond)
			require.NoError(t, err)
			assert.True(t, allowed)
			allowed, err = limiter.Allow(ctx, "login:a@example.com", 2, 30*time.Millisecond)
			require.NoError(t, err)
			assert.True(t, allowed)
			allowed, err = limiter.Allow(ctx, "login:a@example.com", 2, 30*time.Millisecond)
			require.NoError(t, err)
			assert.False(t, allowed)
			allowed, err = limiter.Allow(ctx, "login:other@example.com", 2, 30*time.Millisecond)
			require.NoError(t, err)
			assert.True(t, allowed, "one identifier does not consume another's budget")

			require.Eventually(t, func() bool {
				allowed, err := limiter.Allow(ctx, "login:a@example.com", 2, 30*time.Millisecond)
				return err == nil && allowed
			}, time.Second, 10*time.Millisecond)
		})
	}
}

func TestRateLimiterCheckDoesNotConsume(t *testing.T) {
	for _, tc := range []struct {
		name string
		open func(t *testing.T) service.RateLimiter
	}{
		{name: "memory", open: func(t *testing.T) service.RateLimiter { return platform.NewMemoryRateLimiter() }},
		{name: "redis", open: openRedisRateLimiter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			limiter := tc.open(t)
			ctx := context.Background()
			for attempt := 0; attempt < 3; attempt++ {
				allowed, err := limiter.Check(ctx, "login:successful@example.com", 2, time.Minute)
				require.NoError(t, err)
				assert.True(t, allowed, "checking the current failure count does not increment it")
			}
			for attempt := 0; attempt < 2; attempt++ {
				allowed, err := limiter.Allow(ctx, "login:successful@example.com", 2, time.Minute)
				require.NoError(t, err)
				assert.True(t, allowed)
			}
			allowed, err := limiter.Check(ctx, "login:successful@example.com", 2, time.Minute)
			require.NoError(t, err)
			assert.False(t, allowed)
		})
	}
}

func openRedisRateLimiter(t *testing.T) service.RateLimiter {
	t.Helper()
	return platform.NewRedisRateLimiter(redisClient(t))
}
