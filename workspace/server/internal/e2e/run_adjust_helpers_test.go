package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

type adjustmentStop struct {
	Day       int    `json:"day"`
	Seq       int    `json:"seq"`
	PlaceID   string `json:"place_id"`
	PlaceName string `json:"place_name"`
	ArriveAt  string `json:"arrive_at"`
	DepartAt  string `json:"depart_at"`
}

type adjustmentChange struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type alternative struct {
	Kind         string             `json:"kind"`
	Day          int                `json:"day"`
	Seq          int                `json:"seq"`
	PlaceID      string             `json:"place_id"`
	Revision     string             `json:"revision"`
	Summary      string             `json:"summary"`
	Changes      []adjustmentChange `json:"changes"`
	Stops        []adjustmentStop   `json:"stops"`
	CostDeltaVND int64              `json:"cost_delta_vnd"`
}

type alternatives struct {
	PlanID       string           `json:"plan_id"`
	Question     string           `json:"question"`
	Stops        []adjustmentStop `json:"stops"`
	Alternatives []alternative    `json:"alternatives"`
	Conflicts    []string         `json:"conflicts"`
}

type adjustment struct {
	ID        string             `json:"id"`
	Status    string             `json:"status"`
	Reason    string             `json:"reason"`
	Note      string             `json:"note"`
	Summary   string             `json:"summary"`
	Day       int                `json:"day"`
	Date      string             `json:"date"`
	Changes   []adjustmentChange `json:"changes"`
	Stops     []adjustmentStop   `json:"stops"`
	Posted    bool               `json:"posted"`
	AppliedAt string             `json:"applied_at"`
	Author    struct {
		UserID      string `json:"user_id"`
		DisplayName string `json:"display_name"`
	} `json:"author"`
	AppliedBy *struct {
		UserID string `json:"user_id"`
	} `json:"applied_by"`
}

// running is a chuyến đi on its first day, at 07:00 in Vietnam unless the test moves the clock.
//
// Its lịch trình is Hồ (08:15-09:15), Chùa (09:30-10:30) and Đền (10:45-11:45), 334 m apart on one street, about
// five minutes each. Quán is the only other place near enough to replace a stop: 111 m from Chùa, 45 minutes.
type running struct {
	leader, member planUser
	planID         string
	place          map[string]string
	room           string
	told           int
}

func startRunning(t *testing.T, adjust ...func(*config.Config)) (*testApp, running) {
	t.Helper()
	app, _, trip := startRunningWithPoller(t, adjust...)
	return app, trip
}

func startRunningWithPoller(t *testing.T, adjust ...func(*config.Config)) (*testApp, *fakePoller, running) {
	t.Helper()
	app, poller, worker := newPlanApp(t, adjust...)
	leader := seedRequestUser(t, app, "adjust-leader", "Hà")
	trip := running{leader: leader, member: addTripMember(t, app, leader, "adjust-member", "Linh"), place: map[string]string{}}
	var ids []string
	require.NoError(t, app.DB.Raw("SELECT place_id FROM places WHERE is_base = false AND held_back = false AND operating_status = 'active' ORDER BY name LIMIT 4").Scan(&ids).Error)
	require.NoError(t, app.DB.Exec("UPDATE places SET location = ST_SetSRID(ST_MakePoint(107, 20), 4326)::geography WHERE is_base = false").Error)
	// The road job computes inside one điểm đến, so the four are all of the hotel's.
	require.NoError(t, app.DB.Exec("UPDATE places SET destination_id = (SELECT destination_id FROM places WHERE place_id = ?) WHERE place_id IN ?",
		hotelOf(t, app, "Hà Nội"), ids).Error)
	for i, place := range []struct {
		name string
		lat  float64
		stay int
	}{{"Hồ", 21.030, 60}, {"Chùa", 21.033, 60}, {"Đền", 21.036, 60}, {"Quán", 21.034, 45}} {
		trip.place[place.name] = ids[i]
		require.NoError(t, app.DB.Exec(`UPDATE places SET name = ?, cost = ?,
			location = ST_SetSRID(ST_MakePoint(105.85, ?), 4326)::geography WHERE place_id = ?`, place.name, (i+1)*10000, place.lat, ids[i]).Error)
		setPlaceHours(t, app, ids[i], [2]int{420, 1320})
		setPlaceVisitMinutes(t, app, ids[i], place.stay)
	}
	straightRoads(t, app)
	worker.answerFeasible(suggestedPlan{placeIDs: ids[:3], visitMin: 60})
	trip.planID = finalizedPlan(t, app, leader, 0).Data.ID
	trip.room = conversationOf(t, app, leader.tripID)
	trip.told = len(app.Matrix.Notices(trip.room))
	setClock(t, app, "07:00")
	return app, poller, trip
}

