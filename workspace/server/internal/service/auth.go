package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type RateRule struct {
	Count  int
	Window time.Duration
}

type LoginRateRule struct {
	Count      int
	EmailCount int
	Window     time.Duration
}

type AuthConfig struct {
	RegistrationCodeTTL time.Duration
	ResetCodeTTL        time.Duration
	AccessTokenTTL      time.Duration
	AttemptLimit        int
	AccessTokenSecret   string
	RegisterRate        RateRule
	RegisterVerifyRate  RateRule
	LoginRate           LoginRateRule
	ForgotRate          RateRule
	ResetRate           RateRule
}

type Registration struct {
	Email        string
	DisplayName  string
	TermsVersion string
	ReturnTo     string
}

type RestoreCode func(context.Context) error

type AuthService interface {
	CheckRegistrationRate(ctx context.Context, email string) error
	CheckRegistrationVerifyRate(ctx context.Context, email string) error
	ReserveLogin(ctx context.Context, email, clientIP string) error
	ReleaseLogin(ctx context.Context, email, clientIP string) error
	CheckForgotPasswordRate(ctx context.Context, email string) error
	CheckResetPasswordRate(ctx context.Context, email string) error
	SendRegistrationCode(ctx context.Context, email, termsVersion, returnTo string) error
	VerifyRegistrationCode(ctx context.Context, email, code string) (Registration, RestoreCode, error)
	SendPasswordResetCode(ctx context.Context, email string) error
	VerifyPasswordResetCode(ctx context.Context, email, code string) (RestoreCode, error)
	CheckResetCodeRate(ctx context.Context, email string) error
	SendPasswordChangedNotice(ctx context.Context, email string) error
	HashPassword(password string) (string, error)
	CheckPassword(hash, password string) bool
	NewAccessToken(userID, sessionID string) (string, time.Time, error)
	VerifyAccessToken(token string) (userID, sessionID string, err error)
}

type accessTokenClaims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

type authService struct {
	config AuthConfig
	mailer Mailer
	codes  CodeStore
	limits LoginRateLimiter
}

func NewAuthService(config AuthConfig, mailer Mailer, codes CodeStore, limits LoginRateLimiter) AuthService {
	return &authService{config: config, mailer: mailer, codes: codes, limits: limits}
}

func (s *authService) CheckRegistrationRate(ctx context.Context, email string) error {
	return s.checkRate(ctx, "register:", email, s.config.RegisterRate)
}

func (s *authService) CheckRegistrationVerifyRate(ctx context.Context, email string) error {
	return s.checkRate(ctx, "register-verify:", email, s.config.RegisterVerifyRate)
}

func (s *authService) ReserveLogin(ctx context.Context, email, clientIP string) error {
	allowed, err := s.limits.AllowLogin(ctx, email, clientIP,
		s.config.LoginRate.Count, s.config.LoginRate.EmailCount, s.config.LoginRate.Window)
	if err != nil {
		return err
	}
	if !allowed {
		return model.ErrRateLimited
	}
	return nil
}

func (s *authService) ReleaseLogin(ctx context.Context, email, clientIP string) error {
	return s.limits.ReleaseLogin(ctx, email, clientIP)
}

func (s *authService) CheckForgotPasswordRate(ctx context.Context, email string) error {
	return s.checkRate(ctx, "forgot:", email, s.config.ForgotRate)
}

func (s *authService) CheckResetPasswordRate(ctx context.Context, email string) error {
	return s.checkRate(ctx, "reset:", email, s.config.ResetRate)
}

func (s *authService) CheckResetCodeRate(ctx context.Context, email string) error {
	return s.checkRate(ctx, "reset-code:", email, s.config.ResetRate)
}

func (s *authService) checkRate(ctx context.Context, scope, email string, rule RateRule) error {
	allowed, err := s.limits.Allow(ctx, scope+email, rule.Count, rule.Window)
	if err != nil {
		return err
	}
	if !allowed {
		return model.ErrRateLimited
	}
	return nil
}

func (s *authService) SendRegistrationCode(ctx context.Context, email, termsVersion, returnTo string) error {
	metadata := map[string]string{"accepted_terms_version": termsVersion, "return_to": returnTo,
		"display_name": defaultDisplayName(email)}
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	return s.sendCode(ctx, "registration:"+normalizedEmail, email, "Mã xác minh HarmoTrek", metadata, s.config.RegistrationCodeTTL)
}

