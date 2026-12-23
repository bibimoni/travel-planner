// Package seed imports the place catalog: the 2024 Adult Compendium activity table, the
// three-city OpenStreetMap place set and its hidden-back review queue.
//
// Without Apply it only lists what it would add, change, remove or hold back. With Apply
// it writes in one transaction. A value a person confirmed is never overwritten.
package seed

import (
	"context"
	"crypto/sha1"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// Span is one opening window in minutes after midnight.
type Span struct {
	OpenMinute  int `json:"open_minute"`
	CloseMinute int `json:"close_minute"`
}

// Activity is one row of the 2024 Adult Compendium.
type Activity struct {
	Code        string
	Heading     string
	MET         float64
	Estimated   bool
	Description string
}

// ActivityChoice is one activity assigned to a place, before origin is attached.
type ActivityChoice struct {
	Code         string `json:"code"`
	Minutes      int    `json:"minutes"`
	NearestMatch bool   `json:"nearest_match"`
}

// Destination is one ĐIỂM ĐẾN in the seed file.
type Destination struct {
	Name       string `json:"name"`
	Province   string `json:"province"`
	HotelOSMID string `json:"hotel_osm_id"`
	HotelRefID string `json:"-"`
}

// HoursFact is the opening-hours block of one place in the seed file.
type HoursFact struct {
	State     string                    `json:"state"`
	Source    string                    `json:"source"`
	CheckedOn string                    `json:"checked_on"`
	Weekdays  map[string][][2]string    `json:"weekdays"`
	Spans     [model.DaysPerWeek][]Span `json:"-"`
}

// FeeFact is the fee block of one place in the seed file; amount is in VND.
type FeeFact struct {
	State     string `json:"state"`
	Source    string `json:"source"`
	CheckedOn string `json:"checked_on"`
	AmountVND *int64 `json:"amount_vnd"`
}

// Place is one place record read from the seed file.
type Place struct {
	RefID           string
	OSMType         string
	OSMID           int64
	OSMKey          string
	Name            string
	Category        string
	Kind            string
	Destination     string
	Province        string
	Wikidata        string
	Wikipedia       string
	Website         string
	Lat             float64
	Lon             float64
	IsBase          bool
	HeldBack        bool
	HoldBackReason  string
	OperatingStatus string
	Hours           HoursFact
	Fee             FeeFact
	OSMTags         map[string]string
}

// Provenance is copied into the import report; it documents where the facts came from.
type Provenance struct {
	Source        string `json:"source"`
	Snapshot      string `json:"snapshot"`
	License       string `json:"license"`
	LicenseURL    string `json:"license_url"`
	PreparedFacts string `json:"prepared_facts"`
}

// State is the whole seed file plus its AI activity picks.
type State struct {
	Provenance   Provenance
	Destinations []Destination
	Places       []Place
	Hotels       []Place
	AIActivities map[string][]ActivityChoice
}

type seedDocument struct {
	Schema       string        `json:"schema"`
	Provenance   Provenance    `json:"provenance"`
	Destinations []Destination `json:"destinations"`
	Places       []rawPlace    `json:"places"`
	Hotels       []rawHotel    `json:"hotels"`
}

type rawPlace struct {
	OSMID           string            `json:"osm_id"`
	Name            string            `json:"name"`
	Lat             float64           `json:"lat"`
	Lon             float64           `json:"lon"`
	Destination     string            `json:"destination"`
	Province        string            `json:"province"`
	Category        string            `json:"category"`
	Kind            string            `json:"kind"`
	Wikidata        string            `json:"wikidata"`
	Wikipedia       string            `json:"wikipedia"`
	Website         string            `json:"website"`
	OSMTags         map[string]string `json:"osm_tags"`
	HoldBackReason  string            `json:"hold_back_reason"`
	Hours           HoursFact         `json:"hours"`
	Fee             FeeFact           `json:"fee"`
	OperatingStatus string            `json:"operating_status,omitempty"`
}

type rawHotel struct {
	OSMID       string  `json:"osm_id"`
	Name        string  `json:"name"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	Destination string  `json:"destination"`
	Province    string  `json:"province"`
	Kind        string  `json:"kind"`
}

type aiFile struct {
	Places map[string][]ActivityChoice `json:"places"`
}

// placeRefID derives the row's stable uuid from its OSM id, so re-importing updates the
// same place instead of adding a twin (places.ref_id is UNIQUE).
func placeRefID(osmType string, osmID int64) string {
	sum := sha1.Sum([]byte(fmt.Sprintf("osm:%s/%d", osmType, osmID)))
	sum[6] = sum[6]&0x0f | 0x50
	sum[8] = sum[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

// Read loads places.json and ai-activities.json from dir and validates their shapes.
func Read(dir string) (State, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "places.json"))
	if err != nil {
		return State{}, fmt.Errorf("read places.json: %w", err)
	}
	var document seedDocument
	if err := json.Unmarshal(raw, &document); err != nil {
		return State{}, fmt.Errorf("parse places.json: %w", err)
	}
	if document.Schema == "" || document.Provenance.License == "" {
		return State{}, errors.New("places.json has no schema or license block")
	}
	state := State{Provenance: document.Provenance, Destinations: document.Destinations,
		AIActivities: map[string][]ActivityChoice{}}
	for index := range state.Destinations {
		refID, err := osmRef(state.Destinations[index].HotelOSMID)
		if err != nil {
			return State{}, fmt.Errorf("destination %s: %w", state.Destinations[index].Name, err)
		}
		state.Destinations[index].HotelRefID = refID
	}
	seenOSM := map[string]bool{}
	convert := func(raw rawPlace, base bool) (Place, error) {
		place, err := buildPlace(raw, base)
		if err != nil {
			return Place{}, err
		}
		if seenOSM[place.OSMKey] {
			return Place{}, fmt.Errorf("duplicate osm id %s", place.OSMKey)
		}
		seenOSM[place.OSMKey] = true
		return place, nil
	}
	for _, item := range document.Places {
		place, err := convert(item, false)
		if err != nil {
			return State{}, err
		}
		state.Places = append(state.Places, place)
	}
	for _, hotel := range document.Hotels {
		place, err := convert(rawPlace{
			OSMID: hotel.OSMID, Name: hotel.Name, Lat: hotel.Lat, Lon: hotel.Lon,
			Destination: hotel.Destination, Province: hotel.Province, Kind: hotel.Kind,
		}, true)
		if err != nil {
			return State{}, err
		}
		state.Hotels = append(state.Hotels, place)
	}
	knownDestination := map[string]bool{}
	for _, destination := range state.Destinations {
		knownDestination[destination.Name] = true
	}
	for _, place := range append(append([]Place(nil), state.Places...), state.Hotels...) {
		if !knownDestination[place.Destination] {
			return State{}, fmt.Errorf("place %s names unknown destination %q", place.Name, place.Destination)
		}
	}
	aiRaw, err := os.ReadFile(filepath.Join(dir, "ai-activities.json"))
	if err != nil {
		return State{}, fmt.Errorf("read ai-activities.json: %w", err)
	}
	var ai aiFile
	if err := json.Unmarshal(aiRaw, &ai); err != nil {
		return State{}, fmt.Errorf("parse ai-activities.json: %w", err)
	}
	if ai.Places != nil {
		state.AIActivities = ai.Places
	}
	return state, nil
}

func osmRef(full string) (string, error) {
	osmType, osmID, err := parseOSMID(full)
	if err != nil {
		return "", err
	}
	return placeRefID(osmType, osmID), nil
}

func parseOSMID(full string) (string, int64, error) {
	osmType, rawID, ok := strings.Cut(full, "/")
	if !ok || osmType == "" {
		return "", 0, fmt.Errorf("osm id %q is not type/id", full)
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id == 0 {
		return "", 0, fmt.Errorf("osm id %q has a bad numeric id", full)
	}
	return osmType, id, nil
}

func buildPlace(raw rawPlace, base bool) (Place, error) {
	osmType, osmID, err := parseOSMID(raw.OSMID)
	if err != nil {
		return Place{}, err
	}
	if strings.TrimSpace(raw.Name) == "" {
		return Place{}, fmt.Errorf("place %s has no name", raw.OSMID)
	}
	if raw.Hours.State == "" {
		raw.Hours.State = model.PlaceFactUnknown
	}
	if raw.Fee.State == "" {
		raw.Fee.State = model.PlaceFactUnknown
	}
	if raw.OperatingStatus == "" {
		raw.OperatingStatus = model.PlaceOperatingActive
	}
	if raw.OperatingStatus != model.PlaceOperatingActive && raw.OperatingStatus != model.PlaceOperatingClosed {
		return Place{}, fmt.Errorf("place %s has unknown operating_status %q", raw.Name, raw.OperatingStatus)
	}
	if base && raw.OperatingStatus != model.PlaceOperatingActive {
		return Place{}, fmt.Errorf("base place %s must be active", raw.Name)
	}
	if base && strings.TrimSpace(raw.HoldBackReason) != "" {
		return Place{}, fmt.Errorf("base place %s cannot be held back", raw.Name)
	}
	place := Place{
		RefID: placeRefID(osmType, osmID), OSMType: osmType, OSMID: osmID, OSMKey: raw.OSMID,
		Name: raw.Name, Category: raw.Category, Kind: raw.Kind,
		Destination: raw.Destination, Province: raw.Province,
		Wikidata: raw.Wikidata, Wikipedia: raw.Wikipedia, Website: raw.Website,
		Lat: raw.Lat, Lon: raw.Lon, IsBase: base, OperatingStatus: raw.OperatingStatus,
		HoldBackReason: strings.TrimSpace(raw.HoldBackReason),
		Hours:          raw.Hours, Fee: raw.Fee, OSMTags: map[string]string{},
	}
	if !base {
		for key, value := range raw.OSMTags {
			if key != "" && value != "" {
				place.OSMTags[key] = value
			}
		}
	}
	if raw.Wikidata != "" {
		place.OSMTags["wikidata"] = raw.Wikidata
	}
	if raw.Wikipedia != "" {
		place.OSMTags["wikipedia"] = raw.Wikipedia
	}
	if raw.Website != "" {
		place.OSMTags["website"] = raw.Website
	}
	if err := validateFact("hours", raw.Name, raw.Hours.State, raw.Hours.Source, raw.Hours.CheckedOn,
		raw.Hours.State != model.PlaceFactUnknown); err != nil {
		return Place{}, err
	}
	if len(raw.Hours.Weekdays) > 0 {
		spans, err := parseWeekdays(raw.Hours.Weekdays)
		if err != nil {
			return Place{}, fmt.Errorf("place %s hours: %w", raw.Name, err)
		}
		place.Hours.Spans = spans
	}
	if raw.Hours.State != model.PlaceFactUnknown {
		anyWindow := false
		for weekday := 0; weekday < model.DaysPerWeek; weekday++ {
			anyWindow = anyWindow || len(place.Hours.Spans[weekday]) > 0
		}
		if !anyWindow {
			return Place{}, fmt.Errorf("place %s %s hours need at least one weekday window", raw.Name, raw.Hours.State)
		}
	}
	feeKnown := raw.Fee.State != model.PlaceFactUnknown
	if err := validateFact("fee", raw.Name, raw.Fee.State, raw.Fee.Source, raw.Fee.CheckedOn, feeKnown); err != nil {
		return Place{}, err
	}
	if feeKnown && raw.Fee.AmountVND == nil {
		return Place{}, fmt.Errorf("place %s has a %s fee without amount_vnd", raw.Name, raw.Fee.State)
	}
	if raw.Fee.AmountVND != nil && *raw.Fee.AmountVND < 0 {
		return Place{}, fmt.Errorf("place %s has a negative fee", raw.Name)
	}
	if !base {
		place.HeldBack = place.HoldBackReason != "" || needsHoldBack(place)
	}
	return place, nil
}

func validateFact(kind, name, state, source, checkedOn string, known bool) error {
	switch state {
	case model.PlaceFactUnknown, model.PlaceFactOSM, model.PlaceFactPrepared, model.PlaceFactConfirmed:
	default:
		return fmt.Errorf("place %s has unknown %s state %q", name, kind, state)
	}
	if known && strings.TrimSpace(source) == "" {
		return fmt.Errorf("place %s %s state %s needs a source", name, kind, state)
	}
	if strings.TrimSpace(source) != "" || checkedOn != "" {
		if strings.TrimSpace(source) == "" || checkedOn == "" {
			return fmt.Errorf("place %s %s needs source and checked_on together", name, kind)
		}
		if _, err := time.Parse(time.DateOnly, checkedOn); err != nil {
			return fmt.Errorf("place %s %s checked_on must be YYYY-MM-DD: %w", name, kind, err)
		}
	}
	return nil
}

func parseWeekdays(raw map[string][][2]string) ([model.DaysPerWeek][]Span, error) {
	var out [model.DaysPerWeek][]Span
	indexByName := map[string]int{"mon": 0, "tue": 1, "wed": 2, "thu": 3, "fri": 4, "sat": 5, "sun": 6}
	for key, windows := range raw {
		index, ok := indexByName[strings.ToLower(key)]
		if !ok {
			parsed, err := strconv.Atoi(key)
			if err != nil || parsed < 0 || parsed > 6 {
				return out, fmt.Errorf("bad weekday %q", key)
			}
			index = parsed
		}
		for _, span := range windows {
			open, err := parseClock(span[0])
			if err != nil {
				return out, err
			}
			close, err := parseClock(span[1])
			if err != nil {
				return out, err
			}
			if open >= close {
				return out, fmt.Errorf("window %s-%s does not open before it closes", span[0], span[1])
			}
			out[index] = append(out[index], Span{OpenMinute: open, CloseMinute: close})
		}
		sort.Slice(out[index], func(a, b int) bool { return out[index][a].OpenMinute < out[index][b].OpenMinute })
	}
	return out, nil
}

func parseClock(value string) (int, error) {
	hours, minutes, ok := strings.Cut(strings.TrimSpace(value), ":")
	if !ok {
		return 0, fmt.Errorf("time %q is not HH:MM", value)
	}
	h, errH := strconv.Atoi(hours)
	m, errM := strconv.Atoi(minutes)
	if errH != nil || errM != nil || h < 0 || h > 24 || m < 0 || m > 59 || (h == 24 && m != 0) {
		return 0, fmt.Errorf("time %q is not HH:MM", value)
	}
	return h*60 + m, nil
}

// needsHoldBack applies rule 3: a place needs a proper name and a source link (wikidata,
// wikipedia, its official website or a prepared official fact source) before it can enter
// a plan or search.
func needsHoldBack(place Place) bool {
	hasSource := place.Wikidata != "" || place.Wikipedia != "" || place.Website != "" ||
		strings.TrimSpace(place.Hours.Source) != "" || strings.TrimSpace(place.Fee.Source) != ""
	words := strings.Fields(place.Name)
	hasUpper := false
	for _, r := range place.Name {
		if unicode.IsUpper(r) {
			hasUpper = true
			break
		}
	}
	properName := len(words) >= 2 && hasUpper
	return !hasSource || !properName
}

// ReadActivities parses the 2024 Adult Compendium CSV, keeping every row unchanged.
func ReadActivities(path string) ([]Activity, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open activity table: %w", err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = 5
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read activity table: %w", err)
	}
	if len(rows) < 2 || strings.Join(rows[0], ",") != "code,heading,met,estimated,description" {
		return nil, errors.New("activity table has an unexpected header")
	}
	activities := make([]Activity, 0, len(rows)-1)
	seen := map[string]bool{}
	for line, row := range rows[1:] {
		code := row[0]
		if len(code) != 5 || strings.Trim(code, "0123456789") != "" {
			return nil, fmt.Errorf("activity table line %d: bad code %q", line+2, code)
		}
		if seen[code] {
			return nil, fmt.Errorf("activity table line %d: duplicate code %s", line+2, code)
		}
		seen[code] = true
		met, err := strconv.ParseFloat(row[2], 64)
		if err != nil || met <= 0 {
			return nil, fmt.Errorf("activity table line %d: bad MET %q", line+2, row[2])
		}
		estimated, err := strconv.ParseBool(row[3])
		if err != nil {
			return nil, fmt.Errorf("activity table line %d: bad estimated %q", line+2, row[3])
		}
		activities = append(activities, Activity{
			Code: code, Heading: row[1], MET: met, Estimated: estimated, Description: row[4],
		})
	}
	return activities, nil
}

// ImportOptions carries what the import needs beyond the source files.
type ImportOptions struct {
	Apply                     bool
	ActivityRules             []config.PlaceActivityRule
	LegacyDestinationRadiusKM float64
}

// Report is what an import (preview or applied) would do or did.
type Report struct {
	Applied           bool
	ActivitiesLoaded  int
	Added             []string
	Changed           []string
	Removed           []string
	HeldBack          []string
	MissingActivities []string
	Unassigned        []string
	NoVisitTime       []string
	UnreadableHours   []string
	KeptPersonValues  []string
	Failed            []string
}

type existingPlace struct {
	PlaceID            string                    `gorm:"column:place_id"`
	RefID              string                    `gorm:"column:ref_id"`
	Name               string                    `gorm:"column:name"`
	Category           *string                   `gorm:"column:category"`
	Kind               *string                   `gorm:"column:kind"`
	DestinationID      *string                   `gorm:"column:destination_id"`
	Province           *string                   `gorm:"column:province"`
	VisitDurationMin   *int                      `gorm:"column:visit_duration_min"`
	Lat                float64                   `gorm:"column:lat"`
	Lon                float64                   `gorm:"column:lon"`
	Cost               *int64                    `gorm:"column:cost"`
	FeeState           string                    `gorm:"column:fee_state"`
	FeeSource          *string                   `gorm:"column:fee_source"`
	FeeCheckedOn       *time.Time                `gorm:"column:fee_checked_on"`
	Website            *string                   `gorm:"column:website"`
	OSMTags            []byte                    `gorm:"column:osm_tags"`
	IsBase             bool                      `gorm:"column:is_base"`
	HeldBack           bool                      `gorm:"column:held_back"`
	HoursState         string                    `gorm:"column:hours_state"`
	HoursSource        *string                   `gorm:"column:hours_source"`
	HoursCheckedOn     *time.Time                `gorm:"column:hours_checked_on"`
	SeedImported       bool                      `gorm:"column:seed_imported"`
	OperatingStatus    string                    `gorm:"column:operating_status"`
	VerificationStatus string                    `gorm:"column:verification_status"`
	Activities         []placeActivityValue      `gorm:"-"`
	Windows            [model.DaysPerWeek][]Span `gorm:"-"`
}

// Importer writes the place catalog.
type Importer struct {
	db       *gorm.DB
	onCommit []func(context.Context, string)
}

func NewImporter(db *gorm.DB, onCommit ...func(context.Context, string)) *Importer {
	return &Importer{db: db, onCommit: onCommit}
}

const (
	snapshotEntityPlace       = "place"
	snapshotEntityDestination = "destination"
)

type placeActivityValue struct {
	Code         string `json:"code"`
	Minutes      int    `json:"minutes"`
	Origin       string `json:"origin"`
	NearestMatch bool   `json:"nearest_match"`
}

// placeImportValues is the set of place fields the import writes. The snapshot stores these
// values so the next import can tell an untouched value from one a person changed.
type placeImportValues struct {
	Name               string                    `json:"name"`
	Category           string                    `json:"category"`
	Kind               string                    `json:"kind"`
	DestinationID      string                    `json:"destination_id"`
	Province           string                    `json:"province"`
	Lat                float64                   `json:"lat"`
	Lon                float64                   `json:"lon"`
	Website            string                    `json:"website"`
	OSMTags            json.RawMessage           `json:"osm_tags"`
	Cost               *int64                    `json:"cost"`
	FeeState           string                    `json:"fee_state"`
	FeeSource          string                    `json:"fee_source"`
	FeeCheckedOn       string                    `json:"fee_checked_on"`
	IsBase             bool                      `json:"is_base"`
	HeldBack           bool                      `json:"held_back"`
	SeedImported       bool                      `json:"seed_imported"`
	VerificationStatus string                    `json:"verification_status"`
	OperatingStatus    string                    `json:"operating_status"`
	HoursState         string                    `json:"hours_state"`
	HoursSource        string                    `json:"hours_source"`
	HoursCheckedOn     string                    `json:"hours_checked_on"`
	Windows            [model.DaysPerWeek][]Span `json:"windows"`
	Activities         []placeActivityValue      `json:"activities"`
}

type destinationImportValues struct {
	Province     string `json:"province"`
	HotelPlaceID string `json:"hotel_place_id"`
}

type importSnapshot struct {
	Values  map[string]json.RawMessage `json:"values"`
	Person  []string                   `json:"person,omitempty"`
	Invalid bool                       `json:"-"`
}

func (s importSnapshot) personOwns(key string) bool {
	for _, owned := range s.Person {
		if owned == key {
			return true
		}
	}
	return false
}

func cloneSnapshot(snapshot importSnapshot) importSnapshot {
	next := importSnapshot{Values: make(map[string]json.RawMessage, len(snapshot.Values))}
	for key, value := range snapshot.Values {
		next.Values[key] = append(json.RawMessage(nil), value...)
	}
	next.Person = append([]string(nil), snapshot.Person...)
	return next
}

func loadImportSnapshots(tx *gorm.DB, ctx context.Context, entity string) (map[string]importSnapshot, error) {
	var rows []struct {
		EntityID string `gorm:"column:entity_id"`
		Values   []byte `gorm:"column:values"`
	}
	if err := tx.WithContext(ctx).Table("import_snapshots").
		Select("entity_id, values").Where("entity = ?", entity).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("read %s snapshots: %w", entity, err)
	}
	out := make(map[string]importSnapshot, len(rows))
	for _, row := range rows {
		var snapshot importSnapshot
		if err := json.Unmarshal(row.Values, &snapshot); err != nil {
			out[row.EntityID] = importSnapshot{Invalid: true}
			continue
		}
		if snapshot.Values == nil {
			snapshot.Values = map[string]json.RawMessage{}
		}
		out[row.EntityID] = snapshot
	}
	return out, nil
}

func saveImportSnapshot(tx *gorm.DB, ctx context.Context, entity, entityID string, snapshot importSnapshot) error {
	if snapshot.Values == nil {
		snapshot.Values = map[string]json.RawMessage{}
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("encode %s snapshot %s: %w", entity, entityID, err)
	}
	if err := tx.WithContext(ctx).Exec(`INSERT INTO import_snapshots (entity, entity_id, values)
		VALUES (?, ?, ?::jsonb)
		ON CONFLICT (entity, entity_id) DO UPDATE SET values = EXCLUDED.values`,
		entity, entityID, string(raw)).Error; err != nil {
		return fmt.Errorf("write %s snapshot %s: %w", entity, entityID, err)
	}
	return nil
}

func snapshotFields(value any) (map[string]json.RawMessage, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// bootstrapPlaceSnapshot records a row that predates import snapshots as import-owned, so
// newer source data still corrects it. Only a place a person already closed stays person-owned:
// no import wrote that status and reopening it would undo the person's edit.
func bootstrapPlaceSnapshot(existing existingPlace) (importSnapshot, error) {
	fields, err := snapshotFields(placeValuesFromExisting(existing))
	if err != nil {
		return importSnapshot{}, err
	}
	snapshot := importSnapshot{Values: fields}
	if existing.OperatingStatus == model.PlaceOperatingClosed {
		snapshot.Person = []string{"operating_status"}
	}
	return snapshot, nil
}

// Facts span several columns, so ownership is decided per group: if a person changed any
// member, the whole group stays as the person left it.
var placeImportGroups = [][]string{
	{"name"}, {"category"}, {"kind"}, {"destination_id"}, {"province"},
	{"lat", "lon"}, {"website"}, {"osm_tags"},
	{"cost", "fee_state", "fee_source", "fee_checked_on"},
	{"is_base"}, {"held_back", "verification_status"}, {"seed_imported"}, {"operating_status"},
	{"hours_state", "hours_source", "hours_checked_on", "windows"},
	{"activities"},
}

// mergeImportValues is the one ownership rule: a field group marked person-owned or changed
// away from the last imported snapshot belongs to the person and is kept whole; every other
// group takes the new imported value. A confirmed hours/fee state always belongs to the
// person. keptOut lists the fields where newer source data was kept out.
func mergeImportValues(current, desired any, snapshot importSnapshot, groups [][]string) (map[string]json.RawMessage, importSnapshot, []string, error) {
	currentFields, err := snapshotFields(current)
	if err != nil {
		return nil, importSnapshot{}, nil, err
	}
	desiredFields, err := snapshotFields(desired)
	if err != nil {
		return nil, importSnapshot{}, nil, err
	}
	next := cloneSnapshot(snapshot)
	effective := make(map[string]json.RawMessage, len(desiredFields))
	keptOut := []string{}
	processed := make(map[string]bool, len(desiredFields))
	mergeGroup := func(group []string) {
		personOwned := false
		for _, key := range group {
			if _, ok := desiredFields[key]; !ok {
				continue
			}
			if snapshot.personOwns(key) || ((key == "hours_state" || key == "fee_state") && rawIsString(currentFields[key], model.PlaceFactConfirmed)) {
				personOwned = true
				break
			}
			previous, ok := snapshot.Values[key]
			if !ok || normalizedJSON(currentFields[key]) != normalizedJSON(previous) {
				personOwned = true
				break
			}
		}
		for _, key := range group {
			desiredValue, ok := desiredFields[key]
			if !ok || processed[key] {
				continue
			}
			processed[key] = true
			if personOwned {
				effective[key] = currentFields[key]
				if normalizedJSON(currentFields[key]) != normalizedJSON(desiredValue) {
					keptOut = append(keptOut, key)
				}
				continue
			}
			effective[key] = desiredValue
			next.Values[key] = append(json.RawMessage(nil), desiredValue...)
		}
	}
	for _, group := range groups {
		mergeGroup(group)
	}
	for key := range desiredFields {
		if !processed[key] {
			mergeGroup([]string{key})
		}
	}
	sort.Strings(keptOut)
	return effective, next, keptOut, nil
}

func rawIsString(raw json.RawMessage, want string) bool {
	var value string
	return json.Unmarshal(raw, &value) == nil && value == want
}

func decodeSnapshot(fields map[string]json.RawMessage, target any) error {
	raw, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, target)
}

func placeValuesFromExisting(existing existingPlace) placeImportValues {
	osm := existing.OSMTags
	if len(osm) == 0 {
		osm = []byte("{}")
	}
	activities := append([]placeActivityValue(nil), existing.Activities...)
	return placeImportValues{
		Name: existing.Name, Category: deref(existing.Category), Kind: deref(existing.Kind),
		DestinationID: deref(existing.DestinationID), Province: deref(existing.Province),
		Lat: existing.Lat, Lon: existing.Lon, Website: deref(existing.Website), OSMTags: append(json.RawMessage(nil), osm...),
		Cost: existing.Cost, FeeState: existing.FeeState, FeeSource: deref(existing.FeeSource),
		FeeCheckedOn: formatDate(existing.FeeCheckedOn), IsBase: existing.IsBase, HeldBack: existing.HeldBack,
		SeedImported: existing.SeedImported, VerificationStatus: existing.VerificationStatus,
		OperatingStatus: existing.OperatingStatus, HoursState: existing.HoursState,
		HoursSource: deref(existing.HoursSource), HoursCheckedOn: formatDate(existing.HoursCheckedOn),
		Windows: existing.Windows, Activities: activities,
	}
}

func desiredImportValues(place Place, activities []placeActivityValue, destinationID string) (placeImportValues, error) {
	tags, err := json.Marshal(place.OSMTags)
	if err != nil {
		return placeImportValues{}, fmt.Errorf("encode osm tags of %s: %w", place.Name, err)
	}
	heldBack := place.HeldBack
	verification := model.PlaceVerificationUnverified
	if place.IsBase || !heldBack {
		verification = model.PlaceVerificationVerified
	}
	if place.IsBase {
		heldBack = false
	}
	operating := place.OperatingStatus
	if operating == "" {
		operating = model.PlaceOperatingActive
	}
	var cost *int64
	if place.Fee.State != model.PlaceFactUnknown && place.Fee.AmountVND != nil {
		amount := *place.Fee.AmountVND
		cost = &amount
	}
	return placeImportValues{
		Name: place.Name, Category: place.Category, Kind: place.Kind,
		DestinationID: destinationID, Province: place.Province, Lat: place.Lat, Lon: place.Lon,
		Website: place.Website, OSMTags: tags, Cost: cost,
		FeeState: place.Fee.State, FeeSource: place.Fee.Source, FeeCheckedOn: place.Fee.CheckedOn,
		IsBase: place.IsBase, HeldBack: heldBack, SeedImported: true,
		VerificationStatus: verification, OperatingStatus: operating,
		HoursState: place.Hours.State, HoursSource: place.Hours.Source, HoursCheckedOn: place.Hours.CheckedOn,
		Windows: place.Hours.Spans, Activities: activities,
	}, nil
}

func sameImportFields(current, effective map[string]json.RawMessage) bool {
	if len(current) != len(effective) {
		return false
	}
	for key, value := range current {
		if normalizedJSON(value) != normalizedJSON(effective[key]) {
			return false
		}
	}
	return true
}

func snapshotNeedsSave(previous, next importSnapshot) bool {
	if len(next.Values) != len(previous.Values) || len(next.Person) != len(previous.Person) {
		return true
	}
	for key, value := range next.Values {
		if normalizedJSON(value) != normalizedJSON(previous.Values[key]) {
			return true
		}
	}
	for index := range next.Person {
		if next.Person[index] != previous.Person[index] {
			return true
		}
	}
	return false
}

// withSavepoint keeps one bad row from aborting the whole import transaction.
func withSavepoint(tx *gorm.DB, name string, run func() error) error {
	if err := tx.Exec("SAVEPOINT " + name).Error; err != nil {
		return err
	}
	if err := run(); err != nil {
		if rollbackErr := tx.Exec("ROLLBACK TO SAVEPOINT " + name).Error; rollbackErr != nil {
			return fmt.Errorf("%w (rollback failed: %v)", err, rollbackErr)
		}
		if releaseErr := tx.Exec("RELEASE SAVEPOINT " + name).Error; releaseErr != nil {
			return fmt.Errorf("%w (release savepoint: %v)", err, releaseErr)
		}
		return err
	}
	return tx.Exec("RELEASE SAVEPOINT " + name).Error
}

func distanceKM(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKM = 6371.0088
	toRad := func(v float64) float64 { return v * math.Pi / 180 }
	dLat, dLon := toRad(lat2-lat1), toRad(lon2-lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadiusKM * math.Asin(math.Sqrt(a))
}

func (i *Importer) Import(ctx context.Context, state State, activities []Activity, opts ImportOptions) (Report, error) {
	report := Report{Applied: opts.Apply}
	if err := validateActivityFile(activities); err != nil {
		return report, err
	}
	var changedIDs []string
	err := i.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Exec("SELECT pg_advisory_xact_lock(hashtextextended('harmotrek-place-import', 0))").Error; err != nil {
			return fmt.Errorf("lock place import: %w", err)
		}
		if err := ensureActivities(tx, ctx, activities, opts.Apply, &report); err != nil {
			return err
		}
		unreadable, err := loadUnreadableHours(tx, ctx)
		if err != nil {
			return err
		}
		report.UnreadableHours = unreadable
		destinationIDs, err := ensureDestinations(tx, ctx, state, opts.Apply, &report)
		if err != nil {
			return err
		}
		existingByRef, err := loadExisting(tx, ctx)
		if err != nil {
			return err
		}
		placeSnapshots, err := loadImportSnapshots(tx, ctx, snapshotEntityPlace)
		if err != nil {
			return err
		}
		all := make([]Place, 0, len(state.Places)+len(state.Hotels))
		all = append(all, state.Places...)
		all = append(all, state.Hotels...)
		desiredRefs := map[string]bool{}
		placeIDsByRef := map[string]string{}
		for _, place := range all {
			desiredRefs[place.RefID] = true
		}
		for ref, existing := range existingByRef {
			placeIDsByRef[ref] = existing.PlaceID
		}
		for index, place := range all {
			existing, exists := existingByRef[place.RefID]
			desiredActivities, missing, err := resolveActivities(place, state, activities, opts.ActivityRules)
			if err != nil {
				return err
			}
			noVisitTime := false
			if missing {
				report.MissingActivities = append(report.MissingActivities, place.Name)
				duration := 0
				if exists && existing.VisitDurationMin != nil {
					duration = *existing.VisitDurationMin
				}
				if !place.IsBase && duration <= 0 {
					report.NoVisitTime = append(report.NoVisitTime, place.Name)
					noVisitTime = true
				}
			}
			if noVisitTime && !exists {
				continue
			}
			desiredDestinationID := destinationIDs[place.Destination]
			if opts.Apply && place.Destination != "" && desiredDestinationID == "" {
				if exists {
					desiredDestinationID = deref(existing.DestinationID)
				} else {
					report.Failed = append(report.Failed, place.Name+": destination "+place.Destination+" unavailable")
					continue
				}
			}
			desired, err := desiredImportValues(place, desiredActivities, desiredDestinationID)
			if err != nil {
				return err
			}
			if !exists {
				if opts.Apply {
					var placeID string
					err := withSavepoint(tx, fmt.Sprintf("place_insert_%d", index), func() error {
						inserted, err := insertPlace(tx, ctx, place.RefID, desired)
						if err != nil {
							return err
						}
						fields, err := snapshotFields(desired)
						if err != nil {
							return fmt.Errorf("encode new place snapshot %s: %w", place.Name, err)
						}
						snapshot := importSnapshot{Values: fields}
						if err := saveImportSnapshot(tx, ctx, snapshotEntityPlace, inserted, snapshot); err != nil {
							return err
						}
						placeID = inserted
						changedIDs = append(changedIDs, inserted)
						return nil
					})
					if err != nil {
						report.Failed = append(report.Failed, place.Name+": "+err.Error())
						continue
					}
					placeIDsByRef[place.RefID] = placeID
				}
				if place.HeldBack {
					report.HeldBack = append(report.HeldBack, place.Name)
				}
				report.Added = append(report.Added, place.Name)
				continue
			}
			fresh, found, err := loadExistingByRef(tx, ctx, place.RefID)
			if err != nil {
				return err
			}
			if !found {
				continue
			}
			existing = fresh
			snapshot, hasSnapshot := placeSnapshots[existing.PlaceID]
			if hasSnapshot && snapshot.Invalid {
				report.Failed = append(report.Failed, place.Name+": invalid snapshot")
				continue
			}
			if !hasSnapshot {
				snapshot, err = bootstrapPlaceSnapshot(existing)
				if err != nil {
					return fmt.Errorf("bootstrap place snapshot %s: %w", place.Name, err)
				}
			}
			current := placeValuesFromExisting(existing)
			currentFields, err := snapshotFields(current)
			if err != nil {
				return fmt.Errorf("encode current place %s: %w", place.Name, err)
			}
			effectiveFields, nextSnapshot, keptOut, err := mergeImportValues(current, desired, snapshot, placeImportGroups)
			if err != nil {
				return fmt.Errorf("merge place %s: %w", place.Name, err)
			}
			for _, field := range keptOut {
				report.KeptPersonValues = append(report.KeptPersonValues, place.Name+": "+field)
			}
			if sameImportFields(currentFields, effectiveFields) {
				if opts.Apply && (!hasSnapshot || snapshotNeedsSave(snapshot, nextSnapshot)) {
					err := withSavepoint(tx, fmt.Sprintf("place_snapshot_%d", index), func() error {
						return saveImportSnapshot(tx, ctx, snapshotEntityPlace, existing.PlaceID, nextSnapshot)
					})
					if err != nil {
						report.Failed = append(report.Failed, place.Name+": write snapshot: "+err.Error())
						continue
					}
				}
				if place.HeldBack {
					report.HeldBack = append(report.HeldBack, place.Name)
				}
				continue
			}
			var merged placeImportValues
			if err := decodeSnapshot(effectiveFields, &merged); err != nil {
				return fmt.Errorf("decode merged place %s: %w", place.Name, err)
			}
			if opts.Apply {
				var placeID string
				err := withSavepoint(tx, fmt.Sprintf("place_update_%d", index), func() error {
					updated, err := updatePlace(tx, ctx, existing, merged)
					if err != nil {
						return err
					}
					if err := saveImportSnapshot(tx, ctx, snapshotEntityPlace, updated, nextSnapshot); err != nil {
						return err
					}
					placeID = updated
					changedIDs = append(changedIDs, updated)
					return nil
				})
				if err != nil {
					report.Failed = append(report.Failed, place.Name+": "+err.Error())
					continue
				}
				placeIDsByRef[place.RefID] = placeID
			}
			if place.HeldBack {
				report.HeldBack = append(report.HeldBack, place.Name)
			}
			report.Changed = append(report.Changed, place.Name)
		}
		if err := reconcileDestinations(tx, ctx, state, destinationIDs, placeIDsByRef, &report, opts.Apply); err != nil {
			return err
		}
		unassigned, err := assignLegacyDestinations(tx, ctx, all, destinationIDs, opts, &report)
		if err != nil {
			return err
		}
		report.Unassigned = unassigned
		var removable []existingPlace
		hadSnapshots := len(placeSnapshots) > 0
		for _, loaded := range existingByRef {
			if !loaded.SeedImported || desiredRefs[loaded.RefID] {
				continue
			}
			existing, found, err := loadExistingByRef(tx, ctx, loaded.RefID)
			if err != nil {
				return err
			}
			if !found || existing.OperatingStatus != model.PlaceOperatingActive {
				continue
			}
			snapshot, hasSnapshot := placeSnapshots[existing.PlaceID]
			if !hasSnapshot {
				if hadSnapshots {
					report.Failed = append(report.Failed, existing.Name+": missing snapshot")
					continue
				}
				snapshot, err = bootstrapPlaceSnapshot(existing)
				if err != nil {
					return fmt.Errorf("bootstrap place snapshot %s: %w", existing.Name, err)
				}
				placeSnapshots[existing.PlaceID] = snapshot
			}
			if snapshot.Invalid {
				report.Failed = append(report.Failed, existing.Name+": invalid snapshot")
				continue
			}
			previous, ok := snapshot.Values["operating_status"]
			if !ok {
				report.Failed = append(report.Failed, existing.Name+": missing operating_status snapshot")
				continue
			}
			currentRaw, err := json.Marshal(existing.OperatingStatus)
			if err != nil {
				return fmt.Errorf("encode status of %s: %w", existing.Name, err)
			}
			if snapshot.personOwns("operating_status") || normalizedJSON(currentRaw) != normalizedJSON(previous) {
				continue // a person changed the status; keep it
			}
			removable = append(removable, existing)
		}
		sort.Slice(removable, func(a, b int) bool { return removable[a].Name < removable[b].Name })
		for index, existing := range removable {
			if opts.Apply {
				err := withSavepoint(tx, fmt.Sprintf("place_remove_%d", index), func() error {
					if err := tx.Exec(`UPDATE places SET operating_status = ?::operating_status, updated_at = now() WHERE place_id = ?`,
						model.PlaceOperatingClosed, existing.PlaceID).Error; err != nil {
						return fmt.Errorf("close removed place %s: %w", existing.Name, err)
					}
					next := cloneSnapshot(placeSnapshots[existing.PlaceID])
					raw, err := json.Marshal(model.PlaceOperatingClosed)
					if err != nil {
						return fmt.Errorf("encode closed status of %s: %w", existing.Name, err)
					}
					next.Values["operating_status"] = raw
					return saveImportSnapshot(tx, ctx, snapshotEntityPlace, existing.PlaceID, next)
				})
				if err != nil {
					report.Failed = append(report.Failed, existing.Name+": "+err.Error())
					continue
				}
			}
			report.Removed = append(report.Removed, existing.Name)
		}
		return nil
	})
	if err != nil {
		return report, err
	}
	if opts.Apply {
		for _, placeID := range changedIDs {
			for _, hook := range i.onCommit {
				hook(ctx, placeID)
			}
		}
	}
	return report, nil
}

func reconcileDestinations(tx *gorm.DB, ctx context.Context, state State, destinationIDs, placeIDsByRef map[string]string, report *Report, apply bool) error {
	snapshots, err := loadImportSnapshots(tx, ctx, snapshotEntityDestination)
	if err != nil {
		return err
	}
	for index, destination := range state.Destinations {
		destinationID := destinationIDs[destination.Name]
		if destinationID == "" {
			continue
		}
		var current struct {
			Province     string  `gorm:"column:province"`
			HotelPlaceID *string `gorm:"column:hotel_place_id"`
		}
		if err := tx.WithContext(ctx).Raw(`SELECT province, hotel_place_id FROM destinations
			WHERE destination_id = ? FOR UPDATE`, destinationID).Scan(&current).Error; err != nil {
			return fmt.Errorf("read destination %s: %w", destination.Name, err)
		}
		existing := destinationImportValues{Province: current.Province, HotelPlaceID: deref(current.HotelPlaceID)}
		desired := destinationImportValues{Province: destination.Province}
		if destination.HotelRefID == "" {
			desired.HotelPlaceID = ""
		} else if hotelID := placeIDsByRef[destination.HotelRefID]; hotelID != "" {
			desired.HotelPlaceID = hotelID
		} else {
			hotelInCatalog := false
			for _, hotel := range state.Hotels {
				if hotel.RefID == destination.HotelRefID {
					hotelInCatalog = true
					break
				}
			}
			if hotelInCatalog {
				desired.HotelPlaceID = existing.HotelPlaceID
			} else {
				report.Failed = append(report.Failed, destination.Name+" (điểm đến): hotel "+destination.HotelRefID+" is not in the catalog")
				desired.HotelPlaceID = existing.HotelPlaceID
			}
		}
		snapshot, hasSnapshot := snapshots[destinationID]
		if hasSnapshot && snapshot.Invalid {
			report.Failed = append(report.Failed, destination.Name+" (điểm đến): invalid snapshot")
			continue
		}
		if !hasSnapshot {
			fields, err := snapshotFields(existing)
			if err != nil {
				return fmt.Errorf("bootstrap destination snapshot %s: %w", destination.Name, err)
			}
			snapshot = importSnapshot{Values: fields}
		}
		effectiveFields, next, keptOut, err := mergeImportValues(existing, desired, snapshot, nil)
		if err != nil {
			return fmt.Errorf("merge destination %s: %w", destination.Name, err)
		}
		for _, field := range keptOut {
			report.KeptPersonValues = append(report.KeptPersonValues, destination.Name+" (điểm đến): "+field)
		}
		var effective destinationImportValues
		if err := decodeSnapshot(effectiveFields, &effective); err != nil {
			return fmt.Errorf("decode destination %s: %w", destination.Name, err)
		}
		if apply {
			err := withSavepoint(tx, fmt.Sprintf("destination_update_%d", index), func() error {
				if effective != existing {
					if err := tx.WithContext(ctx).Exec(`UPDATE destinations SET province = ?, hotel_place_id = NULLIF(?, '')::uuid
						WHERE destination_id = ?`, effective.Province, effective.HotelPlaceID, destinationID).Error; err != nil {
						return fmt.Errorf("update destination %s: %w", destination.Name, err)
					}
				}
				if !hasSnapshot || snapshotNeedsSave(snapshot, next) {
					return saveImportSnapshot(tx, ctx, snapshotEntityDestination, destinationID, next)
				}
				return nil
			})
			if err != nil {
				report.Failed = append(report.Failed, destination.Name+" (điểm đến): "+err.Error())
				continue
			}
		}
	}
	return nil
}

// assignLegacyDestinations gives person-entered places without a destination the nearest
// điểm đến within the configured radius; the rest are listed in the import report.
func assignLegacyDestinations(tx *gorm.DB, ctx context.Context, catalog []Place, destinationIDs map[string]string, opts ImportOptions, report *Report) ([]string, error) {
	type center struct {
		name, id string
		lat, lon float64
	}
	sums := map[string]struct {
		lat, lon float64
		count    int
	}{}
	for _, place := range catalog {
		if place.Destination == "" {
			continue
		}
		current := sums[place.Destination]
		current.lat += place.Lat
		current.lon += place.Lon
		current.count++
		sums[place.Destination] = current
	}
	centers := make([]center, 0, len(sums))
	for name, sum := range sums {
		if sum.count > 0 {
			centers = append(centers, center{name: name, id: destinationIDs[name],
				lat: sum.lat / float64(sum.count), lon: sum.lon / float64(sum.count)})
		}
	}
	sort.Slice(centers, func(a, b int) bool { return centers[a].name < centers[b].name })
	var personPlaces []struct {
		PlaceID string  `gorm:"column:place_id"`
		Name    string  `gorm:"column:name"`
		Lat     float64 `gorm:"column:lat"`
		Lon     float64 `gorm:"column:lon"`
	}
	if err := tx.WithContext(ctx).Raw(`SELECT place_id, name, ST_Y(location::geometry) AS lat, ST_X(location::geometry) AS lon
		FROM places WHERE seed_imported = false AND destination_id IS NULL ORDER BY name FOR UPDATE`).Scan(&personPlaces).Error; err != nil {
		return nil, fmt.Errorf("read person places without destination: %w", err)
	}
	snapshots, err := loadImportSnapshots(tx, ctx, snapshotEntityPlace)
	if err != nil {
		return nil, err
	}
	unassigned := []string{}
	nullDestination := json.RawMessage("null")
	for index, place := range personPlaces {
		snapshot := snapshots[place.PlaceID]
		if snapshot.Invalid {
			report.Failed = append(report.Failed, place.Name+": invalid snapshot")
			continue
		}
		if previous, ok := snapshot.Values["destination_id"]; ok &&
			normalizedJSON(previous) != normalizedJSON(nullDestination) {
			unassigned = append(unassigned, place.Name)
			continue // a person cleared a destination the import had assigned
		}
		bestName, bestID, bestDistance := "", "", 0.0
		if opts.LegacyDestinationRadiusKM > 0 {
			for _, candidate := range centers {
				distance := distanceKM(place.Lat, place.Lon, candidate.lat, candidate.lon)
				if bestName == "" || distance < bestDistance {
					bestName, bestID, bestDistance = candidate.name, candidate.id, distance
				}
			}
		}
		if bestName == "" || bestDistance > opts.LegacyDestinationRadiusKM || (opts.Apply && bestID == "") {
			unassigned = append(unassigned, place.Name)
			continue
		}
		if opts.Apply {
			err := withSavepoint(tx, fmt.Sprintf("place_legacy_destination_%d", index), func() error {
				if err := tx.WithContext(ctx).Exec(`UPDATE places SET destination_id = ?, updated_at = now() WHERE place_id = ?`,
					bestID, place.PlaceID).Error; err != nil {
					return fmt.Errorf("assign destination to %s: %w", place.Name, err)
				}
				next := cloneSnapshot(snapshot)
				raw, err := json.Marshal(bestID)
				if err != nil {
					return fmt.Errorf("encode destination of %s: %w", place.Name, err)
				}
				next.Values["destination_id"] = raw
				return saveImportSnapshot(tx, ctx, snapshotEntityPlace, place.PlaceID, next)
			})
			if err != nil {
				report.Failed = append(report.Failed, place.Name+": "+err.Error())
				continue
			}
		}
	}
	return unassigned, nil
}
func loadUnreadableHours(tx *gorm.DB, ctx context.Context) ([]string, error) {
	var rows []struct {
		Name   string `gorm:"column:name"`
		Reason string `gorm:"column:reason"`
	}
	if err := tx.WithContext(ctx).Raw(`SELECT p.name, h.reason FROM legacy_unreadable_hours h
		JOIN places p ON p.place_id = h.place_id ORDER BY p.name, h.reason`).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("read legacy unreadable hours: %w", err)
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Name+": "+row.Reason)
	}
	return out, nil
}

func validateActivityFile(activities []Activity) error {
	if len(activities) == 0 {
		return errors.New("activity table is empty")
	}
	seen := map[string]bool{}
	for _, activity := range activities {
		if len(activity.Code) != 5 || strings.Trim(activity.Code, "0123456789") != "" || activity.MET <= 0 {
			return fmt.Errorf("activity %q is unusable", activity.Code)
		}
		if seen[activity.Code] {
			return fmt.Errorf("activity code %s appears twice", activity.Code)
		}
		seen[activity.Code] = true
	}
	return nil
}

// ensureActivities loads the whole table on an empty database; once loaded, every row
// must match the file exactly or the import stops before touching places.
func ensureActivities(tx *gorm.DB, ctx context.Context, activities []Activity, apply bool, report *Report) error {
	var count int64
	if err := tx.WithContext(ctx).Table("activities").Count(&count).Error; err != nil {
		return fmt.Errorf("count activities: %w", err)
	}
	if count == 0 {
		report.ActivitiesLoaded = len(activities)
		if !apply {
			return nil
		}
		for _, activity := range activities {
			if err := tx.WithContext(ctx).Exec(`INSERT INTO activities (code, heading, met, estimated, description)
				VALUES (?, ?, ?, ?, ?)`, activity.Code, activity.Heading, activity.MET, activity.Estimated, activity.Description).Error; err != nil {
				return fmt.Errorf("insert activity %s: %w", activity.Code, err)
			}
		}
		return nil
	}
	var rows []struct {
		Code        string  `gorm:"column:code"`
		Heading     string  `gorm:"column:heading"`
		MET         float64 `gorm:"column:met"`
		Estimated   bool    `gorm:"column:estimated"`
		Description string  `gorm:"column:description"`
	}
	if err := tx.WithContext(ctx).Table("activities").
		Select("code, heading, met::float8 AS met, estimated, description").Find(&rows).Error; err != nil {
		return fmt.Errorf("read activities: %w", err)
	}
	fileByCode := make(map[string]Activity, len(activities))
	for _, activity := range activities {
		fileByCode[activity.Code] = activity
	}
	if len(rows) != len(activities) {
		return fmt.Errorf("activity table in the database has %d rows, the file has %d", len(rows), len(activities))
	}
	for _, row := range rows {
		want, ok := fileByCode[row.Code]
		if !ok {
			return fmt.Errorf("activity code %s is in the database but not in the file", row.Code)
		}
		if row.Heading != want.Heading || row.MET != want.MET || row.Estimated != want.Estimated || row.Description != want.Description {
			return fmt.Errorf("activity code %s in the database differs from the file", row.Code)
		}
	}
	return nil
}

func ensureDestinations(tx *gorm.DB, ctx context.Context, state State, apply bool, report *Report) (map[string]string, error) {
	ids := map[string]string{}
	for index, destination := range state.Destinations {
		var row struct {
			DestinationID string `gorm:"column:destination_id"`
		}
		err := tx.WithContext(ctx).Table("destinations").Select("destination_id").
			Where("name = ?", destination.Name).Take(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if !apply {
				continue
			}
			err = withSavepoint(tx, fmt.Sprintf("destination_insert_%d", index), func() error {
				if err := tx.WithContext(ctx).Exec(`INSERT INTO destinations (name, province) VALUES (?, ?)`,
					destination.Name, destination.Province).Error; err != nil {
					return fmt.Errorf("insert destination %s: %w", destination.Name, err)
				}
				return tx.WithContext(ctx).Table("destinations").Select("destination_id").
					Where("name = ?", destination.Name).Take(&row).Error
			})
			if err != nil {
				report.Failed = append(report.Failed, destination.Name+" (điểm đến): "+err.Error())
				continue
			}
		} else if err != nil {
			return nil, fmt.Errorf("read destination %s: %w", destination.Name, err)
		}
		ids[destination.Name] = row.DestinationID
	}
	return ids, nil
}

func loadExisting(tx *gorm.DB, ctx context.Context) (map[string]existingPlace, error) {
	var rows []existingPlace
	if err := tx.WithContext(ctx).Raw(`SELECT p.place_id, p.ref_id, p.name, p.category, p.kind, p.destination_id,
			p.province, ST_Y(p.location::geometry) AS lat, ST_X(p.location::geometry) AS lon,
			p.cost, p.fee_state, p.fee_source, p.fee_checked_on, p.website, p.osm_tags, p.is_base, p.held_back,
			p.visit_duration_min, p.hours_state, p.hours_source, p.hours_checked_on, p.seed_imported,
			p.operating_status::text AS operating_status, p.verification_status::text AS verification_status
		FROM places p`).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("read existing places: %w", err)
	}
	out := make(map[string]existingPlace, len(rows))
	ids := make([]string, 0, len(rows))
	for _, place := range rows {
		ids = append(ids, place.PlaceID)
		out[place.RefID] = place
	}
	var activityRows []struct {
		PlaceID      string `gorm:"column:place_id"`
		Code         string `gorm:"column:activity_code"`
		Minutes      int    `gorm:"column:minutes"`
		Origin       string `gorm:"column:origin"`
		NearestMatch bool   `gorm:"column:nearest_match"`
	}
	if len(ids) > 0 {
		if err := tx.WithContext(ctx).Table("place_activities").
			Select("place_id, activity_code, minutes, origin, nearest_match").
			Where("place_id IN ?", ids).Order("place_id, activity_code").Find(&activityRows).Error; err != nil {
			return nil, fmt.Errorf("read existing place activities: %w", err)
		}
	}
	byID := map[string]string{}
	for ref, place := range out {
		byID[place.PlaceID] = ref
	}
	for _, row := range activityRows {
		ref := byID[row.PlaceID]
		place := out[ref]
		place.Activities = append(place.Activities, placeActivityValue{
			Code: row.Code, Minutes: row.Minutes, Origin: row.Origin, NearestMatch: row.NearestMatch,
		})
		out[ref] = place
	}
	var windowRows []struct {
		PlaceID     string `gorm:"column:place_id"`
		Weekday     int    `gorm:"column:weekday"`
		OpenMinute  int    `gorm:"column:open_minute"`
		CloseMinute int    `gorm:"column:close_minute"`
	}
	if len(ids) > 0 {
		if err := tx.WithContext(ctx).Table("place_opening_windows").
			Select("place_id, weekday, open_minute, close_minute").
			Where("place_id IN ?", ids).Order("place_id, weekday, open_minute, close_minute").Find(&windowRows).Error; err != nil {
			return nil, fmt.Errorf("read existing opening windows: %w", err)
		}
	}
	for _, row := range windowRows {
		ref := byID[row.PlaceID]
		place := out[ref]
		if row.Weekday >= 0 && row.Weekday < model.DaysPerWeek {
			place.Windows[row.Weekday] = append(place.Windows[row.Weekday],
				Span{OpenMinute: row.OpenMinute, CloseMinute: row.CloseMinute})
		}
		out[ref] = place
	}
	return out, nil
}

func loadExistingByRef(tx *gorm.DB, ctx context.Context, refID string) (existingPlace, bool, error) {
	var place existingPlace
	if err := tx.WithContext(ctx).Raw(`SELECT p.place_id, p.ref_id, p.name, p.category, p.kind, p.destination_id,
			p.province, ST_Y(p.location::geometry) AS lat, ST_X(p.location::geometry) AS lon,
			p.cost, p.fee_state, p.fee_source, p.fee_checked_on, p.website, p.osm_tags, p.is_base, p.held_back,
			p.visit_duration_min, p.hours_state, p.hours_source, p.hours_checked_on, p.seed_imported,
			p.operating_status::text AS operating_status, p.verification_status::text AS verification_status
		FROM places p WHERE p.ref_id = ? FOR UPDATE`, refID).Scan(&place).Error; err != nil {
		return existingPlace{}, false, fmt.Errorf("re-read place %s: %w", refID, err)
	}
	if place.PlaceID == "" {
		return existingPlace{}, false, nil
	}
	var activityRows []struct {
		Code         string `gorm:"column:activity_code"`
		Minutes      int    `gorm:"column:minutes"`
		Origin       string `gorm:"column:origin"`
		NearestMatch bool   `gorm:"column:nearest_match"`
	}
	if err := tx.WithContext(ctx).Raw(`SELECT activity_code, minutes, origin, nearest_match
		FROM place_activities WHERE place_id = ? ORDER BY activity_code FOR UPDATE`, place.PlaceID).
		Scan(&activityRows).Error; err != nil {
		return existingPlace{}, false, fmt.Errorf("re-read place activities %s: %w", refID, err)
	}
	for _, row := range activityRows {
		place.Activities = append(place.Activities, placeActivityValue{
			Code: row.Code, Minutes: row.Minutes, Origin: row.Origin, NearestMatch: row.NearestMatch,
		})
	}
	var windowRows []struct {
		Weekday     int `gorm:"column:weekday"`
		OpenMinute  int `gorm:"column:open_minute"`
		CloseMinute int `gorm:"column:close_minute"`
	}
	if err := tx.WithContext(ctx).Raw(`SELECT weekday, open_minute, close_minute
		FROM place_opening_windows WHERE place_id = ? ORDER BY weekday, open_minute, close_minute FOR UPDATE`, place.PlaceID).
		Scan(&windowRows).Error; err != nil {
		return existingPlace{}, false, fmt.Errorf("re-read place windows %s: %w", refID, err)
	}
	for _, row := range windowRows {
		if row.Weekday >= 0 && row.Weekday < model.DaysPerWeek {
			place.Windows[row.Weekday] = append(place.Windows[row.Weekday],
				Span{OpenMinute: row.OpenMinute, CloseMinute: row.CloseMinute})
		}
	}
	return place, true, nil
}

func matchRule(rule config.PlaceActivityRule, place Place) bool {
	for _, category := range rule.Categories {
		if place.Category == category {
			return true
		}
	}
	for _, kind := range rule.Kinds {
		if place.Kind == kind {
			return true
		}
	}
	for key, values := range rule.OSMTags {
		actual, ok := place.OSMTags[key]
		if !ok {
			continue
		}
		for _, value := range values {
			if actual == value {
				return true
			}
		}
	}
	return false
}

func resolveActivities(place Place, state State, activities []Activity, rules []config.PlaceActivityRule) ([]placeActivityValue, bool, error) {
	if place.IsBase {
		return nil, false, nil
	}
	known := map[string]bool{}
	for _, activity := range activities {
		known[activity.Code] = true
	}
	var chosen []placeActivityValue
	origin := ""
	for _, rule := range rules {
		if matchRule(rule, place) {
			origin = model.ActivityOriginRule
			for _, choice := range rule.Activities {
				chosen = append(chosen, placeActivityValue{Code: choice.Code, Minutes: choice.Minutes,
					Origin: origin, NearestMatch: choice.NearestMatch})
			}
			break
		}
	}
	if origin == "" {
		if picks, ok := state.AIActivities[place.OSMKey]; ok && len(picks) > 0 {
			origin = model.ActivityOriginAI
			for _, choice := range picks {
				chosen = append(chosen, placeActivityValue{Code: choice.Code, Minutes: choice.Minutes,
					Origin: origin, NearestMatch: choice.NearestMatch})
			}
		}
	}
	if len(chosen) == 0 {
		return nil, true, nil
	}
	for _, activity := range chosen {
		if !known[activity.Code] {
			return nil, false, fmt.Errorf("place %s points to activity code %s which is not in the table", place.Name, activity.Code)
		}
		if activity.Minutes <= 0 {
			return nil, false, fmt.Errorf("place %s activity %s has non-positive minutes", place.Name, activity.Code)
		}
	}
	sort.Slice(chosen, func(a, b int) bool { return chosen[a].Code < chosen[b].Code })
	return chosen, false, nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func formatDate(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format(time.DateOnly)
}

func normalizedJSON(raw []byte) string {
	if len(raw) == 0 {
		return "{}"
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return string(raw)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return string(raw)
	}
	return string(encoded)
}

func insertPlace(tx *gorm.DB, ctx context.Context, refID string, desired placeImportValues) (string, error) {
	if err := tx.WithContext(ctx).Exec(`INSERT INTO reference_objects (ref_id) VALUES (?) ON CONFLICT (ref_id) DO NOTHING`,
		refID).Error; err != nil {
		return "", fmt.Errorf("insert reference object of %s: %w", desired.Name, err)
	}
	var placeID string
	var cost any
	if desired.Cost != nil {
		cost = *desired.Cost
	}
	result := tx.WithContext(ctx).Raw(`INSERT INTO places
		(ref_id, name, category, kind, destination_id, province, location, website, osm_tags, cost,
		 fee_state, fee_source, fee_checked_on, is_base, held_back, capacity,
		 hours_state, hours_source, hours_checked_on, seed_imported, verification_status, operating_status)
		VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, '')::uuid, NULLIF(?, ''),
			ST_GeogFromText(?), NULLIF(?, ''), ?::jsonb, ?,
			?, NULLIF(?, ''), NULLIF(?, '')::date, ?, ?, NULL,
			?, NULLIF(?, ''), NULLIF(?, '')::date, true, ?::verification_status, ?::operating_status)
		RETURNING place_id`,
		refID, desired.Name, desired.Category, desired.Kind, desired.DestinationID, desired.Province,
		fmt.Sprintf("SRID=4326;POINT(%v %v)", desired.Lon, desired.Lat), desired.Website,
		string(desired.OSMTags), cost,
		desired.FeeState, desired.FeeSource, desired.FeeCheckedOn, desired.IsBase, desired.HeldBack,
		desired.HoursState, desired.HoursSource, desired.HoursCheckedOn,
		desired.VerificationStatus, desired.OperatingStatus).Scan(&placeID).Error
	if result != nil {
		return "", fmt.Errorf("insert place %s: %w", desired.Name, result)
	}
	if err := replaceWindows(tx, ctx, placeID, desired.Windows); err != nil {
		return "", err
	}
	if err := replaceActivities(tx, ctx, placeID, desired.Activities); err != nil {
		return "", err
	}
	return placeID, nil
}

func updatePlace(tx *gorm.DB, ctx context.Context, existing existingPlace, desired placeImportValues) (string, error) {
	var cost any
	if desired.Cost != nil {
		cost = *desired.Cost
	}
	result := tx.WithContext(ctx).Exec(`UPDATE places SET
		name = ?, category = NULLIF(?, ''), kind = NULLIF(?, ''), destination_id = NULLIF(?, '')::uuid,
		province = NULLIF(?, ''), location = ST_GeogFromText(?), website = NULLIF(?, ''),
		osm_tags = ?::jsonb, cost = ?, fee_state = ?, fee_source = NULLIF(?, ''),
		fee_checked_on = NULLIF(?, '')::date, is_base = ?, held_back = ?,
		hours_state = ?, hours_source = NULLIF(?, ''), hours_checked_on = NULLIF(?, '')::date,
		seed_imported = ?, verification_status = ?::verification_status,
		operating_status = ?::operating_status,
		updated_at = now()
		WHERE place_id = ?`,
		desired.Name, desired.Category, desired.Kind, desired.DestinationID, desired.Province,
		fmt.Sprintf("SRID=4326;POINT(%v %v)", desired.Lon, desired.Lat), desired.Website,
		string(desired.OSMTags), cost, desired.FeeState, desired.FeeSource, desired.FeeCheckedOn,
		desired.IsBase, desired.HeldBack,
		desired.HoursState, desired.HoursSource, desired.HoursCheckedOn,
		desired.SeedImported, desired.VerificationStatus, desired.OperatingStatus, existing.PlaceID)
	if result.Error != nil {
		return "", fmt.Errorf("update place %s: %w", desired.Name, result.Error)
	}
	if err := replaceWindows(tx, ctx, existing.PlaceID, desired.Windows); err != nil {
		return "", err
	}
	if err := replaceActivities(tx, ctx, existing.PlaceID, desired.Activities); err != nil {
		return "", err
	}
	return existing.PlaceID, nil
}

func replaceWindows(tx *gorm.DB, ctx context.Context, placeID string, spans [model.DaysPerWeek][]Span) error {
	if err := tx.WithContext(ctx).Exec(`DELETE FROM place_opening_windows WHERE place_id = ?`, placeID).Error; err != nil {
		return fmt.Errorf("clear opening windows of %s: %w", placeID, err)
	}
	for weekday := 0; weekday < model.DaysPerWeek; weekday++ {
		for _, span := range spans[weekday] {
			if err := tx.WithContext(ctx).Exec(`INSERT INTO place_opening_windows
				(place_id, weekday, open_minute, close_minute) VALUES (?, ?, ?, ?)`,
				placeID, weekday, span.OpenMinute, span.CloseMinute).Error; err != nil {
				return fmt.Errorf("insert opening window of %s: %w", placeID, err)
			}
		}
	}
	return nil
}

func replaceActivities(tx *gorm.DB, ctx context.Context, placeID string, activities []placeActivityValue) error {
	if err := tx.WithContext(ctx).Exec(`DELETE FROM place_activities WHERE place_id = ?`, placeID).Error; err != nil {
		return fmt.Errorf("clear activities of %s: %w", placeID, err)
	}
	for _, activity := range activities {
		if err := tx.WithContext(ctx).Exec(`INSERT INTO place_activities
			(place_id, activity_code, minutes, origin, nearest_match) VALUES (?, ?, ?, ?, ?)`,
			placeID, activity.Code, activity.Minutes, activity.Origin, activity.NearestMatch).Error; err != nil {
			return fmt.Errorf("insert activity of %s: %w", placeID, err)
		}
	}
	return nil
}
