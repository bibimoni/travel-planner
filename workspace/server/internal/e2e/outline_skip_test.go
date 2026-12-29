package e2e

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

// runLongTrip starts a trip over these cities and stands on its first morning.
func runLongTrip(t *testing.T, body func(app *testApp) map[string]any, adjust ...func(*config.Config)) (*testApp, tired) {
	t.Helper()
	app, poller, worker := newPlanApp(t, adjust...)
	worker.answerStays(nil)
	leader := seedRequestUser(t, app, "skip-leader", "Hà")
	trip := tired{leader: leader, member: addTripMember(t, app, leader, "skip-member", "Linh"), poller: poller, worker: worker}
	plan := read[suggestedTrip](t, expect(t, planOutline(t, app, leader, body(app), nil), http.StatusOK, ""))
	trip.planID = plan.ID
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, plan.ID, map[string]any{"name": "Dài ngày"}).Code)
	expect(t, finalize(t, app, leader, plan.ID), http.StatusOK, "")
	setClock(t, app, "09:30")
	return app, trip
}

// threeCities is Hà Nội 2 days, Đà Nẵng 2 and TP. Hồ Chí Minh 2 with its last day a ngày nghỉ, both flights booked.
func threeCities(t *testing.T) func(app *testApp) map[string]any {
	return func(app *testApp) map[string]any {
		return map[string]any{"version": 0, "start_date": tripDate(0), "budget_vnd": 30_000_000,
			"stays": []map[string]any{{"destination_id": destinationID(t, app, "Hà Nội"), "days": 2}, {"destination_id": destinationID(t, app, "Đà Nẵng"), "days": 2},
				{"destination_id": destinationID(t, app, "TP. Hồ Chí Minh"), "days": 2, "rest_days": []int{2}}},
			"transfers": []map[string]any{
				{"mode": "flight", "code": "VN 181", "price_vnd": 3_000_000, "depart_at": tripDate(1) + "T18:00:00+07:00", "arrive_at": tripDate(1) + "T19:30:00+07:00"},
				{"mode": "flight", "code": "VN 125", "price_vnd": 2_000_000, "depart_at": tripDate(3) + "T18:00:00+07:00", "arrive_at": tripDate(3) + "T19:30:00+07:00"}}}
	}
}

// skip asks to leave Đà Nẵng out and answers what to do with its days.
func (trip tired) skip(t *testing.T, app *testApp, answer string, seen func(restOutcome)) *planResponse {
	t.Helper()
	return trip.askRest(t, app, map[string]any{"skip_destination": "Đà Nẵng"}, seen, map[string]any{"budget_vnd": 30_000_000, "free_days": answer}, nil)
}

func stayDays(stays []outlineStay) (found []any) {
	for _, stay := range stays {
		found = append(found, stay.Destination, stay.Days)
	}
	return found
}

