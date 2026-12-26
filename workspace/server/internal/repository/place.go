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

// PlaceWindow is one opening span of a place, in minutes after midnight.
type PlaceWindow struct {
	OpenMinute  int `json:"open_minute"`
	CloseMinute int `json:"close_minute"`
}

// PlaceActivity is one activity of a place from the Compendium table, with its minutes and origin.
type PlaceActivity struct {
	Code         string
	Minutes      int
	Origin       string
	NearestMatch bool
}

// PlaceRow is one stored ĐỊA ĐIỂM as the instance builder reads it.
type PlaceRow struct {
	PlaceID         string
	RefID           string
	Name            string
	Category        string
	Kind            string
	DestinationID   string
	Province        string
	Lat             float64
	Lon             float64
	CostVND         int64
	FeeState        string
	FeeSource       string
	FeeCheckedOn    *time.Time
	VisitMinutes    int
	FeeKind         string
	IsBase          bool
	Capacity        *int
	HoursState      string
	HoursSource     string
	HoursCheckedOn  *time.Time
	WeekdayWindows  [model.DaysPerWeek][]PlaceWindow
	Activities      []PlaceActivity
	OSMTagMap       map[string]any
	HeldBack        bool
	OperatingStatus string
}

// PlaceRepository reads the places and destinations a suggestion may use.
type PlaceRepository interface {
	// List returns every active place not held back, base first, name order.
	List(ctx context.Context) ([]PlaceRow, error)
	// All returns every place in any state, including held back and closed.
	All(ctx context.Context) ([]PlaceRow, error)
	// ByIDs returns the given places in any state, including held back and closed.
	ByIDs(ctx context.Context, placeIDs []string) ([]PlaceRow, error)
	// Closed returns those of the given places that stopped operating.
	Closed(ctx context.Context, placeIDs []string) ([]PlaceRow, error)
	// DestinationByID returns one điểm đến by id.
	DestinationByID(ctx context.Context, id string) (model.Destination, error)
	// DestinationByName returns one điểm đến by its display name.
	DestinationByName(ctx context.Context, name string) (model.Destination, error)
	// Destinations returns every điểm đến with its hotels.
	Destinations(ctx context.Context) ([]model.Destination, error)
	// ActivityMETs returns every stored Compendium activity's MET by code.
	ActivityMETs(ctx context.Context) (map[string]float64, error)
	// Similarities compares a text's vector with those of the given places, by the same model; a place without one is missing.
	Similarities(ctx context.Context, vector []float64, modelName string, placeIDs []string) (map[string]float64, error)
}

type placeRepository struct {
	db *gorm.DB
}

func NewPlaceRepository(db *gorm.DB) PlaceRepository {
	return &placeRepository{db: db}
}

type placeReadRow struct {
	PlaceID          string     `gorm:"column:place_id"`
	RefID            string     `gorm:"column:ref_id"`
	Name             string     `gorm:"column:name"`
	Category         *string    `gorm:"column:category"`
	Kind             *string    `gorm:"column:kind"`
	DestinationID    *string    `gorm:"column:destination_id"`
	Province         *string    `gorm:"column:province"`
	Lat              float64    `gorm:"column:lat"`
	Lon              float64    `gorm:"column:lon"`
	Cost             *int64     `gorm:"column:cost"`
	VisitDurationMin *int       `gorm:"column:visit_duration_min"`
	FeeState         string     `gorm:"column:fee_state"`
	FeeSource        *string    `gorm:"column:fee_source"`
	FeeCheckedOn     *time.Time `gorm:"column:fee_checked_on"`
	OSMTags          []byte     `gorm:"column:osm_tags"`
	IsBase           bool       `gorm:"column:is_base"`
	Capacity         *int       `gorm:"column:capacity"`
	HoursState       string     `gorm:"column:hours_state"`
	HoursSource      *string    `gorm:"column:hours_source"`
	HoursCheckedOn   *time.Time `gorm:"column:hours_checked_on"`
	HeldBack         bool       `gorm:"column:held_back"`
	OperatingStatus  string     `gorm:"column:operating_status"`
}

const placeColumns = `place_id, ref_id, name, category, kind, destination_id, province,
	ST_Y(location::geometry) AS lat, ST_X(location::geometry) AS lon, cost, visit_duration_min,
	fee_state, fee_source, fee_checked_on, osm_tags, is_base, capacity,
	hours_state, hours_source, hours_checked_on, held_back, operating_status::text AS operating_status`

