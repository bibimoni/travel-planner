package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// PlaceWindow is one opening span of a place, in minutes after midnight; it is the same
// shape `places.opening_hours` holds (seed.Span), spelled here so this layer stays on model.
type PlaceWindow struct {
	OpenMinute  int `json:"open_minute"`
	CloseMinute int `json:"close_minute"`
}

// PlaceRow is one seeded ĐỊA ĐIỂM as the instance builder reads it.
type PlaceRow struct {
	PlaceID      string
	RefID        string
	Name         string
	Category     string
	Lat          float64
	Lon          float64
	CostVND      int64
	VisitMinutes int
	FeeKind      string
	IsBase       bool
	Windows      []PlaceWindow
	OSMTagMap    map[string]any
}

// PlaceRepository reads the places a suggestion may use.
type PlaceRepository interface {
	// List returns every active, verified place, base first.
	List(ctx context.Context) ([]PlaceRow, error)
	// Closed returns those of the given places that stopped operating.
	Closed(ctx context.Context, placeIDs []string) ([]PlaceRow, error)
	// Base returns the place whose ref id is the trip's lodging base.
	Base(ctx context.Context, refID string) (PlaceRow, error)
}

type placeRepository struct {
	db *gorm.DB
}

func NewPlaceRepository(db *gorm.DB) PlaceRepository {
	return &placeRepository{db: db}
}

type placeReadRow struct {
	PlaceID          string  `gorm:"column:place_id"`
	RefID            string  `gorm:"column:ref_id"`
	Name             string  `gorm:"column:name"`
	Category         *string `gorm:"column:category"`
	Lat              float64 `gorm:"column:lat"`
	Lon              float64 `gorm:"column:lon"`
	Cost             *int64  `gorm:"column:cost"`
	VisitDurationMin *int    `gorm:"column:visit_duration_min"`
	OSMTags          []byte  `gorm:"column:osm_tags"`
	OpeningHours     []byte  `gorm:"column:opening_hours"`
}

const placeColumns = `place_id, ref_id, name, category, ST_Y(location::geometry) AS lat,
	ST_X(location::geometry) AS lon, cost, visit_duration_min, osm_tags, opening_hours`

func (r *placeRepository) List(ctx context.Context) ([]PlaceRow, error) {
	return r.find(ctx, "operating_status = 'active'")
}

func (r *placeRepository) Closed(ctx context.Context, placeIDs []string) ([]PlaceRow, error) {
	return r.find(ctx, "operating_status = 'closed' AND place_id IN ?", placeIDs)
}

func (r *placeRepository) find(ctx context.Context, condition string, args ...any) ([]PlaceRow, error) {
	var rows []placeReadRow
	err := r.db.WithContext(ctx).Table("places").Select(placeColumns).
		Where(condition, args...).Order("name").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list places: %w", err)
	}
	places := make([]PlaceRow, 0, len(rows))
	for _, row := range rows {
		place, err := row.toModel()
		if err != nil {
			return nil, err
		}
		places = append(places, place)
	}
	return places, nil
}

func (r *placeRepository) Base(ctx context.Context, refID string) (PlaceRow, error) {
	var row placeReadRow
	err := r.db.WithContext(ctx).Table("places").Select(placeColumns).
		Where("ref_id = ? AND operating_status = 'active'", refID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return PlaceRow{}, fmt.Errorf("base place %s: %w", refID, model.ErrNotFound)
	}
	if err != nil {
		return PlaceRow{}, fmt.Errorf("read base place: %w", err)
	}
	return row.toModel()
}

func (r placeReadRow) toModel() (PlaceRow, error) {
	place := PlaceRow{PlaceID: r.PlaceID, RefID: r.RefID, Name: r.Name, Lat: r.Lat, Lon: r.Lon}
	if r.Category != nil {
		place.Category = *r.Category
	}
	if r.Cost != nil {
		place.CostVND = *r.Cost
	}
	if r.VisitDurationMin != nil {
		place.VisitMinutes = *r.VisitDurationMin
	}
	if len(r.OSMTags) > 0 {
		tags := map[string]any{}
		if err := json.Unmarshal(r.OSMTags, &tags); err != nil {
			return PlaceRow{}, fmt.Errorf("read osm tags of %s: %w", r.Name, err)
		}
		place.OSMTagMap = tags
		place.IsBase, _ = tags["is_base"].(bool)
		place.FeeKind, _ = tags["fee_kind"].(string)
	} else {
		place.OSMTagMap = map[string]any{}
	}
	if place.FeeKind == "" {
		place.FeeKind = "per_person"
	}
	if len(r.OpeningHours) > 0 {
		if err := json.Unmarshal(r.OpeningHours, &place.Windows); err != nil {
			return PlaceRow{}, fmt.Errorf("read opening hours of %s: %w", r.Name, err)
		}
	}
	return place, nil
}

// PreferenceRepository reads each member's YÊU CẦU CÁ NHÂN for a trip, falling back to
// their HỒ SƠ SỞ THÍCH when they declared none.
type PreferenceRepository interface {
	// ForTrip returns one entry per active member of the trip's nhóm.
	ForTrip(ctx context.Context, tripID string) ([]model.PlanMember, error)
}

type preferenceRepository struct {
	db *gorm.DB
}

func NewPreferenceRepository(db *gorm.DB) PreferenceRepository {
	return &preferenceRepository{db: db}
}

