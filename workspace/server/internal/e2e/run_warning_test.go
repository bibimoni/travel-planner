package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

// fakeSource is TomTom or Open-Meteo on this machine; it keeps every address it was asked for.
type fakeSource struct {
	*httptest.Server
	mu    sync.Mutex
	asked []*url.URL
}

func startSource(t *testing.T, answer http.HandlerFunc) *fakeSource {
	t.Helper()
	source := &fakeSource{}
	source.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		source.mu.Lock()
		source.asked = append(source.asked, r.URL)
		source.mu.Unlock()
		answer(w, r)
	}))
	t.Cleanup(source.Close)
	return source
}

func (s *fakeSource) calls() []*url.URL {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*url.URL{}, s.asked...)
}

// slowRoads is a TomTom for which every chặng takes this long.
func slowRoads(t *testing.T, minutes int) (*fakeSource, func(*config.Config)) {
	t.Helper()
	source := startSource(t, func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"routes": []any{map[string]any{"summary": map[string]any{"travelTimeInSeconds": minutes * 60}}}})
	})
	return source, func(cfg *config.Config) {
		cfg.Live.Traffic.BaseURL, cfg.Live.Traffic.APIKey = source.URL, "secret-key"
	}
}

// forecast is an Open-Meteo for today and tomorrow in Vietnam: calm, except for the hours, counted from midnight today, in codes.
func forecast(t *testing.T, codes map[int]int) (*fakeSource, func(*config.Config)) {
	t.Helper()
	midnight, err := time.Parse(time.RFC3339, today("00:00"))
	require.NoError(t, err)
	source := startSource(t, func(w http.ResponseWriter, _ *http.Request) {
		times, zeros, weather := []int64{}, []float64{}, []int{}
		for hour := range 48 {
			times, zeros, weather = append(times, midnight.Add(time.Duration(hour)*time.Hour).Unix()), append(zeros, 0), append(weather, codes[hour])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"hourly": map[string]any{"time": times, "precipitation": zeros,
			"precipitation_probability": zeros, "wind_gusts_10m": zeros, "weather_code": weather}})
	})
	return source, func(cfg *config.Config) { cfg.Live.Weather.BaseURL = source.URL }
}

// startWatched is the running trip of startRunning by car from a hotel 334 m before Hồ, with Chùa in a park and museums elsewhere.
func startWatched(t *testing.T, adjust ...func(*config.Config)) (*testApp, running) {
	t.Helper()
	app, trip := startRunning(t, adjust...)
	require.NoError(t, app.DB.Exec("UPDATE itinerary_items SET travel_mode = 'car', travel_minutes = 2, travel_km = 0.4, fare_low = 0, fare_high = 0 WHERE itinerary_id = ?", trip.planID).Error)
	require.NoError(t, app.DB.Exec(`UPDATE places SET location = ST_SetSRID(ST_MakePoint(105.85, 21.027), 4326)::geography WHERE is_base`).Error)
	straightRoads(t, app)
	require.NoError(t, app.DB.Exec(`INSERT INTO itinerary_returns (itinerary_id, day_no, base_place_id, travel_mode, travel_minutes, travel_km, fare_low, fare_high)
		VALUES (?, 1, ?, 'car', 4, 1, 0, 0)`, trip.planID, hotelOf(t, app, "Hà Nội")).Error)
	require.NoError(t, app.DB.Exec("UPDATE places SET category = 'history', osm_tags = '{\"tourism\": \"museum\"}'").Error)
	require.NoError(t, app.DB.Exec("UPDATE places SET category = 'leisure', osm_tags = '{\"leisure\": \"park\"}' WHERE place_id = ?", trip.place["Chùa"]).Error)
	return app, trip
}

// watchAt lets the watcher look at this time in Vietnam on the first day.
func watchAt(t *testing.T, app *testApp, hhmm string) {
	t.Helper()
	setClock(t, app, hhmm)
	require.NoError(t, app.TripWatcher.Step(t.Context(), app.now))
}

func (trip running) heard(app *testApp) []string { return app.Matrix.Notices(trip.room)[trip.told:] }

