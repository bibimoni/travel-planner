package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const emailQueueKey = "notifications:email:queue"

type redisEmailQueue struct{ client *redis.Client }

func NewRedisEmailQueue(client *redis.Client) service.EmailQueue {
	return &redisEmailQueue{client: client}
}

func (q *redisEmailQueue) Enqueue(ctx context.Context, messages ...service.EmailMessage) error {
	if len(messages) == 0 {
		return nil
	}
	values := make([]interface{}, 0, len(messages))
	for _, message := range messages {
		encoded, err := json.Marshal(message)
		if err != nil {
			return fmt.Errorf("encode queued email: %w", err)
		}
		values = append(values, encoded)
	}
	if err := q.client.RPush(ctx, emailQueueKey, values...).Err(); err != nil {
		return fmt.Errorf("enqueue email: %w", err)
	}
	return nil
}

func (q *redisEmailQueue) Dequeue(ctx context.Context, max int) ([]service.EmailMessage, error) {
	if max <= 0 {
		return nil, fmt.Errorf("email batch size must be positive")
	}
	values, err := q.client.LPopCount(ctx, emailQueueKey, max).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("dequeue email: %w", err)
	}
	messages := make([]service.EmailMessage, 0, len(values))
	for _, value := range values {
		var message service.EmailMessage
		if err := json.Unmarshal([]byte(value), &message); err != nil {
			return nil, fmt.Errorf("decode queued email: %w", err)
		}
		messages = append(messages, message)
	}
	return messages, nil
}

type memoryEmailQueue struct {
	mu       sync.Mutex
	messages []service.EmailMessage
}

func NewMemoryEmailQueue() service.EmailQueue {
	return &memoryEmailQueue{}
}

func (q *memoryEmailQueue) Enqueue(_ context.Context, messages ...service.EmailMessage) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.messages = append(q.messages, messages...)
	return nil
}

func (q *memoryEmailQueue) Dequeue(_ context.Context, max int) ([]service.EmailMessage, error) {
	if max <= 0 {
		return nil, fmt.Errorf("email batch size must be positive")
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	count := min(max, len(q.messages))
	messages := append([]service.EmailMessage(nil), q.messages[:count]...)
	q.messages = q.messages[count:]
	return messages, nil
}
