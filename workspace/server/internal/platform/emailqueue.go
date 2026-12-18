package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const (
	emailQueueKey           = "notifications:email:queue"
	emailProcessingKey      = "notifications:email:processing"
	emailProcessingTimesKey = "notifications:email:processing_times"
	emailDeadLetterKey      = "notifications:email:dead"
)

type queuedEmail struct {
	ID       string               `json:"id,omitempty"`
	Message  service.EmailMessage `json:"message"`
	Attempts int                  `json:"attempts"`
}

type redisEmailQueue struct {
	client            *redis.Client
	maxAttempts       int
	limits            service.RateLimiter
	visibilityTimeout time.Duration
}

func NewRedisEmailQueue(client *redis.Client, maxAttempts int, visibilityTimeout time.Duration) service.EmailQueue {
	return &redisEmailQueue{client: client, maxAttempts: maxAttempts, visibilityTimeout: visibilityTimeout, limits: NewRedisRateLimiter(client)}
}

func (q *redisEmailQueue) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	return q.limits.Allow(ctx, key, limit, window)
}

func (q *redisEmailQueue) Check(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	return q.limits.Check(ctx, key, limit, window)
}

func (q *redisEmailQueue) Enqueue(ctx context.Context, messages ...service.EmailMessage) error {
	values := make([]interface{}, 0, len(messages))
	for _, message := range messages {
		encoded, err := json.Marshal(queuedEmail{ID: uuid.NewString(), Message: message})
		if err != nil {
			return fmt.Errorf("encode queued email: %w", err)
		}
		values = append(values, encoded)
	}
	if len(values) == 0 {
		return nil
	}
	if err := q.client.RPush(ctx, emailQueueKey, values...).Err(); err != nil {
		return fmt.Errorf("enqueue email: %w", err)
	}
	return nil
}

var recoverEmails = redis.NewScript(`
for _, value in ipairs(redis.call('ZRANGEBYSCORE', KEYS[2], '-inf', ARGV[1])) do
  if redis.call('LREM', KEYS[1], 1, value) == 1 then
    redis.call('ZREM', KEYS[2], value)
    redis.call('RPUSH', KEYS[3], value)
  end
end
for _, value in ipairs(redis.call('LRANGE', KEYS[1], 0, -1)) do
  if not redis.call('ZSCORE', KEYS[2], value) and redis.call('LREM', KEYS[1], 1, value) == 1 then
    redis.call('RPUSH', KEYS[3], value)
  end
end
return 0
`)

func (q *redisEmailQueue) recover(ctx context.Context) error {
	staleBefore := time.Now().Add(-q.visibilityTimeout).UnixMilli()
	keys := []string{emailProcessingKey, emailProcessingTimesKey, emailQueueKey}
	if err := recoverEmails.Run(ctx, q.client, keys, staleBefore).Err(); err != nil {
		return fmt.Errorf("recover expired processing emails: %w", err)
	}
	return nil
}

var reserveEmails = redis.NewScript(`
local deliveries = {}
for _ = 1, tonumber(ARGV[1]) do
  local value = redis.call('LMOVE', KEYS[1], KEYS[2], 'LEFT', 'LEFT')
  if not value then return deliveries end
  redis.call('ZADD', KEYS[3], ARGV[2], value)
  table.insert(deliveries, value)
end
return deliveries
`)

func (q *redisEmailQueue) Dequeue(ctx context.Context, max int) ([]service.EmailDelivery, error) {
	if max <= 0 {
		return nil, fmt.Errorf("email batch size must be positive")
	}
	if q.maxAttempts <= 0 || q.visibilityTimeout <= 0 {
		return nil, fmt.Errorf("email max attempts and visibility timeout must be positive")
	}
	if err := q.recover(ctx); err != nil {
		return nil, err
	}
	values, err := reserveEmails.Run(ctx, q.client,
		[]string{emailQueueKey, emailProcessingKey, emailProcessingTimesKey}, max, time.Now().UnixMilli()).StringSlice()
	if err != nil {
		return nil, fmt.Errorf("reserve queued emails: %w", err)
	}
	deliveries := make([]service.EmailDelivery, 0, len(values))
	for _, raw := range values {
		var entry queuedEmail
		if err := json.Unmarshal([]byte(raw), &entry); err != nil {
			logger.Get(ctx).Error().Err(err).Msg("drop malformed notification email")
			if err := q.discard(ctx, raw); err != nil {
				return nil, fmt.Errorf("drop malformed queued email: %w", err)
			}
			continue
		}
		if entry.Message.To == "" {
			// Entries from the previous unwrapped format remain readable during a rolling deploy.
			if err := json.Unmarshal([]byte(raw), &entry.Message); err != nil || entry.Message.To == "" {
				logger.Get(ctx).Error().Msg("drop notification email without a recipient")
				if err := q.discard(ctx, raw); err != nil {
					return nil, fmt.Errorf("drop incomplete queued email: %w", err)
				}
				continue
			}
		}
		deliveries = append(deliveries, service.EmailDelivery{Message: entry.Message, Attempts: entry.Attempts, Token: raw})
	}
	return deliveries, nil
}

