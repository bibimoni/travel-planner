// Package seed loads the curated Hoàn Kiếm place data into `places`.
//
// One importer, idempotent by OSM id: run twice, get the same rows. The source file is
// an `spip-instance/1` from the research branch (ODbL; see PROVENANCE.md and NOTICE in
// the same folder), so the seed test can compare the stored rows against the source it
// came from.
package seed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"

	"gorm.io/gorm"
)

// Provenance is copied onto every seeded place from the instance's own block.
type Provenance struct {
	License         string `json:"license"`
	LicenseURL      string `json:"license_url"`
	SourceSnapshot  string `json:"source_snapshot"`
	SnapshotTakenAt string `json:"snapshot_retrieved_at"`
	OSMTimestamp    string `json:"osm_base_timestamp"`
}

// Place is one seeded ĐỊA ĐIỂM.
type Place struct {
	RefID            string // uuid of the place row (places.ref_id)
	OSMType          string
	OSMID            int64
	Name             string
	Category         string // OSM tourism/historic key as the instance built it
	Lat              float64
	Lon              float64
	IsBase           bool   // the trip's start/end lodging, not a visit
	OpeningHours     []Span // that place's first-day windows, one per weekday
	SourceVisitMin   int    // visit_duration_min in the source
	VisitMin         int    // duration stored for the solver (minimum 1 minute)
	SourceFee        float64
	FeeKind          string
	CostVND          int64
	Capacity         *int
	ODbLLicense      string
	ODbLLicenseURL   string
	SourceInstanceID string
}

// Span is an opening window in minutes after midnight; the same window repeats every
// day because the seed's "daily schedule" is its day-1 windows.
type Span struct {
	OpenMinute  int `json:"open_minute"`
	CloseMinute int `json:"close_minute"`
}

// State is what the importer reads from the source file.
type State struct {
	InstanceID string
	Provenance Provenance
	Places     []Place
}

// MoneyUnitVNDError reports a worker config without a usable money unit.
var ErrMoneyUnit = errors.New("worker config has no solver.money_unit_vnd")

// MoneyUnitVND reads `solver.money_unit_vnd` from config/worker/config.yaml, the one key
// the worker and the seed both convert fees and budgets with. Read with a line scan: the
// worker config has no other reader in Go, and a full YAML dependency for one integer is
// not worth it.
//
// shortcut: a line regexp, so a commented or reordered copy of the key would be read
// wrong; the value is a plain top-level integer of a file only the operator edits.
// Upgrade: parse the YAML if the seed ever needs a second key from that file.
func MoneyUnitVND(path string) (int64, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("read worker config: %w", err)
	}
	pattern := regexp.MustCompile(`(?m)^\s*money_unit_vnd:\s*(\d+)\s*$`)
	match := pattern.FindSubmatch(raw)
	if match == nil {
		return 0, ErrMoneyUnit
	}
	unit, err := strconv.ParseInt(string(match[1]), 10, 64)
	if err != nil || unit <= 0 {
		return 0, ErrMoneyUnit
	}
	return unit, nil
}

