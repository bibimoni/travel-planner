package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const (
	emailQueueKey      = "notifications:email:queue"
	emailProcessingKey = "notifications:email:processing"
	emailDeadLetterKey = "notifications:email:dead"
)

type queuedEmail struct {
	Message  service.EmailMessage `json:"message"`
	Attempts int                  `json:"attempts"`
}

type redisEmailQueue struct {
	client      *redis.Client
	maxAttempts int
	limits      service.RateLimiter
	recoverOnce sync.Once
	recoverErr  error
}

func NewRedisEmailQueue(client *redis.Client, maxAttempts int) service.EmailQueue {
	return &redisEmailQueue{client: client, maxAttempts: maxAttempts, limits: NewRedisRateLimiter(client)}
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
		encoded, err := json.Marshal(queuedEmail{Message: message})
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
while true do
  local value = redis.call('RPOPLPUSH', KEYS[1], KEYS[2])
  if not value then return 0 end
end
`)

func (q *redisEmailQueue) recover(ctx context.Context) error {
	q.recoverOnce.Do(func() {
		q.recoverErr = recoverEmails.Run(ctx, q.client, []string{emailProcessingKey, emailQueueKey}).Err()
	})
	if q.recoverErr != nil {
		return fmt.Errorf("recover processing emails: %w", q.recoverErr)
	}
	return nil
}

func (q *redisEmailQueue) Dequeue(ctx context.Context, max int) ([]service.EmailDelivery, error) {
	if max <= 0 {
		return nil, fmt.Errorf("email batch size must be positive")
	}
	if q.maxAttempts <= 0 {
		return nil, fmt.Errorf("email max attempts must be positive")
	}
	if err := q.recover(ctx); err != nil {
		return nil, err
	}
	deliveries := make([]service.EmailDelivery, 0, max)
	for len(deliveries) < max {
		raw, err := q.client.LMove(ctx, emailQueueKey, emailProcessingKey, "LEFT", "LEFT").Result()
		if err == redis.Nil {
			return deliveries, nil
		}
		if err != nil {
			return nil, fmt.Errorf("reserve queued email: %w", err)
		}
		var entry queuedEmail
		if err := json.Unmarshal([]byte(raw), &entry); err != nil {
			logger.Get(ctx).Error().Err(err).Msg("drop malformed notification email")
			if err := q.client.LRem(ctx, emailProcessingKey, 1, raw).Err(); err != nil {
				return nil, fmt.Errorf("drop malformed queued email: %w", err)
			}
			continue
		}
		if entry.Message.To == "" {
			// Entries from the previous unwrapped format remain readable during a rolling deploy.
			if err := json.Unmarshal([]byte(raw), &entry.Message); err != nil || entry.Message.To == "" {
				logger.Get(ctx).Error().Msg("drop notification email without a recipient")
				if err := q.client.LRem(ctx, emailProcessingKey, 1, raw).Err(); err != nil {
					return nil, fmt.Errorf("drop incomplete queued email: %w", err)
				}
				continue
			}
		}
		deliveries = append(deliveries, service.EmailDelivery{Message: entry.Message, Attempts: entry.Attempts, Token: raw})
	}
	return deliveries, nil
}

func (q *redisEmailQueue) Acknowledge(ctx context.Context, delivery service.EmailDelivery) error {
	if err := q.client.LRem(ctx, emailProcessingKey, 1, delivery.Token).Err(); err != nil {
		return fmt.Errorf("acknowledge sent email: %w", err)
	}
	return nil
}

var releaseEmail = redis.NewScript(`
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then
  redis.call('RPUSH', KEYS[2], ARGV[2])
end
return 0
`)

func (q *redisEmailQueue) Release(ctx context.Context, delivery service.EmailDelivery, failed bool) error {
	entry := queuedEmail{Message: delivery.Message, Attempts: delivery.Attempts}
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
	keys := []string{emailProcessingKey, destination}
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
