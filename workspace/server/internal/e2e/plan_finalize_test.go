package e2e

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// tripDate is a day of the trip's clock, counted from today, as the API writes it.
func tripDate(fromToday int) string {
	return time.Now().In(time.FixedZone("Asia/Ho_Chi_Minh", 7*3600)).AddDate(0, 0, fromToday).Format(time.DateOnly)
}

// keptPlan suggests and keeps a two-day phương án that starts this many days from today.
func keptPlan(t *testing.T, app *testApp, user planUser, name string, fromToday int) planEnvelope {
	t.Helper()
	suggested := suggestByButton(t, app, user, map[string]any{
		"days": 2, "budget_vnd": 1500000, "start_date": tripDate(fromToday),
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	plan := suggested.plan(t)
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, user, plan.Data.ID, map[string]any{"name": name}).Code)
	return plan
}

func finalize(t *testing.T, app *testApp, who planUser, planID string) groupReply {
	t.Helper()
	return call(t, app, who.asFriend(), http.MethodPost, "/trips/"+who.tripID+"/plans/"+planID+"/finalize", nil)
}

func (u requestUser) asFriend() friendTestUser { return friendTestUser{id: u.id, token: u.token} }

func TestUC_07_0006_Basic_FinalizeAKeptPlan(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-leader", "Hà")
	member := addTripMember(t, app, leader, "final-member", "Linh")
	worker.answerFeasible()
	chosen := keptPlan(t, app, member, "Phố cổ", 10).Data
	other := keptPlan(t, app, leader, "Hồ Tây", 20).Data
	conversation := conversationOf(t, app, leader.tripID)
	told := len(app.Matrix.Notices(conversation))

	finalized := read[groupTrip](t, expect(t, finalize(t, app, leader, chosen.ID), http.StatusOK, ""))

	seen := openTrip(t, app, member.asFriend(), leader.tripID)
	for _, trip := range []groupTrip{finalized, seen} {
		assert.Equal(t, "not_started", trip.Status)
		assert.Equal(t, chosen.ID, trip.ScheduleID)
		assert.Equal(t, tripDate(10), trip.StartDate, "the dates follow the lịch trình")
		assert.Equal(t, tripDate(11), trip.EndDate)
	}
	for _, who := range []planUser{leader, member} {
		assert.Equal(t, int64(1), notificationCountOfType(t, app, who.id, "plan.finalized"))
	}
	notices := app.Matrix.Notices(conversation)[told:]
	require.Len(t, notices, 1)
	assert.Contains(t, notices[0], "Phố cổ")
	kept := read[struct {
		Plans []struct{ ID string }
	}](t, call(t, app, member.asFriend(), http.MethodGet, "/trips/"+leader.tripID+"/plans", nil))
	require.Len(t, kept.Plans, 2, "the other kept phương án stays in the list")
	assert.ElementsMatch(t, []string{chosen.ID, other.ID}, []string{kept.Plans[0].ID, kept.Plans[1].ID})
	expect(t, deletePlan(t, app, leader, chosen.ID), http.StatusConflict, "PLAN_SCHEDULED")
}

func deletePlan(t *testing.T, app *testApp, who planUser, planID string) groupReply {
	t.Helper()
	recorder := authorizedJSON(t, app, who.token, http.MethodDelete, "/api/v1/trips/"+who.tripID+"/plans/"+planID, nil)
	reply := groupReply{Status: recorder.Code}
	if recorder.Body.Len() > 0 {
		reply.Code = decodeAuthResponse(t, recorder).Code
	}
	return reply
}