func (r *placeRepository) List(ctx context.Context) ([]PlaceRow, error) {
	return r.find(ctx, "operating_status = '"+model.PlaceOperatingActive+"' AND held_back = false")
}

func (r *placeRepository) All(ctx context.Context) ([]PlaceRow, error) {
	return r.find(ctx, "TRUE")
}

func (r *placeRepository) ByIDs(ctx context.Context, placeIDs []string) ([]PlaceRow, error) {
	if len(placeIDs) == 0 {
		return []PlaceRow{}, nil
	}
	return r.find(ctx, "place_id IN ?", placeIDs)
}

func (r *placeRepository) Closed(ctx context.Context, placeIDs []string) ([]PlaceRow, error) {
	return r.find(ctx, "operating_status = '"+model.PlaceOperatingClosed+"' AND place_id IN ?", placeIDs)
}

func (r *placeRepository) find(ctx context.Context, condition string, args ...any) ([]PlaceRow, error) {
	var rows []placeReadRow
	err := r.db.WithContext(ctx).Table("places").Select(placeColumns).
		Where(condition, args...).Order("is_base DESC").Order("name").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list places: %w", err)
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.PlaceID)
	}
	activities, err := r.activitiesOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	windows, err := r.windowsOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	places := make([]PlaceRow, 0, len(rows))
	for _, row := range rows {
		place, err := row.toModel(activities[row.PlaceID], windows[row.PlaceID])
		if err != nil {
			return nil, err
		}
		places = append(places, place)
	}
	return places, nil
}

func (r *placeRepository) activitiesOf(ctx context.Context, placeIDs []string) (map[string][]PlaceActivity, error) {
	out := map[string][]PlaceActivity{}
	if len(placeIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		PlaceID      string `gorm:"column:place_id"`
		Code         string `gorm:"column:activity_code"`
		Minutes      int    `gorm:"column:minutes"`
		Origin       string `gorm:"column:origin"`
		NearestMatch bool   `gorm:"column:nearest_match"`
	}
	if err := r.db.WithContext(ctx).Table("place_activities").
		Select("place_id, activity_code, minutes, origin, nearest_match").
		Where("place_id IN ?", placeIDs).Order("place_id, activity_code").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("read place activities: %w", err)
	}
	for _, row := range rows {
		out[row.PlaceID] = append(out[row.PlaceID], PlaceActivity{
			Code: row.Code, Minutes: row.Minutes, Origin: row.Origin, NearestMatch: row.NearestMatch,
		})
	}
	return out, nil
}

func (r *placeRepository) windowsOf(ctx context.Context, placeIDs []string) (map[string][model.DaysPerWeek][]PlaceWindow, error) {
	out := map[string][model.DaysPerWeek][]PlaceWindow{}
	if len(placeIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		PlaceID     string `gorm:"column:place_id"`
		Weekday     int    `gorm:"column:weekday"`
		OpenMinute  int    `gorm:"column:open_minute"`
		CloseMinute int    `gorm:"column:close_minute"`
	}
	if err := r.db.WithContext(ctx).Table("place_opening_windows").
		Select("place_id, weekday, open_minute, close_minute").
		Where("place_id IN ?", placeIDs).Order("place_id, weekday, open_minute, close_minute").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("read place opening windows: %w", err)
	}
	for _, row := range rows {
		if row.Weekday < 0 || row.Weekday >= model.DaysPerWeek {
			continue
		}
		windows := out[row.PlaceID]
		windows[row.Weekday] = append(windows[row.Weekday], PlaceWindow{OpenMinute: row.OpenMinute, CloseMinute: row.CloseMinute})
		out[row.PlaceID] = windows
	}
	return out, nil
}

