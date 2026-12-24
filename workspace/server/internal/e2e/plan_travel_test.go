package e2e

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type travelLeg struct {
	Mode     string  `json:"mode"`
	ModeName string  `json:"mode_name"`
	Minutes  int     `json:"minutes"`
	KM       float64 `json:"km"`
	Low      int64   `json:"fare_low_vnd"`
	High     int64   `json:"fare_high_vnd"`
}

// travelPlan is a lịch trình read for its chặng; /live answers the same days.
type travelPlan struct {
	ID    string `json:"id"`
	Total int64  `json:"total_cost_vnd"`
	Low   int64  `json:"fare_low_vnd"`
	High  int64  `json:"fare_high_vnd"`
	// People is how many the total is for, Lodging the part of it for the hotel.
	People  int64    `json:"people"`
	Lodging int64    `json:"lodging_vnd"`
	Notes   []string `json:"notes"`
	Days    []struct {
		Day   int  `json:"day"`
		Rest  bool `json:"rest"`
		Items []struct {
			PlaceID  string     `json:"place_id"`
			ArriveAt time.Time  `json:"arrive_at"`
			Cost     int64      `json:"est_cost_vnd"`
			Travel   *travelLeg `json:"travel"`
		} `json:"items"`
		Return *travelLeg `json:"return_travel"`
	} `json:"days"`
	Stays     []outlineStay     `json:"stays"`
	Transfers []outlineTransfer `json:"transfers"`
	Dropped   []outlineTransfer `json:"dropped_transfers"`
	Served    []struct {
		Name    string `json:"name"`
		Percent int    `json:"percent"`
	} `json:"served"`
}

// answerWithRide plans one day: a walk to the first place, a ride of 5 km to the second and the same ride back.
func (w *fakeWorker) answerWithRide(hotel, mode string) {
	w.respond(func(job service.SolverJob) any {
		ids := placePoolIDs(job, 2)
		ride := service.SolvedLeg{Mode: mode, Minutes: 10, KM: 5}
		return service.SolveOutput{
			Schema: "harmotrek-solve-output/1", PlanID: job.PlanID, Status: service.SolverFeasible, Requested: 1, Found: 1, DiversitySatisfied: true,
			Plans: []service.SolvedPlan{{Days: []service.SolvedDay{{Day: 1, StartBase: hotel, EndBase: hotel, ReturnTravel: ride, Visits: []service.SolvedVisit{
				{PlaceID: ids[0], Arrive: 490, Start: 490, Depart: 600, Travel: service.SolvedLeg{Mode: "walk", Minutes: 10, KM: 0.7}},
				{PlaceID: ids[1], Arrive: 610, Start: 610, Depart: 700, Travel: ride},
			}}}, Objective: service.SolvedObjective{Money: 700, MoneyUnitVND: 1000}}},
		}
	})
}

// published is the price of one GrabCar in Hà Nội for 5 km and 10 minutes, at a multiple and with a platform fee.
func published(factor float64, fee int64) int64 {
	return int64((28473+3*9818+6*442)*factor+0.5) + fee
}

func suggestedTravel(t *testing.T, app *testApp, who planUser, body map[string]any) travelPlan {
	t.Helper()
	return read[travelPlan](t, expect(t, call(t, app, who.asFriend(), http.MethodPost, "/trips/"+who.tripID+"/plans/suggest", body), http.StatusOK, ""))
}

func planByID(t *testing.T, app *testApp, who planUser, planID string) travelPlan {
	t.Helper()
	return read[travelPlan](t, expect(t, call(t, app, who.asFriend(), http.MethodGet, "/trips/"+who.tripID+"/plans/"+planID, nil), http.StatusOK, ""))
}

