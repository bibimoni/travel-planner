package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type groupCandidates struct {
	Candidates []struct {
		UserID string `json:"user_id"`
		Status string `json:"status"`
	} `json:"candidates"`
	SuggestLink bool `json:"suggest_link"`
}

func candidates(t *testing.T, app *testApp, who friendTestUser, tripID string, body map[string]any) groupCandidates {
	t.Helper()
	return read[groupCandidates](t, expect(t, call(t, app, who, "QUERY", "/trips/"+tripID+"/invite-candidates", body), http.StatusOK, ""))
}

// ownTrip is a fresh trip with only its Trưởng nhóm.
func ownTrip(t *testing.T, app *testApp) (friendTestUser, groupTrip) {
	t.Helper()
	leader := seedFriendUser(t, app, "leader", "An")
	return leader, createGroupTrip(t, app, leader, "Huế")
}

func TestUC_04_0001_Basic_InviteByEmail(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	a, b := seedFriendUser(t, app, "guest-a", "Bình"), seedFriendUser(t, app, "guest-b", "Chi")

	require.Len(t, candidates(t, app, leader, trip.ID, map[string]any{"source": "search", "q": a.email}).Candidates, 1)
	sent := read[groupInvite](t, expect(t, inviteTo(t, app, leader, trip.ID, a, b), http.StatusCreated, ""))

	assert.ElementsMatch(t, []string{a.id, b.id}, sent.Invited)
	assert.Len(t, sent.InviteIDs, 2, "each person has a lời mời of their own")
	assert.Equal(t, int64(2), countRows(t, app, "SELECT count(*) FROM invitations"))
	assert.Equal(t, int64(1), notificationCountOfType(t, app, b.id, "trip_invite.received"))
	emails, err := app.EmailQueue.Dequeue(app.ctx, 10)
	require.NoError(t, err)
	assert.Len(t, emails, 2)
}

// 4.1: the inviter picks another deadline; a passed or too distant one sends nothing.
func TestUC_04_0001_Alternative_ChosenExpiry(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	guest := seedFriendUser(t, app, "guest", "Bình")
	send := func(expiresAt time.Time) groupReply {
		return call(t, app, leader, http.MethodPost, "/trips/"+trip.ID+"/invitations",
			map[string]any{"user_ids": []string{guest.id}, "expires_at": expiresAt})
	}

	for _, refused := range []time.Time{time.Now().Add(-time.Minute), time.Now().Add(31 * 24 * time.Hour)} {
		reply := expect(t, send(refused), http.StatusUnprocessableEntity, "INVALID_INPUT")
		assert.Equal(t, "INVALID", reply.Errors["expires_at"])
	}
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM invitations"))

	chosen := time.Now().Add(48 * time.Hour).Truncate(time.Second)
	expect(t, send(chosen), http.StatusCreated, "")

	open := openInvitations(t, app, leader, trip.ID)
	require.Len(t, open, 1)
	assert.WithinDuration(t, chosen, open[0].ExpiresAt, time.Second)
}

func TestUC_04_0001_Alternative_FromAPreviousTrip(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, previous := trio(t, app)
	next := createGroupTrip(t, app, leader, "Huế")

	assert.Len(t, candidates(t, app, leader, next.ID, map[string]any{"source": "previous_trip", "trip_id": previous.ID}).Candidates, 2)

	// Only a trip the inviter took part in can be picked from.
	stranger := seedFriendUser(t, app, "stranger", "Dũng")
	other := createGroupTrip(t, app, stranger, "Vinh")
	expect(t, call(t, app, leader, "QUERY", "/trips/"+next.ID+"/invite-candidates",
		map[string]any{"source": "previous_trip", "trip_id": other.ID}), http.StatusNotFound, "TRIP_NOT_FOUND")
	expect(t, call(t, app, member, "QUERY", "/trips/"+previous.ID+"/invite-candidates",
		map[string]any{"source": "friends"}), http.StatusForbidden, "FORBIDDEN")
}

func TestUC_04_0001_Alternative_FromFriends(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	friend := seedFriendUser(t, app, "friend", "Bình")
	makeFriends(t, app, leader, friend)
	expect(t, inviteTo(t, app, leader, trip.ID, friend), http.StatusCreated, "")

	found := candidates(t, app, leader, trip.ID, map[string]any{"source": "friends"})

	require.Len(t, found.Candidates, 1)
	assert.Equal(t, "pending", found.Candidates[0].Status)
}

