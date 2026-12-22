package e2e

import (
	"net/http"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// calendar is a downloaded file: its raw text, and its properties by name for the file and for each event.
type calendar struct {
	raw    string
	header map[string]string
	events []map[string]string
}

func download(t *testing.T, app *testApp, who planUser) calendar {
	t.Helper()
	reply := authorizedJSON(t, app, who.token, http.MethodGet, "/api/v1/trips/"+who.tripID+"/itinerary.ics", nil)
	require.Equal(t, http.StatusOK, reply.Code, reply.Body.String())
	assert.Equal(t, "text/calendar; charset=utf-8", reply.Header().Get("Content-Type"))
	assert.Equal(t, `attachment; filename="itinerary.ics"`, reply.Header().Get("Content-Disposition"))
	file := calendar{raw: reply.Body.String(), header: map[string]string{}}
	require.True(t, strings.HasSuffix(file.raw, "END:VCALENDAR\r\n"))
	properties := file.header
	for _, line := range strings.Split(strings.TrimSuffix(strings.ReplaceAll(file.raw, "\r\n ", ""), "\r\n"), "\r\n") {
		name, value, found := strings.Cut(line, ":")
		require.True(t, found, line)
		switch line {
		case "BEGIN:VEVENT":
			properties = map[string]string{}
		case "END:VEVENT":
			file.events = append(file.events, properties)
			properties = file.header
		default:
			assert.NotContains(t, properties, name, "each property appears once")
			properties[name] = value
		}
	}
	return file
}

func (c calendar) uids() (uids []string) {
	for _, event := range c.events {
		uids = append(uids, event["UID"])
	}
	return uids
}

func TestUC_08_0005_Basic_DownloadTheItinerary(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "ics-leader", "Hà")
	member := addTripMember(t, app, leader, "ics-member", "Linh")
	worker.answerFeasible()
	plan := finalizedPlan(t, app, leader, 10).Data
	first := plan.Days[0].Items[0]
	require.NoError(t, app.DB.Exec(`UPDATE places SET name = 'Chùa Một Cột',
		location = ST_SetSRID(ST_MakePoint(105.85, 21.03), 4326)::geography WHERE place_id = ?`, first.PlaceID).Error)

	file := download(t, app, member)

	assert.Equal(t, "2.0", file.header["VERSION"])
	assert.NotEmpty(t, file.header["PRODID"])
	assert.Equal(t, openTrip(t, app, leader.asFriend(), leader.tripID).Name, file.header["X-WR-CALNAME"])
	require.Len(t, file.events, 2, "one event for each stop")
	event := file.events[0]
	day := strings.ReplaceAll(tripDate(10), "-", "")
	assert.Equal(t, []string{"Chùa Một Cột", "Chùa Một Cột", "21.030000;105.850000", day + "T011500Z", day + "T021500Z"},
		[]string{event["SUMMARY"], event["LOCATION"], event["GEO"], event["DTSTART"], event["DTEND"]}, "08:15 to 09:15 in Vietnam")
	stamp, err := time.Parse("20060102T150405Z", event["DTSTAMP"])
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now(), stamp, time.Minute)
}

func TestUC_08_0005_Basic_TextOfAnyKindFitsTheFormat(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "ics-text", "Hà")
	worker.answerFeasible()
	plan := finalizedPlan(t, app, leader, 10).Data
	name := `Bún chả, "Đắc Kim"; phố \ Hàng Mành ` + strings.Repeat("Ở phố cổ 🍜 ", 12) + "END"
	require.NoError(t, app.DB.Exec("UPDATE places SET name = ? WHERE place_id = ?", name, plan.Days[0].Items[0].PlaceID).Error)
	require.NoError(t, app.DB.Exec("UPDATE trips SET name = ? WHERE trip_id = ?", "Hà Nội\r\nBEGIN:VEVENT\x07", leader.tripID).Error)

	file := download(t, app, leader)

	require.Len(t, file.events, 2)
	assert.Equal(t, `Bún chả\, "Đắc Kim"\; phố \\ Hàng Mành `+strings.Repeat("Ở phố cổ 🍜 ", 12)+"END", file.events[0]["SUMMARY"])
	assert.Equal(t, `Hà Nội\nBEGIN:VEVENT`, file.header["X-WR-CALNAME"])
	for _, line := range strings.Split(file.raw, "\r\n") {
		assert.LessOrEqual(t, len(line), 75, "octets, not letters")
		assert.True(t, utf8.ValidString(line), "a letter is never cut in two: %q", line)
		assert.NotContains(t, line, "\n")
	}
}