func requirePlace(t *testing.T, app *testApp, trip running, place string) {
	t.Helper()
	require.NoError(t, app.DB.Exec(`UPDATE itinerary_plans SET input_snapshot = jsonb_set(input_snapshot, '{provenance,must_visit}', jsonb_build_array(CAST(? AS text)))
		WHERE itinerary_id = ?`, trip.place[place], trip.planID).Error)
}

func TestUC_08_0001_Extra_SlowRoadWarnsOnceWithOptions(t *testing.T) {
	source, slow := slowRoads(t, 50)
	app, trip := startWatched(t, slow)

	watchAt(t, app, "08:30")
	assert.Empty(t, source.calls(), "the chặng at 09:15 is not asked about 45 minutes ahead")
	watchAt(t, app, "09:00")
	watchAt(t, app, "09:05")
	watchAt(t, app, "09:35")

	require.Len(t, source.calls(), 1, "each chặng is asked once")
	asked := source.calls()[0]
	assert.Equal(t, "/routing/1/calculateRoute/21.030000,105.850000:21.033000,105.850000/json", asked.Path)
	query := asked.Query()
	assert.Equal(t, today("09:15"), query.Get("departAt"))
	assert.Equal(t, "car", query.Get("travelMode"))
	assert.Len(t, query, 5, "only the ends, the time and how to answer leave the app: %v", query)

	setClock(t, app, "09:20")
	live := openLive(t, app, trip.member)
	require.Len(t, live.Warnings, 1)
	require.Len(t, live.Warnings[0].Problems, 1)
	problem := live.Warnings[0].Problems[0]
	assert.Equal(t, []any{"late", "traffic", 1, 2, trip.place["Chùa"], false}, []any{problem.Kind, problem.Source, problem.Day, problem.Seq, problem.PlaceID, problem.Urgent})
	assert.Contains(t, problem.Text, "Chùa (09:30")
	assert.Equal(t, "live", live.LiveData.Traffic)
	assert.Len(t, live.LiveData.Credits, 2)
	kinds := map[string]alternative{}
	for _, option := range problem.Options {
		kinds[option.Kind] = option.alternative
	}
	for _, kind := range []string{"later", "drop", "replace"} {
		assert.Contains(t, kinds, kind)
	}
	for _, who := range []planUser{trip.leader, trip.member} {
		assert.Equal(t, int64(1), notificationCountOfType(t, app, who.id, "trip.warning"))
	}
	require.Len(t, trip.heard(app), 1)
	assert.Contains(t, trip.heard(app)[0], "Lịch trình chưa thay đổi")
	assert.Contains(t, trip.heard(app)[0], "TomTom")
	assert.Equal(t, trip.planID, live.PlanID)
	assert.Equal(t, original, itinerary(t, app, trip.leader), "nothing changes by itself")
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM adjustments"))

	proposal := read[adjustment](t, expect(t, send(t, app, trip.member, live.Warnings[0].PlanID, kinds["drop"], ""), http.StatusCreated, ""))
	assert.Len(t, openLive(t, app, trip.member).Warnings, 1, "a đề xuất alone solves nothing")
	expect(t, apply(t, app, trip.leader, proposal.ID), http.StatusOK, "")
	assert.Empty(t, openLive(t, app, trip.member).Warnings, "the stop is gone, and the problem with it")

	assertOnlyForMembers(t, app, trip.leader, trip.member, "/live")
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM notifications WHERE type = 'trip.warning' AND user_id NOT IN (?, ?)", trip.leader.id, trip.member.id))
}

