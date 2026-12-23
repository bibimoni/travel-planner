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
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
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

// placeRow is one stored place: its keys and the values the import may write.
type placeRow struct {
	PlaceID          string
	RefID            string
	VisitDurationMin *int
	Values           placeImportValues `gorm:"embedded"`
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
	OSMTags            json.RawMessage           `json:"osm_tags" gorm:"column:osm_tags"`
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
	Windows            [model.DaysPerWeek][]Span `json:"windows" gorm:"-"`
	Activities         []placeActivityValue      `json:"activities" gorm:"-"`
}

type destinationImportValues struct {
	Province     string `json:"province"`
	HotelPlaceID string `json:"hotel_place_id"`
}

type importSnapshot struct {
	Values map[string]json.RawMessage `json:"values"`
	Person []string                   `json:"person,omitempty"`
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
		if json.Unmarshal(row.Values, &snapshot) != nil {
			snapshot = importSnapshot{} // unreadable: with no known values every field counts as the person's
		}
		out[row.EntityID] = snapshot
	}
	return out, nil
}

func saveImportSnapshot(tx *gorm.DB, ctx context.Context, entity, entityID string, snapshot importSnapshot) error {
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
func bootstrapPlaceSnapshot(existing placeImportValues) (importSnapshot, error) {
	fields, err := snapshotFields(existing)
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

var destinationImportGroups = [][]string{{"province"}, {"hotel_place_id"}}

// importMerge is the outcome of one row: the values to store, the snapshot to remember and
// the fields where newer source data was kept out.
type importMerge[T any] struct {
	Values   T
	Snapshot importSnapshot
	KeptOut  []string
	Changed  bool
}

// mergeImportValues is the one ownership rule: a field group marked person-owned or changed
// away from the last imported snapshot belongs to the person and is kept whole; every other
// group takes the new imported value. A confirmed hours/fee state always belongs to the person.
func mergeImportValues[T any](current, desired T, snapshot importSnapshot, groups [][]string) (importMerge[T], error) {
	var out importMerge[T]
	currentFields, err := snapshotFields(current)
	if err != nil {
		return out, err
	}
	desiredFields, err := snapshotFields(desired)
	if err != nil {
		return out, err
	}
	merged := maps.Clone(currentFields)
	out.Snapshot = importSnapshot{Values: maps.Clone(snapshot.Values), Person: snapshot.Person}
	confirmed := strconv.Quote(model.PlaceFactConfirmed)
	for _, group := range groups {
		personOwned := slices.ContainsFunc(group, func(key string) bool {
			isConfirmed := (key == "hours_state" || key == "fee_state") && string(currentFields[key]) == confirmed
			return isConfirmed || slices.Contains(snapshot.Person, key) || !sameJSON(currentFields[key], snapshot.Values[key])
		})
		for _, key := range group {
			differs := !sameJSON(currentFields[key], desiredFields[key])
			if personOwned {
				if differs {
					out.KeptOut = append(out.KeptOut, key)
				}
				continue
			}
			merged[key] = desiredFields[key]
			out.Snapshot.Values[key] = desiredFields[key]
			out.Changed = out.Changed || differs
		}
	}
	raw, err := json.Marshal(merged)
	if err != nil {
		return out, err
	}
	return out, json.Unmarshal(raw, &out.Values)
}

func desiredImportValues(place Place, activities []placeActivityValue, destinationID string) (placeImportValues, error) {
	tags, err := json.Marshal(place.OSMTags)
	if err != nil {
		return placeImportValues{}, fmt.Errorf("encode osm tags of %s: %w", place.Name, err)
	}
	verification := model.PlaceVerificationVerified
	if place.HeldBack {
		verification = model.PlaceVerificationUnverified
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
		IsBase: place.IsBase, HeldBack: place.HeldBack, SeedImported: true,
		VerificationStatus: verification, OperatingStatus: place.OperatingStatus,
		HoursState: place.Hours.State, HoursSource: place.Hours.Source, HoursCheckedOn: place.Hours.CheckedOn,
		Windows: place.Hours.Spans, Activities: activities,
	}, nil
}

func distanceKM(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKM = 6371.0088
	toRad := func(v float64) float64 { return v * math.Pi / 180 }
	dLat, dLon := toRad(lat2-lat1), toRad(lon2-lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadiusKM * math.Asin(math.Sqrt(a))
}

// importRun is one import inside its transaction.
type importRun struct {
	apply          bool
	report         *Report
	rows           map[string]placeRow // by ref_id
	snapshots      map[string]importSnapshot
	destinationIDs map[string]string
	placeIDs       map[string]string // by ref_id
	written        []string
}

func (i *Importer) Import(ctx context.Context, state State, activities []Activity, opts ImportOptions) (Report, error) {
	report := Report{Applied: opts.Apply}
	if err := validateActivityFile(activities); err != nil {
		return report, err
	}
	run := importRun{apply: opts.Apply, report: &report, placeIDs: map[string]string{}}
	err := i.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended('harmotrek-place-import', 0))").Error; err != nil {
			return fmt.Errorf("lock place import: %w", err)
		}
		if opts.Apply {
			// A person's edit waits for the import or is read by it, so none is written over.
			if err := tx.Exec(`LOCK TABLE places, place_activities, place_opening_windows, destinations
				IN SHARE ROW EXCLUSIVE MODE`).Error; err != nil {
				return fmt.Errorf("lock place tables: %w", err)
			}
		}
		if err := ensureActivities(tx, ctx, activities, opts.Apply, &report); err != nil {
			return err
		}
		var err error
		if report.UnreadableHours, err = loadUnreadableHours(tx, ctx); err != nil {
			return err
		}
		if run.destinationIDs, err = ensureDestinations(tx, ctx, state, opts.Apply); err != nil {
			return err
		}
		if run.rows, err = loadExisting(tx, ctx); err != nil {
			return err
		}
		if run.snapshots, err = loadImportSnapshots(tx, ctx, snapshotEntityPlace); err != nil {
			return err
		}
		catalog := slices.Concat(state.Places, state.Hotels)
		inCatalog := map[string]bool{}
		for _, place := range catalog {
			inCatalog[place.RefID] = true
			picked, missing, err := resolveActivities(place, state, activities, opts.ActivityRules)
			if err != nil {
				return err
			}
			if missing && !run.reportMissingActivities(place) {
				continue
			}
			run.contain(tx, place.Name, func(tx *gorm.DB) error { return run.importPlace(tx, ctx, place, picked) })
		}
		if err := run.reconcileDestinations(tx, ctx, state); err != nil {
			return err
		}
		run.assignLegacyDestinations(tx, ctx, catalog, opts.LegacyDestinationRadiusKM)
		run.closeRemoved(tx, ctx, inCatalog)
		return nil
	})
	if err != nil {
		return report, err
	}
	if !opts.Apply {
		return report, nil
	}
	for _, placeID := range run.written {
		for _, hook := range i.onCommit {
			hook(ctx, placeID)
		}
	}
	return report, nil
}

