package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_07_0001_Extra_PlansFollowTheRoads(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-roads", "Hà")
	worker.answerFeasible()
	body := map[string]any{"days": 1, "budget_vnd": 1500000, "start_date": "2026-12-20", "travel_modes": []string{"walk"}}

	// Without any road data there is no plan, and no straight line either: the member reads why.
	noRoads(t, app)
	refused := suggestByButton(t, app, member, body)
	assert.Equal(t, http.StatusConflict, refused.code(), refused.body())
	assert.Contains(t, refused.body(), "chưa có dữ liệu đường đi cho Hà Nội")
	assert.Zero(t, worker.tookJobs())
	mode := app.config.Plans.Defaults.TravelMode

	// Two places near the hotel, one of them over the bridge; the way between the two was not computed.
	hotel := hotelOf(t, app, "Hà Nội")
	near, across := placeIDNamed(t, app, "Đền Ngọc Sơn"), placeIDNamed(t, app, "Bảo tàng Hà Nội")
	setRoad(t, app, hotel, near, 5, 0.4)
	setRoad(t, app, hotel, across, 90, 7.5)
	suggested := suggestByButton(t, app, member, body)
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	instance := enqueuedInstance(t, worker)
	assert.Len(t, instance["places"], 3, "a place without road data is in no plan")
	travel := instance["travel"].(map[string]any)
	assert.NotContains(t, travel, "buckets", "the hourly factors belong to each way of travelling")
	assert.Equal(t, []any{[]any{0.0, 1440.0, 1.0}}, travel["modes"].(map[string]any)[mode].(map[string]any)["buckets"])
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
	refused = suggestByButton(t, app, member, body)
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
	noRoads(t, app) // only the roads set here exist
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

type planPaths struct {
	PlanID string `json:"plan_id"`
	Days   []struct {
		Day  int        `json:"day"`
		Legs []pathsLeg `json:"legs"`
	} `json:"days"`
}

type pathsLeg struct {
	From     string       `json:"from_place_id"`
	To       string       `json:"to_place_id"`
	Mode     string       `json:"mode"`
	Straight bool         `json:"straight"`
	Path     [][2]float64 `json:"path"`
}

func pathsOf(t *testing.T, app *testApp, who planUser, planID string) planPaths {
	t.Helper()
	found := read[planPaths](t, expect(t, call(t, app, who.asFriend(), http.MethodGet, "/trips/"+who.tripID+"/plans/"+planID+"/paths", nil), http.StatusOK, ""))
	assert.Equal(t, planID, found.PlanID)
	return found
}

// ends checks the chặng of a day: hotel → each stop → hotel.
func ends(legs []pathsLeg) (places []string) {
	for i, leg := range legs {
		if i == 0 {
			places = append(places, leg.From)
		}
		places = append(places, leg.To)
	}
	return places
}

// positionOf is [lat, lon] of a place as the catalog has it now.
func positionOf(t *testing.T, app *testApp, placeID string) (at [2]float64) {
	t.Helper()
	require.NoError(t, app.DB.Raw("SELECT ST_Y(location::geometry), ST_X(location::geometry) FROM places WHERE place_id = ?", placeID).
		Row().Scan(&at[0], &at[1]))
	return at
}

func assertPath(t *testing.T, want [][2]float64, got [][2]float64) {
	t.Helper()
	require.Len(t, got, len(want))
	for i := range want {
		assert.InDeltaSlice(t, want[i][:], got[i][:], 1e-5, "point %d", i)
	}
}

func setPath(t *testing.T, app *testApp, from, to, mode, shape string) {
	t.Helper()
	require.NoError(t, app.DB.Exec("UPDATE road_pairs SET path = ? WHERE from_place_id = ? AND to_place_id = ? AND mode = ?",
		shape, from, to, mode).Error)
}

func TestUC_07_0004_Extra_TheMapDrawsEveryLegAlongTheRoads(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "paths-leader", "Hà")
	hotel := hotelOf(t, app, "Hà Nội")
	noRoads(t, app)
	roads := roadsWith(app, newFakeValhalla(t))
	computeRoads(t, roads, testMap)
	worker.answerWithRide(hotel, "car")
	plan := suggestedTravel(t, app, leader, map[string]any{"days": 1, "budget_vnd": 1500000, "start_date": tripDate(10)})
	first, second := plan.Days[0].Items[0].PlaceID, plan.Days[0].Items[1].PlaceID
	along := func(from, to string) [][2]float64 {
		a, b := positionOf(t, app, from), positionOf(t, app, to)
		return [][2]float64{a, bendOf(a[0], a[1], b[0], b[1]), b}
	}
	straight := func(from, to string) [][2]float64 {
		return [][2]float64{positionOf(t, app, from), positionOf(t, app, to)}
	}

	found := pathsOf(t, app, leader, plan.ID)

	require.Len(t, found.Days, 1)
	assert.Equal(t, 1, found.Days[0].Day)
	legs := found.Days[0].Legs
	require.Len(t, legs, 3)
	assert.Equal(t, []string{hotel, first, second, hotel}, ends(legs))
	assert.Equal(t, []string{"walk", "car", "car"}, []string{legs[0].Mode, legs[1].Mode, legs[2].Mode})
	for _, leg := range legs {
		assert.False(t, leg.Straight)
		assertPath(t, along(leg.From, leg.To), leg.Path)
		assert.Greater(t, leg.Path[0][1], 90.0, "[lat, lon], never [lon, lat]")
	}

	// An own vehicle uses the roads of the hired one; a shape Valhalla documents decodes to its points.
	require.NoError(t, app.DB.Exec("UPDATE itinerary_items SET travel_mode = 'own_car' WHERE itinerary_id = ? AND seq_no = 2", plan.ID).Error)
	setPath(t, app, first, second, "car", "_p~iF~ps|U_ulLnnqC_mqNvxq`@")
	own := pathsOf(t, app, leader, plan.ID).Days[0].Legs[1]
	assert.Equal(t, "own_car", own.Mode)
	assert.False(t, own.Straight)
	assertPath(t, [][2]float64{{3.85, -12.02}, {4.07, -12.095}, {4.3252, -12.6453}}, own.Path)

	// One point on the spot is still a line; a path nobody can read and a missing one are straight.
	setPath(t, app, first, second, "car", encodePolyline([2]float64{21.5, 105.5}))
	setPath(t, app, second, hotel, "car", "_")
	require.NoError(t, app.DB.Exec("UPDATE road_pairs SET path = NULL WHERE from_place_id = ? AND to_place_id = ?", hotel, first).Error)
	legs = pathsOf(t, app, leader, plan.ID).Days[0].Legs
	assert.True(t, legs[0].Straight)
	assertPath(t, straight(hotel, first), legs[0].Path)
	assert.False(t, legs[1].Straight)
	assertPath(t, [][2]float64{{21.5, 105.5}, {21.5, 105.5}}, legs[1].Path)
	assert.True(t, legs[2].Straight)
	assertPath(t, straight(second, hotel), legs[2].Path)

	// A place that moved after the plan was made has lost its roads; its ends are where the catalog has it now.
	for _, moved := range []string{hotel, second} {
		require.NoError(t, app.DB.Exec(`UPDATE places SET location = ST_SetSRID(ST_MakePoint(105.9, 21.1), 4326)::geography,
			held_back = true, operating_status = 'closed' WHERE place_id = ?`, moved).Error)
	}
	legs = pathsOf(t, app, leader, plan.ID).Days[0].Legs
	require.Len(t, legs, 3)
	for _, leg := range []pathsLeg{legs[0], legs[2]} {
		assert.True(t, leg.Straight)
		assertPath(t, straight(leg.From, leg.To), leg.Path)
	}

	// A chặng travelled another way is drawn on the way of that vehicle, in the copy.
	computeRoads(t, roads, testMap)
	require.NoError(t, app.DB.Exec("UPDATE places SET held_back = false, operating_status = 'active' WHERE place_id IN ?", []string{hotel, second}).Error)
	computeRoads(t, roads, testMap)
	setPath(t, app, hotel, first, "car", encodePolyline([2]float64{1, 2}, [2]float64{3, 4}))
	copied := read[travelPlan](t, expect(t, call(t, app, leader.asFriend(), http.MethodPost, "/trips/"+leader.tripID+"/plans/"+plan.ID+"/travel",
		map[string]any{"day": 1, "seq": 1, "travel_mode": "car"}), http.StatusCreated, ""))
	changed := pathsOf(t, app, leader, copied.ID).Days[0].Legs[0]
	assert.Equal(t, "car", changed.Mode)
	assertPath(t, [][2]float64{{1, 2}, {3, 4}}, changed.Path)
}

