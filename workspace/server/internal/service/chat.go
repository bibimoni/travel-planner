package service

import (
	"context"

	"github.com/google/uuid"
)

// ChatService manages Matrix rooms. Every group (NHÓM) owns exactly one room (HỘI THOẠI).
type ChatService interface {
	// CreateRoom creates a room and returns its room_id, which becomes conversation_id.
	CreateRoom(ctx context.Context, name string) (roomID string, err error)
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
