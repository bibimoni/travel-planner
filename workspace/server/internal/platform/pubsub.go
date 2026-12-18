package platform

import (
	"context"
	"fmt"
	"sync"

	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type redisPublisher struct{ client *redis.Client }

func NewRedisPublisher(client *redis.Client) service.Publisher {
	return &redisPublisher{client: client}
}

func (p *redisPublisher) Publish(ctx context.Context, channel string, payload []byte) error {
	if err := p.client.Publish(ctx, channel, payload).Err(); err != nil {
		return fmt.Errorf("publish %s: %w", channel, err)
	}
	return nil
}

type redisSubscriber struct{ client *redis.Client }

func NewRedisSubscriber(client *redis.Client) service.Subscriber {
	return &redisSubscriber{client: client}
}

func (s *redisSubscriber) Subscribe(ctx context.Context, channel string) (<-chan []byte, error) {
	pubsub := s.client.Subscribe(ctx, channel)
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		return nil, fmt.Errorf("subscribe %s: %w", channel, err)
	}
	messages := make(chan []byte)
	stop := context.AfterFunc(ctx, func() { _ = pubsub.Close() })
	source := pubsub.Channel()
	go func() {
		defer close(messages)
		defer stop()
		defer pubsub.Close()
		for {
			select {
			case message, ok := <-source:
				if !ok {
					return
				}
				select {
				case messages <- []byte(message.Payload):
				case <-ctx.Done():
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return messages, nil
}

type memorySubscription struct {
	done     chan struct{}
	messages chan []byte
}

// MemoryBroker is an in-process Publisher and Subscriber fake.
type MemoryBroker struct {
	mu          sync.RWMutex
	subscribers map[string]map[*memorySubscription]struct{}
}

func NewMemoryBroker() *MemoryBroker {
	return &MemoryBroker{subscribers: map[string]map[*memorySubscription]struct{}{}}
}

func (b *MemoryBroker) Publish(ctx context.Context, channel string, payload []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for subscriber := range b.subscribers[channel] {
		message := append([]byte(nil), payload...)
		select {
		case subscriber.messages <- message:
		case <-subscriber.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (b *MemoryBroker) Subscribe(ctx context.Context, channel string) (<-chan []byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	subscriber := &memorySubscription{done: make(chan struct{}), messages: make(chan []byte, 16)}
	b.mu.Lock()
	if b.subscribers[channel] == nil {
		b.subscribers[channel] = map[*memorySubscription]struct{}{}
	}
	b.subscribers[channel][subscriber] = struct{}{}
	b.mu.Unlock()
	context.AfterFunc(ctx, func() {
		close(subscriber.done)
		b.mu.Lock()
		delete(b.subscribers[channel], subscriber)
		if len(b.subscribers[channel]) == 0 {
			delete(b.subscribers, channel)
		}
		close(subscriber.messages)
		b.mu.Unlock()
	})
	return subscriber.messages, nil
}
