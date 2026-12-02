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

func NewRedisRateLimiter(client *redis.Client) service.LoginRateLimiter {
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

var reserveLogin = redis.NewScript(`
local pair = tonumber(redis.call('GET', KEYS[1]) or '0')
local identifier = tonumber(redis.call('GET', KEYS[2]) or '0')
if pair >= tonumber(ARGV[1]) or identifier >= tonumber(ARGV[2]) then return 0 end
if redis.call('INCR', KEYS[1]) == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[3]) end
if redis.call('INCR', KEYS[2]) == 1 then redis.call('PEXPIRE', KEYS[2], ARGV[3]) end
return 1
`)

var releaseLogin = redis.NewScript(`
for _, key in ipairs(KEYS) do
  if tonumber(redis.call('GET', key) or '0') > 0 then redis.call('DECR', key) end
end
return 0
`)

func (s *redisRateLimiter) AllowLogin(ctx context.Context, identifier, clientIP string, pairLimit, identifierLimit int, window time.Duration) (bool, error) {
	if pairLimit <= 0 || identifierLimit <= 0 || window <= 0 {
		return false, fmt.Errorf("login rate limits and window must be positive")
	}
	pairKey, identifierKey := loginRateKeys(identifier, clientIP)
	allowed, err := reserveLogin.Run(ctx, s.client, []string{rateLimitPrefix + pairKey, rateLimitPrefix + identifierKey},
		pairLimit, identifierLimit, window.Milliseconds()).Int()
	if err != nil {
		return false, fmt.Errorf("reserve login rate limit: %w", err)
	}
	return allowed == 1, nil
}

func (s *redisRateLimiter) ReleaseLogin(ctx context.Context, identifier, clientIP string) error {
	pairKey, identifierKey := loginRateKeys(identifier, clientIP)
	if err := releaseLogin.Run(ctx, s.client, []string{rateLimitPrefix + pairKey, rateLimitPrefix + identifierKey}).Err(); err != nil {
		return fmt.Errorf("release login rate limit: %w", err)
	}
	return nil
}

func loginRateKeys(identifier, clientIP string) (pair, identifierOnly string) {
	return "login:pair:" + identifier + "\x00" + clientIP, "login:identifier:" + identifier
}

type memoryRate struct {
	startedAt time.Time
	count     int
}

type memoryRateLimiter struct {
	mu      sync.Mutex
	windows map[string]memoryRate
}

func NewMemoryRateLimiter() service.LoginRateLimiter {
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

func (s *memoryRateLimiter) AllowLogin(_ context.Context, identifier, clientIP string, pairLimit, identifierLimit int, window time.Duration) (bool, error) {
	if pairLimit <= 0 || identifierLimit <= 0 || window <= 0 {
		return false, fmt.Errorf("login rate limits and window must be positive")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	pairKey, identifierKey := loginRateKeys(identifier, clientIP)
	now := time.Now()
	pair, identifierOnly := s.windows[pairKey], s.windows[identifierKey]
	if pair.count == 0 || now.Sub(pair.startedAt) >= window {
		pair = memoryRate{startedAt: now}
	}
	if identifierOnly.count == 0 || now.Sub(identifierOnly.startedAt) >= window {
		identifierOnly = memoryRate{startedAt: now}
	}
	if pair.count >= pairLimit || identifierOnly.count >= identifierLimit {
		return false, nil
	}
	pair.count++
	identifierOnly.count++
	s.windows[pairKey], s.windows[identifierKey] = pair, identifierOnly
	return true, nil
}

func (s *memoryRateLimiter) ReleaseLogin(_ context.Context, identifier, clientIP string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pairKey, identifierKey := loginRateKeys(identifier, clientIP)
	for _, key := range []string{pairKey, identifierKey} {
		current := s.windows[key]
		if current.count > 0 {
			current.count--
			s.windows[key] = current
		}
	}
	return nil
}
