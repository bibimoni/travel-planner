package e2e

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type placeSearchBody struct {
	Status      string       `json:"status"`
	Errors      []agentError `json:"errors"`
	Destination string       `json:"destination"`
	SearchedBy  string       `json:"searched_by"`
	Places      []struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Kind      string `json:"kind"`
		Area      string `json:"area"`
		Hours     string `json:"hours"`
		CostVND   *int64 `json:"cost_vnd"`
		FeeNote   string `json:"fee_note"`
		Energy    int    `json:"energy_kcal"`
		NameMatch bool   `json:"name_match"`
	} `json:"places"`
	Kinds map[string]int `json:"kind_counts"`
}

func (b placeSearchBody) names() []string {
	names := []string{}
	for _, place := range b.Places {
		names = append(names, place.Name)
	}
	return names
}

func searchPlaces(t *testing.T, app *testApp, token string, query map[string]string, want int) placeSearchBody {
	t.Helper()
	values := url.Values{}
	for name, value := range query {
		values.Set(name, value)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/agent/places?"+values.Encode(), nil)
	request.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	require.Equal(t, want, recorder.Code, recorder.Body.String())
	var envelope struct {
		Data placeSearchBody `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope), recorder.Body.String())
	return envelope.Data
}

// withEmbeddings points the API at an embedding service that is off, or that gives every text the same vector.
func withEmbeddings(t *testing.T, vector []float64) func(*config.Config) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if vector == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"embedding": vector}}})
	}))
	t.Cleanup(server.Close)
	return func(cfg *config.Config) { cfg.Embedding.BaseURL = server.URL }
}

func unitVector(axis int) []float64 {
	vector := make([]float64, 1024)
	vector[axis] = 1
	return vector
}

// duringRun gives the test the token of one processing run of this member.
func duringRun(t *testing.T, app *testApp, poller *fakePoller, member planUser, use func(token string)) {
	t.Helper()
	sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Ngày 2 đi biển, ăn hải sản"), func() {
		call := poller.next(t)
		use(call.Token)
		require.Equal(t, http.StatusOK, answerWith(t, poller, call, "xong"))
	})
}

func TestUC_07_0001_Extra_AssistantSearchesByNameWithoutEmbeddings(t *testing.T) {
	app, poller, _ := newPlanApp(t, withEmbeddings(t, nil))
	member := seedRequestUser(t, app, "search-name", "Mai")
	var kinds map[string]int
	duringRun(t, app, poller, member, func(token string) {
		found := searchPlaces(t, app, token, map[string]string{"q": "ngoc son"}, http.StatusOK)
		require.Equal(t, []string{"Đền Ngọc Sơn"}, found.names(), "names match without tone marks; the default điểm đến is searched")
		assert.Equal(t, "name", found.SearchedBy)
		assert.Equal(t, "Hà Nội", found.Places[0].Area)
		assert.Equal(t, placeIDNamed(t, app, "Đền Ngọc Sơn"), found.Places[0].ID)
		assert.True(t, found.Places[0].NameMatch)
		assert.Positive(t, found.Places[0].Energy)
		assert.NotEmpty(t, found.Places[0].Hours)

		assert.Empty(t, searchPlaces(t, app, token, map[string]string{"q": "bãi biển hải sản"}, http.StatusOK).Places, "nothing is invented")
		restaurants := searchPlaces(t, app, token, map[string]string{"category": "restaurant"}, http.StatusOK)
		kinds = restaurants.Kinds
		require.Len(t, restaurants.Places, kinds["restaurant"])
		assert.Negative(t, restaurants.Places[0].Energy, "a meal gives energy back")
		if restaurants.Places[0].CostVND == nil {
			assert.Equal(t, "chưa rõ", restaurants.Places[0].FeeNote)
		}
		danang := searchPlaces(t, app, token, map[string]string{"category": "museum", "destination": "da nang"}, http.StatusOK)
		assert.Equal(t, "Đà Nẵng", danang.Destination)
		assert.NotContains(t, danang.names(), "Bảo tàng Hà Nội")
		assert.LessOrEqual(t, len(danang.Places), app.config.Places.Search.ResultLimit)

		unknown := searchPlaces(t, app, token, map[string]string{"q": "x", "destination": "Paris"}, http.StatusOK)
		require.Len(t, unknown.Errors, 1)
		assert.Equal(t, "UNKNOWN_DESTINATION", unknown.Errors[0].Rule)
		assert.Contains(t, unknown.Errors[0].Suggestions, "Đà Nẵng")
		searchPlaces(t, app, token, nil, http.StatusUnprocessableEntity)
		searchPlaces(t, app, member.token, map[string]string{"q": "chùa"}, http.StatusUnauthorized)
	})

	// A place no plan can use is in no search: closed, held back, without a visit length, without a road.
	hidden := map[string]string{
		"Đền Ngọc Sơn":    "UPDATE places SET operating_status = 'closed' WHERE place_id = ?",
		"Bảo tàng Hà Nội": "UPDATE places SET held_back = true WHERE place_id = ?",
	}
	for name, change := range hidden {
		require.NoError(t, app.DB.Exec(change, placeIDNamed(t, app, name)).Error)
	}
	opera := placeIDNamed(t, app, "Nhà hát Lớn")
	require.NoError(t, app.DB.Exec("DELETE FROM place_activities WHERE place_id = ?", opera).Error)
	require.NoError(t, app.DB.Exec("UPDATE places SET visit_duration_min = NULL WHERE place_id = ?", opera).Error)
	duringRun(t, app, poller, member, func(token string) {
		for _, name := range []string{"Đền Ngọc Sơn", "Bảo tàng Hà Nội", "Nhà hát Lớn"} {
			assert.NotContains(t, searchPlaces(t, app, token, map[string]string{"q": name}, http.StatusOK).names(), name)
		}
	})
	// Without road data the assistant is told why, not handed an empty list.
	noRoads(t, app)
	duringRun(t, app, poller, member, func(token string) {
		searchPlaces(t, app, token, map[string]string{"q": "chùa"}, http.StatusConflict)
	})
	hotel, reachable := hotelOf(t, app, "Hà Nội"), placeIDNamed(t, app, "Đoan Môn")
	setRoad(t, app, hotel, reachable, 10, 1)
	setRoad(t, app, reachable, hotel, 10, 1)
	duringRun(t, app, poller, member, func(token string) {
		assert.Equal(t, []string{"Đoan Môn"}, searchPlaces(t, app, token, map[string]string{"category": "culture"}, http.StatusOK).names(),
			"once roads are known, only what the hotel is connected to")
	})
}

func TestUC_07_0001_Extra_AssistantSearchesByMeaning(t *testing.T) {
	app, poller, _ := newPlanApp(t, withEmbeddings(t, unitVector(0)))
	member := seedRequestUser(t, app, "search-meaning", "Mai")
	near, far := "Hồ Gươm", "Bảo tàng Hà Nội"
	require.NoError(t, app.DB.Exec("UPDATE places SET name = ? WHERE place_id = ?", near, placeIDNamed(t, app, "Đền Ngọc Sơn")).Error)
	for name, axis := range map[string]int{near: 0, far: 1} {
		vector, err := json.Marshal(unitVector(axis))
		require.NoError(t, err)
		require.NoError(t, app.DB.Exec("UPDATE places SET embedding = ?::vector, embedding_model = ? WHERE name = ?",
			string(vector), app.config.Embedding.Model, name).Error)
	}
	duringRun(t, app, poller, member, func(token string) {
		found := searchPlaces(t, app, token, map[string]string{"q": "ngắm mặt nước"}, http.StatusOK)
		assert.Equal(t, []string{near, far}, found.names(), "the nearest in meaning comes first")
		assert.Equal(t, "meaning", found.SearchedBy)
		assert.False(t, found.Places[0].NameMatch)
		assert.Equal(t, far, searchPlaces(t, app, token, map[string]string{"q": "bảo tàng hà nội"}, http.StatusOK).names()[0],
			"a name that holds every word goes before a near meaning")
	})
}

// answerDays solves every job with the given places per day, one ride to each place and one back.
func (w *fakeWorker) answerDays(hotel string, days ...[]string) {
	w.respond(func(job service.SolverJob) any {
		ride := service.SolvedLeg{Mode: "car", Minutes: 10, KM: 5}
		solved := []service.SolvedDay{}
		for index, ids := range days {
			day := service.SolvedDay{Day: uint32(index + 1), StartBase: hotel, EndBase: hotel, ReturnTravel: ride}
			clock := float64(index*1440 + 480)
			for _, id := range ids {
				day.Visits = append(day.Visits, service.SolvedVisit{PlaceID: id, Arrive: clock + 10, Start: clock + 10, Depart: clock + 70, Travel: ride})
				clock += 70
			}
			solved = append(solved, day)
		}
		return service.SolveOutput{Schema: "harmotrek-solve-output/1", PlanID: job.PlanID, Status: service.SolverFeasible,
			Requested: 1, Found: 1, DiversitySatisfied: true,
			Plans: []service.SolvedPlan{{Days: solved, Objective: service.SolvedObjective{Money: 700, MoneyUnitVND: 1000}}}}
	})
}

// planDays reads the stored days of a phương án as the API shows them, by day number.
func planDays(t *testing.T, app *testApp, member planUser, planID string) map[int]string {
	t.Helper()
	plan := read[struct {
		Days []json.RawMessage `json:"days"`
	}](t, expect(t, call(t, app, member.asFriend(), http.MethodGet, "/trips/"+member.tripID+"/plans/"+planID, nil), http.StatusOK, ""))
	days := map[int]string{}
	for _, raw := range plan.Days {
		var day struct {
			Day int `json:"day"`
		}
		require.NoError(t, json.Unmarshal(raw, &day))
		days[day.Day] = string(raw)
	}
	return days
}

func toolBody(t *testing.T, fields map[string]any) string {
	t.Helper()
	encoded, err := json.Marshal(fields)
	require.NoError(t, err)
	return string(encoded)
}

func TestUC_07_0001_Alternative_OnePartIsPlannedFromAShortlist(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-part", "Mai")
	addTripMember(t, app, member, "plan-part-second", "Linh")
	require.NoError(t, app.DB.Exec("UPDATE places SET cost = 40000 WHERE is_base = false").Error)
	hotel := hotelOf(t, app, "Hà Nội")
	names := []string{"Đền Ngọc Sơn", "Nhà hát Lớn", "Bảo tàng Hà Nội", "Đoan Môn", "Nhà tù Hỏa Lò", "Bảo tàng Lịch sử Quân sự Việt Nam"}
	ids := make([]string, len(names))
	for index, name := range names {
		ids[index] = placeIDNamed(t, app, name)
		require.NotEmpty(t, ids[index], name)
		setPlaceHours(t, app, ids[index], [2]int{480, 1200})
	}
	// Day 1 already visits a place somebody requires: it is served there and must not come again.
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements (user_id, trip_id, status) VALUES (?, ?, 'confirmed')`, member.id, member.tripID).Error)
	for index, level := range map[int]string{0: "required", 5: "required"} {
		require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_places (user_id, trip_id, place_id, level) VALUES (?, ?, ?, ?)`,
			member.id, member.tripID, ids[index], level).Error)
	}
	worker.answerDays(hotel, []string{ids[0]}, []string{ids[1]}, []string{ids[2]})
	start := tripDate(10)
	base := suggestedTravel(t, app, member, map[string]any{"days": 3, "budget_vnd": 3000000, "start_date": start})
	before := planDays(t, app, member, base.ID)
	require.Len(t, before, 3)

	fields := map[string]any{"check": true, "plan_id": "!" + base.ID, "from_day": 2, "budget_vnd": 3000000, "place_ids": []string{ids[3], ids[1]},
		"inferred": map[string]any{"members": []any{}, "unapplied": []any{}}}
	var input map[string]any
	reviewed := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Ngày 2 đi biển, ăn hải sản"), func() {
		run := poller.next(t)
		checked := suggestByTool(t, app, run.Token, toolBody(t, fields))
		outcome := checked.outcome(t)
		require.Equal(t, "needs_review", outcome.Status, checked.toolReply)
		require.NotNil(t, outcome.Form)
		shortlist := reviewQuestion(outcome.Form, "place_ids")
		require.NotNil(t, shortlist, "the sender sees the shortlist")
		assert.ElementsMatch(t, []any{ids[3], ids[1]}, shortlist.Value)
		assert.Equal(t, "Trợ lý gợi ý", shortlist.SourceLabel)
		offered := []string{}
		for _, option := range shortlist.Options {
			offered = append(offered, option.Value)
		}
		assert.Contains(t, offered, ids[4], "the sender may add any other place")
		assert.NotContains(t, offered, ids[0], "a place of a kept day is not offered again")
		assert.Contains(t, reviewQuestion(outcome.Form, "plan_part").Value, "ngày 2")
		assert.True(t, reviewQuestion(outcome.Form, "days").ReadOnly)
		assert.EqualValues(t, 3, reviewQuestion(outcome.Form, "days").Value)

		// The model cannot skip the form.
		fields["check"] = false
		assert.Equal(t, "needs_review", suggestByTool(t, app, run.Token, toolBody(t, fields)).outcome(t).Status)

		var envelope struct {
			Data struct {
				Input map[string]any `json:"input"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal([]byte(checked.toolReply), &envelope))
		input = envelope.Data.Input
		require.Equal(t, http.StatusOK, suggestPausedWith(t, poller, run, "part", toolBody(t, fields), checked.toolReply))
	})
	require.Equal(t, "completed", waitForRequest(t, app, member, requestIDFromRunStarted(t, reviewed)))
	require.Equal(t, 1, worker.tookJobs(), "nothing is solved before the sender answered")

	// The sender drops one place and adds another; the model forgets both changes and which days it was about.
	worker.answerDays(hotel, []string{ids[4], ids[3], ids[5]})
	answers := map[string]any{"plan_count": 1, "budget_vnd": 3000000, "place_ids": []string{ids[3], ids[4]}}
	var solved agentOutcome
	sendRequest(t, app, member.token, member.tripID, answerInput("part-form", answers), func() {
		run := poller.next(t)
		input["check"] = false
		for _, field := range []string{"plan_id", "from_day", "to_day"} {
			require.NotEmpty(t, input[field])
			delete(input, field)
		}
		reply := suggestByTool(t, app, run.Token, toolBody(t, input))
		solved = reply.outcome(t)
		require.Equal(t, "ok", solved.Status, reply.toolReply)
		require.Equal(t, http.StatusOK, answerWith(t, poller, run, reply.toolReply))
	})

	job := worker.lastJob(t)
	assert.ElementsMatch(t, []string{ids[3], ids[4], ids[5]}, placePool(t, job), "the sender's list and the required place of no kept day")
	instance := enqueuedInstance(t, worker)
	settings := instance["config"].(map[string]any)
	assert.EqualValues(t, 1, settings["days"])
	assert.Equal(t, tripDate(11), instance["provenance"].(map[string]any)["start_date"])
	kept := int64(0)
	for _, day := range []int{0, 2} {
		kept += base.Days[day].Items[0].Cost*2 + base.Days[day].Items[0].Travel.High + base.Days[day].Return.High + app.config.Plans.Defaults.LodgingVND
	}
	assert.InDelta(t, float64(3000000-kept)/1000, settings["money_budget"], 1e-6, "the kept days are paid from the same budget")
	assert.True(t, conditionInstancePlace(t, instance, ids[5])["mandatory"].(bool))

	after := planDays(t, app, member, solved.PlanID)
	require.Len(t, after, 3)
	assert.Equal(t, before[1], after[1], "the other days are exactly as they were")
	assert.Equal(t, before[3], after[3])
	assert.Contains(t, after[2], ids[4])
	assert.Contains(t, after[2], tripDate(11), "day 2 keeps its date")
	assert.Equal(t, before, planDays(t, app, member, base.ID), "the first phương án stays")
	plan := reloadPlan(t, app, member, solved.PlanID)
	assert.Equal(t, []string{start, tripDate(12)}, []string{plan.Data.StartDate, plan.Data.EndDate})
	assert.Contains(t, strings.Join(plan.Data.Notes, " "), "Chỉ lập lại ngày 2")
	whole := planByID(t, app, member, solved.PlanID)
	replanned := whole.Days[1].Return.High + app.config.Plans.Defaults.LodgingVND
	for _, stop := range whole.Days[1].Items {
		replanned += stop.Cost*2 + stop.Travel.High
	}
	assert.Equal(t, kept+replanned, whole.Total, "the total is the kept days as the budget counted them, and the new day")
	seen := []string{}
	for _, day := range plan.Data.Days {
		for _, stop := range day.Items {
			assert.False(t, slices.Contains(seen, stop.PlaceID), "no place twice")
			seen = append(seen, stop.PlaceID)
		}
	}
	assert.Contains(t, seen, ids[0], "the required place is still served")

	// The new phương án can be changed like any other one.
	changed := read[travelPlan](t, expect(t, call(t, app, member.asFriend(), http.MethodPost,
		fmt.Sprintf("/trips/%s/plans/%s/travel", member.tripID, solved.PlanID), map[string]any{"day": 3, "seq": 1, "travel_mode": "walk"}), http.StatusCreated, ""))
	assert.Equal(t, "walk", changed.Days[2].Items[0].Travel.Mode)
}

