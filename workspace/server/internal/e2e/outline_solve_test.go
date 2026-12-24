package e2e

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// stayInstance is what the tests read from the instance of one stay.
type stayInstance struct {
	EndBase string `json:"end_base_fixed"`
	Config  struct {
		Days          int       `json:"days"`
		KAlternatives int       `json:"k_alternatives"`
		DayStartAbs   []float64 `json:"day_start_abs"`
		DayBudget     []float64 `json:"day_budget"`
		DayMaxStops   []int     `json:"day_max_stops"`
		RestDays      []int     `json:"rest_days"`
		MoneyBudget   float64   `json:"money_budget"`
	} `json:"config"`
	Places []stayPlace `json:"places"`
}

type stayPlace struct {
	ID        string                  `json:"id"`
	Kind      string                  `json:"kind"`
	Duration  float64                 `json:"duration"`
	Mandatory bool                    `json:"mandatory"`
	Fatigue   float64                 `json:"fatigue"`
	Lat       float64                 `json:"lat"`
	Lon       float64                 `json:"lon"`
	Windows   map[string][][2]float64 `json:"windows"`
}

var tripZone = time.FixedZone("Asia/Ho_Chi_Minh", 7*3600)

func readStay(job service.SolverJob) (instance stayInstance) {
	_ = json.Unmarshal(job.Instance, &instance)
	return instance
}

// answerStays plans up to two stops on every day the way the solver would: inside the day, the opening hours and the
// limit of stops, no place twice. A hotel in failing gets that reason instead.
func (w *fakeWorker) answerStays(failing map[string]string) {
	w.respond(func(job service.SolverJob) any {
		instance := readStay(job)
		output := service.SolveOutput{Schema: "harmotrek-solve-output/1", PlanID: job.PlanID, Status: service.SolverFeasible, DiversitySatisfied: true}
		if reason := failing[instance.EndBase]; reason != "" {
			output.Status, output.Reason, output.Plans = service.SolverNoFeasiblePlan, &reason, []service.SolvedPlan{}
			return output
		}
		var hotel stayPlace
		for _, place := range instance.Places {
			if place.ID == instance.EndBase {
				hotel = place
			}
		}
		// Slow enough on any road here for the check of a đề xuất.
		drive := func(from, to stayPlace) service.SolvedLeg {
			km := 1.6 * 111 * math.Hypot(from.Lat-to.Lat, (from.Lon-to.Lon)*math.Cos(from.Lat*math.Pi/180))
			return service.SolvedLeg{Mode: "car", Minutes: 10 + 4*km, KM: km}
		}
		slices.SortStableFunc(instance.Places, func(a, b stayPlace) int {
			switch {
			case a.Mandatory == b.Mandatory:
				return 0
			case a.Mandatory:
				return -1
			}
			return 1
		})
		for answer := range max(instance.Config.KAlternatives, 1) {
			solved, used := service.SolvedPlan{Objective: service.SolvedObjective{Money: 700, MoneyUnitVND: 1000}}, map[string]bool{}
			for index := range instance.Config.Days {
				day := service.SolvedDay{Day: uint32(index + 1), StartBase: instance.EndBase, EndBase: instance.EndBase, ReturnTravel: drive(hotel, hotel)}
				at := hotel
				clock := instance.Config.DayStartAbs[index]
				end, most := clock+instance.Config.DayBudget[index], 2
				if index < len(instance.Config.DayMaxStops) {
					most = min(most, instance.Config.DayMaxStops[index])
				}
				for position, place := range instance.Places {
					if place.Kind == "base" || used[place.ID] || len(day.Visits) >= most || (!place.Mandatory && position%(answer+1) != 0) {
						continue
					}
					leg, back := drive(at, place), drive(place, hotel)
					for _, window := range place.Windows[strconv.Itoa(index+1)] {
						arrive := max(clock+leg.Minutes, window[0])
						if depart := arrive + place.Duration; depart <= window[1] && depart+back.Minutes <= end {
							day.Visits = append(day.Visits, service.SolvedVisit{PlaceID: place.ID, Arrive: arrive, Start: arrive, Depart: depart, Travel: leg})
							clock, at, used[place.ID], day.ReturnTravel = depart, place, true, back
							break
						}
					}
				}
				solved.Days = append(solved.Days, day)
			}
			output.Plans = append(output.Plans, solved)
		}
		output.Requested, output.Found = len(output.Plans), len(output.Plans)
		return output
	})
}

func (w *fakeWorker) stays() map[string]stayInstance {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	found := map[string]stayInstance{}
	for _, job := range w.jobs {
		instance := readStay(job)
		found[instance.EndBase] = instance
	}
	return found
}

