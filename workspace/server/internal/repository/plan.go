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

// SolveStatus is the state of one solve, kept on the plan row itself (the report adds no
// table for it), so every api replica reads the same pending request and result. The worker
// never writes the database.
type SolveStatus string

const (
	SolveQueued SolveStatus = "queued"
	SolveSolved SolveStatus = "solved"
	SolveNoPlan SolveStatus = "no_plan"
	SolveFailed SolveStatus = "failed"
)

type itineraryPlanRow struct {
	ItineraryID     string           `gorm:"column:itinerary_id;type:uuid;primaryKey;default:gen_random_uuid()"`
	RefID           string           `gorm:"column:ref_id;type:uuid"`
	TripID          string           `gorm:"column:trip_id;type:uuid"`
	RequestID       *string          `gorm:"column:request_id;type:uuid"`
	KeptBy          *string          `gorm:"column:kept_by;type:uuid"`
	KeptAt          *time.Time       `gorm:"column:kept_at"`
	Status          model.PlanStatus `gorm:"column:status"`
	Feasibility     string           `gorm:"column:feasibility"`
	InputSnapshot   []byte           `gorm:"column:input_snapshot"`
	Notes           []byte           `gorm:"column:notes"`
	Title           *string          `gorm:"column:title"`
	KeptSeq         *int             `gorm:"column:kept_seq"`
	DeletedAt       *time.Time       `gorm:"column:deleted_at"`
	SolveStatus     SolveStatus      `gorm:"column:solve_status"`
	SolveDeadlineAt *time.Time       `gorm:"column:solve_deadline_at"`
	SolveOutput     []byte           `gorm:"column:solve_output"`
	SolveFinishedAt *time.Time       `gorm:"column:solve_finished_at"`
	PartySize       int              `gorm:"column:party_size;default:1"`
	LodgingCost     int64            `gorm:"column:lodging_cost"`
	Outline         []byte           `gorm:"column:outline"`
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
	ItineraryID  string     `gorm:"column:itinerary_id;type:uuid;primaryKey"`
	DayNo        int        `gorm:"column:day_no;primaryKey"`
	SeqNo        int        `gorm:"column:seq_no;primaryKey"`
	PlaceID      string     `gorm:"column:place_id;type:uuid"`
	DepartAt     *time.Time `gorm:"column:depart_at"`
	ArriveAt     *time.Time `gorm:"column:arrive_at"`
	TravelMode   *string    `gorm:"column:travel_mode"`
	Minutes      *float64   `gorm:"column:travel_minutes"`
	KM           *float64   `gorm:"column:travel_km"`
	FareLow      *int64     `gorm:"column:fare_low"`
	FareHigh     *int64     `gorm:"column:fare_high"`
	EstCost      *int64     `gorm:"column:est_cost"`
	HoursUnknown bool       `gorm:"column:hours_unknown"`
	FeeUnknown   bool       `gorm:"column:fee_unknown"`
}

func (itineraryItemRow) TableName() string { return "itinerary_items" }

// itineraryReturnRow is the chặng from a day's last stop back to the hotel.
type itineraryReturnRow struct {
	ItineraryID string  `gorm:"column:itinerary_id;type:uuid;primaryKey"`
	DayNo       int     `gorm:"column:day_no;primaryKey"`
	BasePlaceID string  `gorm:"column:base_place_id;type:uuid"`
	TravelMode  string  `gorm:"column:travel_mode"`
	Minutes     float64 `gorm:"column:travel_minutes"`
	KM          float64 `gorm:"column:travel_km"`
	FareLow     int64   `gorm:"column:fare_low"`
	FareHigh    int64   `gorm:"column:fare_high"`
}

func (itineraryReturnRow) TableName() string { return "itinerary_returns" }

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
	Notes      []string
	DeadlineAt time.Time
	// MemberIDs are the people the instance was built for.
	MemberIDs []string
}

// LatestSuggestion is the newest gợi ý for the whole chuyến đi: its khung when it had one, else its instance.
type LatestSuggestion struct {
	Instance json.RawMessage
	Outline  *model.Outline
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
	Notes        []string
	Output       json.RawMessage
	DeadlineAt   time.Time
}

// SavePlanParams writes the checked plan: its days, its stops and the objective.
type SavePlanParams struct {
	PlanID      string
	TripID      string
	RequestID   string
	StartDate   time.Time
	EndDate     time.Time
	People      int
	LodgingVND  int64
	Instance    json.RawMessage
	Itinerary   []model.PlanDay
	Notes       []string
	Title       string
	Output      json.RawMessage
	SolveStatus SolveStatus
	// Outline is the khung the plan was made from; nil without one.
	Outline *model.Outline
	// MemberIDs are the people a new gợi ý was made for; empty for a copy of a phương án there already is.
	MemberIDs []string
	// Alternatives are new plan rows written with the primary row in the same transaction.
	Alternatives []SavePlanParams
}

// KeepPlanParams marks a phương án kept; an empty title becomes "Phương án N".
type KeepPlanParams struct {
	PlanID string
	TripID string
	KeptBy string
	Title  string
}

// KeepEventParams is the "đã giữ" event: a system event message in the trip's hội thoại,
// carrying the plan reference and never the private request's text.
type DeletePlanParams struct {
	PlanID      string
	TripID      string
	UserID      string
	CanModerate bool
}

