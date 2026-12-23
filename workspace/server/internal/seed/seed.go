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
	place := Place{
		RefID: placeRefID(osmType, osmID), OSMType: osmType, OSMID: osmID, OSMKey: raw.OSMID,
		Name: raw.Name, Category: raw.Category, Kind: raw.Kind,
		Destination: raw.Destination, Province: raw.Province,
		Wikidata: raw.Wikidata, Wikipedia: raw.Wikipedia, Website: raw.Website,
		Lat: raw.Lat, Lon: raw.Lon, IsBase: base, OperatingStatus: raw.OperatingStatus,
		Hours: raw.Hours, Fee: raw.Fee, OSMTags: map[string]string{},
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
		place.HeldBack = needsHoldBack(place)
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
	Capacity           *int                      `gorm:"column:capacity"`
	HoursState         string                    `gorm:"column:hours_state"`
	HoursSource        *string                   `gorm:"column:hours_source"`
	HoursCheckedOn     *time.Time                `gorm:"column:hours_checked_on"`
	SeedImported       bool                      `gorm:"column:seed_imported"`
	OperatingStatus    string                    `gorm:"column:operating_status"`
	VerificationStatus string                    `gorm:"column:verification_status"`
	Activities         []existingActivity        `gorm:"-"`
	Windows            [model.DaysPerWeek][]Span `gorm:"-"`
}

type existingActivity struct {
	Code         string
	Minutes      int
	Origin       string
	NearestMatch bool
}