// planOutline confirms this khung and plans it.
func planOutline(t *testing.T, app *testApp, who planUser, body map[string]any, fields map[string]any) groupReply {
	t.Helper()
	saved := read[outlineView](t, expect(t, saveOutline(t, app, who, body), http.StatusOK, ""))
	require.Empty(t, saved.Problems)
	confirmed := read[outlineView](t, expect(t, confirmOutline(t, app, who, saved.Version), http.StatusOK, ""))
	asked := map[string]any{"outline_version": confirmed.Version}
	for name, value := range fields {
		asked[name] = value
	}
	return call(t, app, who.asFriend(), http.MethodPost, "/trips/"+who.tripID+"/plans/suggest", asked)
}

type suggestedTrip struct {
	travelPlan
	Plans []suggestedTrip `json:"plans"`
}

func placeIn(t *testing.T, app *testApp, destination string) (id string) {
	t.Helper()
	require.NoError(t, app.DB.Raw(`SELECT p.place_id FROM places p JOIN destinations d USING (destination_id)
		WHERE d.name = ? AND NOT p.is_base AND NOT p.held_back ORDER BY p.name LIMIT 1`, destination).Scan(&id).Error)
	require.NotEmpty(t, id)
	return id
}

func destinationOfPlace(t *testing.T, app *testApp, placeID string) (name string) {
	t.Helper()
	require.NoError(t, app.DB.Raw(`SELECT d.name FROM places p JOIN destinations d USING (destination_id) WHERE p.place_id = ?`, placeID).Scan(&name).Error)
	return name
}

func TestUC_07_0001_Extra_ALongTripIsPlannedStayByStay(t *testing.T) {
	app, _, worker := newPlanApp(t)
	worker.answerStays(nil)
	leader := seedRequestUser(t, app, "stays-leader", "An")
	addTripMember(t, app, leader, "stays-member", "Bình")
	body := twoCities(t, app, 10)
	body["stays"].([]map[string]any)[1]["rest_days"] = []int{}
	trip := read[suggestedTrip](t, expect(t, planOutline(t, app, leader, body, map[string]any{"plan_count": 2}), http.StatusOK, ""))

	require.Len(t, trip.Plans, 2, "the n-th answers of both stays make the n-th phương án")
	for number, plan := range trip.Plans {
		require.Len(t, plan.Days, 5)
		seen := map[string]bool{}
		for index, day := range plan.Days {
			assert.Equal(t, index+1, day.Day)
			require.NotEmpty(t, day.Items, "phương án %d day %d", number+1, day.Day)
			for _, stop := range day.Items {
				assert.False(t, seen[stop.PlaceID], "no place twice")
				seen[stop.PlaceID] = true
				assert.Equal(t, tripDate(10+index), stop.ArriveAt.In(tripZone).Format("2006-01-02"))
				assert.Equal(t, []string{"Hà Nội", "Hà Nội", "Hà Nội", "Đà Nẵng", "Đà Nẵng"}[index], destinationOfPlace(t, app, stop.PlaceID))
			}
		}
		// 18:00 from the airport, 90 minutes early and 45 minutes away: out by 15:45.
		last := plan.Days[2].Items[len(plan.Days[2].Items)-1]
		assert.LessOrEqual(t, last.ArriveAt.In(tripZone).Format("15:04"), "15:45")
		assert.Equal(t, plan.Stays, trip.Stays)
		assert.LessOrEqual(t, plan.Total, int64(20_000_000))
		assert.Equal(t, 5*app.config.Plans.Defaults.LodgingVND, plan.Lodging)
	}
	assert.NotEqual(t, trip.Plans[0].Days[0].Items[0].PlaceID, trip.Plans[1].Days[0].Items[0].PlaceID)

	instances := worker.stays()
	hanoi, danang := instances[hotelOf(t, app, "Hà Nội")], instances[hotelOf(t, app, "Đà Nẵng")]
	assert.Equal(t, []int{3, 2}, []int{hanoi.Config.Days, danang.Config.Days})
	assert.Equal(t, 15.75*60, hanoi.Config.DayStartAbs[2]+hanoi.Config.DayBudget[2]-2*1440)
	// One budget: the 17 million after the tickets, by the number of days.
	unit := float64(app.config.Plans.WorkerMoneyUnitVND)
	assert.InDelta(t, 17_000_000*3/5, hanoi.Config.MoneyBudget*unit, unit)
	assert.InDelta(t, 17_000_000*2/5, danang.Config.MoneyBudget*unit, unit)

	// The whole goes the usual way: kept, chốt and shown while the trip runs.
	keep := keepPlanRaw(t, app, leader, trip.Plans[1].ID, map[string]any{"name": "Bắc Trung"})
	require.Equal(t, http.StatusOK, keep.Code, keep.Body.String())
	expect(t, finalize(t, app, leader, trip.Plans[1].ID), http.StatusOK, "")
	assert.Len(t, openLive(t, app, leader).Transfers, 1)
}