func TestUC_07_0001_Extra_EveryLegHasItsWayAndFare(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "travel-leader", "Hà")
	worker.answerWithRide(hotelOf(t, app, "Hà Nội"), "car")

	plan := suggestedTravel(t, app, leader, map[string]any{"days": 1, "budget_vnd": 1500000, "start_date": tripDate(10)})

	config := enqueuedInstance(t, worker)["config"].(map[string]any)
	assert.Equal(t, []any{"walk", "car"}, config["leg_modes"], "a nhóm that names nothing walks or takes a car")
	modes := enqueuedInstance(t, worker)["travel"].(map[string]any)["modes"].(map[string]any)
	assert.InDelta(t, 28.473, modes["car"].(map[string]any)["base_fare"], 1e-9)

	require.Len(t, plan.Days, 1)
	stops := plan.Days[0].Items
	assert.Equal(t, &travelLeg{Mode: "walk", ModeName: "đi bộ", Minutes: 10, KM: 0.7}, stops[0].Travel)
	ride := &travelLeg{Mode: "car", ModeName: "ô tô công nghệ", Minutes: 10, KM: 5, Low: published(1, 3000), High: published(1.2, 9000)}
	assert.Equal(t, ride, stops[1].Travel)
	assert.Equal(t, ride, plan.Days[0].Return)
	assert.Equal(t, [2]int64{2 * ride.Low, 2 * ride.High}, [2]int64{plan.Low, plan.High})
	assert.Equal(t, stops[0].Cost+stops[1].Cost+plan.High+app.config.Plans.Defaults.LodgingVND, plan.Total, "the total counts the high end")
	assert.Contains(t, strings.Join(plan.Notes, " "), "bảng giá công bố ngày 2026-07-08")
	assert.Equal(t, plan, planByID(t, app, leader, plan.ID), "all of it is stored")

	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, plan.ID, nil).Code)
	expect(t, finalize(t, app, leader, plan.ID), http.StatusOK, "")
	live := read[travelPlan](t, expect(t, call(t, app, leader.asFriend(), http.MethodGet, "/trips/"+leader.tripID+"/live", nil), http.StatusOK, ""))
	assert.Equal(t, ride, live.Days[0].Items[1].Travel)
	assert.Equal(t, ride, live.Days[0].Return)
	last := download(t, app, leader).events[1]["DESCRIPTION"]
	assert.Contains(t, last, "Đến đây: ô tô công nghệ")
	assert.Contains(t, last, "Về khách sạn: ô tô công nghệ")
}

func TestUC_07_0001_Extra_TheTotalIsWhatTheBudgetCounts(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "total-leader", "Hà")
	addTripMember(t, app, leader, "total-second", "Linh")
	addTripMember(t, app, leader, "total-third", "Nam")
	require.NoError(t, app.DB.Exec("UPDATE places SET cost = 50000, hours_state = 'unknown' WHERE is_base = false").Error)
	worker.answerWithRide(hotelOf(t, app, "Hà Nội"), "car")
	plan := suggestedTravel(t, app, leader, map[string]any{"days": 1, "budget_vnd": 1500000, "start_date": tripDate(0)})

	// Two stops for three people, one car there and back, and one night, as the solver counts them.
	hotel := app.config.Plans.Defaults.LodgingVND
	assert.Equal(t, 2*50000*3+2*published(1.2, 9000)+hotel, plan.Total)
	assert.EqualValues(t, 50000, plan.Days[0].Items[0].Cost, "a stop shows its fee for one person")
	assert.Equal(t, [2]int64{3, hotel}, [2]int64{plan.People, plan.Lodging})

	// Who joins later does not change what this phương án was worked out for: three people take one car, five take two.
	addTripMember(t, app, leader, "total-fourth", "Mai")
	addTripMember(t, app, leader, "total-fifth", "Tú")
	assert.Equal(t, plan, planByID(t, app, leader, plan.ID))
	ridden := read[travelPlan](t, expect(t, call(t, app, leader.asFriend(), http.MethodPost, "/trips/"+leader.tripID+"/plans/"+plan.ID+"/travel",
		map[string]any{"day": 1, "seq": 1, "travel_mode": "car"}), http.StatusCreated, ""))
	first := ridden.Days[0].Items[0].Travel
	require.Equal(t, "car", first.Mode)
	assert.Less(t, first.High, published(1.2, 9000), "one car for less than 5 km")
	assert.Equal(t, plan.Total+first.High, ridden.Total)

	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, plan.ID, nil).Code)
	expect(t, finalize(t, app, leader, plan.ID), http.StatusOK, "")
	setClock(t, app, "07:00")
	drop := offered(t, app, leader, plan.ID, 1)["drop"]
	require.NotEmpty(t, drop.Revision)
	proposal := read[adjustment](t, expect(t, send(t, app, leader, plan.ID, drop, ""), http.StatusCreated, ""))
	expect(t, apply(t, app, leader, proposal.ID), http.StatusOK, "")
	adjusted := planByID(t, app, leader, openLive(t, app, leader).PlanID)
	assert.Equal(t, plan.Total+drop.CostDeltaVND, adjusted.Total)
	assert.Equal(t, 50000*3+adjusted.High+hotel, adjusted.Total, "the lịch trình in force still counts three people")
}

