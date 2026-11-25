package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bibimoni/travel-planner/server/domain"
)

// TripRepository implements trip.Repository.
type TripRepository struct {
	pool *pgxpool.Pool
}

func NewTripRepository(pool *pgxpool.Pool) *TripRepository {
	return &TripRepository{pool: pool}
}

const tripColumns = `trip_id, group_id, name, coalesce(description, ''), status, created_at`

func scanTrip(row pgx.Row) (domain.Trip, error) {
	var t domain.Trip
	err := row.Scan(&t.ID, &t.GroupID, &t.Name, &t.Description, &t.Status, &t.CreatedAt)
	return t, err
}

// Create inserts the group and the trip in one transaction: a nhóm never exists without its chuyến đi.
func (r *TripRepository) Create(ctx context.Context, name, description string) (domain.Trip, error) {
	var t domain.Trip
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var groupID string
		if err := tx.QueryRow(ctx, `INSERT INTO groups DEFAULT VALUES RETURNING group_id`).Scan(&groupID); err != nil {
			return fmt.Errorf("insert group: %w", err)
		}
		var err error
		t, err = scanTrip(tx.QueryRow(ctx,
			`INSERT INTO trips (group_id, name, description) VALUES ($1, $2, nullif($3, ''))
			 RETURNING `+tripColumns, groupID, name, description))
		if err != nil {
			return fmt.Errorf("insert trip: %w", err)
		}
		return nil
	})
	return t, err
}

func (r *TripRepository) GetByID(ctx context.Context, id string) (domain.Trip, error) {
	t, err := scanTrip(r.pool.QueryRow(ctx, `SELECT `+tripColumns+` FROM trips WHERE trip_id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Trip{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Trip{}, fmt.Errorf("get trip %s: %w", id, err)
	}
	return t, nil
}