// Read parses the seed instance; the money unit converts its fees and budget into VND
// (the seed is written in thousands of đồng).
func Read(path string, moneyUnitVND int64) (State, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return State{}, fmt.Errorf("read seed file: %w", err)
	}
	var document struct {
		ID         string     `json:"id"`
		Provenance Provenance `json:"provenance"`
		Places     []struct {
			ID       string             `json:"id"`
			Name     string             `json:"name"`
			Kind     string             `json:"kind"`
			Lat      float64            `json:"lat"`
			Lon      float64            `json:"lon"`
			Duration int                `json:"duration"`
			Fee      float64            `json:"fee"`
			FeeKind  string             `json:"fee_kind"`
			Windows  map[string][][]int `json:"windows"`
			Capacity *int               `json:"capacity"`
			Category string             `json:"category"`
			Meta     struct {
				OSMType string `json:"osm_type"`
				OSMID   int64  `json:"osm_id"`
			} `json:"meta"`
		} `json:"places"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return State{}, fmt.Errorf("parse seed file: %w", err)
	}
	if document.ID == "" || document.Provenance.License == "" {
		return State{}, errors.New("seed file has no id or no license block")
	}

	state := State{InstanceID: document.ID, Provenance: document.Provenance}
	for _, place := range document.Places {
		if place.Meta.OSMID == 0 || place.Meta.OSMType == "" {
			return State{}, fmt.Errorf("place %s has no OSM id", place.ID)
		}
		visitMinutes := place.Duration
		if visitMinutes < 1 {
			visitMinutes = visitMinutesAtLeastOne
		}
		spans := make([]Span, 0, len(place.Windows["1"]))
		for _, window := range place.Windows["1"] {
			spans = append(spans, Span{OpenMinute: window[0], CloseMinute: window[1]})
		}
		if place.Kind != "base" && len(spans) == 0 {
			return State{}, fmt.Errorf("place %s has no day-1 window to seed a schedule from", place.ID)
		}
		state.Places = append(state.Places, Place{
			RefID:            placeRefID(place.Meta.OSMType, place.Meta.OSMID),
			OSMType:          place.Meta.OSMType,
			OSMID:            place.Meta.OSMID,
			Name:             place.Name,
			Category:         place.Category,
			Lat:              place.Lat,
			Lon:              place.Lon,
			IsBase:           place.Kind == "base",
			OpeningHours:     spans,
			SourceVisitMin:   place.Duration,
			VisitMin:         visitMinutes,
			SourceFee:        place.Fee,
			FeeKind:          place.FeeKind,
			CostVND:          int64(place.Fee * float64(moneyUnitVND)),
			Capacity:         place.Capacity,
			ODbLLicense:      document.Provenance.License,
			ODbLLicenseURL:   document.Provenance.LicenseURL,
			SourceInstanceID: document.ID,
		})
	}
	return state, nil
}

// visitMinutesAtLeastOne keeps places.visit_duration_min meaningful for places the
// instance gives no dwell time (bases); the solver ignores it for them.
const visitMinutesAtLeastOne = 1

// Importer owns the `places` rows the seed inserts.
type Importer struct {
	db *gorm.DB
}

func NewImporter(db *gorm.DB) *Importer {
	return &Importer{db: db}
}

type placeRow struct {
	PlaceID          string  `gorm:"column:place_id;primaryKey;default:gen_random_uuid()"`
	RefID            string  `gorm:"column:ref_id;type:uuid"`
	Name             string  `gorm:"column:name"`
	Category         *string `gorm:"column:category"`
	Location         string  `gorm:"column:location"`
	OpeningHours     string  `gorm:"column:opening_hours"`
	OSMTags          string  `gorm:"column:osm_tags"`
	Cost             *int64  `gorm:"column:cost"`
	VisitDurationMin *int    `gorm:"column:visit_duration_min"`
}

func (placeRow) TableName() string { return "places" }

// Import upserts every place by OSM id and reports how many rows changed. A second run
// over the same file writes the same values, so nothing changes.
func (i *Importer) Import(ctx context.Context, state State) (changed int, err error) {
	err = i.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, place := range state.Places {
			osmTags, err := json.Marshal(map[string]any{
				"osm_type":           place.OSMType,
				"osm_id":             place.OSMID,
				"is_base":            place.IsBase,
				"fee_kind":           place.FeeKind,
				"source_visit_min":   place.SourceVisitMin,
				"capacity":           place.Capacity,
				"source_instance_id": place.SourceInstanceID,
			})
			if err != nil {
				return fmt.Errorf("encode osm tags of %s: %w", place.Name, err)
			}
			openingHours, err := json.Marshal(place.OpeningHours)
			if err != nil {
				return fmt.Errorf("encode opening hours of %s: %w", place.Name, err)
			}
			row := placeRow{
				RefID:            place.RefID,
				Name:             place.Name,
				Category:         nullable(place.Category),
				Location:         fmt.Sprintf("SRID=4326;POINT(%v %v)", place.Lon, place.Lat),
				OpeningHours:     string(openingHours),
				OSMTags:          string(osmTags),
				Cost:             &place.CostVND,
				VisitDurationMin: &place.VisitMin,
			}
			// Every place is a member of the ĐỐI TƯỢNG THAM CHIẾU union (places.ref_id FK).
			if err := tx.Exec(`INSERT INTO reference_objects (ref_id) VALUES (?) ON CONFLICT (ref_id) DO NOTHING`,
				row.RefID).Error; err != nil {
				return fmt.Errorf("insert reference object of %s: %w", place.Name, err)
			}
			result := tx.Exec(`
				INSERT INTO places (ref_id, name, category, location, opening_hours, osm_tags, cost, visit_duration_min)
				VALUES (?, ?, ?, ST_GeogFromText(?), ?::jsonb, ?::jsonb, ?, ?)
				ON CONFLICT (ref_id) DO UPDATE SET
					name = EXCLUDED.name,
					category = EXCLUDED.category,
					location = EXCLUDED.location,
					opening_hours = EXCLUDED.opening_hours,
					osm_tags = EXCLUDED.osm_tags,
					cost = EXCLUDED.cost,
					visit_duration_min = EXCLUDED.visit_duration_min,
					updated_at = now()
				WHERE (places.name, places.category, places.location, places.opening_hours,
				       places.osm_tags, places.cost, places.visit_duration_min)
				      IS DISTINCT FROM
				      (EXCLUDED.name, EXCLUDED.category, EXCLUDED.location, EXCLUDED.opening_hours,
				       EXCLUDED.osm_tags, EXCLUDED.cost, EXCLUDED.visit_duration_min)`,
				row.RefID, row.Name, row.Category, row.Location, row.OpeningHours, row.OSMTags,
				row.Cost, row.VisitDurationMin)
			if result.Error != nil {
				return fmt.Errorf("upsert place %s: %w", place.Name, result.Error)
			}
			changed += int(result.RowsAffected)
		}
		return nil
	})
	return changed, err
}

func nullable(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
