package e2e

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const straightLineNote = "ước tính theo đường thẳng"

func TestUC_07_0001_Extra_PlansFollowTheRoads(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-roads", "Hà")
	worker.answerFeasible()
	body := map[string]any{"days": 1, "budget_vnd": 1500000, "start_date": "2026-12-20", "travel_modes": []string{"walk"}}

	// Without any road data the plan is made on straight lines and says so.
	suggested := suggestByButton(t, app, member, body)
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	notes := suggested.plan(t).Data.Notes
	assert.Contains(t, strings.Join(notes, " "), straightLineNote)
	assert.Contains(t, strings.Join(reloadPlan(t, app, member, suggested.plan(t).Data.ID).Data.Notes, " "), straightLineNote)
	travel := enqueuedInstance(t, worker)["travel"].(map[string]any)
	assert.Nil(t, travel["matrix"])
	mode := app.config.Plans.Defaults.TravelMode
	assert.NotContains(t, travel, "buckets", "the hourly factors belong to each way of travelling")
	assert.Equal(t, []any{[]any{0.0, 1440.0, 1.0}}, travel["modes"].(map[string]any)[mode].(map[string]any)["buckets"])

	// Two places near the hotel, one of them over the bridge; the way between the two was not computed.
	hotel := hotelOf(t, app, "Hà Nội")
	near, across := placeIDNamed(t, app, "Đền Ngọc Sơn"), placeIDNamed(t, app, "Bảo tàng Hà Nội")
	setRoad(t, app, hotel, near, 5, 0.4)
	setRoad(t, app, hotel, across, 90, 7.5)
	suggested = suggestByButton(t, app, member, body)
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	assert.NotContains(t, strings.Join(suggested.plan(t).Data.Notes, " "), straightLineNote)
	instance := enqueuedInstance(t, worker)
	assert.Len(t, instance["places"], 3, "a place without road data is in no plan")
	travel = instance["travel"].(map[string]any)
	assert.Equal(t, map[string]any{mode: map[string]any{
		hotel + "|" + near: 5.0, near + "|" + hotel: 5.0, hotel + "|" + across: 90.0, across + "|" + hotel: 90.0,
	}}, travel["matrix"], "the pair that is missing stays missing")
	assert.Equal(t, 7.5, travel["matrix_km"].(map[string]any)[mode].(map[string]any)[hotel+"|"+across])

	// A required place nobody can get to is named, whether the router found no road or was never asked.
	setRoad(t, app, hotel, across, -1, 0)
	for _, name := range []string{"Bảo tàng Hà Nội", "Đoan Môn"} {
		refused := suggestByButton(t, app, member, map[string]any{"days": 1, "budget_vnd": 1500000,
			"start_date": "2026-12-20", "travel_modes": []string{"walk"}, "must_visit": []string{placeIDNamed(t, app, name)}})
		assert.Equal(t, http.StatusConflict, refused.code(), refused.body())
		assert.Contains(t, refused.body(), "Địa điểm bắt buộc '"+name+"' không có đường đi từ khách sạn")
	}
	taken := worker.tookJobs()

	// Data for another way of travelling is road data too: no straight line comes back.
	require.NoError(t, app.DB.Exec("UPDATE road_pairs SET mode = 'car'").Error)
	refused := suggestByButton(t, app, member, body)
	assert.Equal(t, http.StatusConflict, refused.code(), refused.body())
	assert.Contains(t, refused.body(), "chưa có đường đi từ khách sạn")
	assert.Equal(t, taken, worker.tookJobs())

	// With both ways allowed, one of them is enough to get to a place.
	require.NoError(t, app.DB.Exec("UPDATE road_pairs SET minutes = 20, km = 7.5 WHERE minutes IS NULL").Error)
	body["travel_modes"] = []string{"walk", "car"}
	suggested = suggestByButton(t, app, member, body)
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	matrix := enqueuedInstance(t, worker)["travel"].(map[string]any)["matrix"].(map[string]any)
	assert.Empty(t, matrix["walk"])
	assert.Len(t, matrix["car"], 4)
}

func TestUC_08_0003_Extra_AdjustmentsFollowTheRoads(t *testing.T) {
	app, trip := startRunning(t)
	setClock(t, app, "08:30")
	lake, pagoda, temple, inn := trip.place["Hồ"], trip.place["Chùa"], trip.place["Đền"], trip.place["Quán"]
	setRoad(t, app, lake, pagoda, 5, 0.4)
	setRoad(t, app, pagoda, temple, 5, 0.4)
	setRoad(t, app, lake, inn, -1, 0)
	setRoad(t, app, inn, temple, 5, 0.4)
	setRoad(t, app, lake, temple, 200, 15)

	options := offered(t, app, trip.member, trip.planID, 2)

	assert.Contains(t, options, "later")
	assert.NotContains(t, options, "drop", "Hồ to Đền is 200 minutes by road")
	assert.NotContains(t, options, "replace", "there is no road from Hồ to Quán")
}