func TestUC_07_0001_Extra_TheNhomChoosesItsWays(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "travel-ways", "Hà")
	worker.answerWithRide(hotelOf(t, app, "Hà Nội"), "own_motorbike")
	body := map[string]any{"days": 2, "budget_vnd": 1500000, "start_date": "2026-12-20"}
	with := func(extra map[string]any) map[string]any {
		full := map[string]any{}
		for _, part := range []map[string]any{body, extra} {
			for key, value := range part {
				full[key] = value
			}
		}
		return full
	}

	plan := suggestedTravel(t, app, member, with(map[string]any{"travel_modes": []string{"walk"}, "own_vehicle": "own_motorbike", "own_vehicle_days": []int{2}}))
	config := enqueuedInstance(t, worker)["config"].(map[string]any)
	assert.NotContains(t, config, "leg_modes")
	assert.Equal(t, map[string]any{"2": "own_motorbike"}, config["day_vehicles"])
	// 2 litres per 100 km at 18044 đ, for 5 km.
	assert.EqualValues(t, 1804, plan.Days[0].Items[1].Travel.High)

	refusals := map[string]map[string]any{
		"travel_modes":     {"travel_modes": []string{"taxi"}},
		"own_vehicle":      {"own_vehicle": "car"},
		"own_vehicle_days": {"own_vehicle": "own_car", "own_vehicle_days": []int{3}},
	}
	for field, extra := range refusals {
		reply := expect(t, call(t, app, member.asFriend(), http.MethodPost, "/trips/"+member.tripID+"/plans/suggest", with(extra)), http.StatusUnprocessableEntity, "INVALID_INPUT")
		assert.Contains(t, reply.Errors, field)
	}

	// The assistant asks the same way, and its form shows what will be used.
	checked := callSuggestDuringRun(t, app, poller, member,
		`{"check":true,"days":2,"budget_vnd":900000,"start_date":"2027-01-10","own_vehicle":"own_car","inferred":{"members":[],"unapplied":[]}}`).outcome(t)
	require.NotNil(t, checked.Form)
	assert.Equal(t, []any{"walk", "car"}, reviewQuestion(checked.Form, "travel_modes").Value)
	assert.Equal(t, "own_car", reviewQuestion(checked.Form, "own_vehicle").Value)
	wrong := callSuggestDuringRun(t, app, poller, member, `{"check":true,"days":2,"budget_vnd":900000,"start_date":"2027-01-10","travel_modes":["taxi"]}`).outcome(t)
	require.Len(t, wrong.Errors, 1)
	assert.Equal(t, "travel_modes", wrong.Errors[0].Field)
	assert.Contains(t, wrong.Errors[0].Suggestions, "car")
}

