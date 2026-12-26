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
	StartDate      time.Time
	EndDate        time.Time
	CoverURL       string
	DestinationID  string
}

// TripRepository reads and writes the chuyến đi and its planned dates.
type TripRepository interface {
	// SetDates records the days a trip was planned for; a suggestion needs them to give
	// the solver's absolute minutes a real date. model.ErrTripDatesLocked once a phương án is chốt.
	SetDates(ctx context.Context, tripID string, start, end time.Time) error
	// Create stores the group, its conversation, the trip and the creator's leader stint in one transaction.
	Create(ctx context.Context, p CreateTripParams) (model.Trip, error)
	// HasConversation tells whether a stored nhóm owns this Matrix room.
	HasConversation(ctx context.Context, conversationID string) (bool, error)
	// GetByID returns model.ErrNotFound when no trip has this id.
	GetByID(ctx context.Context, id string) (model.Trip, error)
	// IDs lists every chuyến đi, ended and archived included, oldest first.
	IDs(ctx context.Context) ([]string, error)
	// Running lists every chuyến đi that is đang diễn ra and follows a lịch trình, oldest first.
	Running(ctx context.Context) ([]model.Trip, error)
	// List returns the chuyến đi the person is an active member of, newest first, and with includeLeft also those they left.
	List(ctx context.Context, userID string, state model.TripStatus, keyword string, includeLeft bool) ([]model.TripSummary, error)
	// Update writes the draft only if old is still stored and the trip is not archived, else model.ErrTripEditConflict.
	Update(ctx context.Context, old model.Trip, draft model.TripDraft) error
	// SetSchedule makes a kept plan the lịch trình of a trip still being planned, for the person who is Trưởng
	// nhóm at that moment; today is YYYY-MM-DD.
	SetSchedule(ctx context.Context, tripID, planID, userID, today string) (model.Trip, error)
	// StartDue starts every trip whose first day has come and returns how many it started.
	StartDue(ctx context.Context, today string) (int64, error)
	// End moves a non-ended trip to ended and expires its pending đề xuất điều chỉnh.
	End(ctx context.Context, tripID string) error
	// Archive freezes an ended trip.
	Archive(ctx context.Context, tripID string) error
}

type tripRepository struct {
	db *gorm.DB
}

func NewTripRepository(db *gorm.DB) TripRepository {
	return &tripRepository{db: db}
}

func (r *tripRepository) Create(ctx context.Context, p CreateTripParams) (model.Trip, error) {
	var created model.Trip
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		group := groupRow{}
		if err := tx.Create(&group).Error; err != nil {
			return fmt.Errorf("insert group: %w", err)
		}
		conv := conversationRow{ConversationID: p.ConversationID, GroupID: group.GroupID}
		if err := tx.Create(&conv).Error; err != nil {
			return fmt.Errorf("insert conversation: %w", mapErr(err))
		}
		trip := tripRow{GroupID: group.GroupID, Name: p.Name, Description: nullable(p.Description),
			CoverURL: nullable(p.CoverURL), DestinationID: nullable(p.DestinationID)}
		if !p.StartDate.IsZero() {
			trip.StartDate, trip.EndDate = &p.StartDate, &p.EndDate
		}
		if err := tx.Omit("Conversation").Create(&trip).Error; err != nil {
			return fmt.Errorf("insert trip: %w", err)
		}
		if err := addLeaderStint(tx, group.GroupID, p.CreatorID); err != nil {
			return err
		}
		// Read before the commit, so that no failure can follow it.
		var err error
		created, err = (&tripRepository{db: tx}).GetByID(ctx, trip.TripID)
		return err
	})
	if err != nil {
		return model.Trip{}, err
	}
	return created, nil
}

func (r *tripRepository) HasConversation(ctx context.Context, conversationID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("conversations").Where("conversation_id = ?", conversationID).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("look up conversation: %w", err)
	}
	return count > 0, nil
}

func (r *tripRepository) SetDates(ctx context.Context, tripID string, start, end time.Time) error {
	result := r.db.WithContext(ctx).Table("trips").Where("trip_id = ? AND schedule_id IS NULL", tripID).
		Updates(map[string]any{"start_date": start, "end_date": end})
	if result.Error != nil {
		return fmt.Errorf("set trip dates: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		if _, err := r.GetByID(ctx, tripID); err != nil {
			return err
		}
		return model.ErrTripDatesLocked
	}
	return nil
}

