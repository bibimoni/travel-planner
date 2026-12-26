package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// OutlineRepository owns the KHUNG CHUYẾN ĐI, one per chuyến đi.
type OutlineRepository interface {
	Get(ctx context.Context, tripID string) (model.TripOutline, error)
	// Save writes the khung as the next version of outline.Version; model.ErrOutlineChanged when that is not the stored
	// one any more. A chuyến đi that was chốt keeps the khung it has.
	Save(ctx context.Context, tripID string, outline model.TripOutline) (model.TripOutline, error)
}

type outlineRepository struct{ db *gorm.DB }

func NewOutlineRepository(db *gorm.DB) OutlineRepository { return &outlineRepository{db: db} }

func (r *outlineRepository) Get(ctx context.Context, tripID string) (model.TripOutline, error) {
	var row struct {
		Version   int                 `gorm:"column:version"`
		Status    model.OutlineStatus `gorm:"column:status"`
		Content   []byte              `gorm:"column:content"`
		UpdatedBy *string             `gorm:"column:updated_by"`
		UpdatedAt time.Time           `gorm:"column:updated_at"`
	}
	err := r.db.WithContext(ctx).Table("trip_outlines").Where("trip_id = ?", tripID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.TripOutline{}, model.ErrOutlineNotFound
	}
	if err != nil {
		return model.TripOutline{}, fmt.Errorf("read outline of trip %s: %w", tripID, err)
	}
	stored := model.TripOutline{Status: row.Status, UpdatedAt: row.UpdatedAt}
	if err := json.Unmarshal(row.Content, &stored.Outline); err != nil {
		return model.TripOutline{}, fmt.Errorf("decode outline of trip %s: %w", tripID, err)
	}
	stored.Version = row.Version
	if row.UpdatedBy != nil {
		stored.UpdatedBy = *row.UpdatedBy
	}
	return stored, nil
}

func (r *outlineRepository) Save(ctx context.Context, tripID string, outline model.TripOutline) (model.TripOutline, error) {
	based := outline.Version
	outline.Version++
	content, err := json.Marshal(outline.Outline)
	if err != nil {
		return model.TripOutline{}, fmt.Errorf("encode outline: %w", err)
	}
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		trip, err := lockTripByID(tx, tripID)
		if err != nil {
			return err
		}
		switch trip.Status {
		case model.TripPlanning:
		case model.TripEnded:
			return model.ErrTripEnded
		default:
			return model.ErrTripFinalized
		}
		// The trip's lock lets one writer in at a time; the version tells whether it saw the newest khung.
		var stored int
		if err := tx.Raw("SELECT version FROM trip_outlines WHERE trip_id = ?", tripID).Scan(&stored).Error; err != nil {
			return fmt.Errorf("read outline version of trip %s: %w", tripID, err)
		}
		if stored != based {
			return model.ErrOutlineChanged
		}
		if err := tx.Raw(`INSERT INTO trip_outlines (trip_id, version, status, content, updated_by)
			VALUES (?, ?, ?, CAST(? AS jsonb), ?)
			ON CONFLICT (trip_id) DO UPDATE SET version = excluded.version, status = excluded.status, content = excluded.content,
				updated_by = excluded.updated_by, updated_at = now() RETURNING updated_at`,
			tripID, outline.Version, outline.Status, string(content), outline.UpdatedBy).Scan(&outline.UpdatedAt).Error; err != nil {
			return fmt.Errorf("store outline of trip %s: %w", tripID, err)
		}
		return nil
	})
	if err != nil {
		return model.TripOutline{}, err
	}
	return outline, nil
}
