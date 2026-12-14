package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type personalRequirementRow struct {
	UserID      string                  `gorm:"column:user_id;type:uuid;primaryKey"`
	TripID      string                  `gorm:"column:trip_id;type:uuid;primaryKey"`
	BudgetMax   *int64                  `gorm:"column:budget_max"`
	Constraints *string                 `gorm:"column:constraints"`
	Condition   *string                 `gorm:"column:condition_text"`
	TravelPace  *string                 `gorm:"column:travel_pace"`
	Status      model.RequirementStatus `gorm:"column:status"`
	ConfirmedAt *time.Time              `gorm:"column:confirmed_at"`
}

func (personalRequirementRow) TableName() string { return "personal_requirements" }

// RequirementRepository persists one owner's declaration for one chuyến đi.
type RequirementRepository interface {
	Get(ctx context.Context, userID, tripID string) (model.PersonalRequirement, error)
	// Save replaces all child rows in the same transaction and reports changed free text.
	Save(ctx context.Context, requirement model.PersonalRequirement) (model.PersonalRequirement, bool, error)
}

type requirementRepository struct{ db *gorm.DB }

func NewRequirementRepository(db *gorm.DB) RequirementRepository {
	return &requirementRepository{db: db}
}

func (r *requirementRepository) Get(ctx context.Context, userID, tripID string) (model.PersonalRequirement, error) {
	var row personalRequirementRow
	err := r.db.WithContext(ctx).First(&row, "user_id = ? AND trip_id = ?", userID, tripID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.PersonalRequirement{}, model.ErrNotFound
	}
	if err != nil {
		return model.PersonalRequirement{}, fmt.Errorf("read personal requirement: %w", err)
	}
	requirement := model.PersonalRequirement{
		UserID: userID, TripID: tripID, Dates: []model.DateRange{}, BudgetMax: row.BudgetMax,
		RequiredPlaceIDs: []string{}, PreferredPlaceIDs: []string{}, SharedFields: []string{},
		PlaceTypes: []string{}, Activities: []string{}, Avoid: []string{}, Status: row.Status, ConfirmedAt: row.ConfirmedAt,
	}
	if row.Constraints != nil {
		requirement.Constraints = *row.Constraints
	}
	if row.Condition != nil {
		requirement.Condition = *row.Condition
	}
	if row.TravelPace != nil {
		requirement.TravelPace = *row.TravelPace
	}
	var dates []struct {
		StartDate time.Time `gorm:"column:start_date"`
		EndDate   time.Time `gorm:"column:end_date"`
	}
	if err := r.db.WithContext(ctx).Table("personal_requirement_date_ranges").
		Select("start_date, end_date").Where("user_id = ? AND trip_id = ?", userID, tripID).
		Order("start_date, end_date").Scan(&dates).Error; err != nil {
		return model.PersonalRequirement{}, fmt.Errorf("read requirement dates: %w", err)
	}
	for _, span := range dates {
		requirement.Dates = append(requirement.Dates, model.DateRange{StartDate: span.StartDate, EndDate: span.EndDate})
	}
	var places []struct {
		PlaceID string `gorm:"column:place_id"`
		Level   string `gorm:"column:level"`
	}
	if err := r.db.WithContext(ctx).Table("personal_requirement_places").
		Select("place_id, level::text AS level").Where("user_id = ? AND trip_id = ?", userID, tripID).
		Order("place_id").Scan(&places).Error; err != nil {
		return model.PersonalRequirement{}, fmt.Errorf("read requirement places: %w", err)
	}
	for _, place := range places {
		if place.Level == "required" {
			requirement.RequiredPlaceIDs = append(requirement.RequiredPlaceIDs, place.PlaceID)
		} else if place.Level == "preferred" {
			requirement.PreferredPlaceIDs = append(requirement.PreferredPlaceIDs, place.PlaceID)
		}
	}
	if err := r.db.WithContext(ctx).Table("personal_requirement_shared_fields").
		Select("field_name").Where("user_id = ? AND trip_id = ?", userID, tripID).Order("field_name").
		Scan(&requirement.SharedFields).Error; err != nil {
		return model.PersonalRequirement{}, fmt.Errorf("read shared requirement fields: %w", err)
	}
	for _, item := range []struct {
		table, column string
		target        *[]string
	}{
		{table: "personal_requirement_place_types", column: "place_type", target: &requirement.PlaceTypes},
		{table: "personal_requirement_activities", column: "activity", target: &requirement.Activities},
		{table: "personal_requirement_avoid_items", column: "avoid_item", target: &requirement.Avoid},
	} {
		words, err := requirementWords(ctx, r.db, item.table, item.column, userID, tripID)
		if err != nil {
			return model.PersonalRequirement{}, err
		}
		*item.target = words
	}
	return requirement, nil
}

