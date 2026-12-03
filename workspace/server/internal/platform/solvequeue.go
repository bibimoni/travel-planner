package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// SolveQueue is the Redis side of the solver queue: Gin pushes jobs, the Rust worker
// solves them, and every api replica collects the results.
//
// Collection is durable: LMOVE moves a result into a processing list under a lease, and
// only a committed database write removes it. A collector that dies in between loses
// nothing — the next sweep returns the entry once its lease ran out.

var recoverSolveResults = redis.NewScript(`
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

var takeSolveResults = redis.NewScript(`
local results = {}
for _ = 1, tonumber(ARGV[1]) do
  local value = redis.call('LMOVE', KEYS[1], KEYS[2], 'LEFT', 'LEFT')
  if not value then return results end
  redis.call('ZADD', KEYS[3], ARGV[2], value)
  table.insert(results, value)
end
return results
`)

var discardSolveResult = redis.NewScript(`
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then redis.call('ZREM', KEYS[2], ARGV[1]) end
return 0
`)

var releaseSolveResult = redis.NewScript(`
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then
  redis.call('ZREM', KEYS[2], ARGV[1])
  redis.call('RPUSH', KEYS[3], ARGV[2])
end
return 0
`)

// SolveQueueConfig is every key and bound of the queue, from config/plans.queue.
type SolveQueueConfig struct {
	Name              string
	ResultsName       string
	ProcessingName    string
	DeadName          string
	VisibilityTimeout time.Duration
	MaxAttempts       int
}

// CollectedResult is one result taken from the results list, with the raw entry that keeps
// it visible to the other replicas until this one settles it.
type CollectedResult struct {
	Output   service.SolveOutput
	Handle   string
	Attempts int
}

// SolveCollector is the collecting half of the queue. service.SolveQueue is the worker's
// side of the same keys; the collector needs the lease handle that contract does not carry.
type SolveCollector interface {
	// CollectAll takes up to max results, oldest first, each under a lease.
	CollectAll(ctx context.Context, max int) ([]CollectedResult, error)
	// Acknowledge removes a result after its database work committed.
	Acknowledge(ctx context.Context, result CollectedResult) error
	// Release returns a result for another attempt, or dead-letters it when it has none left.
	Release(ctx context.Context, result CollectedResult, reason string) error
}

type redisSolveQueue struct {
	client *redis.Client
	config SolveQueueConfig
}

func NewRedisSolveQueue(client *redis.Client, config SolveQueueConfig) service.SolveQueue {
	return &redisSolveQueue{client: client, config: config}
}

func NewRedisSolveCollector(client *redis.Client, config SolveQueueConfig) SolveCollector {
	return &redisSolveQueue{client: client, config: config}
}

func (q *redisSolveQueue) keys() (results, processing, times string) {
	return q.config.ResultsName, q.config.ProcessingName, q.config.ProcessingName + ":times"
}

// Enqueue pushes one job, in the entry shape the worker's `queue.rs` decodes.
func (q *redisSolveQueue) Enqueue(ctx context.Context, job service.SolverJob) error {
	entry, err := json.Marshal(service.SolverJobEntry{Job: job})
	if err != nil {
		return fmt.Errorf("encode solve job: %w", err)
	}
	if err := q.client.RPush(ctx, q.config.Name, entry).Err(); err != nil {
		return fmt.Errorf("enqueue solve job: %w", err)
	}
	return nil
}

// Collect is the worker-side contract: it takes results and settles them at once, so the
// API's durable path is CollectAll instead.
func (q *redisSolveQueue) Collect(ctx context.Context, max int) ([]service.SolveOutput, error) {
	collected, err := q.CollectAll(ctx, max)
	if err != nil {
		return nil, err
	}
	outputs := make([]service.SolveOutput, 0, len(collected))
	for _, result := range collected {
		_ = q.Release(ctx, result, "settled without a database write")
		outputs = append(outputs, result.Output)
	}
	return outputs, nil
}

func (q *redisSolveQueue) CollectAll(ctx context.Context, max int) ([]CollectedResult, error) {
	if max <= 0 {
		return nil, nil
	}
	if q.config.VisibilityTimeout <= 0 {
		return nil, fmt.Errorf("plans.queue.visibility_timeout must be positive")
	}
	results, processing, times := q.keys()
	if err := recoverSolveResults.Run(ctx, q.client, []string{processing, times, results},
		time.Now().Add(-q.config.VisibilityTimeout).UnixMilli()).Err(); err != nil {
		return nil, fmt.Errorf("recover solve results: %w", err)
	}
	raw, err := takeSolveResults.Run(ctx, q.client, []string{results, processing, times},
		max, time.Now().UnixMilli()).StringSlice()
	if err != nil {
		return nil, fmt.Errorf("take solve results: %w", err)
	}
	collected := make([]CollectedResult, 0, len(raw))
	for _, handle := range raw {
		var entry solveResultEntry
		if err := json.Unmarshal([]byte(handle), &entry); err != nil || entry.PlanID == "" {
			// A result nobody can route has no plan to settle: dead-letter it on sight, so
			// one bad entry never blocks the ones behind it.
			logger.Get(ctx).Error().Err(err).Msg("drop malformed solve result")
			if err := releaseSolveResult.Run(ctx, q.client, []string{processing, times, q.config.DeadName}, handle, handle).Err(); err != nil {
				return collected, fmt.Errorf("dead-letter malformed solve result: %w", err)
			}
			continue
		}
		collected = append(collected, CollectedResult{Output: entry.SolveOutput, Handle: handle, Attempts: entry.Attempts})
	}
	return collected, nil
}

func (q *redisSolveQueue) Acknowledge(ctx context.Context, result CollectedResult) error {
	_, processing, times := q.keys()
	if err := discardSolveResult.Run(ctx, q.client, []string{processing, times}, result.Handle).Err(); err != nil {
		return fmt.Errorf("acknowledge solve result: %w", err)
	}
	return nil
}

// Release gives a result one more attempt after a rolled-back write; once its attempts are
// used up it is dead-lettered with the reason, never retried forever.
func (q *redisSolveQueue) Release(ctx context.Context, result CollectedResult, reason string) error {
	_, processing, times := q.keys()
	attempts := result.Attempts + 1
	destination := q.config.ResultsName
	if attempts >= q.config.MaxAttempts {
		destination = q.config.DeadName
	}
	encoded, err := encodeSolveResult(result.Output, attempts, reason)
	if err != nil {
		return err
	}
	if err := releaseSolveResult.Run(ctx, q.client, []string{processing, times, destination},
		result.Handle, encoded).Err(); err != nil {
		return fmt.Errorf("release solve result: %w", err)
	}
	return nil
}

// solveResultEntry reads a results list entry: the worker publishes the bare output, and
// an entry Gin gave back carries how many times it already tried it.
type solveResultEntry struct {
	service.SolveOutput
	Attempts  int    `json:"attempts,omitempty"`
	LastError string `json:"last_error,omitempty"`
}

// requeuedResult is the same shape written back: diverging field names would make the
// second decode fail, so the encoding is checked by a test.
func encodeSolveResult(output service.SolveOutput, attempts int, reason string) (string, error) {
	base, err := json.Marshal(output)
	if err != nil {
		return "", fmt.Errorf("encode solve output: %w", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(base, &fields); err != nil {
		return "", fmt.Errorf("re-read solve output: %w", err)
	}
	fields["attempts"], fields["last_error"] = attempts, reason
	encoded, err := json.Marshal(fields)
	if err != nil {
		return "", fmt.Errorf("encode solve result entry: %w", err)
	}
	return string(encoded), nil
}
