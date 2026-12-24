package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// WarningRepository owns the CẢNH BÁO HÀNH TRÌNH and the last look at each running chuyến đi.
type WarningRepository interface {
	// Untold leaves out what the nhóm already heard, and everything when none of the rest is urgent and this day, a
	// YYYY-MM-DD, already had maxMinor cảnh báo that were not.
	Untold(ctx context.Context, tripID, day string, problems []model.WarningProblem, maxMinor int) ([]model.WarningProblem, error)
	// Create stores what is still untold, while the lịch trình it was made from is in force; false when nothing is left.
	Create(ctx context.Context, warning model.Warning, day string, maxMinor int) (bool, error)
	// List returns the cảnh báo of a chuyến đi, newest first.
	List(ctx context.Context, tripID string) ([]model.Warning, error)
	// Unsent returns the cảnh báo of the running chuyến đi that still have to be told, oldest first.
	Unsent(ctx context.Context) ([]model.Warning, error)
	// Lease gives one caller the time to send a cảnh báo, and reads anew what of it is already sent; false when another has
	// it or all is sent.
	Lease(ctx context.Context, warning *model.Warning, lease time.Duration) (bool, error)
	MarkNotified(ctx context.Context, id string) error
	MarkPosted(ctx context.Context, id string) error
	// SaveWatch stores the last look; an empty field and a nil CheckedAt keep what is there.
	SaveWatch(ctx context.Context, tripID string, watch model.TripWatch) error
	// Watch returns the last look, the zero value before the first one.
	Watch(ctx context.Context, tripID string) (model.TripWatch, error)
}

type warningRepository struct{ db *gorm.DB }

func NewWarningRepository(db *gorm.DB) WarningRepository { return &warningRepository{db: db} }

