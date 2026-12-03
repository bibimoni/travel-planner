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

// SolveStatus is the state of one solver run, kept in `plan_solves` so every api replica
// reads the same pending request and result. The worker never writes the database.
type SolveStatus string

const (
	SolveQueued SolveStatus = "queued"
	SolveSolved SolveStatus = "solved"
	SolveNoPlan SolveStatus = "no_plan"
	SolveFailed SolveStatus = "failed"
)

type solveRow struct {
	PlanID       string      `gorm:"column:plan_id;type:uuid;primaryKey"`
	TripID       string      `gorm:"column:trip_id;type:uuid"`
	RequestID    *string     `gorm:"column:request_id;type:uuid"`
	Status       SolveStatus `gorm:"column:status"`
	Reason       *string     `gorm:"column:reason"`
	Output       []byte      `gorm:"column:output"`
	FailedReason *string     `gorm:"column:failed_reason"`
	CreatedAt    time.Time   `gorm:"column:created_at"`
	DeadlineAt   time.Time   `gorm:"column:deadline_at"`
	FinishedAt   *time.Time  `gorm:"column:finished_at"`
}

func (solveRow) TableName() string { return "plan_solves" }

type itineraryPlanRow struct {
	ItineraryID   string           `gorm:"column:itinerary_id;type:uuid;primaryKey;default:gen_random_uuid()"`
	RefID         string           `gorm:"column:ref_id;type:uuid"`
	TripID        string           `gorm:"column:trip_id;type:uuid"`
	RequestID     *string          `gorm:"column:request_id;type:uuid"`
	KeptBy        *string          `gorm:"column:kept_by;type:uuid"`
	KeptAt        *time.Time       `gorm:"column:kept_at"`
	Status        model.PlanStatus `gorm:"column:status"`
	Feasibility   string           `gorm:"column:feasibility"`
	InputSnapshot []byte           `gorm:"column:input_snapshot"`
	Title         *string          `gorm:"column:title"`
	KeptSeq       *int             `gorm:"column:kept_seq"`
	DeletedAt     *time.Time       `gorm:"column:deleted_at"`
}

func (itineraryPlanRow) TableName() string { return "itinerary_plans" }