// contain runs one row in a savepoint, so a bad row is reported instead of aborting the import.
func (r *importRun) contain(tx *gorm.DB, name string, write func(tx *gorm.DB) error) {
	if err := tx.Transaction(write); err != nil {
		r.report.Failed = append(r.report.Failed, name+": "+err.Error())
	}
}

// reportMissingActivities tells whether a place without activities may still be imported: a new
// place with no visit time at all is left out.
func (r *importRun) reportMissingActivities(place Place) bool {
	r.report.MissingActivities = append(r.report.MissingActivities, place.Name)
	existing, exists := r.rows[place.RefID]
	if place.IsBase || (exists && existing.VisitDurationMin != nil && *existing.VisitDurationMin > 0) {
		return true
	}
	r.report.NoVisitTime = append(r.report.NoVisitTime, place.Name)
	return exists
}

func (r *importRun) importPlace(tx *gorm.DB, ctx context.Context, place Place, activities []placeActivityValue) error {
	desired, err := desiredImportValues(place, activities, r.destinationIDs[place.Destination])
	if err != nil {
		return err
	}
	existing, exists := r.rows[place.RefID]
	if exists {
		r.placeIDs[place.RefID] = existing.PlaceID
		changed, err := r.mergePlace(tx, ctx, existing, desired)
		if err != nil {
			return err
		}
		if changed {
			r.report.Changed = append(r.report.Changed, place.Name)
			r.written = append(r.written, existing.PlaceID)
		}
	} else {
		if r.apply {
			placeID, err := insertPlace(tx, ctx, place.RefID, desired)
			if err != nil {
				return err
			}
			r.placeIDs[place.RefID] = placeID
			r.written = append(r.written, placeID)
		}
		r.report.Added = append(r.report.Added, place.Name)
	}
	if place.HeldBack {
		r.report.HeldBack = append(r.report.HeldBack, place.Name)
	}
	return nil
}

