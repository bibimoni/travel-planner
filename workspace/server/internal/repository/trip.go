// Package repository is the persistence layer (GORM on PostgreSQL).
//
// Layer rule: imports model only. Each repository is an exported interface plus an
// unexported GORM implementation. GORM structs (models.go) never leave this package.
// The schema is owned by migrations/*.sql; AutoMigrate is never called.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type CreateTripParams struct {
	Name           string
	Description    string
	ConversationID string // Matrix room_id
	CreatorID      string // becomes the nhóm's Trưởng nhóm
}

// TripRepository reads and writes the chuyến đi and its planned dates.
type TripRepository interface {
	// SetDates records the days a trip was planned for; a suggestion needs them to give
	// the solver's absolute minutes a real date.
	SetDates(ctx context.Context, tripID string, start, end time.Time) error
	// Create stores the group, its conversation, the trip and the creator's leader stint in one transaction.
	Create(ctx context.Context, p CreateTripParams) (model.Trip, error)
	// GetByID returns model.ErrNotFound when no trip has this id.
	GetByID(ctx context.Context, id string) (model.Trip, error)
}

type tripRepository struct {
	db *gorm.DB
}

func NewTripRepository(db *gorm.DB) TripRepository {
	return &tripRepository{db: db}
}

func (r *tripRepository) Create(ctx context.Context, p CreateTripParams) (model.Trip, error) {
	var tripID string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		group := groupRow{}
		if err := tx.Create(&group).Error; err != nil {
			return fmt.Errorf("insert group: %w", err)
		}
		conv := conversationRow{ConversationID: p.ConversationID, GroupID: group.GroupID}
		if err := tx.Create(&conv).Error; err != nil {
			return fmt.Errorf("insert conversation: %w", mapErr(err))
		}
		trip := tripRow{GroupID: group.GroupID, Name: p.Name, Description: nullable(p.Description)}
		if err := tx.Omit("Conversation").Create(&trip).Error; err != nil {
			return fmt.Errorf("insert trip: %w", err)
		}
		if err := addLeaderStint(tx, group.GroupID, p.CreatorID); err != nil {
			return err
		}
		tripID = trip.TripID
		return nil
	})
	if err != nil {
		return model.Trip{}, err
	}
	return r.GetByID(ctx, tripID)
}

func (r *tripRepository) SetDates(ctx context.Context, tripID string, start, end time.Time) error {
	result := r.db.WithContext(ctx).Table("trips").Where("trip_id = ?", tripID).
		Updates(map[string]any{"start_date": start, "end_date": end})
	if result.Error != nil {
		return fmt.Errorf("set trip dates: %w", result.Error)
	}
	return nil
}

func (r *tripRepository) GetByID(ctx context.Context, id string) (model.Trip, error) {
	var row tripRow
	err := r.db.WithContext(ctx).Preload("Conversation").First(&row, "trip_id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Trip{}, fmt.Errorf("trip %s: %w", id, model.ErrTripNotFound)
	}
	if err != nil {
		return model.Trip{}, fmt.Errorf("get trip %s: %w", id, err)
	}
	return row.toModel(), nil
}

// mapErr turns GORM's translated errors into domain errors.
func mapErr(err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return fmt.Errorf("%w: %v", model.ErrConflict, err)
	}
	return err
}