func TestUC_07_0001_Exception_ShortlistAndPartAreChecked(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-part-refused", "Mai")
	hotel := hotelOf(t, app, "Hà Nội")
	first, second, third := placeIDNamed(t, app, "Đền Ngọc Sơn"), placeIDNamed(t, app, "Nhà hát Lớn"), placeIDNamed(t, app, "Đoan Môn")
	worker.answerDays(hotel, []string{first}, []string{second})
	base := suggestedTravel(t, app, member, map[string]any{"days": 2, "budget_vnd": 2000000, "start_date": tripDate(10)})
	setPlaceHours(t, app, third, [2]int{480, 1200})
	closed := placeIDNamed(t, app, "Bảo tàng Hà Nội")
	require.NoError(t, app.DB.Exec("UPDATE places SET operating_status = 'closed' WHERE place_id = ?", closed).Error)
	const made = "7b1f0c8e-0000-4000-8000-000000000000"
	jobs := worker.tookJobs()

	whole := map[string]any{"days": 2, "budget_vnd": 2000000, "start_date": tripDate(10)}
	part := map[string]any{"plan_id": base.ID, "from_day": 2, "budget_vnd": 2000000}
	duringRun(t, app, poller, member, func(token string) {
		for name, tc := range map[string]struct {
			base, extra map[string]any
			field, rule string
		}{
			"a made-up id":            {whole, map[string]any{"place_ids": []string{third, made}}, "place_ids", "UNKNOWN_PLACE"},
			"a name instead of an id": {whole, map[string]any{"place_ids": []string{"Bãi biển Mỹ Khê"}}, "place_ids", "UNKNOWN_PLACE"},
			"a hotel":                 {whole, map[string]any{"place_ids": []string{hotel}}, "place_ids", "UNKNOWN_PLACE"},
			"a closed place":          {whole, map[string]any{"place_ids": []string{closed}}, "place_ids", "UNUSABLE_PLACE"},
			"another city":            {whole, map[string]any{"place_ids": []string{placeIDNamed(t, app, "Cầu Rồng")}}, "place_ids", "OUTSIDE_DESTINATION"},
			"a place of a kept day":   {part, map[string]any{"place_ids": []string{first}}, "place_ids", "ALREADY_PLANNED"},
			"a day too many":          {part, map[string]any{"to_day": 3}, "from_day", "OUT_OF_RANGE"},
			"day zero":                {part, map[string]any{"from_day": 0}, "from_day", "OUT_OF_RANGE"},
			"no such plan":            {part, map[string]any{"plan_id": made}, "plan_id", "UNKNOWN_PLAN"},
			"no plan named":           {part, map[string]any{"plan_id": ""}, "plan_id", "REQUIRED"},
			"no such city":            {whole, map[string]any{"destination": "Paris"}, "destination", "UNKNOWN_DESTINATION"},
			"a plan of another city":  {part, map[string]any{"destination": "Đà Nẵng"}, "destination", "OTHER_DESTINATION"},
		} {
			fields := map[string]any{}
			for _, values := range []map[string]any{tc.base, tc.extra} {
				for key, value := range values {
					fields[key] = value
				}
			}
			for _, check := range []bool{true, false} {
				fields["check"] = check
				outcome := suggestByTool(t, app, token, toolBody(t, fields)).outcome(t)
				require.Equal(t, "invalid", outcome.Status, name)
				require.Len(t, outcome.Errors, 1, name)
				assert.Equal(t, [2]string{tc.field, tc.rule}, [2]string{outcome.Errors[0].Field, outcome.Errors[0].Rule}, name)
				assert.NotContains(t, outcome.Errors[0].Message, "%!", name)
			}
		}
	})
	assert.Equal(t, jobs, worker.tookJobs(), "nothing reaches the solver")

	// What the solver advises for the part is said for the whole trip, whose budget the member gave.
	worker.respond(func(job service.SolverJob) any {
		constraint, needed, days := "budget", int64(900000), int64(2)
		return service.SolveOutput{Schema: "harmotrek-solve-output/1", PlanID: job.PlanID, Status: service.SolverNoFeasiblePlan, Constraint: &constraint,
			Relax: []model.PlanRelaxation{{Field: "budget_vnd", To: &needed}, {Field: "days", To: &days}}}
	})
	part["must_visit"] = []string{"Đoan Môn"}
	refused := callConfirmedSuggestDuringRun(t, app, poller, member, toolBody(t, part)).outcome(t)
	require.Equal(t, "infeasible", refused.Status)
	kept := base.Days[0].Items[0].Cost + base.Days[0].Items[0].Travel.High + base.Days[0].Return.High + app.config.Plans.Defaults.LodgingVND
	assert.Equal(t, []agentRelax{{Field: "budget_vnd", To: 900000 + kept}}, refused.Relax)

	part["budget_vnd"] = 100000
	broke := callConfirmedSuggestDuringRun(t, app, poller, member, toolBody(t, part)).outcome(t)
	assert.Equal(t, "BUDGET_TOO_LOW", broke.Reason)
	assert.Contains(t, broke.Detail, "Các ngày giữ nguyên")
}

