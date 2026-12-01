package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type FriendService interface {
	SendRequest(ctx context.Context, requesterID, addresseeID string) (model.Friendship, error)
	AcceptRequest(ctx context.Context, recipientID, senderID string) (model.Friendship, error)
	DeclineRequest(ctx context.Context, recipientID, senderID string) error
	RevokeRequest(ctx context.Context, senderID, recipientID string) error
	Unfriend(ctx context.Context, firstUserID, secondUserID string) error
	Relationships(ctx context.Context, callerID string, otherUserIDs []string) (map[string]model.FriendRelation, error)
	Friends(ctx context.Context, userID string) ([]model.Friend, error)
	Requests(ctx context.Context, userID string) (sent, received []model.FriendRequest, err error)
}

type friendService struct{ friends repository.FriendRepository }

func NewFriendService(friends repository.FriendRepository) FriendService {
	return &friendService{friends: friends}
}

func (s *friendService) SendRequest(ctx context.Context, requesterID, addresseeID string) (model.Friendship, error) {
	existing, err := s.friends.Pair(ctx, requesterID, addresseeID)
	if err == nil {
		return model.Friendship{}, existingRelationshipError(existing)
	}
	if !errors.Is(err, model.ErrNotFound) {
		return model.Friendship{}, err
	}
	request, err := s.friends.CreatePending(ctx, requesterID, addresseeID)
	if !errors.Is(err, model.ErrConflict) {
		return request, err
	}
	// The unique pair index decides races; its winner determines the public conflict.
	existing, findErr := s.friends.Pair(ctx, requesterID, addresseeID)
	if findErr == nil {
		return model.Friendship{}, existingRelationshipError(existing)
	}
	if errors.Is(findErr, model.ErrNotFound) {
		return model.Friendship{}, model.ErrFriendRequestPending
	}
	return model.Friendship{}, fmt.Errorf("resolve friend request conflict: %w", findErr)
}

func existingRelationshipError(friendship model.Friendship) error {
	if friendship.Status == model.FriendshipAccepted {
		return model.ErrAlreadyFriends
	}
	return model.ErrFriendRequestPending
}

func (s *friendService) AcceptRequest(ctx context.Context, recipientID, senderID string) (model.Friendship, error) {
	friendship, err := s.friends.Accept(ctx, recipientID, senderID)
	if !errors.Is(err, model.ErrNotFound) {
		return friendship, err
	}
	existing, findErr := s.friends.Pair(ctx, recipientID, senderID)
	if findErr == nil && existing.Status == model.FriendshipAccepted {
		return model.Friendship{}, model.ErrAlreadyFriends
	}
	if findErr != nil && !errors.Is(findErr, model.ErrNotFound) {
		return model.Friendship{}, findErr
	}
	return model.Friendship{}, model.ErrFriendRequestNotFound
}

func (s *friendService) DeclineRequest(ctx context.Context, recipientID, senderID string) error {
	err := s.friends.DeletePending(ctx, recipientID, senderID)
	if errors.Is(err, model.ErrNotFound) {
		return model.ErrFriendRequestNotFound
	}
	return err
}

func (s *friendService) RevokeRequest(ctx context.Context, senderID, recipientID string) error {
	err := s.friends.RevokePending(ctx, senderID, recipientID)
	if !errors.Is(err, model.ErrNotFound) {
		return err
	}
	existing, findErr := s.friends.Pair(ctx, senderID, recipientID)
	if findErr == nil && existing.Status == model.FriendshipAccepted {
		return model.ErrAlreadyFriends
	}
	if findErr != nil && !errors.Is(findErr, model.ErrNotFound) {
		return findErr
	}
	return model.ErrFriendRequestNotFound
}

func (s *friendService) Unfriend(ctx context.Context, firstUserID, secondUserID string) error {
	return s.friends.DeleteAccepted(ctx, firstUserID, secondUserID)
}

func (s *friendService) Relationships(ctx context.Context, callerID string, otherUserIDs []string) (map[string]model.FriendRelation, error) {
	return s.friends.Relationships(ctx, callerID, otherUserIDs)
}

func (s *friendService) Friends(ctx context.Context, userID string) ([]model.Friend, error) {
	return s.friends.ListFriends(ctx, userID)
}

func (s *friendService) Requests(ctx context.Context, userID string) (sent, received []model.FriendRequest, err error) {
	return s.friends.ListRequests(ctx, userID)
}
