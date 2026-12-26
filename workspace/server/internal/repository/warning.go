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

// WarningLimits bound what a look may tell.
type WarningLimits struct {
	// Day is the YYYY-MM-DD of the look; it may have MaxMinor cảnh báo that are not urgent.
	Day      string
	MaxMinor int
	// RetellAfter is how long an urgent problem is not told again for another lịch trình.
	RetellAfter time.Duration
}

// WarningRepository owns the CẢNH BÁO HÀNH TRÌNH and the last look at each running chuyến đi.
type WarningRepository interface {
	// Untold returns what Create would store of these problems: those to tell, and those told that were last worked out
	// from another lịch trình.
	Untold(ctx context.Context, warning model.Warning, limits WarningLimits) ([]model.WarningProblem, error)
	// Create stores, while the lịch trình it was made from is in force, a cảnh báo of the problems to tell: those the
	// nhóm has not heard of within the daily limit, and the urgent ones told for another lịch trình long enough ago.
	// Other told ones are brought up to date without telling; false when nothing is to be told.
	Create(ctx context.Context, warning model.Warning, limits WarningLimits) (bool, error)
	// Solve marks, while that lịch trình is in force, the stored problems last worked out from another one for which
	// solved is true.
	Solve(ctx context.Context, tripID, planID string, solved func(model.WarningProblem) bool) error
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

// sortedProblems are the problems of one look by what is to be done with them.
type sortedProblems struct {
	tell []model.WarningProblem
	// update holds the problems to replace in a stored cảnh báo, rows are those cảnh báo.
	update map[string][]model.WarningProblem
	rows   []model.Warning
}

func (r *warningRepository) sort(ctx context.Context, warning model.Warning, limits WarningLimits) (sortedProblems, error) {
	rows, err := r.List(ctx, warning.TripID)
	if err != nil {
		return sortedProblems{}, err
	}
	sorted := sortedProblems{update: map[string][]model.WarningProblem{}, rows: rows}
	for _, problem := range warning.Problems {
		problem.PlanID = warning.PlanID
		var stored model.WarningProblem
		// The rows are newest first, so this is how the problem was told last.
		index := slices.IndexFunc(rows, func(row model.Warning) bool {
			return slices.ContainsFunc(row.Problems, func(other model.WarningProblem) bool {
				stored = other
				return other.Key == problem.Key
			})
		})
		switch {
		case index < 0, problem.Urgent && rows[index].PlanID != warning.PlanID && warning.CreatedAt.Sub(rows[index].CreatedAt) >= limits.RetellAfter:
			sorted.tell = append(sorted.tell, problem)
		case stored.PlanID != warning.PlanID:
			sorted.update[rows[index].ID] = append(sorted.update[rows[index].ID], problem)
		}
	}
	if len(sorted.tell) == 0 || model.UrgentProblems(sorted.tell) {
		return sorted, nil
	}
	var minor int64
	err = r.db.WithContext(ctx).Table("trip_warnings").Where("trip_id = ? AND on_date = ? AND NOT urgent", warning.TripID, limits.Day).Count(&minor).Error
	if err != nil {
		return sortedProblems{}, fmt.Errorf("count warnings of trip %s: %w", warning.TripID, err)
	}
	if minor >= int64(limits.MaxMinor) {
		sorted.tell = nil
	}
	return sorted, nil
}

func (r *warningRepository) Untold(ctx context.Context, warning model.Warning, limits WarningLimits) ([]model.WarningProblem, error) {
	sorted, err := r.sort(ctx, warning, limits)
	if err != nil {
		return nil, err
	}
	for _, problems := range sorted.update {
		sorted.tell = append(sorted.tell, problems...)
	}
	return sorted.tell, nil
}

func (r *warningRepository) Create(ctx context.Context, warning model.Warning, limits WarningLimits) (created bool, err error) {
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The nhóm's lock lets one replica in at a time, so the second one finds the problem told.
		trip, err := lockTripByID(tx, warning.TripID)
		if err != nil {
			return err
		}
		if trip.Status != model.TripInProgress || trip.ScheduleID == nil || *trip.ScheduleID != warning.PlanID {
			return nil
		}
		sorted, err := (&warningRepository{db: tx}).sort(ctx, warning, limits)
		if err != nil {
			return err
		}
		for _, row := range sorted.rows {
			fresh, ok := sorted.update[row.ID]
			if !ok {
				continue
			}
			kept := slices.DeleteFunc(row.Problems, func(old model.WarningProblem) bool {
				return slices.ContainsFunc(fresh, func(problem model.WarningProblem) bool { return problem.Key == old.Key })
			})
			if err := saveProblems(tx, row.ID, append(kept, fresh...)); err != nil {
				return err
			}
		}
		if len(sorted.tell) == 0 {
			return nil
		}
		problems, err := json.Marshal(sorted.tell)
		if err != nil {
			return fmt.Errorf("encode warning: %w", err)
		}
		err = tx.Exec(`INSERT INTO trip_warnings (trip_id, plan_id, on_date, urgent, problems, created_at)
			VALUES (?, ?, ?, ?, CAST(? AS jsonb), ?)`, warning.TripID, warning.PlanID, limits.Day, model.UrgentProblems(sorted.tell), string(problems), warning.CreatedAt).Error
		if err != nil {
			return fmt.Errorf("store warning of trip %s: %w", warning.TripID, err)
		}
		created = true
		return nil
	})
	return created && err == nil, err
}

func saveProblems(tx *gorm.DB, id string, problems []model.WarningProblem) error {
	encoded, err := json.Marshal(problems)
	if err != nil {
		return fmt.Errorf("encode warning: %w", err)
	}
	if err := tx.Exec("UPDATE trip_warnings SET problems = CAST(? AS jsonb) WHERE warning_id = ?", string(encoded), id).Error; err != nil {
		return fmt.Errorf("update warning %s: %w", id, err)
	}
	return nil
}

func (r *warningRepository) Solve(ctx context.Context, tripID, planID string, solved func(model.WarningProblem) bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		trip, err := lockTripByID(tx, tripID)
		if err != nil {
			return err
		}
		if trip.ScheduleID == nil || *trip.ScheduleID != planID {
			return nil
		}
		rows, err := (&warningRepository{db: tx}).List(ctx, tripID)
		if err != nil {
			return err
		}
		for _, row := range rows {
			changed := false
			for i, problem := range row.Problems {
				if !problem.Solved && problem.PlanID != planID && solved(problem) {
					row.Problems[i].Solved, changed = true, true
				}
			}
			if changed {
				if err := saveProblems(tx, row.ID, row.Problems); err != nil {
					return err
				}
			}
		}
		return nil
	})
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