type DeletePlanResult struct {
	KeptBy string
	Title  string
}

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
	// StoreSolve creates the plan row and its queued solve; GROUP_CHANGED when one of its people has left.
	StoreSolve(ctx context.Context, p StoreSolveParams) error
	// Pending lists the queued solves of one trip, oldest first.
	Pending(ctx context.Context, tripID string) ([]PendingSolve, error)
	// Solve reads one plan's solver state, with the instance snapshot it was built from.
	Solve(ctx context.Context, planID string) (Solve, error)
	// SolvedInstance reads the instance the solver planned a lịch trình from: its own, or that of the plan its
	// adjustments started from. It is nil for a plan older than instances.
	SolvedInstance(ctx context.Context, planID string) (json.RawMessage, error)
	// SavePlan writes the plan's days and items over its stored output, in one transaction.
	SavePlan(ctx context.Context, p SavePlanParams) error
	// SaveCopy writes a changed copy of a plan as a new suggested one.
	SaveCopy(ctx context.Context, p SavePlanParams) error
	// MarkNoPlan ends a solve as "no feasible plan" with the solver's reason and output.
	MarkNoPlan(ctx context.Context, planID, reason string, output json.RawMessage) error
	// MarkFailed ends a solve as failed.
	MarkFailed(ctx context.Context, planID, reason string) error
	// FailExpired ends every queued solve past its deadline and returns how many it ended.
	FailExpired(ctx context.Context, now time.Time) (int64, error)
	// Get returns one plan of a trip, kept or not.
	Get(ctx context.Context, planID, tripID string) (model.Plan, error)
	// ListKept returns the trip's kept plans, oldest kept first.
	ListKept(ctx context.Context, tripID string) ([]model.Plan, error)
	// ListSuggestedTo returns the phương án of one person's latest yêu cầu in this trip.
	ListSuggestedTo(ctx context.Context, tripID, userID string, requests int) ([]model.Plan, error)
	// RecordSuggestion files phương án asked for outside a hội thoại under a finished yêu cầu of their sender.
	RecordSuggestion(ctx context.Context, senderID string, planIDs []string, forGroup bool) error
	Invalidate(ctx context.Context, tripID, userID string) (*LatestSuggestion, error)
	// ListByRequest returns the plans one request produced.
	ListByRequest(ctx context.Context, requestID string) ([]model.Plan, error)
	// ListByInstance returns only the alternatives produced by one solve instance.
	ListByInstance(ctx context.Context, instanceID string) ([]model.Plan, error)
	// Keep marks a suggested plan kept by this member, under the trip's next number, and returns its title;
	// PLAN_ALREADY_KEPT when it already is.
	Keep(ctx context.Context, p KeepPlanParams) (string, error)
	// Delete soft-deletes one kept plan, for its owner or a deputy/leader.
	Delete(ctx context.Context, p DeletePlanParams) (DeletePlanResult, error)
	// RecordKeepEvent posts the "đã giữ" event into the trip's hội thoại.
	RecordKeepEvent(ctx context.Context, p KeepEventParams) error
}

type planRepository struct {
	db *gorm.DB
}

func NewPlanRepository(db *gorm.DB) PlanRepository {
	return &planRepository{db: db}
}

// lockWithMembers refuses with model.ErrGroupChanged once one of these people left. Leaving takes the same lock: either
// Invalidate sees the row written next, or this sees who left.
func lockWithMembers(tx *gorm.DB, tripID string, memberIDs []string) error {
	trip, err := lockTripByID(tx, tripID)
	if err != nil {
		return err
	}
	var present int64
	if err := tx.Table("group_members").Where("group_id = ? AND left_at IS NULL AND user_id IN ?", trip.GroupID, memberIDs).
		Count(&present).Error; err != nil {
		return fmt.Errorf("check plan members: %w", err)
	}
	if int(present) < len(memberIDs) {
		return model.ErrGroupChanged
	}
	return nil
}

func (r *planRepository) StoreSolve(ctx context.Context, p StoreSolveParams) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockWithMembers(tx, p.TripID, p.MemberIDs); err != nil {
			return err
		}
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
		// The solve is queued on the plan itself; a queued row is not offered to anyone
		// (it has no kept_by and no items), so nobody sees a plan before the solver made it.
		notesInput := p.Notes
		if notesInput == nil {
			notesInput = []string{}
		}
		notes, err := json.Marshal(notesInput)
		if err != nil {
			return fmt.Errorf("encode plan notes: %w", err)
		}
		plan := itineraryPlanRow{
			ItineraryID: p.PlanID, RefID: refID, TripID: p.TripID,
			RequestID: nullable(p.RequestID), Status: model.PlanSuggested, Feasibility: "feasible",
			InputSnapshot: p.Instance, Notes: notes, SolveStatus: SolveQueued, SolveDeadlineAt: &p.DeadlineAt,
		}
		if err := tx.Create(&plan).Error; err != nil {
			return fmt.Errorf("insert plan: %w", err)
		}
		return nil
	})
}