// mergePlace applies the ownership rule to one stored place and tells whether it changed.
func (r *importRun) mergePlace(tx *gorm.DB, ctx context.Context, existing placeRow, desired placeImportValues) (bool, error) {
	snapshot, ok := r.snapshots[existing.PlaceID]
	if !ok {
		var err error
		if snapshot, err = bootstrapPlaceSnapshot(existing.Values); err != nil {
			return false, fmt.Errorf("bootstrap place snapshot %s: %w", existing.Values.Name, err)
		}
	}
	merge, err := mergeImportValues(existing.Values, desired, snapshot, placeImportGroups)
	if err != nil {
		return false, fmt.Errorf("merge place %s: %w", existing.Values.Name, err)
	}
	if r.apply {
		if merge.Changed {
			if err := updatePlace(tx, ctx, existing.PlaceID, merge.Values); err != nil {
				return false, err
			}
		}
		if err := saveImportSnapshot(tx, ctx, snapshotEntityPlace, existing.PlaceID, merge.Snapshot); err != nil {
			return false, err
		}
	}
	for _, field := range merge.KeptOut {
		r.report.KeptPersonValues = append(r.report.KeptPersonValues, existing.Values.Name+": "+field)
	}
	return merge.Changed, nil
}

// closeRemoved closes imported places the catalog no longer lists, unless a person set the status.
func (r *importRun) closeRemoved(tx *gorm.DB, ctx context.Context, inCatalog map[string]bool) {
	var removed []placeRow
	for ref, existing := range r.rows {
		if existing.Values.SeedImported && !inCatalog[ref] && existing.Values.OperatingStatus == model.PlaceOperatingActive {
			removed = append(removed, existing)
		}
	}
	sort.Slice(removed, func(a, b int) bool { return removed[a].Values.Name < removed[b].Values.Name })
	for _, existing := range removed {
		r.contain(tx, existing.Values.Name, func(tx *gorm.DB) error {
			desired := existing.Values
			desired.OperatingStatus = model.PlaceOperatingClosed
			changed, err := r.mergePlace(tx, ctx, existing, desired)
			if changed {
				r.report.Removed = append(r.report.Removed, existing.Values.Name)
			}
			return err
		})
	}
}

func (r *importRun) reconcileDestinations(tx *gorm.DB, ctx context.Context, state State) error {
	snapshots, err := loadImportSnapshots(tx, ctx, snapshotEntityDestination)
	if err != nil {
		return err
	}
	for _, destination := range state.Destinations {
		destinationID := r.destinationIDs[destination.Name]
		if destinationID == "" {
			continue // a preview does not create it
		}
		label := destination.Name + " (điểm đến)"
		var existing destinationImportValues
		if err := tx.WithContext(ctx).Raw(`SELECT province, COALESCE(hotel_place_id::text, '') AS hotel_place_id
			FROM destinations WHERE destination_id = ?`, destinationID).Scan(&existing).Error; err != nil {
			return fmt.Errorf("read destination %s: %w", destination.Name, err)
		}
		desired := destinationImportValues{Province: destination.Province, HotelPlaceID: r.placeIDs[destination.HotelRefID]}
		if desired.HotelPlaceID == "" {
			desired.HotelPlaceID = existing.HotelPlaceID
			if r.apply {
				r.report.Failed = append(r.report.Failed, label+": hotel "+destination.HotelRefID+" was not imported")
			}
		}
		r.contain(tx, label, func(tx *gorm.DB) error {
			snapshot, ok := snapshots[destinationID]
			if !ok {
				fields, err := snapshotFields(existing)
				if err != nil {
					return fmt.Errorf("bootstrap destination snapshot: %w", err)
				}
				snapshot = importSnapshot{Values: fields}
			}
			merge, err := mergeImportValues(existing, desired, snapshot, destinationImportGroups)
			if err != nil {
				return fmt.Errorf("merge destination: %w", err)
			}
			if r.apply {
				if merge.Changed {
					if err := tx.WithContext(ctx).Exec(`UPDATE destinations SET province = ?, hotel_place_id = NULLIF(?, '')::uuid
						WHERE destination_id = ?`, merge.Values.Province, merge.Values.HotelPlaceID, destinationID).Error; err != nil {
						return fmt.Errorf("update destination %s: %w", destination.Name, err)
					}
				}
				if err := saveImportSnapshot(tx, ctx, snapshotEntityDestination, destinationID, merge.Snapshot); err != nil {
					return err
				}
			}
			for _, field := range merge.KeptOut {
				r.report.KeptPersonValues = append(r.report.KeptPersonValues, label+": "+field)
			}
			return nil
		})
	}
	return nil
}