func TestUC_07_0001_Extra_NamedDestinationLeavesOutPlacesDeclaredElsewhere(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-elsewhere", "Mai")
	worker.answerFeasible()
	bridge, temple := placeIDNamed(t, app, "Cầu Rồng"), placeIDNamed(t, app, "Đền Ngọc Sơn")
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements (user_id, trip_id, status) VALUES (?, ?, 'confirmed')`, member.id, member.tripID).Error)
	for _, id := range []string{bridge, temple} {
		require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_places (user_id, trip_id, place_id, level) VALUES (?, ?, ?, 'required')`,
			member.id, member.tripID, id).Error)
	}
	fields := map[string]any{"days": 1, "budget_vnd": 2000000, "start_date": tripDate(10), "destination": "Đà Nẵng",
		"inferred": map[string]any{"members": []any{}, "unapplied": []any{}}}

	checking := map[string]any{"check": true}
	maps.Copy(checking, fields)
	checked := callSuggestDuringRun(t, app, poller, member, toolBody(t, checking)).outcome(t)
	require.NotNil(t, checked.Form)
	assert.Contains(t, fmt.Sprint(checked.Form.Warnings), "“Đền Ngọc Sơn” trong khai báo nằm ở nơi khác")
	assert.NotContains(t, fmt.Sprint(checked.Form.Warnings), "Cầu Rồng")

	solved := callConfirmedSuggestDuringRun(t, app, poller, member, toolBody(t, fields))
	require.Equal(t, "ok", solved.outcome(t).Status, solved.toolReply)
	pool := placePool(t, worker.lastJob(t))
	assert.Contains(t, pool, bridge)
	assert.NotContains(t, pool, temple)
	assert.Contains(t, strings.Join(solved.outcome(t).Notes, " "), "1 địa điểm trong khai báo không nằm ở Đà Nẵng")
}

func TestUC_07_0001_Extra_AssistantPlansTheNamedDestination(t *testing.T) {
	app, poller, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "plan-destination", "Mai")
	worker.answerFeasible()
	bridge := placeIDNamed(t, app, "Cầu Rồng")
	solved := callConfirmedSuggestDuringRun(t, app, poller, member, toolBody(t, map[string]any{
		"days": 1, "budget_vnd": 2000000, "start_date": tripDate(10), "destination": "Đà Nẵng", "place_ids": []string{bridge}}))
	require.Equal(t, "ok", solved.outcome(t).Status, solved.toolReply)
	assert.Equal(t, hotelOf(t, app, "Đà Nẵng"), enqueuedInstance(t, worker)["start_base"])
	assert.Equal(t, []string{bridge}, placePool(t, worker.lastJob(t)))
	assert.Contains(t, strings.Join(solved.outcome(t).Notes, " "), "Danh sách địa điểm đã chọn chỉ có 1")
}
