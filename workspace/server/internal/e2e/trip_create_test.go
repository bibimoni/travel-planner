package e2e

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func create(t *testing.T, app *testApp, who friendTestUser, body map[string]any) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPost, "/trips", body)
}

func TestUC_05_0002_Basic_CreateThroughTheForm(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")

	trip := read[groupTrip](t, expect(t, create(t, app, me,
		map[string]any{"name": "Đà Lạt", "description": "3 ngày", "cover_url": nil, "invitee_ids": []string{},
			"start_date": "2027-01-10", "end_date": "2027-01-12"}), http.StatusCreated, ""))

	opened := openTrip(t, app, me, trip.ID)
	assert.Equal(t, "leader", opened.Role)
	assert.Len(t, opened.Members, 1)
	assert.Equal(t, "planning", opened.Status)
	assert.Equal(t, "2027-01-10", opened.StartDate)
	assert.Equal(t, "2027-01-12", opened.EndDate)
	assert.Equal(t, "2027-01-10", listTrips(t, app, me, nil)[0].StartDate)
}

// The description and the days are optional.
func TestUC_05_0002_Alternative_WithoutDescription(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")

	trip := createGroupTrip(t, app, me, "Đà Lạt")

	assert.Empty(t, trip.Description)
	assert.Empty(t, trip.StartDate)
}

func TestUC_05_0002_Alternative_InviteFromTheForm(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")
	friend := seedFriendUser(t, app, "friend", "Bình")

	trip := read[struct {
		ID          string      `json:"id"`
		Invitations groupInvite `json:"invitations"`
	}](t, expect(t, create(t, app, me, map[string]any{"name": "Đà Lạt", "invitee_ids": []string{friend.id, me.id}}), http.StatusCreated, ""))

	assert.Equal(t, []string{friend.id}, trip.Invitations.Invited)
	mine := read[[]groupInvite](t, call(t, app, friend, http.MethodGet, "/me/invitations", nil))
	require.Len(t, mine, 1)
	assert.Equal(t, trip.ID, mine[0].TripID)
	assert.Equal(t, int64(1), notificationCountOfType(t, app, friend.id, "trip_invite.received"))
}

func TestUC_05_0002_Alternative_ReinviteFromAPreviousTrip(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, previous := trio(t, app)
	next := createGroupTrip(t, app, leader, "Huế")

	picked := candidates(t, app, leader, next.ID, map[string]any{"source": "previous_trip", "trip_id": previous.ID})
	require.Len(t, picked.Candidates, 2)

	// The member is unticked; the old Phó nhóm joins as a Khách du lịch.
	joinTrip(t, app, leader, next.ID, deputy)
	assert.Equal(t, "member", openTrip(t, app, deputy, next.ID).Role)
	expect(t, call(t, app, member, http.MethodGet, "/trips/"+next.ID, nil), http.StatusNotFound, "TRIP_NOT_FOUND")
}

func TestUC_05_0002_Exception_BlankName(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")

	reply := expect(t, create(t, app, me, map[string]any{"name": "  "}), http.StatusUnprocessableEntity, "INVALID_INPUT")

	assert.Equal(t, "REQUIRED", reply.Errors["name"])
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM trips"))
}

func TestUC_05_0002_Exception_SaveFailsLeavesNothing(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")
	failWrites(t, app, "trips", "INSERT")

	expect(t, create(t, app, me, map[string]any{"name": "Huế"}), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM groups"))
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM conversations"))
}

func TestUC_05_0002_Extra_CreatorIsInTheConversationAtOnce(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")

	trip := createGroupTrip(t, app, me, "Đà Lạt")

	room := chatRoom(t, app, trip.ID)
	assert.Equal(t, "Đà Lạt", room.Name)
	assert.Equal(t, map[string]string{me.id: "An"}, room.Members)
}

func TestUC_05_0002_Extra_NoConversationNoTrip(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")
	matrixDown(app)

	reply, logs := callLogged(t, app, me, http.MethodPost, "/trips", map[string]any{"name": "Huế"})

	expect(t, reply, http.StatusServiceUnavailable, "UNAVAILABLE")
	assertMatrixFailureLogged(t, logs)
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM trips"))
}

func TestUC_05_0002_Extra_SaveFailsDeletesTheConversation(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")
	failWrites(t, app, "trips", "INSERT")

	expect(t, create(t, app, me, map[string]any{"name": "Huế"}), http.StatusInternalServerError, "INTERNAL_ERROR")
	assert.Zero(t, app.Matrix.RoomCount())

	matrixDown(app, "DeleteRoom")
	reply, logs := callLogged(t, app, me, http.MethodPost, "/trips", map[string]any{"name": "Huế"})
	expect(t, reply, http.StatusInternalServerError, "INTERNAL_ERROR")
	assert.Contains(t, logs, "forced write failure", "the storage error is the one reported")
	assertMatrixFailureLogged(t, logs)
}

// The trigger breaks reading a trip back from the moment its last row is written.
func TestUC_05_0002_Extra_AStoredTripNeverLosesItsConversation(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION break_reads() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN ALTER TABLE conversations RENAME COLUMN group_id TO broken; RETURN NULL; END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER break_reads AFTER INSERT ON group_members
		FOR EACH ROW EXECUTE FUNCTION break_reads()`).Error)

	expect(t, create(t, app, me, map[string]any{"name": "Huế"}), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.EqualValues(t, countRows(t, app, "SELECT count(*) FROM conversations"), app.Matrix.RoomCount())
}

func TestUC_05_0002_Extra_CallerLeavesOnceTheConversationExists(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")
	ctx, leave := context.WithCancel(t.Context())
	duringMatrixCall(app, "CreateRoom", func() error { leave(); return nil })

	reply, _ := callLoggedWith(ctx, t, app, me, http.MethodPost, "/trips", map[string]any{"name": "Huế"})

	trip := read[groupTrip](t, expect(t, reply, http.StatusCreated, ""))
	assert.Contains(t, chatRoom(t, app, trip.ID).Members, me.id)
}

func TestUC_05_0002_Extra_BadDaysCreateNothing(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")
	for _, c := range []struct{ start, end, field, rule string }{
		{"2027-01-10", "", "end_date", "REQUIRED"},
		{"", "2027-01-10", "start_date", "REQUIRED"},
		{"10/01/2027", "2027-01-12", "start_date", "INVALID_FORMAT"},
		{"2027-01-12", "2027-01-10", "end_date", "INVALID"},
	} {
		reply := expect(t, create(t, app, me, map[string]any{"name": "Huế", "start_date": c.start, "end_date": c.end}),
			http.StatusUnprocessableEntity, "INVALID_INPUT")
		assert.Equal(t, c.rule, reply.Errors[c.field], "%s..%s", c.start, c.end)
	}
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM trips"))
}

func TestUC_05_0002_Extra_UnknownInviteeCreatesNothing(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "form", "An")

	reply := expect(t, create(t, app, me, map[string]any{"name": "Huế", "invitee_ids": []string{"11111111-1111-1111-1111-111111111111"}}),
		http.StatusUnprocessableEntity, "INVALID_INPUT")

	assert.Equal(t, "INVALID", reply.Errors["invitee_ids"])
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM trips"))
}