// viewPlan opens a plan's detail, where the web app shows the summary before confirming.
func viewPlan(t *testing.T, app *testApp, who planUser, planID string) (invalidPlaces []string) {
	t.Helper()
	plan := read[struct {
		InvalidPlaces []struct {
			PlaceID string `json:"place_id"`
			Name    string `json:"name"`
		} `json:"invalid_places"`
	}](t, expect(t, call(t, app, who.asFriend(), http.MethodGet, "/trips/"+who.tripID+"/plans/"+planID, nil), http.StatusOK, ""))
	for _, place := range plan.InvalidPlaces {
		assert.NotEmpty(t, place.PlaceID)
		invalidPlaces = append(invalidPlaces, place.Name)
	}
	return invalidPlaces
}

// assertNotFinalized checks that a refusal changed nothing and told nobody.
func assertNotFinalized(t *testing.T, app *testApp, leader planUser, told int) {
	t.Helper()
	trip := openTrip(t, app, leader.asFriend(), leader.tripID)
	assert.Equal(t, "planning", trip.Status)
	assert.Empty(t, trip.ScheduleID)
	assert.Empty(t, trip.StartDate)
	assert.Zero(t, notificationCountOfType(t, app, leader.id, "plan.finalized"))
	assert.Len(t, app.Matrix.Notices(conversationOf(t, app, leader.tripID)), told)
}

func TestUC_07_0006_Alternative_FromTheDetailAndCancel(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-detail", "Hà")
	worker.answerFeasible()
	plan := keptPlan(t, app, leader, "Phố cổ", 10).Data

	// 5.1: seeing the summary and going back sends nothing else.
	assert.Empty(t, viewPlan(t, app, leader, plan.ID))
	assertNotFinalized(t, app, leader, 1)

	// 1.1: the same screen confirms it.
	expect(t, finalize(t, app, leader, plan.ID), http.StatusOK, "")
	assert.Equal(t, plan.ID, openTrip(t, app, leader.asFriend(), leader.tripID).ScheduleID)
}

func TestUC_07_0006_Alternative_FirstDayHasCome(t *testing.T) {
	app, _, worker := newPlanApp(t)
	worker.answerFeasible()
	for name, startsIn := range map[string]int{"first day is today": 0, "last day is today": -1} {
		t.Run(name, func(t *testing.T) {
			leader := seedRequestUser(t, app, fmt.Sprintf("final-late%d", startsIn), "Hà")
			plan := keptPlan(t, app, leader, "Phố cổ", startsIn).Data
			trip := read[groupTrip](t, expect(t, finalize(t, app, leader, plan.ID), http.StatusOK, ""))
			assert.Equal(t, "in_progress", trip.Status)
			assert.Equal(t, tripDate(startsIn), trip.StartDate)
		})
	}
}

func TestUC_07_0006_Exception_FinalizedInAnotherSession(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-again", "Hà")
	worker.answerFeasible()
	first := keptPlan(t, app, leader, "Phố cổ", 10).Data
	second := keptPlan(t, app, leader, "Hồ Tây", 20).Data
	expect(t, finalize(t, app, leader, first.ID), http.StatusOK, "")

	expect(t, finalize(t, app, leader, second.ID), http.StatusConflict, "TRIP_ALREADY_FINALIZED")

	trip := openTrip(t, app, leader.asFriend(), leader.tripID)
	assert.Equal(t, first.ID, trip.ScheduleID, "the trip points at the lịch trình in force")
	assert.Equal(t, tripDate(10), trip.StartDate)
	assert.Equal(t, int64(1), notificationCountOfType(t, app, leader.id, "plan.finalized"))
}

func TestUC_07_0006_Exception_APlaceStoppedOperating(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-closed", "Hà")
	worker.answerFeasible()
	plan := keptPlan(t, app, leader, "Phố cổ", 10).Data
	place := plan.Days[0].Items[0]
	require.NoError(t, app.DB.Exec("UPDATE places SET operating_status = 'closed' WHERE place_id = ?", place.PlaceID).Error)

	assert.Equal(t, []string{place.PlaceName}, viewPlan(t, app, leader, plan.ID), "the Trưởng nhóm sees why beforehand")
	refused := authorizedJSON(t, app, leader.token, http.MethodPost,
		"/api/v1/trips/"+leader.tripID+"/plans/"+plan.ID+"/finalize", nil)

	require.Equal(t, http.StatusConflict, refused.Code, refused.Body.String())
	var body planEnvelope
	decodeTestJSON(t, refused, &body)
	assert.Equal(t, "PLAN_INVALID", body.Code)
	assert.Contains(t, body.Message, place.PlaceName)
	assertNotFinalized(t, app, leader, 1)
}