// assignLegacyDestinations gives person-entered places without a destination the nearest
// điểm đến within the configured radius; the rest are listed in the import report.
func (r *importRun) assignLegacyDestinations(tx *gorm.DB, ctx context.Context, catalog []Place, radiusKM float64) {
	type center struct {
		lat, lon float64
		count    float64
	}
	centers := map[string]center{}
	for _, place := range catalog {
		sum := centers[place.Destination]
		centers[place.Destination] = center{lat: sum.lat + place.Lat, lon: sum.lon + place.Lon, count: sum.count + 1}
	}
	for _, existing := range r.rows {
		if existing.Values.SeedImported || existing.Values.DestinationID != "" {
			continue
		}
		nearest, distance := "", radiusKM
		for name, sum := range centers {
			if d := distanceKM(existing.Values.Lat, existing.Values.Lon, sum.lat/sum.count, sum.lon/sum.count); d < distance {
				nearest, distance = name, d
			}
		}
		// A snapshot here means an earlier import assigned one and a person cleared it.
		if _, cleared := r.snapshots[existing.PlaceID]; nearest == "" || cleared {
			r.report.Unassigned = append(r.report.Unassigned, existing.Values.Name)
			continue
		}
		if !r.apply {
			continue
		}
		r.contain(tx, existing.Values.Name, func(tx *gorm.DB) error {
			destinationID := r.destinationIDs[nearest]
			if err := tx.WithContext(ctx).Exec(`UPDATE places SET destination_id = ?, updated_at = now() WHERE place_id = ?`,
				destinationID, existing.PlaceID).Error; err != nil {
				return fmt.Errorf("assign destination: %w", err)
			}
			return saveImportSnapshot(tx, ctx, snapshotEntityPlace, existing.PlaceID,
				importSnapshot{Values: map[string]json.RawMessage{"destination_id": json.RawMessage(strconv.Quote(destinationID))}})
		})
	}
	sort.Strings(r.report.Unassigned)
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

func ensureDestinations(tx *gorm.DB, ctx context.Context, state State, apply bool) (map[string]string, error) {
	if apply {
		for _, destination := range state.Destinations {
			if err := tx.WithContext(ctx).Exec(`INSERT INTO destinations (name, province) VALUES (?, ?) ON CONFLICT (name) DO NOTHING`,
				destination.Name, destination.Province).Error; err != nil {
				return nil, fmt.Errorf("insert destination %s: %w", destination.Name, err)
			}
		}
	}
	var rows []struct {
		DestinationID string
		Name          string
	}
	if err := tx.WithContext(ctx).Table("destinations").Select("destination_id, name").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("read destinations: %w", err)
	}
	ids := map[string]string{}
	for _, row := range rows {
		ids[row.Name] = row.DestinationID
	}
	return ids, nil
}

