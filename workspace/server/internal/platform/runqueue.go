package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// The run queue is the reverse transport's inbox: Gin appends a run, the Harness takes it
// with one blocking move. Both Redis keys are shared by every api replica, so a run queued
// on one replica is claimable on another.
const (
	runPendingKey    = "harness:runs:pending"
	runProcessingKey = "harness:runs:processing"
	runLeaseKey      = "harness:runs:lease"
	runLivenessKey   = "harness:liveness"
	runPayloadPrefix = "harness:runs:payload:"
	runClaimedPrefix = "harness:runs:claimed:"
)

// reserveRun combines the lease and the cross-replica claimed marker.
var reserveRun = redis.NewScript(`
redis.call('ZADD', KEYS[1], tonumber(ARGV[2]), ARGV[1])
redis.call('SET', KEYS[2], '1', 'PX', ARGV[3])
return ARGV[1]
`)

// requeueAbandoned returns a claimed run whose lease expired: the Harness that took it is
// gone, and the run goes back to the head of the queue for the next one.
var requeueAbandoned = redis.NewScript(`
for _, value in ipairs(redis.call('ZRANGEBYSCORE', KEYS[3], '-inf', ARGV[1])) do
  if redis.call('LREM', KEYS[2], 1, value) == 1 then
    redis.call('LPUSH', KEYS[1], value)
  end
  redis.call('ZREM', KEYS[3], value)
end
return 0
`)

// requeueRun rolls back a reservation that could not be recorded.
var requeueRun = redis.NewScript(`
redis.call('LREM', KEYS[2], 1, ARGV[1])
redis.call('ZREM', KEYS[3], ARGV[1])
redis.call('LPUSH', KEYS[1], ARGV[1])
return 0
`)

// dropRun releases one run by id. ARGV[1] also removes it from pending when it was never
// claimed; claim data is kept during an abandoned-run requeue, but removed here.
var dropRun = redis.NewScript(`
local value = redis.call('GET', KEYS[4])
if value then
  if ARGV[1] == '1' then redis.call('LREM', KEYS[1], 1, value) end
  redis.call('LREM', KEYS[2], 1, value)
  redis.call('ZREM', KEYS[3], value)
end
redis.call('DEL', KEYS[4])
if ARGV[1] == '1' then redis.call('DEL', KEYS[5]) end
return 0
`)

type redisRunQueue struct {
	client *redis.Client
	lease  time.Duration
}

func NewRedisRunQueue(client *redis.Client, lease time.Duration) service.RunQueue {
	return &redisRunQueue{client: client, lease: lease}
}

func (q *redisRunQueue) Enqueue(ctx context.Context, message service.RunMessage) error {
	if err := q.requeue(ctx); err != nil {
		return err
	}
	encoded, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode queued run: %w", err)
	}
	_, err = q.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.Set(ctx, runPayloadPrefix+message.RunID, encoded, 0)
		pipe.Del(ctx, runClaimedPrefix+message.RunID)
		pipe.RPush(ctx, runPendingKey, encoded)
		return nil
	})
	if err != nil {
		return fmt.Errorf("enqueue run: %w", err)
	}
	return nil
}

func (q *redisRunQueue) Claim(ctx context.Context, wait time.Duration) (service.RunMessage, bool, error) {
	if err := q.requeue(ctx); err != nil {
		return service.RunMessage{}, false, err
	}
	// BLMOVE is a plain command, not a script: inside a script Redis refuses to block and
	// answers at once, which would turn every empty claim into a busy poll.
	claimed, err := q.pop(ctx, wait)
	if errors.Is(err, redis.Nil) {
		return service.RunMessage{}, false, nil
	}
	if err != nil {
		return service.RunMessage{}, false, fmt.Errorf("claim run: %w", err)
	}
	return q.reserve(ctx, claimed)
}

// pop takes one run off the queue: a blocking move when wait is positive, a plain one
// otherwise.
func (q *redisRunQueue) pop(ctx context.Context, wait time.Duration) (string, error) {
	if wait > 0 {
		return q.client.BLMove(ctx, runPendingKey, runProcessingKey, "LEFT", "LEFT", wait).Result()
	}
	return q.client.LMove(ctx, runPendingKey, runProcessingKey, "LEFT", "LEFT").Result()
}

