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

// MatrixService manages room membership and the exchange of Gin identity for a Matrix session.
type MatrixService interface {
	ChatService
	IssueLoginToken(ctx context.Context, userID string) (string, error)
	JoinRoom(ctx context.Context, room MatrixRoom, userID string) (string, error)
	SendNotice(ctx context.Context, room MatrixRoom, eventID, text string) error
}

type MatrixRoom struct {
	ConversationID string
	Name           string
	ReadOnly       bool
}

// matrixStub stands in for Synapse in API tests.
type matrixStub struct {
	serverName string
}

func NewMatrixStub(serverName string) MatrixService {
	return &matrixStub{serverName: serverName}
}

func (s *matrixStub) IssueLoginToken(context.Context, string) (string, error) {
	return "test-login-token", nil
}

func (s *matrixStub) JoinRoom(_ context.Context, trip MatrixRoom, _ string) (string, error) {
	return trip.ConversationID, nil
}

func (s *matrixStub) SendNotice(context.Context, MatrixRoom, string, string) error {
	return nil
}

func (s *matrixStub) CreateRoom(context.Context, string) (string, error) {
	return "!" + uuid.NewString() + ":" + s.serverName, nil
}
