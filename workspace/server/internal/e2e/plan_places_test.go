package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func destinationID(t *testing.T, app *testApp, name string) string {
	t.Helper()
	var id string
	require.NoError(t, app.DB.Raw(`SELECT destination_id FROM destinations WHERE name = ?`, name).Scan(&id).Error)
	require.NotEmpty(t, id, name)
	return id
}

func hotelOf(t *testing.T, app *testApp, destination string) string {
	t.Helper()
	var id string
	require.NoError(t, app.DB.Raw(`SELECT hotel_place_id FROM destinations WHERE name = ?`, destination).Scan(&id).Error)
	require.NotEmpty(t, id, destination)
	return id
}

func TestUC_05_0002_Extra_TripCanNameItsDestination(t *testing.T) {
	app, _, _ := newPlanApp(t)
	me := seedFriendUser(t, app, "destination-form", "An")
	hanoi := destinationID(t, app, "Hà Nội")

	recorder := authorizedJSON(t, app, me.token, http.MethodPost, "/api/v1/trips",
		map[string]any{"name": "Đà Nẵng 3 ngày", "destination_id": hanoi})
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
	var body struct {
		Data struct {
			DestinationID string `json:"destination_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.Equal(t, hanoi, body.Data.DestinationID)

	bad := authorizedJSON(t, app, me.token, http.MethodPost, "/api/v1/trips",
		map[string]any{"name": "Sai", "destination_id": "11111111-1111-1111-1111-111111111111"})
	assert.Equal(t, http.StatusUnprocessableEntity, bad.Code)
}

func TestUC_07_0001_Extra_DaNangTripOnlyGetsDaNangPlacesAndHotel(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-danang", "My")
	require.NoError(t, app.DB.Exec(`UPDATE trips SET destination_id = ? WHERE trip_id = ?`,
		destinationID(t, app, "Đà Nẵng"), member.tripID).Error)
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	instance := enqueuedInstance(t, worker)
	daNangHotel := hotelOf(t, app, "Đà Nẵng")
	assert.Equal(t, daNangHotel, instance["start_base"])
	assert.Equal(t, daNangHotel, instance["end_base_fixed"])

	allowed := map[string]bool{}
	var ids []string
	require.NoError(t, app.DB.Raw(`SELECT p.place_id FROM places p JOIN destinations d USING (destination_id)
		WHERE d.name = 'Đà Nẵng' AND p.is_base = false AND p.held_back = false AND p.operating_status = 'active'`).Scan(&ids).Error)
	require.NotEmpty(t, ids)
	for _, id := range ids {
		allowed[id] = true
	}
	pois, bases := 0, 0
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["kind"] == "base" {
			bases++
			assert.Equal(t, daNangHotel, place["id"])
			continue
		}
		pois++
		assert.True(t, allowed[place["id"].(string)], "only Đà Nẵng places in a Đà Nẵng trip: %v", place["name"])
	}
	assert.Equal(t, 1, bases)
	assert.Equal(t, len(ids), pois)
}

func TestUC_07_0001_Extra_MemberCanChooseTheHotel(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-hotel-choice", "Đức")
	chosen := hotelOf(t, app, "TP. Hồ Chí Minh")
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20", "hotel_place_id": chosen,
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	instance := enqueuedInstance(t, worker)
	assert.Equal(t, chosen, instance["start_base"])
	var outside int
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["kind"] == "base" {
			continue
		}
		require.NoError(t, app.DB.Raw(`SELECT count(*) FROM places p WHERE p.place_id = ? AND p.destination_id = ?`,
			place["id"], destinationID(t, app, "TP. Hồ Chí Minh")).Scan(&outside).Error)
		assert.Equal(t, 1, outside)
	}

	bad := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20",
		"hotel_place_id": "11111111-1111-1111-1111-111111111111",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, bad.code())

	require.NoError(t, app.DB.Exec(`UPDATE trips SET destination_id = ? WHERE trip_id = ?`,
		destinationID(t, app, "Hà Nội"), member.tripID).Error)
	wrongCity := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20", "hotel_place_id": chosen,
	})
	assert.Equal(t, http.StatusUnprocessableEntity, wrongCity.code(), "a chosen hotel must belong to the trip's destination")
}

func TestUC_07_0001_Extra_RequiredPlaceOutsideDestinationStays(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-required-outside", "Ngọc")
	required := placeIDNamed(t, app, "Dinh Độc Lập") // TP. Hồ Chí Minh, trip is Hà Nội
	worker.answerFeasible()
	// The road job computes inside one điểm đến only.
	setRoad(t, app, hotelOf(t, app, "Hà Nội"), required, 30, 5)

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20", "must_visit": []string{required},
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	instance := enqueuedInstance(t, worker)
	place := conditionInstancePlace(t, instance, required)
	assert.Equal(t, true, place["mandatory"], "a required place always stays in the pool")
}

func TestUC_07_0001_Extra_BestMatchingPlaceStaysWhateverItsName(t *testing.T) {
	app, _, worker := newPlanApp(t, func(c *config.Config) { c.Plans.Defaults.CandidateSize = 2 })
	member := seedRequestUser(t, app, "plan-best-match", "Vy")
	late := placeIDNamed(t, app, "Vườn bách thảo Hà Nội")
	modelName := app.config.Embedding.Model
	require.NoError(t, app.DB.Exec(`UPDATE places SET tags = '["garden"]'::jsonb,
		embedding = ?::vector, embedding_model = ? WHERE place_id = ?`, storedVector(1, 0), modelName, late).Error)
	storeProfileVector(t, app, member.id, modelName, `{"garden":0.75}`, storedVector(1, 0))
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1200000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	instance := enqueuedInstance(t, worker)
	found := false
	candidates := 0
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["kind"] != "base" {
			candidates++
		}
		if place["id"] == late {
			found = true
		}
	}
	assert.True(t, found, "the best-matching place is in the pool whatever its name")
	assert.Equal(t, 2, candidates, "the configured cap still holds")
}

func TestUC_07_0001_Extra_EnergyCapacityMealAndUnknownHoursReachTheSolver(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-energy", "Hà")
	museum := placeIDNamed(t, app, "Bảo tàng Phụ nữ Việt Nam")
	unknown := placeIDNamed(t, app, "Chùa Trấn Quốc")
	require.NoError(t, app.DB.Exec(`UPDATE places SET capacity = 4 WHERE place_id = ?`, museum).Error)
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	instance := enqueuedInstance(t, worker)
	museumPlace := conditionInstancePlace(t, instance, museum)
	assert.InDelta(t, 4, museumPlace["capacity"], 1e-9, "capacity reaches the solver")
	var museumMET float64
	var museumMinutes int
	require.NoError(t, app.DB.Raw(`SELECT a.met::float8, pa.minutes FROM place_activities pa
		JOIN activities a ON a.code = pa.activity_code WHERE pa.place_id = ?`, museum).
		Row().Scan(&museumMET, &museumMinutes))
	assert.InDelta(t, (museumMET-1)*float64(museumMinutes), museumPlace["fatigue"], 1e-9, "museum sightseeing from the table")
	assert.InDelta(t, float64(museumMinutes), museumPlace["duration"], 1e-9)

	meal := conditionInstancePlace(t, instance, placeIDNamed(t, app, "Hanoi Garden Restaurant"))
	assert.Equal(t, true, meal["recovers"])
	assert.InDelta(t, app.config.Plans.Defaults.MealCreditKcal, meal["recovery_cap"], 1e-9)
	assert.InDelta(t, -app.config.Plans.Defaults.MealCreditKcal, meal["fatigue"], 1e-9)

	unknownPlace := conditionInstancePlace(t, instance, unknown)
	assert.Equal(t, []any{[]any{float64(app.config.Plans.Defaults.UnknownHoursOpenMinute), float64(app.config.Plans.Defaults.UnknownHoursClose)}},
		unknownPlace["windows"].(map[string]any)["1"], "unknown hours are planned in daytime only")

	require.NoError(t, app.DB.Exec(`DELETE FROM place_activities WHERE place_id = ?`, museum).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO place_activities (place_id, activity_code, minutes, origin, nearest_match)
		VALUES (?, '17190', 15, 'rule', false)`, museum).Error)
	suggested = suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	changed := conditionInstancePlace(t, enqueuedInstance(t, worker), museum)
	var walkMET float64
	require.NoError(t, app.DB.Raw(`SELECT met::float8 FROM activities WHERE code = '17190'`).Scan(&walkMET).Error)
	assert.InDelta(t, (walkMET-1)*15.0, changed["fatigue"], 1e-9, "changing the activity changes kcal")
	assert.InDelta(t, 15, changed["duration"], 1e-9)

	worker.answerFeasible(suggestedPlan{placeIDs: []string{unknown}, visitMin: 60})
	shown := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, shown.code(), shown.body())
	plan := shown.plan(t)
	require.NotEmpty(t, plan.Data.Days)
	var item *planItemBody
	for dayIndex := range plan.Data.Days {
		for itemIndex := range plan.Data.Days[dayIndex].Items {
			if plan.Data.Days[dayIndex].Items[itemIndex].PlaceID == unknown {
				item = &plan.Data.Days[dayIndex].Items[itemIndex]
			}
		}
	}
	require.NotNil(t, item)
	assert.True(t, item.HoursUnknown)
	assert.Equal(t, model.HoursUnknownNote, item.HoursNote)
	assert.True(t, item.FeeUnknown)
	assert.Equal(t, model.FeeUnknownNote, item.FeeNote)
	assert.Equal(t, model.PlanTotalUnknownFeeNote, plan.Data.TotalCostNote,
		"the plan total tells the reader it leaves out unknown fees")

	require.NoError(t, app.DB.Exec(`UPDATE places SET
		fee_state = 'prepared', fee_source = 'https://example.gov.vn', fee_checked_on = '2026-12-23', cost = 15000,
		hours_state = 'prepared', hours_source = 'https://example.gov.vn', hours_checked_on = '2026-12-23'
		WHERE place_id = ?`, unknown).Error)
	viewed := authorizedJSON(t, app, member.token, http.MethodGet,
		"/api/v1/trips/"+member.tripID+"/plans/"+plan.Data.ID, nil)
	require.Equal(t, http.StatusOK, viewed.Code, viewed.Body.String())
	var reread planEnvelope
	decodeTestJSON(t, viewed, &reread)
	require.NotEmpty(t, reread.Data.Days)
	var rereadItem *planItemBody
	for dayIndex := range reread.Data.Days {
		for itemIndex := range reread.Data.Days[dayIndex].Items {
			if reread.Data.Days[dayIndex].Items[itemIndex].PlaceID == unknown {
				rereadItem = &reread.Data.Days[dayIndex].Items[itemIndex]
			}
		}
	}
	require.NotNil(t, rereadItem)
	assert.True(t, rereadItem.HoursUnknown, "the old plan keeps the unknown-hours flag it was made with")
	assert.Equal(t, model.HoursUnknownNote, rereadItem.HoursNote)
	assert.True(t, rereadItem.FeeUnknown, "the old plan keeps the unknown-fee flag it was made with")
	assert.Equal(t, model.FeeUnknownNote, rereadItem.FeeNote)
	assert.Equal(t, model.PlanTotalUnknownFeeNote, reread.Data.TotalCostNote)
}

func TestUC_07_0001_Extra_ShortlistedPreferredPlaceStaysInPool(t *testing.T) {
	app, _, worker := newPlanApp(t, func(c *config.Config) { c.Plans.Defaults.CandidateSize = 2 })
	member := seedRequestUser(t, app, "plan-shortlist", "Minh")
	preferred := placeIDNamed(t, app, "Vườn bách thảo Hà Nội")
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements (user_id, trip_id, status)
		VALUES (?, ?, 'confirmed') ON CONFLICT (user_id, trip_id) DO UPDATE SET status = 'confirmed'`, member.id, member.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_places (user_id, trip_id, place_id, level)
		VALUES (?, ?, ?, 'preferred')`, member.id, member.tripID, preferred).Error)
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1200000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	instance := enqueuedInstance(t, worker)
	place := conditionInstancePlace(t, instance, preferred)
	assert.NotEqual(t, true, place["mandatory"], "shortlisted is kept without becoming required")
}
