package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// RunToken is the narrow identity a Harness run uses to call back into Gin.
// It carries the run, the sender, the trip and the tools that run may use, nothing else.
type RunToken struct {
	RequestID string
	UserID    string
	TripID    string
	Tools     []string
	ExpiresAt time.Time
}

// RunTokenService signs and verifies run tokens. They carry no session, so a leaked
// token is useless once its run ends or its short lifetime passes.
type RunTokenService interface {
	Sign(ctx context.Context, run RunToken) (string, error)
	Verify(ctx context.Context, token string) (RunToken, error)
	// VerifyRunToken is Verify for the agent middleware; RequestStillProcessing ties the
	// token to its run, so a run that ended cannot use its token any more.
	VerifyRunToken(ctx context.Context, token string) (model.RunPrincipal, error)
	RequestStillProcessing(ctx context.Context, requestID string) (bool, error)
}

type runTokenClaims struct {
	RequestID string   `json:"rid"`
	TripID    string   `json:"tid"`
	Tools     []string `json:"tools"`
	jwt.RegisteredClaims
}

type RunTokenConfig struct {
	Secret string
	TTL    time.Duration
}

type runTokenService struct {
	config   RunTokenConfig
	requests RunStateLookup
}

// RunStateLookup is the narrow read the token verifier needs from the request store.
type RunStateLookup interface {
	Processing(ctx context.Context, requestID string) (bool, error)
}

func NewRunTokenService(config RunTokenConfig, requests RunStateLookup) RunTokenService {
	return &runTokenService{config: config, requests: requests}
}

func (s *runTokenService) Sign(_ context.Context, run RunToken) (string, error) {
	if s.config.Secret == "" {
		return "", fmt.Errorf("run token secret is empty")
	}
	if s.config.TTL <= 0 {
		return "", fmt.Errorf("run token ttl must be positive")
	}
	now := time.Now().UTC()
	claims := runTokenClaims{
		RequestID: run.RequestID, TripID: run.TripID, Tools: run.Tools,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: run.UserID, IssuedAt: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.config.TTL)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.config.Secret))
	if err != nil {
		return "", fmt.Errorf("sign run token: %w", err)
	}
	return token, nil
}

func (s *runTokenService) Verify(_ context.Context, token string) (RunToken, error) {
	claims := &runTokenClaims{}
	parsed, err := jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired()).
		ParseWithClaims(token, claims, func(_ *jwt.Token) (any, error) {
			return []byte(s.config.Secret), nil
		})
	if err != nil || !parsed.Valid {
		return RunToken{}, model.ErrAgentRunTokenInvalid
	}
	for _, id := range []string{claims.RequestID, claims.TripID, claims.Subject} {
		if _, err := uuid.Parse(id); err != nil {
			return RunToken{}, model.ErrAgentRunTokenInvalid
		}
	}
	return RunToken{
		RequestID: claims.RequestID, UserID: claims.Subject, TripID: claims.TripID,
		Tools: claims.Tools, ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}

// VerifyRunToken is the middleware-facing view of Verify.
func (s *runTokenService) VerifyRunToken(ctx context.Context, token string) (model.RunPrincipal, error) {
	run, err := s.Verify(ctx, token)
	if err != nil {
		return model.RunPrincipal{}, err
	}
	return model.RunPrincipal{RequestID: run.RequestID, UserID: run.UserID, TripID: run.TripID, Tools: run.Tools}, nil
}

// RequestStillProcessing ties a token to its run: a run that ended cannot use its token.
func (s *runTokenService) RequestStillProcessing(ctx context.Context, requestID string) (bool, error) {
	return s.requests.Processing(ctx, requestID)
}
