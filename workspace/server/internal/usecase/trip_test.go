package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type mockTripService struct {
	mock.Mock
	service.TripService
}

func (m *mockTripService) Create(ctx context.Context, d model.TripDraft, creatorID, conversationID string) (model.Trip, error) {
	args := m.Called(ctx, d, creatorID, conversationID)
	return args.Get(0).(model.Trip), args.Error(1)
}

func (m *mockTripService) Get(ctx context.Context, id string) (model.Trip, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(model.Trip), args.Error(1)
}

func (m *mockTripService) HasConversation(ctx context.Context, conversationID string) (bool, error) {
	args := m.Called(ctx, conversationID)
	return args.Bool(0), args.Error(1)
}

func (m *mockTripService) SetDates(ctx context.Context, tripID string, start, end time.Time) error {
	args := m.Called(ctx, tripID, start, end)
	return args.Error(0)
}

type stubPlaces struct {
	service.PlaceService
}

func (stubPlaces) Destination(_ context.Context, id string) (model.Destination, error) {
	return model.Destination{ID: id, Name: "Hà Nội"}, nil
}

type mockMembers struct {
	mock.Mock
	service.MemberService
}

func (m *mockMembers) List(ctx context.Context, groupID string) ([]model.Member, error) {
	args := m.Called(ctx, groupID)
	return args.Get(0).([]model.Member), args.Error(1)
}

func (m *mockMembers) TripRole(ctx context.Context, tripID, userID string) (model.MemberRole, error) {
	args := m.Called(ctx, tripID, userID)
	return args.Get(0).(model.MemberRole), args.Error(1)
}

type mockChat struct {
	mock.Mock
	service.MatrixService
}

func (m *mockChat) CreateRoom(ctx context.Context, name string) (string, error) {
	args := m.Called(ctx, name)
	return args.String(0), args.Error(1)
}

func (m *mockChat) MemberJoined(ctx context.Context, conversationID string, member service.ChatMember) error {
	return m.Called(ctx, conversationID, member).Error(0)
}

func (m *mockChat) DeleteRoom(ctx context.Context, conversationID string) error {
	return m.Called(ctx, conversationID).Error(0)
}

// A commit can succeed and still report an error, for example when the connection is lost.
func TestCreateTrip_DeletesTheRoomOnlyWhenNoTripOwnsIt(t *testing.T) {
	for name, tc := range map[string]struct {
		stored   bool
		checkErr error
		deletes  int
	}{
		"not stored":   {deletes: 1},
		"stored":       {stored: true},
		"check failed": {checkErr: errors.New("database down")},
	} {
		t.Run(name, func(t *testing.T) {
			trips, chat := new(mockTripService), new(mockChat)
			chat.On("CreateRoom", mock.Anything, "Đà Lạt").Return("!room:test", nil)
			chat.On("DeleteRoom", mock.Anything, "!room:test").Return(nil)
			trips.On("Create", mock.Anything, mock.Anything, "creator", "!room:test").Return(model.Trip{}, errors.New("commit: connection lost"))
			trips.On("HasConversation", mock.Anything, "!room:test").Return(tc.stored, tc.checkErr)

			_, err := usecase.NewTripUsecase(trips, new(mockMembers), chat, nil, nil, noCovers, stubPlaces{}, time.Second).
				CreateTrip(context.Background(), &usecase.CreateTripInput{CreatorID: "creator", Name: "Đà Lạt"})

			assert.ErrorContains(t, err, "connection lost", "the storage error is the one reported")
			chat.AssertNumberOfCalls(t, "DeleteRoom", tc.deletes)
		})
	}
}

