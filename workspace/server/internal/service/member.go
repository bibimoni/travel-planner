package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type MemberService interface {
	List(ctx context.Context, groupID string) ([]model.Member, error)
	// TripRole is the MembershipLookup behind RequireTripRole; model.ErrNotFound when the caller is not a member.
	TripRole(ctx context.Context, tripID, userID string) (model.MemberRole, error)
	// Leave ends the person's own stint.
	Leave(ctx context.Context, groupID, userID string) error
	// Remove ends another member's stint, within the actor's rank.
	Remove(ctx context.Context, groupID, actorID, targetID string) error
	// SetRole promotes or demotes; changed is false when the member already has the role.
	SetRole(ctx context.Context, groupID, actorID, targetID string, role model.MemberRole) (changed bool, err error)
	// HandOver swaps the actor's role, leader or deputy, with the target's in one step.
	HandOver(ctx context.Context, groupID, actorID, targetID string, role model.MemberRole) error
	// History lists everyone who ever belonged to the group.
	History(ctx context.Context, groupID string) ([]model.Person, error)
}

type memberService struct {
	members repository.MemberRepository
	trips   repository.TripRepository
}

func NewMemberService(members repository.MemberRepository, trips repository.TripRepository) MemberService {
	return &memberService{members: members, trips: trips}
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

func (s *memberService) History(ctx context.Context, groupID string) ([]model.Person, error) {
	return s.members.History(ctx, groupID)
}

func (s *memberService) Leave(ctx context.Context, groupID, userID string) error {
	return s.members.Change(ctx, groupID, func(trip model.Trip, members []model.Member) (repository.MemberChange, error) {
		var none repository.MemberChange
		role, ok := roleIn(members, userID)
		switch {
		case trip.ArchivedAt != nil:
			return none, model.ErrTripArchived
		case !ok:
			return none, model.ErrMemberNotFound
		case len(members) == 1:
			return none, model.ErrLastMember
		case role == model.MemberLeader:
			return none, model.ErrLeaderMustHandOver
		}
		return repository.MemberChange{Leave: []string{userID}}, nil
	})
}

func (s *memberService) Remove(ctx context.Context, groupID, actorID, targetID string) error {
	return s.manage(ctx, groupID, actorID, targetID, model.MemberDeputy, func(actor, target model.MemberRole) (repository.MemberChange, error) {
		if actor != model.MemberLeader && target != model.MemberTraveler {
			return repository.MemberChange{}, model.ErrCannotRemovePeer
		}
		return repository.MemberChange{Leave: []string{targetID}}, nil
	})
}

func (s *memberService) SetRole(ctx context.Context, groupID, actorID, targetID string, role model.MemberRole) (bool, error) {
	if role != model.MemberDeputy && role != model.MemberTraveler {
		return false, model.InvalidFields{"role": model.RuleNotAllowed}
	}
	changed := false
	err := s.manage(ctx, groupID, actorID, targetID, model.MemberLeader, func(_, target model.MemberRole) (repository.MemberChange, error) {
		changed = target != role
		return repository.MemberChange{Roles: map[string]model.MemberRole{targetID: role}}, nil
	})
	return changed && err == nil, err
}

func (s *memberService) HandOver(ctx context.Context, groupID, actorID, targetID string, role model.MemberRole) error {
	// The Trưởng nhóm may still hand over after the end, or they could never leave.
	return s.members.Change(ctx, groupID, func(trip model.Trip, members []model.Member) (repository.MemberChange, error) {
		var none repository.MemberChange
		actor, _ := roleIn(members, actorID)
		target, ok := roleIn(members, targetID)
		switch {
		case trip.ArchivedAt != nil:
			return none, model.ErrTripArchived
		case actor != role || actorID == targetID:
			return none, model.ErrForbidden
		// An ended trip's nhóm is read-only (UC-08-0006).
		case role == model.MemberDeputy && trip.Status == model.TripEnded:
			return none, model.ErrTripEnded
		case !ok:
			return none, model.ErrMemberNotFound
		// A Phó nhóm passes the role to an ordinary member only.
		case role == model.MemberDeputy && target != model.MemberTraveler:
			return none, model.InvalidFields{"user_id": model.RuleNotAllowed}
		}
		return repository.MemberChange{Roles: map[string]model.MemberRole{targetID: role, actorID: target}}, nil
	})
}

// manage runs one actor-on-another change on a live trip with ranks read under the lock.
func (s *memberService) manage(ctx context.Context, groupID, actorID, targetID string, min model.MemberRole,
	apply func(actor, target model.MemberRole) (repository.MemberChange, error)) error {
	return s.members.Change(ctx, groupID, func(trip model.Trip, members []model.Member) (repository.MemberChange, error) {
		var none repository.MemberChange
		actor, _ := roleIn(members, actorID)
		target, ok := roleIn(members, targetID)
		switch {
		case trip.ArchivedAt != nil:
			return none, model.ErrTripArchived
		case trip.Status == model.TripEnded:
			return none, model.ErrTripEnded
		case !actor.AtLeast(min) || actorID == targetID:
			return none, model.ErrForbidden
		case !ok:
			return none, model.ErrMemberNotFound
		}
		return apply(actor, target)
	})
}

func roleIn(members []model.Member, userID string) (model.MemberRole, bool) {
	for _, member := range members {
		if member.UserID == userID {
			return member.Role, true
		}
	}
	return "", false
}
