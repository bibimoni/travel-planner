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
			ID  string  `json:"id"`
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"data"`
	}
	decodeTestJSON(t, res, &envelope)
	require.NotEmpty(t, envelope.Data)
	for _, place := range envelope.Data {
		assert.NotZero(t, place.Lat)
		assert.NotZero(t, place.Lon)
	}
}