func TestUC_08_0001_Extra_StormWarnsOnceWithDryOptions(t *testing.T) {
	source, storm := forecast(t, map[int]int{10: 95, 11: 95})
	app, trip := startWatched(t, storm)

	watchAt(t, app, "07:00")
	watchAt(t, app, "07:30")
	watchAt(t, app, "08:00")

	require.Len(t, source.calls(), 1, "the forecast is kept for an hour")
	query := source.calls()[0].Query()
	assert.Equal(t, []string{"21.00", "105.80"}, []string{query.Get("latitude"), query.Get("longitude")}, "only a rounded position leaves the app")
	live := openLive(t, app, trip.member)
	require.Len(t, live.Warnings, 1)
	require.Len(t, live.Warnings[0].Problems, 1, "Hồ and Đền are indoors")
	problem := live.Warnings[0].Problems[0]
	assert.Equal(t, []any{"storm", "weather", trip.place["Chùa"]}, []any{problem.Kind, problem.Source, problem.PlaceID})
	assert.Equal(t, "available", live.LiveData.Weather)
	kinds := []string{}
	for _, option := range problem.Options {
		kinds = append(kinds, option.Kind)
	}
	assert.ElementsMatch(t, []string{"drop", "replace"}, kinds, "half an hour later it still storms")
	require.Len(t, trip.heard(app), 1)
	assert.Contains(t, trip.heard(app)[0], "https://open-meteo.com/")
	assert.Equal(t, original, itinerary(t, app, trip.leader))
}

func TestUC_08_0001_Extra_StormIsToldTheEveningBefore(t *testing.T) {
	_, storm := forecast(t, map[int]int{34: 95})
	app, trip := startWatched(t, storm)
	require.NoError(t, app.DB.Exec(`UPDATE itinerary_items SET day_no = 2, seq_no = 1, arrive_at = arrive_at + interval '1 day', depart_at = depart_at + interval '1 day'
		WHERE place_id = ? AND itinerary_id = ?`, trip.place["Chùa"], trip.planID).Error)

	watchAt(t, app, "17:30")
	assert.Empty(t, trip.heard(app))
	watchAt(t, app, "18:00")

	require.Len(t, trip.heard(app), 1)
	assert.Equal(t, 2, openLive(t, app, trip.member).Warnings[0].Problems[0].Day)
}

