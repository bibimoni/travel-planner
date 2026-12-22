package service

import (
	"context"
	"slices"
	"sync"

	"github.com/google/uuid"
)

// ChatService manages Matrix rooms. Every group (NHÓM) owns exactly one room (HỘI THOẠI).
type ChatService interface {
	// CreateRoom creates a room and returns its room_id, which becomes conversation_id.
	CreateRoom(ctx context.Context, name string) (roomID string, err error)
	// The hooks below keep the room in step with the nhóm; callers only log their errors.
	RoomRenamed(ctx context.Context, conversationID, name string) error
	// MemberJoined puts the person in the room under their display name.
	MemberJoined(ctx context.Context, conversationID string, member ChatMember) error
	// MemberRemoved covers both leaving and being removed.
	MemberRemoved(ctx context.Context, conversationID, userID string) error
	// RoomClosed makes the room read-only when the chuyến đi ends or is archived.
	RoomClosed(ctx context.Context, conversationID string) error
	// SetProfileName shows the person's display name in every room, creating their Matrix user if needed.
	SetProfileName(ctx context.Context, user ChatMember) error
	// DeleteRoom removes a room whose chuyến đi could not be stored.
	DeleteRoom(ctx context.Context, conversationID string) error
	// ReconcileRoom makes a room match its nhóm exactly; a room never created is skipped.
	ReconcileRoom(ctx context.Context, room MatrixRoom, members []ChatMember) error
}

// MatrixService manages room membership and the exchange of Gin identity for a Matrix session.
type MatrixService interface {
	ChatService
	IssueLoginToken(ctx context.Context, userID string) (string, error)
	JoinRoom(ctx context.Context, room MatrixRoom, userID string) (string, error)
	SendNotice(ctx context.Context, room MatrixRoom, eventID, text string) error
}

// ChatMember is one person of the nhóm as the room shows them.
type ChatMember struct {
	UserID      string
	DisplayName string
}

type MatrixRoom struct {
	ConversationID string
	Name           string
	ReadOnly       bool
}

// MatrixStub is the in-memory Synapse of API tests: it remembers rooms and names, and fails when told to.
type MatrixStub struct {
	serverName string
	mu         sync.Mutex
	rooms      map[string]*stubRoom
	names      map[string]string
	notices    map[string][]string
	fail       func(call, id string) error
}

type stubRoom struct {
	name     string
	readOnly bool
	members  map[string]bool
}

// StubRoom is what people see in one room; Members maps each user id to their display name.
type StubRoom struct {
	Name     string
	ReadOnly bool
	Members  map[string]string
}

func NewMatrixStub(serverName string) *MatrixStub {
	return &MatrixStub{serverName: serverName, rooms: map[string]*stubRoom{}, names: map[string]string{}, notices: map[string][]string{}}
}

// FailWhen makes a call return fail's error; it gets the method name and the conversation, user or new room name.
// Nil ends the failures.
func (s *MatrixStub) FailWhen(fail func(call, id string) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = fail
}

// Room returns a copy of the room, or false when it does not exist.
func (s *MatrixStub) Room(conversationID string) (StubRoom, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	room := s.rooms[conversationID]
	if room == nil {
		return StubRoom{}, false
	}
	members := map[string]string{}
	for userID := range room.members {
		members[userID] = s.names[userID]
	}
	return StubRoom{Name: room.name, ReadOnly: room.readOnly, Members: members}, true
}

// RoomCount tells a test whether a room was left behind.
func (s *MatrixStub) RoomCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.rooms)
}

// Notices lists what the server posted to the conversation, oldest first.
func (s *MatrixStub) Notices(conversationID string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.notices[conversationID])
}

// ProfileName is the person's display name, "" when Matrix does not know them.
func (s *MatrixStub) ProfileName(userID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.names[userID]
}

// call runs one operation unless the test asked it to fail.
func (s *MatrixStub) call(name, id string, operation func()) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		if err := s.fail(name, id); err != nil {
			return err
		}
	}
	operation()
	return nil
}

// change is a call that does nothing to a room that does not exist, like the real adapter.
func (s *MatrixStub) change(name, conversationID string, operation func(room *stubRoom)) error {
	return s.call(name, conversationID, func() {
		if room := s.rooms[conversationID]; room != nil {
			operation(room)
		}
	})
}

func (s *MatrixStub) setName(user ChatMember) {
	if user.DisplayName != "" {
		s.names[user.UserID] = user.DisplayName
	}
}

func (s *MatrixStub) IssueLoginToken(_ context.Context, userID string) (string, error) {
	return "test-login-token", s.call("IssueLoginToken", userID, func() {})
}

// JoinRoom creates a missing room: seeded trips have a conversation id but no room.
func (s *MatrixStub) JoinRoom(_ context.Context, trip MatrixRoom, userID string) (string, error) {
	return trip.ConversationID, s.call("JoinRoom", trip.ConversationID, func() {
		room := s.rooms[trip.ConversationID]
		if room == nil {
			room = &stubRoom{name: trip.Name, members: map[string]bool{}}
			s.rooms[trip.ConversationID] = room
		}
		room.readOnly = room.readOnly || trip.ReadOnly
		room.members[userID] = true
	})
}

func (s *MatrixStub) SendNotice(_ context.Context, trip MatrixRoom, _, text string) error {
	return s.call("SendNotice", trip.ConversationID, func() {
		s.notices[trip.ConversationID] = append(s.notices[trip.ConversationID], text)
	})
}

func (s *MatrixStub) CreateRoom(_ context.Context, name string) (string, error) {
	id := "!" + uuid.NewString() + ":" + s.serverName
	err := s.call("CreateRoom", name, func() { s.rooms[id] = &stubRoom{name: name, members: map[string]bool{}} })
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s *MatrixStub) RoomRenamed(_ context.Context, conversationID, name string) error {
	return s.change("RoomRenamed", conversationID, func(room *stubRoom) { room.name = name })
}

func (s *MatrixStub) MemberJoined(_ context.Context, conversationID string, member ChatMember) error {
	return s.call("MemberJoined", conversationID, func() {
		s.setName(member)
		if room := s.rooms[conversationID]; room != nil {
			room.members[member.UserID] = true
		}
	})
}

func (s *MatrixStub) MemberRemoved(_ context.Context, conversationID, userID string) error {
	return s.change("MemberRemoved", conversationID, func(room *stubRoom) { delete(room.members, userID) })
}

func (s *MatrixStub) RoomClosed(_ context.Context, conversationID string) error {
	return s.change("RoomClosed", conversationID, func(room *stubRoom) { room.readOnly = true })
}

func (s *MatrixStub) SetProfileName(_ context.Context, user ChatMember) error {
	return s.call("SetProfileName", user.UserID, func() { s.setName(user) })
}

func (s *MatrixStub) DeleteRoom(_ context.Context, conversationID string) error {
	return s.call("DeleteRoom", conversationID, func() { delete(s.rooms, conversationID) })
}

func (s *MatrixStub) ReconcileRoom(_ context.Context, trip MatrixRoom, members []ChatMember) error {
	return s.change("ReconcileRoom", trip.ConversationID, func(room *stubRoom) {
		*room = stubRoom{name: trip.Name, readOnly: trip.ReadOnly, members: map[string]bool{}}
		for _, member := range members {
			s.setName(member)
			room.members[member.UserID] = true
		}
	})
}