func TestUC_04_0001_Alternative_NobodyFoundSuggestsTheLink(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)

	found := candidates(t, app, leader, trip.ID, map[string]any{"source": "search", "q": "nobody@example.com"})

	assert.Empty(t, found.Candidates)
	assert.True(t, found.SuggestLink)
}

func TestUC_04_0001_Alternative_PendingAndMembersAreSkipped(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, _, trip := trio(t, app)
	pending, fresh := seedFriendUser(t, app, "pending", "Dũng"), seedFriendUser(t, app, "fresh", "Em")
	expect(t, inviteTo(t, app, leader, trip.ID, pending), http.StatusCreated, "")

	sent := read[groupInvite](t, expect(t, inviteTo(t, app, leader, trip.ID, deputy, pending, fresh), http.StatusCreated, ""))

	assert.Equal(t, []string{fresh.id}, sent.Invited)
	reasons := map[string]string{}
	for _, s := range sent.Skipped {
		reasons[s.UserID] = s.Reason
	}
	assert.Equal(t, map[string]string{deputy.id: "member", pending.id: "pending"}, reasons)
}

func TestUC_04_0001_Exception_NobodyPicked(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)

	expect(t, inviteTo(t, app, leader, trip.ID), http.StatusUnprocessableEntity, "INVALID_INPUT")
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM invitations"))
}

func TestUC_04_0001_Exception_GroupFull(t *testing.T) {
	app := newGroupApp(t, withMaxMembers(1))
	leader, trip := ownTrip(t, app)
	guest := seedFriendUser(t, app, "guest", "Bình")

	expect(t, inviteTo(t, app, leader, trip.ID, guest), http.StatusConflict, "GROUP_FULL")
	assert.Zero(t, countRows(t, app, "SELECT count(*) FROM invitations"))
}

func TestUC_04_0001_Exception_EveryoneSkipped(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, _, trip := trio(t, app)
	pending := seedFriendUser(t, app, "pending", "Dũng")
	expect(t, inviteTo(t, app, leader, trip.ID, pending), http.StatusCreated, "")

	expect(t, inviteTo(t, app, leader, trip.ID, deputy), http.StatusConflict, "ALREADY_MEMBER")
	expect(t, inviteTo(t, app, leader, trip.ID, pending, deputy), http.StatusConflict, "INVITE_PENDING")
}

// People join only by accepting: nobody can be put into a nhóm without being asked.
func TestUC_04_0001_Extra_NoDirectAdd(t *testing.T) {
	app := newGroupApp(t)
	leader := seedFriendUser(t, app, "leader", "An")
	guest := seedFriendUser(t, app, "guest", "Bình")
	trip := createGroupTrip(t, app, leader, "Đà Lạt")

	authorizedJSON(t, app, leader.token, http.MethodPost, "/api/v1/trips/"+trip.ID+"/members", map[string]any{"user_id": guest.id})

	assert.Len(t, listMembers(t, app, leader, trip.ID), 1)
}

func TestUC_04_0001_Alternative_FromATripTheInviterLeft(t *testing.T) {
	app := newGroupApp(t)
	_, _, member, previous := trio(t, app)
	expect(t, leave(t, app, member, previous.ID), http.StatusOK, "")
	next := createGroupTrip(t, app, member, "Huế")
	type listed struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		ConversationID string `json:"conversation_id"`
		Left           bool   `json:"left"`
	}
	list := func(body map[string]any) []listed {
		return read[[]listed](t, expect(t, call(t, app, member, "QUERY", "/trips", body), http.StatusOK, ""))
	}

	assert.Len(t, list(nil), 1, "the trip list itself does not change")
	trips := list(map[string]any{"include_left": true})

	require.Len(t, trips, 2)
	assert.Equal(t, listed{ID: previous.ID, Name: "Đà Lạt", Left: true}, trips[1], "nothing else of a trip they left")
	assert.Len(t, candidates(t, app, member, next.ID, map[string]any{"source": "previous_trip", "trip_id": previous.ID}).Candidates, 2)
}