func TestUC_08_0001_Extra_TripGoesOnWithoutLiveSources(t *testing.T) {
	garbage := func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"routes": [{"summary": {}}]}`)) }
	hanging := func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }
	for name, tc := range map[string]struct {
		answer http.HandlerFunc
		key    string
		calls  int
		limit  int
	}{
		"off": {garbage, "", 0, 10}, "wrong": {garbage, "secret-key", 3, 10}, "slow": {hanging, "secret-key", 3, 10}, "over the limit": {garbage, "secret-key", 1, 1},
	} {
		t.Run(name, func(t *testing.T) {
			traffic := startSource(t, tc.answer)
			weather := startSource(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) })
			app, trip := startWatched(t, func(cfg *config.Config) {
				cfg.Live.Traffic.BaseURL, cfg.Live.Traffic.APIKey, cfg.Live.Traffic.MaxCalls, cfg.Live.Traffic.Timeout = traffic.URL, tc.key, tc.limit, 50*time.Millisecond
				cfg.Live.Weather.BaseURL = weather.URL
			})
			assert.Nil(t, openLive(t, app, trip.member).LiveData.CheckedAt)

			for _, at := range []string{"08:00", "09:00", "10:20"} {
				watchAt(t, app, at)
			}

			assert.Len(t, traffic.calls(), tc.calls)
			assert.Len(t, weather.calls(), 1, "a failing source is left alone for a while")
			live := openLive(t, app, trip.member)
			assert.Equal(t, []string{"estimate", "unavailable"}, []string{live.LiveData.Traffic, live.LiveData.Weather})
			assert.NotNil(t, live.LiveData.CheckedAt)
			assert.Empty(t, live.Warnings)
			assertUntouched(t, app, trip)
			propose(t, app, trip.member, 3, "drop")
		})
	}
}

func TestUC_08_0001_Extra_TwoReplicasWarnOnce(t *testing.T) {
	_, slow := slowRoads(t, 50)
	_, storm := forecast(t, map[int]int{10: 95, 11: 95})
	first, trip := startWatched(t, slow, storm)
	second, err := app.New(first.config, first.DB, first.Redis, app.Options{Mailer: first.Mailer, ObjectStore: first.Objects, Matrix: first.Matrix, Lifetime: first.ctx})
	require.NoError(t, err)
	t.Cleanup(second.Auth.Close)
	setClock(t, first, "09:00")

	var together sync.WaitGroup
	for _, watcher := range []*usecase.TripWatcher{first.TripWatcher, second.TripWatcher} {
		together.Go(func() {
			for range 3 {
				assert.NoError(t, watcher.Step(t.Context(), first.now))
			}
		})
	}
	together.Wait()

	keys := countRows(t, first, "SELECT count(DISTINCT problem ->> 'key') FROM trip_warnings, jsonb_array_elements(problems) AS problem")
	assert.Equal(t, int64(2), keys)
	assert.Equal(t, keys, countRows(t, first, "SELECT count(*) FROM trip_warnings, jsonb_array_elements(problems) AS problem"), "each problem is told once")
	stored := countRows(t, first, "SELECT count(*) FROM trip_warnings")
	assert.Len(t, trip.heard(first), int(stored))
	assert.Equal(t, stored, notificationCountOfType(t, first, trip.member.id, "trip.warning"))
}

func TestUC_08_0001_Extra_AtMostTwoSmallWarningsADay(t *testing.T) {
	for name, required := range map[string]bool{"a third small one is left out": false, "a required place is always told": true} {
		t.Run(name, func(t *testing.T) {
			_, slow := slowRoads(t, 50)
			app, trip := startWatched(t, slow)

			watchAt(t, app, "07:55")
			watchAt(t, app, "09:00")
			require.Len(t, trip.heard(app), 2)
			if required {
				requirePlace(t, app, trip, "Đền")
			}
			watchAt(t, app, "10:15")

			if !required {
				assert.Len(t, trip.heard(app), 2)
				return
			}
			require.Len(t, trip.heard(app), 3)
			assert.True(t, openLive(t, app, trip.member).Warnings[0].Urgent)
		})
	}
}

func TestUC_08_0001_Extra_StopThatClosedOrHolidayWarns(t *testing.T) {
	app, trip := startWatched(t, func(cfg *config.Config) {
		cfg.Trips.Warnings.Holidays = []config.Holidays{{Name: "Tết Nguyên đán", From: tripDate(0), To: tripDate(3), Source: "test"}}
	})
	setPlaceHours(t, app, trip.place["Đền"], [2]int{840, 1080})

	watchAt(t, app, "07:00")
	watchAt(t, app, "07:30")

	live := openLive(t, app, trip.member)
	require.Len(t, live.Warnings, 1, "one look, one message")
	kinds := []string{}
	for _, problem := range live.Warnings[0].Problems {
		kinds = append(kinds, problem.Kind+" "+problem.Source)
	}
	assert.Equal(t, []string{"unfit ", "holiday "}, kinds)
	assert.Contains(t, live.Warnings[0].Problems[0].Text, "Đền không mở cửa")
	assert.Equal(t, "Tết Nguyên đán", live.Days[0].Holiday)
	assert.Less(t, live.Days[0].Sunrise, live.Days[0].Sunset)
	assert.Len(t, trip.heard(app), 1)
}

func TestUC_08_0001_Extra_BookingAtRiskIsUrgent(t *testing.T) {
	_, slow := slowRoads(t, 480)
	app, trip := runLongTrip(t, threeCities(t), slow)
	require.NoError(t, app.DB.Exec("UPDATE itinerary_returns SET travel_mode = 'car', travel_minutes = 2, travel_km = 0.4, fare_low = 0, fare_high = 0 WHERE itinerary_id = ?", trip.planID).Error)
	var leaves time.Time
	require.NoError(t, app.DB.Raw("SELECT max(depart_at) FROM itinerary_items WHERE itinerary_id = ? AND day_no = 2", trip.planID).Scan(&leaves).Error)
	app.now = leaves.Add(-5 * time.Minute)

	require.NoError(t, app.TripWatcher.Step(t.Context(), app.now))

	live := openLive(t, app, trip.member)
	require.Len(t, live.Warnings, 1)
	assert.True(t, live.Warnings[0].Urgent)
	assert.Equal(t, "booking", live.Warnings[0].Problems[0].Kind)
	assert.Contains(t, live.Warnings[0].Problems[0].Text, "VN 181 lúc 18:00")
}

func TestUC_08_0001_Extra_WarningIsPostedOnceTheChatIsBack(t *testing.T) {
	_, slow := slowRoads(t, 50)
	app, trip := startWatched(t, slow, func(cfg *config.Config) { cfg.Trips.Warnings.DeliveryLease = time.Millisecond })
	matrixDown(app)
	setClock(t, app, "09:00")
	assert.Error(t, app.TripWatcher.Step(t.Context(), app.now))
	assert.Empty(t, trip.heard(app))

	app.Matrix.FailWhen(nil)
	watchAt(t, app, "09:05")
	watchAt(t, app, "09:10")

	var id string
	require.NoError(t, app.DB.Raw("SELECT warning_id FROM trip_warnings").Scan(&id).Error)
	require.NoError(t, app.DB.Exec("UPDATE trip_warnings SET posted_at = NULL, sending_until = NULL").Error)
	stale := model.Warning{ID: id}
	mine, err := repository.NewWarningRepository(app.DB).Lease(t.Context(), &stale, time.Millisecond)
	require.NoError(t, err)
	assert.True(t, mine)
	assert.NotNil(t, stale.NotifiedAt, "a replica with an older reading does not notify again")
	require.Len(t, trip.heard(app), 1)
	assert.True(t, strings.HasPrefix(trip.heard(app)[0], "Cảnh báo hành trình"))
	assert.Equal(t, int64(1), notificationCountOfType(t, app, trip.member.id, "trip.warning"))
}

// optionKinds are the options of a problem as "kind mode".
func optionKinds(problem liveProblem) (kinds []string) {
	for _, option := range problem.Options {
		kinds = append(kinds, strings.TrimSpace(fmt.Sprintf("%s %s", option.Kind, option.TravelMode)))
	}
	return kinds
}

func TestUC_08_0001_Extra_OptionsKeepTheSlowRoadInMind(t *testing.T) {
	_, slow := slowRoads(t, 120)
	app, trip := startWatched(t, slow)

	watchAt(t, app, "09:00")

	kinds := optionKinds(openLive(t, app, trip.member).Warnings[0].Problems[0])
	assert.Contains(t, kinds, "drop")
	assert.NotContains(t, kinds, "later", "half an hour does not make up for two hours")
	assert.NotContains(t, kinds, "travel taxi", "a taxi is on the same slow road")
}

// wayBackSlow looks at the trip of three cities five minutes before the last stop of day 2 is left, with an 8 hour road.
func wayBackSlow(t *testing.T) (*testApp, tired) {
	t.Helper()
	_, slow := slowRoads(t, 480)
	app, trip := runLongTrip(t, threeCities(t), slow)
	require.NoError(t, app.DB.Exec("UPDATE itinerary_returns SET travel_mode = 'car', travel_minutes = 2, travel_km = 0.4, fare_low = 0, fare_high = 0 WHERE itinerary_id = ?", trip.planID).Error)
	var leaves time.Time
	require.NoError(t, app.DB.Raw("SELECT max(depart_at) FROM itinerary_items WHERE itinerary_id = ? AND day_no = 2", trip.planID).Scan(&leaves).Error)
	app.now = leaves.Add(-5 * time.Minute)
	return app, trip
}

func TestUC_08_0001_Extra_SlowWayBackIsChangedItself(t *testing.T) {
	app, trip := wayBackSlow(t)

	require.NoError(t, app.TripWatcher.Step(t.Context(), app.now))

	problem := openLive(t, app, trip.member).Warnings[0].Problems[0]
	require.NotEmpty(t, problem.Options)
	for _, option := range problem.Options {
		assert.Equal(t, []any{"travel", problem.Seq + 1}, []any{option.Kind, option.Seq}, "only another way back avoids the slow road: %v", option)
		assert.NotContains(t, []string{"car", "taxi"}, option.TravelMode)
	}
}

func TestUC_08_0001_Extra_WarningSaysWhenNothingHelps(t *testing.T) {
	app, trip := wayBackSlow(t)
	require.NoError(t, app.DB.Exec(`UPDATE places SET location = ST_SetSRID(ST_MakePoint(ST_X(location::geometry) + 1, ST_Y(location::geometry)), 4326)::geography WHERE is_base`).Error)
	straightRoads(t, app)

	require.NoError(t, app.TripWatcher.Step(t.Context(), app.now))

	problem := openLive(t, app, trip.member).Warnings[0].Problems[0]
	assert.Empty(t, problem.Options)
	assert.Contains(t, problem.Text, "Chưa có cách đổi nào giúp được")
}

func TestUC_08_0001_Extra_RiskThatStaysIsShownAfterAChange(t *testing.T) {
	for name, required := range map[string]bool{"a required place is told again": true, "a small one once": false} {
		t.Run(name, func(t *testing.T) {
			_, storm := forecast(t, map[int]int{9: 95, 10: 95, 11: 95, 12: 95, 13: 95})
			app, trip := startWatched(t, storm)
			if required {
				requirePlace(t, app, trip, "Chùa")
			}
			told := func() int64 { return notificationCountOfType(t, app, trip.member.id, "trip.warning") }
			watchAt(t, app, "07:00")
			require.Equal(t, int64(1), told())

			// moved puts the rest of the day half an hour later, then lets the watcher look.
			moved := func(at string) {
				setClock(t, app, at)
				p := propose(t, app, trip.member, 1, "later")
				expect(t, apply(t, app, trip.leader, p.ID), http.StatusOK, "")
				watchAt(t, app, at)
				var shown []liveProblem
				for _, warning := range openLive(t, app, trip.member).Warnings {
					shown = append(shown, warning.Problems...)
				}
				require.Len(t, shown, 1, "it still storms at %s, one risk shown once", at)
				assert.Equal(t, "storm", shown[0].Kind)
				assert.NotEmpty(t, shown[0].Options, "options of the lịch trình in force")
			}
			after := int64(1)
			if required {
				after = 2
			}
			moved("07:40")
			assert.Equal(t, after, told())
			moved("07:45")
			moved("07:50")
			assert.Equal(t, after, told(), "changes in a row do not flood the nhóm")
		})
	}
}

func TestUC_08_0001_Extra_FailedLookAsksAboutTheRoadAgain(t *testing.T) {
	source, slow := slowRoads(t, 50)
	app, trip := startWatched(t, slow)
	require.NoError(t, app.DB.Exec("ALTER TABLE trip_warnings RENAME TO trip_warnings_away").Error)
	setClock(t, app, "09:00")
	assert.Error(t, app.TripWatcher.Step(t.Context(), app.now))
	require.NoError(t, app.DB.Exec("ALTER TABLE trip_warnings_away RENAME TO trip_warnings").Error)

	watchAt(t, app, "09:05")

	assert.Len(t, source.calls(), 2)
	require.Len(t, trip.heard(app), 1)
}

func TestUC_08_0001_Extra_SolvedRiskIsGoneAfterALookAtTheNewSchedule(t *testing.T) {
	codes := map[int]int{9: 95, 10: 95, 11: 95, 12: 95, 13: 95}
	_, storm := forecast(t, codes)
	// The forecast is asked again at every look.
	app, trip := startWatched(t, storm, func(cfg *config.Config) { cfg.Live.Weather.CacheTTL = time.Millisecond })
	watchAt(t, app, "07:00")
	shown := func() int { return len(openLive(t, app, trip.member).Warnings) }
	require.Equal(t, 1, shown())

	// A change after the stop outdoors leaves it where it was, and the storm passes.
	setClock(t, app, "07:40")
	p := propose(t, app, trip.member, 3, "later")
	expect(t, apply(t, app, trip.leader, p.ID), http.StatusOK, "")
	clear(codes)
	assert.Equal(t, 1, shown(), "nobody has looked at the new lịch trình yet")
	watchAt(t, app, "07:40")
	assert.Zero(t, shown())
	assert.Equal(t, int64(1), notificationCountOfType(t, app, trip.member.id, "trip.warning"))
}