func (r *planRepository) Solve(ctx context.Context, planID string) (Solve, error) {
	var row struct {
		PlanID        string      `gorm:"column:itinerary_id"`
		TripID        string      `gorm:"column:trip_id"`
		RequestID     *string     `gorm:"column:request_id"`
		Status        SolveStatus `gorm:"column:solve_status"`
		Reason        *string     `gorm:"column:solve_reason"`
		DeadlineAt    *time.Time  `gorm:"column:solve_deadline_at"`
		InputSnapshot []byte      `gorm:"column:input_snapshot"`
		Notes         []byte      `gorm:"column:notes"`
		Output        []byte      `gorm:"column:solve_output"`
	}
	err := r.db.WithContext(ctx).Table("itinerary_plans").
		Select("itinerary_id, trip_id, request_id, solve_status, solve_reason, solve_deadline_at, input_snapshot, notes, solve_output").
		Where("itinerary_id = ?", planID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Solve{}, model.ErrPlanNotFound
	}
	if err != nil {
		return Solve{}, fmt.Errorf("read plan solve %s: %w", planID, err)
	}
	solve := Solve{PlanID: row.PlanID, TripID: row.TripID, Status: row.Status, Instance: row.InputSnapshot, Output: row.Output}
	if len(row.Notes) > 0 {
		if err := json.Unmarshal(row.Notes, &solve.Notes); err != nil {
			return Solve{}, fmt.Errorf("decode plan notes %s: %w", planID, err)
		}
	}
	if row.RequestID != nil {
		solve.RequestID = *row.RequestID
	}
	if row.Reason != nil {
		// One reason column serves both "why no plan" and "what failed"; the status says which.
		solve.Reason, solve.FailedReason = *row.Reason, *row.Reason
	}
	if row.DeadlineAt != nil {
		solve.DeadlineAt = *row.DeadlineAt
	}
	return solve, nil
}

func (r *planRepository) SolvedInstance(ctx context.Context, planID string) (json.RawMessage, error) {
	var instances []string
	err := r.db.WithContext(ctx).Raw(`WITH RECURSIVE origin AS (
			SELECT ?::uuid AS plan_id
			UNION
			SELECT a.base_plan_id FROM adjustments a JOIN origin ON a.plan_id = origin.plan_id WHERE a.base_plan_id IS NOT NULL
		) SELECT p.input_snapshot::text FROM itinerary_plans p JOIN origin ON p.itinerary_id = origin.plan_id
		WHERE jsonb_typeof(p.input_snapshot) = 'object'`, planID).Scan(&instances).Error
	if err != nil {
		return nil, fmt.Errorf("read the instance behind plan %s: %w", planID, err)
	}
	if len(instances) == 0 {
		return nil, nil
	}
	return json.RawMessage(instances[0]), nil
}

func (r *planRepository) Pending(ctx context.Context, tripID string) ([]PendingSolve, error) {
	var rows []struct {
		PlanID     string     `gorm:"column:itinerary_id"`
		TripID     string     `gorm:"column:trip_id"`
		RequestID  *string    `gorm:"column:request_id"`
		DeadlineAt *time.Time `gorm:"column:solve_deadline_at"`
		CreatedAt  time.Time  `gorm:"column:created_at"`
	}
	if err := r.db.WithContext(ctx).Table("itinerary_plans").
		Select("itinerary_id, trip_id, request_id, solve_deadline_at, created_at").
		Where("trip_id = ? AND solve_status = ?", tripID, SolveQueued).
		Order("created_at").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list pending solves: %w", err)
	}
	pending := make([]PendingSolve, 0, len(rows))
	for _, row := range rows {
		entry := PendingSolve{PlanID: row.PlanID, TripID: row.TripID, CreatedAt: row.CreatedAt}
		if row.RequestID != nil {
			entry.RequestID = *row.RequestID
		}
		if row.DeadlineAt != nil {
			entry.DeadlineAt = *row.DeadlineAt
		}
		pending = append(pending, entry)
	}
	return pending, nil
}

func (r *planRepository) SavePlan(ctx context.Context, p SavePlanParams) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Invalidate takes the same lock, so it never misses an alternative that is being written.
		if _, err := lockTripByID(tx, p.TripID); err != nil {
			return err
		}
		if err := tx.Model(&itineraryRow{}).Where("itinerary_id = ?", p.PlanID).Updates(map[string]any{
			"start_date": p.StartDate, "end_date": p.EndDate, "title": nullable(p.Title),
		}).Error; err != nil {
			return fmt.Errorf("update itinerary dates: %w", err)
		}
		if err := tx.Where("itinerary_id = ?", p.PlanID).Delete(&itineraryItemRow{}).Error; err != nil {
			return fmt.Errorf("clear itinerary items: %w", err)
		}
		if err := tx.Where("itinerary_id = ?", p.PlanID).Delete(&itineraryReturnRow{}).Error; err != nil {
			return fmt.Errorf("clear itinerary returns: %w", err)
		}
		if err := insertPlanItems(tx, p); err != nil {
			return err
		}
		notesInput := p.Notes
		if notesInput == nil {
			notesInput = []string{}
		}
		notes, err := json.Marshal(notesInput)
		if err != nil {
			return fmt.Errorf("encode plan notes: %w", err)
		}
		outline, err := encodeOutline(p.Outline)
		if err != nil {
			return err
		}
		if err := tx.Table("itinerary_plans").Where("itinerary_id = ?", p.PlanID).Updates(map[string]any{
			"input_snapshot": p.Instance, "solve_output": p.Output, "notes": notes,
			"party_size": p.People, "lodging_cost": p.LodgingVND, "outline": outline,
		}).Error; err != nil {
			return fmt.Errorf("store plan snapshot: %w", err)
		}
		// The solve leaves `queued` only in this transaction, so a solved row always has
		// its plan; a second replica collecting the same result finds it settled.
		result := tx.Table("itinerary_plans").
			Where("itinerary_id = ? AND solve_status = ?", p.PlanID, SolveQueued).
			Updates(map[string]any{"solve_status": p.SolveStatus, "solve_finished_at": time.Now()})
		if result.Error != nil {
			return fmt.Errorf("settle plan solve: %w", result.Error)
		}
		for _, alternative := range p.Alternatives {
			if err := insertAlternative(tx, alternative); err != nil {
				return err
			}
			// An answer of a solve that was invalidated while queued is as old as its base row.
			if err := tx.Exec(`UPDATE itinerary_plans SET feasibility =
				(SELECT feasibility FROM itinerary_plans WHERE itinerary_id = ?) WHERE itinerary_id = ?`,
				p.PlanID, alternative.PlanID).Error; err != nil {
				return fmt.Errorf("copy plan feasibility: %w", err)
			}
		}
		return nil
	})
}