// setSchedule runs under the nhóm's lock, as deleting a plan does, so a plan is never both chốt and deleted.
const setSchedule = `WITH plan AS (
		SELECT p.itinerary_id, p.trip_id, i.start_date, i.end_date, i.start_date <= CAST(@today AS date) AS started
		FROM itinerary_plans p JOIN itineraries i ON i.itinerary_id = p.itinerary_id
		WHERE p.itinerary_id = @plan AND p.trip_id = @trip AND p.kept_by IS NOT NULL AND p.deleted_at IS NULL
			AND p.feasibility = 'feasible' AND i.end_date >= CAST(@today AS date))
	UPDATE trips SET schedule_id = plan.itinerary_id, start_date = plan.start_date, end_date = plan.end_date,
		status = CASE WHEN plan.started THEN 'in_progress' ELSE 'not_started' END::trip_status,
		confirmed_at = now(), started_at = CASE WHEN plan.started THEN now() END
	FROM plan WHERE trips.trip_id = plan.trip_id AND trips.status = 'planning'`

func (r *tripRepository) SetSchedule(ctx context.Context, tripID, planID, userID, today string) (model.Trip, error) {
	var trip model.Trip
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockTripAsLeader(ctx, tx, tripID, userID); err != nil {
			return err
		}
		result := tx.Exec(setSchedule, map[string]any{"trip": tripID, "plan": planID, "today": today})
		if result.Error != nil {
			return fmt.Errorf("set schedule of trip %s: %w", tripID, result.Error)
		}
		// Read before the commit, so that no failure can follow it.
		var err error
		trip, err = (&tripRepository{db: tx}).GetByID(ctx, tripID)
		if err != nil || result.RowsAffected == 1 {
			return err
		}
		switch trip.Status {
		case model.TripPlanning:
		case model.TripEnded:
			return model.ErrTripEnded
		default:
			return model.ErrTripFinalized
		}
		var kept []string
		err = tx.Table("itinerary_plans").
			Where("itinerary_id = ? AND trip_id = ? AND kept_by IS NOT NULL AND deleted_at IS NULL", planID, tripID).
			Pluck("feasibility::text", &kept).Error
		switch {
		case err != nil:
			return fmt.Errorf("read plan %s: %w", planID, err)
		case len(kept) == 0:
			return model.ErrPlanNotFound
		case kept[0] != "feasible":
			return model.ErrPlanInvalid
		}
		return model.ErrPlanPast
	})
	return trip, err
}

func (r *tripRepository) StartDue(ctx context.Context, today string) (int64, error) {
	result := r.db.WithContext(ctx).Exec(`UPDATE trips SET status = 'in_progress', started_at = now()
		WHERE status = 'not_started' AND start_date <= CAST(? AS date)`, today)
	if result.Error != nil {
		return 0, fmt.Errorf("start due trips: %w", result.Error)
	}
	return result.RowsAffected, nil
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

func (r *tripRepository) IDs(ctx context.Context) ([]string, error) {
	var ids []string
	if err := r.db.WithContext(ctx).Table("trips").Order("created_at").Order("trip_id").Pluck("trip_id", &ids).Error; err != nil {
		return nil, fmt.Errorf("list trip ids: %w", err)
	}
	return ids, nil
}

func (r *tripRepository) Running(ctx context.Context) ([]model.Trip, error) {
	var rows []tripRow
	err := r.db.WithContext(ctx).Preload("Conversation").Where("status = ? AND schedule_id IS NOT NULL", model.TripInProgress).
		Order("created_at").Order("trip_id").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list running trips: %w", err)
	}
	trips := make([]model.Trip, 0, len(rows))
	for _, row := range rows {
		trips = append(trips, row.toModel())
	}
	return trips, nil
}

func (r *tripRepository) List(ctx context.Context, userID string, state model.TripStatus, keyword string, includeLeft bool) ([]model.TripSummary, error) {
	var rows []struct {
		Trip           tripRow `gorm:"embedded"`
		ConversationID string
		Role           model.MemberRole
		MemberCount    int
		Departed       bool
	}
	query := r.db.WithContext(ctx).Table("trips").
		Select(`trips.*, conversations.conversation_id, me.role, me.left_at IS NOT NULL AS departed,
			(SELECT count(*) FROM group_members m WHERE m.group_id = trips.group_id AND m.left_at IS NULL) AS member_count`).
		Joins(`JOIN (SELECT DISTINCT ON (group_id) group_id, role, left_at FROM group_members
			WHERE user_id = ? AND (left_at IS NULL OR ?) ORDER BY group_id, joined_at DESC) me ON me.group_id = trips.group_id`, userID, includeLeft).
		Joins("JOIN conversations ON conversations.group_id = trips.group_id")
	if state != "" {
		// An archived trip has left everyone's active list; it shows under "ended" or no filter.
		query = query.Where("trips.status = ?", state)
	}
	if keyword != "" {
		query = query.Where("strpos(lower(trips.name), lower(?)) > 0", keyword)
	}
	if err := query.Order("trips.created_at DESC").Order("trips.trip_id").Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("list trips: %w", err)
	}
	trips := make([]model.TripSummary, 0, len(rows))
	for _, row := range rows {
		row.Trip.Conversation.ConversationID = row.ConversationID
		trips = append(trips, model.TripSummary{Trip: row.Trip.toModel(), Role: row.Role, MemberCount: row.MemberCount, Left: row.Departed})
	}
	return trips, nil
}

