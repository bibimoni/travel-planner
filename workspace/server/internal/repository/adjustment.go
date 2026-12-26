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

// CreateAdjustmentParams is a new đề xuất điều chỉnh; Plan is the lịch trình with its change, under a new id.
type CreateAdjustmentParams struct {
	TripID     string
	AuthorID   string
	BasePlanID string
	Reason     string
	Note       string
	Summary    string
	Changes    []model.AdjustmentChange
	Day        int
	Plan       model.Plan
	// MaxPending is how many proposals of the author may be pending with this one.
	MaxPending int
}

// AdjustmentRepository owns ĐỀ XUẤT ĐIỀU CHỈNH. Its writes lock the nhóm first, as chốt, deleting a plan, ending
// the chuyến đi and handing over the leadership do. Create and Apply read the proposal before the commit, so that
// an error always means nothing was stored.
type AdjustmentRepository interface {
	// Create stores a pending proposal, while its author is a member with fewer than MaxPending others and the
	// lịch trình is still BasePlanID.
	Create(ctx context.Context, p CreateAdjustmentParams) (model.Adjustment, error)
	Get(ctx context.Context, id, tripID string) (model.Adjustment, error)
	// List returns the pending proposals of the trip and the latest others, this many, newest first. Their Plan holds
	// only the day that changes.
	List(ctx context.Context, tripID string, recent int) ([]model.Adjustment, error)
	// Replaced returns the lịch trình that applied proposals took the place of, oldest first.
	Replaced(ctx context.Context, tripID string) ([]model.Plan, error)
	// MarkPosted records that the hội thoại has been told.
	MarkPosted(ctx context.Context, id string) error
	// Apply makes the proposal's plan the lịch trình in force and expires the other pending ones, for the
	// person who is Trưởng nhóm at that moment.
	Apply(ctx context.Context, id, tripID, userID string) (model.Adjustment, error)
}

type adjustmentRepository struct {
	db *gorm.DB
}

func NewAdjustmentRepository(db *gorm.DB) AdjustmentRepository {
	return &adjustmentRepository{db: db}
}

func (r *adjustmentRepository) Create(ctx context.Context, p CreateAdjustmentParams) (model.Adjustment, error) {
	changes, err := json.Marshal(p.Changes)
	if err != nil {
		return model.Adjustment{}, fmt.Errorf("encode adjustment changes: %w", err)
	}
	var created model.Adjustment
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		trip, err := lockTripByID(tx, p.TripID)
		if err != nil {
			return err
		}
		switch {
		case trip.Status == model.TripEnded:
			return model.ErrTripEnded
		case trip.ScheduleID == nil || *trip.ScheduleID != p.BasePlanID:
			return model.ErrItineraryChanged
		}
		_, err = (&memberRepository{db: tx}).Role(ctx, trip.GroupID, p.AuthorID)
		if errors.Is(err, model.ErrNotFound) {
			return model.ErrTripNotFound
		}
		if err != nil {
			return err
		}
		var pending int64
		err = tx.Table("adjustments").Where("trip_id = ? AND proposed_by = ? AND status = ?", p.TripID, p.AuthorID, model.AdjustmentPending).
			Count(&pending).Error
		switch {
		case err != nil:
			return fmt.Errorf("count pending adjustments: %w", err)
		case pending >= int64(p.MaxPending):
			return model.ErrTooManyAdjustments
		}
		if err := insertAlternative(tx, SavePlanParams{
			PlanID: p.Plan.ID, TripID: p.TripID, Title: p.Plan.Title,
			StartDate: p.Plan.StartDate, EndDate: p.Plan.EndDate, Itinerary: p.Plan.Days,
			Notes: p.Plan.Notes, People: p.Plan.People, LodgingVND: p.Plan.LodgingVND, Outline: p.Plan.Outline,
		}); err != nil {
			return err
		}
		var id string
		err = tx.Raw(`INSERT INTO adjustments (trip_id, plan_id, base_plan_id, proposed_by, reason, note, diff_summary, changes, day_no)
			VALUES (?, ?, ?, ?, ?, ?, ?, CAST(? AS jsonb), ?) RETURNING adjustment_id`,
			p.TripID, p.Plan.ID, p.BasePlanID, p.AuthorID, p.Reason, nullable(p.Note), p.Summary, string(changes), p.Day).Scan(&id).Error
		if err != nil {
			return fmt.Errorf("insert adjustment: %w", err)
		}
		created, err = (&adjustmentRepository{db: tx}).Get(ctx, id, p.TripID)
		return err
	})
	return created, err
}

