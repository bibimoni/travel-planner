package usecase

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

var phonePattern = regexp.MustCompile(`^(\+?84|0)\d{9,12}$`)

type UserUsecase interface {
	ViewProfile(ctx context.Context, in *UserProfileInput) (*UserProfileOutput, error)
	EditProfile(ctx context.Context, in *UserProfileEditInput) (*UserProfileOutput, error)
	ReplaceAvatar(ctx context.Context, in *UserAvatarInput) (*UserProfileOutput, error)
	RemoveAvatar(ctx context.Context, in *UserProfileInput) (*UserProfileOutput, error)
	SavePreferences(ctx context.Context, in *PreferenceInput) (*PreferenceOutput, error)
	SaveSettings(ctx context.Context, in *SettingsInput) (*SettingsOutput, error)
}

type UserProfileInput struct{ UserID string }

type UserProfileEditInput struct {
	UserID      string
	DisplayName *string
	Phone       *string
}

type UserAvatarInput struct {
	UserID string
	Bytes  []byte
}

type UserProfileOutput struct{ User model.User }

type PreferenceInput struct {
	UserID     string
	FreeText   *string
	PlaceTypes *[]string
	Activities *[]string
	Avoid      *[]string
	TravelPace *string
}

type PreferenceOutput struct{ Preferences model.PreferenceProfile }

type SettingsInput struct {
	UserID                string
	ConfirmPlanParameters bool
}

type SettingsOutput struct{ ConfirmPlanParameters bool }

type userUsecase struct {
	users       service.UserService
	preferences service.PreferenceService
	chat        service.ChatService
}

func NewUserUsecase(users service.UserService, preferences service.PreferenceService, chat service.ChatService) UserUsecase {
	return &userUsecase{users: users, preferences: preferences, chat: chat}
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
	if in.DisplayName != nil {
		trimmed := strings.TrimSpace(*in.DisplayName)
		in.DisplayName = &trimmed
		switch {
		case trimmed == "":
			fields["display_name"] = model.RuleRequired
		case utf8.RuneCountInString(trimmed) > model.DisplayNameMaxLength:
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
	user, err := u.users.UpdateProfile(ctx, in.UserID, in.DisplayName, in.Phone)
	if err != nil {
		return nil, err
	}
	if in.DisplayName != nil {
		pushName(ctx, u.chat, user)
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

func (u *userUsecase) SavePreferences(ctx context.Context, in *PreferenceInput) (*PreferenceOutput, error) {
	profile, err := u.preferences.Get(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	if in.FreeText != nil {
		profile.FreeText = *in.FreeText
	}
	if in.PlaceTypes != nil {
		profile.PlaceTypes = *in.PlaceTypes
	}
	if in.Activities != nil {
		profile.Activities = *in.Activities
	}
	if in.Avoid != nil {
		profile.Avoid = *in.Avoid
	}
	if in.TravelPace != nil {
		profile.TravelPace = *in.TravelPace
	}
	saved, err := u.preferences.Save(ctx, profile)
	if err != nil {
		return nil, err
	}
	return &PreferenceOutput{Preferences: saved}, nil
}

func (u *userUsecase) SaveSettings(ctx context.Context, in *SettingsInput) (*SettingsOutput, error) {
	if err := u.users.SetConfirmPlanParameters(ctx, in.UserID, in.ConfirmPlanParameters); err != nil {
		return nil, err
	}
	return &SettingsOutput{ConfirmPlanParameters: in.ConfirmPlanParameters}, nil
}
