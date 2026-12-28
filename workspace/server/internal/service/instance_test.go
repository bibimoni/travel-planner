package service_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// testWalkMET is the 17190 walking MET given to hand-built unit-test instances.
const testWalkMET = 3.8

// The instance the builder produces must be readable by the solver that will solve it:
// these tests read it the way workspace/worker/src/solver/model.rs does (same JSON keys,
// same day numbering), so a key rename fails here instead of in the Rust worker.

func buildTestInstance(t *testing.T, members []service.PlanMember, request model.PlanRequest, places []service.Place, adjust ...func(*service.InstanceDefaults)) map[string]any {
	t.Helper()
	defaults := testInstanceDefaults()
	for _, change := range adjust {
		change(&defaults)
	}
	instance, err := service.BuildInstance(service.InstanceInput{
		InstanceID:   "trip-test",
		Members:      members,
		Request:      request,
		Places:       places,
		ActivityMETs: map[string]float64{"17190": testWalkMET},
		StartBase:    "base_1",
		EndBaseFixed: "base_1",
		Defaults:     defaults,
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
		TravelMode:        "walk",
		ModeActivityCodes: map[string]string{"walk": "17190"},
		Modes: map[string]service.TravelMode{
			"walk": {SpeedKMH: 4.5, HourlyFactors: [][3]float64{{0, 1440, 1}}},
		},
		// The seed archetypes: a comfortable walker carries the p2 burden, a fast one less.
		PaceFatigueLimit: map[string]float64{
			"relaxed": 710.4, "normal": 1031.8, "fast": 1571.6,
		},
		NeutralFatigueLimit:     1031.8,
		ValueWeights:            service.ValueWeights{Base: 1.0, PreferredFactor: 1.5},
		LodgingVND:              300000, // the seed's one night at the base hotel
		DefaultDestination:      "Hà Nội",
		MealKinds:               []string{"restaurant", "cafe"},
		MealCreditKcal:          550,
		UnknownHoursOpenMinute:  480,
		UnknownHoursCloseMinute: 1080,
		CategoryVarietyShare:    0.25,
	}
}

func everyTestDay(window service.Window) [7][]service.Window {
	var out [7][]service.Window
	for day := range out {
		out[day] = []service.Window{window}
	}
	return out
}

// seedTestPlaces is a small hand-built catalog slice: a base, three pois with weekdays,
// fees and energy worked out from the activity table.
func seedTestPlaces() []service.Place {
	return []service.Place{
		{
			PlaceID: "base_1", RefID: "osm:node/1", Name: "Khách sạn", Category: "base", Kind: "base",
			Lat: 21.0340, Lon: 105.8471, CostVND: 300000, VisitMinutes: 60, FeeKind: "shared",
			WeekdayWindows: everyTestDay(service.Window{Open: 480, Close: 1200}),
		},
		{
			PlaceID: "poi_art", RefID: "osm:node/2", Name: "Mural", Category: "art", Kind: "poi",
			Lat: 21.0369, Lon: 105.8539, CostVND: 40740, VisitMinutes: 38, FeeKind: "per_person",
			WeekdayWindows: everyTestDay(service.Window{Open: 611, Close: 1244}), Fatigue: 46.38,
		},
		{
			PlaceID: "poi_history", RefID: "osm:node/3", Name: "Đền Ngọc Sơn", Category: "history", Kind: "poi",
			Lat: 21.0308, Lon: 105.8524, CostVND: 30000, VisitMinutes: 60, FeeKind: "per_person",
			WeekdayWindows: everyTestDay(service.Window{Open: 480, Close: 1140}), Fatigue: 78.59,
		},
		{
			PlaceID: "poi_food", RefID: "osm:node/4", Name: "Bún chả", Category: "leisure", Kind: "poi",
			Lat: 21.0320, Lon: 105.8500, CostVND: 45000, VisitMinutes: 45, FeeKind: "per_person", PlaceKind: "restaurant",
			WeekdayWindows: everyTestDay(service.Window{Open: 660, Close: 840}), Fatigue: 30.0,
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

// Every POI has the same base value until scoring and condition factors arrive; only
// an explicitly preferred place receives the configured multiplier for that member.
func TestBuildInstanceUsesNeutralValuesAndPreferredFactor(t *testing.T) {
	members := []service.PlanMember{
		{UserID: "u1", Preferred: []string{"poi_art"}},
		{UserID: "u2"},
	}
	instance := buildTestInstance(t, members, model.PlanRequest{Days: 2, BudgetVND: 1000000}, seedTestPlaces())

	values := placeValues(t, instance)
	assert.InDelta(t, 1.5, values["poi_art"]["u1"], 1e-9)
	assert.InDelta(t, 1.0, values["poi_history"]["u1"], 1e-9)
	assert.InDelta(t, 1.0, values["poi_food"]["u1"], 1e-9)
	for _, placeID := range []string{"poi_art", "poi_history", "poi_food"} {
		assert.InDelta(t, 1.0, values[placeID]["u2"], 1e-9)
	}
	assert.InDelta(t, 0.0, values["base_1"]["u1"], 1e-9, "the lodging base has no visit value")
}

// The normalizer is what turns values into a [0,1] satisfaction, so it must be the sum
// of that member's own top values, never a shared constant.
func TestBuildInstanceNormalizesByEachMembersTopValues(t *testing.T) {
	members := []service.PlanMember{{UserID: "u1"}, {UserID: "u2"}}
	instance := buildTestInstance(t, members, model.PlanRequest{Days: 2, BudgetVND: 1000000}, seedTestPlaces())

	normalizers := instance["party"].(map[string]any)["normalizers"].(map[string]any)
	values := placeValues(t, instance)
	assert.InDelta(t, 3.0, normalizers["u1"], 1e-9)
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

// Category and raw OSM predicates add only their configured whitelist tags. Unknown
// categories, keys, values and value types add nothing.
func TestBuildInstanceDerivesWhitelistedPlaceTags(t *testing.T) {
	places := seedTestPlaces()
	places[1].OSMTags = map[string]any{"wheelchair": "no"}
	places[2].OSMTags = map[string]any{"historic": "memorial", "highway": "steps"}
	places[3].OSMTags = map[string]any{"amenity": "restaurant", "wheelchair": true}
	instance := buildTestInstance(t, []service.PlanMember{{UserID: "u1"}},
		model.PlanRequest{Days: 2, BudgetVND: 1000000}, places, func(defaults *service.InstanceDefaults) {
			defaults.PlaceTagRules = []service.PlaceTagRule{
				{Tag: "outdoor", Categories: []string{"art"}, OSMTags: map[string][]string{"historic": {"memorial"}}},
				{Tag: "steep", OSMTags: map[string][]string{"highway": {"steps"}}},
				{Tag: "no_wheelchair", OSMTags: map[string][]string{"wheelchair": {"no"}}},
			}
		})

	tags := map[string][]string{}
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		for _, tag := range place["tags"].([]any) {
			tags[place["id"].(string)] = append(tags[place["id"].(string)], tag.(string))
		}
		if _, ok := tags[place["id"].(string)]; !ok {
			tags[place["id"].(string)] = []string{}
		}
	}
	assert.Equal(t, []string{"no_wheelchair", "outdoor"}, tags["poi_art"])
	assert.Equal(t, []string{"outdoor", "steep"}, tags["poi_history"])
	assert.Empty(t, tags["poi_food"])
	assert.Empty(t, tags["base_1"])
}

// The nhóm goes together, so its slowest pace limits the stops of every day; required places and an asked limit come first.
func TestBuildInstanceLimitsStopsToTheSlowestPace(t *testing.T) {
	stops := func(limits model.PlanLimits, required []string, paces ...string) any {
		in := conditionInstanceInput(seedTestPlaces(), nil)
		in.Defaults.PaceMaxStops = map[string]int{"relaxed": 1}
		in.Request.Limits, in.Request.MustVisit = limits, required
		for index, pace := range paces {
			in.Members[index].Pace = pace
		}
		raw, err := service.BuildInstance(in)
		require.NoError(t, err)
		var instance map[string]any
		require.NoError(t, json.Unmarshal(raw, &instance))
		return instance["config"].(map[string]any)["day_max_stops"]
	}
	assert.Equal(t, []any{1.0, 1.0}, stops(model.PlanLimits{}, nil, "fast", "relaxed"))
	assert.Nil(t, stops(model.PlanLimits{}, nil, "fast", "normal"), "no limit without a relaxed member")
	assert.Equal(t, []any{3.0, 3.0}, stops(model.PlanLimits{MaxStopsPerDay: 3}, nil, "relaxed"))
	assert.Equal(t, []any{2.0, 2.0}, stops(model.PlanLimits{}, []string{"poi_art", "poi_history", "poi_food"}, "relaxed"))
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
	// The window is clamped to the trip's day horizon; day 2 is the same clock time one day later.
	assert.Equal(t, [][]float64{{611, 1200}}, windows["poi_art"]["1"])
	assert.Equal(t, [][]float64{{611 + 1440, 1200 + 1440}}, windows["poi_art"]["2"])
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
	members := []service.PlanMember{{UserID: "u1", MustVisit: []string{"poi_art"}}}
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
	assert.True(t, mandatory["poi_history"], "a request must-visit place is mandatory")
	assert.True(t, mandatory["poi_art"], "a member's required place stays mandatory")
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

func testConditionLimits() service.ConditionLimits {
	levels := func(light, medium, heavy [2]float64) map[string][2]float64 {
		return map[string][2]float64{"nhẹ": light, "vừa": medium, "nặng": heavy}
	}
	return service.ConditionLimits{
		Effects: map[string]service.ConditionEffectBounds{
			"fatigue_scale":   {Absolute: [2]float64{0.05, 1}, Levels: levels([2]float64{0.85, 1}, [2]float64{0.55, 0.85}, [2]float64{0.05, 0.55})},
			"value_factor":    {Absolute: [2]float64{0, 1}, Levels: levels([2]float64{0.75, 1}, [2]float64{0.4, 0.75}, [2]float64{0, 0.4})},
			"max_leg_minutes": {Absolute: [2]float64{5, 120}, Levels: levels([2]float64{45, 120}, [2]float64{20, 45}, [2]float64{5, 20})},
			"day_start":       {Absolute: [2]float64{8, 12}, Levels: levels([2]float64{8, 9}, [2]float64{9, 10}, [2]float64{10, 12})},
		},
		MinFatigueFactor: 0.25,
		MaxExcludedShare: 0.25,
	}
}

func conditionNumber(value float64) *float64 { return &value }

func conditionInstanceInput(places []service.Place, inferred *service.ConditionSet) service.InstanceInput {
	defaults := testInstanceDefaults()
	defaults.Conditions = testConditionLimits()
	defaults.Conditions.MaxExcludedShare = 0.5
	defaults.PlaceTagRules = []service.PlaceTagRule{
		{Tag: "steep", Categories: []string{"art"}, OSMTags: map[string][]string{"highway": {"steps"}}},
		{Tag: "no_wheelchair", OSMTags: map[string][]string{"wheelchair": {"no"}}},
		{Tag: "outdoor", Categories: []string{"art"}},
	}
	return service.InstanceInput{InstanceID: "trip-test", Members: []service.PlanMember{{UserID: "u1"}, {UserID: "u2"}},
		Request: model.PlanRequest{Days: 2, BudgetVND: 1000000}, Places: places, Inferred: inferred,
		ActivityMETs: map[string]float64{"17190": testWalkMET},
		StartBase:    "base_1", EndBaseFixed: "base_1", Defaults: defaults}
}

func buildConditionInstance(t *testing.T, places []service.Place, inferred *service.ConditionSet) map[string]any {
	t.Helper()
	raw, err := service.BuildInstance(conditionInstanceInput(places, inferred))
	require.NoError(t, err)
	var instance map[string]any
	require.NoError(t, json.Unmarshal(raw, &instance))
	return instance
}

// Conditions from multiple notes and members combine once per member/place: minimum fatigue,
// multiplied values, strictest group leg cap, and the union of inaccessible places.
func TestBuildInstanceCombinesConditionEffects(t *testing.T) {
	places := seedTestPlaces()
	places[1].OSMTags = map[string]any{"highway": "steps"}
	places[2].OSMTags = map[string]any{"highway": "steps", "wheelchair": "no"}
	inferred := &service.ConditionSet{Members: []service.ConditionMember{
		{Member: "u1", Conditions: []service.MemberCondition{{Quote: "đau gối", Effects: []service.ConditionEffect{
			{Kind: "fatigue_scale", Level: "nhẹ", Value: conditionNumber(0.8)},
			{Kind: "fatigue_scale", Level: "vừa", Value: conditionNumber(0.6)},
			{Kind: "value_factor", Match: &service.ConditionMatch{TagsAny: []string{"steep"}}, Level: "vừa", Value: conditionNumber(0.5)},
			{Kind: "value_factor", Match: &service.ConditionMatch{TagsAny: []string{"steep"}}, Level: "nặng", Value: conditionNumber(0.25)},
			{Kind: "max_leg_minutes", Level: "nặng", Value: conditionNumber(15)},
			{Kind: "max_leg_minutes", Level: "nặng", Value: conditionNumber(12)},
		}}}},
		{Member: "u2", Conditions: []service.MemberCondition{{Quote: "xe lăn", Effects: []service.ConditionEffect{
			{Kind: "exclude", Match: &service.ConditionMatch{TagsAny: []string{"no_wheelchair"}}},
			{Kind: "max_leg_minutes", Level: "nặng", Value: conditionNumber(18)},
		}}}},
	}}
	instance := buildConditionInstance(t, places, inferred)

	party := instance["party"].(map[string]any)
	assert.InDelta(t, 1031.8*0.6, party["fatigue_limit"].(map[string]any)["u1"], 1e-9)
	assert.InDelta(t, 12, party["max_leg_minutes"], 1e-9)
	values := placeValues(t, instance)
	assert.InDelta(t, 0.125, values["poi_art"]["u1"], 1e-9)
	assert.InDelta(t, 1, values["poi_art"]["u2"], 1e-9)
	assert.NotContains(t, values, "poi_history")
}

// The nhóm goes out together, so the latest start anybody asks for counts on every day; the evening stays as it is.
func TestBuildInstanceStartsTheDayWhenConditionsAllow(t *testing.T) {
	wish := func(member string, effect service.ConditionEffect) service.ConditionMember {
		return service.ConditionMember{Member: member, Conditions: []service.MemberCondition{{Quote: "không dậy sớm", Effects: []service.ConditionEffect{effect}}}}
	}
	instance := buildConditionInstance(t, seedTestPlaces(), &service.ConditionSet{Members: []service.ConditionMember{
		wish("u1", service.ConditionEffect{Kind: "day_start", Level: "vừa"}),
		wish("u2", service.ConditionEffect{Kind: "day_start", Level: "nhẹ", Value: conditionNumber(8.25)}),
	}})
	config := instance["config"].(map[string]any)
	assert.Equal(t, []any{570.0, 2010.0}, config["day_start_abs"])
	assert.Equal(t, []any{630.0, 630.0}, config["day_budget"], "20:00 is still the end of the day")
}

// Only matching condition factors are clamped; a preferred place keeps its own multiplier.
func TestBuildInstanceClampsConditionProductBeforePreferredFactor(t *testing.T) {
	inferred := &service.ConditionSet{Members: []service.ConditionMember{
		{Member: "u1", Conditions: []service.MemberCondition{{Quote: "đau gối", Effects: []service.ConditionEffect{
			{Kind: "value_factor", Match: &service.ConditionMatch{TagsAny: []string{"steep"}}, Level: "nhẹ", Value: conditionNumber(0.75)},
		}}}},
		{Member: "u2", Conditions: []service.MemberCondition{{Quote: "đau gối", Effects: []service.ConditionEffect{
			{Kind: "value_factor", Match: &service.ConditionMatch{TagsAny: []string{"steep"}}, Level: "nhẹ", Value: conditionNumber(0.75)},
		}}}},
	}}
	input := conditionInstanceInput(seedTestPlaces(), inferred)
	input.Members[0].Preferred = []string{"poi_art"}     // matching value factor
	input.Members[1].Preferred = []string{"poi_history"} // nonmatching value factor
	input.Defaults.ValueWeights.PreferredFactor = 2
	raw, err := service.BuildInstance(input)
	require.NoError(t, err)
	var instance map[string]any
	require.NoError(t, json.Unmarshal(raw, &instance))

	values := placeValues(t, instance)
	assert.InDelta(t, 1.5, values["poi_art"]["u1"], 1e-9)
	assert.InDelta(t, 2, values["poi_history"]["u2"], 1e-9)
	assert.InDelta(t, 0, values["base_1"]["u1"], 1e-9)
	normalizers := instance["party"].(map[string]any)["normalizers"].(map[string]any)
	assert.InDelta(t, 3.5, normalizers["u1"], 1e-9)
	assert.InDelta(t, 3.75, normalizers["u2"], 1e-9)
}

func TestBuildInstanceAvoidHoursCanCloseAPlaceAndRejectsUnknownKind(t *testing.T) {
	places := seedTestPlaces()
	places[1].WeekdayWindows = everyTestDay(service.Window{Open: 660, Close: 960})
	inferred := &service.ConditionSet{Members: []service.ConditionMember{{Member: "u1", Conditions: []service.MemberCondition{{
		Quote: "chịu nóng kém", Effects: []service.ConditionEffect{{Kind: "avoid_hours",
			Match: &service.ConditionMatch{TagsAny: []string{"outdoor"}}, Hours: []int{11, 16}}},
	}}}}}
	instance := buildConditionInstance(t, places, inferred)
	assert.NotContains(t, placeValues(t, instance), "poi_art")

	inferred.Members[0].Conditions[0].Effects[0] = service.ConditionEffect{Kind: "unknown"}
	_, err := service.BuildInstance(conditionInstanceInput(places, inferred))
	var validation *service.ConditionValidationError
	require.ErrorAs(t, err, &validation)
	require.Len(t, validation.Issues, 1)
	assert.Equal(t, "UNSUPPORTED_KIND", validation.Issues[0].Rule)
}

func TestBuildInstanceRejectsPlaceMatchOnMemberWideEffects(t *testing.T) {
	places := seedTestPlaces()
	for _, kind := range []string{"fatigue_scale", "max_leg_minutes"} {
		inferred := &service.ConditionSet{Members: []service.ConditionMember{{Member: "u1", Conditions: []service.MemberCondition{{
			Quote: "chịu nóng kém", Effects: []service.ConditionEffect{{Kind: kind, Level: "vừa",
				Match: &service.ConditionMatch{TagsAny: []string{"outdoor"}}}},
		}}}}}
		_, err := service.BuildInstance(conditionInstanceInput(places, inferred))
		var validation *service.ConditionValidationError
		require.ErrorAs(t, err, &validation, kind)
		require.Len(t, validation.Issues, 1, kind)
		assert.Equal(t, "MATCH_NOT_SUPPORTED", validation.Issues[0].Rule, kind)
	}
}

func TestBuildInstanceTravelFatigueComesFromTheActivityTable(t *testing.T) {
	instance := buildTestInstance(t, []service.PlanMember{{UserID: "u1"}},
		model.PlanRequest{Days: 2, BudgetVND: 1000000}, seedTestPlaces())
	modes := instance["travel"].(map[string]any)["modes"].(map[string]any)
	assert.InDelta(t, (testWalkMET-1)*model.BodyMassKG/60, modes["walk"].(map[string]any)["fatigue_per_min"], 1e-9, "walking fatigue per minute from the table MET")

	defaults := testInstanceDefaults()
	_, err := service.BuildInstance(service.InstanceInput{
		InstanceID: "trip-test", Members: []service.PlanMember{{UserID: "u1"}},
		Request: model.PlanRequest{Days: 2, BudgetVND: 1000000}, Places: seedTestPlaces(),
		ActivityMETs: map[string]float64{}, StartBase: "base_1", EndBaseFixed: "base_1", Defaults: defaults,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "17190")
}

func TestBuildInstanceCarriesCapacityAndMealRecovery(t *testing.T) {
	places := seedTestPlaces()
	capacity := 4
	places[2].Capacity = &capacity
	places[3].PlaceKind = "restaurant"
	instance := buildTestInstance(t, []service.PlanMember{{UserID: "u1"}},
		model.PlanRequest{Days: 2, BudgetVND: 1000000}, places)
	defaults := testInstanceDefaults()
	converted := conditionInstancePlace(t, instance, "poi_history")
	assert.Equal(t, float64(4), converted["capacity"], "capacity reaches the solver")
	meal := conditionInstancePlace(t, instance, "poi_food")
	assert.Equal(t, true, meal["recovers"])
	assert.InDelta(t, float64(defaults.MealCreditKcal), meal["recovery_cap"], 1e-9)
	assert.InDelta(t, -float64(defaults.MealCreditKcal), meal["fatigue"], 1e-9, "a meal gives energy back")
	art := conditionInstancePlace(t, instance, "poi_art")
	assert.NotContains(t, art, "recovers")
	assert.InDelta(t, 46.38, art["fatigue"], 1e-9)
}

func TestBuildInstanceUsesWeekdayWindowsAndDaytimeForUnknownHours(t *testing.T) {
	places := seedTestPlaces()
	var weekdayWindows [7][]service.Window
	weekdayWindows[0] = []service.Window{{Open: 480, Close: 600}} // Monday
	weekdayWindows[1] = []service.Window{{Open: 600, Close: 720}} // Tuesday
	places[1].WeekdayWindows = weekdayWindows
	places[1].HoursState = model.PlaceFactPrepared
	places[2].HoursState = model.PlaceFactUnknown

	defaults := testInstanceDefaults()
	instance, err := service.BuildInstance(service.InstanceInput{
		InstanceID: "trip-weekdays", StartDate: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC), // Monday
		Members: []service.PlanMember{{UserID: "u1"}}, Request: model.PlanRequest{Days: 2, BudgetVND: 1000000},
		Places: places, ActivityMETs: map[string]float64{"17190": testWalkMET},
		StartBase: "base_1", EndBaseFixed: "base_1", Defaults: defaults,
	})
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(instance, &decoded))
	art := conditionInstancePlace(t, decoded, "poi_art")
	windows := art["windows"].(map[string]any)
	assert.Equal(t, []any{[]any{480.0, 600.0}}, windows["1"], "Monday's window")
	assert.Equal(t, []any{[]any{600.0 + 1440, 720.0 + 1440}}, windows["2"], "Tuesday's window")
	history := conditionInstancePlace(t, decoded, "poi_history")
	assert.Equal(t, []any{[]any{float64(defaults.UnknownHoursOpenMinute), float64(defaults.UnknownHoursCloseMinute)}},
		history["windows"].(map[string]any)["1"], "unknown hours are planned in daytime only")
}

func conditionInstancePlace(t *testing.T, instance map[string]any, placeID string) map[string]any {
	t.Helper()
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["id"] == placeID {
			return place
		}
	}
	t.Fatalf("place %s is absent from the instance", placeID)
	return nil
}

func TestBuildInstanceLeavesOutZeroDurationPlace(t *testing.T) {
	places := seedTestPlaces()
	for index := range places {
		if places[index].PlaceID == "poi_art" {
			places[index].VisitMinutes = 0
			places[index].Fatigue = 0
		}
	}
	instance := buildTestInstance(t, []service.PlanMember{{UserID: "u1"}},
		model.PlanRequest{Days: 2, BudgetVND: 1000000}, places)
	for _, raw := range instance["places"].([]any) {
		assert.NotEqual(t, "poi_art", raw.(map[string]any)["id"], "a place with no duration is not scheduled")
	}
}

// modesInstance builds with walking, rides and an own motorbike configured, and reads back what the solver chooses from.
func modesInstance(t *testing.T, request model.PlanRequest, fares map[string]service.Fare) (config, modes, matrix map[string]any) {
	t.Helper()
	defaults := testInstanceDefaults()
	defaults.Ways = []string{"walk", "car"}
	defaults.Modes = map[string]service.TravelMode{
		"walk":          {SpeedKMH: 4.5, MaxMinutes: 30, HourlyFactors: [][3]float64{{0, 1440, 1}}},
		"car":           {SpeedKMH: 20, Seats: 4, HourlyFactors: [][3]float64{{0, 1440, 1.2}}},
		"motorbike":     {SpeedKMH: 20, Seats: 1, HourlyFactors: [][3]float64{{0, 1440, 1.1}}},
		"own_motorbike": {SpeedKMH: 20, Seats: 2, Roads: "motorbike"},
	}
	defaults.ModeActivityCodes = map[string]string{"walk": "17190", "car": "16015", "motorbike": "16030"}
	roads := service.RoadTable{Legs: map[service.RoadKey]service.RoadLeg{}}
	for _, mode := range []string{"walk", "car", "motorbike"} {
		roads.Legs[service.RoadKey{From: "base_1", To: "poi_art", Mode: mode}] = service.RoadLeg{Minutes: 5, KM: 1}
	}
	request.Days, request.BudgetVND = 2, 1000000
	raw, err := service.BuildInstance(service.InstanceInput{
		InstanceID: "trip-test", StartDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), Members: []service.PlanMember{{UserID: "u1"}}, Request: request, Places: seedTestPlaces(),
		ActivityMETs: map[string]float64{"17190": testWalkMET, "16015": 1.3, "16030": 2.8}, Roads: roads, Fares: fares,
		StartBase: "base_1", EndBaseFixed: "base_1", Defaults: defaults,
	})
	require.NoError(t, err)
	var instance map[string]any
	require.NoError(t, json.Unmarshal(raw, &instance))
	travel := instance["travel"].(map[string]any)
	return instance["config"].(map[string]any), travel["modes"].(map[string]any), travel["matrix"].(map[string]any)
}

func testFares() map[string]service.Fare {
	return map[string]service.Fare{
		"walk": {Vehicles: 1}, "own_motorbike": {PerKMVND: 360, Vehicles: 1},
		"car": {BaseVND: 28000, BaseKM: 2, PerKMVND: 10000, PerMinuteVND: 400, FeeVND: [2]float64{3000, 9000},
			Hourly: [][4]float64{{0, 1440, 1, 1.5}}, Vehicles: 1},
		"motorbike": {BaseVND: 13000, Vehicles: 1},
	}
}

func TestBuildInstanceLetsTheSolverMixTheConfiguredWays(t *testing.T) {
	config, modes, matrix := modesInstance(t, model.PlanRequest{}, testFares())
	assert.Equal(t, []any{"walk", "car"}, config["leg_modes"])
	assert.Len(t, modes, 2, "a way nobody allowed is not sent")
	assert.Len(t, matrix, 2)
	assert.InDelta(t, 30, modes["walk"].(map[string]any)["max_minutes"], 1e-9)
	car := modes["car"].(map[string]any)
	for field, value := range map[string]float64{"base_fare": 28, "base_km": 2, "cost_per_km": 10, "cost_per_min": 0.4, "ride_fee": 9, "seats": 4} {
		assert.InDelta(t, value, car[field], 1e-9, "%s, in the solver's money and at the high end", field)
	}
	assert.Equal(t, []any{[]any{0.0, 1440.0, 1.5}}, car["fare_buckets"])
}

func TestBuildInstanceSaysFromWhenTheFeeIsAShare(t *testing.T) {
	car := func(from string) map[string]any {
		fares := testFares()
		ride := fares["car"]
		ride.FeeShare, ride.FeeShareFrom = 0.07, from
		fares["car"] = ride
		_, modes, _ := modesInstance(t, model.PlanRequest{Days: 2}, fares)
		return modes["car"].(map[string]any)
	}
	assert.NotContains(t, car("2999-01-01"), "fee_share", "after the trip")
	assert.InDelta(t, 0.07, car("2000-01-01")["fee_share"], 1e-9)
	assert.NotContains(t, car("2000-01-01"), "fee_share_from", "from the first minute")
}

func TestBuildInstanceKeepsOneWayAsItWas(t *testing.T) {
	config, modes, _ := modesInstance(t, model.PlanRequest{TravelModes: []string{"walk"}}, testFares())
	assert.NotContains(t, config, "leg_modes")
	assert.Len(t, modes, 1)
	assert.NotContains(t, modes["walk"], "max_minutes", "nobody can ride instead")
}

func TestBuildInstanceLeavesOutAWayWithoutAFare(t *testing.T) {
	config, modes, _ := modesInstance(t, model.PlanRequest{TravelModes: []string{"car"}}, map[string]service.Fare{"walk": {Vehicles: 1}})
	assert.Equal(t, "walk", config["travel_mode"])
	assert.Len(t, modes, 1)
}

func TestBuildInstanceGivesTheOwnVehicleItsDaysAndRoads(t *testing.T) {
	config, modes, matrix := modesInstance(t, model.PlanRequest{TravelModes: []string{"walk"}, OwnVehicle: "own_motorbike", OwnVehicleDays: []int{2}}, testFares())
	assert.Equal(t, map[string]any{"2": "own_motorbike"}, config["day_vehicles"])
	own := modes["own_motorbike"].(map[string]any)
	assert.Equal(t, "motorbike", own["roads"])
	assert.Equal(t, []any{[]any{0.0, 1440.0, 1.1}}, own["buckets"])
	assert.InDelta(t, 0.36, own["cost_per_km"], 1e-9)
	assert.Contains(t, matrix, "motorbike")
	assert.NotContains(t, matrix, "own_motorbike", "its roads are not sent twice")
}
