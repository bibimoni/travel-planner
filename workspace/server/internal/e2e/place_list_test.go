package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_06_0001_Extra_PlacesCarryCoordinates(t *testing.T) {
	app, _, _ := newPlanApp(t)
	member := seedRequestUser(t, app, "map-places", "Hà")

	res := authorizedJSON(t, app, member.token, http.MethodGet, "/api/v1/map/places", nil)

	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	var envelope struct {
		Data []struct {
			ID       string  `json:"id"`
			Lat      float64 `json:"lat"`
			Lon      float64 `json:"lon"`
			Province string  `json:"province"`
		} `json:"data"`
	}
	decodeTestJSON(t, res, &envelope)
	require.NotEmpty(t, envelope.Data)
	for _, place := range envelope.Data {
		assert.NotZero(t, place.Lat)
		assert.NotZero(t, place.Lon)
		assert.NotEmpty(t, place.Province)
	}
}

func TestUC_06_0001_Extra_PlacesShowTodaysHours(t *testing.T) {
	app, _, _ := newPlanApp(t)
	member := seedRequestUser(t, app, "map-hours", "Hà")
	open, unknown := placeIDNamed(t, app, "Tháp Bút"), placeIDNamed(t, app, "Đoan Môn")
	setPlaceHours(t, app, open, [2]int{480, 1020})
	setPlaceHours(t, app, unknown, [2]int{480, 1020})
	require.NoError(t, app.DB.Exec("UPDATE places SET hours_state = 'unknown' WHERE place_id = ?", unknown).Error)

	res := authorizedJSON(t, app, member.token, http.MethodGet, "/api/v1/map/places", nil)

	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	type window struct {
		Open  int `json:"open_minute"`
		Close int `json:"close_minute"`
	}
	var envelope struct {
		Data []struct {
			ID      string   `json:"id"`
			Windows []window `json:"windows"`
		} `json:"data"`
	}
	decodeTestJSON(t, res, &envelope)
	found := map[string][]window{}
	for _, place := range envelope.Data {
		found[place.ID] = place.Windows
	}
	assert.Equal(t, []window{{480, 1020}}, found[open])
	require.Contains(t, found, unknown)
	assert.Empty(t, found[unknown])
}
