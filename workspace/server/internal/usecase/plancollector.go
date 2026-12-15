package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// CollectedResult is one solver result taken from the queue, with the handle that keeps it
// out of the other replicas' reach until this one settles it.
type CollectedResult struct {
	Output   service.SolveOutput
	Handle   string
	Attempts int
}

// SolveResults is the collecting side of the solver queue as this use case sees it; the
// Redis implementation lives in platform and is adapted by the composition root.
type SolveResults interface {
	// CollectAll takes up to max results, oldest first, each under a lease.
	CollectAll(ctx context.Context, max int) ([]CollectedResult, error)
	// Acknowledge removes a result after its database write committed.
	Acknowledge(ctx context.Context, result CollectedResult) error
	// Release gives a result back for another attempt.
	Release(ctx context.Context, result CollectedResult, reason string) error
}

// PlanCollector drains the solver's results list on every api replica. A result is only
// removed from Redis after its database write committed, so a replica that dies in
// between leaves the work to the next one, and the waiting suggestion notices through the
// database (it re-reads its own solve row) rather than through the replica that answered.
type PlanCollector struct {
	queue  SolveResults
	plans  service.PlanService
	config PlanCollectorConfig
}

// PlanCollectorConfig is every bound of the loop, from config/plans.queue.
type PlanCollectorConfig struct {
	Batch int
	// PollInterval paces the expired-lease sweep between blocking waits.
	PollInterval time.Duration
}

func NewPlanCollector(queue SolveResults, plans service.PlanService, config PlanCollectorConfig) *PlanCollector {
	return &PlanCollector{queue: queue, plans: plans, config: config}
}

// Run collects until ctx ends. A failure is logged and the loop continues: one unreadable
// result must never stop the plans behind it.
func (c *PlanCollector) Run(ctx context.Context) error {
	for {
		if err := c.Step(ctx); err != nil && ctx.Err() == nil {
			logger.Get(ctx).Error().Err(err).Msg("collect solver results")
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(c.config.PollInterval):
		}
	}
}

// Step is one pass: settle every expired solve, then every finished result. It is
// exported so a test can drive the loop and see the error Run would only log.
func (c *PlanCollector) Step(ctx context.Context) error {
	if _, err := c.plans.Expire(ctx); err != nil {
		return err
	}
	results, err := c.queue.CollectAll(ctx, c.config.Batch)
	if err != nil {
		return err
	}
	for _, result := range results {
		outcome, err := c.plans.Collect(ctx, service.SolvedOutput{
			Output: result.Output, Attempts: result.Attempts,
		})
		if err != nil {
			// The database write failed, so the result must come back for another attempt.
			if releaseErr := c.queue.Release(ctx, result, err.Error()); releaseErr != nil {
				return errors.Join(err, releaseErr)
			}
			continue
		}
		if outcome.Discard {
			if releaseErr := c.queue.Release(ctx, result, outcome.Reason); releaseErr != nil {
				return releaseErr
			}
			continue
		}
		if err := c.queue.Acknowledge(ctx, result); err != nil {
			return err
		}
	}
	return nil
}

// Wait sleeps one poll interval, so a caller driving Step itself keeps the loop's pace.
func (c *PlanCollector) Wait(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-time.After(c.config.PollInterval):
	}
}
