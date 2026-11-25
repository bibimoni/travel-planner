// Package usecase holds one entry point per user action.
//
// Layer rule: imports model and service only, never repository, Gin or GORM.
// Each use case takes a typed Input and returns a typed Output, so a controller wires it
// with controller.Invoke(getInput, usecase.Method, writeOutput).
package usecase

import (
	"context"
	"fmt"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type TripUsecase interface {
	CreateTrip(ctx context.Context, in *CreateTripInput) (*TripOutput, error)
	GetTrip(ctx context.Context, in *GetTripInput) (*TripOutput, error)
}

type (
	CreateTripInput struct {
		Name        string
		Description string
	}

	GetTripInput struct {
		TripID string
	}

	TripOutput struct {
		Trip model.Trip
	}
)

type tripUsecase struct {
	trips service.TripService
	chat  service.ChatService
}

func NewTripUsecase(trips service.TripService, chat service.ChatService) TripUsecase {
	return &tripUsecase{trips: trips, chat: chat}
}

// CreateTrip validates first, then creates the group's Matrix room, then stores the trip:
// a nhóm never exists without its chuyến đi, and every nhóm has exactly one hội thoại.
func (u *tripUsecase) CreateTrip(ctx context.Context, in *CreateTripInput) (*TripOutput, error) {
	draft, err := model.NewTripDraft(in.Name, in.Description)
	if err != nil {
		return nil, err
	}
	roomID, err := u.chat.CreateRoom(ctx, draft.Name)
	if err != nil {
		return nil, fmt.Errorf("create chat room: %w", err)
	}
	trip, err := u.trips.Create(ctx, draft, roomID)
	if err != nil {
		return nil, fmt.Errorf("store trip: %w", err)
	}
	return &TripOutput{Trip: trip}, nil
}

func (u *tripUsecase) GetTrip(ctx context.Context, in *GetTripInput) (*TripOutput, error) {
	trip, err := u.trips.Get(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	return &TripOutput{Trip: trip}, nil
}