func TestUC_07_0006_Exception_LastDayHasPassed(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-past", "Hà")
	worker.answerFeasible()
	plan := keptPlan(t, app, leader, "Phố cổ", -2).Data

	expect(t, finalize(t, app, leader, plan.ID), http.StatusConflict, "PLAN_PAST")

	assertNotFinalized(t, app, leader, 1)
}

func TestUC_07_0006_Exception_NothingToFinalize(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-none", "Hà")
	stranger := seedRequestUser(t, app, "final-none-2", "Nam")
	worker.answerFeasible()
	suggested := suggestByButton(t, app, leader, map[string]any{"days": 2, "budget_vnd": 1500000, "start_date": tripDate(10)}).plan(t).Data
	foreign := keptPlan(t, app, stranger, "Của nhóm khác", 10).Data
	kept := keptPlan(t, app, leader, "Phố cổ", 10).Data
	deleted := keptPlan(t, app, leader, "Đã xóa", 10).Data
	require.Equal(t, http.StatusNoContent, deletePlan(t, app, leader, deleted.ID).Status)

	for _, planID := range []string{suggested.ID, foreign.ID, deleted.ID} {
		expect(t, finalize(t, app, leader, planID), http.StatusNotFound, "PLAN_NOT_FOUND")
	}
	assert.Equal(t, "INVALID_FORMAT", expect(t, finalize(t, app, leader, "x"), http.StatusUnprocessableEntity, "INVALID_INPUT").Errors["plan_id"])
	assertNotFinalized(t, app, leader, 2)

	endTrip(t, app, leader.asFriend(), leader.tripID)
	expect(t, finalize(t, app, leader, kept.ID), http.StatusConflict, "TRIP_ENDED")
}

func TestUC_07_0006_Exception_SaveFails(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-save", "Hà")
	worker.answerFeasible()
	plan := keptPlan(t, app, leader, "Phố cổ", 10).Data
	failWrites(t, app, "trips", "UPDATE")

	expect(t, finalize(t, app, leader, plan.ID), http.StatusInternalServerError, "INTERNAL_ERROR")

	assertNotFinalized(t, app, leader, 1)
}

func TestUC_07_0006_Extra_OnlyTheLeader(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-role", "Hà")
	deputy := addTripMember(t, app, leader, "final-role-2", "Phó")
	member := addTripMember(t, app, leader, "final-role-3", "Linh")
	expect(t, setRole(t, app, leader.asFriend(), leader.tripID, deputy.asFriend(), "deputy"), http.StatusOK, "")
	outsider := planUser{token: seedFriendUser(t, app, "final-role-4", "Nam").token, tripID: leader.tripID}
	worker.answerFeasible()
	plan := keptPlan(t, app, member, "Phố cổ", 10).Data

	expect(t, finalize(t, app, deputy, plan.ID), http.StatusForbidden, "FORBIDDEN")
	expect(t, finalize(t, app, member, plan.ID), http.StatusForbidden, "FORBIDDEN")
	expect(t, finalize(t, app, outsider, plan.ID), http.StatusNotFound, "TRIP_NOT_FOUND")

	assertNotFinalized(t, app, leader, 1)
}

