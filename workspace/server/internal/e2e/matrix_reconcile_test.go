package e2e

import (
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appcompose "github.com/bibimoni/travel-planner/workspace/server/internal/app"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func reconcileRooms(t *testing.T, app *testApp) error {
	t.Helper()
	_, err := appcompose.NewRoomReconciler(app.DB, app.Matrix).ReconcileAll(t.Context())
	return err
}

func TestReconcileRoomsRepairsEveryTrip(t *testing.T) {
	app := newGroupApp(t)
	an := seedFriendUser(t, app, "an", "An")
	binh := seedFriendUser(t, app, "binh", "Bình")
	live, ended, archived := createGroupTrip(t, app, an, "Huế"), createGroupTrip(t, app, an, "Sa Pa"), createGroupTrip(t, app, an, "Hội An")
	joinTrip(t, app, an, live.ID, binh)

	room, stranger := conversationOf(t, app, live.ID), uuid.NewString()
	require.NoError(t, app.Matrix.MemberRemoved(t.Context(), room, binh.id))
	require.NoError(t, app.Matrix.MemberJoined(t.Context(), room, service.ChatMember{UserID: stranger, DisplayName: "Người lạ"}))
	require.NoError(t, app.Matrix.SetProfileName(t.Context(), service.ChatMember{UserID: an.id, DisplayName: "Tên cũ"}))
	require.NoError(t, app.Matrix.RoomRenamed(t.Context(), room, "Tên cũ"))
	matrixDown(app, "RoomClosed")
	endTrip(t, app, an, ended.ID)
	endTrip(t, app, an, archived.ID)
	expect(t, call(t, app, an, http.MethodPost, "/trips/"+archived.ID+"/archive", nil), http.StatusOK, "")
	app.Matrix.FailWhen(nil)
	require.False(t, chatRoom(t, app, ended.ID).ReadOnly, "the drift under test")

	for range 2 {
		require.NoError(t, reconcileRooms(t, app))
		assert.Equal(t, service.StubRoom{Name: "Huế", Members: map[string]string{an.id: "An", binh.id: "Bình"}}, chatRoom(t, app, live.ID))
		assert.Equal(t, service.StubRoom{Name: "Sa Pa", ReadOnly: true, Members: map[string]string{an.id: "An"}}, chatRoom(t, app, ended.ID))
		assert.Equal(t, service.StubRoom{Name: "Hội An", ReadOnly: true, Members: map[string]string{an.id: "An"}}, chatRoom(t, app, archived.ID))
	}
}

func TestReconcileRoomsSkipsARoomNeverCreated(t *testing.T) {
	app := newGroupApp(t)
	an := seedFriendUser(t, app, "an", "An")
	trip := createGroupTrip(t, app, an, "Huế")
	require.NoError(t, app.Matrix.DeleteRoom(t.Context(), conversationOf(t, app, trip.ID)))

	require.NoError(t, reconcileRooms(t, app))

	assert.Zero(t, app.Matrix.RoomCount())
}

func TestReconcileRoomsContinuesPastFailuresAndReportsEach(t *testing.T) {
	app := newGroupApp(t)
	an := seedFriendUser(t, app, "an", "An")
	broken, fine, alsoBroken := createGroupTrip(t, app, an, "Huế"), createGroupTrip(t, app, an, "Sa Pa"), createGroupTrip(t, app, an, "Hội An")
	require.NoError(t, app.Matrix.RoomRenamed(t.Context(), conversationOf(t, app, fine.ID), "Tên cũ"))
	refused := map[string]bool{conversationOf(t, app, broken.ID): true, conversationOf(t, app, alsoBroken.ID): true}
	app.Matrix.FailWhen(func(_, id string) error {
		if refused[id] {
			return errors.New("synapse refused")
		}
		return nil
	})

	err := reconcileRooms(t, app)

	assert.ErrorContains(t, err, broken.ID)
	assert.ErrorContains(t, err, alsoBroken.ID)
	assert.NotContains(t, err.Error(), fine.ID)
	assert.Equal(t, "Sa Pa", chatRoom(t, app, fine.ID).Name)
}

func TestReconcileRoomsNeverEmptiesARoomItHasNoMembersFor(t *testing.T) {
	for name, breakMembers := range map[string]string{
		"nobody active": "UPDATE group_members SET left_at = joined_at",
		"lookup fails":  "ALTER TABLE group_members RENAME TO group_members_gone",
	} {
		t.Run(name, func(t *testing.T) {
			app := newGroupApp(t)
			an := seedFriendUser(t, app, "an", "An")
			trip := createGroupTrip(t, app, an, "Huế")
			require.NoError(t, app.DB.Exec(breakMembers).Error)

			assert.ErrorContains(t, reconcileRooms(t, app), trip.ID)

			assert.Equal(t, map[string]string{an.id: "An"}, chatRoom(t, app, trip.ID).Members)
		})
	}
}

// A long run must not put back someone removed, or reopen a trip ended, while it was busy with other rooms.
func TestReconcileRoomsKeepsChangesMadeDuringTheRun(t *testing.T) {
	app := newGroupApp(t)
	an := seedFriendUser(t, app, "an", "An")
	binh := seedFriendUser(t, app, "binh", "Bình")
	first, second := createGroupTrip(t, app, an, "Huế"), createGroupTrip(t, app, an, "Sa Pa")
	joinTrip(t, app, an, second.ID, binh)
	firstRoom := conversationOf(t, app, first.ID)
	app.Matrix.FailWhen(func(call, id string) error {
		if call != "ReconcileRoom" || id != firstRoom {
			return nil
		}
		return errors.Join(
			app.DB.Exec("UPDATE group_members SET left_at = greatest(joined_at, now()) WHERE user_id = ?", binh.id).Error,
			app.DB.Exec("UPDATE trips SET status = 'ended', ended_at = now() WHERE trip_id = ?", second.ID).Error)
	})

	require.NoError(t, reconcileRooms(t, app))

	assert.Equal(t, service.StubRoom{Name: "Sa Pa", ReadOnly: true, Members: map[string]string{an.id: "An"}}, chatRoom(t, app, second.ID))
}

func TestReconcileRoomsKeepsOutSomeoneRemovedDuringTheRepair(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)
	duringMatrixCall(app, "ReconcileRoom", func() error { return endStint(app, member.id) })

	require.NoError(t, reconcileRooms(t, app))

	assert.Equal(t, map[string]string{leader.id: "An", deputy.id: "Bình"}, chatRoom(t, app, trip.ID).Members)
}
