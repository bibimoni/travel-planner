package service_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// The instance the builder produces must be readable by the solver that will solve it:
// these tests read it the way workspace/worker/src/solver/model.rs does (same JSON keys,
// same day numbering), so a key rename fails here instead of in the Rust worker.

// requiredPlace is one place the trip must visit; avoidItem is a category the solver must skip.
func buildTestInstance(t *testing.T, members []service.PlanMember, request model.PlanRequest, places []service.Place) map[string]any {
	t.Helper()
	instance, err := service.BuildInstance(service.InstanceInput{
		InstanceID:   "trip-test",
		Members:      members,
		Request:      request,
		Places:       places,
		StartBase:    "base_1",
		EndBaseFixed: "base_1",
		Defaults:     testInstanceDefaults(),
	})
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(instance, &decoded), "the instance is JSON the solver can parse")
	return decoded
}

func testInstanceDefaults() service.InstanceDefaults {
	return service.InstanceDefaults{
		Days: 2, DayStartMinute: 8 * 60, DayEndMinute: 20 * 60,
		MoneyUnitVND: 1000, LambdaDay: 0.5, LambdaMember: 1.0,
		CostWeightMoney: 0.002, CostWeightTime: 0.001,
		TravelMode: "walk",
		Modes: map[string]service.TravelMode{
			"walk": {SpeedKMH: 4.5, CostPerKM: 0, CostKind: "flat", FatiguePerMinute: 2.8},
		},
		Buckets: [][3]float64{{0, 510, 1.25}, {510, 570, 1.0}, {570, 960, 1.15}, {960, 1200, 1.0}, {1200, 1440, 1.05}},
		// The seed archetypes: a comfortable walker carries the p2 burden, a fast one less.
		PaceFatigueLimit: map[string]float64{
			"relaxed": 710.4, "normal": 1031.8, "fast": 1571.6,
		},
		NeutralFatigueLimit: 1031.8,
		ValueWeights:        service.ValueWeights{Base: 1.0, PlaceType: 3.0, Activity: 2.0, Avoid: 0.0},
		LodgingVND:          300000, // the seed's one night at the base hotel
	}
}

// seedTestPlaces is a small slice of the Hoàn Kiếm seed: a base, two pois with the
// seed's categories, and the synthetic fields the builder reads.
func seedTestPlaces() []service.Place {
	return []service.Place{
		{
			PlaceID: "base_1", RefID: "osm:node/1", Name: "Khách sạn", Category: "base", Kind: "base",
			Lat: 21.0340, Lon: 105.8471, CostVND: 300000, VisitMinutes: 60, FeeKind: "shared",
			Windows: []service.Window{{Open: 480, Close: 1200}},
		},
		{
			PlaceID: "poi_art", RefID: "osm:node/2", Name: "Mural", Category: "art", Kind: "poi",
			Lat: 21.0369, Lon: 105.8539, CostVND: 40740, VisitMinutes: 38, FeeKind: "per_person",
			Windows: []service.Window{{Open: 611, Close: 1244}}, Fatigue: 46.38,
		},
		{
			PlaceID: "poi_history", RefID: "osm:node/3", Name: "Đền Ngọc Sơn", Category: "history", Kind: "poi",
			Lat: 21.0308, Lon: 105.8524, CostVND: 30000, VisitMinutes: 60, FeeKind: "per_person",
			Windows: []service.Window{{Open: 480, Close: 1140}}, Fatigue: 78.59,
		},
		{
			PlaceID: "poi_food", RefID: "osm:node/4", Name: "Bún chả", Category: "leisure", Kind: "poi",
			Lat: 21.0320, Lon: 105.8500, CostVND: 45000, VisitMinutes: 45, FeeKind: "per_person",
			Windows: []service.Window{{Open: 660, Close: 840}}, Fatigue: 30.0,
		},
	}
}

