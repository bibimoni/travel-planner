package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// EmbeddingQueueConfig is every Redis key and bound of the embedding queue.
type EmbeddingQueueConfig struct {
	Name              string
	ProcessingName    string
	DeadName          string
	Capacity          int
	MaxAttempts       int
	VisibilityTimeout time.Duration
}

type redisEmbeddingQueue struct {
	client *redis.Client
	config EmbeddingQueueConfig
}

type queuedEmbedding struct {
	Job       service.EmbeddingJob `json:"job"`
	Attempts  int                  `json:"attempts"`
	LastError string               `json:"last_error,omitempty"`
}

func NewRedisEmbeddingQueue(client *redis.Client, config EmbeddingQueueConfig) service.EmbeddingJobQueue {
	return &redisEmbeddingQueue{client: client, config: config}
}

func (q *redisEmbeddingQueue) leaseName() string { return q.config.ProcessingName + ":times" }

var enqueueEmbedding = redis.NewScript(`
if redis.call('LLEN', KEYS[1]) + redis.call('LLEN', KEYS[2]) >= tonumber(ARGV[2]) then return 0 end
redis.call('RPUSH', KEYS[1], ARGV[1])
return 1
`)

func (q *redisEmbeddingQueue) EnqueuePlace(ctx context.Context, placeID string) error {
	return q.enqueue(ctx, service.EmbeddingJob{Kind: service.EmbeddingPlace, PlaceID: placeID})
}

func (q *redisEmbeddingQueue) EnqueuePreference(ctx context.Context, userID string) error {
	return q.enqueue(ctx, service.EmbeddingJob{Kind: service.EmbeddingPreference, UserID: userID})
}

func (q *redisEmbeddingQueue) EnqueueRequirement(ctx context.Context, userID, tripID string) error {
	return q.enqueue(ctx, service.EmbeddingJob{Kind: service.EmbeddingRequirement, UserID: userID, TripID: tripID})
}

func (q *redisEmbeddingQueue) enqueue(ctx context.Context, job service.EmbeddingJob) error {
	if q.config.Capacity <= 0 {
		return errors.New("embedding queue capacity must be positive")
	}
	if job.ID == "" {
		job.ID = uuid.NewString()
	}
	encoded, err := json.Marshal(queuedEmbedding{Job: job})
	if err != nil {
		return fmt.Errorf("encode embedding job: %w", err)
	}
	accepted, err := enqueueEmbedding.Run(ctx, q.client,
		[]string{q.config.Name, q.config.ProcessingName}, encoded, q.config.Capacity).Int()
	if err != nil {
		return fmt.Errorf("enqueue embedding job: %w", err)
	}
	if accepted == 0 {
		return service.ErrEmbeddingQueueFull
	}
	return nil
}

var recoverEmbeddings = redis.NewScript(`
for _, value in ipairs(redis.call('ZRANGEBYSCORE', KEYS[2], '-inf', ARGV[1])) do
  if redis.call('LREM', KEYS[1], 1, value) == 1 then
    redis.call('ZREM', KEYS[2], value)
    redis.call('RPUSH', KEYS[3], value)
  end
end
for _, value in ipairs(redis.call('LRANGE', KEYS[1], 0, -1)) do
  if not redis.call('ZSCORE', KEYS[2], value) then redis.call('ZADD', KEYS[2], ARGV[2], value) end
end
return 0
`)

var reserveEmbeddings = redis.NewScript(`
local deliveries = {}
for _ = 1, tonumber(ARGV[1]) do
  local value = redis.call('LMOVE', KEYS[1], KEYS[2], 'LEFT', 'LEFT')
  if not value then return deliveries end
  redis.call('ZADD', KEYS[3], ARGV[2], value)
  table.insert(deliveries, value)
end
return deliveries
`)

func (q *redisEmbeddingQueue) Dequeue(ctx context.Context, max int) ([]service.EmbeddingDelivery, error) {
	if max <= 0 || q.config.MaxAttempts <= 0 || q.config.VisibilityTimeout <= 0 {
		return nil, errors.New("embedding batch, max attempts and visibility timeout must be positive")
	}
	now := time.Now()
	if err := recoverEmbeddings.Run(ctx, q.client,
		[]string{q.config.ProcessingName, q.leaseName(), q.config.Name},
		now.Add(-q.config.VisibilityTimeout).UnixMilli(), now.UnixMilli()).Err(); err != nil {
		return nil, fmt.Errorf("recover embedding jobs: %w", err)
	}
	values, err := reserveEmbeddings.Run(ctx, q.client,
		[]string{q.config.Name, q.config.ProcessingName, q.leaseName()}, max, now.UnixMilli()).StringSlice()
	if err != nil {
		return nil, fmt.Errorf("reserve embedding jobs: %w", err)
	}
	deliveries := make([]service.EmbeddingDelivery, 0, len(values))
	for _, raw := range values {
		var entry queuedEmbedding
		valid := json.Unmarshal([]byte(raw), &entry) == nil && entry.Job.ID != "" && entry.Job.Kind != ""
		if !valid {
			if err := releaseEmbedding.Run(ctx, q.client,
				[]string{q.config.ProcessingName, q.leaseName(), q.config.DeadName}, raw, raw).Err(); err != nil {
				return deliveries, fmt.Errorf("dead-letter malformed embedding job: %w", err)
			}
			continue
		}
		deliveries = append(deliveries, service.EmbeddingDelivery{Job: entry.Job, Attempts: entry.Attempts, Token: raw})
	}
	return deliveries, nil
}

var discardEmbedding = redis.NewScript(`
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then redis.call('ZREM', KEYS[2], ARGV[1]) end
return 0
`)

func (q *redisEmbeddingQueue) Acknowledge(ctx context.Context, delivery service.EmbeddingDelivery) error {
	if err := discardEmbedding.Run(ctx, q.client,
		[]string{q.config.ProcessingName, q.leaseName()}, delivery.Token).Err(); err != nil {
		return fmt.Errorf("acknowledge embedding job: %w", err)
	}
	return nil
}

var releaseEmbedding = redis.NewScript(`
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then
  redis.call('ZREM', KEYS[2], ARGV[1])
  redis.call('RPUSH', KEYS[3], ARGV[2])
end
return 0
`)

func (q *redisEmbeddingQueue) Release(ctx context.Context, delivery service.EmbeddingDelivery, reason string) error {
	entry := queuedEmbedding{Job: delivery.Job, Attempts: delivery.Attempts + 1, LastError: reason}
	destination := q.config.Name
	if entry.Attempts >= q.config.MaxAttempts {
		destination = q.config.DeadName
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode released embedding job: %w", err)
	}
	if err := releaseEmbedding.Run(ctx, q.client,
		[]string{q.config.ProcessingName, q.leaseName(), destination}, delivery.Token, encoded).Err(); err != nil {
		return fmt.Errorf("release embedding job: %w", err)
	}
	return nil
}

func (q *redisEmbeddingQueue) Pending(ctx context.Context) (int64, error) {
	pending, err := q.client.LLen(ctx, q.config.Name).Result()
	if err != nil {
		return 0, fmt.Errorf("count pending embedding jobs: %w", err)
	}
	processing, err := q.client.LLen(ctx, q.config.ProcessingName).Result()
	if err != nil {
		return 0, fmt.Errorf("count processing embedding jobs: %w", err)
	}
	return pending + processing, nil
}
