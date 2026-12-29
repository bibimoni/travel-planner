package e2e

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pendingInvite(t *testing.T, app *testApp) (leader, guest friendTestUser, trip groupTrip, inviteID string) {
	t.Helper()
	leader, trip = ownTrip(t, app)
	guest = seedFriendUser(t, app, "guest", "Bình")
	sent := read[groupInvite](t, expect(t, inviteTo(t, app, leader, trip.ID, guest), http.StatusCreated, ""))
	return leader, guest, trip, sent.InviteIDs[0]
}

func TestUC_04_0003_Basic_Accept(t *testing.T) {
	app := newGroupApp(t)
	leader, guest, trip, inviteID := pendingInvite(t, app)
	mine := read[[]groupInvite](t, call(t, app, guest, http.MethodGet, "/me/invitations", nil))
	require.Len(t, mine, 1)
	assert.Equal(t, "Huế", mine[0].TripName)
	assert.Equal(t, leader.id, mine[0].Inviter.UserID)
	assert.Empty(t, mine[0].Token)

	joined := read[groupTrip](t, expect(t, answer(t, app, guest, inviteID, "accept"), http.StatusOK, ""))

	assert.Equal(t, trip.ID, joined.ID)
	assert.Equal(t, "member", joined.Role)
	assert.Empty(t, read[[]groupInvite](t, call(t, app, guest, http.MethodGet, "/me/invitations", nil)))
}

// 1.1: without a session the link answers 401; after signing in the same token previews it.
func TestUC_04_0003_Alternative_SignInFirst(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	path := "/invitations/by-token/" + createLink(t, app, leader, trip.ID).Token
	expect(t, call(t, app, friendTestUser{}, http.MethodGet, path, nil), http.StatusUnauthorized, "UNAUTHENTICATED")

	guest := seedFriendUser(t, app, "guest", "Bình")
	preview := read[groupInvite](t, expect(t, call(t, app, guest, http.MethodGet, path, nil), http.StatusOK, ""))

	assert.Equal(t, "Huế", preview.TripName)
	assert.False(t, preview.AlreadyMember)
}

func TestUC_04_0003_Alternative_AlreadyAMember(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)
	link := createLink(t, app, leader, trip.ID)

	preview := read[groupInvite](t, expect(t, call(t, app, member, http.MethodGet, "/invitations/by-token/"+link.Token, nil), http.StatusOK, ""))

	assert.True(t, preview.AlreadyMember)
	assert.Equal(t, trip.ID, preview.TripID)
	expect(t, joinByLink(t, app, member, link.Token), http.StatusConflict, "ALREADY_MEMBER")
}

func TestUC_04_0003_Alternative_Decline(t *testing.T) {
	app := newGroupApp(t)
	_, guest, trip, inviteID := pendingInvite(t, app)

	expect(t, answer(t, app, guest, inviteID, "decline"), http.StatusOK, "")

	expect(t, call(t, app, guest, http.MethodGet, "/trips/"+trip.ID, nil), http.StatusNotFound, "TRIP_NOT_FOUND")
	expect(t, answer(t, app, guest, inviteID, "accept"), http.StatusConflict, "INVITE_ANSWERED")
}

// 2.1 through a link: the answer is recorded and the link stays open for everyone else.
func TestUC_04_0003_Alternative_DeclineThroughLink(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	guest, other := seedFriendUser(t, app, "guest", "Bình"), seedFriendUser(t, app, "other", "Chi")
	link := createLink(t, app, leader, trip.ID)
	decline := "/invitations/by-token/" + link.Token + "/decline"

	expect(t, call(t, app, guest, http.MethodPost, decline, nil), http.StatusOK, "")

	assert.Len(t, listMembers(t, app, leader, trip.ID), 1)
	assert.Equal(t, int64(1), countRows(t, app,
		"SELECT count(*) FROM invitation_recipients WHERE user_id = ? AND response_status = 'declined'", guest.id))
	expect(t, joinByLink(t, app, other, link.Token), http.StatusOK, "")
	expect(t, call(t, app, other, http.MethodPost, decline, nil), http.StatusConflict, "ALREADY_MEMBER")
	require.NoError(t, app.DB.Exec("UPDATE invitations SET expires_at = now() - interval '1 minute'").Error)
	expect(t, call(t, app, guest, http.MethodPost, decline, nil), http.StatusGone, "INVITE_EXPIRED")
}

func TestUC_04_0003_Exception_ExpiredOrRevoked(t *testing.T) {
	app := newGroupApp(t)
	leader, guest, _, inviteID := pendingInvite(t, app)
	require.NoError(t, app.DB.Exec("UPDATE invitations SET expires_at = now() - interval '1 minute'").Error)
	expect(t, answer(t, app, guest, inviteID, "accept"), http.StatusGone, "INVITE_EXPIRED")

	require.NoError(t, app.DB.Exec("UPDATE invitations SET expires_at = now() + interval '1 day'").Error)
	expect(t, answer(t, app, leader, inviteID, "revoke"), http.StatusOK, "")
	expect(t, answer(t, app, guest, inviteID, "accept"), http.StatusGone, "INVITE_REVOKED")
}

