package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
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

type AuthConfig struct {
	RegistrationCodeTTL time.Duration
	AccessTokenTTL      time.Duration
	AttemptLimit        int
	AccessTokenSecret   string
	RegisterRate        RateRule
	RegisterVerifyRate  RateRule
	LoginRate           RateRule
}

type Registration struct {
	Email        string
	TermsVersion string
	ReturnTo     string
}

type AuthService interface {
	CheckRegistrationRate(ctx context.Context, email string) error
	CheckRegistrationVerifyRate(ctx context.Context, email string) error
	CheckLoginRate(ctx context.Context, identifier string) error
	SendRegistrationCode(ctx context.Context, email, termsVersion, returnTo string) error
	VerifyRegistrationCode(ctx context.Context, email, code string) (Registration, error)
	ConsumeRegistrationCode(ctx context.Context, email string) error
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
	limits RateLimiter
}

func NewAuthService(config AuthConfig, mailer Mailer, codes CodeStore, limits RateLimiter) AuthService {
	return &authService{config: config, mailer: mailer, codes: codes, limits: limits}
}

func (s *authService) CheckRegistrationRate(ctx context.Context, email string) error {
	return s.checkRate(ctx, "register:", email, s.config.RegisterRate)
}

func (s *authService) CheckRegistrationVerifyRate(ctx context.Context, email string) error {
	return s.checkRate(ctx, "register-verify:", email, s.config.RegisterVerifyRate)
}

func (s *authService) CheckLoginRate(ctx context.Context, identifier string) error {
	return s.checkRate(ctx, "login:", identifier, s.config.LoginRate)
}

func (s *authService) checkRate(ctx context.Context, scope, identifier string, rule RateRule) error {
	allowed, err := s.limits.Allow(ctx, scope+identifier, rule.Count, rule.Window)
	if err != nil {
		return err
	}
	if !allowed {
		return model.ErrRateLimited
	}
	return nil
}

func (s *authService) SendRegistrationCode(ctx context.Context, email, termsVersion, returnTo string) error {
	value, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return fmt.Errorf("generate verification code: %w", err)
	}
	code := fmt.Sprintf("%06d", value.Int64())
	key := "registration:" + email
	metadata := map[string]string{"accepted_terms_version": termsVersion, "return_to": returnTo}
	if err := s.codes.Save(ctx, key, code, metadata, s.config.RegistrationCodeTTL); err != nil {
		return err
	}
	message := EmailMessage{To: email, Subject: "Mã xác minh HarmoTrek", Body: code}
	if err := s.mailer.Send(ctx, message); err != nil {
		_ = s.codes.Delete(context.WithoutCancel(ctx), key)
		return fmt.Errorf("send verification code: %w", err)
	}
	return nil
}

func (s *authService) VerifyRegistrationCode(ctx context.Context, email, code string) (Registration, error) {
	metadata, err := s.codes.Check(ctx, "registration:"+email, code, s.config.AttemptLimit)
	if errors.Is(err, ErrCodeNotFound) {
		return Registration{}, model.ErrCodeExpired
	}
	if errors.Is(err, ErrCodeMismatch) {
		return Registration{}, model.ErrCodeInvalid
	}
	if err != nil {
		return Registration{}, err
	}
	return Registration{Email: email, TermsVersion: metadata["accepted_terms_version"], ReturnTo: metadata["return_to"]}, nil
}

func (s *authService) ConsumeRegistrationCode(ctx context.Context, email string) error {
	return s.codes.Delete(ctx, "registration:"+email)
}

func (s *authService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func (s *authService) CheckPassword(hash, password string) bool {
	if hash == "" {
		// This fixed dummy keeps unknown and Google-only identifiers on the same bcrypt path.
		hash = "$2a$10$6SDDj1xaY4TLXT5cQdWCI.MqusimMtrACHP38GBZ9JV0pF58y31q."
	}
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