func TestUC_08_0003_Alternative_SkippingAProvince(t *testing.T) {
	for name, tc := range map[string]struct {
		stays      []any
		days       int
		cities     []string
		kept       []int
		restDay    int
		summary    string
		transferOn int
	}{
		"stay_longer": {[]any{"Hà Nội", 4, "TP. Hồ Chí Minh", 2}, 6,
			[]string{"Hà Nội", "Hà Nội", "Hà Nội", "Hà Nội", "TP. Hồ Chí Minh", "TP. Hồ Chí Minh"}, []int{1, 2, 6}, 6, "ở lại Hà Nội thêm 2 ngày", 5},
		"go_on_early": {[]any{"Hà Nội", 2, "TP. Hồ Chí Minh", 4}, 6,
			[]string{"Hà Nội", "Hà Nội", "TP. Hồ Chí Minh", "TP. Hồ Chí Minh", "TP. Hồ Chí Minh", "TP. Hồ Chí Minh"}, []int{1, 2, 5, 6}, 6, "đến TP. Hồ Chí Minh sớm hơn 2 ngày", 3},
		"go_home": {[]any{"Hà Nội", 2, "TP. Hồ Chí Minh", 2}, 4,
			[]string{"Hà Nội", "Hà Nội", "TP. Hồ Chí Minh", "TP. Hồ Chí Minh"}, []int{1, 2}, 4, "về sớm 2 ngày", 3},
	} {
		t.Run(name, func(t *testing.T) {
			app, trip := runLongTrip(t, threeCities(t))
			before := planByID(t, app, trip.leader, trip.planID)
			reply := trip.skip(t, app, name, func(outcome restOutcome) {
				question := reviewQuestion(outcome.Form, "free_days")
				require.NotNil(t, question)
				assert.True(t, question.Required)
				assert.Nil(t, question.Value, "the app does not decide")
				assert.Len(t, question.Options, 3)
				assert.Nil(t, reviewQuestion(outcome.Form, "days"))
				assert.Contains(t, reviewQuestion(outcome.Form, "plan_part").Value, "Bỏ Đà Nẵng")
			})
			outcome := restReply(t, reply)
			require.Equal(t, "proposed", outcome.Status, reply.toolReply)
			proposal := outcome.Adjustment
			assert.Contains(t, proposal.Summary, "Bỏ Đà Nẵng, "+tc.summary)
			said := []string{}
			for _, change := range proposal.Changes {
				said = append(said, change.Kind+" "+change.Text)
			}
			all := strings.Join(said, "\n")
			for _, code := range []string{"VN 181", "VN 125"} {
				assert.Regexp(t, "warning .*"+code+" lúc .* cần đổi hoặc hủy; chưa tính khoản hoàn tiền nào", all)
			}
			assert.Contains(t, all, "Hà Nội → TP. Hồ Chí Minh bằng máy bay. Chưa đặt vé")
			assert.Len(t, openLive(t, app, trip.member).Days, 6, "nothing changes before the Trưởng nhóm applies it")

			expect(t, apply(t, app, trip.member, proposal.ID), http.StatusForbidden, "FORBIDDEN")
			expect(t, apply(t, app, trip.leader, proposal.ID), http.StatusOK, "")
			live := openLive(t, app, trip.member)
			assert.Equal(t, tc.stays, stayDays(live.Stays))
			require.Len(t, live.Days, tc.days)
			require.Len(t, live.Transfers, 1)
			assert.Equal(t, []any{"", "", 130, tc.transferOn}, []any{live.Transfers[0].Code, live.Transfers[0].DepartAt, live.Transfers[0].TypicalMinutes, live.Transfers[0].Day})
			require.Len(t, live.Dropped, 2)
			for _, ticket := range live.Dropped {
				assert.Equal(t, "cần đổi hoặc hủy", ticket.Note)
			}
			after := planByID(t, app, trip.leader, live.PlanID)
			for index, day := range after.Days {
				require.NotEmpty(t, day.Items, "day %d", index+1)
				assert.Equal(t, index+1 == tc.restDay, day.Rest, "day %d", index+1)
				for _, stop := range day.Items {
					assert.Equal(t, tc.cities[index], destinationOfPlace(t, app, stop.PlaceID))
					assert.Equal(t, tripDate(index), stop.ArriveAt.In(tripZone).Format("2006-01-02"))
				}
			}
			for _, day := range tc.kept {
				assert.Equal(t, before.Days[day-1].Items, after.Days[day-1].Items, "day %d is not planned again", day)
			}
			assert.Equal(t, int64(tc.days)*app.config.Plans.Defaults.LodgingVND, after.Lodging)
			assert.LessOrEqual(t, after.Total, int64(30_000_000))
			assert.GreaterOrEqual(t, after.Total, int64(5_000_000)+after.Lodging, "the tickets still count: nobody promised a refund")
			assert.Equal(t, before, planByID(t, app, trip.leader, trip.planID), "the old lịch trình is still there")
			var end string
			require.NoError(t, app.DB.Raw("SELECT to_char(end_date, 'YYYY-MM-DD') FROM trips WHERE trip_id = ?", trip.leader.tripID).Scan(&end).Error)
			assert.Equal(t, tripDate(tc.days-1), end)
		})
	}
}

func TestUC_08_0003_Alternative_SkippingTheLastProvince(t *testing.T) {
	for answer, days := range map[string]int{"stay_longer": 5, "go_home": 3} {
		t.Run(answer, func(t *testing.T) {
			app, trip := runLongTrip(t, func(app *testApp) map[string]any { return twoCities(t, app, 0) })
			jobs := trip.worker.tookJobs()
			reply := trip.skip(t, app, answer, func(outcome restOutcome) {
				assert.Len(t, reviewQuestion(outcome.Form, "free_days").Options, 2, "there is no next điểm đến")
			})
			outcome := restReply(t, reply)
			require.Equal(t, "proposed", outcome.Status, reply.toolReply)
			if answer == "go_home" {
				assert.Equal(t, jobs, trip.worker.tookJobs(), "nothing is left to plan")
			}
			expect(t, apply(t, app, trip.leader, outcome.Adjustment.ID), http.StatusOK, "")
			live := openLive(t, app, trip.member)
			assert.Equal(t, []any{"Hà Nội", days}, stayDays(live.Stays))
			assert.Len(t, live.Days, days)
			assert.Empty(t, live.Transfers)
			require.Len(t, live.Dropped, 1)
			assert.Equal(t, "VN 181", live.Dropped[0].Code)
		})
	}
}

