package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// errEmptyBatch marks a posted batch that holds no event Gin can read.
var errEmptyBatch = errors.New("a run event batch must hold at least one AG-UI event")

// RunMessage is one queued run: what the Harness needs to start it, and the credential it
// reports back with. The Harness never reads the database, so the AG-UI input travels here.
type RunMessage struct {
	RunID    string          `json:"run_id"`
	RunToken string          `json:"run_token"`
	Input    json.RawMessage `json:"run_input"`
	Deadline time.Time       `json:"deadline"`
}

// RunQueue is the reverse transport's inbox: runs wait here until a Harness takes them.
type RunQueue interface {
	Enqueue(ctx context.Context, message RunMessage) error
	// Claim takes one run, waiting up to wait for it; false means nothing came.
	Claim(ctx context.Context, wait time.Duration) (RunMessage, bool, error)
	// Touch records every poll, including an empty one, for busy versus unavailable.
	Touch(ctx context.Context, ttl time.Duration) error
	// Claimed reports whether a Harness has reserved this run on any api replica.
	Claimed(ctx context.Context, runID string) (bool, error)
	// Release drops a claimed run once it is over, whatever its outcome.
	Release(ctx context.Context, runID string) error
	// Discard removes an unclaimed run after its claim timeout.
	Discard(ctx context.Context, runID string) error
	// Alive reports whether any Harness polled within the liveness window.
	Alive(ctx context.Context) (bool, error)
}

// EventFanout carries one run's events to the browsers watching it, across api replicas.
type EventFanout interface {
	Publish(ctx context.Context, runID string, event []byte) error
	Subscribe(ctx context.Context, runID string) (<-chan []byte, error)
}

// EventJournal is the shared, no-delta-in-Postgres answer buffer for every api replica.
type EventJournal interface {
	// Append atomically orders a batch with all other replicas. Nonterminal batches are
	// published inside that same operation; the first terminal batch returns the whole run.
	Append(ctx context.Context, runID string, events [][]byte, terminal bool) (accepted bool, history [][]byte, err error)
	// Close prevents later appends and returns the buffered run to a timeout owner.
	Close(ctx context.Context, runID string) (owned bool, history [][]byte, err error)
}

// HarnessConfig keeps the transport's tunables in config, not in the code.
type HarnessConfig struct {
	ClaimWait    time.Duration
	ClaimTimeout time.Duration
	LivenessTTL  time.Duration
	PollInterval time.Duration
	Timeout      time.Duration
	StreamBuffer int
}

// HarnessService is Gin's side of the reverse transport between the API and the Harness.
type HarnessService interface {
	Queue(ctx context.Context, message RunMessage) error
	Claim(ctx context.Context) (RunMessage, bool, error)
	// WaitClaim waits for any api replica to hand this run to a Harness.
	WaitClaim(ctx context.Context, runID string) (bool, error)
	Release(ctx context.Context, runID string) error
	Discard(ctx context.Context, runID string) error
	// Deliver publishes one batch of a run's events to its browsers.
	Deliver(ctx context.Context, runID string, events [][]byte) error
	// Subscribe is opened before the run is queued, so no event is missed.
	Subscribe(ctx context.Context, runID string) (<-chan []byte, error)
	Alive(ctx context.Context) bool
	// Await ends a run the Harness never finished when its deadline passes.
	Await(ctx context.Context, runID string, deadline time.Time, onExpire func(context.Context))
}

type harnessService struct {
	queue  RunQueue
	fanout EventFanout
	config HarnessConfig
}

func NewHarnessService(queue RunQueue, fanout EventFanout, config HarnessConfig) HarnessService {
	return &harnessService{queue: queue, fanout: fanout, config: config}
}

func (s *harnessService) Queue(ctx context.Context, message RunMessage) error {
	return s.queue.Enqueue(ctx, message)
}

func (s *harnessService) Claim(ctx context.Context) (RunMessage, bool, error) {
	// An empty long-poll still proves that a free Harness is connected.
	if err := s.queue.Touch(ctx, s.config.LivenessTTL); err != nil {
		return RunMessage{}, false, err
	}
	return s.queue.Claim(ctx, s.config.ClaimWait)
}

func (s *harnessService) WaitClaim(ctx context.Context, runID string) (bool, error) {
	timeout := time.NewTimer(s.config.ClaimTimeout)
	defer timeout.Stop()
	poll := time.NewTicker(s.config.PollInterval)
	defer poll.Stop()
	for {
		claimed, err := s.queue.Claimed(ctx, runID)
		if err != nil || claimed {
			return claimed, err
		}
		select {
		case <-poll.C:
		case <-timeout.C:
			return false, nil
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
}

func (s *harnessService) Release(ctx context.Context, runID string) error {
	return s.queue.Release(ctx, runID)
}

func (s *harnessService) Discard(ctx context.Context, runID string) error {
	return s.queue.Discard(ctx, runID)
}

func (s *harnessService) Deliver(ctx context.Context, runID string, events [][]byte) error {
	for _, event := range events {
		if err := s.fanout.Publish(ctx, runID, event); err != nil {
			return err
		}
	}
	return nil
}

func (s *harnessService) Subscribe(ctx context.Context, runID string) (<-chan []byte, error) {
	return s.fanout.Subscribe(ctx, runID)
}

func (s *harnessService) Alive(ctx context.Context) bool {
	alive, err := s.queue.Alive(ctx)
	return err == nil && alive
}

func (s *harnessService) Await(ctx context.Context, _ string, deadline time.Time, onExpire func(context.Context)) {
	wait := time.Until(deadline)
	if wait > 0 {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
			return
		}
	}
	onExpire(ctx)
}

// RunAgentInput is the AG-UI body of one run, as the browser sent it.
type RunAgentInput struct {
	ThreadID string          `json:"threadId"`
	RunID    string          `json:"runId"`
	Messages json.RawMessage `json:"messages"`
}

// DecodeRunEvents reads one posted batch. A batch is refused whole if any event in it is
// unreadable: half a delta sequence stored would be a wrong answer, not a lost event.
func DecodeRunEvents(body []byte) ([][]byte, error) {
	var raw []json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, errEmptyBatch
	}
	events := make([][]byte, 0, len(raw))
	for _, event := range raw {
		if !json.Valid(event) || EventType(event) == "" {
			return nil, errEmptyBatch
		}
		events = append(events, event)
	}
	return events, nil
}

// EventType reads the AG-UI event type without decoding the whole payload.
func EventType(event []byte) string {
	var envelope struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(event, &envelope) != nil {
		return ""
	}
	return envelope.Type
}
