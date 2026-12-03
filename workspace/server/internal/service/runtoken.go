package service

import (
	"context"
	"fmt"
	"slices"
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
	// Open is the agent middleware's check: the token verifies, and its run is still
	// processing for this very sender in this very chuyến đi.
	Open(ctx context.Context, token string, tool string) (model.RunPrincipal, error)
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
	OpenFor(ctx context.Context, requestID, senderID, tripID string) (bool, error)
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

// Open verifies the token and then binds it to the stored run. A valid signature is not
// enough: the run must still be processing for the token's own sender and chuyến đi, so a
// token whose claims were swapped cannot reach another person's run.
func (s *runTokenService) Open(ctx context.Context, token, tool string) (model.RunPrincipal, error) {
	run, err := s.Verify(ctx, token)
	if err != nil {
		return model.RunPrincipal{}, err
	}
	// The tool is decided on the verified claims, before touching the database: a token
	// that does not allow this route is forbidden whatever state its run is in.
	if !slices.Contains(run.Tools, tool) {
		return model.RunPrincipal{}, model.ErrForbidden
	}
	open, err := s.requests.OpenFor(ctx, run.RequestID, run.UserID, run.TripID)
	if err != nil {
		return model.RunPrincipal{}, err
	}
	if !open {
		return model.RunPrincipal{}, model.ErrAgentRunTokenInvalid
	}
	return model.RunPrincipal{RequestID: run.RequestID, UserID: run.UserID, TripID: run.TripID, Tools: run.Tools}, nil
}
