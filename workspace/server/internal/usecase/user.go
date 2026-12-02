package usecase

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

var (
	usernamePattern = regexp.MustCompile(`^[a-z0-9._]+$`)
	phonePattern    = regexp.MustCompile(`^(\+?84|0)\d{9,12}$`)
)

type UserUsecase interface {
	ViewProfile(ctx context.Context, in *UserProfileInput) (*UserProfileOutput, error)
	EditProfile(ctx context.Context, in *UserProfileEditInput) (*UserProfileOutput, error)
	ReplaceAvatar(ctx context.Context, in *UserAvatarInput) (*UserProfileOutput, error)
	RemoveAvatar(ctx context.Context, in *UserProfileInput) (*UserProfileOutput, error)
}

type UserProfileInput struct{ UserID string }

type UserProfileEditInput struct {
	UserID      string
	Username    *string
	DisplayName *string
	Phone       *string
}

type UserAvatarInput struct {
	UserID string
	Bytes  []byte
}

type UserProfileOutput struct{ User model.User }

type userUsecase struct{ users service.UserService }

func NewUserUsecase(users service.UserService) UserUsecase {
	return &userUsecase{users: users}
}

func (u *userUsecase) ViewProfile(ctx context.Context, in *UserProfileInput) (*UserProfileOutput, error) {
	user, err := u.users.ByID(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &UserProfileOutput{User: user}, nil
}

func (u *userUsecase) EditProfile(ctx context.Context, in *UserProfileEditInput) (*UserProfileOutput, error) {
	fields := model.InvalidFields{}
	if in.Username != nil {
		length := utf8.RuneCountInString(*in.Username)
		switch {
		case length < 3:
			fields["username"] = model.RuleTooShort
		case length > model.UsernameMaxLength:
			fields["username"] = model.RuleTooLong
		case !usernamePattern.MatchString(*in.Username):
			fields["username"] = model.RuleFormat
		}
	}
	if in.DisplayName != nil {
		trimmed := strings.TrimSpace(*in.DisplayName)
		in.DisplayName = &trimmed
		switch {
		case trimmed == "":
			fields["display_name"] = model.RuleRequired
		case utf8.RuneCountInString(trimmed) > 80:
			fields["display_name"] = model.RuleTooLong
		}
	}
	if in.Phone != nil {
		trimmed := strings.TrimSpace(*in.Phone)
		in.Phone = &trimmed
		if trimmed != "" && (strings.Contains(trimmed, "  ") || !phonePattern.MatchString(strings.ReplaceAll(trimmed, " ", ""))) {
			fields["phone"] = model.RuleFormat
		}
	}
	if len(fields) > 0 {
		return nil, fields
	}
	user, err := u.users.UpdateProfile(ctx, in.UserID, in.Username, in.DisplayName, in.Phone)
	if err != nil {
		return nil, err
	}
	return &UserProfileOutput{User: user}, nil
}

func (u *userUsecase) ReplaceAvatar(ctx context.Context, in *UserAvatarInput) (*UserProfileOutput, error) {
	user, err := u.users.ReplaceAvatar(ctx, in.UserID, in.Bytes)
	if err != nil {
		return nil, err
	}
	return &UserProfileOutput{User: user}, nil
}

func (u *userUsecase) RemoveAvatar(ctx context.Context, in *UserProfileInput) (*UserProfileOutput, error) {
	user, err := u.users.RemoveAvatar(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &UserProfileOutput{User: user}, nil
}