func (r *planRepository) SaveCopy(ctx context.Context, p SavePlanParams) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(p.MemberIDs) > 0 {
			if err := lockWithMembers(tx, p.TripID, p.MemberIDs); err != nil {
				return err
			}
		}
		for _, plan := range append([]SavePlanParams{p}, p.Alternatives...) {
			if err := insertAlternative(tx, plan); err != nil {
				return err
			}
		}
		return nil
	})
}

// insertAlternative writes a solved plan nobody kept: another answer of a solve, or the copy behind a đề xuất.
func insertAlternative(tx *gorm.DB, p SavePlanParams) error {
	var refID string
	if err := tx.Raw(`INSERT INTO reference_objects DEFAULT VALUES RETURNING ref_id`).Scan(&refID).Error; err != nil {
		return fmt.Errorf("insert alternative reference object: %w", err)
	}
	finished := time.Now()
	itinerary := itineraryRow{ItineraryID: p.PlanID, Type: model.ItineraryTypePlan,
		StartDate: &p.StartDate, EndDate: &p.EndDate, CreatedAt: finished}
	if err := tx.Create(&itinerary).Error; err != nil {
		return fmt.Errorf("insert alternative itinerary: %w", err)
	}
	notesInput := p.Notes
	if notesInput == nil {
		notesInput = []string{}
	}
	notes, err := json.Marshal(notesInput)
	if err != nil {
		return fmt.Errorf("encode alternative plan notes: %w", err)
	}
	outline, err := encodeOutline(p.Outline)
	if err != nil {
		return err
	}
	plan := itineraryPlanRow{
		ItineraryID: p.PlanID, RefID: refID, TripID: p.TripID, RequestID: nullable(p.RequestID),
		Status: model.PlanSuggested, Feasibility: "feasible", InputSnapshot: p.Instance, Notes: notes,
		SolveStatus: SolveSolved, SolveOutput: p.Output, SolveFinishedAt: &finished, Title: nullable(p.Title),
		PartySize: p.People, LodgingCost: p.LodgingVND, Outline: outline,
	}
	if err := tx.Create(&plan).Error; err != nil {
		return fmt.Errorf("insert alternative plan: %w", err)
	}
	return insertPlanItems(tx, p)
}

// encodeOutline is nil, stored as NULL, for a plan without a khung.
func encodeOutline(outline *model.Outline) ([]byte, error) {
	if outline == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(outline)
	if err != nil {
		return nil, fmt.Errorf("encode plan outline: %w", err)
	}
	return encoded, nil
}

func insertPlanItems(tx *gorm.DB, p SavePlanParams) error {
	for _, day := range p.Itinerary {
		for _, item := range day.Items {
			arrive, depart := item.ArriveAt, item.DepartAt
			cost := item.EstCostVND
			row := itineraryItemRow{
				ItineraryID: p.PlanID, DayNo: item.DayNo, SeqNo: item.SeqNo, PlaceID: item.PlaceID,
				ArriveAt: &arrive, DepartAt: &depart, EstCost: &cost,
				HoursUnknown: item.HoursUnknown, FeeUnknown: item.FeeUnknown,
			}
			if leg := item.Travel; leg != nil {
				row.TravelMode, row.Minutes, row.KM = &leg.Mode, &leg.Minutes, &leg.KM
				row.FareLow, row.FareHigh = &leg.FareLowVND, &leg.FareHighVND
			}
			if err := tx.Create(&row).Error; err != nil {
				return fmt.Errorf("insert itinerary item: %w", err)
			}
		}
		if leg := day.Return; leg != nil {
			row := itineraryReturnRow{
				ItineraryID: p.PlanID, DayNo: day.Day, BasePlaceID: day.EndBase, TravelMode: leg.Mode,
				Minutes: leg.Minutes, KM: leg.KM, FareLow: leg.FareLowVND, FareHigh: leg.FareHighVND,
			}
			if err := tx.Create(&row).Error; err != nil {
				return fmt.Errorf("insert itinerary return: %w", err)
			}
		}
	}
	return nil
}

