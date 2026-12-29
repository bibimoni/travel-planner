package service

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// roadFileSchema names the format of the data file that carries road times between machines.
const (
	roadFileSchema      = "harmotrek-roads/2"
	roadFileAttribution = "© OpenStreetMap contributors, ODbL 1.0; routed with Valhalla"
	secondsPerMinute    = 60.0
	// samePositionDegrees is about a centimetre: a place further from its position in the file has moved.
	samePositionDegrees = 1e-7
	// An encoded polyline writes each number in 5-bit chunks as the bytes '?' to '~', in millionths of a degree.
	polylineOffset   = '?'
	polylineLast     = '~'
	polylineMaxShift = 30
	polylineScale    = 1e6
)

// RoadPoint is a position the router starts from or goes to.
type RoadPoint struct {
	Lat float64
	Lon float64
}

// RoadLeg is the road between two places, before any hourly factor.
type RoadLeg struct {
	Minutes float64
	KM      float64
}

// RoadRouter answers the road from every source to every target, nil where there is none, and the path of one road as
// an encoded polyline of precision 6.
type RoadRouter interface {
	Matrix(ctx context.Context, costing string, sources, targets []RoadPoint) ([][]*RoadLeg, error)
	Path(ctx context.Context, costing string, from, to RoadPoint) (string, error)
}

// RoadConfig names the router's costing model of each way of travelling, the most pairs one matrix request may ask and
// how many paths are asked at a time.
type RoadConfig struct {
	Costings    map[string]string
	BlockPairs  int
	PathWorkers int
}

// RoadRun is what the job did for one điểm đến and one way of travelling.
type RoadRun struct {
	Destination string
	Mode        string
	Computed    int
	// Paths counts the roads whose path was asked and stored.
	Paths int
	// NoRoad lists every computed pair without a road, as "from → to".
	NoRoad []string
}

// RoadFile carries the road times to databases that have no router.
type RoadFile struct {
	Schema       string                `json:"schema"`
	Attribution  string                `json:"attribution"`
	Destinations []RoadFileDestination `json:"destinations"`
}

type RoadFileDestination struct {
	Name   string                  `json:"name"`
	Places []RoadFilePlace         `json:"places"`
	Modes  map[string]RoadFileMode `json:"modes"`
}

