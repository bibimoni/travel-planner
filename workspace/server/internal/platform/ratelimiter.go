package platform

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const rateLimitPrefix = "auth:rate:"

type redisRateLimiter struct{ client *redis.Client }

func NewRedisRateLimiter(client *redis.Client) service.RateLimiter {
	return &redisRateLimiter{client: client}
}

var incrementRateLimit = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
if count == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return count <= tonumber(ARGV[2]) and 1 or 0
`)

func (s *redisRateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	if limit <= 0 || window <= 0 {
		return false, fmt.Errorf("rate limit and window must be positive")
	}
	allowed, err := incrementRateLimit.Run(ctx, s.client, []string{rateLimitPrefix + key}, window.Milliseconds(), limit).Int()
	if err != nil {
		return false, fmt.Errorf("increment rate limit: %w", err)
	}
	return allowed == 1, nil
}

func (s *redisRateLimiter) Check(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	if limit <= 0 || window <= 0 {
		return false, fmt.Errorf("rate limit and window must be positive")
	}
	count, err := s.client.Get(ctx, rateLimitPrefix+key).Int()
	if errors.Is(err, redis.Nil) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("check rate limit: %w", err)
	}
	return count < limit, nil
}

type memoryRate struct {
	startedAt time.Time
	count     int
}

type memoryRateLimiter struct {
	mu      sync.Mutex
	windows map[string]memoryRate
}

func NewMemoryRateLimiter() service.RateLimiter {
	return &memoryRateLimiter{windows: map[string]memoryRate{}}
}

func (s *memoryRateLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (bool, error) {
	if limit <= 0 || window <= 0 {
		return false, fmt.Errorf("rate limit and window must be positive")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	current := s.windows[key]
	if current.count == 0 || now.Sub(current.startedAt) >= window {
		current = memoryRate{startedAt: now}
	}
	current.count++
	s.windows[key] = current
	return current.count <= limit, nil
}

func (s *memoryRateLimiter) Check(_ context.Context, key string, limit int, window time.Duration) (bool, error) {
	if limit <= 0 || window <= 0 {
		return false, fmt.Errorf("rate limit and window must be positive")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.windows[key]
	return current.count < limit || current.count > 0 && time.Since(current.startedAt) >= window, nil
}
