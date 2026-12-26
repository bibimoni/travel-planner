package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type liveTrip struct {
	PlanID     string    `json:"plan_id"`
	Title      string    `json:"title"`
	Status     string    `json:"status"`
	ServerTime time.Time `json:"server_time"`
	Today      *int      `json:"today"`
	Days       []struct {
		Day   int        `json:"day"`
		Date  string     `json:"date"`
		Items []liveStop `json:"items"`
		Rest  bool       `json:"rest"`
		// Sunrise, Sunset and Holiday are only there for a day with stops.
		Sunrise string `json:"sunrise"`
		Sunset  string `json:"sunset"`
		Holiday string `json:"holiday"`
	} `json:"days"`
	Stays       []outlineStay     `json:"stays"`
	Transfers   []outlineTransfer `json:"transfers"`
	Dropped     []outlineTransfer `json:"dropped_transfers"`
	Settings    trackingSettings  `json:"settings"`
	Adjustments []adjustment      `json:"adjustments"`
	Warnings    []tripWarning     `json:"warnings"`
	LiveData    struct {
		Traffic   string     `json:"traffic"`
		Weather   string     `json:"weather"`
		CheckedAt *time.Time `json:"checked_at"`
		Credits   []struct {
			Source string `json:"source"`
			URL    string `json:"url"`
		} `json:"credits"`
	} `json:"live_data"`
}

type tripWarning struct {
	ID       string        `json:"id"`
	PlanID   string        `json:"plan_id"`
	Urgent   bool          `json:"urgent"`
	Problems []liveProblem `json:"problems"`
}

type liveProblem struct {
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Urgent  bool   `json:"urgent"`
	Source  string `json:"source"`
	Day     int    `json:"day"`
	Seq     int    `json:"seq"`
	PlaceID string `json:"place_id"`
	Options []struct {
		alternative
		TravelMode string `json:"travel_mode"`
	} `json:"options"`
}

type liveStop struct {
	Seq       int     `json:"seq"`
	PlaceID   string  `json:"place_id"`
	PlaceName string  `json:"place_name"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	Phone     string  `json:"phone"`
	ArriveAt  string  `json:"arrive_at"`
	DepartAt  string  `json:"depart_at"`
}

// finalizedPlan is a two-day lịch trình, both stops on its first day, starting this many days from today.
func finalizedPlan(t *testing.T, app *testApp, leader planUser, fromToday int) planEnvelope {
	t.Helper()
	plan := keptPlan(t, app, leader, "Phố cổ", fromToday)
	expect(t, finalize(t, app, leader, plan.Data.ID), http.StatusOK, "")
	return plan
}

func openLive(t *testing.T, app *testApp, who planUser) liveTrip {
	t.Helper()
	return read[liveTrip](t, expect(t, call(t, app, who.asFriend(), http.MethodGet, "/trips/"+who.tripID+"/live", nil), http.StatusOK, ""))
}

// assertOnlyForMembers checks that someone removed and an outsider learn nothing from a trip's route.
func assertOnlyForMembers(t *testing.T, app *testApp, leader, removed planUser, route string) {
	t.Helper()
	outsider := seedFriendUser(t, app, "run-outsider", "Nam")
	expect(t, call(t, app, leader.asFriend(), http.MethodDelete, "/trips/"+leader.tripID+"/members/"+removed.id, nil), http.StatusOK, "")
	for _, who := range []friendTestUser{removed.asFriend(), outsider} {
		reply := expect(t, call(t, app, who, http.MethodGet, "/trips/"+leader.tripID+route, nil), http.StatusNotFound, "TRIP_NOT_FOUND")
		assert.Empty(t, reply.Data)
	}
	expect(t, call(t, app, friendTestUser{}, http.MethodGet, "/trips/"+leader.tripID+route, nil), http.StatusUnauthorized, "UNAUTHENTICATED")
}

// breakStops makes reading any lịch trình fail, to play a storage error.
func breakStops(t *testing.T, app *testApp) {
	t.Helper()
	require.NoError(t, app.DB.Exec("ALTER TABLE itinerary_items RENAME TO itinerary_items_gone").Error)
}
