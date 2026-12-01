package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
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

type LoginSessionRepository interface {
	Create(ctx context.Context, userID, refreshTokenHash string, expiresAt time.Time) (string, error)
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
