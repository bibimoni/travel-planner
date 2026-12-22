package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type userRow struct {
	UserID                string           `gorm:"column:user_id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Email                 string           `gorm:"column:email"`
	PasswordHash          *string          `gorm:"column:password_hash"`
	Type                  string           `gorm:"column:type"`
	Locked                bool             `gorm:"column:is_locked"`
	EmailVerifiedAt       *time.Time       `gorm:"column:email_verified_at"`
	DisplayName           string           `gorm:"->;column:display_name"`
	Phone                 *string          `gorm:"column:phone"`
	AvatarURL             *string          `gorm:"->;column:avatar_url"`
	GoogleSub             *string          `gorm:"column:google_sub"`
	AdminRole             *model.AdminRole `gorm:"->;column:admin_role"`
	TermsVersion          string           `gorm:"->;column:terms_version"`
	CredentialVersion     int              `gorm:"column:credential_version"`
	ConfirmPlanParameters bool             `gorm:"->;column:confirm_plan_parameters"`
}

func (userRow) TableName() string { return "users" }

func (r userRow) toModel() model.User {
	user := model.User{
		ID: r.UserID, Email: r.Email, DisplayName: r.DisplayName, Locked: r.Locked,
		Phone: r.Phone, AvatarURL: r.AvatarURL, AcceptedTermsVersion: r.TermsVersion, EmailVerifiedAt: r.EmailVerifiedAt,
		CredentialVersion: r.CredentialVersion, ConfirmPlanParameters: r.ConfirmPlanParameters,
	}
	if r.PasswordHash != nil {
		user.PasswordHash = *r.PasswordHash
	}
	if r.GoogleSub != nil {
		user.GoogleSub = *r.GoogleSub
	}
	if r.AdminRole != nil {
		user.AdminRole = *r.AdminRole
	}
	return user
}

type referenceObjectRow struct {
	RefID string `gorm:"column:ref_id;type:uuid;primaryKey;default:gen_random_uuid()"`
}

func (referenceObjectRow) TableName() string { return "reference_objects" }

type travelerRow struct {
	UserID      string `gorm:"column:user_id;type:uuid;primaryKey"`
	RefID       string `gorm:"column:ref_id;type:uuid"`
	DisplayName string `gorm:"column:display_name"`
}

func (travelerRow) TableName() string { return "travelers" }

type termsAcceptanceRow struct {
	UserID       string    `gorm:"column:user_id;type:uuid;primaryKey"`
	TermsVersion string    `gorm:"column:terms_version;primaryKey"`
	AcceptedAt   time.Time `gorm:"column:accepted_at;default:now()"`
}

func (termsAcceptanceRow) TableName() string { return "terms_acceptances" }

type CreateTravelerParams struct {
	Email        string
	DisplayName  string
	PasswordHash string
	TermsVersion string
}

type UserRepository interface {
	CreateTraveler(ctx context.Context, params CreateTravelerParams) (model.User, error)
	AttachPassword(ctx context.Context, userID, passwordHash, termsVersion string) (model.User, error)
	SetPassword(ctx context.Context, userID, passwordHash string, expectedCredentialVersion int, keepSessionID string) error
	ByEmail(ctx context.Context, email string) (model.User, error)
	ByID(ctx context.Context, userID string) (model.User, error)
	Search(ctx context.Context, callerID, query string) ([]model.User, error)
	UpdateProfile(ctx context.Context, userID string, displayName, phone *string) (model.User, error)
	SetConfirmPlanParameters(ctx context.Context, userID string, enabled bool) error
	TrackingSettings(ctx context.Context, userID string) (model.TrackingSettings, error)
	SaveTrackingSettings(ctx context.Context, userID string, settings model.TrackingSettings) error
	SetAvatarURL(ctx context.Context, userID string, expectedAvatarURL, avatarURL *string) error
	CurrentTermsVersion(ctx context.Context) (string, error)
	CurrentTerms(ctx context.Context) (model.Terms, error)
	AcceptTerms(ctx context.Context, userID, termsVersion string) (model.User, error)
}

type userRepository struct {
	db                *gorm.DB
	searchResultLimit int
}

func NewUserRepository(db *gorm.DB, searchResultLimit int) UserRepository {
	return &userRepository{db: db, searchResultLimit: searchResultLimit}
}

func (r *userRepository) CreateTraveler(ctx context.Context, params CreateTravelerParams) (model.User, error) {
	var userID string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		user := userRow{Email: params.Email, PasswordHash: &params.PasswordHash,
			Type: "traveler", EmailVerifiedAt: &now}
		if err := tx.Create(&user).Error; err != nil {
			return fmt.Errorf("insert user: %w", mapErr(err))
		}
		reference := referenceObjectRow{}
		if err := tx.Create(&reference).Error; err != nil {
			return fmt.Errorf("insert traveler reference: %w", err)
		}
		traveler := travelerRow{UserID: user.UserID, RefID: reference.RefID, DisplayName: params.DisplayName}
		if err := tx.Create(&traveler).Error; err != nil {
			return fmt.Errorf("insert traveler: %w", err)
		}
		acceptance := termsAcceptanceRow{UserID: user.UserID, TermsVersion: params.TermsVersion}
		if err := tx.Create(&acceptance).Error; err != nil {
			return fmt.Errorf("record terms acceptance: %w", err)
		}
		userID = user.UserID
		return nil
	})
	if err != nil {
		return model.User{}, err
	}
	return r.ByID(ctx, userID)
}

func (r *userRepository) AttachPassword(ctx context.Context, userID, passwordHash, termsVersion string) (model.User, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Table("users").Where("user_id = ?", userID).
			Updates(map[string]any{"password_hash": passwordHash, "email_verified_at": time.Now()})
		if result.Error != nil {
			return fmt.Errorf("attach password: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return model.ErrNotFound
		}
		acceptance := termsAcceptanceRow{UserID: userID, TermsVersion: termsVersion}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "terms_version"}},
			DoUpdates: clause.AssignmentColumns([]string{"accepted_at"}),
		}).Create(&acceptance).Error; err != nil {
			return fmt.Errorf("record terms acceptance: %w", err)
		}
		return nil
	})
	if err != nil {
		return model.User{}, err
	}
	return r.ByID(ctx, userID)
}

func (r *userRepository) SetPassword(ctx context.Context, userID, passwordHash string, expectedCredentialVersion int, keepSessionID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user userRow
		if err := tx.Select("user_id", "credential_version").Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&user, "user_id = ?", userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.ErrNotFound
			}
			return fmt.Errorf("lock user credentials: %w", err)
		}
		if user.CredentialVersion != expectedCredentialVersion {
			return model.ErrInvalidCredentials
		}
		sessionUpdate := tx.Table("login_sessions").Where("user_id = ? AND revoked_at IS NULL", userID)
		if keepSessionID != "" {
			sessionUpdate = sessionUpdate.Where("session_id <> ?", keepSessionID)
		}
		// Revoke first inside the transaction; a failed password write rolls both changes back.
		if err := sessionUpdate.Update("revoked_at", time.Now()).Error; err != nil {
			return fmt.Errorf("revoke sessions before password write: %w", err)
		}
		result := tx.Table("users").Where("user_id = ?", userID).Updates(map[string]any{
			"password_hash": passwordHash, "credential_version": expectedCredentialVersion + 1,
		})
		if result.Error != nil {
			return fmt.Errorf("set password: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return model.ErrNotFound
		}
		return nil
	})
}

func (r *userRepository) ByEmail(ctx context.Context, email string) (model.User, error) {
	return r.findUser(ctx, "lower(users.email) = lower(?)", email)
}

func (r *userRepository) ByID(ctx context.Context, userID string) (model.User, error) {
	return r.findUser(ctx, "users.user_id = ?", userID)
}

func (r *userRepository) Search(ctx context.Context, callerID, query string) ([]model.User, error) {
	var rows []userRow
	err := r.db.WithContext(ctx).Table("users").
		Select(`users.user_id, travelers.display_name, travelers.avatar_url`).
		Joins("JOIN travelers ON travelers.user_id = users.user_id").
		Where("users.user_id <> ? AND users.type = 'traveler'", callerID).
		Where("lower(users.email) = lower(?)", query).
		Order("travelers.display_name").Order("users.user_id").Limit(r.searchResultLimit).Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}
	users := make([]model.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, row.toModel())
	}
	return users, nil
}

func (r *userRepository) UpdateProfile(ctx context.Context, userID string, displayName, phone *string) (model.User, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{}
		if phone != nil {
			updates["phone"] = nullable(*phone)
		}
		if len(updates) > 0 {
			result := tx.Table("users").Where("user_id = ?", userID).Updates(updates)
			if result.Error != nil {
				return fmt.Errorf("update profile: %w", mapErr(result.Error))
			}
			if result.RowsAffected != 1 {
				return model.ErrNotFound
			}
		}
		if displayName != nil {
			result := tx.Table("travelers").Where("user_id = ?", userID).Update("display_name", *displayName)
			if result.Error != nil {
				return fmt.Errorf("update display name: %w", result.Error)
			}
			if result.RowsAffected != 1 {
				return model.ErrNotFound
			}
		}
		return nil
	})
	if err != nil {
		return model.User{}, err
	}
	return r.ByID(ctx, userID)
}

func (r *userRepository) SetConfirmPlanParameters(ctx context.Context, userID string, enabled bool) error {
	result := r.db.WithContext(ctx).Table("travelers").Where("user_id = ?", userID).
		Update("confirm_plan_parameters", enabled)
	if result.Error != nil {
		return fmt.Errorf("save plan confirmation setting: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return model.ErrNotFound
	}
	return nil
}

func (r *userRepository) TrackingSettings(ctx context.Context, userID string) (model.TrackingSettings, error) {
	settings := model.TrackingSettings{}
	result := r.db.WithContext(ctx).Raw(`SELECT gps_enabled AS gps, show_hints AS hints,
			coalesce(radius_m, ?) AS radius_m, coalesce(remind_before_min, ?) AS remind_minutes
		FROM travelers WHERE user_id = ?`,
		model.DefaultTrackingRadiusM, model.DefaultTrackingRemindMinutes, userID).Scan(&settings)
	if result.Error != nil {
		return model.TrackingSettings{}, fmt.Errorf("read tracking settings: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return model.TrackingSettings{}, model.ErrNotFound
	}
	return settings, nil
}

func (r *userRepository) SaveTrackingSettings(ctx context.Context, userID string, settings model.TrackingSettings) error {
	result := r.db.WithContext(ctx).Table("travelers").Where("user_id = ?", userID).Updates(map[string]any{
		"gps_enabled": settings.GPS, "show_hints": settings.Hints,
		"radius_m": settings.RadiusM, "remind_before_min": settings.RemindMinutes,
	})
	if result.Error != nil {
		return fmt.Errorf("save tracking settings: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return model.ErrNotFound
	}
	return nil
}

var ErrAvatarUpdateRejected = errors.New("avatar update rejected before commit")

func (r *userRepository) SetAvatarURL(ctx context.Context, userID string, expectedAvatarURL, avatarURL *string) error {
	result := r.db.WithContext(ctx).Table("travelers").
		Where("user_id = ? AND avatar_url IS NOT DISTINCT FROM ?", userID, expectedAvatarURL).
		Update("avatar_url", avatarURL)
	if result.Error != nil {
		var postgresError *pgconn.PgError
		if errors.As(result.Error, &postgresError) {
			return fmt.Errorf("%w: set avatar URL: %w", ErrAvatarUpdateRejected, result.Error)
		}
		return fmt.Errorf("set avatar URL: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return model.ErrConflict
	}
	return nil
}

func (r *userRepository) findUser(ctx context.Context, condition string, args ...any) (model.User, error) {
	var row userRow
	err := r.db.WithContext(ctx).Table("users").
		Select(`users.*, admins.role AS admin_role, travelers.display_name AS display_name, travelers.avatar_url AS avatar_url,
			travelers.confirm_plan_parameters AS confirm_plan_parameters, (
			SELECT terms_version FROM terms_acceptances
			WHERE user_id = users.user_id ORDER BY accepted_at DESC LIMIT 1
		) AS terms_version`).
		Joins("LEFT JOIN admins ON admins.user_id = users.user_id").
		Joins("LEFT JOIN travelers ON travelers.user_id = users.user_id").
		Where(condition, args...).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, model.ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("find user: %w", err)
	}
	return row.toModel(), nil
}

func (r *userRepository) AcceptTerms(ctx context.Context, userID, termsVersion string) (model.User, error) {
	acceptance := termsAcceptanceRow{UserID: userID, TermsVersion: termsVersion}
	if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "terms_version"}},
		DoUpdates: clause.AssignmentColumns([]string{"accepted_at"}),
	}).Create(&acceptance).Error; err != nil {
		return model.User{}, fmt.Errorf("accept terms: %w", err)
	}
	return r.ByID(ctx, userID)
}

func (r *userRepository) CurrentTermsVersion(ctx context.Context) (string, error) {
	var version string
	// Versions must be ISO dates, so lexicographic descending order selects the current version.
	err := r.db.WithContext(ctx).Table("terms").Select("version").Order("version DESC").Limit(1).Scan(&version).Error
	if err != nil {
		return "", fmt.Errorf("get current terms version: %w", err)
	}
	if version == "" {
		return "", fmt.Errorf("get current terms version: no terms configured")
	}
	return version, nil
}

func (r *userRepository) CurrentTerms(ctx context.Context) (model.Terms, error) {
	var terms model.Terms
	// Same ordering as CurrentTermsVersion, so the text shown is the version registration accepts.
	err := r.db.WithContext(ctx).Table("terms").Select("version, content").Order("version DESC").Limit(1).Scan(&terms).Error
	if err != nil {
		return model.Terms{}, fmt.Errorf("get current terms: %w", err)
	}
	if terms.Version == "" {
		return model.Terms{}, fmt.Errorf("get current terms: no terms configured")
	}
	return terms, nil
}