var discardEmail = redis.NewScript(`
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then redis.call('ZREM', KEYS[2], ARGV[1]) end
return 0
`)

func (q *redisEmailQueue) discard(ctx context.Context, token string) error {
	return discardEmail.Run(ctx, q.client, []string{emailProcessingKey, emailProcessingTimesKey}, token).Err()
}

func (q *redisEmailQueue) Acknowledge(ctx context.Context, delivery service.EmailDelivery) error {
	keys := []string{emailProcessingKey, emailProcessingTimesKey}
	if err := discardEmail.Run(ctx, q.client, keys, delivery.Token).Err(); err != nil {
		return fmt.Errorf("acknowledge sent email: %w", err)
	}
	return nil
}

var releaseEmail = redis.NewScript(`
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then
  redis.call('ZREM', KEYS[2], ARGV[1])
  redis.call('RPUSH', KEYS[3], ARGV[2])
end
return 0
`)

func (q *redisEmailQueue) Release(ctx context.Context, delivery service.EmailDelivery, failed bool) error {
	entry := queuedEmail{ID: uuid.NewString()}
	_ = json.Unmarshal([]byte(delivery.Token), &entry)
	entry.Message, entry.Attempts = delivery.Message, delivery.Attempts
	destination := emailQueueKey
	if failed {
		entry.Attempts++
		if entry.Attempts >= q.maxAttempts {
			destination = emailDeadLetterKey
		}
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode released email: %w", err)
	}
	keys := []string{emailProcessingKey, emailProcessingTimesKey, destination}
	if err := releaseEmail.Run(ctx, q.client, keys, delivery.Token, encoded).Err(); err != nil {
		return fmt.Errorf("release reserved email: %w", err)
	}
	return nil
}

type memoryEmailQueue struct {
	mu          sync.Mutex
	pending     []service.EmailDelivery
	processing  []service.EmailDelivery
	maxAttempts int
	limits      service.RateLimiter
	nextToken   int
}

func NewMemoryEmailQueue() service.EmailQueue {
	return &memoryEmailQueue{maxAttempts: 3, limits: NewMemoryRateLimiter()}
}

func (q *memoryEmailQueue) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	return q.limits.Allow(ctx, key, limit, window)
}

func (q *memoryEmailQueue) Check(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	return q.limits.Check(ctx, key, limit, window)
}

func (q *memoryEmailQueue) Enqueue(_ context.Context, messages ...service.EmailMessage) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, message := range messages {
		q.nextToken++
		q.pending = append(q.pending, service.EmailDelivery{Message: message, Token: fmt.Sprint(q.nextToken)})
	}
	return nil
}

func (q *memoryEmailQueue) Dequeue(_ context.Context, max int) ([]service.EmailDelivery, error) {
	if max <= 0 {
		return nil, fmt.Errorf("email batch size must be positive")
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	count := min(max, len(q.pending))
	deliveries := append([]service.EmailDelivery(nil), q.pending[:count]...)
	q.processing = append(q.processing, deliveries...)
	q.pending = q.pending[count:]
	return deliveries, nil
}

func (q *memoryEmailQueue) Acknowledge(_ context.Context, delivery service.EmailDelivery) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.removeProcessing(delivery.Token)
	return nil
}

func (q *memoryEmailQueue) Release(_ context.Context, delivery service.EmailDelivery, failed bool) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.removeProcessing(delivery.Token)
	if failed {
		delivery.Attempts++
		if delivery.Attempts >= q.maxAttempts {
			return nil
		}
	}
	q.pending = append(q.pending, delivery)
	return nil
}

func (q *memoryEmailQueue) removeProcessing(token string) {
	for index, delivery := range q.processing {
		if delivery.Token == token {
			q.processing = append(q.processing[:index], q.processing[index+1:]...)
			return
		}
	}
}