type RoadFilePlace struct {
	Ref string  `json:"ref"`
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// RoadFileMode holds one row per place in the order of Places; null is a pair without a road. A path is an encoded
// polyline of precision 6.
type RoadFileMode struct {
	MapVersion string       `json:"map_version"`
	ComputedAt time.Time    `json:"computed_at"`
	Seconds    [][]*int     `json:"seconds"`
	KM         [][]*float64 `json:"km"`
	Paths      [][]*string  `json:"paths"`
}

// RoadImport is what a data file brought in.
type RoadImport struct {
	Pairs int
	// Skipped lists the places of the file that this database lacks or has at another position.
	Skipped []string
}

// RoadService owns the road times and distances computed ahead (docs/adr/0004).
type RoadService interface {
	// Around returns the roads of the configured ways of travelling in the điểm đến of the given places.
	Around(ctx context.Context, placeIDs []string) (RoadTable, error)
	// Paths returns the points, [lat, lon], of the stored roads among these; a road without a readable path is left out.
	Paths(ctx context.Context, keys []RoadKey) (map[RoadKey][][2]float64, error)
	// Compute asks the router for every road and path this map version lacks and reports each finished điểm đến and
	// mode. What is answered is stored at once, so a stopped run continues where it was.
	Compute(ctx context.Context, mapVersion string, done func(RoadRun)) error
	Export(ctx context.Context) (RoadFile, error)
	Import(ctx context.Context, file RoadFile) (RoadImport, error)
}

type roadService struct {
	roads  repository.RoadRepository
	places repository.PlaceRepository
	router RoadRouter
	config RoadConfig
}

func NewRoadService(roads repository.RoadRepository, places repository.PlaceRepository, router RoadRouter, config RoadConfig) RoadService {
	return &roadService{roads: roads, places: places, router: router, config: config}
}

// modes lists the configured ways of travelling in a fixed order.
func (s *roadService) modes() []string { return slices.Sorted(maps.Keys(s.config.Costings)) }

func (s *roadService) Around(ctx context.Context, placeIDs []string) (RoadTable, error) {
	pairs, err := s.roads.Around(ctx, placeIDs, s.modes())
	if err != nil {
		return RoadTable{}, err
	}
	table := RoadTable{Legs: make(map[RoadKey]RoadLeg, len(pairs))}
	for _, pair := range pairs {
		if pair.Minutes != nil && pair.KM != nil {
			table.Legs[RoadKey{From: pair.FromPlaceID, To: pair.ToPlaceID, Mode: pair.Mode}] = RoadLeg{Minutes: *pair.Minutes, KM: *pair.KM}
		}
	}
	return table, nil
}

func (s *roadService) Paths(ctx context.Context, keys []RoadKey) (map[RoadKey][][2]float64, error) {
	wanted := make([][]any, 0, len(keys))
	for _, key := range keys {
		wanted = append(wanted, []any{key.From, key.To, key.Mode})
	}
	pairs, err := s.roads.Paths(ctx, wanted)
	if err != nil {
		return nil, err
	}
	paths := make(map[RoadKey][][2]float64, len(pairs))
	for _, pair := range pairs {
		points, err := decodePolyline(*pair.Path)
		if err != nil {
			logger.Get(ctx).Error().Err(err).Str("from_place_id", pair.FromPlaceID).Str("to_place_id", pair.ToPlaceID).
				Str("mode", pair.Mode).Msg("stored road path cannot be read")
			continue
		}
		paths[RoadKey{From: pair.FromPlaceID, To: pair.ToPlaceID, Mode: pair.Mode}] = points
	}
	return paths, nil
}

// decodePolyline reads Valhalla's encoded shape into [lat, lon] points: https://valhalla.github.io/valhalla/decoding/
func decodePolyline(encoded string) ([][2]float64, error) {
	var points [][2]float64
	var at [2]int64
	for i := 0; i < len(encoded); {
		for axis := range at {
			var bits uint64
			for shift := 0; ; shift += 5 {
				if i >= len(encoded) || shift > polylineMaxShift || encoded[i] < polylineOffset || encoded[i] > polylineLast {
					return nil, fmt.Errorf("encoded path is broken at byte %d of %d", i, len(encoded))
				}
				chunk := uint64(encoded[i] - polylineOffset)
				i++
				bits |= (chunk & 0x1f) << shift
				if chunk < 0x20 {
					break
				}
			}
			delta := int64(bits >> 1)
			if bits&1 != 0 {
				delta = ^delta
			}
			at[axis] += delta
		}
		points = append(points, [2]float64{float64(at[0]) / polylineScale, float64(at[1]) / polylineScale})
	}
	if len(points) == 0 {
		return nil, errors.New("encoded path is empty")
	}
	return points, nil
}

// destinationPlaces lists the usable places and hotels of every điểm đến.
func (s *roadService) destinationPlaces(ctx context.Context) ([]model.Destination, map[string][]repository.PlaceRow, error) {
	destinations, err := s.places.Destinations(ctx)
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.places.List(ctx)
	if err != nil {
		return nil, nil, err
	}
	byDestination := map[string][]repository.PlaceRow{}
	for _, row := range rows {
		byDestination[row.DestinationID] = append(byDestination[row.DestinationID], row)
	}
	return destinations, byDestination, nil
}

func (s *roadService) Compute(ctx context.Context, mapVersion string, done func(RoadRun)) error {
	destinations, places, err := s.destinationPlaces(ctx)
	if err != nil {
		return err
	}
	for _, destination := range destinations {
		for _, mode := range s.modes() {
			run, err := s.computeMode(ctx, destination, places[destination.ID], mode, mapVersion)
			if err != nil {
				return fmt.Errorf("roads of %s by %s: %w", destination.Name, mode, err)
			}
			done(run)
		}
	}
	return nil
}

func (s *roadService) computeMode(ctx context.Context, destination model.Destination, places []repository.PlaceRow, mode, mapVersion string) (RoadRun, error) {
	run := RoadRun{Destination: destination.Name, Mode: mode}
	stored, err := s.roads.List(ctx, destination.ID, mode, false)
	if err != nil {
		return run, err
	}
	have := make(map[RoadKey]bool, len(stored))
	for _, pair := range stored {
		if pair.MapVersion == mapVersion {
			have[RoadKey{From: pair.FromPlaceID, To: pair.ToPlaceID}] = true
		}
	}
	var pairs []repository.RoadPair
	for _, block := range missingBlocks(places, have, s.config.BlockPairs) {
		legs, err := s.router.Matrix(ctx, s.config.Costings[mode], roadPoints(block.sources), roadPoints(block.targets))
		if err != nil {
			return run, err
		}
		for i, source := range block.sources {
			for j, target := range block.targets {
				if source.PlaceID == target.PlaceID || have[RoadKey{From: source.PlaceID, To: target.PlaceID}] {
					continue
				}
				pair := repository.RoadPair{FromPlaceID: source.PlaceID, ToPlaceID: target.PlaceID, Mode: mode, MapVersion: mapVersion}
				if leg := legs[i][j]; leg != nil {
					pair.Minutes, pair.KM = &leg.Minutes, &leg.KM
				} else {
					run.NoRoad = append(run.NoRoad, source.Name+" → "+target.Name)
				}
				pairs = append(pairs, pair)
			}
		}
	}
	now := time.Now()
	for i := range pairs {
		pairs[i].ComputedAt = now
	}
	run.Computed = len(pairs)
	// The times are stored before any path, so a run that stops among the paths never asks them again.
	if err := s.roads.Save(ctx, pairs); err != nil {
		return run, err
	}
	run.Paths, err = s.computePaths(ctx, destination, places, mode, mapVersion)
	return run, err
}

// computePaths asks the path of every road that lacks one, a few at a time, and stores each as it arrives.
func (s *roadService) computePaths(ctx context.Context, destination model.Destination, places []repository.PlaceRow, mode, mapVersion string) (int, error) {
	pathless, err := s.roads.Pathless(ctx, destination.ID, mode, mapVersion)
	if err != nil {
		return 0, err
	}
	byID := make(map[string]repository.PlaceRow, len(places))
	for _, place := range places {
		byID[place.PlaceID] = place
	}
	var done atomic.Int64
	group, running := errgroup.WithContext(ctx)
	group.SetLimit(s.config.PathWorkers)
	for _, pair := range pathless {
		from, fromUsable := byID[pair.FromPlaceID]
		to, toUsable := byID[pair.ToPlaceID]
		// A road of a place no plan may use any more needs no path.
		if !fromUsable || !toUsable {
			continue
		}
		if running.Err() != nil {
			break
		}
		group.Go(func() error {
			points := roadPoints([]repository.PlaceRow{from, to})
			shape, err := s.router.Path(running, s.config.Costings[mode], points[0], points[1])
			if err == nil {
				_, err = decodePolyline(shape)
			}
			if err != nil {
				return fmt.Errorf("path %s → %s: %w", from.Name, to.Name, err)
			}
			pair.Path = &shape
			// An answer that is here is kept even when another request just failed or the job is being stopped.
			if err := s.roads.SavePath(context.WithoutCancel(running), pair); err != nil {
				return err
			}
			done.Add(1)
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return int(done.Load()), err
	}
	return int(done.Load()), ctx.Err()
}

type roadBlock struct{ sources, targets []repository.PlaceRow }

// missingBlocks groups the places that lack the same targets and cuts the groups into blocks of at most limit pairs.
func missingBlocks(places []repository.PlaceRow, have map[RoadKey]bool, limit int) []roadBlock {
	var groups []roadBlock
	index := map[string]int{}
	for _, source := range places {
		var targets []repository.PlaceRow
		var ids []string
		for _, target := range places {
			if source.PlaceID != target.PlaceID && !have[RoadKey{From: source.PlaceID, To: target.PlaceID}] {
				targets = append(targets, target)
				ids = append(ids, target.PlaceID)
			}
		}
		if len(targets) == 0 {
			continue
		}
		key := strings.Join(ids, " ")
		if len(targets) == len(places)-1 {
			// Asking for itself as well lets all places without any road share one square block.
			targets, key = places, "all"
		}
		at, seen := index[key]
		if !seen {
			at = len(groups)
			index[key] = at
			groups = append(groups, roadBlock{targets: targets})
		}
		groups[at].sources = append(groups[at].sources, source)
	}
	var blocks []roadBlock
	side := max(1, int(math.Sqrt(float64(limit))))
	for _, group := range groups {
		for targets := range slices.Chunk(group.targets, min(limit, max(side, limit/len(group.sources)))) {
			for sources := range slices.Chunk(group.sources, limit/len(targets)) {
				blocks = append(blocks, roadBlock{sources: sources, targets: targets})
			}
		}
	}
	return blocks
}

func roadPoints(places []repository.PlaceRow) []RoadPoint {
	points := make([]RoadPoint, 0, len(places))
	for _, place := range places {
		points = append(points, RoadPoint{Lat: place.Lat, Lon: place.Lon})
	}
	return points
}

func (s *roadService) Export(ctx context.Context) (RoadFile, error) {
	file := RoadFile{Schema: roadFileSchema, Attribution: roadFileAttribution}
	destinations, places, err := s.destinationPlaces(ctx)
	if err != nil {
		return file, err
	}
	var incomplete []error
	for _, destination := range destinations {
		out := RoadFileDestination{Name: destination.Name, Modes: map[string]RoadFileMode{}}
		for _, place := range places[destination.ID] {
			out.Places = append(out.Places, RoadFilePlace{Ref: place.RefID, Lat: place.Lat, Lon: place.Lon})
		}
		for _, mode := range s.modes() {
			stored, err := s.roads.List(ctx, destination.ID, mode, true)
			if err != nil {
				return file, err
			}
			table, err := fileMode(places[destination.ID], stored)
			if err != nil {
				incomplete = append(incomplete, fmt.Errorf("%s by %s: %w", destination.Name, mode, err))
			}
			out.Modes[mode] = table
		}
		file.Destinations = append(file.Destinations, out)
	}
	return file, errors.Join(incomplete...)
}

// fileMode refuses a half-computed table: in the file, a pair without a value means that there is no road.
func fileMode(places []repository.PlaceRow, stored []repository.RoadPair) (RoadFileMode, error) {
	byKey := make(map[RoadKey]repository.RoadPair, len(stored))
	for _, pair := range stored {
		byKey[RoadKey{From: pair.FromPlaceID, To: pair.ToPlaceID}] = pair
	}
	var out RoadFileMode
	for _, source := range places {
		seconds, km, paths := make([]*int, len(places)), make([]*float64, len(places)), make([]*string, len(places))
		for j, target := range places {
			if source.PlaceID == target.PlaceID {
				continue
			}
			pair, ok := byKey[RoadKey{From: source.PlaceID, To: target.PlaceID}]
			if !ok {
				return out, fmt.Errorf("%s → %s is not computed", source.Name, target.Name)
			}
			if out.MapVersion == "" {
				out.MapVersion = pair.MapVersion
			}
			if pair.MapVersion != out.MapVersion {
				return out, fmt.Errorf("computed on two maps, %s and %s", out.MapVersion, pair.MapVersion)
			}
			if pair.ComputedAt.After(out.ComputedAt) {
				out.ComputedAt = pair.ComputedAt.UTC()
			}
			if pair.Minutes != nil {
				if pair.Path == nil {
					return out, fmt.Errorf("%s → %s has no path", source.Name, target.Name)
				}
				paths[j] = pair.Path
				rounded := int(math.Round(*pair.Minutes * secondsPerMinute))
				seconds[j], km[j] = &rounded, pair.KM
			}
		}
		out.Seconds, out.KM, out.Paths = append(out.Seconds, seconds), append(out.KM, km), append(out.Paths, paths)
	}
	return out, nil
}

func (s *roadService) Import(ctx context.Context, file RoadFile) (RoadImport, error) {
	var report RoadImport
	if file.Schema != roadFileSchema {
		return report, fmt.Errorf("road file has schema %q, want %q", file.Schema, roadFileSchema)
	}
	rows, err := s.places.All(ctx)
	if err != nil {
		return report, err
	}
	byRef := make(map[string]repository.PlaceRow, len(rows))
	for _, row := range rows {
		byRef[row.RefID] = row
	}
	var pairs []repository.RoadPair
	for _, destination := range file.Destinations {
		ids := make([]string, len(destination.Places))
		for i, place := range destination.Places {
			row, ok := byRef[place.Ref]
			if !ok || math.Abs(row.Lat-place.Lat) > samePositionDegrees || math.Abs(row.Lon-place.Lon) > samePositionDegrees {
				report.Skipped = append(report.Skipped, place.Ref)
				continue
			}
			ids[i] = row.PlaceID
		}
		for _, mode := range slices.Sorted(maps.Keys(destination.Modes)) {
			table := destination.Modes[mode]
			found, err := table.pairs(ids, mode)
			if err != nil {
				return report, fmt.Errorf("road file, %s by %s: %w", destination.Name, mode, err)
			}
			pairs = append(pairs, found...)
		}
	}
	report.Pairs = len(pairs)
	return report, s.roads.Save(ctx, pairs)
}

// pairs reads the table for the places with an id; an empty id is a place to skip.
func (t RoadFileMode) pairs(ids []string, mode string) ([]repository.RoadPair, error) {
	wrongSize := fmt.Errorf("the tables do not have one row and one column for each of the %d places", len(ids))
	if len(t.Seconds) != len(ids) || len(t.KM) != len(ids) || len(t.Paths) != len(ids) {
		return nil, wrongSize
	}
	var pairs []repository.RoadPair
	for i, from := range ids {
		if len(t.Seconds[i]) != len(ids) || len(t.KM[i]) != len(ids) || len(t.Paths[i]) != len(ids) {
			return nil, wrongSize
		}
		for j, to := range ids {
			if i == j || from == "" || to == "" {
				continue
			}
			pair := repository.RoadPair{FromPlaceID: from, ToPlaceID: to, Mode: mode, KM: t.KM[i][j],
				MapVersion: t.MapVersion, ComputedAt: t.ComputedAt}
			if seconds := t.Seconds[i][j]; seconds != nil {
				minutes := float64(*seconds) / secondsPerMinute
				pair.Minutes, pair.Path = &minutes, t.Paths[i][j]
			}
			pairs = append(pairs, pair)
		}
	}
	return pairs, nil
}