func TestUC_07_0006_Extra_TellingPeopleCannotUndoIt(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-quiet", "Hà")
	worker.answerFeasible()
	plan := keptPlan(t, app, leader, "Phố cổ", 10).Data
	matrixDown(app)
	failNotificationInserts(t, app)

	reply, logs := callLogged(t, app, leader.asFriend(), http.MethodPost, "/trips/"+leader.tripID+"/plans/"+plan.ID+"/finalize", nil)

	expect(t, reply, http.StatusOK, "")
	assertMatrixFailureLogged(t, logs)
	assertLogged(t, logs, "notify plan.finalized")
	assert.Equal(t, plan.ID, openTrip(t, app, leader.asFriend(), leader.tripID).ScheduleID)
}

// slowWrites holds every such write to a table open, so that a second request meets it halfway.
func slowWrites(t *testing.T, app *testApp, table, operation string) {
	t.Helper()
	require.NoError(t, app.DB.Exec(`CREATE OR REPLACE FUNCTION slow_write() RETURNS trigger AS $$
		BEGIN PERFORM pg_sleep(0.5); RETURN NEW; END $$ LANGUAGE plpgsql`).Error)
	require.NoError(t, app.DB.Exec("CREATE TRIGGER slow_write AFTER "+operation+" ON "+table+
		" FOR EACH ROW EXECUTE FUNCTION slow_write()").Error)
}

func slowUpdates(t *testing.T, app *testApp, table string) {
	t.Helper()
	slowWrites(t, app, table, "UPDATE")
}

// overlap runs first, and second while first is still writing.
func overlap(first, second func() groupReply) (groupReply, groupReply) {
	done := make(chan groupReply)
	go func() { done <- first() }()
	time.Sleep(200 * time.Millisecond)
	late := second()
	return <-done, late
}

func TestUC_07_0006_Extra_TwoAtOnceHaveOneWinner(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-race", "Hà")
	worker.answerFeasible()
	first := keptPlan(t, app, leader, "Phố cổ", 10).Data
	second := keptPlan(t, app, leader, "Hồ Tây", 20).Data
	slowUpdates(t, app, "trips")

	won, lost := overlap(
		func() groupReply { return finalize(t, app, leader, first.ID) },
		func() groupReply { return finalize(t, app, leader, second.ID) })

	assert.Equal(t, http.StatusOK, won.Status, won.Code)
	assert.Equal(t, "TRIP_ALREADY_FINALIZED", lost.Code)
	trip := openTrip(t, app, leader.asFriend(), leader.tripID)
	assert.Equal(t, first.ID, trip.ScheduleID)
	assert.Equal(t, tripDate(10), trip.StartDate, "never the dates of one and the plan of the other")
	assert.Equal(t, int64(1), notificationCountOfType(t, app, leader.id, "plan.finalized"))
}

func TestUC_07_0006_Extra_AgainstDelete(t *testing.T) {
	t.Run("delete first", func(t *testing.T) {
		app, _, worker := newPlanApp(t)
		leader := seedRequestUser(t, app, "final-del", "Hà")
		worker.answerFeasible()
		plan := keptPlan(t, app, leader, "Phố cổ", 10).Data
		slowUpdates(t, app, "itinerary_plans")

		deleted, finalized := overlap(
			func() groupReply { return deletePlan(t, app, leader, plan.ID) },
			func() groupReply { return finalize(t, app, leader, plan.ID) })

		assert.Equal(t, http.StatusNoContent, deleted.Status, deleted.Code)
		assert.Equal(t, "PLAN_NOT_FOUND", finalized.Code)
		assertNotFinalized(t, app, leader, 1)
	})
	t.Run("finalize first", func(t *testing.T) {
		app, _, worker := newPlanApp(t)
		leader := seedRequestUser(t, app, "final-del", "Hà")
		worker.answerFeasible()
		plan := keptPlan(t, app, leader, "Phố cổ", 10).Data
		slowUpdates(t, app, "trips")

		finalized, deleted := overlap(
			func() groupReply { return finalize(t, app, leader, plan.ID) },
			func() groupReply { return deletePlan(t, app, leader, plan.ID) })

		assert.Equal(t, http.StatusOK, finalized.Status, finalized.Code)
		assert.Equal(t, "PLAN_SCHEDULED", deleted.Code)
		assert.Empty(t, viewPlan(t, app, leader, plan.ID), "the lịch trình can still be opened")
	})
}