// A nhóm member with no YÊU CẦU CÁ NHÂN falls back to their profile; with neither, to
// neutral values: the builder never leaves a member out of the party.
func TestBuildInstanceCarriesEveryMemberWithEqualWeights(t *testing.T) {
	members := []service.PlanMember{
		{UserID: "u1", Pace: "relaxed"},
		{UserID: "u2", Pace: "fast"},
		{UserID: "u3"},
	}
	instance := buildTestInstance(t, members, model.PlanRequest{Days: 2, BudgetVND: 1000000}, seedTestPlaces())

	party := instance["party"].(map[string]any)
	raw := party["members"].([]any)
	require.Len(t, raw, 3)
	for index, entry := range raw {
		member := entry.(map[string]any)
		assert.Equal(t, members[index].UserID, member["id"])
		assert.InDelta(t, 1.0/3.0, member["weight"], 1e-9, "every member counts equally")
	}
}

// Preferences become per-member values: a preferred place type or activity raises a
// place above the base value, and an avoid item removes it for that member alone.
func TestBuildInstanceTurnsPreferencesIntoValues(t *testing.T) {
	members := []service.PlanMember{
		{UserID: "u1", PlaceTypes: []string{"art"}, Avoid: []string{"leisure"}},
		{UserID: "u2", Activities: []string{"history"}},
	}
	instance := buildTestInstance(t, members, model.PlanRequest{Days: 2, BudgetVND: 1000000}, seedTestPlaces())

	values := placeValues(t, instance)
	// base 1 + place type 3 (art) raised u1's art place above the base value.
	assert.InDelta(t, 4.0, values["poi_art"]["u1"], 1e-9)
	// An avoid item drops the place for the member who named it, and only for them.
	assert.InDelta(t, 0.0, values["poi_food"]["u1"], 1e-9)
	assert.InDelta(t, 1.0, values["poi_food"]["u2"], 1e-9, "u2 never avoided food")
	// Activity match: base 1 + activity 2.
	assert.InDelta(t, 3.0, values["poi_history"]["u2"], 1e-9)
	assert.InDelta(t, 1.0, values["poi_history"]["u1"], 1e-9)
	// A place nobody named keeps the base value.
	assert.InDelta(t, 1.0, values["poi_art"]["u2"], 1e-9)
}

// The normalizer is what turns values into a [0,1] satisfaction, so it must be the sum
// of that member's own top values, never a shared constant.
func TestBuildInstanceNormalizesByEachMembersTopValues(t *testing.T) {
	members := []service.PlanMember{{UserID: "u1", PlaceTypes: []string{"art"}}, {UserID: "u2"}}
	instance := buildTestInstance(t, members, model.PlanRequest{Days: 2, BudgetVND: 1000000}, seedTestPlaces())

	normalizers := instance["party"].(map[string]any)["normalizers"].(map[string]any)
	values := placeValues(t, instance)
	// u1's values are 4, 1, 1, 0 → their top values sum to 6.
	assert.InDelta(t, 6.0, normalizers["u1"], 1e-9)
	// u2 has neutral values 1, 1, 1 → 3.
	assert.InDelta(t, 3.0, normalizers["u2"], 1e-9)
	for _, member := range []string{"u1", "u2"} {
		total := 0.0
		for _, value := range values {
			total += value[member]
		}
		assert.Positive(t, normalizers[member].(float64), "a normalizer of %s must be usable", member)
		assert.InDelta(t, total, normalizers[member].(float64), 1e-9,
			"the normalizer is the sum of that member's own values")
	}
}

// travel_pace maps to the solver's fatigue_limit through config, not a hard-coded table.
func TestBuildInstanceMapsTravelPaceToFatigueLimit(t *testing.T) {
	members := []service.PlanMember{
		{UserID: "u1", Pace: "relaxed"},
		{UserID: "u2", Pace: "fast"},
		{UserID: "u3"},
	}
	instance := buildTestInstance(t, members, model.PlanRequest{Days: 2, BudgetVND: 1000000}, seedTestPlaces())

	limits := instance["party"].(map[string]any)["fatigue_limit"].(map[string]any)
	assert.InDelta(t, 710.4, limits["u1"], 1e-9)
	assert.InDelta(t, 1571.6, limits["u2"], 1e-9)
	assert.InDelta(t, testInstanceDefaults().NeutralFatigueLimit, limits["u3"], 1e-9,
		"a member with no pace keeps the neutral limit")
}

