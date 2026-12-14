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

type preferenceProfileRow struct {
	UserID         string     `gorm:"column:user_id;type:uuid;primaryKey"`
	PreferenceText *string    `gorm:"column:preference_text"`
	TravelPace     *string    `gorm:"column:travel_pace"`
	RespondedAt    *time.Time `gorm:"column:responded_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;default:now()"`
}

func (preferenceProfileRow) TableName() string { return "preference_profiles" }

// PreferenceProfileRepository persists the account-wide sở thích aggregate.
type PreferenceProfileRepository interface {
	Get(ctx context.Context, userID string) (model.PreferenceProfile, error)
	// Save replaces the aggregate atomically and reports whether its free text changed.
	Save(ctx context.Context, profile model.PreferenceProfile) (model.PreferenceProfile, bool, error)
}

type preferenceProfileRepository struct{ db *gorm.DB }

func NewPreferenceProfileRepository(db *gorm.DB) PreferenceProfileRepository {
	return &preferenceProfileRepository{db: db}
}

func (r *preferenceProfileRepository) Get(ctx context.Context, userID string) (model.PreferenceProfile, error) {
	var row preferenceProfileRow
	err := r.db.WithContext(ctx).First(&row, "user_id = ?", userID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.PreferenceProfile{}, fmt.Errorf("read preference profile: %w", err)
	}
	profile := model.PreferenceProfile{UserID: userID, PlaceTypes: []string{}, Activities: []string{}, Avoid: []string{}}
	if err == nil {
		if row.PreferenceText != nil {
			profile.FreeText = *row.PreferenceText
		}
		if row.TravelPace != nil {
			profile.TravelPace = *row.TravelPace
		}
		profile.RespondedAt = row.RespondedAt
	}
	if profile.PlaceTypes, err = profileWords(ctx, r.db, "preference_place_types", "place_type", userID); err != nil {
		return model.PreferenceProfile{}, err
	}
	if profile.Activities, err = profileWords(ctx, r.db, "preference_activities", "activity", userID); err != nil {
		return model.PreferenceProfile{}, err
	}
	profile.Avoid, err = profileWords(ctx, r.db, "preference_avoid_items", "avoid_item", userID)
	return profile, err
}

func (r *preferenceProfileRepository) Save(ctx context.Context, profile model.PreferenceProfile) (model.PreferenceProfile, bool, error) {
	oldText := ""
	now := time.Now()
	row := preferenceProfileRow{UserID: profile.UserID, PreferenceText: nullable(profile.FreeText),
		TravelPace: nullable(profile.TravelPace), RespondedAt: &now, UpdatedAt: now}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var old preferenceProfileRow
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&old, "user_id = ?", profile.UserID).Error
		if err == nil && old.PreferenceText != nil {
			oldText = *old.PreferenceText
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("lock preference profile: %w", err)
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"preference_text", "travel_pace", "responded_at", "updated_at"}),
		}).Create(&row).Error; err != nil {
			return fmt.Errorf("save preference profile: %w", err)
		}
		for _, replacement := range []struct {
			table, column string
			words         []string
		}{
			{table: "preference_place_types", column: "place_type", words: profile.PlaceTypes},
			{table: "preference_activities", column: "activity", words: profile.Activities},
			{table: "preference_avoid_items", column: "avoid_item", words: profile.Avoid},
		} {
			if err := replaceProfileWords(ctx, tx, replacement.table, replacement.column, profile.UserID, replacement.words); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return model.PreferenceProfile{}, false, err
	}
	saved, err := r.Get(ctx, profile.UserID)
	return saved, oldText != profile.FreeText, err
}

func profileWords(ctx context.Context, db *gorm.DB, table, column, userID string) ([]string, error) {
	words := []string{}
	if err := db.WithContext(ctx).Table(table).Select(column).Where("user_id = ?", userID).
		Order(column).Scan(&words).Error; err != nil {
		return nil, fmt.Errorf("read %s: %w", table, err)
	}
	return words, nil
}

// Only the three fixed preference tables above reach this helper; their names are never input.
func replaceProfileWords(ctx context.Context, tx *gorm.DB, table, column, userID string, words []string) error {
	if err := tx.WithContext(ctx).Table(table).Where("user_id = ?", userID).Delete(nil).Error; err != nil {
		return fmt.Errorf("clear %s: %w", table, err)
	}
	for _, word := range words {
		query := fmt.Sprintf("INSERT INTO %s (user_id, %s) VALUES (?, ?)", table, column)
		if err := tx.WithContext(ctx).Exec(query, userID, word).Error; err != nil {
			return fmt.Errorf("save %s: %w", table, err)
		}
	}
	return nil
}
