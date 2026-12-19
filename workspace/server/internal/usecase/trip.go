package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type TripUsecase interface {
	CreateTrip(ctx context.Context, in *CreateTripInput) (*TripOutput, error)
	GetTrip(ctx context.Context, in *GetTripInput) (*TripDetailOutput, error)
	AddMember(ctx context.Context, in *AddMemberInput) (*AddMemberOutput, error)
}

type (
	CreateTripInput struct {
		CreatorID   string
		Name        string
		Description string
	}

	GetTripInput struct {
		UserID string
		TripID string
	}

	// AddMemberInput registers the person by user id or e-mail; the temporary
	// stand-in for slice 2's lời mời.
	AddMemberInput struct {
		TripID      string
		UserID      string
		OtherUserID string
		Email       string
	}

	TripOutput struct {
		Trip    model.Trip
		Members []model.Member
	}

	TripDetailOutput struct {
		Trip    model.Trip
		Members []model.Member
		Role    model.MemberRole
	}

	AddMemberOutput struct {
		Member model.Member
	}
)

type tripUsecase struct {
	trips   service.TripService
	members service.MemberService
	users   service.UserService
	chat    service.ChatService
}

func NewTripUsecase(trips service.TripService, members service.MemberService, users service.UserService, chat service.ChatService) TripUsecase {
	return &tripUsecase{trips: trips, members: members, users: users, chat: chat}
}

// CreateTrip validates first, then creates the group's Matrix room, then stores the trip with
// its creator as Trưởng nhóm: a nhóm never exists without its chuyến đi.
func (u *tripUsecase) CreateTrip(ctx context.Context, in *CreateTripInput) (*TripOutput, error) {
	draft, err := model.NewTripDraft(in.Name, in.Description)
	if err != nil {
		return nil, err
	}
	roomID, err := u.chat.CreateRoom(ctx, draft.Name)
	if err != nil {
		return nil, fmt.Errorf("%w: create chat room: %w", model.ErrUnavailable, err)
	}
	trip, err := u.trips.Create(ctx, draft, in.CreatorID, roomID)
	if err != nil {
		return nil, fmt.Errorf("store trip: %w", err)
	}
	return &TripOutput{Trip: trip}, nil
}

// GetTrip lets a member see the trip with its nhóm; a non-member gets TRIP_NOT_FOUND,
// so a private chuyến đi never reveals that it exists.
func (u *tripUsecase) GetTrip(ctx context.Context, in *GetTripInput) (*TripDetailOutput, error) {
	trip, err := u.trips.Get(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	role, err := u.members.TripRole(ctx, trip.ID, in.UserID)
	if errors.Is(err, model.ErrNotFound) {
		return nil, model.ErrTripNotFound
	}
	if err != nil {
		return nil, err
	}
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	return &TripDetailOutput{Trip: trip, Members: members, Role: role}, nil
}

// AddMember temporarily lets the Trưởng nhóm add a person by user id or e-mail.
// shortcut: no lời mời, no notification, no role choice; slice 2 replaces this endpoint.
func (u *tripUsecase) AddMember(ctx context.Context, in *AddMemberInput) (*AddMemberOutput, error) {
	trip, err := u.trips.Get(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	role, err := u.members.TripRole(ctx, trip.ID, in.UserID)
	if errors.Is(err, model.ErrNotFound) {
		return nil, model.ErrTripNotFound
	}
	if err != nil {
		return nil, err
	}
	if role != model.MemberLeader {
		return nil, model.ErrForbidden
	}
	if trip.Status == model.TripEnded {
		return nil, model.ErrTripEnded
	}
	userID, err := u.resolvePerson(ctx, in)
	if err != nil {
		return nil, err
	}
	member, err := u.members.Add(ctx, trip.GroupID, userID)
	if errors.Is(err, model.ErrConflict) {
		return nil, model.ErrCannotAddMember
	}
	if err != nil {
		return nil, err
	}
	return &AddMemberOutput{Member: member}, nil
}

func (u *tripUsecase) resolvePerson(ctx context.Context, in *AddMemberInput) (string, error) {
	if in.Email != "" {
		user, err := u.users.ByEmail(ctx, in.Email)
		if errors.Is(err, model.ErrNotFound) {
			return "", model.InvalidFields{"email": model.RuleInvalid}
		}
		if err != nil {
			return "", err
		}
		return user.ID, nil
	}
	if in.OtherUserID == "" {
		return "", model.InvalidFields{"user_id": model.RuleRequired}
	}
	if _, err := uuid.Parse(in.OtherUserID); err != nil {
		return "", model.InvalidFields{"user_id": model.RuleFormat}
	}
	if _, err := u.users.ByID(ctx, in.OtherUserID); err != nil {
		return "", fmt.Errorf("find member %s: %w", in.OtherUserID, err)
	}
	return in.OtherUserID, nil
}
