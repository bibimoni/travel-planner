package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const (
	runJournalPrefix = "harness:runs:journal:"
	runClosedPrefix  = "harness:runs:closed:"
)

// appendRunJournal serializes aggregation and fanout across replicas. A terminal batch is
// held back until its owner has stored the final answer; later batches become no-ops.
var appendRunJournal = redis.NewScript(`
if redis.call('EXISTS', KEYS[2]) == 1 then return 0 end
for i = 4, #ARGV, 2 do
  redis.call('RPUSH', KEYS[1], ARGV[i])
  if ARGV[2] == '0' then redis.call('PUBLISH', ARGV[1], ARGV[i + 1]) end
end
redis.call('PEXPIRE', KEYS[1], ARGV[3])
if ARGV[2] == '1' then
  redis.call('SET', KEYS[2], '1', 'PX', ARGV[3])
  return 2
end
return 1
`)

// closeRunJournal gives one timeout the buffered events and rejects every later append.
var closeRunJournal = redis.NewScript(`
if redis.call('EXISTS', KEYS[2]) == 1 then return 0 end
redis.call('SET', KEYS[2], '1', 'PX', ARGV[1])
redis.call('PEXPIRE', KEYS[1], ARGV[1])
return 1
`)

type redisEventJournal struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisEventJournal(client *redis.Client, ttl time.Duration) service.EventJournal {
	return &redisEventJournal{client: client, ttl: ttl}
}

func (j *redisEventJournal) Append(ctx context.Context, runID string, events [][]byte, terminal bool) (bool, [][]byte, error) {
	isTerminal := "0"
	if terminal {
		isTerminal = "1"
	}
	args := make([]any, 0, 3+len(events)*2)
	args = append(args, fanoutChannel(runID), isTerminal, j.ttl.Milliseconds())
	for _, event := range events {
		published, err := json.Marshal(runEvent{RunID: runID, Event: event})
		if err != nil {
			return false, nil, fmt.Errorf("encode run event: %w", err)
		}
		args = append(args, event, published)
	}
	keys := []string{runJournalPrefix + runID, runClosedPrefix + runID}
	outcome, err := appendRunJournal.Run(ctx, j.client, keys, args...).Int()
	if err != nil {
		return false, nil, fmt.Errorf("append run journal: %w", err)
	}
	if outcome == 0 {
		return false, nil, nil
	}
	if outcome == 1 {
		return true, nil, nil
	}
	history, err := j.history(ctx, runID)
	return true, history, err
}

func (j *redisEventJournal) Close(ctx context.Context, runID string) (bool, [][]byte, error) {
	keys := []string{runJournalPrefix + runID, runClosedPrefix + runID}
	owned, err := closeRunJournal.Run(ctx, j.client, keys, j.ttl.Milliseconds()).Int()
	if err != nil {
		return false, nil, fmt.Errorf("close run journal: %w", err)
	}
	if owned == 0 {
		return false, nil, nil
	}
	history, err := j.history(ctx, runID)
	return true, history, err
}

func (j *redisEventJournal) history(ctx context.Context, runID string) ([][]byte, error) {
	stored, err := j.client.LRange(ctx, runJournalPrefix+runID, 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("read run journal: %w", err)
	}
	events := make([][]byte, 0, len(stored))
	for _, event := range stored {
		events = append(events, []byte(event))
	}
	return events, nil
}