type warningRow struct {
	ID         string     `gorm:"column:warning_id"`
	TripID     string     `gorm:"column:trip_id"`
	PlanID     string     `gorm:"column:plan_id"`
	Problems   []byte     `gorm:"column:problems"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
	NotifiedAt *time.Time `gorm:"column:notified_at"`
	PostedAt   *time.Time `gorm:"column:posted_at"`
}

func (r *warningRepository) Untold(ctx context.Context, tripID, day string, problems []model.WarningProblem, maxMinor int) ([]model.WarningProblem, error) {
	var told []string
	err := r.db.WithContext(ctx).Raw(`SELECT problem ->> 'key' FROM trip_warnings, jsonb_array_elements(problems) AS problem
		WHERE trip_id = ?`, tripID).Scan(&told).Error
	if err != nil {
		return nil, fmt.Errorf("read told problems of trip %s: %w", tripID, err)
	}
	untold := slices.DeleteFunc(slices.Clone(problems), func(problem model.WarningProblem) bool { return slices.Contains(told, problem.Key) })
	if len(untold) == 0 || model.UrgentProblems(untold) {
		return untold, nil
	}
	var minor int64
	err = r.db.WithContext(ctx).Table("trip_warnings").Where("trip_id = ? AND on_date = ? AND NOT urgent", tripID, day).Count(&minor).Error
	if err != nil {
		return nil, fmt.Errorf("count warnings of trip %s: %w", tripID, err)
	}
	if minor >= int64(maxMinor) {
		return nil, nil
	}
	return untold, nil
}

func (r *warningRepository) Create(ctx context.Context, warning model.Warning, day string, maxMinor int) (created bool, err error) {
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The nhóm's lock lets one replica in at a time, so the second one finds the problem told.
		trip, err := lockTripByID(tx, warning.TripID)
		if err != nil {
			return err
		}
		if trip.Status != model.TripInProgress || trip.ScheduleID == nil || *trip.ScheduleID != warning.PlanID {
			return nil
		}
		untold, err := (&warningRepository{db: tx}).Untold(ctx, warning.TripID, day, warning.Problems, maxMinor)
		if err != nil || len(untold) == 0 {
			return err
		}
		problems, err := json.Marshal(untold)
		if err != nil {
			return fmt.Errorf("encode warning: %w", err)
		}
		err = tx.Exec(`INSERT INTO trip_warnings (trip_id, plan_id, on_date, urgent, problems, created_at)
			VALUES (?, ?, ?, ?, CAST(? AS jsonb), ?)`, warning.TripID, warning.PlanID, day, model.UrgentProblems(untold), string(problems), warning.CreatedAt).Error
		if err != nil {
			return fmt.Errorf("store warning of trip %s: %w", warning.TripID, err)
		}
		created = true
		return nil
	})
	return created && err == nil, err
}

func (r *warningRepository) List(ctx context.Context, tripID string) ([]model.Warning, error) {
	return r.find(r.db.WithContext(ctx).Where("trip_id = ?", tripID).Order("created_at DESC"))
}

func (r *warningRepository) Unsent(ctx context.Context) ([]model.Warning, error) {
	return r.find(r.db.WithContext(ctx).
		Where("(notified_at IS NULL OR posted_at IS NULL) AND trip_id IN (SELECT trip_id FROM trips WHERE status = ?)", model.TripInProgress).
		Order("created_at"))
}

func (r *warningRepository) find(query *gorm.DB) ([]model.Warning, error) {
	var rows []warningRow
	if err := query.Table("trip_warnings").Order("warning_id").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("read warnings: %w", err)
	}
	warnings := make([]model.Warning, 0, len(rows))
	for _, row := range rows {
		warning := model.Warning{ID: row.ID, TripID: row.TripID, PlanID: row.PlanID, CreatedAt: row.CreatedAt,
			NotifiedAt: row.NotifiedAt, PostedAt: row.PostedAt}
		if err := json.Unmarshal(row.Problems, &warning.Problems); err != nil {
			return nil, fmt.Errorf("decode warning %s: %w", row.ID, err)
		}
		warnings = append(warnings, warning)
	}
	return warnings, nil
}

func (r *warningRepository) Lease(ctx context.Context, warning *model.Warning, lease time.Duration) (bool, error) {
	var sent warningRow
	result := r.db.WithContext(ctx).Raw(`UPDATE trip_warnings SET sending_until = now() + make_interval(secs => ?)
		WHERE warning_id = ? AND (notified_at IS NULL OR posted_at IS NULL) AND (sending_until IS NULL OR sending_until < now())
		RETURNING notified_at, posted_at`, lease.Seconds(), warning.ID).Scan(&sent)
	if result.Error != nil {
		return false, fmt.Errorf("lease warning %s: %w", warning.ID, result.Error)
	}
	if result.RowsAffected == 1 {
		warning.NotifiedAt, warning.PostedAt = sent.NotifiedAt, sent.PostedAt
		return true, nil
	}
	return false, nil
}

func (r *warningRepository) MarkNotified(ctx context.Context, id string) error {
	return r.mark(ctx, id, "notified_at")
}

func (r *warningRepository) MarkPosted(ctx context.Context, id string) error {
	return r.mark(ctx, id, "posted_at")
}

func (r *warningRepository) mark(ctx context.Context, id, column string) error {
	err := r.db.WithContext(ctx).Table("trip_warnings").Where("warning_id = ?", id).Update(column, gorm.Expr("now()")).Error
	if err != nil {
		return fmt.Errorf("mark warning %s %s: %w", id, column, err)
	}
	return nil
}

func (r *warningRepository) SaveWatch(ctx context.Context, tripID string, watch model.TripWatch) error {
	err := r.db.WithContext(ctx).Exec(`INSERT INTO trip_watches (trip_id, checked_at, traffic, weather)
		VALUES (@trip, @checked, coalesce(nullif(@traffic, ''), 'estimate'), coalesce(nullif(@weather, ''), 'unavailable'))
		ON CONFLICT (trip_id) DO UPDATE SET checked_at = coalesce(excluded.checked_at, trip_watches.checked_at),
			traffic = coalesce(nullif(@traffic, ''), trip_watches.traffic), weather = coalesce(nullif(@weather, ''), trip_watches.weather)`,
		map[string]any{"trip": tripID, "checked": watch.CheckedAt, "traffic": watch.Traffic, "weather": watch.Weather}).Error
	if err != nil {
		return fmt.Errorf("store last look at trip %s: %w", tripID, err)
	}
	return nil
}

func (r *warningRepository) Watch(ctx context.Context, tripID string) (model.TripWatch, error) {
	watch := model.TripWatch{Traffic: model.TrafficEstimate, Weather: model.WeatherUnavailable}
	err := r.db.WithContext(ctx).Table("trip_watches").Select("checked_at, traffic, weather").Where("trip_id = ?", tripID).Take(&watch).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.TripWatch{}, fmt.Errorf("read last look at trip %s: %w", tripID, err)
	}
	return watch, nil
}