func TestUC_07_0004_Extra_AnOldPlanHasStraightLegsBetweenItsStops(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "old-paths", "Hà")
	worker.answerFeasible()
	plan := planToKeep(t, app, leader)

	found := pathsOf(t, app, leader, plan.Data.ID)

	require.Len(t, found.Days, len(plan.Data.Days), "the days of the plan answer")
	legs := found.Days[0].Legs
	require.Len(t, legs, 1, "without the hotel")
	assert.Empty(t, legs[0].Mode)
	assert.True(t, legs[0].Straight)
	assertPath(t, [][2]float64{positionOf(t, app, legs[0].From), positionOf(t, app, legs[0].To)}, legs[0].Path)
}

func TestUC_07_0004_Extra_PathsAreAsPrivateAsThePlan(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "private-paths", "Hà")
	worker.answerFeasible()
	plan := planToKeep(t, app, leader).Data.ID
	outsider := seedFriendUser(t, app, "private-paths-out", "Nam")
	path := func(planID string) string { return "/trips/" + leader.tripID + "/plans/" + planID }

	// Whatever the plan itself answers, its paths answer too.
	same := func(who friendTestUser, planID string, status int) {
		t.Helper()
		want := call(t, app, who, http.MethodGet, path(planID), nil)
		got := call(t, app, who, http.MethodGet, path(planID)+"/paths", nil)
		require.Equal(t, status, got.Status, got.Code)
		assert.Equal(t, [2]any{want.Status, want.Code}, [2]any{got.Status, got.Code})
		if status != http.StatusOK {
			assert.Empty(t, got.Data)
		}
	}
	same(leader.asFriend(), plan, http.StatusOK)
	same(leader.asFriend(), "11111111-1111-1111-1111-111111111111", http.StatusNotFound)
	same(leader.asFriend(), "nothing", http.StatusUnprocessableEntity)
	same(outsider, plan, http.StatusNotFound)
	same(friendTestUser{}, plan, http.StatusUnauthorized)
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, plan, nil).Code)
	require.Equal(t, http.StatusNoContent, authorizedJSON(t, app, leader.token, http.MethodDelete, "/api/v1"+path(plan), nil).Code)
	same(leader.asFriend(), plan, http.StatusNotFound)
}