func (r *tripRepository) Update(ctx context.Context, old model.Trip, draft model.TripDraft) error {
	query := r.db.WithContext(ctx).Table("trips")
	// A chốt can land after the trip was read without changing its days, so new days or another điểm đến check again.
	locks := !draft.StartDate.Equal(old.StartDate) || !draft.EndDate.Equal(old.EndDate) || draft.DestinationID != old.DestinationID
	if locks {
		query = query.Where("schedule_id IS NULL")
	}
	result := query.Where("trip_id = ? AND archived_at IS NULL", old.ID).
		Where("name = ? AND coalesce(description, '') = ? AND coalesce(cover_url, '') = ? AND coalesce(destination_id::text, '') = ?",
			old.Name, old.Description, old.CoverURL, old.DestinationID).
		Where("start_date IS NOT DISTINCT FROM ? AND end_date IS NOT DISTINCT FROM ?", nullableDay(old.StartDate), nullableDay(old.EndDate)).
		Updates(map[string]any{
			"name": draft.Name, "description": nullable(draft.Description), "cover_url": nullable(draft.CoverURL),
			"destination_id": nullable(draft.DestinationID),
			"start_date":     nullableDay(draft.StartDate), "end_date": nullableDay(draft.EndDate),
		})
	if result.Error != nil {
		return fmt.Errorf("update trip: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		if locks {
			current, err := r.GetByID(ctx, old.ID)
			// The chốt itself sets the days.
			current.StartDate, current.EndDate = old.StartDate, old.EndDate
			if err == nil && current.ScheduleID != "" && current.Revision() == old.Revision() {
				return model.ErrTripDatesLocked
			}
		}
		return model.ErrTripEditConflict
	}
	return nil
}

func nullableDay(day time.Time) *time.Time {
	if day.IsZero() {
		return nil
	}
	return &day
}

func (r *tripRepository) End(ctx context.Context, tripID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		trip, err := lockTripByID(tx, tripID)
		if err != nil {
			return err
		}
		if trip.Status == model.TripEnded {
			return model.ErrTripEnded
		}
		err = tx.Table("trips").Where("trip_id = ?", tripID).
			Updates(map[string]any{"status": model.TripEnded, "ended_at": time.Now()}).Error
		if err != nil {
			return fmt.Errorf("end trip: %w", err)
		}
		if err := expirePending(tx, tripID); err != nil {
			return err
		}
		return nil
	})
}

func (r *tripRepository) Archive(ctx context.Context, tripID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		trip, err := lockTripByID(tx, tripID)
		if err != nil {
			return err
		}
		if trip.ArchivedAt != nil {
			return model.ErrTripArchived
		}
		if trip.Status != model.TripEnded {
			return model.ErrTripNotEnded
		}
		if err := tx.Table("trips").Where("trip_id = ?", tripID).Update("archived_at", time.Now()).Error; err != nil {
			return fmt.Errorf("archive trip: %w", err)
		}
		return nil
	})
}

// lockGroup serialises membership, lời mời and state changes of one nhóm, and returns its trip.
func lockGroup(tx *gorm.DB, groupID string) (tripRow, error) {
	if err := tx.Exec("SELECT 1 FROM groups WHERE group_id = ? FOR UPDATE", groupID).Error; err != nil {
		return tripRow{}, fmt.Errorf("lock group: %w", err)
	}
	var trip tripRow
	if err := tx.First(&trip, "group_id = ?", groupID).Error; err != nil {
		return tripRow{}, fmt.Errorf("read group trip: %w", err)
	}
	return trip, nil
}

func lockTripByID(tx *gorm.DB, tripID string) (tripRow, error) {
	var trip tripRow
	if err := tx.First(&trip, "trip_id = ?", tripID).Error; err != nil {
		return tripRow{}, fmt.Errorf("read trip %s: %w", tripID, err)
	}
	return lockGroup(tx, trip.GroupID)
}

// lockTripAsLeader is lockTripByID for what only the person who is Trưởng nhóm at that moment may do.
func lockTripAsLeader(ctx context.Context, tx *gorm.DB, tripID, userID string) (tripRow, error) {
	trip, err := lockTripByID(tx, tripID)
	if err != nil {
		return tripRow{}, err
	}
	role, err := (&memberRepository{db: tx}).Role(ctx, trip.GroupID, userID)
	switch {
	case errors.Is(err, model.ErrNotFound):
		return tripRow{}, model.ErrTripNotFound
	case err != nil:
		return tripRow{}, err
	case role != model.MemberLeader:
		return tripRow{}, model.ErrForbidden
	}
	return trip, nil
}
