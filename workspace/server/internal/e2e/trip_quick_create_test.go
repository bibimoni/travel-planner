package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func quick(t *testing.T, app *testApp, who friendTestUser, body map[string]any) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPost, "/trips/quick", body)
}

func TestUC_05_0001_Basic_QuickCreate(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "quick", "An")

	trip := read[groupTrip](t, expect(t, quick(t, app, me, map[string]any{"prompt": "Đi Hội An cuối tuần"}), http.StatusCreated, ""))

	assert.Equal(t, "Đi Hội An cuối tuần", trip.Name)
	assert.Equal(t, "planning", trip.Status)
	assert.Equal(t, "leader", openTrip(t, app, me, trip.ID).Role)
}

func TestUC_05_0001_Extra_SameNameMakesANewTrip(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "quick", "An")
	existing := createGroupTrip(t, app, me, "Hội An")

	trip := read[groupTrip](t, expect(t, quick(t, app, me, map[string]any{"prompt": "hội an"}), http.StatusCreated, ""))

	assert.NotEqual(t, existing.ID, trip.ID)
}

// Naming the trip afterwards is UC-03-0001.
func TestUC_05_0001_Extra_NameItAfterwards(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "quick", "An")
	trip := read[groupTrip](t, quick(t, app, me, map[string]any{"prompt": "đi đâu đó"}))

	edited := read[groupTrip](t, expect(t, call(t, app, me, http.MethodPatch, "/trips/"+trip.ID,
		map[string]any{"name": "Huế"}), http.StatusOK, ""))

	assert.Equal(t, "Huế", edited.Name)
}

func TestUC_05_0001_Exception_BlankInput(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "quick", "An")

	reply := expect(t, quick(t, app, me, map[string]any{"prompt": "   "}), http.StatusUnprocessableEntity, "INVALID_INPUT")

	assert.Equal(t, "REQUIRED", reply.Errors["prompt"])
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM trips"))
}

func TestUC_05_0001_Exception_SaveFailsLeavesNothing(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "quick", "An")
	failWrites(t, app, "group_members", "INSERT")

	expect(t, quick(t, app, me, map[string]any{"prompt": "Huế"}), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.Zero(t, app.Matrix.RoomCount())

	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM trips"))
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM groups"))
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM conversations"))
}
