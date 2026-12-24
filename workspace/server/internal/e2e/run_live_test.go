package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

func TestUC_08_0001_Basic_FollowTodaysStops(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "live-leader", "Hà")
	member := addTripMember(t, app, leader, "live-member", "Linh")
	worker.answerFeasible()
	plan := finalizedPlan(t, app, leader, 0).Data
	first, second := plan.Days[0].Items[0], plan.Days[0].Items[1]
	require.NoError(t, app.DB.Exec(`UPDATE places SET contact = '024 3825 4287',
		location = ST_SetSRID(ST_MakePoint(105.85, 21.03), 4326)::geography WHERE place_id = ?`, first.PlaceID).Error)

	live := openLive(t, app, member)

	assert.Equal(t, []string{plan.ID, "Phố cổ", "in_progress"}, []string{live.PlanID, live.Title, live.Status})
	assert.WithinDuration(t, time.Now(), live.ServerTime, time.Minute)
	require.NotNil(t, live.Today)
	assert.Equal(t, 1, *live.Today)
	require.Len(t, live.Days, 2, "a day without stops is still a day of the chuyến đi")
	assert.Equal(t, []string{tripDate(0), tripDate(1)}, []string{live.Days[0].Date, live.Days[1].Date})
	assert.NotNil(t, live.Days[1].Items)
	assert.Empty(t, live.Days[1].Items)
	require.Len(t, live.Days[0].Items, 2)
	assert.Equal(t, liveStop{Seq: 1, PlaceID: first.PlaceID, PlaceName: first.PlaceName, Lat: 21.03, Lon: 105.85, Phone: "024 3825 4287",
		ArriveAt: tripDate(0) + "T08:15:00+07:00", DepartAt: tripDate(0) + "T09:15:00+07:00"}, live.Days[0].Items[0])
	assert.Equal(t, second.PlaceID, live.Days[0].Items[1].PlaceID)
	assert.Empty(t, live.Days[0].Items[1].Phone)
	assert.Equal(t, defaultTracking, live.Settings)
}

func TestUC_08_0001_Alternative_FromTheNotification(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "live-notice", "Hà")
	member := addTripMember(t, app, leader, "live-notice-2", "Linh")
	worker.answerFeasible()
	plan := finalizedPlan(t, app, leader, 0).Data
	list := read[struct {
		Items []struct {
			Link string `json:"link"`
		} `json:"items"`
	}](t, expect(t, call(t, app, member.asFriend(), http.MethodGet, "/notifications", nil), http.StatusOK, ""))
	require.NotEmpty(t, list.Items)

	live := read[liveTrip](t, expect(t, call(t, app, member.asFriend(), http.MethodGet, list.Items[0].Link+"/live", nil), http.StatusOK, ""))

	assert.Equal(t, plan.ID, live.PlanID)
}

func TestUC_08_0001_Alternative_WithMyOwnSettings(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "live-settings", "Hà")
	member := addTripMember(t, app, leader, "live-settings-2", "Linh")
	worker.answerFeasible()
	finalizedPlan(t, app, leader, 0)
	// 3.2 GPS off, and 4.1 no hints: the device decides what to show from these.
	mine := trackingSettings{GPS: false, Hints: false, RadiusM: 50, RemindMinutes: 30}
	expect(t, saveTracking(t, app, member.asFriend(), mine), http.StatusOK, "")

	assert.Equal(t, mine, openLive(t, app, member).Settings)
	assert.Equal(t, defaultTracking, openLive(t, app, leader).Settings)
}

func TestUC_08_0001_Exception_TheTripHasJustEnded(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "live-ended", "Hà")
	member := addTripMember(t, app, leader, "live-ended-2", "Linh")
	worker.answerFeasible()
	plan := finalizedPlan(t, app, leader, 0).Data
	endTrip(t, app, leader.asFriend(), leader.tripID)

	live := openLive(t, app, member)

	assert.Equal(t, []string{"ended", plan.ID}, []string{live.Status, live.PlanID}, "it can still be looked back on")
	assert.Len(t, live.Days[0].Items, 2)
}

func TestUC_08_0001_Exception_ReadingFailsThenRecovers(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "live-fails", "Hà")
	worker.answerFeasible()
	finalizedPlan(t, app, leader, 0)
	breakStops(t, app)
	expect(t, call(t, app, leader.asFriend(), http.MethodGet, "/trips/"+leader.tripID+"/live", nil), http.StatusInternalServerError, "INTERNAL_ERROR")

	require.NoError(t, app.DB.Exec("ALTER TABLE itinerary_items_gone RENAME TO itinerary_items").Error)
	assert.Len(t, openLive(t, app, leader).Days, 2)
}

func TestUC_08_0001_Extra_BeforeAndAfterTheTripsDays(t *testing.T) {
	app, _, worker := newPlanApp(t)
	worker.answerFeasible()
	early := seedRequestUser(t, app, "live-early", "Hà")
	finalizedPlan(t, app, early, 10)
	live := openLive(t, app, early)
	assert.Equal(t, "not_started", live.Status)
	assert.Nil(t, live.Today)
	assert.Equal(t, tripDate(10), live.Days[0].Date)

	late := seedRequestUser(t, app, "live-late", "Mai")
	plan := finalizedPlan(t, app, late, -1).Data
	assert.Equal(t, 2, *openLive(t, app, late).Today)
	// Time passes: the last day is now over and nobody ended the chuyến đi.
	require.NoError(t, app.DB.Exec("UPDATE itineraries SET start_date = start_date - 5, end_date = end_date - 5 WHERE itinerary_id = ?", plan.ID).Error)
	live = openLive(t, app, late)
	assert.Equal(t, "in_progress", live.Status)
	assert.Nil(t, live.Today)
	assert.Len(t, live.Days, 2)
}