func TestUC_07_0004_Extra_AnotherWayForOneLegIsANewCopy(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "travel-copy", "Hà")
	worker.answerWithRide(hotelOf(t, app, "Hà Nội"), "car")
	plan := suggestedTravel(t, app, leader, map[string]any{"days": 1, "budget_vnd": 710000, "start_date": tripDate(10)})
	change := func(who planUser, planID string, seq int, mode string) groupReply {
		return call(t, app, who.asFriend(), http.MethodPost, "/trips/"+leader.tripID+"/plans/"+planID+"/travel",
			map[string]any{"day": 1, "seq": seq, "travel_mode": mode})
	}

	walked := read[travelPlan](t, expect(t, change(leader, plan.ID, 3, "walk"), http.StatusCreated, ""))
	assert.NotEqual(t, plan.ID, walked.ID)
	assert.Equal(t, "walk", walked.Days[0].Return.Mode)
	assert.Equal(t, plan.Total-plan.Days[0].Return.High, walked.Total)
	assert.Equal(t, plan, planByID(t, app, leader, plan.ID), "the phương án itself stays")
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, walked.ID, nil).Code, "the copy can be kept as any other")

	// The solver counted 700.000 of 710.000: a motorbike for the first stop is within it, a third car is not.
	overspent := read[travelPlan](t, expect(t, change(leader, plan.ID, 1, "car"), http.StatusCreated, ""))
	assert.Contains(t, strings.Join(overspent.Notes, " "), "vượt ngân sách")
	mended := read[travelPlan](t, expect(t, change(leader, overspent.ID, 1, "walk"), http.StatusCreated, ""))
	assert.NotContains(t, strings.Join(mended.Notes, " "), "vượt ngân sách", "a copy of a copy still knows the budget")

	stranded := read[travelPlan](t, expect(t, change(leader, plan.ID, 1, "own_motorbike"), http.StatusCreated, ""))
	assert.Contains(t, strings.Join(stranded.Notes, " "), "đang ở")
	expect(t, change(leader, plan.ID, 1, "walk"), http.StatusConflict, "ADJUSTMENT_INVALID")
	expect(t, change(leader, plan.ID, 4, "walk"), http.StatusUnprocessableEntity, "INVALID_INPUT")
	expect(t, change(seedRequestUser(t, app, "travel-outsider", "Nam"), plan.ID, 1, "car"), http.StatusNotFound, "TRIP_NOT_FOUND")
	expect(t, finalize(t, app, leader, walked.ID), http.StatusOK, "")
	expect(t, change(leader, plan.ID, 1, "car"), http.StatusConflict, "TRIP_ALREADY_FINALIZED")
}

