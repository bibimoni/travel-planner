package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type MemberService interface {
	// Add makes the person a Khách du lịch of the group.
	Add(ctx context.Context, groupID, userID string) (model.Member, error)
	List(ctx context.Context, groupID string) ([]model.Member, error)
	// TripRole is the MembershipLookup behind RequireTripRole; model.ErrNotFound when the caller is not a member.
	TripRole(ctx context.Context, tripID, userID string) (model.MemberRole, error)
}

type memberService struct {
	members repository.MemberRepository
	trips   repository.TripRepository
}

func NewMemberService(members repository.MemberRepository, trips repository.TripRepository) MemberService {
	return &memberService{members: members, trips: trips}
}

func (s *memberService) Add(ctx context.Context, groupID, userID string) (model.Member, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return model.Member{}, model.InvalidFields{"user_id": model.RuleFormat}
	}
	return s.members.Add(ctx, repository.AddMemberParams{GroupID: groupID, UserID: userID})
}

func (s *memberService) List(ctx context.Context, groupID string) ([]model.Member, error) {
	return s.members.List(ctx, groupID)
}

func (s *memberService) TripRole(ctx context.Context, tripID, userID string) (model.MemberRole, error) {
	if _, err := uuid.Parse(tripID); err != nil {
		return "", model.InvalidFields{"trip_id": model.RuleFormat}
	}
	trip, err := s.trips.GetByID(ctx, tripID)
	if err != nil {
		return "", err
	}
	return s.members.Role(ctx, trip.GroupID, userID)
}
