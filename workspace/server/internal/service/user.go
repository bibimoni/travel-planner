package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type UserService interface {
	CreateTraveler(ctx context.Context, email, passwordHash, termsVersion string) (model.User, error)
	AttachPassword(ctx context.Context, userID, passwordHash, termsVersion string) (model.User, error)
	SetPassword(ctx context.Context, userID, passwordHash string, expectedCredentialVersion int, keepSessionID string) error
	ByEmail(ctx context.Context, email string) (model.User, error)
	ByIdentifier(ctx context.Context, identifier string) (model.User, error)
	ByID(ctx context.Context, userID string) (model.User, error)
	Search(ctx context.Context, callerID, query string) ([]model.User, error)
	UpdateProfile(ctx context.Context, userID string, username, displayName, phone *string) (model.User, error)
	ReplaceAvatar(ctx context.Context, userID string, encoded []byte) (model.User, error)
	RemoveAvatar(ctx context.Context, userID string) (model.User, error)
	CurrentTermsVersion(ctx context.Context) (string, error)
	AcceptTerms(ctx context.Context, userID, termsVersion string) (model.User, error)
}

type userService struct {
	users             repository.UserRepository
	objects           ObjectStore
	publicBasePath    string
	avatar            AvatarConfig
	usernameRetries   int
	avatarDecodeSlots chan struct{}
}

func NewUserService(users repository.UserRepository, objects ObjectStore, publicBasePath string, avatar AvatarConfig, usernameRetries int) UserService {
	service := &userService{users: users, objects: objects, publicBasePath: strings.TrimRight(publicBasePath, "/"), avatar: avatar, usernameRetries: usernameRetries}
	if avatar.MaxConcurrentDecodes > 0 {
		service.avatarDecodeSlots = make(chan struct{}, avatar.MaxConcurrentDecodes)
	}
	return service
}

func (s *userService) CreateTraveler(ctx context.Context, email, passwordHash, termsVersion string) (model.User, error) {
	base := usernameBase(email)
	for sequence := 0; sequence < 2*s.usernameRetries; sequence++ {
		username := base
		if sequence < s.usernameRetries && sequence > 0 {
			suffix := fmt.Sprint(sequence + 1)
			username = base[:min(len(base), model.UsernameMaxLength-len(suffix))] + suffix
		}
		if sequence >= s.usernameRetries {
			random := make([]byte, 4)
			if _, err := rand.Read(random); err != nil {
				return model.User{}, fmt.Errorf("generate username suffix: %w", err)
			}
			suffix := "_" + hex.EncodeToString(random)
			username = base[:min(len(base), model.UsernameMaxLength-len(suffix))] + suffix
		}
		user, err := s.users.CreateTraveler(ctx, repository.CreateTravelerParams{
			Email: email, Username: username, PasswordHash: passwordHash, TermsVersion: termsVersion,
		})
		if err == nil {
			return user, nil
		}
		if !errors.Is(err, model.ErrConflict) {
			return model.User{}, err
		}
		if _, findErr := s.users.ByEmail(ctx, email); findErr == nil {
			return model.User{}, model.ErrEmailTaken
		}
	}
	return model.User{}, fmt.Errorf("generate unique username: %w", model.ErrConflict)
}

func usernameBase(email string) string {
	local, _, _ := strings.Cut(strings.ToLower(email), "@")
	var builder strings.Builder
	for _, character := range local {
		if character >= 'a' && character <= 'z' || character >= '0' && character <= '9' || character == '.' || character == '_' {
			builder.WriteRune(character)
		}
	}
	base := strings.Trim(builder.String(), ".")
	if base == "" {
		base = "user"
	}
	for len(base) < 3 {
		base += "0"
	}
	return base[:min(len(base), model.UsernameMaxLength)]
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

func (s *userService) ByIdentifier(ctx context.Context, identifier string) (model.User, error) {
	return s.users.ByIdentifier(ctx, identifier)
}

func (s *userService) ByID(ctx context.Context, userID string) (model.User, error) {
	return s.users.ByID(ctx, userID)
}

func (s *userService) Search(ctx context.Context, callerID, query string) ([]model.User, error) {
	return s.users.Search(ctx, callerID, query)
}

func (s *userService) UpdateProfile(ctx context.Context, userID string, username, displayName, phone *string) (model.User, error) {
	user, err := s.users.UpdateProfile(ctx, userID, username, displayName, phone)
	if username != nil && errors.Is(err, model.ErrConflict) {
		return model.User{}, model.ErrUsernameTaken
	}
	return user, err
}

func (s *userService) CurrentTermsVersion(ctx context.Context) (string, error) {
	return s.users.CurrentTermsVersion(ctx)
}

func (s *userService) AcceptTerms(ctx context.Context, userID, termsVersion string) (model.User, error) {
	return s.users.AcceptTerms(ctx, userID, termsVersion)
}
