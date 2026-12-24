package service_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestMatrixStub_RemembersRoomsAndFailsOnDemand(t *testing.T) {
	ctx, stub := t.Context(), service.NewMatrixStub("harmotrek.local")
	id, err := stub.CreateRoom(ctx, "Đà Lạt")
	require.NoError(t, err)
	assert.Regexp(t, `^![0-9a-f-]{36}:harmotrek\.local$`, id)

	require.NoError(t, stub.MemberJoined(ctx, id, service.ChatMember{UserID: "lan", DisplayName: "Lan"}))
	require.NoError(t, stub.RoomClosed(ctx, id))
	room, exists := stub.Room(id)
	require.True(t, exists)
	assert.Equal(t, service.StubRoom{Name: "Đà Lạt", ReadOnly: true, Members: map[string]string{"lan": "Lan"}}, room)

	down := errors.New("synapse down")
	stub.FailWhen(func(call, target string) error {
		if call == "MemberRemoved" && target == id {
			return down
		}
		return nil
	})
	require.ErrorIs(t, stub.MemberRemoved(ctx, id, "lan"), down)
	require.NoError(t, stub.RoomRenamed(ctx, id, "Huế"), "only the chosen call fails")
	stub.FailWhen(nil)
	require.NoError(t, stub.MemberRemoved(ctx, id, "lan"))

	require.NoError(t, stub.ReconcileRoom(ctx, service.MatrixRoom{ConversationID: id, Name: "Huế"},
		[]service.ChatMember{{UserID: "minh", DisplayName: "Minh"}}))
	room, _ = stub.Room(id)
	assert.Equal(t, service.StubRoom{Name: "Huế", Members: map[string]string{"minh": "Minh"}}, room)

	require.NoError(t, stub.DeleteRoom(ctx, id))
	assert.Zero(t, stub.RoomCount())
	require.NoError(t, stub.MemberJoined(ctx, id, service.ChatMember{UserID: "lan", DisplayName: "Lan"}), "a missing room is skipped")
}