func TestUC_08_0001_Extra_PendingProposalsAndTheLatestOthers(t *testing.T) {
	app, trip := startRunning(t, func(cfg *config.Config) { cfg.Trips.Adjustments.Recent = 2 })
	require.NoError(t, app.DB.Exec("INSERT INTO itinerary_items (itinerary_id, day_no, seq_no, place_id, arrive_at, depart_at) VALUES (?, 2, 1, ?, ?, ?)",
		trip.planID, trip.place["Quán"], tripDate(1)+"T09:00:00+07:00", tripDate(1)+"T09:45:00+07:00").Error)
	applied := propose(t, app, trip.member, 2, "drop")
	propose(t, app, trip.member, 3, "later")
	newest := propose(t, app, trip.member, 3, "drop")
	expect(t, apply(t, app, trip.leader, applied.ID), http.StatusOK, "")
	pending := []adjustment{propose(t, app, trip.member, 2, "drop"), propose(t, app, trip.member, 2, "later"), propose(t, app, trip.leader, 2, "drop")}

	var seen []string
	for _, proposal := range openLive(t, app, trip.member).Adjustments {
		seen = append(seen, proposal.ID)
	}

	assert.Equal(t, []string{pending[2].ID, pending[1].ID, pending[0].ID, newest.ID, applied.ID}, seen,
		"every pending one, then those that were created or applied last")
	listed, err := repository.NewAdjustmentRepository(app.DB).List(t.Context(), trip.leader.tripID, 1)
	require.NoError(t, err)
	require.Len(t, listed, 4)
	for _, proposal := range listed {
		require.Len(t, proposal.Plan.Days, 1, "only the day that changes is read")
		assert.Equal(t, 1, proposal.Plan.Days[0].Day)
	}
}

func TestUC_08_0001_Extra_NothingToFollowYet(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "live-none", "Hà")
	worker.answerFeasible()
	keptPlan(t, app, leader, "Phố cổ", 0)
	expect(t, call(t, app, leader.asFriend(), http.MethodGet, "/trips/"+leader.tripID+"/live", nil), http.StatusConflict, "NO_ITINERARY")
}

func TestUC_08_0001_Extra_MembersOnly(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "live-private", "Hà")
	member := addTripMember(t, app, leader, "live-private-2", "Linh")
	worker.answerFeasible()
	finalizedPlan(t, app, leader, 0)
	openLive(t, app, member)

	assertOnlyForMembers(t, app, leader, member, "/live")
}

func TestUC_08_0001_Extra_WhatNobodyKnowsIsSaid(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "live-unknown", "Hà")
	worker.answerFeasible()
	plan := finalizedPlan(t, app, leader, 0).Data
	first, second := plan.Days[0].Items[0].PlaceID, plan.Days[0].Items[1].PlaceID
	require.NoError(t, app.DB.Exec(`UPDATE itinerary_items SET hours_unknown = (place_id = ?), fee_unknown = (place_id = ?)`, first, first).Error)
	require.NoError(t, app.DB.Exec(`UPDATE places SET hours_state = 'confirmed', hours_source = 'https://example.org/gio', hours_checked_on = '2026-12-20'
		WHERE place_id IN ?`, []string{first, second}).Error)

	type stop struct {
		HoursUnknown bool   `json:"hours_unknown"`
		HoursNote    string `json:"hours_note"`
		FeeUnknown   bool   `json:"fee_unknown"`
		FeeNote      string `json:"fee_note"`
		Hours        *struct {
			State     string `json:"state"`
			Source    string `json:"source"`
			CheckedOn string `json:"checked_on"`
		} `json:"hours_source"`
	}
	type days struct {
		Days []struct {
			Items []stop `json:"items"`
		} `json:"days"`
	}
	for _, path := range []string{"/live", "/plans/" + plan.ID} {
		items := read[days](t, expect(t, call(t, app, leader.asFriend(), http.MethodGet, "/trips/"+leader.tripID+path, nil), http.StatusOK, "")).Days[0].Items
		assert.Equal(t, stop{HoursUnknown: true, HoursNote: "chưa rõ giờ mở cửa", FeeUnknown: true, FeeNote: "chưa rõ"}, items[0], path)
		assert.False(t, items[1].HoursUnknown, path)
		require.NotNil(t, items[1].Hours, path)
		assert.Equal(t, []string{"confirmed", "https://example.org/gio", "2026-12-20"}, []string{items[1].Hours.State, items[1].Hours.Source, items[1].Hours.CheckedOn}, path)
	}
	events := download(t, app, leader).events
	assert.Contains(t, events[0]["DESCRIPTION"], "Giờ mở cửa: chưa rõ")
	assert.Contains(t, events[0]["DESCRIPTION"], "Phí vào cửa: chưa rõ")
	assert.NotContains(t, events[1]["DESCRIPTION"], "chưa rõ")
}