func loadExisting(tx *gorm.DB, ctx context.Context) (map[string]placeRow, error) {
	var rows []placeRow
	if err := tx.WithContext(ctx).Raw(`SELECT place_id, ref_id, visit_duration_min, name,
			COALESCE(category, '') AS category, COALESCE(kind, '') AS kind,
			COALESCE(destination_id::text, '') AS destination_id, COALESCE(province, '') AS province,
			ST_Y(location::geometry) AS lat, ST_X(location::geometry) AS lon,
			COALESCE(website, '') AS website, COALESCE(osm_tags, '{}'::jsonb) AS osm_tags,
			cost, fee_state, COALESCE(fee_source, '') AS fee_source, COALESCE(fee_checked_on::text, '') AS fee_checked_on,
			is_base, held_back, seed_imported, verification_status::text AS verification_status,
			operating_status::text AS operating_status, hours_state, COALESCE(hours_source, '') AS hours_source,
			COALESCE(hours_checked_on::text, '') AS hours_checked_on
		FROM places`).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("read existing places: %w", err)
	}
	var activityRows []struct {
		PlaceID string
		Value   placeActivityValue `gorm:"embedded"`
	}
	if err := tx.WithContext(ctx).Raw(`SELECT place_id, activity_code AS code, minutes, origin, nearest_match
		FROM place_activities ORDER BY place_id, activity_code`).Scan(&activityRows).Error; err != nil {
		return nil, fmt.Errorf("read existing place activities: %w", err)
	}
	activities := map[string][]placeActivityValue{}
	for _, row := range activityRows {
		activities[row.PlaceID] = append(activities[row.PlaceID], row.Value)
	}
	var windowRows []struct {
		PlaceID string
		Weekday int
		Span
	}
	if err := tx.WithContext(ctx).Raw(`SELECT place_id, weekday, open_minute, close_minute
		FROM place_opening_windows ORDER BY place_id, weekday, open_minute, close_minute`).Scan(&windowRows).Error; err != nil {
		return nil, fmt.Errorf("read existing opening windows: %w", err)
	}
	windows := map[string][model.DaysPerWeek][]Span{}
	for _, row := range windowRows {
		week := windows[row.PlaceID]
		week[row.Weekday] = append(week[row.Weekday], row.Span)
		windows[row.PlaceID] = week
	}
	out := make(map[string]placeRow, len(rows))
	for _, row := range rows {
		row.Values.Activities, row.Values.Windows = activities[row.PlaceID], windows[row.PlaceID]
		out[row.RefID] = row
	}
	return out, nil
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

// sameJSON compares by value, because jsonb does not keep key order or spacing.
func sameJSON(a, b json.RawMessage) bool {
	var left, right any
	if json.Unmarshal(a, &left) != nil || json.Unmarshal(b, &right) != nil {
		return false
	}
	return reflect.DeepEqual(left, right)
}

func insertPlace(tx *gorm.DB, ctx context.Context, refID string, desired placeImportValues) (string, error) {
	if err := tx.WithContext(ctx).Exec(`INSERT INTO reference_objects (ref_id) VALUES (?) ON CONFLICT (ref_id) DO NOTHING`,
		refID).Error; err != nil {
		return "", fmt.Errorf("insert reference object of %s: %w", desired.Name, err)
	}
	var placeID string
	if err := tx.WithContext(ctx).Raw(`INSERT INTO places (ref_id, name, location) VALUES (?, ?, ST_GeogFromText(?))
		RETURNING place_id`, refID, desired.Name, pointText(desired)).Scan(&placeID).Error; err != nil {
		return "", fmt.Errorf("insert place %s: %w", desired.Name, err)
	}
	if err := updatePlace(tx, ctx, placeID, desired); err != nil {
		return "", err
	}
	fields, err := snapshotFields(desired)
	if err != nil {
		return "", fmt.Errorf("encode new place snapshot %s: %w", desired.Name, err)
	}
	return placeID, saveImportSnapshot(tx, ctx, snapshotEntityPlace, placeID, importSnapshot{Values: fields})
}

func pointText(values placeImportValues) string {
	return fmt.Sprintf("SRID=4326;POINT(%v %v)", values.Lon, values.Lat)
}

func updatePlace(tx *gorm.DB, ctx context.Context, placeID string, desired placeImportValues) error {
	if err := tx.WithContext(ctx).Exec(`UPDATE places SET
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
		pointText(desired), desired.Website,
		string(desired.OSMTags), desired.Cost, desired.FeeState, desired.FeeSource, desired.FeeCheckedOn,
		desired.IsBase, desired.HeldBack,
		desired.HoursState, desired.HoursSource, desired.HoursCheckedOn,
		desired.SeedImported, desired.VerificationStatus, desired.OperatingStatus, placeID).Error; err != nil {
		return fmt.Errorf("update place %s: %w", desired.Name, err)
	}
	if err := replaceWindows(tx, ctx, placeID, desired.Windows); err != nil {
		return err
	}
	return replaceActivities(tx, ctx, placeID, desired.Activities)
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
