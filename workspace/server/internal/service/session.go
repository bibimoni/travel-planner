package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type SessionConfig struct {
	RefreshTokenTTL         time.Duration
	RefreshReuseGraceWindow time.Duration
	CleanupInterval         time.Duration
	HistoryRetention        time.Duration
}

type SessionService interface {
	Start(ctx context.Context, userID, deviceInfo string, expectedCredentialVersion int) (sessionID, refreshToken string, expiresAt time.Time, err error)
	Refresh(ctx context.Context, refreshToken string) (model.LoginSession, string, error)
	Logout(ctx context.Context, refreshToken string) error
	Active(ctx context.Context, sessionID string) (model.LoginSession, error)
	ListActive(ctx context.Context, userID string) ([]model.LoginSession, error)
	End(ctx context.Context, userID, sessionID string) error
	RevokeAll(ctx context.Context, userID string) error
	RevokeOthers(ctx context.Context, userID, currentSessionID string) error
	RunCleanup(ctx context.Context) error
}

type sessionService struct {
	sessions repository.LoginSessionRepository
	config   SessionConfig
}

func NewSessionService(sessions repository.LoginSessionRepository, config SessionConfig) SessionService {
	return &sessionService{sessions: sessions, config: config}
}

func (s *sessionService) Start(ctx context.Context, userID, deviceInfo string, expectedCredentialVersion int) (string, string, time.Time, error) {
	refreshToken, refreshHash, err := newRefreshToken()
	if err != nil {
		return "", "", time.Time{}, err
	}
	expiresAt := time.Now().Add(s.config.RefreshTokenTTL)
	sessionID, err := s.sessions.Create(ctx, userID, refreshHash, deviceInfo, expiresAt, expectedCredentialVersion)
	if err != nil {
		return "", "", time.Time{}, err
	}
	return sessionID, refreshToken, expiresAt, nil
}

func (s *sessionService) Refresh(ctx context.Context, refreshToken string) (model.LoginSession, string, error) {
	presentedHash, err := hashRefreshToken(refreshToken)
	if err != nil {
		return model.LoginSession{}, "", err
	}
	nextToken, nextHash, err := newRefreshToken()
	if err != nil {
		return model.LoginSession{}, "", err
	}
	session, rotated, err := s.sessions.Rotate(ctx, presentedHash, nextHash, s.config.RefreshReuseGraceWindow)
	if errors.Is(err, model.ErrNotFound) {
		return model.LoginSession{}, "", model.ErrUnauthenticated
	}
	if err != nil {
		return model.LoginSession{}, "", err
	}
	if !rotated {
		return session, "", nil
	}
	return session, nextToken, nil
}

func (s *sessionService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	hash, err := hashRefreshToken(refreshToken)
	if err != nil {
		return nil
	}
	return s.sessions.RevokeByHash(ctx, hash)
}

func (s *sessionService) Active(ctx context.Context, sessionID string) (model.LoginSession, error) {
	return s.sessions.ActiveByID(ctx, sessionID)
}

func (s *sessionService) ListActive(ctx context.Context, userID string) ([]model.LoginSession, error) {
	return s.sessions.ActiveByUserID(ctx, userID)
}

func (s *sessionService) End(ctx context.Context, userID, sessionID string) error {
	return s.sessions.RevokeByID(ctx, userID, sessionID)
}

func (s *sessionService) RevokeAll(ctx context.Context, userID string) error {
	return s.sessions.RevokeAll(ctx, userID)
}

func (s *sessionService) RevokeOthers(ctx context.Context, userID, currentSessionID string) error {
	return s.sessions.RevokeOthers(ctx, userID, currentSessionID)
}

func (s *sessionService) RunCleanup(ctx context.Context) error {
	if s.config.CleanupInterval <= 0 || s.config.HistoryRetention <= 0 {
		return errors.New("session cleanup interval and history retention must be positive")
	}
	tick := time.NewTicker(s.config.CleanupInterval)
	defer tick.Stop()
	for {
		if err := s.sessions.CleanupHistory(ctx, s.config.HistoryRetention); err != nil && ctx.Err() == nil {
			logger.Get(ctx).Error().Err(err).Msg("clean closed login session history")
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}

func newRefreshToken() (string, string, error) {
	bytes := make([]byte, model.RefreshTokenBytes)
	if _, err := rand.Read(bytes); err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	sum := sha256.Sum256(bytes)
	return base64.RawURLEncoding.EncodeToString(bytes), hex.EncodeToString(sum[:]), nil
}

func hashRefreshToken(token string) (string, error) {
	bytes, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(bytes) != model.RefreshTokenBytes {
		return "", model.ErrUnauthenticated
	}
	sum := sha256.Sum256(bytes)
	return hex.EncodeToString(sum[:]), nil
}
