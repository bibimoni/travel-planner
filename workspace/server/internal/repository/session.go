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
	DeviceInfo       *string    `gorm:"column:device_info"`
	CreatedAt        time.Time  `gorm:"column:created_at;default:now()"`
	ExpiresAt        time.Time  `gorm:"column:expires_at"`
	RevokedAt        *time.Time `gorm:"column:revoked_at"`
}

func (loginSessionRow) TableName() string { return "login_sessions" }

func (r loginSessionRow) toModel() model.LoginSession {
	session := model.LoginSession{ID: r.SessionID, UserID: r.UserID, CreatedAt: r.CreatedAt,
		ExpiresAt: r.ExpiresAt, RevokedAt: r.RevokedAt}
	if r.DeviceInfo != nil {
		session.DeviceInfo = *r.DeviceInfo
	}
	return session
}

type usedRefreshTokenRow struct {
	RefreshTokenHash string    `gorm:"column:refresh_token_hash;primaryKey"`
	SessionID        string    `gorm:"column:session_id;type:uuid"`
	RotatedAt        time.Time `gorm:"column:rotated_at;default:now()"`
}

func (usedRefreshTokenRow) TableName() string { return "used_refresh_tokens" }

type LoginSessionRepository interface {
	Create(ctx context.Context, userID, refreshTokenHash, deviceInfo string, expiresAt time.Time, expectedCredentialVersion int) (string, error)
	Rotate(ctx context.Context, presentedHash, nextHash string, graceWindow time.Duration) (model.LoginSession, bool, error)
	RevokeByHash(ctx context.Context, refreshTokenHash string) error
	ActiveByID(ctx context.Context, sessionID string) (model.LoginSession, error)
	ActiveByUserID(ctx context.Context, userID string) ([]model.LoginSession, error)
	RevokeByID(ctx context.Context, userID, sessionID string) error
	RevokeAll(ctx context.Context, userID string) error
	RevokeOthers(ctx context.Context, userID, currentSessionID string) error
	CleanupHistory(ctx context.Context, retention time.Duration) error
}

type loginSessionRepository struct{ db *gorm.DB }

func NewLoginSessionRepository(db *gorm.DB) LoginSessionRepository {
	return &loginSessionRepository{db: db}
}

func (r *loginSessionRepository) Create(ctx context.Context, userID, refreshTokenHash, deviceInfo string, expiresAt time.Time, expectedCredentialVersion int) (string, error) {
	session := loginSessionRow{UserID: userID, RefreshTokenHash: refreshTokenHash, DeviceInfo: nullable(deviceInfo), ExpiresAt: expiresAt}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var credentials struct {
			CredentialVersion int `gorm:"column:credential_version"`
		}
		if err := tx.Table("users").Select("credential_version").Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&credentials, "user_id = ?", userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.ErrInvalidCredentials
			}
			return fmt.Errorf("lock user credentials: %w", err)
		}
		if credentials.CredentialVersion != expectedCredentialVersion {
			return model.ErrInvalidCredentials
		}
		if err := tx.Create(&session).Error; err != nil {
			return fmt.Errorf("create login session: %w", err)
		}
		return nil
	})
	return session.SessionID, err
}

func (r *loginSessionRepository) Rotate(ctx context.Context, presentedHash, nextHash string, graceWindow time.Duration) (model.LoginSession, bool, error) {
	var session loginSessionRow
	reused := false
	graceReplay := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("refresh_token_hash = ?", presentedHash).First(&session).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			var used usedRefreshTokenRow
			usedErr := tx.Where("refresh_token_hash = ?", presentedHash).First(&used).Error
			if errors.Is(usedErr, gorm.ErrRecordNotFound) {
				return model.ErrNotFound
			}
			if usedErr != nil {
				return fmt.Errorf("find rotated token: %w", usedErr)
			}
			if graceWindow <= 0 || time.Since(used.RotatedAt) > graceWindow {
				if err := tx.Table("login_sessions").Where("session_id = ? AND revoked_at IS NULL", used.SessionID).
					Update("revoked_at", time.Now()).Error; err != nil {
					return fmt.Errorf("revoke reused session: %w", err)
				}
				reused = true
				return nil
			}
			// A parallel request may have won the first rotation; lock the session before renewing access.
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&session, "session_id = ?", used.SessionID).Error; err != nil {
				return fmt.Errorf("lock concurrently rotated session: %w", err)
			}
			graceReplay = true
			err = nil
		}
		if err != nil {
			return fmt.Errorf("lock login session: %w", err)
		}
		if session.RevokedAt != nil || time.Now().After(session.ExpiresAt) {
			return model.ErrSessionRevoked
		}
		if graceReplay {
			return nil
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
		return model.LoginSession{}, false, err
	}
	if reused {
		return model.LoginSession{}, false, model.ErrSessionRevoked
	}
	return session.toModel(), !graceReplay, nil
}

func (r *loginSessionRepository) RevokeByHash(ctx context.Context, refreshTokenHash string) error {
	err := r.db.WithContext(ctx).Exec(`UPDATE login_sessions SET revoked_at = ?
		WHERE revoked_at IS NULL AND session_id IN (
			SELECT session_id FROM login_sessions WHERE refresh_token_hash = ?
			UNION
			SELECT session_id FROM used_refresh_tokens WHERE refresh_token_hash = ?
		)`, time.Now(), refreshTokenHash, refreshTokenHash).Error
	if err != nil {
		return fmt.Errorf("revoke login session: %w", err)
	}
	return nil
}

func (r *loginSessionRepository) ActiveByUserID(ctx context.Context, userID string) ([]model.LoginSession, error) {
	var rows []loginSessionRow
	err := r.db.WithContext(ctx).Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, time.Now()).
		Order("created_at DESC").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list login sessions: %w", err)
	}
	sessions := make([]model.LoginSession, len(rows))
	for i, row := range rows {
		sessions[i] = row.toModel()
	}
	return sessions, nil
}

func (r *loginSessionRepository) RevokeByID(ctx context.Context, userID, sessionID string) error {
	result := r.db.WithContext(ctx).Table("login_sessions").
		Where("user_id = ? AND session_id = ? AND revoked_at IS NULL", userID, sessionID).
		Update("revoked_at", time.Now())
	if result.Error != nil {
		return fmt.Errorf("revoke login session: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return model.ErrNotFound
	}
	return nil
}

func (r *loginSessionRepository) RevokeAll(ctx context.Context, userID string) error {
	err := r.db.WithContext(ctx).Table("login_sessions").Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", time.Now()).Error
	if err != nil {
		return fmt.Errorf("revoke all login sessions: %w", err)
	}
	return nil
}

func (r *loginSessionRepository) RevokeOthers(ctx context.Context, userID, currentSessionID string) error {
	err := r.db.WithContext(ctx).Table("login_sessions").
		Where("user_id = ? AND session_id <> ? AND revoked_at IS NULL", userID, currentSessionID).
		Update("revoked_at", time.Now()).Error
	if err != nil {
		return fmt.Errorf("revoke other login sessions: %w", err)
	}
	return nil
}

func (r *loginSessionRepository) CleanupHistory(ctx context.Context, retention time.Duration) error {
	cutoff := time.Now().Add(-retention)
	// The foreign key removes used-token replay rows only with their expired or retained-revoked session.
	if err := r.db.WithContext(ctx).Exec("DELETE FROM login_sessions WHERE expires_at < ? OR revoked_at < ?", cutoff, cutoff).Error; err != nil {
		return fmt.Errorf("delete closed login session history: %w", err)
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