func TestUC_07_0006_Extra_AgainstADepartureThatInvalidates(t *testing.T) {
	setup := func(t *testing.T) (*testApp, requestUser, requestUser, string) {
		app, _, worker := newPlanApp(t)
		leader := seedRequestUser(t, app, "final-gone", "Hà")
		leaver := addTripMember(t, app, leader, "final-gone-2", "Linh")
		worker.answerFeasible()
		putDeclaration(t, app, leaver, map[string]any{"budget_max": 2000000, "status": "confirmed"})
		return app, leader, leaver, keptPlan(t, app, leader, "Phố cổ", 10).Data.ID
	}
	leaving := func(t *testing.T, app *testApp, leaver requestUser, tripID string) func() groupReply {
		return func() groupReply { return leave(t, app, leaver.asFriend(), tripID) }
	}
	t.Run("departure first", func(t *testing.T) {
		app, leader, leaver, plan := setup(t)
		slowUpdates(t, app, "itinerary_plans")

		left, finalized := overlap(leaving(t, app, leaver, leader.tripID),
			func() groupReply { return finalize(t, app, leader, plan) })

		assert.Equal(t, http.StatusOK, left.Status, left.Code)
		assert.Equal(t, "PLAN_INVALID", finalized.Code)
		// The khai báo and the kept phương án were told, no chốt.
		assertNotFinalized(t, app, leader, 2)
	})
	t.Run("finalize first", func(t *testing.T) {
		app, leader, leaver, plan := setup(t)
		slowUpdates(t, app, "trips")

		finalized, left := overlap(func() groupReply { return finalize(t, app, leader, plan) },
			leaving(t, app, leaver, leader.tripID))

		assert.Equal(t, http.StatusOK, finalized.Status, finalized.Code)
		assert.Equal(t, http.StatusOK, left.Status, left.Code)
		var feasibility string
		require.NoError(t, app.DB.Raw(`SELECT feasibility FROM itinerary_plans WHERE itinerary_id = ?`, plan).Scan(&feasibility).Error)
		assert.Equal(t, "feasible", feasibility, "the lịch trình in force stays valid")
	})
}

func TestUC_07_0006_Extra_AgainstHandingOver(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-hand", "Hà")
	member := addTripMember(t, app, leader, "final-hand-2", "Linh")
	worker.answerFeasible()
	plan := keptPlan(t, app, leader, "Phố cổ", 10).Data
	slowUpdates(t, app, "group_members")

	handed, finalized := overlap(
		func() groupReply { return handOver(t, app, leader.asFriend(), leader.tripID, member.asFriend()) },
		func() groupReply { return finalize(t, app, leader, plan.ID) })

	assert.Equal(t, http.StatusOK, handed.Status, handed.Code)
	assert.Equal(t, "FORBIDDEN", finalized.Code, "no longer the Trưởng nhóm when it is saved")
	assertNotFinalized(t, app, leader, 1)
	expect(t, finalize(t, app, member, plan.ID), http.StatusOK, "")
}

