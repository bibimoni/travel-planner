package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type loginSessionRow struct {
	SessionID        string     `gorm:"column:session_id;type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           string     `gorm:"column:user_id;type:uuid"`
	RefreshTokenHash string     `gorm:"column:refresh_token_hash"`
	CreatedAt        time.Time  `gorm:"column:created_at;default:now()"`
	ExpiresAt        time.Time  `gorm:"column:expires_at"`
	RevokedAt        *time.Time `gorm:"column:revoked_at"`
}

func (loginSessionRow) TableName() string { return "login_sessions" }

func (r loginSessionRow) toModel() model.LoginSession {
	return model.LoginSession{ID: r.SessionID, UserID: r.UserID, CreatedAt: r.CreatedAt,
		ExpiresAt: r.ExpiresAt, RevokedAt: r.RevokedAt}
}

type usedRefreshTokenRow struct {
	RefreshTokenHash string    `gorm:"column:refresh_token_hash;primaryKey"`
	SessionID        string    `gorm:"column:session_id;type:uuid"`
	RotatedAt        time.Time `gorm:"column:rotated_at;default:now()"`
}

func (usedRefreshTokenRow) TableName() string { return "used_refresh_tokens" }

type LoginSessionRepository interface {
	Create(ctx context.Context, userID, refreshTokenHash string, expiresAt time.Time) (string, error)
	Rotate(ctx context.Context, presentedHash, nextHash string) (model.LoginSession, error)
	RevokeByHash(ctx context.Context, refreshTokenHash string) error
	ActiveByID(ctx context.Context, sessionID string) (model.LoginSession, error)
}

type loginSessionRepository struct{ db *gorm.DB }

func NewLoginSessionRepository(db *gorm.DB) LoginSessionRepository {
	return &loginSessionRepository{db: db}
}

func (r *loginSessionRepository) Create(ctx context.Context, userID, refreshTokenHash string, expiresAt time.Time) (string, error) {
	session := loginSessionRow{UserID: userID, RefreshTokenHash: refreshTokenHash, ExpiresAt: expiresAt}
	if err := r.db.WithContext(ctx).Create(&session).Error; err != nil {
		return "", fmt.Errorf("create login session: %w", err)
	}
	return session.SessionID, nil
}

func (r *loginSessionRepository) Rotate(ctx context.Context, presentedHash, nextHash string) (model.LoginSession, error) {
	var session loginSessionRow
	reused := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("refresh_token_hash = ?", presentedHash).First(&session).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			var used usedRefreshTokenRow
			usedErr := tx.Where("refresh_token_hash = ?", presentedHash).First(&used).Error
			if usedErr == nil {
				if err := tx.Table("login_sessions").Where("session_id = ? AND revoked_at IS NULL", used.SessionID).
					Update("revoked_at", time.Now()).Error; err != nil {
					return fmt.Errorf("revoke reused session: %w", err)
				}
				reused = true
				return nil
			}
			if errors.Is(usedErr, gorm.ErrRecordNotFound) {
				return model.ErrNotFound
			}
			return fmt.Errorf("find rotated token: %w", usedErr)
		}
		if err != nil {
			return fmt.Errorf("lock login session: %w", err)
		}
		if session.RevokedAt != nil || time.Now().After(session.ExpiresAt) {
			return model.ErrSessionRevoked
		}
		used := usedRefreshTokenRow{RefreshTokenHash: presentedHash, SessionID: session.SessionID}
		if err := tx.Create(&used).Error; err != nil {
			return fmt.Errorf("record rotated refresh token: %w", err)
		}
		if err := tx.Model(&loginSessionRow{}).Where("session_id = ?", session.SessionID).
			Update("refresh_token_hash", nextHash).Error; err != nil {
			return fmt.Errorf("rotate refresh token: %w", err)
		}
		return nil
	})
	if err != nil {
		return model.LoginSession{}, err
	}
	if reused {
		return model.LoginSession{}, model.ErrSessionRevoked
	}
	return session.toModel(), nil
}

func (r *loginSessionRepository) RevokeByHash(ctx context.Context, refreshTokenHash string) error {
	err := r.db.WithContext(ctx).Table("login_sessions").Where(`revoked_at IS NULL AND (
		refresh_token_hash = ? OR session_id IN (SELECT session_id FROM used_refresh_tokens WHERE refresh_token_hash = ?)
	)`, refreshTokenHash, refreshTokenHash).Update("revoked_at", time.Now()).Error
	if err != nil {
		return fmt.Errorf("revoke login session: %w", err)
	}
	return nil
}

func (r *loginSessionRepository) ActiveByID(ctx context.Context, sessionID string) (model.LoginSession, error) {
	var session loginSessionRow
	err := r.db.WithContext(ctx).First(&session, "session_id = ?", sessionID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.LoginSession{}, model.ErrSessionRevoked
	}
	if err != nil {
		return model.LoginSession{}, fmt.Errorf("get login session: %w", err)
	}
	if session.RevokedAt != nil || time.Now().After(session.ExpiresAt) {
		return model.LoginSession{}, model.ErrSessionRevoked
	}
	return session.toModel(), nil
}