// The creator joins even when their name cannot be read.
func TestCreateTrip_CreatesRoomThenStoresTripThenJoins(t *testing.T) {
	trips, members, chat := new(mockTripService), new(mockMembers), new(mockChat)
	members.On("List", mock.Anything, "g1").Return([]model.Member(nil), errors.New("database down"))
	chat.On("MemberJoined", mock.Anything, "!room:test", service.ChatMember{UserID: "creator"}).Return(nil).Once()
	chat.On("CreateRoom", mock.Anything, "Đà Lạt").Return("!room:test", nil).Once()
	trips.On("Create", mock.Anything, model.TripDraft{Name: "Đà Lạt", Description: "3 ngày"}, "creator", "!room:test").
		Return(model.Trip{ID: "t1", GroupID: "g1", ConversationID: "!room:test"}, nil).Once()

	out, err := usecase.NewTripUsecase(trips, members, chat, nil, nil, noCovers, stubPlaces{}, time.Second).CreateTrip(context.Background(),
		&usecase.CreateTripInput{CreatorID: "creator", Name: "  Đà Lạt ", Description: " 3 ngày "})

	require.NoError(t, err)
	assert.Equal(t, "!room:test", out.Trip.ConversationID)
	chat.AssertExpectations(t)
	trips.AssertExpectations(t)
}

func TestCreateTrip_RejectsBadNameBeforeAnySideEffect(t *testing.T) {
	for name, input := range map[string]string{"blank": "   ", "too long": strings.Repeat("á", 201)} {
		t.Run(name, func(t *testing.T) {
			trips, chat := new(mockTripService), new(mockChat)

			_, err := usecase.NewTripUsecase(trips, new(mockMembers), chat, nil, nil, noCovers, stubPlaces{}, time.Second).
				CreateTrip(context.Background(), &usecase.CreateTripInput{CreatorID: "creator", Name: input})

			assert.ErrorIs(t, err, model.ErrInvalidInput)
			chat.AssertNotCalled(t, "CreateRoom", mock.Anything, mock.Anything)
			trips.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestCreateTrip_StopsWhenRoomCreationFails(t *testing.T) {
	trips, chat := new(mockTripService), new(mockChat)
	chat.On("CreateRoom", mock.Anything, "Đà Lạt").Return("", errors.New("synapse down"))

	_, err := usecase.NewTripUsecase(trips, new(mockMembers), chat, nil, nil, noCovers, stubPlaces{}, time.Second).
		CreateTrip(context.Background(), &usecase.CreateTripInput{CreatorID: "creator", Name: "Đà Lạt"})

	assert.ErrorContains(t, err, "synapse down")
	trips.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestGetTrip_HidesATripFromANonMember(t *testing.T) {
	trips, members := new(mockTripService), new(mockMembers)
	trips.On("Get", mock.Anything, "t1").Return(model.Trip{ID: "t1", GroupID: "g1"}, nil)
	members.On("TripRole", mock.Anything, "t1", "outsider").Return(model.MemberRole(""), model.ErrNotFound)

	_, err := usecase.NewTripUsecase(trips, members, new(mockChat), nil, nil, noCovers, stubPlaces{}, time.Second).
		GetTrip(context.Background(), &usecase.GetTripInput{UserID: "outsider", TripID: "t1"})

	assert.ErrorIs(t, err, model.ErrTripNotFound, "a non-member must not learn that the trip exists")
	members.AssertNotCalled(t, "List", mock.Anything, mock.Anything)
}

func TestGetTrip_ReturnsTheMembersAndTheCallersRole(t *testing.T) {
	trips, members := new(mockTripService), new(mockMembers)
	trips.On("Get", mock.Anything, "t1").Return(model.Trip{ID: "t1", GroupID: "g1"}, nil)
	members.On("TripRole", mock.Anything, "t1", "u1").Return(model.MemberLeader, nil)
	members.On("List", mock.Anything, "g1").Return([]model.Member{{UserID: "u1", Role: model.MemberLeader}}, nil)

	out, err := usecase.NewTripUsecase(trips, members, new(mockChat), nil, nil, noCovers, stubPlaces{}, time.Second).
		GetTrip(context.Background(), &usecase.GetTripInput{UserID: "u1", TripID: "t1"})

	require.NoError(t, err)
	assert.Equal(t, model.MemberLeader, out.Role)
	assert.Len(t, out.Members, 1)
}