func (r *adjustmentRepository) Get(ctx context.Context, id, tripID string) (model.Adjustment, error) {
	found, err := r.find(ctx, everyStop, "adjustments.adjustment_id = ? AND adjustments.trip_id = ?", id, tripID)
	if err != nil {
		return model.Adjustment{}, err
	}
	if len(found) == 0 {
		return model.Adjustment{}, model.ErrAdjustmentNotFound
	}
	return found[0], nil
}

func (r *adjustmentRepository) List(ctx context.Context, tripID string, recent int) ([]model.Adjustment, error) {
	// An applied one counts from when it was applied: that is news, however old the proposal was.
	return r.find(ctx, changedDayStops, `adjustments.trip_id = @trip AND (adjustments.status = 'pending' OR adjustments.adjustment_id IN (
		SELECT adjustment_id FROM adjustments WHERE trip_id = @trip AND status <> 'pending'
		ORDER BY coalesce(applied_at, created_at) DESC, adjustment_id LIMIT @recent))`, map[string]any{"trip": tripID, "recent": recent})
}

// find reads proposals, newest first, with the chosen stops of their plans.
func (r *adjustmentRepository) find(ctx context.Context, stops, condition string, args ...any) ([]model.Adjustment, error) {
	var rows []struct {
		AdjustmentID string                 `gorm:"column:adjustment_id"`
		PlanID       string                 `gorm:"column:plan_id"`
		BasePlanID   string                 `gorm:"column:base_plan_id"`
		Status       model.AdjustmentStatus `gorm:"column:status"`
		Reason       string                 `gorm:"column:reason"`
		Note         string                 `gorm:"column:note"`
		Summary      string                 `gorm:"column:diff_summary"`
		Changes      []byte                 `gorm:"column:changes"`
		DayNo        int                    `gorm:"column:day_no"`
		CreatedAt    time.Time              `gorm:"column:created_at"`
		PostedAt     *time.Time             `gorm:"column:posted_at"`
		AuthorID     string                 `gorm:"column:author_id"`
		AuthorName   string                 `gorm:"column:author_name"`
		AppliedBy    *string                `gorm:"column:applied_by"`
		ApplierName  string                 `gorm:"column:applier_name"`
		AppliedAt    *time.Time             `gorm:"column:applied_at"`
	}
	// Rows older than migration 000013 have no author, base or day.
	err := r.db.WithContext(ctx).Table("adjustments").
		Select(`adjustments.adjustment_id, adjustments.plan_id, coalesce(adjustments.base_plan_id::text, '') AS base_plan_id,
			adjustments.status, coalesce(adjustments.reason, '') AS reason, coalesce(adjustments.note, '') AS note,
			coalesce(adjustments.diff_summary, '') AS diff_summary, adjustments.changes, coalesce(adjustments.day_no, 0) AS day_no,
			adjustments.created_at, adjustments.posted_at, adjustments.applied_by, adjustments.applied_at,
			coalesce(adjustments.proposed_by::text, '') AS author_id, coalesce(author.display_name, '') AS author_name,
			coalesce(applier.display_name, '') AS applier_name`).
		Joins("LEFT JOIN travelers author ON author.user_id = adjustments.proposed_by").
		Joins("LEFT JOIN travelers applier ON applier.user_id = adjustments.applied_by").
		Where(condition, args...).Order("adjustments.created_at DESC").Order("adjustments.adjustment_id").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("read adjustments: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	planIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		planIDs = append(planIDs, row.PlanID)
	}
	planRepo := &planRepository{db: r.db}
	plans, err := planRepo.findWithoutDays(ctx, "itinerary_plans.itinerary_id IN ?", planIDs)
	if err != nil {
		return nil, err
	}
	if err := planRepo.fillDays(ctx, plans, stops); err != nil {
		return nil, err
	}
	planOf := make(map[string]model.Plan, len(plans))
	for _, plan := range plans {
		planOf[plan.ID] = plan
	}
	found := make([]model.Adjustment, 0, len(rows))
	for _, row := range rows {
		adjustment := model.Adjustment{
			ID: row.AdjustmentID, Status: row.Status, Reason: row.Reason, Note: row.Note,
			Author:  model.Person{UserID: row.AuthorID, DisplayName: row.AuthorName},
			Summary: row.Summary, Day: row.DayNo, BasePlanID: row.BasePlanID, Plan: planOf[row.PlanID],
			CreatedAt: row.CreatedAt, PostedAt: row.PostedAt, AppliedAt: row.AppliedAt,
		}
		if err := json.Unmarshal(row.Changes, &adjustment.Changes); err != nil {
			return nil, fmt.Errorf("read changes of adjustment %s: %w", row.AdjustmentID, err)
		}
		if row.AppliedBy != nil {
			adjustment.AppliedBy = &model.Person{UserID: *row.AppliedBy, DisplayName: row.ApplierName}
		}
		found = append(found, adjustment)
	}
	return found, nil
}