func (r *planRepository) MarkNoPlan(ctx context.Context, planID, reason string, output json.RawMessage) error {
	return r.db.WithContext(ctx).Table("itinerary_plans").
		Where("itinerary_id = ? AND solve_status = ?", planID, SolveQueued).
		Updates(map[string]any{
			"solve_status": SolveNoPlan, "solve_reason": nullable(reason), "solve_output": output,
			"solve_finished_at": time.Now(),
		}).Error
}

func (r *planRepository) MarkFailed(ctx context.Context, planID, reason string) error {
	return r.db.WithContext(ctx).Table("itinerary_plans").
		Where("itinerary_id = ? AND solve_status = ?", planID, SolveQueued).
		Updates(map[string]any{"solve_status": SolveFailed, "solve_reason": nullable(reason), "solve_finished_at": time.Now()}).Error
}

func (r *planRepository) FailExpired(ctx context.Context, now time.Time) (int64, error) {
	result := r.db.WithContext(ctx).Table("itinerary_plans").
		Where("solve_status = ? AND solve_deadline_at < ?", SolveQueued, now).
		Updates(map[string]any{"solve_status": SolveFailed, "solve_reason": "the solver did not answer in time", "solve_finished_at": now})
	if result.Error != nil {
		return 0, fmt.Errorf("fail expired solves: %w", result.Error)
	}
	return result.RowsAffected, nil
}

// visiblePlan is the rule every read of a phương án shares: a plan the solver has not
// finished is not a plan yet, so it is never offered to a member.
const visiblePlan = "itinerary_plans.solve_status = 'solved' AND itinerary_plans.deleted_at IS NULL AND " + notAProposal

// notAProposal hides the copy behind a đề xuất điều chỉnh until it has been a lịch trình in force. A proposal older
// than migration 000013 has no base and no copy: its plan is a real phương án.
const notAProposal = `NOT EXISTS (SELECT 1 FROM adjustments WHERE adjustments.plan_id = itinerary_plans.itinerary_id
	AND adjustments.base_plan_id IS NOT NULL AND adjustments.status <> 'applied')`

// notFromProposal is stricter: such a copy, applied or not, never joins the kept list.
const notFromProposal = `NOT EXISTS (SELECT 1 FROM adjustments WHERE adjustments.plan_id = itinerary_plans.itinerary_id
	AND adjustments.base_plan_id IS NOT NULL)`

const planColumns = `itinerary_plans.itinerary_id, itinerary_plans.trip_id, itinerary_plans.request_id,
	itinerary_plans.kept_by, itinerary_plans.kept_at, itinerary_plans.status::text AS status,
	itinerary_plans.title, itinerary_plans.notes, itinerary_plans.party_size, itinerary_plans.lodging_cost, itinerary_plans.outline, itineraries.start_date, itineraries.end_date, itineraries.created_at,
	travelers.display_name AS kept_by_name, itinerary_plans.feasibility = 'invalidated' AS invalidated,
	EXISTS (SELECT 1 FROM system_requests WHERE system_requests.request_id = itinerary_plans.request_id
		AND system_requests.kind = 'plan_resuggestion') AS for_group`

func (r *planRepository) findPlans(ctx context.Context, condition string, args ...any) ([]model.Plan, error) {
	plans, err := r.findWithoutDays(ctx, condition, args...)
	if err != nil {
		return nil, err
	}
	return plans, r.fillDays(ctx, plans, everyStop)
}