func TestUC_08_0003_Extra_AnotherWayDuringTheTrip(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "travel-running", "Hà")
	member := addTripMember(t, app, leader, "travel-runner", "Linh")
	worker.answerWithRide(hotelOf(t, app, "Hà Nội"), "car")
	plan := suggestedTravel(t, app, leader, map[string]any{"days": 1, "budget_vnd": 1500000, "start_date": tripDate(0)})
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, plan.ID, nil).Code)
	expect(t, finalize(t, app, leader, plan.ID), http.StatusOK, "")
	setClock(t, app, "07:00")

	type way struct {
		alternative
		Mode   string     `json:"travel_mode"`
		Return *travelLeg `json:"return_travel"`
	}
	found := read[struct {
		Alternatives []way `json:"alternatives"`
	}](t, expect(t, call(t, app, member.asFriend(), "QUERY", "/trips/"+leader.tripID+"/adjustments/alternatives",
		map[string]any{"plan_id": plan.ID, "day": 1, "seq": 3, "kind": "travel"}), http.StatusOK, "")).Alternatives
	byMode := map[string]way{}
	for _, option := range found {
		byMode[option.Mode] = option
	}
	assert.NotContains(t, byMode, "car", "they already go by car")
	require.Contains(t, byMode, "motorbike")
	chosen := byMode["motorbike"]
	assert.Equal(t, "motorbike", chosen.Return.Mode)
	assert.Equal(t, chosen.Return.High-plan.Days[0].Return.High, chosen.CostDeltaVND)

	sent := map[string]any{"plan_id": plan.ID, "kind": "travel", "day": 1, "seq": 3, "revision": chosen.Revision, "reason": "other"}
	missing := expect(t, call(t, app, member.asFriend(), http.MethodPost, "/trips/"+leader.tripID+"/adjustments", sent), http.StatusUnprocessableEntity, "INVALID_INPUT")
	assert.Equal(t, "REQUIRED", missing.Errors["travel_mode"])
	sent["travel_mode"] = "motorbike"
	proposal := read[adjustment](t, expect(t, call(t, app, member.asFriend(), http.MethodPost, "/trips/"+leader.tripID+"/adjustments", sent), http.StatusCreated, ""))
	assert.Equal(t, "travel", proposal.Changes[0].Kind)
	expect(t, apply(t, app, leader, proposal.ID), http.StatusOK, "")
	live := read[travelPlan](t, expect(t, call(t, app, member.asFriend(), http.MethodGet, "/trips/"+leader.tripID+"/live", nil), http.StatusOK, ""))
	assert.Equal(t, "motorbike", live.Days[0].Return.Mode)
	assert.Equal(t, plan.Days[0].Items[1].Travel, live.Days[0].Items[1].Travel, "the other chặng stay as they were")
}

func TestUC_07_0004_Extra_OneAccountSendsFewPricesADay(t *testing.T) {
	app, _, _ := newPlanApp(t)
	leader := seedRequestUser(t, app, "travel-limit", "Hà")
	require.NoError(t, app.DB.Exec("UPDATE trips SET destination_id = (SELECT destination_id FROM destinations WHERE name = 'Hà Nội') WHERE trip_id = ?", leader.tripID).Error)
	report := func(price int64) int {
		return authorizedJSON(t, app, leader.token, http.MethodPost, "/api/v1/trips/"+leader.tripID+"/ride-prices",
			map[string]any{"travel_mode": "car", "km": 5, "hour": 10, "price_vnd": price}).Code
	}
	allowed := app.config.RateLimit.RidePrice.Count
	assert.Equal(t, http.StatusUnprocessableEntity, report(5000), "a refused price does not count")
	for range allowed {
		assert.Equal(t, http.StatusOK, report(100000))
	}
	assert.Equal(t, http.StatusOK, report(100000), "the advice does not run out")
	var stored int
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM ride_prices").Scan(&stored).Error)
	assert.Equal(t, allowed, stored)
}

