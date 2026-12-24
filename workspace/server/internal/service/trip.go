// Package service holds reusable business operations and integrations with external systems.
//
// Layer rule: imports model and repository only. Use cases call services; services call
// repositories. Each service is an exported interface plus an unexported implementation.
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type TripService interface {
	// Create stores a validated draft as a trip whose group owns the given Matrix room and
	// whose creator is its Trưởng nhóm.
	Create(ctx context.Context, draft model.TripDraft, creatorID, conversationID string) (model.Trip, error)
	// HasConversation tells whether a stored trip's group owns this Matrix room.
	HasConversation(ctx context.Context, conversationID string) (bool, error)
	// Get returns model.ErrInvalidInput for a malformed id and model.ErrNotFound for an unknown one.
	Get(ctx context.Context, id string) (model.Trip, error)
	// SetDates stores the days the trip was planned for, until a phương án is chốt.
	SetDates(ctx context.Context, tripID string, start, end time.Time) error
	// IDs lists every chuyến đi, ended and archived included.
	IDs(ctx context.Context) ([]string, error)
	// Running lists every chuyến đi that is đang diễn ra and follows a lịch trình.
	Running(ctx context.Context) ([]model.Trip, error)
	List(ctx context.Context, userID string, state model.TripStatus, keyword string) ([]model.TripSummary, error)
	// Update replaces name and description if the trip still reads as old.
	Update(ctx context.Context, old model.Trip, draft model.TripDraft) error
	// SetSchedule is chốt by the Trưởng nhóm: the kept plan becomes the lịch trình, and the trip takes its dates
	// and starts if its first day has come by now.
	SetSchedule(ctx context.Context, tripID, planID, userID string, now time.Time) (model.Trip, error)
	// StartDue starts every trip whose first day has come by now and returns how many it started.
	StartDue(ctx context.Context, now time.Time) (int64, error)
	End(ctx context.Context, tripID string) error
	Archive(ctx context.Context, tripID string) error
}

type tripService struct {
	trips repository.TripRepository
}

func NewTripService(trips repository.TripRepository) TripService {
	return &tripService{trips: trips}
}

func (s *tripService) Create(ctx context.Context, draft model.TripDraft, creatorID, conversationID string) (model.Trip, error) {
	if conversationID == "" {
		return model.Trip{}, fmt.Errorf("%w: conversation id is required", model.ErrInvalidInput)
	}
	// Every nhóm has a Trưởng nhóm from the moment it exists, so a creator is required.
	if _, err := uuid.Parse(creatorID); err != nil {
		return model.Trip{}, fmt.Errorf("%w: creator id is required", model.ErrInvalidInput)
	}
	return s.trips.Create(ctx, repository.CreateTripParams{
		Name:           draft.Name,
		Description:    draft.Description,
		CoverURL:       draft.CoverURL,
		ConversationID: conversationID,
		CreatorID:      creatorID,
		StartDate:      draft.StartDate,
		EndDate:        draft.EndDate,
		DestinationID:  draft.DestinationID,
	})
}

func (s *tripService) HasConversation(ctx context.Context, conversationID string) (bool, error) {
	return s.trips.HasConversation(ctx, conversationID)
}

func (s *tripService) SetDates(ctx context.Context, tripID string, start, end time.Time) error {
	if _, err := uuid.Parse(tripID); err != nil {
		return model.InvalidFields{"trip_id": model.RuleFormat}
	}
	return s.trips.SetDates(ctx, tripID, start, end)
}

func (s *tripService) Get(ctx context.Context, id string) (model.Trip, error) {
	if _, err := uuid.Parse(id); err != nil {
		return model.Trip{}, model.InvalidFields{"trip_id": model.RuleFormat}
	}
	return s.trips.GetByID(ctx, id)
}

func (s *tripService) IDs(ctx context.Context) ([]string, error) { return s.trips.IDs(ctx) }

func (s *tripService) Running(ctx context.Context) ([]model.Trip, error) { return s.trips.Running(ctx) }

func (s *tripService) List(ctx context.Context, userID string, state model.TripStatus, keyword string) ([]model.TripSummary, error) {
	return s.trips.List(ctx, userID, state, keyword)
}

func (s *tripService) Update(ctx context.Context, old model.Trip, draft model.TripDraft) error {
	return s.trips.Update(ctx, old, draft.Name, draft.Description, draft.CoverURL, draft.DestinationID)
}

func (s *tripService) SetSchedule(ctx context.Context, tripID, planID, userID string, now time.Time) (model.Trip, error) {
	return s.trips.SetSchedule(ctx, tripID, planID, userID, tripDay(now))
}

func (s *tripService) StartDue(ctx context.Context, now time.Time) (int64, error) {
	return s.trips.StartDue(ctx, tripDay(now))
}

func (s *tripService) End(ctx context.Context, tripID string) error { return s.trips.End(ctx, tripID) }

func (s *tripService) Archive(ctx context.Context, tripID string) error {
	return s.trips.Archive(ctx, tripID)
}