type desiredActivity struct {
	Code         string
	Minutes      int
	Origin       string
	NearestMatch bool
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

type snapshotActivity struct {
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
	Activities         []snapshotActivity        `json:"activities"`
}

type destinationImportValues struct {
	Province     string `json:"province"`
	HotelPlaceID string `json:"hotel_place_id"`
}

type importSnapshot struct {
	Values map[string]json.RawMessage `json:"values"`
	Person []string                   `json:"person,omitempty"`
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
			return nil, fmt.Errorf("decode %s snapshot %s: %w", entity, row.EntityID, err)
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

// mergeImportValues is the one ownership rule: a field marked person-owned or changed away
// from the last imported snapshot belongs to the person and is kept; every other field takes
// the new imported value. keptOut lists the fields where newer source data was kept out.
func mergeImportValues(current, desired any, snapshot importSnapshot) (map[string]json.RawMessage, importSnapshot, []string, error) {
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
	for key, desiredValue := range desiredFields {
		previous, hasPrevious := snapshot.Values[key]
		personOwned := snapshot.personOwns(key) || (hasPrevious && normalizedJSON(currentFields[key]) != normalizedJSON(previous))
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
	sort.Strings(keptOut)
	return effective, next, keptOut, nil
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
	var activities []snapshotActivity
	for _, activity := range existing.Activities {
		activities = append(activities, snapshotActivity{
			Code: activity.Code, Minutes: activity.Minutes, Origin: activity.Origin, NearestMatch: activity.NearestMatch,
		})
	}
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

func placeValuesFromDesired(desired desiredPlace) placeImportValues {
	var activities []snapshotActivity
	for _, activity := range desired.activities {
		activities = append(activities, snapshotActivity{
			Code: activity.Code, Minutes: activity.Minutes, Origin: activity.Origin, NearestMatch: activity.NearestMatch,
		})
	}
	osm := []byte(desired.osmTags)
	if len(osm) == 0 {
		osm = []byte("{}")
	}
	return placeImportValues{
		Name: desired.name, Category: desired.category, Kind: desired.kind,
		DestinationID: desired.destinationID, Province: desired.province, Lat: desired.lat, Lon: desired.lon,
		Website: desired.website, OSMTags: append(json.RawMessage(nil), osm...), Cost: desired.cost,
		FeeState: desired.feeState, FeeSource: desired.feeSource, FeeCheckedOn: desired.feeCheckedOn,
		IsBase: desired.isBase, HeldBack: desired.heldBack, SeedImported: desired.seedImported,
		VerificationStatus: desired.verificationStatus, OperatingStatus: desired.operatingStatus,
		HoursState: desired.hoursState, HoursSource: desired.hoursSource, HoursCheckedOn: desired.hoursCheckedOn,
		Windows: desired.spans, Activities: activities,
	}
}

func desiredPlaceFromValues(values placeImportValues) desiredPlace {
	activities := make([]desiredActivity, 0, len(values.Activities))
	for _, activity := range values.Activities {
		activities = append(activities, desiredActivity{
			Code: activity.Code, Minutes: activity.Minutes, Origin: activity.Origin, NearestMatch: activity.NearestMatch,
		})
	}
	return desiredPlace{
		name: values.Name, category: values.Category, kind: values.Kind,
		destinationID: values.DestinationID, province: values.Province, lat: values.Lat, lon: values.Lon,
		website: values.Website, osmTags: string(values.OSMTags), cost: values.Cost,
		feeState: values.FeeState, feeSource: values.FeeSource, feeCheckedOn: values.FeeCheckedOn,
		isBase: values.IsBase, heldBack: values.HeldBack, seedImported: values.SeedImported,
		verificationStatus: values.VerificationStatus, operatingStatus: values.OperatingStatus,
		hoursState: values.HoursState, hoursSource: values.HoursSource, hoursCheckedOn: values.HoursCheckedOn,
		spans: values.Windows, activities: activities,
	}
}

func mergedDesiredState(existing existingPlace, desired desiredPlace, snapshot importSnapshot, hasSnapshot bool) (desiredPlace, importSnapshot, []string, error) {
	if !hasSnapshot {
		bootstrapped, err := bootstrapPlaceSnapshot(existing)
		if err != nil {
			return desiredPlace{}, importSnapshot{}, nil, fmt.Errorf("bootstrap place snapshot %s: %w", existing.Name, err)
		}
		snapshot = bootstrapped
	}
	effective, next, keptOut, err := mergeImportValues(placeValuesFromExisting(existing), placeValuesFromDesired(desired), snapshot)
	if err != nil {
		return desiredPlace{}, importSnapshot{}, nil, err
	}
	var values placeImportValues
	if err := decodeSnapshot(effective, &values); err != nil {
		return desiredPlace{}, importSnapshot{}, nil, err
	}
	return desiredPlaceFromValues(values), next, keptOut, nil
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
		destinationIDs, err := ensureDestinations(tx, ctx, state, opts.Apply)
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
		for _, place := range all {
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
			if place.HeldBack {
				report.HeldBack = append(report.HeldBack, place.Name)
			}
			desired, err := desiredState(place, desiredActivities, destinationIDs[place.Destination])
			if err != nil {
				return err
			}
			if !exists {
				report.Added = append(report.Added, place.Name)
				if opts.Apply {
					placeID, err := insertPlace(tx, ctx, place, desired.destinationID, desiredActivities)
					if err != nil {
						return err
					}
					placeIDsByRef[place.RefID] = placeID
					fields, err := snapshotFields(placeValuesFromDesired(desired))
					if err != nil {
						return fmt.Errorf("encode new place snapshot %s: %w", place.Name, err)
					}
					snapshot := importSnapshot{Values: fields}
					if err := saveImportSnapshot(tx, ctx, snapshotEntityPlace, placeID, snapshot); err != nil {
						return err
					}
					changedIDs = append(changedIDs, placeID)
				}
				continue
			}
			snapshot, hasSnapshot := placeSnapshots[existing.PlaceID]
			merged, nextSnapshot, keptOut, err := mergedDesiredState(existing, desired, snapshot, hasSnapshot)
			if err != nil {
				return fmt.Errorf("merge place %s: %w", place.Name, err)
			}
			for _, field := range keptOut {
				report.KeptPersonValues = append(report.KeptPersonValues, place.Name+": "+field)
			}
			if !diffPlace(existing, merged) {
				if opts.Apply && (!hasSnapshot || snapshotNeedsSave(snapshot, nextSnapshot)) {
					if err := saveImportSnapshot(tx, ctx, snapshotEntityPlace, existing.PlaceID, nextSnapshot); err != nil {
						return err
					}
				}
				continue
			}
			report.Changed = append(report.Changed, place.Name)
			if opts.Apply {
				placeID, err := updatePlace(tx, ctx, existing, merged, place)
				if err != nil {
					return err
				}
				placeIDsByRef[place.RefID] = placeID
				if err := saveImportSnapshot(tx, ctx, snapshotEntityPlace, placeID, nextSnapshot); err != nil {
					return err
				}
				changedIDs = append(changedIDs, placeID)
			}
		}
		if opts.Apply {
			if err := reconcileDestinations(tx, ctx, state, destinationIDs, placeIDsByRef, &report); err != nil {
				return err
			}
		}
		unassigned, err := assignLegacyDestinations(tx, ctx, all, destinationIDs, opts)
		if err != nil {
			return err
		}
		report.Unassigned = unassigned
		var removable []existingPlace
		for _, existing := range existingByRef {
			if existing.SeedImported && existing.OperatingStatus == model.PlaceOperatingActive && !desiredRefs[existing.RefID] {
				snapshot := placeSnapshots[existing.PlaceID]
				if previous, ok := snapshot.Values["operating_status"]; ok {
					currentRaw, err := json.Marshal(existing.OperatingStatus)
					if err != nil {
						return fmt.Errorf("encode status of %s: %w", existing.Name, err)
					}
					if snapshot.personOwns("operating_status") || normalizedJSON(currentRaw) != normalizedJSON(previous) {
						continue // a person changed the status; keep it
					}
				}
				removable = append(removable, existing)
			}
		}
		sort.Slice(removable, func(a, b int) bool { return removable[a].Name < removable[b].Name })
		for _, existing := range removable {
			report.Removed = append(report.Removed, existing.Name)
			if opts.Apply {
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
				if err := saveImportSnapshot(tx, ctx, snapshotEntityPlace, existing.PlaceID, next); err != nil {
					return err
				}
			}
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

func reconcileDestinations(tx *gorm.DB, ctx context.Context, state State, destinationIDs, placeIDsByRef map[string]string, report *Report) error {
	snapshots, err := loadImportSnapshots(tx, ctx, snapshotEntityDestination)
	if err != nil {
		return err
	}
	for _, destination := range state.Destinations {
		destinationID := destinationIDs[destination.Name]
		if destinationID == "" {
			continue
		}
		var current struct {
			Province     string  `gorm:"column:province"`
			HotelPlaceID *string `gorm:"column:hotel_place_id"`
		}
		if err := tx.WithContext(ctx).Table("destinations").
			Select("province, hotel_place_id").Where("destination_id = ?", destinationID).
			Take(&current).Error; err != nil {
			return fmt.Errorf("read destination %s: %w", destination.Name, err)
		}
		existing := destinationImportValues{Province: current.Province, HotelPlaceID: deref(current.HotelPlaceID)}
		desired := destinationImportValues{Province: destination.Province, HotelPlaceID: placeIDsByRef[destination.HotelRefID]}
		snapshot, hasSnapshot := snapshots[destinationID]
		if !hasSnapshot {
			fields, err := snapshotFields(existing)
			if err != nil {
				return fmt.Errorf("bootstrap destination snapshot %s: %w", destination.Name, err)
			}
			snapshot = importSnapshot{Values: fields}
		}
		effectiveFields, next, keptOut, err := mergeImportValues(existing, desired, snapshot)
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
		if effective != existing {
			if err := tx.WithContext(ctx).Exec(`UPDATE destinations SET province = ?, hotel_place_id = NULLIF(?, '')::uuid
				WHERE destination_id = ?`, effective.Province, effective.HotelPlaceID, destinationID).Error; err != nil {
				return fmt.Errorf("update destination %s: %w", destination.Name, err)
			}
		}
		if !hasSnapshot || snapshotNeedsSave(snapshot, next) {
			if err := saveImportSnapshot(tx, ctx, snapshotEntityDestination, destinationID, next); err != nil {
				return err
			}
		}
	}
	return nil
}

// assignLegacyDestinations gives person-entered places without a destination the nearest
// điểm đến within the configured radius; the rest are listed in the import report.
func assignLegacyDestinations(tx *gorm.DB, ctx context.Context, catalog []Place, destinationIDs map[string]string, opts ImportOptions) ([]string, error) {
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
		FROM places WHERE seed_imported = false AND destination_id IS NULL ORDER BY name`).Scan(&personPlaces).Error; err != nil {
		return nil, fmt.Errorf("read person places without destination: %w", err)
	}
	snapshots, err := loadImportSnapshots(tx, ctx, snapshotEntityPlace)
	if err != nil {
		return nil, err
	}
	unassigned := []string{}
	nullDestination := json.RawMessage("null")
	for _, place := range personPlaces {
		snapshot := snapshots[place.PlaceID]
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
			if err := tx.WithContext(ctx).Exec(`UPDATE places SET destination_id = ?, updated_at = now() WHERE place_id = ?`,
				bestID, place.PlaceID).Error; err != nil {
				return nil, fmt.Errorf("assign destination to %s: %w", place.Name, err)
			}
			next := cloneSnapshot(snapshot)
			raw, err := json.Marshal(bestID)
			if err != nil {
				return nil, fmt.Errorf("encode destination of %s: %w", place.Name, err)
			}
			next.Values["destination_id"] = raw
			if err := saveImportSnapshot(tx, ctx, snapshotEntityPlace, place.PlaceID, next); err != nil {
				return nil, err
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

func ensureDestinations(tx *gorm.DB, ctx context.Context, state State, apply bool) (map[string]string, error) {
	ids := map[string]string{}
	for _, destination := range state.Destinations {
		var row struct {
			DestinationID string `gorm:"column:destination_id"`
		}
		err := tx.WithContext(ctx).Table("destinations").Select("destination_id").
			Where("name = ?", destination.Name).Take(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if !apply {
				continue
			}
			if err := tx.WithContext(ctx).Exec(`INSERT INTO destinations (name, province) VALUES (?, ?)`,
				destination.Name, destination.Province).Error; err != nil {
				return nil, fmt.Errorf("insert destination %s: %w", destination.Name, err)
			}
			if err := tx.WithContext(ctx).Table("destinations").Select("destination_id").
				Where("name = ?", destination.Name).Take(&row).Error; err != nil {
				return nil, fmt.Errorf("read destination %s: %w", destination.Name, err)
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
			p.visit_duration_min, p.capacity, p.hours_state, p.hours_source, p.hours_checked_on, p.seed_imported,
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
		place.Activities = append(place.Activities, existingActivity{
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

func resolveActivities(place Place, state State, activities []Activity, rules []config.PlaceActivityRule) ([]desiredActivity, bool, error) {
	if place.IsBase {
		return nil, false, nil
	}
	known := map[string]bool{}
	for _, activity := range activities {
		known[activity.Code] = true
	}
	var chosen []desiredActivity
	origin := ""
	for _, rule := range rules {
		if matchRule(rule, place) {
			origin = model.ActivityOriginRule
			for _, choice := range rule.Activities {
				chosen = append(chosen, desiredActivity{Code: choice.Code, Minutes: choice.Minutes,
					Origin: origin, NearestMatch: choice.NearestMatch})
			}
			break
		}
	}
	if origin == "" {
		if picks, ok := state.AIActivities[place.OSMKey]; ok && len(picks) > 0 {
			origin = model.ActivityOriginAI
			for _, choice := range picks {
				chosen = append(chosen, desiredActivity{Code: choice.Code, Minutes: choice.Minutes,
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

// desiredPlace is the row the import wants for one place; mergedDesiredState applies the
// person-versus-import ownership rule before it is written.
type desiredPlace struct {
	name, category, kind, province          string
	destinationID                           string
	lat, lon                                float64
	cost                                    *int64
	feeState, feeSource, feeCheckedOn       string
	website                                 string
	osmTags                                 string
	isBase, heldBack, seedImported          bool
	verificationStatus, operatingStatus     string
	hoursState, hoursSource, hoursCheckedOn string
	spans                                   [model.DaysPerWeek][]Span
	activities                              []desiredActivity
}

func desiredState(place Place, activities []desiredActivity, destinationID string) (desiredPlace, error) {
	tags, err := json.Marshal(place.OSMTags)
	if err != nil {
		return desiredPlace{}, fmt.Errorf("encode osm tags of %s: %w", place.Name, err)
	}
	desired := desiredPlace{
		name: place.Name, category: place.Category, kind: place.Kind,
		destinationID: destinationID, province: place.Province,
		lat: place.Lat, lon: place.Lon, website: place.Website, osmTags: string(tags),
		isBase: place.IsBase, heldBack: place.HeldBack, seedImported: true,
		verificationStatus: map[bool]string{true: model.PlaceVerificationUnverified, false: model.PlaceVerificationVerified}[place.HeldBack],
		operatingStatus:    place.OperatingStatus,
	}
	if desired.operatingStatus == "" {
		desired.operatingStatus = model.PlaceOperatingActive
	}
	if place.IsBase {
		desired.heldBack = false
		desired.verificationStatus = model.PlaceVerificationVerified
	}
	if place.Fee.State != model.PlaceFactUnknown && place.Fee.AmountVND != nil {
		amount := *place.Fee.AmountVND
		desired.cost = &amount
	}
	desired.feeState = place.Fee.State
	desired.feeSource = place.Fee.Source
	desired.feeCheckedOn = place.Fee.CheckedOn
	desired.spans = place.Hours.Spans
	desired.hoursState = place.Hours.State
	desired.hoursSource = place.Hours.Source
	desired.hoursCheckedOn = place.Hours.CheckedOn
	desired.activities = activities
	return desired, nil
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

func diffPlace(existing existingPlace, desired desiredPlace) bool {
	if existing.Name != desired.name || deref(existing.Category) != desired.category ||
		deref(existing.Kind) != desired.kind || deref(existing.DestinationID) != desired.destinationID ||
		deref(existing.Province) != desired.province || existing.Lat != desired.lat || existing.Lon != desired.lon ||
		!sameCost(existing.Cost, desired.cost) || existing.FeeState != desired.feeState ||
		deref(existing.FeeSource) != desired.feeSource || formatDate(existing.FeeCheckedOn) != desired.feeCheckedOn ||
		deref(existing.Website) != desired.website || existing.IsBase != desired.isBase ||
		existing.HeldBack != desired.heldBack || existing.HoursState != desired.hoursState ||
		deref(existing.HoursSource) != desired.hoursSource || formatDate(existing.HoursCheckedOn) != desired.hoursCheckedOn ||
		existing.OperatingStatus != desired.operatingStatus || existing.VerificationStatus != desired.verificationStatus ||
		existing.SeedImported != desired.seedImported {
		return true
	}
	if normalizedJSON(existing.OSMTags) != normalizedJSON([]byte(desired.osmTags)) {
		return true
	}
	if !sameWindows(existing.Windows, desired.spans) {
		return true
	}
	if !sameActivities(existing.Activities, desired.activities) {
		return true
	}
	return false
}

func sameCost(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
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

func sameWindows(a, b [model.DaysPerWeek][]Span) bool {
	for weekday := 0; weekday < model.DaysPerWeek; weekday++ {
		if len(a[weekday]) != len(b[weekday]) {
			return false
		}
		for index := range a[weekday] {
			if a[weekday][index] != b[weekday][index] {
				return false
			}
		}
	}
	return true
}

func sameActivities(a []existingActivity, b []desiredActivity) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index].Code != b[index].Code || a[index].Minutes != b[index].Minutes ||
			a[index].Origin != b[index].Origin || a[index].NearestMatch != b[index].NearestMatch {
			return false
		}
	}
	return true
}

func insertPlace(tx *gorm.DB, ctx context.Context, place Place, destinationID string, activities []desiredActivity) (string, error) {
	if err := tx.WithContext(ctx).Exec(`INSERT INTO reference_objects (ref_id) VALUES (?) ON CONFLICT (ref_id) DO NOTHING`,
		place.RefID).Error; err != nil {
		return "", fmt.Errorf("insert reference object of %s: %w", place.Name, err)
	}
	var placeID string
	feeKnown := place.Fee.State != model.PlaceFactUnknown && place.Fee.AmountVND != nil
	var cost any
	if feeKnown {
		cost = *place.Fee.AmountVND
	}
	osmTags, err := json.Marshal(place.OSMTags)
	if err != nil {
		return "", fmt.Errorf("encode osm tags of %s: %w", place.Name, err)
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
		place.RefID, place.Name, place.Category, place.Kind, destinationID, place.Province,
		fmt.Sprintf("SRID=4326;POINT(%v %v)", place.Lon, place.Lat), place.Website,
		string(osmTags), cost,
		place.Fee.State, place.Fee.Source, place.Fee.CheckedOn, place.IsBase, place.HeldBack,
		place.Hours.State, place.Hours.Source, place.Hours.CheckedOn,
		verificationOf(place), place.OperatingStatus).Scan(&placeID).Error
	if result != nil {
		return "", fmt.Errorf("insert place %s: %w", place.Name, result)
	}
	if err := replaceWindows(tx, ctx, placeID, place.Hours.Spans); err != nil {
		return "", err
	}
	if err := replaceActivities(tx, ctx, placeID, activities); err != nil {
		return "", err
	}
	return placeID, nil
}

func verificationOf(place Place) string {
	if place.IsBase || !place.HeldBack {
		return model.PlaceVerificationVerified
	}
	return model.PlaceVerificationUnverified
}

func updatePlace(tx *gorm.DB, ctx context.Context, existing existingPlace, desired desiredPlace, place Place) (string, error) {
	var cost any
	if desired.cost != nil {
		cost = *desired.cost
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
		desired.name, desired.category, desired.kind, desired.destinationID, desired.province,
		fmt.Sprintf("SRID=4326;POINT(%v %v)", desired.lon, desired.lat), desired.website,
		desired.osmTags, cost, desired.feeState, desired.feeSource, desired.feeCheckedOn,
		desired.isBase, desired.heldBack,
		desired.hoursState, desired.hoursSource, desired.hoursCheckedOn,
		desired.seedImported, desired.verificationStatus, desired.operatingStatus, existing.PlaceID)
	if result.Error != nil {
		return "", fmt.Errorf("update place %s: %w", place.Name, result.Error)
	}
	if err := replaceWindows(tx, ctx, existing.PlaceID, desired.spans); err != nil {
		return "", err
	}
	if err := replaceActivities(tx, ctx, existing.PlaceID, desired.activities); err != nil {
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

func replaceActivities(tx *gorm.DB, ctx context.Context, placeID string, activities []desiredActivity) error {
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
