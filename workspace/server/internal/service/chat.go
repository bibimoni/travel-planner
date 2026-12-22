package service

import (
	"context"

	"github.com/google/uuid"
)

// ChatService manages Matrix rooms. Every group (NHÓM) owns exactly one room (HỘI THOẠI).
type ChatService interface {
	// CreateRoom creates a room and returns its room_id, which becomes conversation_id.
	CreateRoom(ctx context.Context, name string) (roomID string, err error)
	// The hooks below keep the room in step with the nhóm; callers only log their errors.
	RoomRenamed(ctx context.Context, conversationID, name string) error
	MemberJoined(ctx context.Context, conversationID, userID string) error
	// MemberRemoved covers both leaving and being removed.
	MemberRemoved(ctx context.Context, conversationID, userID string) error
	// RoomClosed makes the room read-only when the chuyến đi ends or is archived.
	RoomClosed(ctx context.Context, conversationID string) error
}

// matrixStub generates local room ids without calling Synapse.
// Replace it with a client for the Matrix Client-Server API
// (POST /_matrix/client/v3/createRoom) once Synapse is deployed.
type matrixStub struct {
	serverName string
}

func NewMatrixStub(serverName string) ChatService {
	return &matrixStub{serverName: serverName}
}

func (s *matrixStub) CreateRoom(context.Context, string) (string, error) {
	return "!" + uuid.NewString() + ":" + s.serverName, nil
}

func (s *matrixStub) RoomRenamed(context.Context, string, string) error   { return nil }
func (s *matrixStub) MemberJoined(context.Context, string, string) error  { return nil }
func (s *matrixStub) MemberRemoved(context.Context, string, string) error { return nil }
func (s *matrixStub) RoomClosed(context.Context, string) error            { return nil }
