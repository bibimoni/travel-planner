package platform_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// The answers follow Valhalla's matrix page ("Concise mode") and its error table:
// https://valhalla.github.io/valhalla/api/matrix/
func TestValhallaMatrixReadsRoadsAndIsolatesPlacesWithoutOne(t *testing.T) {
	const offRoad = 9.0 // a latitude the fake finds no road near
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		assert.Equal(t, "/sources_to_targets", r.URL.Path)
		var asked struct {
			Sources, Targets []struct {
				Lat, Lon            float64
				Radius              int
				MinimumReachability int `json:"minimum_reachability"`
			}
			Costing, Units string
			ShapeFormat    string `json:"shape_format"`
			Verbose        *bool
		}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&asked))
		assert.Equal(t, "motor_scooter", asked.Costing)
		assert.Equal(t, "kilometers", asked.Units)
		assert.Equal(t, false, *asked.Verbose)
		for _, location := range append(asked.Sources, asked.Targets...) {
			assert.Equal(t, 7, location.Radius)
			assert.Equal(t, 9, location.MinimumReachability)
		}
		assert.Equal(t, "polyline6", asked.ShapeFormat)
		durations, distances, shapes := [][]any{}, [][]any{}, [][]any{}
		for _, from := range asked.Sources {
			var minutes, km, paths []any
			for _, to := range asked.Targets {
				if from.Lat == offRoad || to.Lat == offRoad {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"error_code":171,"error":"No suitable edges near location","status_code":400,"status":"Bad Request"}`))
					return
				}
				if from.Lat == 1 && to.Lat == 2 {
					minutes, km, paths = append(minutes, nil), append(km, nil), append(paths, nil)
					continue
				}
				minutes, km, paths = append(minutes, 60*(from.Lat+to.Lat)), append(km, from.Lat+to.Lat+0.5), append(paths, fmt.Sprint(from.Lat, to.Lat))
			}
			durations, distances, shapes = append(durations, minutes), append(distances, km), append(shapes, paths)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"algorithm": "costmatrix", "units": "kilometers",
			"sources_to_targets": map[string]any{"durations": durations, "distances": distances, "shapes": shapes}})
	}))
	defer server.Close()
	router := platform.NewValhalla(platform.ValhallaConfig{BaseURL: server.URL, Timeout: time.Second, MaxResponseBytes: 1 << 20, RadiusM: 7, MinReachability: 9})

	points := []service.RoadPoint{{Lat: 1}, {Lat: 2}, {Lat: 3}}
	legs, err := router.Matrix(context.Background(), "motor_scooter", points, points)
	require.NoError(t, err)
	assert.Equal(t, 1, requests)
	assert.Nil(t, legs[0][1], "null is a pair without a road")
	assert.Equal(t, &service.RoadLeg{Minutes: 3, KM: 3.5, Path: "2 1"}, legs[1][0])

	points = append(points, service.RoadPoint{Lat: offRoad}, service.RoadPoint{Lat: 4})
	legs, err = router.Matrix(context.Background(), "motor_scooter", points, points)
	require.NoError(t, err)
	require.Len(t, legs, 5)
	for i, row := range legs {
		require.Len(t, row, 5)
		for j, leg := range row {
			if i == 3 || j == 3 || (i == 0 && j == 1) {
				assert.Nil(t, leg, "%d → %d", i, j)
			} else if assert.NotNil(t, leg, "%d → %d", i, j) {
				assert.Equal(t, points[i].Lat+points[j].Lat, leg.Minutes)
				assert.Equal(t, fmt.Sprint(points[i].Lat, points[j].Lat), leg.Path)
			}
		}
	}
}

func TestValhallaMatrixReportsOtherErrors(t *testing.T) {
	for name, answer := range map[string]struct {
		status int
		body   string
	}{
		"too many pairs": {http.StatusBadRequest, `{"error_code":150,"error":"Exceeded max locations: 50"}`},
		"not Valhalla":   {http.StatusBadGateway, `<html>`},
		"wrong size":     {http.StatusOK, `{"sources_to_targets":{"durations":[[1]],"distances":[[1]],"shapes":[["??"]]}}`},
		// Valhalla's timedistancematrix, see config/router/valhalla.json.
		"no shapes": {http.StatusOK, `{"sources_to_targets":{"durations":[[1,1],[1,1]],"distances":[[1,1],[1,1]]}}`},
		"no shape":  {http.StatusOK, `{"sources_to_targets":{"durations":[[1,1],[1,1]],"distances":[[1,1],[1,1]],"shapes":[["??",null],["??","??"]]}}`},
	} {
		t.Run(name, func(t *testing.T) {
			var requests int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests++
				w.WriteHeader(answer.status)
				_, _ = w.Write([]byte(answer.body))
			}))
			defer server.Close()
			router := platform.NewValhalla(platform.ValhallaConfig{BaseURL: server.URL, Timeout: time.Second, MaxResponseBytes: 1 << 20})
			points := []service.RoadPoint{{Lat: 1}, {Lat: 2}}
			_, err := router.Matrix(context.Background(), "auto", points, points)
			require.Error(t, err)
			assert.Equal(t, 1, requests, "an error that is not about the road is never taken for a missing road")
		})
	}
}