func TestUC_07_0001_Extra_AnUnbookedTransferTakesItsTypicalTime(t *testing.T) {
	app, _, worker := newPlanApp(t)
	worker.answerStays(nil)
	leader := seedRequestUser(t, app, "stays-train", "An")
	body := twoCities(t, app, 10)
	body["transfers"] = []map[string]any{{"mode": "train"}}
	trip := read[suggestedTrip](t, expect(t, planOutline(t, app, leader, body, nil), http.StatusOK, ""))
	assert.Empty(t, trip.Days[3].Items, "16 hours on the train from the morning leave nothing of the fourth day")
	assert.NotEmpty(t, trip.Days[4].Items)
	assert.Nil(t, trip.Transfers[0].PriceVND)
	assert.Empty(t, trip.Transfers[0].DepartAt)
}

func TestUC_07_0001_Exception_AFailedStayKeepsTheOthersAndIsPlannedAgainAlone(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "stays-failed", "An")
	danang := hotelOf(t, app, "Đà Nẵng")
	worker.answerStays(map[string]string{danang: "không đủ thời gian"})
	trip := read[suggestedTrip](t, expect(t, planOutline(t, app, leader, twoCities(t, app, 10), nil), http.StatusOK, ""))
	assert.Empty(t, trip.Stays[0].Failed)
	assert.Equal(t, "không đủ thời gian", trip.Stays[1].Failed)
	assert.Contains(t, fmt.Sprint(trip.Notes), "Chưa lập được Đà Nẵng: không đủ thời gian.")
	assert.NotEmpty(t, trip.Days[2].Items)
	assert.Empty(t, trip.Days[3].Items)
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, trip.ID, map[string]any{}).Code)
	expect(t, finalize(t, app, leader, trip.ID), http.StatusConflict, "PLAN_INCOMPLETE")

	worker.answerStays(nil)
	plan, err := app.Plans.Get(app.ctx, trip.ID, leader.tripID)
	require.NoError(t, err)
	before := worker.tookJobs()
	again, err := app.Plans.Suggest(app.ctx, service.SuggestParams{TripID: leader.tripID, StartDate: plan.StartDate,
		Request: model.PlanRequest{Days: 2, PlanCount: 1, BudgetVND: 20_000_000}, Part: &service.PlanPart{Plan: plan, From: 4, To: 5}})
	require.NoError(t, err)
	assert.Equal(t, before+1, worker.tookJobs(), "only the failed stay is planned again")
	whole := planByID(t, app, leader, again[0].ID)
	assert.Empty(t, whole.Stays[1].Failed)
	assert.Equal(t, trip.Days[:3], whole.Days[:3], "the other stay is as it was")
	assert.NotEmpty(t, whole.Days[3].Items)
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, whole.ID, map[string]any{}).Code)
	expect(t, finalize(t, app, leader, whole.ID), http.StatusOK, "")
}

func TestUC_07_0001_Exception_EveryStayFailsOrTheOutlineIsNotConfirmed(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "stays-none", "An")
	path := "/trips/" + leader.tripID + "/plans/suggest"
	suggest := func(version int) groupReply {
		return call(t, app, leader.asFriend(), http.MethodPost, path, map[string]any{"outline_version": version})
	}
	expect(t, suggest(1), http.StatusNotFound, "OUTLINE_NOT_FOUND")
	expect(t, saveOutline(t, app, leader, twoCities(t, app, 10)), http.StatusOK, "")
	expect(t, suggest(1), http.StatusConflict, "OUTLINE_NOT_CONFIRMED")
	expect(t, suggest(2), http.StatusConflict, "OUTLINE_CHANGED")
	assert.Zero(t, worker.tookJobs())

	worker.answerStays(map[string]string{hotelOf(t, app, "Hà Nội"): "hết chỗ", hotelOf(t, app, "Đà Nẵng"): "hết giờ"})
	expect(t, confirmOutline(t, app, leader, 1), http.StatusOK, "")
	refused := authorizedJSON(t, app, leader.token, http.MethodPost, "/api/v1"+path, map[string]any{"outline_version": 2})
	assert.Equal(t, http.StatusConflict, refused.Code)
	assert.Contains(t, refused.Body.String(), "NO_FEASIBLE_PLAN")
	assert.Contains(t, refused.Body.String(), "Hà Nội: hết chỗ. Đà Nẵng: hết giờ.")

	saigon := placeIn(t, app, "TP. Hồ Chí Minh")
	refused = authorizedJSON(t, app, leader.token, http.MethodPost, "/api/v1"+path, map[string]any{"outline_version": 2, "must_visit": []string{saigon}})
	assert.Equal(t, http.StatusConflict, refused.Code)
	assert.Contains(t, refused.Body.String(), "không nằm trong điểm đến nào")
}