func (r *planRepository) findWithoutDays(ctx context.Context, condition string, args ...any) ([]model.Plan, error) {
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
		Notes       []byte     `gorm:"column:notes"`
		PartySize   int        `gorm:"column:party_size"`
		LodgingCost int64      `gorm:"column:lodging_cost"`
		Outline     []byte     `gorm:"column:outline"`
		Invalidated bool       `gorm:"column:invalidated"`
		ForGroup    bool       `gorm:"column:for_group"`
	}
	err := r.db.WithContext(ctx).Table("itinerary_plans").
		Select(planColumns).
		Joins("JOIN itineraries ON itineraries.itinerary_id = itinerary_plans.itinerary_id").
		Joins("LEFT JOIN travelers ON travelers.user_id = itinerary_plans.kept_by").
		Where(condition, args...).Order("itinerary_plans.kept_at NULLS LAST").Order("itinerary_plans.kept_seq").
		Order("itineraries.created_at").Order("itinerary_plans.itinerary_id").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("read plans: %w", err)
	}
	plans := make([]model.Plan, 0, len(rows))
	for _, row := range rows {
		plan := model.Plan{
			ID: row.ItineraryID, TripID: row.TripID, Status: model.PlanStatus(row.Status),
			CreatedAt: row.CreatedAt, People: row.PartySize, LodgingVND: row.LodgingCost,
			Invalidated: row.Invalidated, ForGroup: row.ForGroup,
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
		if len(row.Notes) > 0 {
			if err := json.Unmarshal(row.Notes, &plan.Notes); err != nil {
				return nil, fmt.Errorf("decode plan notes %s: %w", row.ItineraryID, err)
			}
		}
		if len(row.Outline) > 0 {
			if err := json.Unmarshal(row.Outline, &plan.Outline); err != nil {
				return nil, fmt.Errorf("decode plan outline %s: %w", row.ItineraryID, err)
			}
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
	return plans, nil
}

// Which stops fillDays reads.
const (
	everyStop = "true"
	// changedDayStops are those on the day a đề xuất điều chỉnh changes, or from that day on when it plans the rest again.
	changedDayStops = `EXISTS (SELECT 1 FROM adjustments
		WHERE adjustments.plan_id = itinerary_items.itinerary_id AND (adjustments.day_no = itinerary_items.day_no
			OR (adjustments.day_no < itinerary_items.day_no AND EXISTS (
				SELECT 1 FROM jsonb_array_elements(adjustments.changes) change WHERE change ->> 'kind' = 'replan'))))`
)

// fillDays reads the chosen stops of the given plans, day by day, in one query.
func (r *planRepository) fillDays(ctx context.Context, plans []model.Plan, stops string) error {
	if len(plans) == 0 {
		return nil
	}
	ids := make([]string, 0, len(plans))
	for _, plan := range plans {
		ids = append(ids, plan.ID)
	}
	var items []struct {
		ItineraryID  string     `gorm:"column:itinerary_id"`
		DayNo        int        `gorm:"column:day_no"`
		SeqNo        int        `gorm:"column:seq_no"`
		PlaceID      string     `gorm:"column:place_id"`
		PlaceName    string     `gorm:"column:name"`
		Category     *string    `gorm:"column:category"`
		ArriveAt     *time.Time `gorm:"column:arrive_at"`
		DepartAt     *time.Time `gorm:"column:depart_at"`
		EstCost      *int64     `gorm:"column:est_cost"`
		Lat          float64    `gorm:"column:lat"`
		Lon          float64    `gorm:"column:lon"`
		Contact      *string    `gorm:"column:contact"`
		HoursUnknown bool       `gorm:"column:hours_unknown"`
		FeeUnknown   bool       `gorm:"column:fee_unknown"`
		HoursState   string     `gorm:"column:hours_state"`
		HoursSource  string     `gorm:"column:hours_source"`
		HoursChecked *time.Time `gorm:"column:hours_checked_on"`
		FeeState     string     `gorm:"column:fee_state"`
		FeeSource    string     `gorm:"column:fee_source"`
		FeeChecked   *time.Time `gorm:"column:fee_checked_on"`
		TravelMode   *string    `gorm:"column:travel_mode"`
		Minutes      *float64   `gorm:"column:travel_minutes"`
		KM           *float64   `gorm:"column:travel_km"`
		FareLow      *int64     `gorm:"column:fare_low"`
		FareHigh     *int64     `gorm:"column:fare_high"`
	}
	err := r.db.WithContext(ctx).Table("itinerary_items").
		Select("itinerary_items.itinerary_id, itinerary_items.day_no, itinerary_items.seq_no, itinerary_items.place_id, places.name, places.category, itinerary_items.arrive_at, itinerary_items.depart_at, itinerary_items.est_cost, ST_Y(places.location::geometry) AS lat, ST_X(places.location::geometry) AS lon, places.contact, itinerary_items.hours_unknown, itinerary_items.fee_unknown, places.hours_state, places.hours_source, places.hours_checked_on, places.fee_state, places.fee_source, places.fee_checked_on, itinerary_items.travel_mode, itinerary_items.travel_minutes, itinerary_items.travel_km, itinerary_items.fare_low, itinerary_items.fare_high").
		Joins("JOIN places ON places.place_id = itinerary_items.place_id").
		Where("itinerary_items.itinerary_id IN ? AND "+stops, ids).
		Order("itinerary_items.itinerary_id").Order("itinerary_items.day_no").Order("itinerary_items.seq_no").
		Find(&items).Error
	if err != nil {
		return fmt.Errorf("read itinerary items: %w", err)
	}
	// A chặng back to the hotel is read with every day; groupDays keeps only those of the days asked for.
	var returns []itineraryReturnRow
	if err := r.db.WithContext(ctx).Where("itinerary_id IN ?", ids).Find(&returns).Error; err != nil {
		return fmt.Errorf("read itinerary returns: %w", err)
	}
	returnsOf := map[string][]itineraryReturnRow{}
	for _, back := range returns {
		returnsOf[back.ItineraryID] = append(returnsOf[back.ItineraryID], back)
	}
	byPlan := map[string][]model.ItineraryItem{}
	for _, item := range items {
		entry := model.ItineraryItem{
			DayNo: item.DayNo, SeqNo: item.SeqNo, PlaceID: item.PlaceID, PlaceName: item.PlaceName,
			Lat: item.Lat, Lon: item.Lon, HoursUnknown: item.HoursUnknown, FeeUnknown: item.FeeUnknown,
			HoursFrom: model.NewPlaceFact(item.HoursState, item.HoursSource, item.HoursChecked),
			FeeFrom:   model.NewPlaceFact(item.FeeState, item.FeeSource, item.FeeChecked),
		}
		if item.Contact != nil {
			entry.Phone = *item.Contact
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
		// Rows from before migration 000017 have a mode but no times.
		if item.TravelMode != nil && item.Minutes != nil && item.KM != nil && item.FareLow != nil && item.FareHigh != nil {
			entry.Travel = &model.TravelLeg{Mode: *item.TravelMode, Minutes: *item.Minutes, KM: *item.KM,
				FareLowVND: *item.FareLow, FareHighVND: *item.FareHigh}
		}
		byPlan[item.ItineraryID] = append(byPlan[item.ItineraryID], entry)
	}
	for index := range plans {
		plans[index].Days = groupDays(byPlan[plans[index].ID], returnsOf[plans[index].ID])
		plans[index].TotalCostVND = plans[index].Cost()
	}
	return nil
}

func (r *planRepository) Get(ctx context.Context, planID, tripID string) (model.Plan, error) {
	plans, err := r.findPlans(ctx, "itinerary_plans.itinerary_id = ? AND itinerary_plans.trip_id = ? AND "+visiblePlan,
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
	return r.findPlans(ctx, "itinerary_plans.trip_id = ? AND itinerary_plans.kept_by IS NOT NULL AND "+visiblePlan, tripID)
}

// ownRecentRequests limits to the latest yêu cầu of a trip that one person may look back at: their own and
// those the system made for the whole nhóm.
const ownRecentRequests = `itinerary_plans.request_id IN (SELECT request_id FROM system_requests
	WHERE (sender_id = ? OR kind = 'plan_resuggestion') AND request_id IN (SELECT request_id FROM itinerary_plans
		WHERE trip_id = ? AND ` + visiblePlan + ` AND ` + notFromProposal + `) ORDER BY created_at DESC LIMIT ?)`

func (r *planRepository) ListSuggestedTo(ctx context.Context, tripID, userID string, requests int) ([]model.Plan, error) {
	return r.findPlans(ctx, "itinerary_plans.trip_id = ? AND "+ownRecentRequests+" AND "+visiblePlan+" AND "+notFromProposal,
		tripID, userID, tripID, requests)
}

func (r *planRepository) RecordSuggestion(ctx context.Context, senderID string, planIDs []string, forGroup bool) error {
	visibility, kind := model.RequestVisibilityPrivate, model.RequestKindSuggestion
	if forGroup {
		visibility, kind = model.RequestVisibilityPublic, model.RequestKindResuggestion
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var requestID string
		if err := tx.Raw(`INSERT INTO system_requests (sender_id, visibility, kind, status, itinerary_id, finished_at)
			VALUES (?, ?, ?, ?, ?, now()) RETURNING request_id`, senderID, visibility,
			kind, model.RequestCompleted, planIDs[0]).Scan(&requestID).Error; err != nil {
			return fmt.Errorf("insert suggestion request: %w", err)
		}
		if err := tx.Table("itinerary_plans").Where("itinerary_id IN ?", planIDs).Update("request_id", requestID).Error; err != nil {
			return fmt.Errorf("file plans under their request: %w", err)
		}
		return nil
	})
}

// Invalidate marks the trip's phương án mất hiệu lực when this person had declared a yêu cầu cá nhân, and
// returns the instance of the latest one, or nothing when there is no earlier gợi ý to ask again.
func (r *planRepository) Invalidate(ctx context.Context, tripID, userID string) (*LatestSuggestion, error) {
	var latest *LatestSuggestion
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Chốt takes the same lock, so a plan is never made mất hiệu lực after it became the lịch trình.
		trip, err := lockTripByID(tx, tripID)
		if err != nil || trip.Status != model.TripPlanning {
			return err
		}
		var declared bool
		if err := tx.Raw(`SELECT EXISTS (SELECT 1 FROM personal_requirements
			WHERE user_id = ? AND trip_id = ? AND status = 'confirmed')`, userID, tripID).Scan(&declared).Error; err != nil {
			return fmt.Errorf("read declaration of departed member: %w", err)
		}
		if !declared {
			return nil
		}
		// The answer to a part of a phương án does not say what the whole chuyến đi was asked with.
		var rows []struct {
			Outline  []byte `gorm:"column:outline"`
			Instance []byte `gorm:"column:input_snapshot"`
		}
		if err := tx.Raw(`SELECT itinerary_plans.outline, itinerary_plans.input_snapshot FROM itinerary_plans
			JOIN itineraries ON itineraries.itinerary_id = itinerary_plans.itinerary_id
			WHERE itinerary_plans.trip_id = ? AND `+visiblePlan+` AND (itinerary_plans.outline->'asked'->'suggestion' IS NOT NULL
				OR (itinerary_plans.outline IS NULL AND jsonb_typeof(itinerary_plans.input_snapshot) = 'object'
					AND coalesce(jsonb_typeof(itinerary_plans.input_snapshot->'provenance'->'kept'), 'null') = 'null'))
			ORDER BY itineraries.created_at DESC LIMIT 1`, tripID).Scan(&rows).Error; err != nil {
			return fmt.Errorf("read latest suggestion: %w", err)
		}
		if len(rows) > 0 {
			latest = &LatestSuggestion{Instance: rows[0].Instance}
			if len(rows[0].Outline) > 0 {
				if err := json.Unmarshal(rows[0].Outline, &latest.Outline); err != nil {
					return fmt.Errorf("decode outline of the latest suggestion: %w", err)
				}
			}
		}
		// A solve still queued was asked with this person in it, so it goes too.
		if err := tx.Table("itinerary_plans").Where("trip_id = ? AND deleted_at IS NULL AND "+notFromProposal, tripID).
			Update("feasibility", "invalidated").Error; err != nil {
			return fmt.Errorf("invalidate plans: %w", err)
		}
		return nil
	})
	return latest, err
}

func (r *planRepository) ListByRequest(ctx context.Context, requestID string) ([]model.Plan, error) {
	return r.findPlans(ctx, "itinerary_plans.request_id = ? AND "+visiblePlan, requestID)
}

func (r *planRepository) ListByInstance(ctx context.Context, instanceID string) ([]model.Plan, error) {
	return r.findPlans(ctx, "itinerary_plans.input_snapshot->>'id' = ? AND "+visiblePlan, instanceID)
}

func (r *planRepository) Keep(ctx context.Context, p KeepPlanParams) (string, error) {
	title := p.Title
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Members keeping at once take their numbers one after the other.
		if err := tx.Exec("SELECT 1 FROM trips WHERE trip_id = ? FOR NO KEY UPDATE", p.TripID).Error; err != nil {
			return fmt.Errorf("lock trip %s: %w", p.TripID, err)
		}
		// A deleted plan still holds its number, so that references to it stay valid.
		var number int
		if err := tx.Raw("SELECT coalesce(max(kept_seq), 0) + 1 FROM itinerary_plans WHERE trip_id = ?", p.TripID).
			Scan(&number).Error; err != nil {
			return fmt.Errorf("number kept plan: %w", err)
		}
		if title == "" {
			title = model.DefaultPlanName(number)
		}
		result := tx.Table("itinerary_plans").
			Where("itinerary_id = ? AND trip_id = ? AND kept_by IS NULL AND solve_status = ? AND deleted_at IS NULL AND feasibility = 'feasible' AND "+notFromProposal,
				p.PlanID, p.TripID, SolveSolved).
			Updates(map[string]any{
				"kept_by": p.KeptBy, "kept_at": time.Now(), "status": model.PlanKept,
				"title": title, "kept_seq": number,
			})
		if result.Error != nil {
			return fmt.Errorf("keep plan: %w", result.Error)
		}
		if result.RowsAffected == 1 {
			return nil
		}
		// Nothing moved: the plan is not this trip's, is already kept, or is mất hiệu lực.
		var existing struct {
			TripID      string  `gorm:"column:trip_id"`
			KeptBy      *string `gorm:"column:kept_by"`
			Feasibility string  `gorm:"column:feasibility"`
		}
		if err := tx.Table("itinerary_plans").Select("trip_id, kept_by, feasibility::text AS feasibility").
			Where("itinerary_id = ? AND deleted_at IS NULL AND "+notFromProposal, p.PlanID).Take(&existing).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.ErrPlanNotFound
			}
			return fmt.Errorf("read plan %s: %w", p.PlanID, err)
		}
		if existing.TripID != p.TripID {
			return model.ErrPlanNotFound
		}
		if existing.KeptBy == nil && existing.Feasibility == "invalidated" {
			return model.ErrPlanInvalid
		}
		return model.ErrPlanAlreadyKept
	})
	return title, err
}