type itineraryRow struct {
	ItineraryID string     `gorm:"column:itinerary_id;type:uuid;primaryKey"`
	Type        string     `gorm:"column:type"`
	Title       *string    `gorm:"column:title"`
	StartDate   *time.Time `gorm:"column:start_date;type:date"`
	EndDate     *time.Time `gorm:"column:end_date;type:date"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
}

func (itineraryRow) TableName() string { return "itineraries" }

type itineraryItemRow struct {
	ItineraryID string     `gorm:"column:itinerary_id;type:uuid;primaryKey"`
	DayNo       int        `gorm:"column:day_no;primaryKey"`
	SeqNo       int        `gorm:"column:seq_no;primaryKey"`
	PlaceID     string     `gorm:"column:place_id;type:uuid"`
	DepartAt    *time.Time `gorm:"column:depart_at"`
	ArriveAt    *time.Time `gorm:"column:arrive_at"`
	TravelMode  *string    `gorm:"column:travel_mode"`
	EstCost     *int64     `gorm:"column:est_cost"`
}

func (itineraryItemRow) TableName() string { return "itinerary_items" }

// PendingSolve is one suggestion waiting for its solver run.
type PendingSolve struct {
	PlanID     string
	TripID     string
	RequestID  string
	DeadlineAt time.Time
	CreatedAt  time.Time
}

// StoreSolveParams creates the plan row and its pending solve in one transaction, so a
// queued job always has a row to land in. Instance is the solver instance with the trip's
// own dates added, so a collector on another replica can place the times.
type StoreSolveParams struct {
	PlanID     string
	TripID     string
	RequestID  string
	Instance   json.RawMessage
	DeadlineAt time.Time
}

// Solve is one plan's solver state, as the collector and the waiting suggestion read it.
type Solve struct {
	PlanID       string
	TripID       string
	RequestID    string
	Status       SolveStatus
	Reason       string
	FailedReason string
	Instance     json.RawMessage
	DeadlineAt   time.Time
}

// FinishSolveParams records the solver's outcome for one plan. Only a queued solve moves,
// so two replicas collecting the same result write it once.
type FinishSolveParams struct {
	PlanID   string
	Status   SolveStatus
	Reason   string
	Output   json.RawMessage
	Instance json.RawMessage
}

// SavePlanParams writes the checked plan: its days, its stops and the objective.
type SavePlanParams struct {
	PlanID      string
	StartDate   time.Time
	EndDate     time.Time
	TotalCost   int64
	Instance    json.RawMessage
	Itinerary   []model.PlanDay
	Title       string
	SolveStatus SolveStatus
}

// KeepPlanParams marks a phương án kept; the caller decides the sequence number.
type KeepPlanParams struct {
	PlanID  string
	TripID  string
	KeptBy  string
	Title   string
	KeptSeq int
}

// KeepEventParams is the "đã giữ" event: a system event message in the trip's hội thoại,
// carrying the plan reference and never the private request's text.
type KeepEventParams struct {
	MessageID      string
	ConversationID string
	EventType      string
	Body           string
	PlanID         string
	RefID          string
}

// PlanRepository owns the phương án aggregate: plans, their days, and each solve's state.
type PlanRepository interface {
	// StoreSolve creates the plan row and its queued solve.
	StoreSolve(ctx context.Context, p StoreSolveParams) error
	// Pending lists the queued solves of one trip, oldest first.
	Pending(ctx context.Context, tripID string) ([]PendingSolve, error)
	// Solve reads one plan's solver state, with the instance snapshot it was built from.
	Solve(ctx context.Context, planID string) (Solve, error)
	// StoreOutput records the solver's raw answer on the queued solve and returns whether
	// this call was the one that took it out of `queued`.
	StoreOutput(ctx context.Context, p FinishSolveParams) (bool, error)
	// SavePlan writes the plan's days and items over its stored output, in one transaction.
	SavePlan(ctx context.Context, p SavePlanParams) error
	// MarkNoPlan ends a solve as "no feasible plan" with the solver's reason.
	MarkNoPlan(ctx context.Context, planID, reason string) error
	// MarkFailed ends a solve as failed.
	MarkFailed(ctx context.Context, planID, reason string) error
	// FailExpired ends every queued solve past its deadline and returns how many it ended.
	FailExpired(ctx context.Context, now time.Time) (int64, error)
	// Get returns one plan of a trip, kept or not.
	Get(ctx context.Context, planID, tripID string) (model.Plan, error)
	// ListKept returns the trip's kept plans, oldest kept first.
	ListKept(ctx context.Context, tripID string) ([]model.Plan, error)
	// ListByRequest returns the plans one request produced.
	ListByRequest(ctx context.Context, requestID string) ([]model.Plan, error)
	// Keep marks a suggested plan kept by this member; PLAN_ALREADY_KEPT when it already is.
	Keep(ctx context.Context, p KeepPlanParams) error
	// KeptCount counts the trip's kept plans, for the default "Phương án N".
	KeptCount(ctx context.Context, tripID string) (int, error)
	// RecordKeepEvent posts the "đã giữ" event into the trip's hội thoại.
	RecordKeepEvent(ctx context.Context, p KeepEventParams) error
}

type planRepository struct {
	db *gorm.DB
}

func NewPlanRepository(db *gorm.DB) PlanRepository {
	return &planRepository{db: db}
}

func (r *planRepository) StoreSolve(ctx context.Context, p StoreSolveParams) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// itinerary_plans.ref_id is a member of the ĐỐI TƯỢNG THAM CHIẾU union.
		var refID string
		if err := tx.Raw(`INSERT INTO reference_objects DEFAULT VALUES RETURNING ref_id`).Scan(&refID).Error; err != nil {
			return fmt.Errorf("insert reference object: %w", err)
		}
		// A phương án is a member of the LỊCH TRÌNH union: the parent row comes first.
		itinerary := itineraryRow{ItineraryID: p.PlanID, Type: model.ItineraryTypePlan, CreatedAt: time.Now()}
		if err := tx.Create(&itinerary).Error; err != nil {
			return fmt.Errorf("insert itinerary: %w", err)
		}
		plan := itineraryPlanRow{
			ItineraryID: p.PlanID, RefID: refID, TripID: p.TripID,
			RequestID: nullable(p.RequestID), Status: model.PlanSuggested, Feasibility: "feasible",
		}
		if err := tx.Create(&plan).Error; err != nil {
			return fmt.Errorf("insert plan: %w", err)
		}
		solve := solveRow{
			PlanID: p.PlanID, TripID: p.TripID, RequestID: nullable(p.RequestID),
			Status: SolveQueued, DeadlineAt: p.DeadlineAt, CreatedAt: time.Now(),
		}
		if err := tx.Create(&solve).Error; err != nil {
			return fmt.Errorf("insert plan solve: %w", err)
		}
		if len(p.Instance) > 0 {
			if err := tx.Table("itinerary_plans").Where("itinerary_id = ?", p.PlanID).
				Update("input_snapshot", p.Instance).Error; err != nil {
				return fmt.Errorf("store instance snapshot: %w", err)
			}
		}
		return nil
	})
}

func (r *planRepository) Solve(ctx context.Context, planID string) (Solve, error) {
	var row solveRow
	err := r.db.WithContext(ctx).Where("plan_id = ?", planID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Solve{}, model.ErrPlanNotFound
	}
	if err != nil {
		return Solve{}, fmt.Errorf("read plan solve %s: %w", planID, err)
	}
	solve := Solve{PlanID: row.PlanID, TripID: row.TripID, Status: row.Status, DeadlineAt: row.DeadlineAt}
	if row.RequestID != nil {
		solve.RequestID = *row.RequestID
	}
	if row.Reason != nil {
		solve.Reason = *row.Reason
	}
	if row.FailedReason != nil {
		solve.FailedReason = *row.FailedReason
	}
	var snapshot struct {
		InputSnapshot []byte `gorm:"column:input_snapshot"`
	}
	if err := r.db.WithContext(ctx).Table("itinerary_plans").Select("input_snapshot").
		Where("itinerary_id = ?", planID).Take(&snapshot).Error; err != nil {
		return Solve{}, fmt.Errorf("read plan snapshot %s: %w", planID, err)
	}
	solve.Instance = snapshot.InputSnapshot
	return solve, nil
}

func (r *planRepository) Pending(ctx context.Context, tripID string) ([]PendingSolve, error) {
	var rows []solveRow
	if err := r.db.WithContext(ctx).Where("trip_id = ? AND status = ?", tripID, SolveQueued).
		Order("created_at").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list pending solves: %w", err)
	}
	pending := make([]PendingSolve, 0, len(rows))
	for _, row := range rows {
		entry := PendingSolve{PlanID: row.PlanID, TripID: row.TripID, DeadlineAt: row.DeadlineAt, CreatedAt: row.CreatedAt}
		if row.RequestID != nil {
			entry.RequestID = *row.RequestID
		}
		pending = append(pending, entry)
	}
	return pending, nil
}

func (r *planRepository) StoreOutput(ctx context.Context, p FinishSolveParams) (bool, error) {
	var stored bool
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Table("plan_solves").Where("plan_id = ? AND status = ?", p.PlanID, SolveQueued).
			Updates(map[string]any{"status": p.Status, "reason": nullable(p.Reason), "output": p.Output})
		if result.Error != nil {
			return fmt.Errorf("store solve output: %w", result.Error)
		}
		stored = result.RowsAffected == 1
		return nil
	})
	return stored, err
}

func (r *planRepository) SavePlan(ctx context.Context, p SavePlanParams) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&itineraryRow{}).Where("itinerary_id = ?", p.PlanID).Updates(map[string]any{
			"start_date": p.StartDate, "end_date": p.EndDate, "title": nullable(p.Title),
		}).Error; err != nil {
			return fmt.Errorf("update itinerary dates: %w", err)
		}
		if err := tx.Where("itinerary_id = ?", p.PlanID).Delete(&itineraryItemRow{}).Error; err != nil {
			return fmt.Errorf("clear itinerary items: %w", err)
		}
		mode := "walk"
		for _, day := range p.Itinerary {
			for _, item := range day.Items {
				arrive, depart := item.ArriveAt, item.DepartAt
				cost := item.EstCostVND
				row := itineraryItemRow{
					ItineraryID: p.PlanID, DayNo: item.DayNo, SeqNo: item.SeqNo, PlaceID: item.PlaceID,
					ArriveAt: &arrive, DepartAt: &depart, TravelMode: &mode, EstCost: &cost,
				}
				if err := tx.Create(&row).Error; err != nil {
					return fmt.Errorf("insert itinerary item: %w", err)
				}
			}
		}
		if err := tx.Table("itinerary_plans").Where("itinerary_id = ?", p.PlanID).Updates(map[string]any{
			"input_snapshot": p.Instance,
		}).Error; err != nil {
			return fmt.Errorf("store plan snapshot: %w", err)
		}
		// The solve leaves `queued` only in this transaction, so a solved row always has
		// its plan; a second replica collecting the same result finds it settled.
		result := tx.Table("plan_solves").
			Where("plan_id = ? AND status = ?", p.PlanID, SolveQueued).
			Updates(map[string]any{"status": p.SolveStatus, "output": nil, "finished_at": time.Now()})
		if result.Error != nil {
			return fmt.Errorf("settle plan solve: %w", result.Error)
		}
		return nil
	})
}

func (r *planRepository) MarkNoPlan(ctx context.Context, planID, reason string) error {
	return r.db.WithContext(ctx).Table("plan_solves").
		Where("plan_id = ? AND status = ?", planID, SolveQueued).
		Updates(map[string]any{"status": SolveNoPlan, "reason": nullable(reason), "finished_at": time.Now()}).Error
}

func (r *planRepository) MarkFailed(ctx context.Context, planID, reason string) error {
	return r.db.WithContext(ctx).Table("plan_solves").
		Where("plan_id = ? AND status = ?", planID, SolveQueued).
		Updates(map[string]any{"status": SolveFailed, "failed_reason": nullable(reason), "finished_at": time.Now()}).Error
}

func (r *planRepository) FailExpired(ctx context.Context, now time.Time) (int64, error) {
	result := r.db.WithContext(ctx).Table("plan_solves").
		Where("status = ? AND deadline_at < ?", SolveQueued, now).
		Updates(map[string]any{"status": SolveFailed, "failed_reason": "the solver did not answer in time", "finished_at": now})
	if result.Error != nil {
		return 0, fmt.Errorf("fail expired solves: %w", result.Error)
	}
	return result.RowsAffected, nil
}

const planColumns = `itinerary_plans.itinerary_id, itinerary_plans.trip_id, itinerary_plans.request_id,
	itinerary_plans.kept_by, itinerary_plans.kept_at, itinerary_plans.status::text AS status,
	itinerary_plans.title, itineraries.start_date, itineraries.end_date, itineraries.created_at,
	travelers.display_name AS kept_by_name`

func (r *planRepository) findPlans(ctx context.Context, condition string, args ...any) ([]model.Plan, error) {
	var rows []struct {
		ItineraryID string     `gorm:"column:itinerary_id"`
		TripID      string     `gorm:"column:trip_id"`
		RequestID   *string    `gorm:"column:request_id"`
		KeptBy      *string    `gorm:"column:kept_by"`
		KeptAt      *time.Time `gorm:"column:kept_at"`
		Status      string     `gorm:"column:status"`
		Title       *string    `gorm:"column:title"`
		StartDate   *time.Time `gorm:"column:start_date"`
		EndDate     *time.Time `gorm:"column:end_date"`
		CreatedAt   time.Time  `gorm:"column:created_at"`
		KeptByName  *string    `gorm:"column:kept_by_name"`
	}
	err := r.db.WithContext(ctx).Table("itinerary_plans").
		Select(planColumns).
		Joins("JOIN itineraries ON itineraries.itinerary_id = itinerary_plans.itinerary_id").
		Joins("LEFT JOIN travelers ON travelers.user_id = itinerary_plans.kept_by").
		Where(condition, args...).Order("itinerary_plans.kept_at NULLS LAST").Order("itinerary_plans.kept_seq").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("read plans: %w", err)
	}
	plans := make([]model.Plan, 0, len(rows))
	for _, row := range rows {
		plan := model.Plan{
			ID: row.ItineraryID, TripID: row.TripID, Status: model.PlanStatus(row.Status),
			CreatedAt: row.CreatedAt,
		}
		if row.RequestID != nil {
			plan.RequestID = *row.RequestID
		}
		if row.KeptBy != nil {
			plan.KeptBy = *row.KeptBy
		}
		if row.KeptByName != nil {
			plan.KeptByName = *row.KeptByName
		}
		if row.Title != nil {
			plan.Title = *row.Title
		}
		plan.KeptAt = row.KeptAt
		if row.StartDate != nil {
			plan.StartDate = *row.StartDate
		}
		if row.EndDate != nil {
			plan.EndDate = *row.EndDate
		}
		plans = append(plans, plan)
	}
	if err := r.fillDays(ctx, plans); err != nil {
		return nil, err
	}
	return plans, nil
}

// fillDays reads the stops of the given plans, day by day, in one query.
func (r *planRepository) fillDays(ctx context.Context, plans []model.Plan) error {
	if len(plans) == 0 {
		return nil
	}
	ids := make([]string, 0, len(plans))
	for _, plan := range plans {
		ids = append(ids, plan.ID)
	}
	var items []struct {
		ItineraryID string     `gorm:"column:itinerary_id"`
		DayNo       int        `gorm:"column:day_no"`
		SeqNo       int        `gorm:"column:seq_no"`
		PlaceID     string     `gorm:"column:place_id"`
		PlaceName   string     `gorm:"column:name"`
		Category    *string    `gorm:"column:category"`
		ArriveAt    *time.Time `gorm:"column:arrive_at"`
		DepartAt    *time.Time `gorm:"column:depart_at"`
		EstCost     *int64     `gorm:"column:est_cost"`
	}
	err := r.db.WithContext(ctx).Table("itinerary_items").
		Select("itinerary_items.itinerary_id, itinerary_items.day_no, itinerary_items.seq_no, itinerary_items.place_id, places.name, places.category, itinerary_items.arrive_at, itinerary_items.depart_at, itinerary_items.est_cost").
		Joins("JOIN places ON places.place_id = itinerary_items.place_id").
		Where("itinerary_items.itinerary_id IN ?", ids).
		Order("itinerary_items.itinerary_id").Order("itinerary_items.day_no").Order("itinerary_items.seq_no").
		Find(&items).Error
	if err != nil {
		return fmt.Errorf("read itinerary items: %w", err)
	}
	byPlan := map[string][]model.ItineraryItem{}
	for _, item := range items {
		entry := model.ItineraryItem{
			DayNo: item.DayNo, SeqNo: item.SeqNo, PlaceID: item.PlaceID, PlaceName: item.PlaceName,
		}
		if item.Category != nil {
			entry.Category = *item.Category
		}
		if item.ArriveAt != nil {
			entry.ArriveAt = *item.ArriveAt
		}
		if item.DepartAt != nil {
			entry.DepartAt = *item.DepartAt
		}
		if item.EstCost != nil {
			entry.EstCostVND = *item.EstCost
		}
		byPlan[item.ItineraryID] = append(byPlan[item.ItineraryID], entry)
	}
	for index := range plans {
		plans[index].Days = groupDays(byPlan[plans[index].ID])
		for _, item := range byPlan[plans[index].ID] {
			plans[index].TotalCostVND += item.EstCostVND
		}
	}
	return nil
}

func (r *planRepository) Get(ctx context.Context, planID, tripID string) (model.Plan, error) {
	plans, err := r.findPlans(ctx, "itinerary_plans.itinerary_id = ? AND itinerary_plans.trip_id = ? AND itinerary_plans.deleted_at IS NULL",
		planID, tripID)
	if err != nil {
		return model.Plan{}, err
	}
	if len(plans) == 0 {
		return model.Plan{}, fmt.Errorf("plan %s: %w", planID, model.ErrPlanNotFound)
	}
	return plans[0], nil
}

func (r *planRepository) ListKept(ctx context.Context, tripID string) ([]model.Plan, error) {
	return r.findPlans(ctx, "itinerary_plans.trip_id = ? AND itinerary_plans.kept_by IS NOT NULL AND itinerary_plans.deleted_at IS NULL", tripID)
}

func (r *planRepository) ListByRequest(ctx context.Context, requestID string) ([]model.Plan, error) {
	return r.findPlans(ctx, "itinerary_plans.request_id = ? AND itinerary_plans.deleted_at IS NULL", requestID)
}

func (r *planRepository) Keep(ctx context.Context, p KeepPlanParams) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Table("itinerary_plans").
			Where("itinerary_id = ? AND trip_id = ? AND kept_by IS NULL AND deleted_at IS NULL", p.PlanID, p.TripID).
			Updates(map[string]any{
				"kept_by": p.KeptBy, "kept_at": time.Now(), "status": model.PlanKept,
				"title": p.Title, "kept_seq": p.KeptSeq,
			})
		if result.Error != nil {
			return fmt.Errorf("keep plan: %w", result.Error)
		}
		if result.RowsAffected == 1 {
			return nil
		}
		// Nothing moved: either the plan is not this trip's, or it is already kept.
		var existing struct {
			TripID string  `gorm:"column:trip_id"`
			KeptBy *string `gorm:"column:kept_by"`
		}
		if err := tx.Table("itinerary_plans").Select("trip_id, kept_by").
			Where("itinerary_id = ? AND deleted_at IS NULL", p.PlanID).Take(&existing).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.ErrPlanNotFound
			}
			return fmt.Errorf("read plan %s: %w", p.PlanID, err)
		}
		if existing.TripID != p.TripID {
			return model.ErrPlanNotFound
		}
		return model.ErrPlanAlreadyKept
	})
}

func (r *planRepository) KeptCount(ctx context.Context, tripID string) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("itinerary_plans").
		Where("trip_id = ? AND kept_by IS NOT NULL AND deleted_at IS NULL", tripID).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("count kept plans: %w", err)
	}
	return int(count), nil
}

// groupDays turns the flat item list into display days, adding a day that has no stop.
func groupDays(items []model.ItineraryItem) []model.PlanDay {
	days := make([]model.PlanDay, 0, len(items))
	index := map[int]int{}
	for _, item := range items {
		position, ok := index[item.DayNo]
		if !ok {
			position = len(days)
			index[item.DayNo] = position
			days = append(days, model.PlanDay{Day: item.DayNo})
		}
		days[position].Items = append(days[position].Items, item)
	}
	return days
}

func (r *planRepository) RecordKeepEvent(ctx context.Context, p KeepEventParams) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		message := messageRow{MessageID: p.MessageID, ConversationID: p.ConversationID, Type: "system", Body: &p.Body, SentAt: time.Now()}
		if err := tx.Create(&message).Error; err != nil {
			return fmt.Errorf("insert keep event message: %w", err)
		}
		if err := tx.Create(&systemMessageRow{MessageID: p.MessageID, Type: "event"}).Error; err != nil {
			return fmt.Errorf("insert keep event row: %w", err)
		}
		if err := tx.Create(&eventMessageRow{MessageID: p.MessageID, EventType: p.EventType}).Error; err != nil {
			return fmt.Errorf("insert keep event type: %w", err)
		}
		// The plan is a member of the REFERENCE OBJECT union, so a message may point at it.
		if err := tx.Exec(`INSERT INTO message_references (message_id, ref_id)
			SELECT ?, ref_id FROM itinerary_plans WHERE itinerary_id = ?`, p.MessageID, p.PlanID).Error; err != nil {
			return fmt.Errorf("insert keep event reference: %w", err)
		}
		return nil
	})
}