func TestUC_07_0001_Extra_TwoStaysInOneCityShareNoPlace(t *testing.T) {
	app, _, worker := newPlanApp(t)
	worker.answerStays(nil)
	leader := seedRequestUser(t, app, "stays-back", "An")
	body := twoCities(t, app, 10)
	hanoi, danang, required := destinationID(t, app, "Hà Nội"), destinationID(t, app, "Đà Nẵng"), placeIn(t, app, "Hà Nội")
	body["stays"] = []map[string]any{{"destination_id": hanoi, "days": 2}, {"destination_id": danang, "days": 2}, {"destination_id": hanoi, "days": 2}}
	body["transfers"] = []map[string]any{{"mode": "flight"}, {"mode": "flight"}}
	trip := read[suggestedTrip](t, expect(t, planOutline(t, app, leader, body, map[string]any{"must_visit": []string{required}}), http.StatusOK, ""))
	seen := map[string]int{}
	for _, day := range trip.Days {
		for _, stop := range day.Items {
			seen[stop.PlaceID]++
		}
	}
	require.Len(t, trip.Days, 6)
	assert.NotEmpty(t, trip.Days[5].Items)
	assert.Equal(t, 1, seen[required])
	for id, times := range seen {
		assert.Equal(t, 1, times, id)
	}
}

func TestUC_07_0001_Extra_ARestDayStartsLateAndKeepsToEasyPlacesNearTheHotel(t *testing.T) {
	app, _, worker := newPlanApp(t)
	worker.answerStays(nil)
	leader := seedRequestUser(t, app, "stays-rest", "An")
	danang := hotelOf(t, app, "Đà Nẵng")
	required := placeIn(t, app, "Đà Nẵng")
	trip := read[suggestedTrip](t, expect(t, planOutline(t, app, leader, twoCities(t, app, 10), map[string]any{"must_visit": []string{required}}), http.StatusOK, ""))

	require.Empty(t, trip.Stays[1].Failed)
	rules := app.config.Trips.Outline.RestDay
	instance := worker.stays()[danang]
	assert.Equal(t, 1440+10*60.0, instance.Config.DayStartAbs[1])
	assert.Equal(t, []int{len(instance.Places) - 1, rules.MaxStops}, instance.Config.DayMaxStops, "only the ngày nghỉ is limited")
	assert.Equal(t, []int{2}, instance.Config.RestDays)
	assert.Empty(t, worker.stays()[hotelOf(t, app, "Hà Nội")].Config.RestDays)
	easy, hotel := 0, instance.Places[slices.IndexFunc(instance.Places, func(place stayPlace) bool { return place.ID == danang })]
	for _, place := range instance.Places {
		if place.ID == required {
			assert.Empty(t, place.Windows["2"], "nothing is required on a ngày nghỉ")
			assert.NotEmpty(t, place.Windows["1"])
		}
		if len(place.Windows["2"]) == 0 || place.Kind == "base" {
			continue
		}
		easy++
		north, east := (place.Lat-hotel.Lat)*111_195, (place.Lon-hotel.Lon)*111_195*math.Cos(hotel.Lat*math.Pi/180)
		assert.LessOrEqual(t, math.Hypot(north, east), float64(rules.RadiusM)*1.01)
		assert.LessOrEqual(t, place.Fatigue, rules.MaxVisitKcal)
	}
	assert.GreaterOrEqual(t, easy, rules.MaxStops)
	rest := trip.Days[4]
	assert.True(t, rest.Rest)
	assert.LessOrEqual(t, len(rest.Items), 2)
	for _, stop := range rest.Items {
		assert.GreaterOrEqual(t, stop.ArriveAt.In(tripZone).Format("15:04"), "10:00")
	}
}