func (r placeReadRow) toModel(activities []PlaceActivity, windows [model.DaysPerWeek][]PlaceWindow) (PlaceRow, error) {
	place := PlaceRow{
		PlaceID: r.PlaceID, RefID: r.RefID, Name: r.Name, Lat: r.Lat, Lon: r.Lon,
		FeeState: r.FeeState, HoursState: r.HoursState, IsBase: r.IsBase, Capacity: r.Capacity,
		OSMTagMap: map[string]any{}, Activities: activities, WeekdayWindows: windows,
		HeldBack: r.HeldBack, OperatingStatus: r.OperatingStatus,
	}
	if place.FeeState == "" {
		place.FeeState = model.PlaceFactUnknown
	}
	if place.HoursState == "" {
		place.HoursState = model.PlaceFactUnknown
	}
	if r.Category != nil {
		place.Category = *r.Category
	}
	if r.Kind != nil {
		place.Kind = *r.Kind
	}
	if r.DestinationID != nil {
		place.DestinationID = *r.DestinationID
	}
	if r.Province != nil {
		place.Province = *r.Province
	}
	if r.FeeSource != nil {
		place.FeeSource = *r.FeeSource
	}
	if r.HoursSource != nil {
		place.HoursSource = *r.HoursSource
	}
	place.FeeCheckedOn, place.HoursCheckedOn = r.FeeCheckedOn, r.HoursCheckedOn
	if r.Cost != nil {
		place.CostVND = *r.Cost
	}
	for _, activity := range activities {
		place.VisitMinutes += activity.Minutes
	}
	if place.VisitMinutes == 0 && r.VisitDurationMin != nil {
		place.VisitMinutes = *r.VisitDurationMin
	}
	if len(r.OSMTags) > 0 {
		if err := json.Unmarshal(r.OSMTags, &place.OSMTagMap); err != nil {
			return PlaceRow{}, fmt.Errorf("read osm tags of %s: %w", r.Name, err)
		}
	}
	place.FeeKind = model.DefaultFeeKind
	return place, nil
}

func (r *placeRepository) DestinationByID(ctx context.Context, id string) (model.Destination, error) {
	return r.destination(ctx, "destination_id = ?", id)
}

func (r *placeRepository) DestinationByName(ctx context.Context, name string) (model.Destination, error) {
	return r.destination(ctx, "name = ?", name)
}

func (r *placeRepository) Destinations(ctx context.Context) ([]model.Destination, error) {
	var rows []struct {
		DestinationID string  `gorm:"column:destination_id"`
		Name          string  `gorm:"column:name"`
		Province      string  `gorm:"column:province"`
		HotelPlaceID  *string `gorm:"column:hotel_place_id"`
	}
	if err := r.db.WithContext(ctx).Table("destinations").
		Select("destination_id, name, province, hotel_place_id").
		Order("name").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list destinations: %w", err)
	}
	out := make([]model.Destination, 0, len(rows))
	for _, row := range rows {
		dest := model.Destination{ID: row.DestinationID, Name: row.Name, Province: row.Province}
		if row.HotelPlaceID != nil {
			dest.HotelPlaceID = *row.HotelPlaceID
		}
		out = append(out, dest)
	}
	return out, nil
}

func (r *placeRepository) destination(ctx context.Context, condition string, args ...any) (model.Destination, error) {
	var row struct {
		DestinationID string  `gorm:"column:destination_id"`
		Name          string  `gorm:"column:name"`
		Province      string  `gorm:"column:province"`
		HotelPlaceID  *string `gorm:"column:hotel_place_id"`
	}
	err := r.db.WithContext(ctx).Table("destinations").
		Select("destination_id, name, province, hotel_place_id").
		Where(condition, args...).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Destination{}, model.ErrNotFound
	}
	if err != nil {
		return model.Destination{}, fmt.Errorf("read destination: %w", err)
	}
	dest := model.Destination{ID: row.DestinationID, Name: row.Name, Province: row.Province}
	if row.HotelPlaceID != nil {
		dest.HotelPlaceID = *row.HotelPlaceID
	}
	return dest, nil
}

func (r *placeRepository) ActivityMETs(ctx context.Context) (map[string]float64, error) {
	var rows []struct {
		Code string  `gorm:"column:code"`
		MET  float64 `gorm:"column:met"`
	}
	if err := r.db.WithContext(ctx).Table("activities").Select("code, met::float8 AS met").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("read activities: %w", err)
	}
	mets := make(map[string]float64, len(rows))
	for _, row := range rows {
		mets[row.Code] = row.MET
	}
	return mets, nil
}

func (r *placeRepository) Similarities(ctx context.Context, vector []float64, modelName string, placeIDs []string) (map[string]float64, error) {
	encoded, _, err := embeddingVector(vector, modelName)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		PlaceID    string  `gorm:"column:place_id"`
		Similarity float64 `gorm:"column:similarity"`
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT place_id, 1 - (embedding <=> ?::vector) AS similarity FROM places
		WHERE embedding IS NOT NULL AND embedding_model = ? AND place_id IN ?`, encoded, modelName, placeIDs).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("compare place embeddings: %w", err)
	}
	similarities := make(map[string]float64, len(rows))
	for _, row := range rows {
		similarities[row.PlaceID] = row.Similarity
	}
	return similarities, nil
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