func TestUC_08_0005_Alternative_AnotherImportUpdatesTheEvents(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "ics-again", "Hà")
	member := addTripMember(t, app, leader, "ics-again-2", "Linh")
	other := seedRequestUser(t, app, "ics-again-3", "Mai")
	worker.answerFeasible()
	plan := finalizedPlan(t, app, leader, 10).Data
	finalizedPlan(t, app, other, 10)
	before := download(t, app, member)

	// An applied đề xuất điều chỉnh is a copy with its own id, whose stops moved: play it with SQL until that exists.
	copied := keptPlan(t, app, leader, "Bản mới", 10).Data
	require.NoError(t, app.DB.Exec("UPDATE itinerary_items SET seq_no = seq_no + 10, arrive_at = arrive_at + interval '1 hour', depart_at = depart_at + interval '1 hour' WHERE itinerary_id = ?", copied.ID).Error)
	require.NoError(t, app.DB.Exec("UPDATE trips SET schedule_id = ? WHERE trip_id = ?", copied.ID, leader.tripID).Error)
	after := download(t, app, leader)

	require.NotEqual(t, plan.ID, copied.ID)
	assert.Equal(t, before.uids(), after.uids(), "the same stops for every member and every version")
	assert.NotEqual(t, before.events[0]["DTSTART"], after.events[0]["DTSTART"])
	assert.NotEqual(t, before.uids()[0], before.uids()[1])
	assert.NotContains(t, download(t, app, other).uids(), before.uids()[0], "another chuyến đi to the same place is another event")
}

func TestUC_08_0005_Alternative_AStopNoLongerVisitedIsCancelled(t *testing.T) {
	app, trip := startRunning(t)
	before := download(t, app, trip.member)
	written := func() (events []string) {
		for _, event := range download(t, app, trip.member).events {
			events = append(events, strings.TrimSpace(event["SUMMARY"]+" "+event["SEQUENCE"]+" "+event["STATUS"]))
		}
		return events
	}
	assert.Equal(t, []string{"Hồ 0", "Chùa 0", "Đền 0"}, written())

	expect(t, apply(t, app, trip.leader, propose(t, app, trip.member, 2, "drop").ID), http.StatusOK, "")

	assert.Equal(t, []string{"Hồ 1", "Đền 1", "Chùa 1 CANCELLED"}, written(), "importing it removes Chùa")
	cancelled := download(t, app, trip.member).events[2]
	assert.Equal(t, before.events[1]["UID"], cancelled["UID"])
	assert.Equal(t, before.events[1]["DTSTART"], cancelled["DTSTART"])

	// The farthest place that can replace Đền is Chùa, so that one comes back.
	expect(t, apply(t, app, trip.leader, propose(t, app, trip.member, 2, "replace").ID), http.StatusOK, "")

	assert.Equal(t, []string{"Hồ 2", "Chùa 2", "Đền 2 CANCELLED"}, written())
}

func TestUC_08_0005_Alternative_APlaceVisitedTwiceForNoTime(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "ics-twice", "Hà")
	worker.answerFeasible()
	plan := finalizedPlan(t, app, leader, 10).Data
	require.NoError(t, app.DB.Exec("UPDATE itinerary_items SET place_id = ?, depart_at = arrive_at WHERE itinerary_id = ?",
		plan.Days[0].Items[0].PlaceID, plan.ID).Error)

	file := download(t, app, leader)

	require.Len(t, file.events, 2)
	assert.NotEqual(t, file.uids()[0], file.uids()[1])
	assert.NotContains(t, file.events[0], "DTEND", "an event cannot end when it starts")
}

func TestUC_08_0005_Exception_NoHalfWrittenFile(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "ics-fails", "Hà")
	worker.answerFeasible()
	finalizedPlan(t, app, leader, 10)
	breakStops(t, app)

	reply := authorizedJSON(t, app, leader.token, http.MethodGet, "/api/v1/trips/"+leader.tripID+"/itinerary.ics", nil)

	assert.Equal(t, http.StatusInternalServerError, reply.Code)
	assert.Equal(t, "INTERNAL_ERROR", decodeAuthResponse(t, reply).Code)
	assert.Empty(t, reply.Header().Get("Content-Disposition"))
	assert.NotContains(t, reply.Body.String(), "VCALENDAR")
}

func TestUC_08_0005_Extra_OnlyAnItineraryInForceAndOnlyForMembers(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "ics-private", "Hà")
	member := addTripMember(t, app, leader, "ics-private-2", "Linh")
	worker.answerFeasible()
	expect(t, call(t, app, leader.asFriend(), http.MethodGet, "/trips/"+leader.tripID+"/itinerary.ics", nil), http.StatusConflict, "NO_ITINERARY")
	finalizedPlan(t, app, leader, 0)

	assertOnlyForMembers(t, app, leader, member, "/itinerary.ics")

	endTrip(t, app, leader.asFriend(), leader.tripID)
	assert.Len(t, download(t, app, leader).events, 2, "an ended chuyến đi can still be exported")
}
