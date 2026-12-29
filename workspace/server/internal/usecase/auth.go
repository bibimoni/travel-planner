package usecase

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type AuthUsecase interface {
	CurrentTerms(ctx context.Context, in *CurrentTermsInput) (*CurrentTermsOutput, error)
	Register(ctx context.Context, in *RegisterInput) error
	VerifyRegistration(ctx context.Context, in *RegisterVerifyInput) (*AuthOutput, error)
	CheckRegistrationCode(ctx context.Context, in *CodeCheckInput) error
	Login(ctx context.Context, in *LoginInput) (*AuthOutput, error)
	ForgotPassword(ctx context.Context, in *ForgotPasswordInput) error
	ResetPassword(ctx context.Context, in *ResetPasswordInput) error
	CheckResetCode(ctx context.Context, in *CodeCheckInput) error
	ChangePassword(ctx context.Context, in *ChangePasswordInput) error
	ListSessions(ctx context.Context, in *SessionListInput) (*SessionListOutput, error)
	EndSession(ctx context.Context, in *SessionEndInput) error
	Refresh(ctx context.Context, in *RefreshInput) (*AuthOutput, error)
	Logout(ctx context.Context, in *LogoutInput) error
	RunPasswordResetWorker(ctx context.Context) error
	Close()
}

type CurrentTermsInput struct{}

type CurrentTermsOutput struct{ Terms model.Terms }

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
	DeviceInfo           string
}

// CodeCheckInput is the code step of a two-page flow: the page only learns whether the code is right.
type CodeCheckInput struct {
	Email string
	Code  string
}

type LoginInput struct {
	Email                string
	Password             string
	AcceptedTermsVersion string
	ReturnTo             string
	DeviceInfo           string
	ClientIP             string
}

type ForgotPasswordInput struct{ Email string }

type ResetPasswordInput struct {
	Email                string
	Code                 string
	Password             string
	PasswordConfirmation string
}

type ChangePasswordInput struct {
	UserID               string
	SessionID            string
	CurrentPassword      string
	NewPassword          string
	PasswordConfirmation string
}

type SessionListInput struct {
	UserID    string
	SessionID string
}

type SessionListOutput struct {
	Sessions         []model.LoginSession
	CurrentSessionID string
}

type SessionEndInput struct {
	UserID    string
	SessionID string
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
	users      service.UserService
	auth       service.AuthService
	sessions   service.SessionService
	resetJobs  service.PasswordResetQueue
	chat       service.ChatService
	resetPoll  time.Duration
	background context.Context
	stop       context.CancelFunc
	taskMu     sync.Mutex
	closed     bool
}

func NewAuthUsecase(users service.UserService, auth service.AuthService, sessions service.SessionService, resetJobs service.PasswordResetQueue, chat service.ChatService,
	resetPoll time.Duration) AuthUsecase {
	background, stop := context.WithCancel(context.Background())
	return &authUsecase{users: users, auth: auth, sessions: sessions, resetJobs: resetJobs, chat: chat, resetPoll: resetPoll, background: background, stop: stop}
}

// CurrentTerms is UC-01-0001 step 2: the client shows these terms and sends their version back to Register.
func (u *authUsecase) CurrentTerms(ctx context.Context, _ *CurrentTermsInput) (*CurrentTermsOutput, error) {
	terms, err := u.users.CurrentTerms(ctx)
	if err != nil {
		return nil, err
	}
	return &CurrentTermsOutput{Terms: terms}, nil
}

func (u *authUsecase) Register(ctx context.Context, in *RegisterInput) error {
	if err := validateReturnTo(in.ReturnTo, "return_to"); err != nil {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if err := u.auth.CheckRegistrationRate(ctx, email); err != nil {
		return err
	}
	currentTerms, err := u.users.CurrentTermsVersion(ctx)
	if err != nil {
		return err
	}
	if in.AcceptedTermsVersion != currentTerms {
		return model.ErrTermsOutdated
	}
	existing, err := u.users.ByEmail(ctx, email)
	if err == nil && existing.PasswordHash != "" {
		return model.ErrEmailTaken
	}
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return err
	}
	return u.auth.SendRegistrationCode(ctx, strings.TrimSpace(in.Email), in.AcceptedTermsVersion, in.ReturnTo)
}

