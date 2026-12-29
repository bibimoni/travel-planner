package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const secondsPerMinute = 60.0

// Valhalla refuses a whole request when one of its locations has no road near it or no way to the others:
// https://valhalla.github.io/valhalla/api/route/api-reference/#internal-error-codes-and-conditions
var valhallaNoRoadCodes = []int{
	170, // locations are in unconnected regions
	171, // no suitable edges near location
	441, // location is unreachable
	442, // no path could be found for input
}

type ValhallaConfig struct {
	BaseURL          string
	Timeout          time.Duration
	MaxResponseBytes int64
	// RadiusM and MinReachability are sent with every location, see roads in config/api/config.yaml.
	RadiusM         int
	MinReachability int
}

type valhalla struct {
	config ValhallaConfig
	client *http.Client
}

// NewValhalla asks a Valhalla server for matrices (https://valhalla.github.io/valhalla/api/matrix/) and paths
// (https://valhalla.github.io/valhalla/api/route/api-reference/).
func NewValhalla(config ValhallaConfig) service.RoadRouter {
	return &valhalla{config: config, client: &http.Client{Timeout: config.Timeout}}
}

type valhallaLocation struct {
	Lat                 float64 `json:"lat"`
	Lon                 float64 `json:"lon"`
	Radius              int     `json:"radius"`
	MinimumReachability int     `json:"minimum_reachability"`
}

type valhallaError struct {
	Code    int    `json:"error_code"`
	Message string `json:"error"`
}

func (e valhallaError) Error() string { return fmt.Sprintf("valhalla error %d: %s", e.Code, e.Message) }

func (v *valhalla) Matrix(ctx context.Context, costing string, sources, targets []service.RoadPoint) ([][]*service.RoadLeg, error) {
	legs, err := v.ask(ctx, costing, sources, targets)
	var refused valhallaError
	if !errors.As(err, &refused) || !slices.Contains(valhallaNoRoadCodes, refused.Code) {
		return legs, err
	}
	// Halve the longer side until the pairs without a road stand alone, so the others keep theirs.
	switch {
	case len(sources) == 1 && len(targets) == 1:
		return [][]*service.RoadLeg{{nil}}, nil
	case len(sources) >= len(targets):
		half := len(sources) / 2
		first, err := v.Matrix(ctx, costing, sources[:half], targets)
		if err != nil {
			return nil, err
		}
		second, err := v.Matrix(ctx, costing, sources[half:], targets)
		return append(first, second...), err
	default:
		half := len(targets) / 2
		left, err := v.Matrix(ctx, costing, sources, targets[:half])
		if err != nil {
			return nil, err
		}
		right, err := v.Matrix(ctx, costing, sources, targets[half:])
		if err != nil {
			return nil, err
		}
		for i := range left {
			left[i] = append(left[i], right[i]...)
		}
		return left, nil
	}
}

func (v *valhalla) ask(ctx context.Context, costing string, sources, targets []service.RoadPoint) ([][]*service.RoadLeg, error) {
	body, err := v.post(ctx, "matrix", "/sources_to_targets", map[string]any{
		"sources": v.locations(sources), "targets": v.locations(targets),
		"costing": costing, "units": "kilometers", "verbose": false,
	})
	if err != nil {
		return nil, err
	}
	var answer struct {
		Table struct {
			Durations [][]*float64 `json:"durations"`
			Distances [][]*float64 `json:"distances"`
		} `json:"sources_to_targets"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return nil, fmt.Errorf("decode matrix response: %w", err)
	}
	durations, distances := answer.Table.Durations, answer.Table.Distances
	if len(durations) != len(sources) || len(distances) != len(sources) {
		return nil, fmt.Errorf("matrix response has %d and %d rows for %d sources", len(durations), len(distances), len(sources))
	}
	legs := make([][]*service.RoadLeg, len(sources))
	for i := range sources {
		if len(durations[i]) != len(targets) || len(distances[i]) != len(targets) {
			return nil, fmt.Errorf("matrix response has %d and %d columns for %d targets", len(durations[i]), len(distances[i]), len(targets))
		}
		legs[i] = make([]*service.RoadLeg, len(targets))
		for j := range targets {
			if durations[i][j] != nil && distances[i][j] != nil {
				legs[i][j] = &service.RoadLeg{Minutes: *durations[i][j] / secondsPerMinute, KM: *distances[i][j]}
			}
		}
	}
	return legs, nil
}

// Path returns the shape of the road from one place to another, a polyline of precision 6.
func (v *valhalla) Path(ctx context.Context, costing string, from, to service.RoadPoint) (string, error) {
	body, err := v.post(ctx, "route", "/route", map[string]any{
		"locations": v.locations([]service.RoadPoint{from, to}), "costing": costing, "directions_type": "none",
	})
	if err != nil {
		return "", err
	}
	var answer struct {
		Trip struct {
			Legs []struct {
				Shape string `json:"shape"`
			} `json:"legs"`
		} `json:"trip"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return "", fmt.Errorf("decode route response: %w", err)
	}
	if len(answer.Trip.Legs) != 1 || answer.Trip.Legs[0].Shape == "" {
		return "", fmt.Errorf("route response has no shape of one leg")
	}
	return answer.Trip.Legs[0].Shape, nil
}

func (v *valhalla) post(ctx context.Context, what, path string, asked map[string]any) ([]byte, error) {
	encoded, err := json.Marshal(asked)
	if err != nil {
		return nil, fmt.Errorf("encode %s request: %w", what, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(v.config.BaseURL, "/")+path, bytes.NewReader(encoded))
	if err != nil {
		return nil, fmt.Errorf("create %s request: %w", what, err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := v.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%s request: %w", what, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, v.config.MaxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %s response: %w", what, err)
	}
	if int64(len(body)) > v.config.MaxResponseBytes {
		return nil, fmt.Errorf("%s response exceeds %d bytes", what, v.config.MaxResponseBytes)
	}
	if response.StatusCode != http.StatusOK {
		var refused valhallaError
		if json.Unmarshal(body, &refused) == nil && refused.Code != 0 {
			return nil, refused
		}
		return nil, fmt.Errorf("valhalla returned %s: %s", response.Status, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func (v *valhalla) locations(points []service.RoadPoint) []valhallaLocation {
	locations := make([]valhallaLocation, 0, len(points))
	for _, point := range points {
		locations = append(locations, valhallaLocation{Lat: point.Lat, Lon: point.Lon,
			Radius: v.config.RadiusM, MinimumReachability: v.config.MinReachability})
	}
	return locations
}
