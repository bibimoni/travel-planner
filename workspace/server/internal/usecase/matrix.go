package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type MatrixUsecase struct {
	matrix        service.MatrixService
	trips         service.TripService
	users         service.UserService
	members       service.MemberService
	settleTimeout time.Duration
}

type MatrixRoom struct {
	ID       string
	ReadOnly bool
}

func NewMatrixUsecase(matrix service.MatrixService, trips service.TripService, users service.UserService,
	members service.MemberService, settleTimeout time.Duration) *MatrixUsecase {
	return &MatrixUsecase{matrix: matrix, trips: trips, users: users, members: members, settleTimeout: settleTimeout}
}

func (u *MatrixUsecase) LoginToken(ctx context.Context, userID *string) (*string, error) {
	token, err := u.matrix.IssueLoginToken(ctx, *userID)
	if err != nil {
		return nil, fmt.Errorf("%w: issue Matrix login token: %w", model.ErrUnavailable, err)
	}
	u.pushName(ctx, *userID)
	return &token, nil
}

// pushName corrects accounts whose name never reached Matrix. It runs after the call that may fail the
// request, so a dead Synapse costs one time limit and not two.
func (u *MatrixUsecase) pushName(ctx context.Context, userID string) {
	user, err := u.users.ByID(ctx, userID)
	if err != nil {
		logSideEffect(ctx, err, "read name for chat")
		return
	}
	pushName(ctx, u.matrix, user)
}

// JoinRoom opens the group conversation after RequireMember verifies the caller.
func (u *MatrixUsecase) JoinRoom(ctx context.Context, in *GetTripInput) (*MatrixRoom, error) {
	trip, err := u.trips.Get(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	room := chatRoom(trip)
	roomID, err := u.matrix.JoinRoom(ctx, room, in.UserID)
	// Checked after a failure too: a join whose reply was lost still happened.
	check, cancel := settling(ctx, u.settleTimeout)
	defer cancel()
	removed, checkErr := leaveIfRemoved(check, u.members, u.matrix, trip, in.UserID)
	logSideEffect(ctx, checkErr, checkAgain)
	if removed {
		return nil, model.ErrTripNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: join Matrix room: %w", model.ErrUnavailable, err)
	}
	u.pushName(ctx, in.UserID)
	return &MatrixRoom{ID: roomID, ReadOnly: room.ReadOnly}, nil
}
