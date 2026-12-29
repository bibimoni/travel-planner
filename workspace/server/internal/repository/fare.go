package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// RidePrice is what somebody paid for one ride in a điểm đến at an hour of the day; nothing tells who or when.
type RidePrice struct {
	DestinationID string  `gorm:"column:destination_id"`
	Mode          string  `gorm:"column:mode"`
	KM            float64 `gorm:"column:km"`
	Hour          int     `gorm:"column:hour"`
	PriceVND      int64   `gorm:"column:price"`
}

func (RidePrice) TableName() string { return "ride_prices" }

// FareRepository owns the prices that members typed in.
type FareRepository interface {
	// Prices returns every stored price of one điểm đến.
	//
	// shortcut: all rows are read for each suggestion, take the median in SQL when a điểm đến has many thousands.
	Prices(ctx context.Context, destinationID string) ([]RidePrice, error)
	SavePrice(ctx context.Context, price RidePrice) error
}

type fareRepository struct {
	db *gorm.DB
}

func NewFareRepository(db *gorm.DB) FareRepository {
	return &fareRepository{db: db}
}

func (r *fareRepository) Prices(ctx context.Context, destinationID string) ([]RidePrice, error) {
	var prices []RidePrice
	if err := r.db.WithContext(ctx).Where("destination_id = ?", destinationID).Find(&prices).Error; err != nil {
		return nil, fmt.Errorf("read ride prices: %w", err)
	}
	return prices, nil
}

func (r *fareRepository) SavePrice(ctx context.Context, price RidePrice) error {
	if err := r.db.WithContext(ctx).Create(&price).Error; err != nil {
		return fmt.Errorf("store ride price: %w", err)
	}
	return nil
}