func TestUC_08_0003_Extra_PathsFollowTheAppliedAdjustment(t *testing.T) {
	app, trip := startRunning(t)
	before := pathsOf(t, app, trip.member, trip.planID).Days[0].Legs

	proposal := propose(t, app, trip.member, 2, "drop")
	expect(t, apply(t, app, trip.leader, proposal.ID), http.StatusOK, "")

	live := openLive(t, app, trip.member)
	require.NotEqual(t, trip.planID, live.PlanID)
	after := pathsOf(t, app, trip.member, live.PlanID).Days[0].Legs
	assert.Len(t, after, len(before)-1)
	assert.NotContains(t, ends(after), trip.place["Chùa"])
	assert.Contains(t, ends(before), trip.place["Chùa"])
}

func TestUC_07_0004_Extra_ALongTripHasRestDaysAndNoLegBetweenCities(t *testing.T) {
	app, trip := runLongTrip(t, threeCities(t))
	// The fake solver puts stops on every day; a ngày nghỉ has none.
	require.NoError(t, app.DB.Exec("DELETE FROM itinerary_items WHERE itinerary_id = ? AND day_no = 6", trip.planID).Error)
	found := pathsOf(t, app, trip.leader, trip.planID)

	answered := planByID(t, app, trip.leader, trip.planID)
	require.Len(t, found.Days, len(answered.Days))
	require.Len(t, found.Days, 6)
	assert.Empty(t, answered.Days[5].Items)
	assert.NotNil(t, found.Days[5].Legs)
	assert.Empty(t, found.Days[5].Legs, "a day without stops reads as rest")
	city := func(placeID string) (id string) {
		require.NoError(t, app.DB.Raw("SELECT destination_id FROM places WHERE place_id = ?", placeID).Scan(&id).Error)
		return id
	}
	drawn := 0
	for _, day := range found.Days {
		for _, leg := range day.Legs {
			drawn++
			assert.Equal(t, city(leg.From), city(leg.To), "day %d: a chặng liên tỉnh is not drawn", day.Day)
			assert.GreaterOrEqual(t, len(leg.Path), 2)
		}
	}
	assert.Positive(t, drawn)
}