func TestUC_08_0003_Exception_AProvinceThatCannotBeSkipped(t *testing.T) {
	app, trip := runLongTrip(t, threeCities(t))
	ask := func(token string, fields map[string]any) *planResponse {
		fields["check"] = true
		return suggestByTool(t, app, token, toolBody(t, fields))
	}
	duringRun(t, app, trip.poller, trip.member, func(token string) {
		for _, tc := range []struct {
			fields      map[string]any
			field, rule string
		}{
			{map[string]any{"skip_destination": "Huế"}, "skip_destination", "UNKNOWN_DESTINATION"},
			{map[string]any{"skip_destination": "Đà Nẵng", "free_days": "party"}, "free_days", "NOT_ALLOWED"},
			{map[string]any{"skip_destination": "Đà Nẵng", "place_ids": []string{placeIn(t, app, "Hà Nội")}}, "place_ids", "NOT_WITH_SKIP"},
		} {
			outcome := restReply(t, ask(token, tc.fields))
			require.Len(t, outcome.Errors, 1, tc.rule)
			assert.Equal(t, [2]string{tc.field, tc.rule}, [2]string{outcome.Errors[0].Field, outcome.Errors[0].Rule})
		}
		assert.Contains(t, ask(token, map[string]any{"skip_destination": "Hà Nội"}).toolReply, "STAY_NOT_AHEAD", "the nhóm is there")
		app.now = app.now.AddDate(0, 0, 1).Add(9 * time.Hour)
		assert.Contains(t, ask(token, map[string]any{"skip_destination": "Đà Nẵng"}).toolReply, "STAY_NOT_AHEAD", "the flight has left")
	})
}

func TestUC_08_0004_Exception_ASkipAppliedAfterTheFlightLeft(t *testing.T) {
	app, trip := runLongTrip(t, threeCities(t))
	outcome := restReply(t, trip.skip(t, app, "go_home", func(restOutcome) {}))
	require.NotNil(t, outcome.Adjustment)
	app.now = app.now.AddDate(0, 0, 1).Add(9 * time.Hour)
	expect(t, apply(t, app, trip.leader, outcome.Adjustment.ID), http.StatusConflict, "ADJUSTMENT_INVALID")
	assert.Equal(t, trip.planID, openLive(t, app, trip.leader).PlanID)
}

func TestUC_08_0003_Alternative_ALighterRestOverTwoProvinces(t *testing.T) {
	app, trip := runLongTrip(t, func(app *testApp) map[string]any { return twoCities(t, app, 0) })
	before := planByID(t, app, trip.leader, trip.planID)
	reply := trip.askRest(t, app, map[string]any{"rest": true, "from_day": 2}, func(restOutcome) {},
		map[string]any{"budget_vnd": 20_000_000, "max_stops_per_day": 1}, nil)
	outcome := restReply(t, reply)
	require.Equal(t, "proposed", outcome.Status, reply.toolReply)
	expect(t, apply(t, app, trip.leader, outcome.Adjustment.ID), http.StatusOK, "")
	after := planByID(t, app, trip.leader, openLive(t, app, trip.member).PlanID)
	assert.Equal(t, before.Days[0].Items, after.Days[0].Items)
	require.Len(t, after.Days, 5)
	for index, day := range after.Days[1:] {
		assert.LessOrEqual(t, len(day.Items), 1, "day %d", index+2)
	}
	assert.Equal(t, before.Transfers, after.Transfers)
	assert.Empty(t, after.Dropped)
}