func (u *authUsecase) VerifyRegistration(ctx context.Context, in *RegisterVerifyInput) (output *AuthOutput, err error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if err := u.auth.CheckRegistrationVerifyRate(ctx, email); err != nil {
		return nil, err
	}
	if err := validPassword(in.Password, "password"); err != nil {
		return nil, err
	}
	if err := validatePasswordConfirmation(in.Password, in.PasswordConfirmation); err != nil {
		return nil, err
	}
	registration, restore, err := u.auth.VerifyRegistrationCode(ctx, email, in.Code)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, restore(context.WithoutCancel(ctx)))
		}
	}()
	passwordHash, err := u.auth.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	currentTerms, err := u.users.CurrentTermsVersion(ctx)
	if err != nil {
		return nil, err
	}
	if registration.TermsVersion != currentTerms {
		return nil, model.ErrTermsOutdated
	}
	existing, findErr := u.users.ByEmail(ctx, registration.Email)
	var user model.User
	switch {
	case findErr == nil && existing.PasswordHash == "" && existing.GoogleSub != "":
		user, err = u.users.AttachPassword(ctx, existing.ID, passwordHash, registration.TermsVersion)
	case findErr == nil:
		err = model.ErrEmailTaken
	case errors.Is(findErr, model.ErrNotFound):
		user, err = u.users.CreateTraveler(ctx, registration.Email, passwordHash, registration.TermsVersion, registration.DisplayName)
	default:
		err = findErr
	}
	if err != nil {
		return nil, err
	}
	pushName(ctx, u.chat, user)
	out, err := u.newAuthOutput(ctx, user, registration.ReturnTo, in.DeviceInfo)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CheckRegistrationCode puts the code back after a match, so the password step can still use it.
func (u *authUsecase) CheckRegistrationCode(ctx context.Context, in *CodeCheckInput) error {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if err := u.auth.CheckRegistrationVerifyRate(ctx, email); err != nil {
		return err
	}
	_, restore, err := u.auth.VerifyRegistrationCode(ctx, email, in.Code)
	if err != nil {
		return err
	}
	return restore(context.WithoutCancel(ctx))
}

func (u *authUsecase) Login(ctx context.Context, in *LoginInput) (*AuthOutput, error) {
	if err := validateReturnTo(in.ReturnTo, "return_to"); err != nil {
		return nil, err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if err := u.auth.ReserveLogin(ctx, email, in.ClientIP); err != nil {
		return nil, err
	}
	user, err := u.users.ByEmail(ctx, email)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return nil, errors.Join(err, u.auth.ReleaseLogin(ctx, email, in.ClientIP))
	}
	passwordMatches := u.auth.CheckPassword(user.PasswordHash, in.Password)
	if err != nil || user.PasswordHash == "" || !passwordMatches {
		return nil, model.ErrInvalidCredentials
	}
	if err := u.auth.ReleaseLogin(ctx, email, in.ClientIP); err != nil {
		return nil, err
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
	return u.newAuthOutput(ctx, user, in.ReturnTo, in.DeviceInfo)
}

func (u *authUsecase) ForgotPassword(ctx context.Context, in *ForgotPasswordInput) error {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if err := u.auth.CheckForgotPasswordRate(ctx, email); err != nil {
		return err
	}
	user, err := u.users.ByEmail(ctx, email)
	if errors.Is(err, model.ErrNotFound) {
		return model.ErrEmailNotRegistered
	}
	if err != nil {
		return err
	}
	if user.PasswordHash == "" {
		return model.ErrPasswordNotSet
	}
	u.taskMu.Lock()
	closed := u.closed
	u.taskMu.Unlock()
	if closed {
		return nil
	}
	for {
		err := u.resetJobs.Enqueue(ctx, email)
		if err == nil {
			return nil
		}
		if !errors.Is(err, service.ErrPasswordResetQueueFull) {
			return err
		}
		if u.resetPoll <= 0 {
			return errors.New("password reset poll interval must be positive")
		}
		timer := time.NewTimer(u.resetPoll)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (u *authUsecase) RunPasswordResetWorker(ctx context.Context) error {
	if u.resetPoll <= 0 {
		return errors.New("password reset poll interval must be positive")
	}
	workerCtx, cancel := context.WithCancel(ctx)
	stopBackground := context.AfterFunc(u.background, cancel)
	defer cancel()
	defer stopBackground()
	poll := time.NewTicker(u.resetPoll)
	defer poll.Stop()
	for {
		if err := u.processNextPasswordReset(workerCtx); err != nil && workerCtx.Err() == nil {
			logger.Get(workerCtx).Error().Err(err).Msg("process password reset job")
		}
		select {
		case <-workerCtx.Done():
			return nil
		case <-poll.C:
		}
	}
}

func (u *authUsecase) processNextPasswordReset(ctx context.Context) error {
	delivery, err := u.resetJobs.Dequeue(ctx)
	if err != nil || delivery == nil {
		return err
	}
	if err := u.deliverPasswordReset(ctx, delivery.Email); err != nil {
		return errors.Join(err, u.resetJobs.Release(context.WithoutCancel(ctx), *delivery, ctx.Err() == nil))
	}
	return u.resetJobs.Acknowledge(context.WithoutCancel(ctx), *delivery)
}

func (u *authUsecase) deliverPasswordReset(ctx context.Context, email string) error {
	user, err := u.users.ByEmail(ctx, email)
	if errors.Is(err, model.ErrNotFound) || err == nil && user.PasswordHash == "" {
		return nil
	}
	if err != nil {
		return err
	}
	return u.auth.SendPasswordResetCode(ctx, email)
}

func (u *authUsecase) Close() {
	u.taskMu.Lock()
	if !u.closed {
		u.closed = true
		u.stop()
	}
	u.taskMu.Unlock()
}

func (u *authUsecase) ResetPassword(ctx context.Context, in *ResetPasswordInput) (err error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if err := u.auth.CheckResetPasswordRate(ctx, email); err != nil {
		return err
	}
	if err := validPassword(in.Password, "password"); err != nil {
		return err
	}
	if err := validatePasswordConfirmation(in.Password, in.PasswordConfirmation); err != nil {
		return err
	}
	restore, err := u.auth.VerifyPasswordResetCode(ctx, email, in.Code)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, restore(context.WithoutCancel(ctx)))
		}
	}()
	user, err := u.users.ByEmail(ctx, email)
	if errors.Is(err, model.ErrNotFound) || err == nil && user.PasswordHash == "" {
		return model.ErrCodeExpired
	}
	if err != nil {
		return err
	}
	passwordHash, err := u.auth.HashPassword(in.Password)
	if err != nil {
		return err
	}
	if err := u.users.SetPassword(ctx, user.ID, passwordHash, user.CredentialVersion, ""); err != nil {
		return err
	}
	return nil
}