// setClock makes it this time in Vietnam on the first day of the chuyến đi, for following and adjusting it only.
func setClock(t *testing.T, app *testApp, hhmm string) {
	t.Helper()
	now, err := time.Parse(time.RFC3339, today(hhmm))
	require.NoError(t, err)
	app.now = now
}

func today(hhmm string) string { return tripDate(0) + "T" + hhmm + ":00+07:00" }

func previewStop(t *testing.T, app *testApp, who planUser, planID string, seq int) groupReply {
	t.Helper()
	return call(t, app, who.asFriend(), "QUERY", "/trips/"+who.tripID+"/adjustments/alternatives",
		map[string]any{"plan_id": planID, "day": 1, "seq": seq})
}

// offered previews one stop and returns the alternatives by kind.
func offered(t *testing.T, app *testApp, who planUser, planID string, seq int) map[string]alternative {
	t.Helper()
	found := map[string]alternative{}
	for _, option := range read[alternatives](t, expect(t, previewStop(t, app, who, planID, seq), http.StatusOK, "")).Alternatives {
		found[option.Kind] = option
	}
	return found
}

func send(t *testing.T, app *testApp, who planUser, planID string, option alternative, note string) groupReply {
	t.Helper()
	return call(t, app, who.asFriend(), http.MethodPost, "/trips/"+who.tripID+"/adjustments", map[string]any{
		"plan_id": planID, "kind": option.Kind, "day": option.Day, "seq": option.Seq, "place_id": option.PlaceID,
		"revision": option.Revision, "reason": "weather", "note": note})
}

// propose previews one stop of the lịch trình in force and sends the alternative of this kind.
func propose(t *testing.T, app *testApp, who planUser, seq int, kind string) adjustment {
	t.Helper()
	planID := openLive(t, app, who).PlanID
	option, ok := offered(t, app, who, planID, seq)[kind]
	require.True(t, ok, "no %s for stop %d", kind, seq)
	return read[adjustment](t, expect(t, send(t, app, who, planID, option, "Mình đau chân"), http.StatusCreated, ""))
}

// spoilAdjustments stores every written proposal in a way that cannot be read back, until the returned call.
func spoilAdjustments(t *testing.T, app *testApp, operation string) (stop func()) {
	t.Helper()
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION spoil_changes() RETURNS trigger AS $$
		BEGIN NEW.changes = '{}'; RETURN NEW; END $$ LANGUAGE plpgsql`).Error)
	require.NoError(t, app.DB.Exec("CREATE TRIGGER spoil_changes BEFORE "+operation+
		" ON adjustments FOR EACH ROW EXECUTE FUNCTION spoil_changes()").Error)
	return func() {
		t.Helper()
		require.NoError(t, app.DB.Exec("DROP TRIGGER spoil_changes ON adjustments").Error)
	}
}

func apply(t *testing.T, app *testApp, who planUser, adjustmentID string) groupReply {
	t.Helper()
	return call(t, app, who.asFriend(), http.MethodPost, "/trips/"+who.tripID+"/adjustments/"+adjustmentID+"/apply", nil)
}

// itinerary writes the first day in force as "place arrival-departure", in order.
func itinerary(t *testing.T, app *testApp, who planUser) []string {
	t.Helper()
	stops := []string{}
	for i, stop := range openLive(t, app, who).Days[0].Items {
		assert.Equal(t, i+1, stop.Seq)
		stops = append(stops, stop.PlaceName+" "+stop.ArriveAt[11:16]+"-"+stop.DepartAt[11:16])
	}
	return stops
}

func stopsOf(stops []adjustmentStop) []string {
	written := []string{}
	for _, stop := range stops {
		written = append(written, stop.PlaceName+" "+stop.ArriveAt[11:16]+"-"+stop.DepartAt[11:16])
	}
	return written
}

func statuses(t *testing.T, app *testApp, who planUser) map[string]string {
	t.Helper()
	found := map[string]string{}
	for _, proposal := range openLive(t, app, who).Adjustments {
		found[proposal.ID] = proposal.Status
	}
	return found
}

var original = []string{"Hồ 08:15-09:15", "Chùa 09:30-10:30", "Đền 10:45-11:45"}

// assertUntouched checks that the lịch trình in force is the one that was chốt and that the room heard nothing.
func assertUntouched(t *testing.T, app *testApp, trip running) {
	t.Helper()
	live := openLive(t, app, trip.leader)
	assert.Equal(t, trip.planID, live.PlanID)
	assert.Equal(t, original, itinerary(t, app, trip.leader))
	assert.Len(t, app.Matrix.Notices(trip.room), trip.told)
}