// The group shares every leg, so the strictest member cap wins; no cap keeps the field absent.
func TestBuildInstanceUsesStrictestMaxLegMinutes(t *testing.T) {
	twenty, twelve, eighteen, eight := 20.0, 12.0, 18.0, 8.0
	members := []service.PlanMember{
		{UserID: "u1", MaxLegMinutes: &twenty},
		{UserID: "u2", MaxLegMinutes: &twelve},
		{UserID: "u3"},
	}
	instance := buildTestInstance(t, members,
		model.PlanRequest{Days: 2, BudgetVND: 1000000, MaxLegMinutes: &eighteen}, seedTestPlaces())
	party := instance["party"].(map[string]any)
	assert.InDelta(t, twelve, party["max_leg_minutes"], 1e-9)

	instance = buildTestInstance(t, members,
		model.PlanRequest{Days: 2, BudgetVND: 1000000, MaxLegMinutes: &eight}, seedTestPlaces())
	party = instance["party"].(map[string]any)
	assert.InDelta(t, eight, party["max_leg_minutes"], 1e-9)

	instance = buildTestInstance(t, []service.PlanMember{{UserID: "u1"}},
		model.PlanRequest{Days: 2, BudgetVND: 1000000}, seedTestPlaces())
	party = instance["party"].(map[string]any)
	assert.NotContains(t, party, "max_leg_minutes", "an absent cap means no limit")
}

// The seed gives one daily schedule; the instance repeats it as a window on each of the
// trip's days, shifted to that day's absolute minutes, and drops a place closed all day.
func TestBuildInstanceRepeatsWindowsOnEveryTripDay(t *testing.T) {
	places := seedTestPlaces()
	// A place whose only window starts before the day can end is still legal on day 1;
	// this one has no window at all, so the solver can never visit it.
	places = append(places, service.Place{
		PlaceID: "poi_closed", RefID: "osm:node/9", Name: "Đóng cửa", Category: "art", Kind: "poi",
		Lat: 21.03, Lon: 105.85, CostVND: 0, VisitMinutes: 30, FeeKind: "per_person",
	})
	instance := buildTestInstance(t, []service.PlanMember{{UserID: "u1"}},
		model.PlanRequest{Days: 2, BudgetVND: 1000000}, places)

	config := instance["config"].(map[string]any)
	assert.InDelta(t, 2, config["days"], 1e-9)
	// Day d starts at (d-1)·1440 + 08:00 and lasts 12 hours.
	assert.Equal(t, []any{480.0, 1920.0}, config["day_start_abs"])
	assert.Equal(t, []any{720.0, 720.0}, config["day_budget"])

	windows := map[string]map[string][][]float64{}
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["windows"] == nil {
			continue
		}
		byDay := map[string][][]float64{}
		for day, list := range place["windows"].(map[string]any) {
			for _, window := range list.([]any) {
				span := window.([]any)
				byDay[day] = append(byDay[day], []float64{span[0].(float64), span[1].(float64)})
			}
		}
		windows[place["id"].(string)] = byDay
	}
	require.Contains(t, windows, "poi_art")
	// The seed window 611..1244 on day 1; day 2 is the same clock time one day later.
	assert.Equal(t, [][]float64{{611, 1244}}, windows["poi_art"]["1"])
	assert.Equal(t, [][]float64{{611 + 1440, 1244 + 1440}}, windows["poi_art"]["2"])
	assert.NotContains(t, windows, "poi_closed", "a place with no open window is not offered")
}

// The budget the member typed is in đồng; the solver works in the worker's money unit.
func TestBuildInstanceConvertsBudgetToMoneyUnits(t *testing.T) {
	instance := buildTestInstance(t, []service.PlanMember{{UserID: "u1"}},
		model.PlanRequest{Days: 2, BudgetVND: 1500000}, seedTestPlaces())

	config := instance["config"].(map[string]any)
	assert.InDelta(t, 1500.0, config["money_budget"], 1e-9, "1.500.000 đồng / 1000")

	fees := map[string]float64{}
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		fees[place["id"].(string)] = place["fee"].(float64)
	}
	assert.InDelta(t, 40.74, fees["poi_art"], 1e-9, "the seed's fee in money units")
	assert.InDelta(t, 30.0, fees["poi_history"], 1e-9)
	assert.InDelta(t, 300.0, dueLodging(instance, "base_1"), 1e-9, "lodging is in money units too")
}

