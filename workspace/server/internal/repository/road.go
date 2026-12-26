package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// roadPairBatch keeps one insert under PostgreSQL's limit of 65535 parameters.
const roadPairBatch = 5000

// RoadPair is one stored road between two places; Minutes and KM are nil when the router found none.
type RoadPair struct {
	FromPlaceID string    `gorm:"column:from_place_id"`
	ToPlaceID   string    `gorm:"column:to_place_id"`
	Mode        string    `gorm:"column:mode"`
	Minutes     *float64  `gorm:"column:minutes"`
	KM          *float64  `gorm:"column:km"`
	MapVersion  string    `gorm:"column:map_version"`
	ComputedAt  time.Time `gorm:"column:computed_at"`
}

func (RoadPair) TableName() string { return "road_pairs" }

// RoadRepository stores the road times and distances computed ahead.
type RoadRepository interface {
	// Around returns the pairs of these modes inside the điểm đến of the given places.
	Around(ctx context.Context, placeIDs, modes []string) ([]RoadPair, error)
	// List returns every computed pair of one mode inside one điểm đến.
	List(ctx context.Context, destinationID, mode string) ([]RoadPair, error)
	// Save writes the pairs in one transaction; a pair computed later than the given one stays.
	Save(ctx context.Context, pairs []RoadPair) error
}

type roadRepository struct {
	db *gorm.DB
}

func NewRoadRepository(db *gorm.DB) RoadRepository {
	return &roadRepository{db: db}
}

func (r *roadRepository) Around(ctx context.Context, placeIDs, modes []string) ([]RoadPair, error) {
	var pairs []RoadPair
	err := r.db.WithContext(ctx).Where(`mode IN ? AND from_place_id IN (SELECT place_id FROM places
		WHERE destination_id IN (SELECT destination_id FROM places WHERE place_id IN ?))`, modes, placeIDs).Find(&pairs).Error
	if err != nil {
		return nil, fmt.Errorf("read road pairs: %w", err)
	}
	return pairs, nil
}

func (r *roadRepository) List(ctx context.Context, destinationID, mode string) ([]RoadPair, error) {
	var pairs []RoadPair
	err := r.db.WithContext(ctx).Where(`mode = ? AND from_place_id IN (SELECT place_id FROM places WHERE destination_id = ?)`,
		mode, destinationID).Find(&pairs).Error
	if err != nil {
		return nil, fmt.Errorf("list road pairs: %w", err)
	}
	return pairs, nil
}

func (r *roadRepository) Save(ctx context.Context, pairs []RoadPair) error {
	if len(pairs) == 0 {
		return nil
	}
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "from_place_id"}, {Name: "to_place_id"}, {Name: "mode"}},
		DoUpdates: clause.AssignmentColumns([]string{"minutes", "km", "map_version", "computed_at"}),
		Where:     clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: "road_pairs.computed_at < excluded.computed_at"}}},
	}).CreateInBatches(pairs, roadPairBatch).Error
	if err != nil {
		return fmt.Errorf("save road pairs: %w", err)
	}
	return nil
}