func (q *redisRunQueue) reserve(ctx context.Context, claimed string) (service.RunMessage, bool, error) {
	var message service.RunMessage
	if err := json.Unmarshal([]byte(claimed), &message); err != nil {
		logger.Get(ctx).Error().Err(err).Msg("drop malformed queued run")
		_ = q.client.LRem(ctx, runProcessingKey, 1, claimed).Err()
		_ = q.client.ZRem(ctx, runLeaseKey, claimed).Err()
		return service.RunMessage{}, false, fmt.Errorf("decode queued run: %w", err)
	}
	if message.RunID == "" {
		return service.RunMessage{}, false, errors.New("claimed run has no id")
	}
	keys := []string{runLeaseKey, runClaimedPrefix + message.RunID}
	lease := q.lease.Milliseconds()
	if err := reserveRun.Run(ctx, q.client, keys, claimed, time.Now().Add(q.lease).UnixMilli(), lease).Err(); err != nil {
		_, _ = requeueRun.Run(context.WithoutCancel(ctx), q.client,
			[]string{runPendingKey, runProcessingKey, runLeaseKey}, claimed).Result()
		return service.RunMessage{}, false, fmt.Errorf("reserve claimed run: %w", err)
	}
	return message, true, nil
}

func (q *redisRunQueue) Touch(ctx context.Context, ttl time.Duration) error {
	if err := q.client.Set(ctx, runLivenessKey, "1", ttl).Err(); err != nil {
		return fmt.Errorf("stamp harness liveness: %w", err)
	}
	return nil
}

func (q *redisRunQueue) Claimed(ctx context.Context, runID string) (bool, error) {
	exists, err := q.client.Exists(ctx, runClaimedPrefix+runID).Result()
	if err != nil {
		return false, fmt.Errorf("read run claim: %w", err)
	}
	return exists == 1, nil
}

func (q *redisRunQueue) Release(ctx context.Context, runID string) error {
	return q.drop(ctx, runID, false)
}

func (q *redisRunQueue) Discard(ctx context.Context, runID string) error {
	return q.drop(ctx, runID, true)
}

func (q *redisRunQueue) drop(ctx context.Context, runID string, pending bool) error {
	removePending := "0"
	if pending {
		removePending = "1"
	}
	keys := []string{runPendingKey, runProcessingKey, runLeaseKey, runPayloadPrefix + runID, runClaimedPrefix + runID}
	if err := dropRun.Run(ctx, q.client, keys, removePending).Err(); err != nil {
		return fmt.Errorf("release run: %w", err)
	}
	return nil
}

func (q *redisRunQueue) Alive(ctx context.Context) (bool, error) {
	exists, err := q.client.Exists(ctx, runLivenessKey).Result()
	if err != nil {
		return false, fmt.Errorf("read harness liveness: %w", err)
	}
	return exists == 1, nil
}

func (q *redisRunQueue) requeue(ctx context.Context) error {
	keys := []string{runPendingKey, runProcessingKey, runLeaseKey}
	if err := requeueAbandoned.Run(ctx, q.client, keys, time.Now().UnixMilli()).Err(); err != nil {
		return fmt.Errorf("requeue abandoned runs: %w", err)
	}
	return nil
}

// fanout publishes one run's events to the api replicas hosting its browsers and hands
// them to this process's own subscribers.
type runEvent struct {
	RunID string `json:"run_id"`
	Event []byte `json:"event"`
}

type redisFanout struct{ client *redis.Client }

func NewRedisFanout(client *redis.Client) service.EventFanout {
	return &redisFanout{client: client}
}

func (f *redisFanout) Publish(ctx context.Context, runID string, event []byte) error {
	encoded, err := json.Marshal(runEvent{RunID: runID, Event: event})
	if err != nil {
		return fmt.Errorf("encode run event: %w", err)
	}
	if err := f.client.Publish(ctx, fanoutChannel(runID), encoded).Err(); err != nil {
		return fmt.Errorf("publish run event: %w", err)
	}
	return nil
}

// Subscribe opens one Redis subscription per run channel and closes it when the run ends,
// so a replica only pays for the runs it is actually streaming.
func (f *redisFanout) Subscribe(ctx context.Context, runID string) (<-chan []byte, error) {
	pubsub := f.client.Subscribe(ctx, fanoutChannel(runID))
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		return nil, fmt.Errorf("subscribe to run %s: %w", runID, err)
	}
	messages := make(chan []byte)
	source := pubsub.Channel()
	go func() {
		defer close(messages)
		defer pubsub.Close()
		for {
			select {
			case message, ok := <-source:
				if !ok {
					return
				}
				var event runEvent
				if err := json.Unmarshal([]byte(message.Payload), &event); err != nil {
					continue
				}
				select {
				case messages <- event.Event:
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

func fanoutChannel(runID string) string { return "run:" + runID + ":events" }

// memoryFanout is the in-process fake for tests that do not run Redis.
type memoryFanout struct{ broker *MemoryBroker }

func NewMemoryFanout() service.EventFanout { return &memoryFanout{broker: NewMemoryBroker()} }

func (f *memoryFanout) Publish(ctx context.Context, runID string, event []byte) error {
	return f.broker.Publish(ctx, runID, event)
}

func (f *memoryFanout) Subscribe(ctx context.Context, runID string) (<-chan []byte, error) {
	return f.broker.Subscribe(ctx, runID)
}
