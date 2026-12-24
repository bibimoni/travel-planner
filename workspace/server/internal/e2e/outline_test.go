package e2e

import (
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type outlineStay struct {
	Destination string `json:"destination"`
	Hotel       string `json:"hotel"`
	Days        int    `json:"days"`
	FromDay     int    `json:"from_day"`
	ToDay       int    `json:"to_day"`
	RestDays    []int  `json:"rest_days"`
	Failed      string `json:"failed"`
}

type outlineTransfer struct {
	Day            int    `json:"day"`
	From           string `json:"from"`
	To             string `json:"to"`
	Mode           string `json:"mode"`
	Code           string `json:"code"`
	DepartAt       string `json:"depart_at"`
	ArriveAt       string `json:"arrive_at"`
	PriceVND       *int64 `json:"price_vnd"`
	TypicalMinutes int    `json:"typical_minutes"`
	Source         string `json:"source"`
	Note           string `json:"note"`
}

type outlineView struct {
	Version   int               `json:"version"`
	Status    string            `json:"status"`
	StartDate string            `json:"start_date"`
	EndDate   string            `json:"end_date"`
	Stays     []outlineStay     `json:"stays"`
	Transfers []outlineTransfer `json:"transfers"`
	Problems  []struct {
		Field string `json:"field"`
		Text  string `json:"text"`
	} `json:"problems"`
}

// twoCities is a khung of three days in Hà Nội, a flight on the third evening and two days in Đà Nẵng, the last a ngày nghỉ.
func twoCities(t *testing.T, app *testApp, startIn int) map[string]any {
	t.Helper()
	return map[string]any{
		"version": 0, "start_date": tripDate(startIn), "budget_vnd": 20_000_000,
		"stays": []map[string]any{
			{"destination_id": destinationID(t, app, "Hà Nội"), "days": 3},
			{"destination_id": destinationID(t, app, "Đà Nẵng"), "days": 2, "rest_days": []int{2}},
		},
		"transfers": []map[string]any{{"mode": "flight", "code": "VN 181", "price_vnd": 3_000_000,
			"depart_at": tripDate(startIn+2) + "T18:00:00+07:00", "arrive_at": tripDate(startIn+2) + "T19:30:00+07:00"}},
	}
}

func saveOutline(t *testing.T, app *testApp, who planUser, body map[string]any) groupReply {
	t.Helper()
	return call(t, app, who.asFriend(), http.MethodPut, "/trips/"+who.tripID+"/outline", body)
}

func confirmOutline(t *testing.T, app *testApp, who planUser, version int) groupReply {
	t.Helper()
	return call(t, app, who.asFriend(), http.MethodPost, "/trips/"+who.tripID+"/outline/confirm", map[string]any{"version": version})
}

func problemFields(view outlineView) []string {
	fields := []string{}
	for _, problem := range view.Problems {
		fields = append(fields, problem.Field)
	}
	return fields
}

func TestUC_07_0001_Extra_OutlineIsWrittenReadAndConfirmed(t *testing.T) {
	app, _, _ := newPlanApp(t)
	leader := seedRequestUser(t, app, "outline-leader", "An")
	member := addTripMember(t, app, leader, "outline-member", "Bình")
	path := "/trips/" + leader.tripID + "/outline"
	expect(t, call(t, app, leader.asFriend(), http.MethodGet, path, nil), http.StatusNotFound, "OUTLINE_NOT_FOUND")

	body := twoCities(t, app, 10)
	body["transfers"] = []map[string]any{{"mode": "flight"}}
	draft := read[outlineView](t, expect(t, saveOutline(t, app, member, body), http.StatusOK, ""))
	assert.Equal(t, []any{1, "draft", tripDate(10), tripDate(14)}, []any{draft.Version, draft.Status, draft.StartDate, draft.EndDate})
	assert.Empty(t, draft.Problems)
	require.Len(t, draft.Stays, 2)
	assert.Equal(t, []any{"Đà Nẵng", 4, 5, []int{2}}, []any{draft.Stays[1].Destination, draft.Stays[1].FromDay, draft.Stays[1].ToDay, draft.Stays[1].RestDays})
	assert.NotEmpty(t, draft.Stays[1].Hotel)
	// Nothing is booked: a typical time with its source, no hour and no price.
	require.Len(t, draft.Transfers, 1)
	flight := draft.Transfers[0]
	assert.Equal(t, []any{"Hà Nội", "Đà Nẵng", 90, "", ""}, []any{flight.From, flight.To, flight.TypicalMinutes, flight.DepartAt, flight.ArriveAt})
	assert.Nil(t, flight.PriceVND)
	assert.NotEmpty(t, flight.Source)

	confirmed := read[outlineView](t, expect(t, confirmOutline(t, app, leader, 1), http.StatusOK, ""))
	assert.Equal(t, []any{2, "confirmed"}, []any{confirmed.Version, confirmed.Status})
	assert.Equal(t, confirmed, read[outlineView](t, expect(t, call(t, app, member.asFriend(), http.MethodGet, path, nil), http.StatusOK, "")))
	// Confirming it again changes nothing.
	assert.Equal(t, 2, read[outlineView](t, expect(t, confirmOutline(t, app, member, 2), http.StatusOK, "")).Version)

	body = twoCities(t, app, 10)
	body["version"] = 2
	again := read[outlineView](t, expect(t, saveOutline(t, app, leader, body), http.StatusOK, ""))
	assert.Equal(t, []any{3, "draft"}, []any{again.Version, again.Status}, "a changed khung has to be confirmed again")
	assert.Equal(t, tripDate(12)+"T18:00:00+07:00", again.Transfers[0].DepartAt)
	assert.Zero(t, again.Transfers[0].TypicalMinutes)
	assertOnlyForMembers(t, app, leader, member, "/outline")
	expect(t, saveOutline(t, app, member, body), http.StatusNotFound, "TRIP_NOT_FOUND")
	expect(t, confirmOutline(t, app, member, 3), http.StatusNotFound, "TRIP_NOT_FOUND")
}

func TestUC_07_0001_Exception_TwoMembersNeverOverwriteEachOthersOutline(t *testing.T) {
	app, _, _ := newPlanApp(t)
	leader := seedRequestUser(t, app, "outline-race", "An")
	member := addTripMember(t, app, leader, "outline-race-member", "Bình")
	expect(t, saveOutline(t, app, leader, twoCities(t, app, 10)), http.StatusOK, "")

	body := twoCities(t, app, 10)
	body["version"] = 1
	statuses := make([]int, 4)
	var writers sync.WaitGroup
	for index := range statuses {
		who := []planUser{leader, member}[index%2]
		writers.Go(func() {
			statuses[index] = authorizedJSON(t, app, who.token, http.MethodPut, "/api/v1/trips/"+who.tripID+"/outline", body).Code
		})
	}
	writers.Wait()
	assert.ElementsMatch(t, []int{http.StatusOK, http.StatusConflict, http.StatusConflict, http.StatusConflict}, statuses)
	expect(t, saveOutline(t, app, member, body), http.StatusConflict, "OUTLINE_CHANGED")
	expect(t, confirmOutline(t, app, member, 1), http.StatusConflict, "OUTLINE_CHANGED")
	body["version"] = 0
	expect(t, saveOutline(t, app, member, body), http.StatusConflict, "OUTLINE_CHANGED")
}

func TestUC_07_0001_Exception_OutlineSaysWhatDoesNotFit(t *testing.T) {
	app, _, _ := newPlanApp(t)
	leader := seedRequestUser(t, app, "outline-problems", "An")
	version := 0
	at := func(day int, clock string) string { return tripDate(10+day-1) + "T" + clock + ":00+07:00" }
	for name, wrong := range map[string]struct {
		field  string
		change func(body map[string]any, stays, transfers []map[string]any)
	}{
		"eight days in one city":      {"stays.0.days", func(_ map[string]any, stays, _ []map[string]any) { stays[0]["days"] = 8 }},
		"a rest day outside the stay": {"stays.1.rest_days", func(_ map[string]any, stays, _ []map[string]any) { stays[1]["rest_days"] = []int{3} }},
		"a hotel in another city": {"stays.1.hotel_place_id", func(_ map[string]any, stays, _ []map[string]any) {
			stays[1]["hotel_place_id"] = hotelOf(t, app, "Hà Nội")
		}},
		"no start date":            {"start_date", func(body map[string]any, _, _ []map[string]any) { body["start_date"] = "" }},
		"no budget":                {"budget_vnd", func(body map[string]any, _, _ []map[string]any) { body["budget_vnd"] = 0 }},
		"tickets above the budget": {"budget_vnd", func(_ map[string]any, _, transfers []map[string]any) { transfers[0]["price_vnd"] = 20_000_000 }},
		"parts above the budget":   {"budget_vnd", func(_ map[string]any, stays, _ []map[string]any) { stays[0]["budget_vnd"] = 18_000_000 }},
		"half of the times":        {"transfers.0", func(_ map[string]any, _, transfers []map[string]any) { delete(transfers[0], "arrive_at") }},
		"a coach without times":    {"transfers.0", func(_ map[string]any, _, transfers []map[string]any) { transfers[0] = map[string]any{"mode": "coach"} }},
		"a flight on the second day": {"transfers.0", func(_ map[string]any, _, transfers []map[string]any) {
			transfers[0]["depart_at"], transfers[0]["arrive_at"] = at(2, "18:00"), at(2, "19:30")
		}},
		"landing before leaving": {"transfers.0", func(_ map[string]any, _, transfers []map[string]any) { transfers[0]["arrive_at"] = at(3, "17:00") }},
		"landing after the whole stay": {"stays.1.days", func(_ map[string]any, _, transfers []map[string]any) {
			transfers[0]["depart_at"], transfers[0]["arrive_at"] = at(4, "20:00"), at(5, "23:30")
		}},
	} {
		body := twoCities(t, app, 10)
		body["version"] = version
		wrong.change(body, body["stays"].([]map[string]any), body["transfers"].([]map[string]any))
		saved := read[outlineView](t, expect(t, saveOutline(t, app, leader, body), http.StatusOK, ""))
		version = saved.Version
		assert.Contains(t, problemFields(saved), wrong.field, name)
		refused := expect(t, confirmOutline(t, app, leader, version), http.StatusConflict, "OUTLINE_INVALID")
		assert.Empty(t, refused.Data)
	}

	long := twoCities(t, app, 10)
	stays := []map[string]any{}
	transfers := []map[string]any{}
	for index := range 4 {
		stays = append(stays, map[string]any{"destination_id": destinationID(t, app, []string{"Hà Nội", "Đà Nẵng"}[index%2]), "days": 6})
		transfers = append(transfers, map[string]any{"mode": "flight"})
	}
	long["version"], long["budget_vnd"], long["stays"], long["transfers"] = version, 90_000_000, stays, transfers[:3]
	assert.Equal(t, []string{"stays"}, problemFields(read[outlineView](t, expect(t, saveOutline(t, app, leader, long), http.StatusOK, ""))), "24 days are above the 21 of config")

	bad := twoCities(t, app, 10)
	bad["version"], bad["start_date"] = version+1, "mai"
	bad["transfers"] = []map[string]any{{"mode": "flight", "depart_at": "tối"}}
	refused := expect(t, saveOutline(t, app, leader, bad), http.StatusUnprocessableEntity, "INVALID_INPUT")
	assert.Equal(t, map[string]string{"start_date": "INVALID_FORMAT", "transfers.0.depart_at": "INVALID_FORMAT"}, refused.Errors)
	bad = twoCities(t, app, 10)
	bad["version"], bad["transfers"] = version+1, []map[string]any{{"mode": "teleport"}}
	assert.Equal(t, map[string]string{"transfers.0.mode": "NOT_ALLOWED"}, expect(t, saveOutline(t, app, leader, bad), http.StatusUnprocessableEntity, "INVALID_INPUT").Errors)
}

func TestUC_08_0005_Extra_TransfersAndRestDaysAreShownBesideTheStops(t *testing.T) {
	app, _, worker := newPlanApp(t)
	worker.answerFeasible(suggestedPlan{visitMin: 60})
	leader := seedRequestUser(t, app, "outline-shown", "An")
	plan := finalizedPlan(t, app, leader, 0)
	before := planByID(t, app, leader, plan.Data.ID)
	assert.Empty(t, before.Stays, "a trip in one city has no khung")
	assert.Len(t, before.Days, 1)

	price := int64(3_000_000)
	depart, err := time.Parse(time.RFC3339, tripDate(1)+"T09:00:00+07:00")
	require.NoError(t, err)
	arrive := depart.Add(80 * time.Minute)
	outline := model.Outline{Version: 4, StartDate: depart.AddDate(0, 0, -1), Stays: []model.Stay{
		{Destination: "Hà Nội", Days: 1}, {Destination: "Đà Nẵng", Days: 1, RestDays: []int{1}}},
		Transfers: []model.Transfer{{FromID: "a", From: "Hà Nội", ToID: "b", To: "Đà Nẵng", Mode: model.TransferFlight, Code: "VN 181",
			DepartAt: &depart, ArriveAt: &arrive, PriceVND: &price}}}
	store := func() {
		encoded, err := json.Marshal(outline)
		require.NoError(t, err)
		require.NoError(t, app.DB.Exec(`UPDATE itinerary_plans SET outline = CAST(? AS jsonb) WHERE itinerary_id = ?`, string(encoded), plan.Data.ID).Error)
	}
	store()

	shown := planByID(t, app, leader, plan.Data.ID)
	assert.Equal(t, before.Total+price, shown.Total, "the ticket is part of the cost")
	require.Len(t, shown.Days, 2, "a ngày nghỉ without a stop is still a day")
	assert.Equal(t, []bool{false, true}, []bool{shown.Days[0].Rest, shown.Days[1].Rest})
	live := openLive(t, app, leader)
	assert.Equal(t, shown.Transfers, live.Transfers)
	assert.Equal(t, shown.Stays, live.Stays)
	assert.True(t, live.Days[1].Rest)
	require.Len(t, live.Transfers, 1)
	assert.Equal(t, []any{2, "VN 181", tripDate(1) + "T09:00:00+07:00"}, []any{live.Transfers[0].Day, live.Transfers[0].Code, live.Transfers[0].DepartAt})

	event := func(summary string) map[string]string {
		for _, event := range download(t, app, leader).events {
			if event["SUMMARY"] == summary {
				return event
			}
		}
		require.Fail(t, "no event", summary)
		return nil
	}
	assert.Equal(t, depart.UTC().Format("20060102T150405Z"), event("Hà Nội → Đà Nẵng bằng máy bay VN 181")["DTSTART"])
	assert.Equal(t, depart.Format("20060102"), event("Ngày nghỉ ở Đà Nẵng")["DTSTART;VALUE=DATE"])

	// Nobody booked anything: no hour and no price are made up.
	outline.Transfers[0] = model.Transfer{FromID: "a", From: "Hà Nội", ToID: "b", To: "Đà Nẵng", Mode: model.TransferTrain, TypicalMinutes: 960, Source: "nguồn"}
	store()
	train := event("Hà Nội → Đà Nẵng bằng tàu hỏa")
	assert.Equal(t, depart.Format("20060102"), train["DTSTART;VALUE=DATE"])
	assert.Contains(t, train["DESCRIPTION"], "960 phút")
	assert.NotContains(t, train, "DTSTART")
	assert.Equal(t, before.Total, planByID(t, app, leader, plan.Data.ID).Total)
}