func TestUC_07_0001_Exception_ARequiredPlaceNeverGoesOnARestDay(t *testing.T) {
	app, _, worker := newPlanApp(t)
	worker.answerStays(nil)
	leader := seedRequestUser(t, app, "stays-rest-only", "An")
	body := twoCities(t, app, 10)
	body["stays"].([]map[string]any)[1]["rest_days"] = []int{1, 2}
	trip := read[suggestedTrip](t, expect(t, planOutline(t, app, leader, body, map[string]any{"must_visit": []string{placeIn(t, app, "Đà Nẵng")}}), http.StatusOK, ""))
	assert.Contains(t, trip.Stays[1].Failed, "chỉ có thể đến vào ngày nghỉ")
	assert.Empty(t, trip.Stays[0].Failed)
}

func TestUC_07_0004_Extra_ALongTripShowsHowWellEachMemberIsServed(t *testing.T) {
	app, _, worker := newPlanApp(t)
	worker.answerStays(nil)
	leader := seedRequestUser(t, app, "served-leader", "An")
	member := addTripMember(t, app, leader, "served-member", "Bình")
	var wished []string
	require.NoError(t, app.DB.Raw(`SELECT p.place_id FROM places p JOIN destinations d USING (destination_id)
		WHERE d.name = 'Hà Nội' AND NOT p.is_base AND NOT p.held_back ORDER BY p.name DESC LIMIT 3`).Scan(&wished).Error)
	expect(t, call(t, app, member.asFriend(), http.MethodPut, "/trips/"+leader.tripID+"/requirements/me",
		map[string]any{"status": "confirmed", "preferred_place_ids": wished}), http.StatusOK, "")

	trip := read[suggestedTrip](t, expect(t, planOutline(t, app, leader, twoCities(t, app, 10), nil), http.StatusOK, ""))
	require.Len(t, trip.Served, 2)
	percent := map[string]int{}
	for _, served := range trip.Served {
		percent[served.Name] = served.Percent
	}
	assert.Equal(t, 100, percent["An"], "nothing suits An better")
	assert.Less(t, percent["Bình"], 100, "none of the places Bình asked for is in it")
	assert.Positive(t, percent["Bình"])
	assert.Equal(t, trip.Served, planByID(t, app, member, trip.ID).Served)
}

func TestUC_07_0001_Alternative_AStayOverAWeekIsSplitInTheSameCity(t *testing.T) {
	app, _, worker := newPlanApp(t)
	worker.answerStays(nil)
	leader := seedRequestUser(t, app, "stays-split", "An")
	hanoi, danang := destinationID(t, app, "Hà Nội"), destinationID(t, app, "Đà Nẵng")
	body := map[string]any{"version": 0, "start_date": tripDate(0), "budget_vnd": 60_000_000,
		"stays":     []map[string]any{{"destination_id": hanoi, "days": 7}, {"destination_id": hanoi, "days": 2}, {"destination_id": danang, "days": 1}},
		"transfers": []map[string]any{{"mode": "flight", "price_vnd": 1_000_000}, {"mode": "flight"}}}
	trip := read[suggestedTrip](t, expect(t, planOutline(t, app, leader, body, nil), http.StatusOK, ""))
	require.Len(t, trip.Days, 10)
	require.Len(t, trip.Transfers, 1, "nobody travels inside one city")
	assert.Equal(t, []any{"Đà Nẵng", 10}, []any{trip.Transfers[0].To, trip.Transfers[0].Day})
	assert.Equal(t, trip.Stays[0].Hotel, trip.Stays[1].Hotel)
	seen := map[string]bool{}
	for _, day := range trip.Days {
		require.NotEmpty(t, day.Items, "day %d", day.Day)
		for _, stop := range day.Items {
			assert.False(t, seen[stop.PlaceID], "no place twice")
			seen[stop.PlaceID] = true
		}
	}
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, trip.ID, map[string]any{"name": "Dài"}).Code)
	expect(t, finalize(t, app, leader, trip.ID), http.StatusOK, "")
	for _, event := range download(t, app, leader).events {
		assert.NotContains(t, event["SUMMARY"], "Hà Nội → Hà Nội")
	}

	other := seedRequestUser(t, app, "stays-split-2", "Bình")
	second := placeIn(t, app, "Hà Nội")
	require.NoError(t, app.DB.Exec("UPDATE places SET is_base = true WHERE place_id = ?", second).Error)
	body["stays"].([]map[string]any)[1]["hotel_place_id"] = second
	saved := read[outlineView](t, expect(t, saveOutline(t, app, other, body), http.StatusOK, ""))
	assert.Equal(t, []string{"stays.1.hotel_place_id"}, problemFields(saved))
}
