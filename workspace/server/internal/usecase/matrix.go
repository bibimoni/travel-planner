package usecase

import (
	"context"
	"fmt"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type MatrixUsecase struct {
	matrix service.MatrixService
	trips  service.TripService
}

type MatrixRoom struct {
	ID       string
	ReadOnly bool
}

func NewMatrixUsecase(matrix service.MatrixService, trips service.TripService) *MatrixUsecase {
	return &MatrixUsecase{matrix: matrix, trips: trips}
}

func (u *MatrixUsecase) LoginToken(ctx context.Context, userID *string) (*string, error) {
	token, err := u.matrix.IssueLoginToken(ctx, *userID)
	if err != nil {
		return nil, fmt.Errorf("%w: issue Matrix login token: %w", model.ErrUnavailable, err)
	}
	return &token, nil
}

// JoinRoom opens the group conversation after RequireMember verifies the caller.
func (u *MatrixUsecase) JoinRoom(ctx context.Context, in *GetTripInput) (*MatrixRoom, error) {
	trip, err := u.trips.Get(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	room := service.MatrixRoom{
		ConversationID: trip.ConversationID, Name: trip.Name,
		ReadOnly: trip.ArchivedAt != nil || trip.Status == model.TripEnded,
	}
	roomID, err := u.matrix.JoinRoom(ctx, room, in.UserID)
	if err != nil {
		return nil, fmt.Errorf("%w: join Matrix room: %w", model.ErrUnavailable, err)
	}
	return &MatrixRoom{ID: roomID, ReadOnly: room.ReadOnly}, nil
}