func (r *planRepository) Delete(ctx context.Context, p DeletePlanParams) (DeletePlanResult, error) {
	var result DeletePlanResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The nhóm's lock covers chốt and đề xuất điều chỉnh too: locking the plan first could leave both waiting.
		trip, err := lockTripByID(tx, p.TripID)
		if err != nil {
			return err
		}
		var row struct {
			KeptBy string  `gorm:"column:kept_by"`
			Title  *string `gorm:"column:title"`
		}
		err = tx.Table("itinerary_plans").Select("kept_by, title").
			Where("itinerary_id = ? AND trip_id = ? AND kept_by IS NOT NULL AND deleted_at IS NULL", p.PlanID, p.TripID).
			Take(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ErrPlanNotFound
		}
		if err != nil {
			return fmt.Errorf("read plan to delete: %w", err)
		}
		if trip.ScheduleID != nil && *trip.ScheduleID == p.PlanID {
			return model.ErrPlanScheduled
		}
		// After an adjustment the lịch trình in force is a copy, but the plan it was chốt from stays protected.
		var followed int64
		err = tx.Table("adjustments").Where("base_plan_id = ? AND status = ?", p.PlanID, model.AdjustmentApplied).Count(&followed).Error
		if err != nil {
			return fmt.Errorf("read adjustments of plan to delete: %w", err)
		}
		if followed > 0 {
			return model.ErrPlanScheduled
		}
		if !p.CanModerate && row.KeptBy != p.UserID {
			return model.ErrForbidden
		}
		updated := tx.Table("itinerary_plans").
			Where("itinerary_id = ? AND kept_by IS NOT NULL AND deleted_at IS NULL", p.PlanID).
			Update("deleted_at", time.Now())
		if updated.Error != nil {
			return fmt.Errorf("soft-delete plan: %w", updated.Error)
		}
		if updated.RowsAffected != 1 {
			return model.ErrPlanNotFound
		}
		result.KeptBy = row.KeptBy
		if row.Title != nil {
			result.Title = *row.Title
		}
		return nil
	})
	return result, err
}

// groupDays turns the flat item list into display days, each with its chặng back to the hotel.
func groupDays(items []model.ItineraryItem, returns []itineraryReturnRow) []model.PlanDay {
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
	for _, back := range returns {
		if position, ok := index[back.DayNo]; ok {
			days[position].StartBase, days[position].EndBase = back.BasePlaceID, back.BasePlaceID
			days[position].Return = &model.TravelLeg{Mode: back.TravelMode, Minutes: back.Minutes, KM: back.KM,
				FareLowVND: back.FareLow, FareHighVND: back.FareHigh}
		}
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
