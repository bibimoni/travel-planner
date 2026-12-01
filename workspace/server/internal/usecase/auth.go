package usecase

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type AuthUsecase interface {
	Register(ctx context.Context, in *RegisterInput) error
	VerifyRegistration(ctx context.Context, in *RegisterVerifyInput) (*AuthOutput, error)
	Login(ctx context.Context, in *LoginInput) (*AuthOutput, error)
	Refresh(ctx context.Context, in *RefreshInput) (*AuthOutput, error)
	Logout(ctx context.Context, in *LogoutInput) error
}

type RegisterInput struct {
	Email                string
	AcceptedTermsVersion string
	ReturnTo             string
}

type RegisterVerifyInput struct {
	Email                string
	Code                 string
	Password             string
	PasswordConfirmation string
}

type LoginInput struct {
	Identifier           string
	Password             string
	AcceptedTermsVersion string
	ReturnTo             string
}

type RefreshInput struct{ RefreshToken string }
type LogoutInput struct{ RefreshToken string }

type AuthOutput struct {
	User                  model.User
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
	ReturnTo              string
}

type authUsecase struct {
	users    service.UserService
	auth     service.AuthService
	sessions service.SessionService
}

func NewAuthUsecase(users service.UserService, auth service.AuthService, sessions service.SessionService) AuthUsecase {
	return &authUsecase{users: users, auth: auth, sessions: sessions}
}

func (u *authUsecase) Register(ctx context.Context, in *RegisterInput) error {
	if err := validateReturnTo(in.ReturnTo); err != nil {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if err := u.auth.CheckRegistrationRate(ctx, email); err != nil {
		return err
	}
	existing, err := u.users.ByEmail(ctx, email)
	if err == nil && existing.PasswordHash != "" {
		return model.ErrEmailTaken
	}
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return err
	}
	return u.auth.SendRegistrationCode(ctx, email, in.AcceptedTermsVersion, in.ReturnTo)
}

func (u *authUsecase) VerifyRegistration(ctx context.Context, in *RegisterVerifyInput) (*AuthOutput, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if err := u.auth.CheckRegistrationVerifyRate(ctx, email); err != nil {
		return nil, err
	}
	if err := validPassword(in.Password); err != nil {
		return nil, err
	}
	if in.PasswordConfirmation != "" && in.Password != in.PasswordConfirmation {
		return nil, model.InvalidFields{"password_confirmation": model.RuleInvalid}
	}
	registration, err := u.auth.VerifyRegistrationCode(ctx, email, in.Code)
	if err != nil {
		return nil, err
	}
	passwordHash, err := u.auth.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	existing, findErr := u.users.ByEmail(ctx, registration.Email)
	var user model.User
	switch {
	case findErr == nil && existing.PasswordHash == "" && existing.GoogleSub != "":
		user, err = u.users.AttachPassword(ctx, existing.ID, passwordHash, registration.TermsVersion)
	case findErr == nil:
		err = model.ErrEmailTaken
	case errors.Is(findErr, model.ErrNotFound):
		user, err = u.users.CreateTraveler(ctx, registration.Email, passwordHash, registration.TermsVersion)
	default:
		err = findErr
	}
	if err != nil {
		return nil, err
	}
	out, err := u.newAuthOutput(ctx, user, registration.ReturnTo)
	if err != nil {
		return nil, err
	}
	if err := u.auth.ConsumeRegistrationCode(ctx, email); err != nil {
		return nil, err
	}
	return out, nil
}

func (u *authUsecase) Login(ctx context.Context, in *LoginInput) (*AuthOutput, error) {
	if err := validateReturnTo(in.ReturnTo); err != nil {
		return nil, err
	}
	identifier := strings.ToLower(strings.TrimSpace(in.Identifier))
	if err := u.auth.CheckLoginRate(ctx, identifier); err != nil {
		return nil, err
	}
	user, err := u.users.ByIdentifier(ctx, identifier)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return nil, err
	}
	passwordMatches := u.auth.CheckPassword(user.PasswordHash, in.Password)
	if err != nil || user.PasswordHash == "" || !passwordMatches {
		return nil, model.ErrInvalidCredentials
	}
	if user.Locked {
		return nil, model.ErrAccountLocked
	}
	currentTerms, err := u.users.CurrentTermsVersion(ctx)
	if err != nil {
		return nil, err
	}
	if user.AcceptedTermsVersion != currentTerms {
		if in.AcceptedTermsVersion != currentTerms {
			return nil, model.ErrTermsOutdated
		}
		user, err = u.users.AcceptTerms(ctx, user.ID, currentTerms)
		if err != nil {
			return nil, err
		}
	}
	return u.newAuthOutput(ctx, user, in.ReturnTo)
}

func (u *authUsecase) Refresh(ctx context.Context, in *RefreshInput) (*AuthOutput, error) {
	session, refreshToken, err := u.sessions.Refresh(ctx, in.RefreshToken)
	if err != nil {
		return nil, err
	}
	user, err := u.users.ByID(ctx, session.UserID)
	if err != nil {
		return nil, err
	}
	if user.Locked {
		return nil, model.ErrAccountLocked
	}
	accessToken, accessExpiresAt, err := u.auth.NewAccessToken(user.ID, session.ID)
	if err != nil {
		return nil, err
	}
	return &AuthOutput{User: user, AccessToken: accessToken, AccessTokenExpiresAt: accessExpiresAt,
		RefreshToken: refreshToken, RefreshTokenExpiresAt: session.ExpiresAt}, nil
}

func (u *authUsecase) Logout(ctx context.Context, in *LogoutInput) error {
	return u.sessions.Logout(ctx, in.RefreshToken)
}

func (u *authUsecase) newAuthOutput(ctx context.Context, user model.User, returnTo string) (*AuthOutput, error) {
	sessionID, refreshToken, refreshExpiresAt, err := u.sessions.Start(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	accessToken, accessExpiresAt, err := u.auth.NewAccessToken(user.ID, sessionID)
	if err != nil {
		return nil, err
	}
	return &AuthOutput{User: user, AccessToken: accessToken, AccessTokenExpiresAt: accessExpiresAt,
		RefreshToken: refreshToken, RefreshTokenExpiresAt: refreshExpiresAt, ReturnTo: returnTo}, nil
}

func validateReturnTo(returnTo string) error {
	if returnTo != "" && (!strings.HasPrefix(returnTo, "/") || strings.HasPrefix(returnTo, "//") || strings.ContainsAny(returnTo, "\\\r\n")) {
		return model.InvalidFields{"return_to": model.RuleFormat}
	}
	return nil
}

func validPassword(password string) error {
	var upper, digit bool
	for _, character := range password {
		upper = upper || unicode.IsUpper(character)
		digit = digit || unicode.IsDigit(character)
	}
	if utf8.RuneCountInString(password) < 8 || len(password) > 72 || !upper || !digit {
		return model.InvalidFields{"password": model.RuleFormat}
	}
	return nil
}