// must_visit becomes mandatory, and an avoid item removes the place from the instance
// entirely: no member can be sent somewhere the nhóm ruled out.
func TestBuildInstanceAppliesMustVisitAndAvoid(t *testing.T) {
	members := []service.PlanMember{{UserID: "u1", Avoid: []string{"leisure"}}}
	request := model.PlanRequest{
		Days: 2, BudgetVND: 1000000,
		MustVisit: []string{"poi_history"}, Avoid: []string{"poi_food"},
	}
	instance := buildTestInstance(t, members, request, seedTestPlaces())

	mandatory := map[string]bool{}
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		mandatory[place["id"].(string)] = place["mandatory"] == true
	}
	assert.True(t, mandatory["poi_history"], "a must-visit place is mandatory")
	assert.False(t, mandatory["poi_art"])
	assert.NotContains(t, mandatory, "poi_food", "an avoided place is not in the instance at all")
}

// A planner cannot build a plan for a chuyến đi nobody is in, over zero days, or with a
// budget the solver cannot honour.
func TestBuildInstanceRefusesUnusableInput(t *testing.T) {
	for name, tc := range map[string]struct {
		members []service.PlanMember
		request model.PlanRequest
		places  []service.Place
	}{
		"no member":                        {request: model.PlanRequest{Days: 2, BudgetVND: 1000000}, places: seedTestPlaces()},
		"no budget":                        {members: []service.PlanMember{{UserID: "u1"}}, request: model.PlanRequest{Days: 2}, places: seedTestPlaces()},
		"more days than the solver allows": {members: []service.PlanMember{{UserID: "u1"}}, request: model.PlanRequest{Days: 8, BudgetVND: 1000000}, places: seedTestPlaces()},
		"no place to visit":                {members: []service.PlanMember{{UserID: "u1"}}, request: model.PlanRequest{Days: 2, BudgetVND: 1000000}, places: seedTestPlaces()[:1]},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := service.BuildInstance(service.InstanceInput{
				InstanceID: "trip-test", Members: tc.members, Request: tc.request, Places: tc.places,
				StartBase: "base_1", EndBaseFixed: "base_1", Defaults: testInstanceDefaults(),
			})
			var clientErr *model.Error
			require.ErrorAs(t, err, &clientErr)
			assert.Equal(t, "NO_FEASIBLE_PLAN", clientErr.Code, "an unusable input is refused, not queued")
		})
	}
}

func placeValues(t *testing.T, instance map[string]any) map[string]map[string]float64 {
	t.Helper()
	values := map[string]map[string]float64{}
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		byMember := map[string]float64{}
		if rawValues, ok := place["values"].(map[string]any); ok {
			for member, value := range rawValues {
				byMember[member] = value.(float64)
			}
		}
		values[place["id"].(string)] = byMember
	}
	return values
}

func dueLodging(instance map[string]any, baseID string) float64 {
	lodging, _ := instance["lodging_cost"].(map[string]any)
	value, _ := lodging[baseID].(float64)
	return value
}

// A member's avoid list lowers that member's own value of a place; it never removes the
// place for anyone else. Only the request's avoid list (places the nhóm ruled out) removes
// a place from the instance.
func TestBuildInstanceKeepsAMembersAvoidedPlaceForTheOthers(t *testing.T) {
	members := []service.PlanMember{
		{UserID: "u1", Avoid: []string{"leisure"}},
		{UserID: "u2", PlaceTypes: []string{"leisure"}},
	}
	instance := buildTestInstance(t, members, model.PlanRequest{Days: 2, BudgetVND: 1000000}, seedTestPlaces())

	values := placeValues(t, instance)
	require.Contains(t, values, "poi_food", "u2 never avoided it, so it stays in the instance")
	assert.InDelta(t, 0.0, values["poi_food"]["u1"], 1e-9, "u1's own value of it is nothing")
	assert.InDelta(t, 4.0, values["poi_food"]["u2"], 1e-9, "and u2 still prefers that place type")
}