func (r *preferenceRepository) ForTrip(ctx context.Context, tripID string) ([]model.PlanMember, error) {
	var members []struct {
		UserID      string           `gorm:"column:user_id"`
		DisplayName string           `gorm:"column:display_name"`
		Role        model.MemberRole `gorm:"column:role"`
	}
	err := r.db.WithContext(ctx).Table("group_members").
		Select("group_members.user_id, travelers.display_name, group_members.role").
		Joins("JOIN trips ON trips.group_id = group_members.group_id").
		Joins("JOIN travelers ON travelers.user_id = group_members.user_id").
		Where("trips.trip_id = ? AND group_members.left_at IS NULL", tripID).
		Order("group_members.joined_at").Find(&members).Error
	if err != nil {
		return nil, fmt.Errorf("list trip members: %w", err)
	}
	plan := make([]model.PlanMember, 0, len(members))
	for _, member := range members {
		entry := model.PlanMember{UserID: member.UserID, DisplayName: member.DisplayName, Role: member.Role}
		// The trip's own declaration wins; a member who made none keeps their profile.
		placeTypes, activities, avoid, pace, err := r.requirement(ctx, member.UserID, tripID)
		if err != nil {
			return nil, err
		}
		if placeTypes == nil && activities == nil && avoid == nil && pace == "" {
			placeTypes, activities, avoid, pace, err = r.profile(ctx, member.UserID)
			if err != nil {
				return nil, err
			}
		}
		entry.PlaceTypes, entry.Activities, entry.Avoid, entry.Pace = placeTypes, activities, avoid, pace
		entry.MustVisit, entry.Preferred, err = r.placeChoices(ctx, member.UserID, tripID)
		if err != nil {
			return nil, err
		}
		plan = append(plan, entry)
	}
	return plan, nil
}

func (r *preferenceRepository) requirement(ctx context.Context, userID, tripID string) (placeTypes, activities, avoid []string, pace string, err error) {
	var row struct {
		TravelPace *string `gorm:"column:travel_pace"`
	}
	err = r.db.WithContext(ctx).Table("personal_requirements").
		Select("travel_pace").Where("user_id = ? AND trip_id = ? AND status = 'confirmed'", userID, tripID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, nil, "", nil
	}
	if err != nil {
		return nil, nil, nil, "", fmt.Errorf("read personal requirement: %w", err)
	}
	if row.TravelPace != nil {
		pace = *row.TravelPace
	}
	placeTypes, err = r.keywords(ctx, "personal_requirement_place_types", "place_type", userID, tripID)
	if err != nil {
		return nil, nil, nil, "", err
	}
	activities, err = r.keywords(ctx, "personal_requirement_activities", "activity", userID, tripID)
	if err != nil {
		return nil, nil, nil, "", err
	}
	avoid, err = r.keywords(ctx, "personal_requirement_avoid_items", "avoid_item", userID, tripID)
	return placeTypes, activities, avoid, pace, err
}

// placeChoices reads required and preferred place ids only from a confirmed trip declaration.
func (r *preferenceRepository) placeChoices(ctx context.Context, userID, tripID string) (required, preferred []string, err error) {
	var rows []struct {
		PlaceID string `gorm:"column:place_id"`
		Level   string `gorm:"column:level"`
	}
	err = r.db.WithContext(ctx).Table("personal_requirement_places").
		Select("personal_requirement_places.place_id, personal_requirement_places.level").
		Joins(`JOIN personal_requirements ON personal_requirements.user_id = personal_requirement_places.user_id
			AND personal_requirements.trip_id = personal_requirement_places.trip_id
			AND personal_requirements.status = 'confirmed'`).
		Where("personal_requirement_places.user_id = ? AND personal_requirement_places.trip_id = ?", userID, tripID).
		Order("personal_requirement_places.place_id").Scan(&rows).Error
	if err != nil {
		return nil, nil, fmt.Errorf("read personal requirement places: %w", err)
	}
	for _, row := range rows {
		switch row.Level {
		case "required":
			required = append(required, row.PlaceID)
		case "preferred":
			preferred = append(preferred, row.PlaceID)
		}
	}
	return required, preferred, nil
}

func (r *preferenceRepository) profile(ctx context.Context, userID string) (placeTypes, activities, avoid []string, pace string, err error) {
	var row struct {
		TravelPace *string `gorm:"column:travel_pace"`
	}
	err = r.db.WithContext(ctx).Table("preference_profiles").Select("travel_pace").
		Where("user_id = ?", userID).Take(&row).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, nil, "", fmt.Errorf("read preference profile: %w", err)
	}
	if row.TravelPace != nil {
		pace = *row.TravelPace
	}
	placeTypes, err = r.keywords(ctx, "preference_place_types", "place_type", userID)
	if err != nil {
		return nil, nil, nil, "", err
	}
	activities, err = r.keywords(ctx, "preference_activities", "activity", userID)
	if err != nil {
		return nil, nil, nil, "", err
	}
	avoid, err = r.keywords(ctx, "preference_avoid_items", "avoid_item", userID)
	return placeTypes, activities, avoid, pace, err
}

// keywords reads one multi-valued keyword table; the columns are fixed names, never input.
func (r *preferenceRepository) keywords(ctx context.Context, table, column, userID string, tripID ...string) ([]string, error) {
	query := r.db.WithContext(ctx).Table(table).Select(column).Where("user_id = ?", userID)
	if len(tripID) > 0 {
		query = query.Where("trip_id = ?", tripID[0])
	}
	var words []string
	if err := query.Order(column).Scan(&words).Error; err != nil {
		return nil, fmt.Errorf("read %s: %w", table, err)
	}
	return words, nil
}
