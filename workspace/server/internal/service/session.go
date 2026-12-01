package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type SessionConfig struct {
	RefreshTokenTTL time.Duration
}

type SessionService interface {
	Start(ctx context.Context, userID string) (sessionID, refreshToken string, expiresAt time.Time, err error)
}

type sessionService struct {
	sessions repository.LoginSessionRepository
	config   SessionConfig
}

func NewSessionService(sessions repository.LoginSessionRepository, config SessionConfig) SessionService {
	return &sessionService{sessions: sessions, config: config}
}

func (s *sessionService) Start(ctx context.Context, userID string) (string, string, time.Time, error) {
	refreshToken, refreshHash, err := newRefreshToken()
	if err != nil {
		return "", "", time.Time{}, err
	}
	expiresAt := time.Now().Add(s.config.RefreshTokenTTL)
	sessionID, err := s.sessions.Create(ctx, userID, refreshHash, expiresAt)
	if err != nil {
		return "", "", time.Time{}, err
	}
	return sessionID, refreshToken, expiresAt, nil
}

func newRefreshToken() (string, string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(bytes), hashRefreshToken(bytes), nil
}

func hashRefreshToken(token []byte) string {
	decoded := make([]byte, base64.RawURLEncoding.DecodedLen(len(token)))
	if count, err := base64.RawURLEncoding.Decode(decoded, token); err == nil {
		token = decoded[:count]
	}
	sum := sha256.Sum256(token)
	return hex.EncodeToString(sum[:])
}
