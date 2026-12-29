package service

import (
	"context"
	"errors"
	"strings"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type UserService interface {
	CreateTraveler(ctx context.Context, email, passwordHash, termsVersion, displayName string) (model.User, error)
	AttachPassword(ctx context.Context, userID, passwordHash, termsVersion string) (model.User, error)
	SetPassword(ctx context.Context, userID, passwordHash string, expectedCredentialVersion int, keepSessionID string) error
	ByEmail(ctx context.Context, email string) (model.User, error)
	ByID(ctx context.Context, userID string) (model.User, error)
	Search(ctx context.Context, callerID, query string) ([]model.User, error)
	UpdateProfile(ctx context.Context, userID string, displayName, phone *string) (model.User, error)
	SetConfirmPlanParameters(ctx context.Context, userID string, enabled bool) error
	TrackingSettings(ctx context.Context, userID string) (model.TrackingSettings, error)
	SaveTrackingSettings(ctx context.Context, userID string, settings model.TrackingSettings) error
	ReplaceAvatar(ctx context.Context, userID string, encoded []byte) (model.User, error)
	RemoveAvatar(ctx context.Context, userID string) (model.User, error)
	CurrentTermsVersion(ctx context.Context) (string, error)
	CurrentTerms(ctx context.Context) (model.Terms, error)
	AcceptTerms(ctx context.Context, userID, termsVersion string) (model.User, error)
}

type userService struct {
	users             repository.UserRepository
	objects           ObjectStore
	publicBasePath    string
	avatar            AvatarConfig
	avatarDecodeSlots chan struct{}
}

func NewUserService(users repository.UserRepository, objects ObjectStore, publicBasePath string, avatar AvatarConfig) UserService {
	service := &userService{users: users, objects: objects, publicBasePath: strings.TrimRight(publicBasePath, "/"), avatar: avatar}
	if avatar.MaxConcurrentDecodes > 0 {
		service.avatarDecodeSlots = make(chan struct{}, avatar.MaxConcurrentDecodes)
	}
	return service
}

func (s *userService) CreateTraveler(ctx context.Context, email, passwordHash, termsVersion, displayName string) (model.User, error) {
	user, err := s.users.CreateTraveler(ctx, repository.CreateTravelerParams{
		Email: email, DisplayName: displayName, PasswordHash: passwordHash, TermsVersion: termsVersion,
	})
	if errors.Is(err, model.ErrConflict) {
		return model.User{}, model.ErrEmailTaken
	}
	return user, err
}

func defaultDisplayName(email string) string {
	local := email[:strings.LastIndex(email, "@")]
	runes := []rune(local)
	return string(runes[:min(len(runes), model.DisplayNameMaxLength)])
}

func (s *userService) AttachPassword(ctx context.Context, userID, passwordHash, termsVersion string) (model.User, error) {
	return s.users.AttachPassword(ctx, userID, passwordHash, termsVersion)
}

func (s *userService) SetPassword(ctx context.Context, userID, passwordHash string, expectedCredentialVersion int, keepSessionID string) error {
	return s.users.SetPassword(ctx, userID, passwordHash, expectedCredentialVersion, keepSessionID)
}

func (s *userService) ByEmail(ctx context.Context, email string) (model.User, error) {
	return s.users.ByEmail(ctx, email)
}

func (s *userService) ByID(ctx context.Context, userID string) (model.User, error) {
	return s.users.ByID(ctx, userID)
}

func (s *userService) Search(ctx context.Context, callerID, query string) ([]model.User, error) {
	return s.users.Search(ctx, callerID, query)
}

func (s *userService) UpdateProfile(ctx context.Context, userID string, displayName, phone *string) (model.User, error) {
	return s.users.UpdateProfile(ctx, userID, displayName, phone)
}

func (s *userService) SetConfirmPlanParameters(ctx context.Context, userID string, enabled bool) error {
	return s.users.SetConfirmPlanParameters(ctx, userID, enabled)
}

func (s *userService) TrackingSettings(ctx context.Context, userID string) (model.TrackingSettings, error) {
	return s.users.TrackingSettings(ctx, userID)
}

func (s *userService) SaveTrackingSettings(ctx context.Context, userID string, settings model.TrackingSettings) error {
	return s.users.SaveTrackingSettings(ctx, userID, settings)
}

func (s *userService) CurrentTermsVersion(ctx context.Context) (string, error) {
	return s.users.CurrentTermsVersion(ctx)
}

func (s *userService) CurrentTerms(ctx context.Context) (model.Terms, error) {
	return s.users.CurrentTerms(ctx)
}

func (s *userService) AcceptTerms(ctx context.Context, userID, termsVersion string) (model.User, error) {
	return s.users.AcceptTerms(ctx, userID, termsVersion)
}