// CheckResetCode puts the code back after a match, so the password step can still use it.
func (u *authUsecase) CheckResetCode(ctx context.Context, in *CodeCheckInput) error {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if err := u.auth.CheckResetCodeRate(ctx, email); err != nil {
		return err
	}
	restore, err := u.auth.VerifyPasswordResetCode(ctx, email, in.Code)
	if err != nil {
		return err
	}
	return restore(context.WithoutCancel(ctx))
}

func (u *authUsecase) ChangePassword(ctx context.Context, in *ChangePasswordInput) error {
	user, err := u.users.ByID(ctx, in.UserID)
	if err != nil {
		return err
	}
	if user.PasswordHash != "" {
		if in.CurrentPassword == "" {
			return model.InvalidFields{"current_password": model.RuleRequired}
		}
		if !u.auth.CheckPassword(user.PasswordHash, in.CurrentPassword) {
			return model.ErrInvalidCredentials
		}
	}
	if err := validPassword(in.NewPassword, "new_password"); err != nil {
		return err
	}
	if err := validatePasswordConfirmation(in.NewPassword, in.PasswordConfirmation); err != nil {
		return err
	}
	passwordHash, err := u.auth.HashPassword(in.NewPassword)
	if err != nil {
		return err
	}
	if err := u.users.SetPassword(ctx, user.ID, passwordHash, user.CredentialVersion, in.SessionID); err != nil {
		return err
	}
	if err := u.auth.SendPasswordChangedNotice(ctx, user.Email); err != nil {
		logger.Get(ctx).Error().Err(err).Msg("send password changed notice after commit")
	}
	return nil
}

func (u *authUsecase) ListSessions(ctx context.Context, in *SessionListInput) (*SessionListOutput, error) {
	sessions, err := u.sessions.ListActive(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &SessionListOutput{Sessions: sessions, CurrentSessionID: in.SessionID}, nil
}

func (u *authUsecase) EndSession(ctx context.Context, in *SessionEndInput) error {
	return u.sessions.End(ctx, in.UserID, in.SessionID)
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

func (u *authUsecase) newAuthOutput(ctx context.Context, user model.User, returnTo, deviceInfo string) (*AuthOutput, error) {
	sessionID, refreshToken, refreshExpiresAt, err := u.sessions.Start(ctx, user.ID, deviceInfo, user.CredentialVersion)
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

func validateReturnTo(returnTo, field string) error {
	if returnTo != "" && (!strings.HasPrefix(returnTo, "/") || strings.HasPrefix(returnTo, "//") || strings.ContainsAny(returnTo, "\\\r\n")) {
		return model.InvalidFields{field: model.RuleFormat}
	}
	return nil
}

func validatePasswordConfirmation(password, confirmation string) error {
	if confirmation != "" && password != confirmation {
		return model.InvalidFields{"password_confirmation": model.RuleInvalid}
	}
	return nil
}

func validPassword(password, field string) error {
	var upper, digit bool
	for _, character := range password {
		upper = upper || unicode.IsUpper(character)
		digit = digit || unicode.IsDigit(character)
	}
	if utf8.RuneCountInString(password) < 8 || len(password) > 72 || !upper || !digit {
		return model.InvalidFields{field: model.RuleFormat}
	}
	return nil
}