func TestUC_07_0006_Extra_TheTripStartsOnItsFirstDayInVietnam(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-start", "Hà")
	ended := seedRequestUser(t, app, "final-start-2", "Nam")
	unplanned := seedRequestUser(t, app, "final-start-3", "Mai")
	worker.answerFeasible()
	for _, who := range []planUser{leader, ended} {
		expect(t, finalize(t, app, who, keptPlan(t, app, who, "Phố cổ", 10).Data.ID), http.StatusOK, "")
	}
	endTrip(t, app, ended.asFriend(), ended.tripID)
	state := func(who planUser) string { return openTrip(t, app, who.asFriend(), who.tripID).Status }
	// Midnight in Vietnam is 17:00 UTC of the day before.
	midnight, err := time.Parse(time.RFC3339, tripDate(9)+"T17:00:00Z")
	require.NoError(t, err)

	require.NoError(t, app.TripStarter.Step(t.Context(), midnight.Add(-time.Second)))
	assert.Equal(t, "not_started", state(leader))

	require.NoError(t, app.TripStarter.Step(t.Context(), midnight))
	assert.Equal(t, "in_progress", state(leader))

	// Another replica, or the first run after days of downtime, changes nothing more.
	require.NoError(t, app.TripStarter.Step(t.Context(), midnight.AddDate(0, 0, 5)))
	assert.Equal(t, "in_progress", state(leader))
	assert.Equal(t, "ended", state(ended))
	assert.Equal(t, "planning", state(unplanned))
}

func TestUC_03_0001_Extra_DestinationEditLosesToFinalizeBetweenReadAndWrite(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "edit-destination-race", "Hà")
	worker.answerFeasible()
	plan := keptPlan(t, app, leader, "Phố cổ", 10).Data
	trips := service.NewTripService(repository.NewTripRepository(app.DB))
	before, err := trips.Get(t.Context(), leader.tripID)
	require.NoError(t, err)
	expect(t, finalize(t, app, leader, plan.ID), http.StatusOK, "")

	draft := model.TripDraft{Name: before.Name, Description: before.Description, CoverURL: before.CoverURL,
		DestinationID: destinationID(t, app, "Đà Nẵng")}
	err = trips.Update(t.Context(), before, draft)
	require.ErrorIs(t, err, model.ErrTripDatesLocked, "a chốt between read and write wins over a destination change")
	assert.Equal(t, before.DestinationID, openTrip(t, app, leader.asFriend(), leader.tripID).DestinationID)

	before, err = trips.Get(t.Context(), leader.tripID)
	require.NoError(t, err)
	draft.DestinationID, draft.StartDate, draft.EndDate = before.DestinationID, before.StartDate, before.EndDate
	draft.Name = "Đổi tên sau chốt"
	require.NoError(t, trips.Update(t.Context(), before, draft), "editing text without changing the destination still works")
	assert.Equal(t, "Đổi tên sau chốt", openTrip(t, app, leader.asFriend(), leader.tripID).Name)
}

func TestUC_07_0006_Extra_TheDatesAreLockedAfterwards(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "final-dates", "Hà")
	worker.answerFeasible()
	plan := keptPlan(t, app, leader, "Phố cổ", 10).Data
	save := func(name, start, end string) groupReply {
		return edit(t, app, leader.asFriend(), leader.tripID, map[string]any{"name": name, "start_date": start, "end_date": end})
	}
	expect(t, save("Huế", "2030-01-01", "2030-01-01"), http.StatusOK, "")
	assert.Equal(t, "2030-01-01", openTrip(t, app, leader.asFriend(), leader.tripID).StartDate)
	expect(t, finalize(t, app, leader, plan.ID), http.StatusOK, "")

	expect(t, save("Hội An", "2030-01-01", "2030-01-01"), http.StatusConflict, "TRIP_DATES_LOCKED")
	assert.Equal(t, "Huế", openTrip(t, app, leader.asFriend(), leader.tripID).Name, "a refused edit saves nothing")
	// The web form always sends the dates it shows.
	expect(t, save("Hội An", tripDate(10), tripDate(11)), http.StatusOK, "")
	assert.Equal(t, "Hội An", chatRoom(t, app, leader.tripID).Name)
	keptPlan(t, app, leader, "Hồ Tây", 30)

	trip := openTrip(t, app, leader.asFriend(), leader.tripID)
	assert.Equal(t, []string{tripDate(10), tripDate(11)}, []string{trip.StartDate, trip.EndDate})
}
