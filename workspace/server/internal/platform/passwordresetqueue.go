package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const (
	passwordResetQueueKey           = "auth:password-reset:queue"
	passwordResetProcessingKey      = "auth:password-reset:processing"
	passwordResetProcessingTimesKey = "auth:password-reset:processing_times"
	passwordResetJobsKey            = "auth:password-reset:jobs"
	passwordResetDeadLetterKey      = "auth:password-reset:dead"
)

type queuedPasswordReset struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Attempts int    `json:"attempts"`
}

type redisPasswordResetQueue struct {
	client            *redis.Client
	capacity          int
	maxAttempts       int
	visibilityTimeout time.Duration
}

func NewRedisPasswordResetQueue(client *redis.Client, capacity, maxAttempts int, visibilityTimeout time.Duration) service.PasswordResetQueue {
	return &redisPasswordResetQueue{client: client, capacity: capacity, maxAttempts: maxAttempts, visibilityTimeout: visibilityTimeout}
}

var enqueuePasswordReset = redis.NewScript(`
if redis.call('HSETNX', KEYS[4], ARGV[2], ARGV[3]) == 0 then return 0 end
if redis.call('LLEN', KEYS[1]) + redis.call('LLEN', KEYS[2]) >= tonumber(ARGV[4]) then
  redis.call('HDEL', KEYS[4], ARGV[2])
  return 0
end
redis.call('RPUSH', KEYS[1], ARGV[1])
return 1
`)

func (q *redisPasswordResetQueue) Enqueue(ctx context.Context, email string) error {
	if q.capacity <= 0 {
		return fmt.Errorf("password reset queue capacity must be positive")
	}
	entry := queuedPasswordReset{ID: uuid.NewString(), Email: email}
	encoded, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode password reset job: %w", err)
	}
	keys := []string{passwordResetQueueKey, passwordResetProcessingKey, passwordResetProcessingTimesKey, passwordResetJobsKey}
	accepted, err := enqueuePasswordReset.Run(ctx, q.client, keys, encoded, email, entry.ID, q.capacity).Int()
	if err != nil {
		return fmt.Errorf("enqueue password reset job: %w", err)
	}
	if accepted == 0 {
		return service.ErrPasswordResetQueueFull
	}
	return nil
}

var recoverPasswordResets = redis.NewScript(`
for _, value in ipairs(redis.call('ZRANGEBYSCORE', KEYS[2], '-inf', ARGV[1])) do
  if redis.call('LREM', KEYS[1], 1, value) == 1 then
    redis.call('ZREM', KEYS[2], value)
    redis.call('RPUSH', KEYS[3], value)
  end
end
return 0
`)

var reservePasswordReset = redis.NewScript(`
local value = redis.call('LMOVE', KEYS[1], KEYS[2], 'LEFT', 'LEFT')
if not value then return nil end
redis.call('ZADD', KEYS[3], ARGV[1], value)
return value
`)

func (q *redisPasswordResetQueue) Dequeue(ctx context.Context) (*service.PasswordResetDelivery, error) {
	if q.maxAttempts <= 0 || q.visibilityTimeout <= 0 {
		return nil, fmt.Errorf("password reset max attempts and visibility timeout must be positive")
	}
	staleBefore := time.Now().Add(-q.visibilityTimeout).UnixMilli()
	recoverKeys := []string{passwordResetProcessingKey, passwordResetProcessingTimesKey, passwordResetQueueKey}
	if err := recoverPasswordResets.Run(ctx, q.client, recoverKeys, staleBefore).Err(); err != nil {
		return nil, fmt.Errorf("recover expired password reset jobs: %w", err)
	}
	reserveKeys := []string{passwordResetQueueKey, passwordResetProcessingKey, passwordResetProcessingTimesKey}
	raw, err := reservePasswordReset.Run(ctx, q.client, reserveKeys, time.Now().UnixMilli()).Text()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reserve password reset job: %w", err)
	}
	var entry queuedPasswordReset
	if err := json.Unmarshal([]byte(raw), &entry); err != nil || entry.Email == "" || entry.ID == "" {
		logger.Get(ctx).Error().Err(err).Msg("drop malformed password reset job")
		if discardErr := discardPasswordReset.Run(ctx, q.client,
			[]string{passwordResetProcessingKey, passwordResetProcessingTimesKey}, raw).Err(); discardErr != nil {
			return nil, fmt.Errorf("drop malformed password reset job: %w", discardErr)
		}
		return nil, nil
	}
	return &service.PasswordResetDelivery{ID: entry.ID, Email: entry.Email, Attempts: entry.Attempts, Token: raw}, nil
}

var discardPasswordReset = redis.NewScript(`
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then redis.call('ZREM', KEYS[2], ARGV[1]) end
return 0
`)

var acknowledgePasswordReset = redis.NewScript(`
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then redis.call('ZREM', KEYS[2], ARGV[1]) end
if redis.call('HGET', KEYS[3], ARGV[2]) == ARGV[3] then redis.call('HDEL', KEYS[3], ARGV[2]) end
return 0
`)

func (q *redisPasswordResetQueue) Acknowledge(ctx context.Context, delivery service.PasswordResetDelivery) error {
	keys := []string{passwordResetProcessingKey, passwordResetProcessingTimesKey, passwordResetJobsKey}
	if err := acknowledgePasswordReset.Run(ctx, q.client, keys, delivery.Token, delivery.Email, delivery.ID).Err(); err != nil {
		return fmt.Errorf("acknowledge password reset job: %w", err)
	}
	return nil
}

var releasePasswordReset = redis.NewScript(`
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then
  redis.call('ZREM', KEYS[2], ARGV[1])
  redis.call('RPUSH', KEYS[3], ARGV[2])
  if ARGV[5] == '1' and redis.call('HGET', KEYS[4], ARGV[3]) == ARGV[4] then redis.call('HDEL', KEYS[4], ARGV[3]) end
end
return 0
`)

func (q *redisPasswordResetQueue) Release(ctx context.Context, delivery service.PasswordResetDelivery, failed bool) error {
	entry := queuedPasswordReset{ID: delivery.ID, Email: delivery.Email, Attempts: delivery.Attempts}
	destination := passwordResetQueueKey
	dead := false
	if failed {
		entry.Attempts++
		if entry.Attempts >= q.maxAttempts {
			destination = passwordResetDeadLetterKey
			dead = true
		}
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode released password reset job: %w", err)
	}
	keys := []string{passwordResetProcessingKey, passwordResetProcessingTimesKey, destination, passwordResetJobsKey}
	args := []any{delivery.Token, encoded, delivery.Email, delivery.ID, "0"}
	if dead {
		args[4] = "1"
	}
	if err := releasePasswordReset.Run(ctx, q.client, keys, args...).Err(); err != nil {
		return fmt.Errorf("release password reset job: %w", err)
	}
	return nil
}
