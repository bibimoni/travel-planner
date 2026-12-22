package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// EmbeddingConfig is the worker's configured model and bounded polling behavior.
type EmbeddingConfig struct {
	Model        string
	PlaceTags    []PlaceTagRule
	BatchSize    int
	PollInterval time.Duration
}

// EmbeddingService processes queued text changes and re-embeds stale model rows.
type EmbeddingService interface {
	Step(ctx context.Context) error
	Backfill(ctx context.Context) error
	Run(ctx context.Context) error
}

type embeddingService struct {
	sources     repository.EmbeddingRepository
	queue       EmbeddingJobQueue
	embeddings  Embedder
	interpreter TagInterpreter
	config      EmbeddingConfig
}

func NewEmbeddingService(sources repository.EmbeddingRepository, queue EmbeddingJobQueue,
	embeddings Embedder, interpreter TagInterpreter, config EmbeddingConfig) EmbeddingService {
	return &embeddingService{sources: sources, queue: queue, embeddings: embeddings, interpreter: interpreter, config: config}
}

// Step settles every leased entry even when one fails; exhausted failures move to dead-letter.
func (s *embeddingService) Step(ctx context.Context) error {
	deliveries, err := s.queue.Dequeue(ctx, s.config.BatchSize)
	if err != nil {
		return err
	}
	var errs []error
	for _, delivery := range deliveries {
		if err := s.process(ctx, delivery.Job); err != nil {
			if releaseErr := s.queue.Release(ctx, delivery, err.Error()); releaseErr != nil {
				errs = append(errs, releaseErr)
				continue
			}
			errs = append(errs, fmt.Errorf("process %s embedding %s: %w", delivery.Job.Kind, delivery.Job.ID, err))
			continue
		}
		if err := s.queue.Acknowledge(ctx, delivery); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *embeddingService) process(ctx context.Context, job model.EmbeddingJob) error {
	source, found, err := s.sources.Source(ctx, job)
	if err != nil || !found {
		return err
	}
	text := strings.TrimSpace(source.Text)
	var vector []float64
	switch job.Kind {
	case model.EmbeddingPlace:
		tags := derivePlaceTags(Place{Category: source.Category, OSMTags: source.OSMTags}, s.config.PlaceTags)
		if text != "" {
			vector, err = s.embeddings.Embed(ctx, text)
		}
		if err != nil {
			return err
		}
		return s.sources.Save(ctx, job, tags, nil, vector, s.config.Model)
	case model.EmbeddingPreference, model.EmbeddingRequirement:
		weights := map[string]float64{}
		if text != "" {
			whitelist := make([]string, 0, len(s.config.PlaceTags))
			for _, rule := range s.config.PlaceTags {
				whitelist = append(whitelist, rule.Tag)
			}
			weights, err = s.interpreter.Interpret(ctx, text, whitelist)
			if err == nil {
				vector, err = s.embeddings.Embed(ctx, text)
			}
		}
		if err != nil {
			return err
		}
		return s.sources.Save(ctx, job, nil, weights, vector, s.config.Model)
	default:
		return fmt.Errorf("unknown embedding job kind %q", job.Kind)
	}
}

// Backfill drains already-triggered work, then pages stale rows so queue capacity is never exceeded.
func (s *embeddingService) Backfill(ctx context.Context) error {
	for {
		if err := s.drain(ctx); err != nil {
			return err
		}
		stale, err := s.sources.Stale(ctx, s.config.Model, s.config.BatchSize)
		if err != nil {
			return err
		}
		if len(stale) == 0 {
			return nil
		}
		for _, job := range stale {
			switch job.Kind {
			case model.EmbeddingPlace:
				err = s.queue.EnqueuePlace(ctx, job.PlaceID)
			case model.EmbeddingPreference:
				err = s.queue.EnqueuePreference(ctx, job.UserID)
			case model.EmbeddingRequirement:
				err = s.queue.EnqueueRequirement(ctx, job.UserID, job.TripID)
			}
			if err != nil {
				return fmt.Errorf("enqueue stale %s embedding: %w", job.Kind, err)
			}
		}
	}
}

func (s *embeddingService) drain(ctx context.Context) error {
	for {
		pending, err := s.queue.Pending(ctx)
		if err != nil {
			return err
		}
		if pending == 0 {
			return nil
		}
		if err := s.Step(ctx); err != nil {
			return err
		}
		remaining, err := s.queue.Pending(ctx)
		if err != nil {
			return err
		}
		if remaining >= pending {
			// Another replica owns the work; do not spin while its leases are active.
			timer := time.NewTimer(s.config.PollInterval)
			select {
			case <-ctx.Done():
				if !timer.Stop() {
					<-timer.C
				}
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
}

// Run applies model changes at boot and then services new post-commit jobs until shutdown.
func (s *embeddingService) Run(ctx context.Context) error {
	if err := s.Backfill(ctx); err != nil && ctx.Err() == nil {
		logger.Get(ctx).Error().Err(err).Msg("backfill embeddings")
	}
	for ctx.Err() == nil {
		if err := s.Step(ctx); err != nil && ctx.Err() == nil {
			logger.Get(ctx).Error().Err(err).Msg("embedding worker step")
		}
		timer := time.NewTimer(s.config.PollInterval)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return nil
		case <-timer.C:
		}
	}
	return nil
}
