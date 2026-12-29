package platform_test

import (
	"context"
	"encoding/json"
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
		durations, distances := [][]any{}, [][]any{}
		for _, from := range asked.Sources {
			var minutes, km []any
			for _, to := range asked.Targets {
				if from.Lat == offRoad || to.Lat == offRoad {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"error_code":171,"error":"No suitable edges near location","status_code":400,"status":"Bad Request"}`))
					return
				}
				if from.Lat == 1 && to.Lat == 2 {
					minutes, km = append(minutes, nil), append(km, nil)
					continue
				}
				minutes, km = append(minutes, 60*(from.Lat+to.Lat)), append(km, from.Lat+to.Lat+0.5)
			}
			durations, distances = append(durations, minutes), append(distances, km)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"algorithm": "costmatrix", "units": "kilometers",
			"sources_to_targets": map[string]any{"durations": durations, "distances": distances}})
	}))
	defer server.Close()
	router := platform.NewValhalla(platform.ValhallaConfig{BaseURL: server.URL, Timeout: time.Second, MaxResponseBytes: 1 << 20, RadiusM: 7, MinReachability: 9})

	points := []service.RoadPoint{{Lat: 1}, {Lat: 2}, {Lat: 3}}
	legs, err := router.Matrix(context.Background(), "motor_scooter", points, points)
	require.NoError(t, err)
	assert.Equal(t, 1, requests)
	assert.Nil(t, legs[0][1], "null is a pair without a road")
	assert.Equal(t, &service.RoadLeg{Minutes: 3, KM: 3.5}, legs[1][0])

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
		"wrong size":     {http.StatusOK, `{"sources_to_targets":{"durations":[[1]],"distances":[[1]]}}`},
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

// https://valhalla.github.io/valhalla/api/route/api-reference/: two locations give one leg with an encoded shape.
func TestValhallaPathReadsTheShapeAndReportsAHole(t *testing.T) {
	for name, answer := range map[string]struct {
		status      int
		body, shape string
	}{
		"a road":       {http.StatusOK, `{"trip":{"legs":[{"shape":"_p~iF~ps|U_ulLnnqC"}]}}`, "_p~iF~ps|U_ulLnnqC"},
		"no path":      {http.StatusBadRequest, `{"error_code":442,"error":"No path could be found for input"}`, ""},
		"no shape":     {http.StatusOK, `{"trip":{"legs":[{}]}}`, ""},
		"no leg":       {http.StatusOK, `{"trip":{"legs":[]}}`, ""},
		"not Valhalla": {http.StatusBadGateway, `<html>`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/route", r.URL.Path)
				var asked struct {
					Locations []struct {
						Lat, Lon            float64
						Radius              int
						MinimumReachability int `json:"minimum_reachability"`
					}
					Costing        string
					DirectionsType string `json:"directions_type"`
				}
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&asked))
				assert.Equal(t, "auto", asked.Costing)
				assert.Equal(t, "none", asked.DirectionsType)
				if assert.Len(t, asked.Locations, 2) {
					assert.Equal(t, 1.0, asked.Locations[0].Lat)
					assert.Equal(t, 4.0, asked.Locations[1].Lon)
					assert.Equal(t, 7, asked.Locations[1].Radius)
					assert.Equal(t, 9, asked.Locations[1].MinimumReachability)
				}
				w.WriteHeader(answer.status)
				_, _ = w.Write([]byte(answer.body))
			}))
			defer server.Close()
			router := platform.NewValhalla(platform.ValhallaConfig{BaseURL: server.URL, Timeout: time.Second, MaxResponseBytes: 1 << 20, RadiusM: 7, MinReachability: 9})
			shape, err := router.Path(context.Background(), "auto", service.RoadPoint{Lat: 1, Lon: 2}, service.RoadPoint{Lat: 3, Lon: 4})
			assert.Equal(t, answer.shape, shape)
			assert.Equal(t, answer.shape == "", err != nil, err)
		})
	}
}
