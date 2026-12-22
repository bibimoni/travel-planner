package usecase

import (
	"context"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// TripStarter moves each chuyến đi to đang diễn ra on the first day of its lịch trình (UC-07-0006). Every
// api replica runs it: starting is one conditional update, so running it twice is harmless.
type TripStarter struct {
	trips    service.TripService
	interval time.Duration
}

func NewTripStarter(trips service.TripService, interval time.Duration) *TripStarter {
	return &TripStarter{trips: trips, interval: interval}
}

// Run starts due trips until ctx ends. A failure is logged and the next run tries again.
func (s *TripStarter) Run(ctx context.Context) error {
	for {
		if err := s.Step(ctx, time.Now()); err != nil && ctx.Err() == nil {
			logger.Get(ctx).Error().Err(err).Msg("start due trips")
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(s.interval):
		}
	}
}

// Step is one run at the given time.
func (s *TripStarter) Step(ctx context.Context, now time.Time) error {
	started, err := s.trips.StartDue(ctx, now)
	if started > 0 {
		logger.Get(ctx).Info().Int64("trips", started).Msg("trips started")
	}
	return err
}