func TestUC_08_0003_Alternative_ARequiredStopStaysInItsOwnStayOfACitySeenTwice(t *testing.T) {
	app, trip := runLongTrip(t, func(app *testApp) map[string]any {
		body := twoCities(t, app, 0)
		hanoi, danang := destinationID(t, app, "Hà Nội"), destinationID(t, app, "Đà Nẵng")
		body["stays"] = []map[string]any{{"destination_id": hanoi, "days": 2}, {"destination_id": danang, "days": 2}, {"destination_id": hanoi, "days": 2}}
		body["transfers"] = []map[string]any{{"mode": "flight"}, {"mode": "flight"}}
		return body
	})
	required := planByID(t, app, trip.leader, trip.planID).Days[4].Items[0]
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirements (user_id, trip_id, status) VALUES (?, ?, 'confirmed')`, trip.leader.id, trip.leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_places (user_id, trip_id, place_id, level) VALUES (?, ?, ?, 'required')`,
		trip.leader.id, trip.leader.tripID, required.PlaceID).Error)
	reply := trip.askRest(t, app, map[string]any{"rest": true, "from_day": 2}, func(restOutcome) {},
		map[string]any{"budget_vnd": 20_000_000, "max_stops_per_day": 1}, nil)
	outcome := restReply(t, reply)
	require.Equal(t, "proposed", outcome.Status, reply.toolReply)
	expect(t, apply(t, app, trip.leader, outcome.Adjustment.ID), http.StatusOK, "")
	for _, day := range planByID(t, app, trip.leader, openLive(t, app, trip.member).PlanID).Days {
		for _, stop := range day.Items {
			if stop.PlaceID == required.PlaceID {
				assert.Equal(t, 5, day.Day)
				assert.Equal(t, required.ArriveAt, stop.ArriveAt)
				return
			}
		}
	}
	t.Error("the required stop is gone")
}

func TestUC_08_0003_Alternative_SkippingAProvinceWithoutTheAssistant(t *testing.T) {
	app, trip := runLongTrip(t, threeCities(t))
	jobs := trip.worker.tookJobs()
	body := map[string]any{"plan_id": trip.planID, "skip_destination_id": destinationID(t, app, "Đà Nẵng")}
	rest := func() groupReply {
		return call(t, app, trip.member.asFriend(), http.MethodPost, "/trips/"+trip.leader.tripID+"/adjustments/rest", body)
	}
	asked := read[struct {
		FreeDays []struct {
			Value string `json:"value"`
			Text  string `json:"text"`
		} `json:"free_days"`
	}](t, expect(t, rest(), http.StatusOK, ""))
	require.Len(t, asked.FreeDays, 3, "the member decides, not the app")
	assert.NotEmpty(t, asked.FreeDays[0].Text)
	assert.Equal(t, jobs, trip.worker.tookJobs())
	assert.Empty(t, openLive(t, app, trip.leader).Adjustments)

	body["free_days"] = "stay_longer"
	proposal := read[adjustment](t, expect(t, rest(), http.StatusCreated, ""))
	assert.Contains(t, proposal.Summary, "ở lại Hà Nội thêm 2 ngày")
	expect(t, apply(t, app, trip.leader, proposal.ID), http.StatusOK, "")
	assert.Equal(t, []any{"Hà Nội", 4, "TP. Hồ Chí Minh", 2}, stayDays(planByID(t, app, trip.leader, openLive(t, app, trip.leader).PlanID).Stays))
}

func TestUC_08_0003_Alternative_SkippingWhenTheCityHasNoOtherPlaces(t *testing.T) {
	for answer, tc := range map[string]struct {
		city string
		kept []int
		// bare is the day left when there are fewer places than days.
		bare int
	}{
		"go_on_early": {"TP. Hồ Chí Minh", []int{1, 2}, 0},
		"stay_longer": {"Hà Nội", []int{1, 6}, 4},
	} {
		t.Run(answer, func(t *testing.T) {
			app, trip := runLongTrip(t, func(app *testApp) map[string]any {
				// Which day stays bare must not depend on who is closed on the weekday the test runs.
				require.NoError(t, app.DB.Exec("UPDATE places SET hours_state = 'unknown'").Error)
				return threeCities(t)(app)
			})
			before := planByID(t, app, trip.leader, trip.planID)
			require.NoError(t, app.DB.Exec(`UPDATE places SET held_back = true WHERE destination_id = ? AND NOT is_base
				AND place_id NOT IN (SELECT place_id FROM itinerary_items WHERE itinerary_id = ?)`, destinationID(t, app, tc.city), trip.planID).Error)
			reply := trip.skip(t, app, answer, func(restOutcome) {})
			outcome := restReply(t, reply)
			require.Equal(t, "proposed", outcome.Status, reply.toolReply)
			expect(t, apply(t, app, trip.leader, outcome.Adjustment.ID), http.StatusOK, "")
			after := planByID(t, app, trip.leader, openLive(t, app, trip.member).PlanID)
			require.Len(t, after.Days, 6)
			for _, day := range tc.kept {
				assert.Equal(t, before.Days[day-1].Items, after.Days[day-1].Items, "day %d is not planned again", day)
			}
			seen := map[string]bool{}
			for index, day := range after.Days {
				assert.Equal(t, index+1 == tc.bare, len(day.Items) == 0, "day %d", index+1)
				for _, stop := range day.Items {
					assert.False(t, seen[stop.PlaceID], "no place twice")
					seen[stop.PlaceID] = true
				}
			}
		})
	}
}