func (r *requirementRepository) Save(ctx context.Context, requirement model.PersonalRequirement) (model.PersonalRequirement, bool, error) {
	oldConstraints, oldCondition := "", ""
	row := personalRequirementRow{
		UserID: requirement.UserID, TripID: requirement.TripID, BudgetMax: requirement.BudgetMax,
		Constraints: nullable(requirement.Constraints), Condition: nullable(requirement.Condition),
		TravelPace: nullable(requirement.TravelPace), Status: requirement.Status, ConfirmedAt: requirement.ConfirmedAt,
	}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var old personalRequirementRow
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&old,
			"user_id = ? AND trip_id = ?", requirement.UserID, requirement.TripID).Error
		if err == nil {
			if old.Constraints != nil {
				oldConstraints = *old.Constraints
			}
			if old.Condition != nil {
				oldCondition = *old.Condition
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("lock personal requirement: %w", err)
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "trip_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"budget_max", "constraints", "condition_text", "travel_pace", "status", "confirmed_at"}),
		}).Create(&row).Error; err != nil {
			return fmt.Errorf("save personal requirement: %w", err)
		}
		if err := tx.WithContext(ctx).Exec(`DELETE FROM personal_requirement_date_ranges WHERE user_id = ? AND trip_id = ?`,
			requirement.UserID, requirement.TripID).Error; err != nil {
			return fmt.Errorf("replace requirement dates: %w", err)
		}
		for _, span := range requirement.Dates {
			if err := tx.WithContext(ctx).Exec(`INSERT INTO personal_requirement_date_ranges
				(user_id, trip_id, start_date, end_date) VALUES (?, ?, ?, ?)`,
				requirement.UserID, requirement.TripID, span.StartDate, span.EndDate).Error; err != nil {
				return fmt.Errorf("save requirement date range: %w", err)
			}
		}
		if err := tx.WithContext(ctx).Exec(`DELETE FROM personal_requirement_shared_fields WHERE user_id = ? AND trip_id = ?`,
			requirement.UserID, requirement.TripID).Error; err != nil {
			return fmt.Errorf("replace shared requirement fields: %w", err)
		}
		for _, field := range requirement.SharedFields {
			if err := tx.WithContext(ctx).Exec(`INSERT INTO personal_requirement_shared_fields
				(user_id, trip_id, field_name) VALUES (?, ?, ?)`, requirement.UserID, requirement.TripID, field).Error; err != nil {
				return fmt.Errorf("save shared requirement field: %w", err)
			}
		}
		if err := tx.WithContext(ctx).Exec(`DELETE FROM personal_requirement_places WHERE user_id = ? AND trip_id = ?`,
			requirement.UserID, requirement.TripID).Error; err != nil {
			return fmt.Errorf("replace requirement places: %w", err)
		}
		for _, choice := range []struct {
			level string
			ids   []string
		}{{level: "required", ids: requirement.RequiredPlaceIDs}, {level: "preferred", ids: requirement.PreferredPlaceIDs}} {
			for _, placeID := range choice.ids {
				if err := tx.WithContext(ctx).Exec(`INSERT INTO personal_requirement_places
					(user_id, trip_id, place_id, level) VALUES (?, ?, ?, ?)`,
					requirement.UserID, requirement.TripID, placeID, choice.level).Error; err != nil {
					return fmt.Errorf("save requirement place: %w", err)
				}
			}
		}
		for _, replacement := range []struct {
			table, column string
			words         []string
		}{
			{table: "personal_requirement_place_types", column: "place_type", words: requirement.PlaceTypes},
			{table: "personal_requirement_activities", column: "activity", words: requirement.Activities},
			{table: "personal_requirement_avoid_items", column: "avoid_item", words: requirement.Avoid},
		} {
			if err := replaceRequirementWords(ctx, tx, replacement.table, replacement.column,
				requirement.UserID, requirement.TripID, replacement.words); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return model.PersonalRequirement{}, false, err
	}
	saved, err := r.Get(ctx, requirement.UserID, requirement.TripID)
	changed := oldConstraints != requirement.Constraints || oldCondition != requirement.Condition
	return saved, changed, err
}

func requirementWords(ctx context.Context, db *gorm.DB, table, column, userID, tripID string) ([]string, error) {
	words := []string{}
	if err := db.WithContext(ctx).Table(table).Select(column).Where("user_id = ? AND trip_id = ?", userID, tripID).
		Order(column).Scan(&words).Error; err != nil {
		return nil, fmt.Errorf("read %s: %w", table, err)
	}
	return words, nil
}

// Only the three fixed requirement tables above reach this helper; their names are never input.
func replaceRequirementWords(ctx context.Context, tx *gorm.DB, table, column, userID, tripID string, words []string) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE user_id = ? AND trip_id = ?", table)
	if err := tx.WithContext(ctx).Exec(query, userID, tripID).Error; err != nil {
		return fmt.Errorf("clear %s: %w", table, err)
	}
	for _, word := range words {
		query = fmt.Sprintf("INSERT INTO %s (user_id, trip_id, %s) VALUES (?, ?, ?)", table, column)
		if err := tx.WithContext(ctx).Exec(query, userID, tripID, word).Error; err != nil {
			return fmt.Errorf("save %s: %w", table, err)
		}
	}
	return nil
}