func (r *adjustmentRepository) Replaced(ctx context.Context, tripID string) ([]model.Plan, error) {
	// The first is the kept phương án, which findPlans puts before the copies; those follow in the order they were made.
	return (&planRepository{db: r.db}).findPlans(ctx,
		"itinerary_plans.itinerary_id IN (SELECT base_plan_id FROM adjustments WHERE trip_id = ? AND status = 'applied')", tripID)
}

func (r *adjustmentRepository) MarkPosted(ctx context.Context, id string) error {
	err := r.db.WithContext(ctx).Exec("UPDATE adjustments SET posted_at = now() WHERE adjustment_id = ? AND posted_at IS NULL", id).Error
	if err != nil {
		return fmt.Errorf("mark adjustment %s posted: %w", id, err)
	}
	return nil
}

func (r *adjustmentRepository) Apply(ctx context.Context, id, tripID, userID string) (model.Adjustment, error) {
	var applied model.Adjustment
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		trip, err := lockTripAsLeader(ctx, tx, tripID, userID)
		if err != nil {
			return err
		}
		var proposal struct {
			PlanID     string                 `gorm:"column:plan_id"`
			BasePlanID *string                `gorm:"column:base_plan_id"`
			Status     model.AdjustmentStatus `gorm:"column:status"`
		}
		result := tx.Raw(`SELECT a.plan_id, a.base_plan_id, a.status
			FROM adjustments a JOIN itinerary_plans p ON p.itinerary_id = a.plan_id
			WHERE a.adjustment_id = ? AND a.trip_id = ? FOR UPDATE OF p`, id, tripID).Scan(&proposal)
		switch {
		case result.Error != nil:
			return fmt.Errorf("lock adjustment %s: %w", id, result.Error)
		case result.RowsAffected == 0:
			return model.ErrAdjustmentNotFound
		case proposal.Status == model.AdjustmentApplied:
			return model.ErrAdjustmentApplied
		case proposal.Status != model.AdjustmentPending || trip.ScheduleID == nil || *trip.ScheduleID != *proposal.BasePlanID:
			return model.ErrAdjustmentExpired
		}
		// As on finalizing: a lịch trình that goes home early ends the chuyến đi early.
		if err := tx.Exec(`UPDATE trips SET schedule_id = i.itinerary_id, end_date = i.end_date FROM itineraries i
			WHERE trips.trip_id = ? AND i.itinerary_id = ?`, tripID, proposal.PlanID).Error; err != nil {
			return fmt.Errorf("set adjusted schedule of trip %s: %w", tripID, err)
		}
		err = tx.Exec("UPDATE adjustments SET status = 'applied', applied_by = ?, applied_at = now() WHERE adjustment_id = ?", userID, id).Error
		if err != nil {
			return fmt.Errorf("mark adjustment %s applied: %w", id, err)
		}
		if err := expirePending(tx, tripID); err != nil {
			return err
		}
		applied, err = (&adjustmentRepository{db: tx}).Get(ctx, id, tripID)
		return err
	})
	return applied, err
}

// expirePending ends the proposals still waiting, once the lịch trình they were made from is no longer followed.
func expirePending(tx *gorm.DB, tripID string) error {
	err := tx.Exec("UPDATE adjustments SET status = 'expired' WHERE trip_id = ? AND status = 'pending'", tripID).Error
	if err != nil {
		return fmt.Errorf("expire pending adjustments of trip %s: %w", tripID, err)
	}
	return nil
}