func TestUC_04_0003_Exception_GroupFull(t *testing.T) {
	app := newGroupApp(t, withMaxMembers(2))
	leader, trip := ownTrip(t, app)
	a, b := seedFriendUser(t, app, "guest-a", "Bình"), seedFriendUser(t, app, "guest-b", "Chi")
	expect(t, inviteTo(t, app, leader, trip.ID, a, b), http.StatusCreated, "")
	ids := invitationByPerson(t, app, leader, trip.ID)
	expect(t, answer(t, app, a, ids[a.id], "accept"), http.StatusOK, "")

	expect(t, answer(t, app, b, ids[b.id], "accept"), http.StatusConflict, "GROUP_FULL")
}

func TestUC_04_0003_Extra_AcceptingPutsThePersonInTheConversation(t *testing.T) {
	app := newGroupApp(t)
	leader, guest, trip, inviteID := pendingInvite(t, app)
	linked := seedFriendUser(t, app, "linked", "Chi")

	expect(t, answer(t, app, guest, inviteID, "accept"), http.StatusOK, "")
	expect(t, joinByLink(t, app, linked, createLink(t, app, leader, trip.ID).Token), http.StatusOK, "")

	assert.Equal(t, map[string]string{leader.id: leader.displayName, guest.id: "Bình", linked.id: "Chi"},
		chatRoom(t, app, trip.ID).Members)
}

func TestUC_04_0003_Extra_AcceptingWorksWithoutMatrix(t *testing.T) {
	app := newGroupApp(t)
	leader, guest, trip, inviteID := pendingInvite(t, app)
	matrixDown(app)

	reply, logs := callLogged(t, app, guest, http.MethodPost, "/invitations/"+inviteID+"/accept", nil)

	expect(t, reply, http.StatusOK, "")
	assertMatrixFailureLogged(t, logs)
	assert.Len(t, listMembers(t, app, leader, trip.ID), 2)
	assert.NotContains(t, chatRoom(t, app, trip.ID).Members, guest.id)

	app.Matrix.FailWhen(nil)
	expect(t, openChat(t, app, guest, trip.ID), http.StatusOK, "")
	assert.Equal(t, "Bình", chatRoom(t, app, trip.ID).Members[guest.id], "opening the chat is the fallback")
}

// The removal finds nobody to take out while the join is still being retried.
func TestUC_04_0003_Extra_RemovedWhileStillJoiningTheConversation(t *testing.T) {
	app := newGroupApp(t)
	leader, guest, trip, inviteID := pendingInvite(t, app)
	ctx, leave := context.WithCancel(t.Context())
	duringMatrixCall(app, "MemberJoined", func() error { leave(); return endStint(app, guest.id) })

	callLoggedWith(ctx, t, app, guest, http.MethodPost, "/invitations/"+inviteID+"/accept", nil)

	assert.Equal(t, map[string]string{leader.id: leader.displayName}, chatRoom(t, app, trip.ID).Members)
}

func TestUC_04_0003_Extra_AcceptingWorksEvenIfMembershipCannotBeCheckedAgain(t *testing.T) {
	app := newGroupApp(t)
	_, guest, trip, inviteID := pendingInvite(t, app)
	duringMatrixCall(app, "MemberJoined", func() error { return breakMembership(app) })

	reply, logs := callLogged(t, app, guest, http.MethodPost, "/invitations/"+inviteID+"/accept", nil)

	expect(t, reply, http.StatusOK, "")
	assertLogged(t, logs, "take out of chat room if no longer a member")
	assert.Contains(t, chatRoom(t, app, trip.ID).Members, guest.id)
}

// The trigger breaks every read of the member list from the moment the accept commits.
func TestUC_04_0003_Extra_JoinsTheConversationEvenIfTheReplyFails(t *testing.T) {
	app := newGroupApp(t)
	_, guest, trip, inviteID := pendingInvite(t, app)
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION break_reads() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN ALTER TABLE travelers RENAME COLUMN display_name TO broken; RETURN NULL; END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER break_reads AFTER UPDATE ON invitation_recipients
		FOR EACH ROW EXECUTE FUNCTION break_reads()`).Error)

	expect(t, answer(t, app, guest, inviteID, "accept"), http.StatusInternalServerError, "INTERNAL_ERROR")

	assert.Contains(t, chatRoom(t, app, trip.ID).Members, guest.id)
}

func TestUC_04_0003_Extra_RacingAcceptsNeverExceedTheLimit(t *testing.T) {
	app := newGroupApp(t, withMaxMembers(3))
	leader, trip := ownTrip(t, app)
	link := createLink(t, app, leader, trip.ID)
	guests := []friendTestUser{}
	for _, name := range []string{"g1", "g2", "g3", "g4", "g5", "g6"} {
		guests = append(guests, seedFriendUser(t, app, name, name))
	}
	var wait sync.WaitGroup
	for _, guest := range guests {
		wait.Add(1)
		go func() {
			defer wait.Done()
			authorizedJSON(t, app, guest.token, http.MethodPost, "/api/v1/invitations/by-token/"+link.Token+"/accept", nil)
		}()
	}
	wait.Wait()

	assert.Equal(t, int64(3), countRows(t, app, "SELECT count(*) FROM group_members WHERE group_id = ? AND left_at IS NULL", trip.GroupID))
}

func TestUC_04_0003_Extra_SomeoneElsesInviteIsInvisible(t *testing.T) {
	app := newGroupApp(t)
	_, _, _, inviteID := pendingInvite(t, app)
	stranger := seedFriendUser(t, app, "stranger", "Dũng")

	for _, verb := range []string{"accept", "decline", "revoke"} {
		expect(t, answer(t, app, stranger, inviteID, verb), http.StatusNotFound, "INVITE_NOT_FOUND")
	}
}