func TestUC_07_0004_Extra_RealPricesReplaceTheAssumedOnes(t *testing.T) {
	app, _, worker := newPlanApp(t, func(c *config.Config) { c.RateLimit.RidePrice.Count = c.Plans.Fares.Reports.MinPrices })
	leader := seedRequestUser(t, app, "travel-prices", "Hà")
	require.NoError(t, app.DB.Exec("UPDATE trips SET destination_id = (SELECT destination_id FROM destinations WHERE name = 'Hà Nội') WHERE trip_id = ?", leader.tripID).Error)
	report := func(price int64) groupReply {
		reply := authorizedJSON(t, app, leader.token, http.MethodPost, "/api/v1/trips/"+leader.tripID+"/ride-prices",
			map[string]any{"travel_mode": "car", "km": 5, "hour": 10, "price_vnd": price})
		return groupReply{Status: reply.Code}
	}
	highAtTen := func() float64 {
		suggestedTravel(t, app, leader, map[string]any{"days": 1, "budget_vnd": 1500000, "start_date": tripDate(10)})
		modes := enqueuedInstance(t, worker)["travel"].(map[string]any)["modes"].(map[string]any)
		for _, row := range modes["car"].(map[string]any)["fare_buckets"].([]any) {
			if span := row.([]any); span[0].(float64) <= 600 && span[1].(float64) > 600 {
				return span[2].(float64)
			}
		}
		return 0
	}
	worker.answerWithRide(hotelOf(t, app, "Hà Nội"), "car")

	needed := app.config.Plans.Fares.Reports.MinPrices
	for range needed - 1 {
		assert.Equal(t, http.StatusOK, report(100000).Status)
	}
	assert.InDelta(t, 1.2, highAtTen(), 1e-9)
	assert.Equal(t, http.StatusUnprocessableEntity, report(5000).Status, "nobody pays 5.000 đ for 5 km by car")
	assert.Equal(t, http.StatusOK, report(100000).Status)
	assert.Greater(t, highAtTen(), 1.3)

	var columns []string
	require.NoError(t, app.DB.Raw("SELECT column_name FROM information_schema.columns WHERE table_name = 'ride_prices' AND table_schema = current_schema() ORDER BY column_name").Scan(&columns).Error)
	assert.Equal(t, []string{"destination_id", "hour", "km", "mode", "price", "ride_price_id"}, columns, "neither the person nor the chuyến đi")
	var stored int
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM ride_prices").Scan(&stored).Error)
	assert.Equal(t, needed, stored, "the refused price is not kept")
}

func TestUC_07_0004_Extra_APriceIsComparedWithTheOtherWays(t *testing.T) {
	app, _, _ := newPlanApp(t)
	leader := seedRequestUser(t, app, "ride-advice", "Hà")
	for index, name := range []string{"Linh", "Mai", "An", "Tú"} {
		addTripMember(t, app, leader, fmt.Sprintf("ride-advice-%d", index), name)
	}
	require.NoError(t, app.DB.Exec("UPDATE trips SET destination_id = ? WHERE trip_id = ?", destinationID(t, app, "Hà Nội"), leader.tripID).Error)
	type option struct {
		Kind string `json:"kind"`
		Mode string `json:"mode"`
		Hour int    `json:"hour"`
		High int64  `json:"high_vnd"`
	}
	type advice struct {
		Stored    bool     `json:"stored"`
		Paid      int64    `json:"paid_vnd"`
		Vehicles  int      `json:"vehicles"`
		UsualHigh int64    `json:"usual_high_vnd"`
		Better    []option `json:"better"`
		Advice    string   `json:"advice"`
	}
	ask := func(km float64, hour int, price int64) advice {
		return read[advice](t, expect(t, call(t, app, leader.asFriend(), http.MethodPost, "/trips/"+leader.tripID+"/ride-prices",
			map[string]any{"travel_mode": "car", "km": km, "hour": hour, "price_vnd": price}), http.StatusOK, ""))
	}
	kinds := func(found advice) (kinds []string) {
		for _, better := range found.Better {
			kinds = append(kinds, better.Kind+" "+better.Mode)
			assert.Less(t, better.High, found.Paid, "only what is cheaper at its high end")
		}
		return kinds
	}

	// Five people take two cars. At 18:00 the assumed range is the widest, from 19:00 on it is lower again.
	rush := ask(5, 18, 130000)
	assert.True(t, rush.Stored)
	assert.Equal(t, 2, rush.Vehicles)
	assert.Equal(t, int64(260000), rush.Paid)
	assert.Contains(t, kinds(rush), "wait car")
	assert.NotContains(t, kinds(rush), "walk walk", "5 km is no walk")
	for _, better := range rush.Better {
		if better.Kind == "wait" {
			assert.Equal(t, 19, better.Hour)
		}
	}
	assert.NotEmpty(t, rush.Advice)

	assert.Equal(t, "walk walk", kinds(ask(1, 10, 60000))[0], "a short way is free on foot")
	cheap := ask(5, 10, 40000)
	assert.Empty(t, cheap.Better)
	assert.Greater(t, cheap.UsualHigh, cheap.Paid)
}
