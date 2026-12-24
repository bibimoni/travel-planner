package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type InviteConfig struct {
	DirectTTL time.Duration
	LinkTTL   time.Duration
	// MaxTTL bounds a deadline the inviter chooses.
	MaxTTL     time.Duration
	MaxMembers int
}

// InviteService owns lời mời and their recipients.
type InviteService interface {
	// Invitees checks the picked ids and returns the people, without the sender and repeats.
	Invitees(ctx context.Context, senderID string, ids []string) ([]model.Person, error)
	Pending(ctx context.Context, groupID string) (map[string]bool, error)
	// Invite gives each person their own lời mời; a nil expiresAt means the default deadline.
	Invite(ctx context.Context, groupID, senderID string, invitees []model.Person, expiresAt *time.Time) (model.InviteResult, error)
	CreateLink(ctx context.Context, groupID, senderID string) (model.Invitation, error)
	// MoveLink changes the deadline of the group's live link and of the QR code with it.
	MoveLink(ctx context.Context, groupID string, expiresAt time.Time) (model.Invitation, error)
	Get(ctx context.Context, inviteID string) (model.Invitation, error)
	ByToken(ctx context.Context, token string) (model.Invitation, error)
	ListOpen(ctx context.Context, groupID string) ([]model.Invitation, error)
	ListForRecipient(ctx context.Context, userID string) ([]model.Invitation, error)
	Revoke(ctx context.Context, inviteID string) (pending []string, err error)
	Accept(ctx context.Context, inviteID, userID string) error
	Decline(ctx context.Context, inviteID, userID string) error
	DeclineLink(ctx context.Context, inviteID, userID string) error
}

type inviteService struct {
	invites repository.InviteRepository
	config  InviteConfig
}

func NewInviteService(invites repository.InviteRepository, config InviteConfig) InviteService {
	return &inviteService{invites: invites, config: config}
}

func (s *inviteService) Invitees(ctx context.Context, senderID string, ids []string) ([]model.Person, error) {
	seen := map[string]bool{senderID: true}
	wanted := make([]string, 0, len(ids))
	for _, id := range ids {
		parsed, err := uuid.Parse(id)
		if err != nil {
			return nil, model.InvalidFields{"user_ids": model.RuleFormat}
		}
		if id = parsed.String(); !seen[id] {
			seen[id] = true
			wanted = append(wanted, id)
		}
	}
	if len(wanted) == 0 {
		return nil, model.InvalidFields{"user_ids": model.RuleRequired}
	}
	people, err := s.invites.Travelers(ctx, wanted)
	if err != nil {
		return nil, err
	}
	if len(people) != len(wanted) {
		return nil, model.InvalidFields{"user_ids": model.RuleInvalid}
	}
	return people, nil
}

func (s *inviteService) Pending(ctx context.Context, groupID string) (map[string]bool, error) {
	return s.invites.PendingInvitees(ctx, groupID)
}

func newInviteToken() string {
	token := make([]byte, 32)
	_, _ = rand.Read(token) // crypto/rand.Read never fails since Go 1.24.
	return base64.RawURLEncoding.EncodeToString(token)
}

func (s *inviteService) params(groupID, senderID string, expiresAt time.Time) repository.CreateInviteParams {
	return repository.CreateInviteParams{
		GroupID: groupID, SenderID: senderID, MaxMembers: s.config.MaxMembers,
		Token: newInviteToken(), ExpiresAt: expiresAt,
	}
}

// checkExpiry refuses a chosen deadline that has passed or lies beyond MaxTTL.
func (s *inviteService) checkExpiry(chosen time.Time) error {
	if now := time.Now(); !chosen.After(now) || chosen.After(now.Add(s.config.MaxTTL)) {
		return model.InvalidFields{"expires_at": model.RuleInvalid}
	}
	return nil
}

func (s *inviteService) Invite(ctx context.Context, groupID, senderID string, invitees []model.Person,
	expiresAt *time.Time) (model.InviteResult, error) {
	deadline := time.Now().Add(s.config.DirectTTL)
	if expiresAt != nil {
		if err := s.checkExpiry(*expiresAt); err != nil {
			return model.InviteResult{}, err
		}
		deadline = *expiresAt
	}
	return s.invites.CreateDirect(ctx, s.params(groupID, senderID, deadline), invitees, newInviteToken)
}

func (s *inviteService) CreateLink(ctx context.Context, groupID, senderID string) (model.Invitation, error) {
	id, err := s.invites.CreateLink(ctx, s.params(groupID, senderID, time.Now().Add(s.config.LinkTTL)))
	if err != nil {
		return model.Invitation{}, err
	}
	return s.invites.Get(ctx, id)
}

func (s *inviteService) MoveLink(ctx context.Context, groupID string, expiresAt time.Time) (model.Invitation, error) {
	if err := s.checkExpiry(expiresAt); err != nil {
		return model.Invitation{}, err
	}
	id, err := s.invites.MoveLink(ctx, groupID, expiresAt)
	if err != nil {
		return model.Invitation{}, err
	}
	return s.invites.Get(ctx, id)
}

func (s *inviteService) Get(ctx context.Context, inviteID string) (model.Invitation, error) {
	if _, err := uuid.Parse(inviteID); err != nil {
		return model.Invitation{}, model.InvalidFields{"invite_id": model.RuleFormat}
	}
	return s.invites.Get(ctx, inviteID)
}

func (s *inviteService) ByToken(ctx context.Context, token string) (model.Invitation, error) {
	return s.invites.ByToken(ctx, token)
}

func (s *inviteService) ListOpen(ctx context.Context, groupID string) ([]model.Invitation, error) {
	return s.invites.ListOpen(ctx, groupID)
}

func (s *inviteService) ListForRecipient(ctx context.Context, userID string) ([]model.Invitation, error) {
	return s.invites.ListForRecipient(ctx, userID)
}

func (s *inviteService) Revoke(ctx context.Context, inviteID string) ([]string, error) {
	return s.invites.Revoke(ctx, inviteID)
}

func (s *inviteService) Accept(ctx context.Context, inviteID, userID string) error {
	if _, err := uuid.Parse(inviteID); err != nil {
		return model.InvalidFields{"invite_id": model.RuleFormat}
	}
	return s.invites.Accept(ctx, inviteID, userID, s.config.MaxMembers)
}

func (s *inviteService) Decline(ctx context.Context, inviteID, userID string) error {
	if _, err := uuid.Parse(inviteID); err != nil {
		return model.InvalidFields{"invite_id": model.RuleFormat}
	}
	return s.invites.Decline(ctx, inviteID, userID)
}

func (s *inviteService) DeclineLink(ctx context.Context, inviteID, userID string) error {
	return s.invites.DeclineLink(ctx, inviteID, userID)
}