func (s *authService) SendPasswordResetCode(ctx context.Context, email string) error {
	return s.sendCode(ctx, "reset:"+email, email, "Đặt lại mật khẩu HarmoTrek", nil, s.config.ResetCodeTTL)
}

func (s *authService) sendCode(ctx context.Context, key, email, subject string, metadata map[string]string, ttl time.Duration) error {
	value, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return fmt.Errorf("generate verification code: %w", err)
	}
	code := fmt.Sprintf("%06d", value.Int64())
	if err := s.codes.Save(ctx, key, code, metadata, ttl); err != nil {
		return err
	}
	message := EmailMessage{To: email, Subject: subject, Body: code}
	if err := s.mailer.Send(ctx, message); err != nil {
		_ = s.codes.Delete(context.WithoutCancel(ctx), key, code)
		return fmt.Errorf("send verification code: %w", err)
	}
	return nil
}

func (s *authService) VerifyRegistrationCode(ctx context.Context, email, code string) (Registration, RestoreCode, error) {
	key := "registration:" + email
	checked, err := s.checkCode(ctx, key, code)
	if err != nil {
		return Registration{}, nil, err
	}
	metadata := checked.Metadata
	displayName := metadata["display_name"]
	if displayName == "" {
		displayName = defaultDisplayName(email)
	}
	registration := Registration{Email: email, DisplayName: displayName, TermsVersion: metadata["accepted_terms_version"], ReturnTo: metadata["return_to"]}
	return registration, s.restoreCode(key, code, checked), nil
}

func (s *authService) VerifyPasswordResetCode(ctx context.Context, email, code string) (RestoreCode, error) {
	key := "reset:" + email
	checked, err := s.checkCode(ctx, key, code)
	if err != nil {
		return nil, err
	}
	return s.restoreCode(key, code, checked), nil
}

func (s *authService) checkCode(ctx context.Context, key, code string) (CheckedCode, error) {
	checked, err := s.codes.Check(ctx, key, code, s.config.AttemptLimit)
	if errors.Is(err, ErrCodeNotFound) {
		return CheckedCode{}, model.ErrCodeExpired
	}
	if errors.Is(err, ErrCodeMismatch) {
		return CheckedCode{}, model.ErrCodeInvalid
	}
	if err != nil {
		return CheckedCode{}, err
	}
	return checked, nil
}

func (s *authService) restoreCode(key, code string, checked CheckedCode) RestoreCode {
	return func(ctx context.Context) error {
		return s.codes.Restore(ctx, key, code, checked.Metadata, checked.TTL)
	}
}

func (s *authService) SendPasswordChangedNotice(ctx context.Context, email string) error {
	message := EmailMessage{To: email, Subject: "Mật khẩu HarmoTrek đã thay đổi",
		Body: "Mật khẩu tài khoản HarmoTrek của bạn đã thay đổi. Nếu đây không phải là bạn, hãy liên hệ hỗ trợ."}
	if err := s.mailer.Send(ctx, message); err != nil {
		return fmt.Errorf("send password changed notice: %w", err)
	}
	return nil
}

func (s *authService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func (s *authService) CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (s *authService) VerifyAccessToken(token string) (string, string, error) {
	claims := &accessTokenClaims{}
	parsed, err := jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired()).
		ParseWithClaims(token, claims, func(_ *jwt.Token) (any, error) {
			return []byte(s.config.AccessTokenSecret), nil
		})
	if err != nil || !parsed.Valid || claims.Subject == "" || claims.SessionID == "" {
		return "", "", model.ErrUnauthenticated
	}
	if _, err := uuid.Parse(claims.Subject); err != nil {
		return "", "", model.ErrUnauthenticated
	}
	if _, err := uuid.Parse(claims.SessionID); err != nil {
		return "", "", model.ErrUnauthenticated
	}
	return claims.Subject, claims.SessionID, nil
}

func (s *authService) NewAccessToken(userID, sessionID string) (string, time.Time, error) {
	if s.config.AccessTokenSecret == "" {
		return "", time.Time{}, fmt.Errorf("access token secret is empty")
	}
	now := time.Now().UTC()
	expiresAt := now.Add(s.config.AccessTokenTTL)
	claims := accessTokenClaims{SessionID: sessionID, RegisteredClaims: jwt.RegisteredClaims{Subject: userID,
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(expiresAt)}}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.config.AccessTokenSecret))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return token, expiresAt, nil
}
