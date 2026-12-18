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

func (m *mockTripService) SetDates(ctx context.Context, tripID string, start, end time.Time) error {
	args := m.Called(ctx, tripID, start, end)
	return args.Error(0)
}

type mockMembers struct {
	mock.Mock
	service.MemberService
}

func (m *mockMembers) Add(ctx context.Context, groupID, userID string) (model.Member, error) {
	args := m.Called(ctx, groupID, userID)
	return args.Get(0).(model.Member), args.Error(1)
}

func (m *mockMembers) List(ctx context.Context, groupID string) ([]model.Member, error) {
	args := m.Called(ctx, groupID)
	return args.Get(0).([]model.Member), args.Error(1)
}

func (m *mockMembers) TripRole(ctx context.Context, tripID, userID string) (model.MemberRole, error) {
	args := m.Called(ctx, tripID, userID)
	return args.Get(0).(model.MemberRole), args.Error(1)
}

type mockUsers struct{ mock.Mock }

func (m *mockUsers) ByEmail(ctx context.Context, email string) (model.User, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(model.User), args.Error(1)
}

func (m *mockUsers) ByID(ctx context.Context, userID string) (model.User, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(model.User), args.Error(1)
}

// The remaining UserService methods are not reached by the trip use case.
func (m *mockUsers) CurrentTerms(context.Context) (model.Terms, error) {
	return model.Terms{}, nil
}

func (m *mockUsers) CreateTraveler(context.Context, string, string, string, string) (model.User, error) {
	return model.User{}, nil
}
func (m *mockUsers) AttachPassword(context.Context, string, string, string) (model.User, error) {
	return model.User{}, nil
}
func (m *mockUsers) SetPassword(context.Context, string, string, int, string) error { return nil }
func (m *mockUsers) Search(context.Context, string, string) ([]model.User, error)   { return nil, nil }
func (m *mockUsers) UpdateProfile(context.Context, string, *string, *string) (model.User, error) {
	return model.User{}, nil
}
func (m *mockUsers) SetConfirmPlanParameters(context.Context, string, bool) error { return nil }
func (m *mockUsers) ReplaceAvatar(context.Context, string, []byte) (model.User, error) {
	return model.User{}, nil
}
func (m *mockUsers) RemoveAvatar(context.Context, string) (model.User, error) {
	return model.User{}, nil
}
func (m *mockUsers) CurrentTermsVersion(context.Context) (string, error) { return "", nil }
func (m *mockUsers) AcceptTerms(context.Context, string, string) (model.User, error) {
	return model.User{}, nil
}

type mockChat struct {
	mock.Mock
	service.ChatService
}

func (m *mockChat) MemberJoined(context.Context, string, string) error { return nil }

func (m *mockChat) CreateRoom(ctx context.Context, name string) (string, error) {
	args := m.Called(ctx, name)
	return args.String(0), args.Error(1)
}

func TestCreateTrip_CreatesRoomThenStoresTrip(t *testing.T) {
	trips, chat := new(mockTripService), new(mockChat)
	chat.On("CreateRoom", mock.Anything, "Đà Lạt").Return("!room:test", nil).Once()
	trips.On("Create", mock.Anything, model.TripDraft{Name: "Đà Lạt", Description: "3 ngày"}, "creator", "!room:test").
		Return(model.Trip{ID: "t1", ConversationID: "!room:test"}, nil).Once()

	out, err := usecase.NewTripUsecase(trips, new(mockMembers), new(mockUsers), chat, nil, nil, noCovers).CreateTrip(context.Background(),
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

			_, err := usecase.NewTripUsecase(trips, new(mockMembers), new(mockUsers), chat, nil, nil, noCovers).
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

	_, err := usecase.NewTripUsecase(trips, new(mockMembers), new(mockUsers), chat, nil, nil, noCovers).
		CreateTrip(context.Background(), &usecase.CreateTripInput{CreatorID: "creator", Name: "Đà Lạt"})

	assert.ErrorContains(t, err, "synapse down")
	trips.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestGetTrip_HidesATripFromANonMember(t *testing.T) {
	trips, members := new(mockTripService), new(mockMembers)
	trips.On("Get", mock.Anything, "t1").Return(model.Trip{ID: "t1", GroupID: "g1"}, nil)
	members.On("TripRole", mock.Anything, "t1", "outsider").Return(model.MemberRole(""), model.ErrNotFound)

	_, err := usecase.NewTripUsecase(trips, members, new(mockUsers), new(mockChat), nil, nil, noCovers).
		GetTrip(context.Background(), &usecase.GetTripInput{UserID: "outsider", TripID: "t1"})

	assert.ErrorIs(t, err, model.ErrTripNotFound, "a non-member must not learn that the trip exists")
	members.AssertNotCalled(t, "List", mock.Anything, mock.Anything)
}

func TestGetTrip_ReturnsTheMembersAndTheCallersRole(t *testing.T) {
	trips, members := new(mockTripService), new(mockMembers)
	trips.On("Get", mock.Anything, "t1").Return(model.Trip{ID: "t1", GroupID: "g1"}, nil)
	members.On("TripRole", mock.Anything, "t1", "u1").Return(model.MemberLeader, nil)
	members.On("List", mock.Anything, "g1").Return([]model.Member{{UserID: "u1", Role: model.MemberLeader}}, nil)

	out, err := usecase.NewTripUsecase(trips, members, new(mockUsers), new(mockChat), nil, nil, noCovers).
		GetTrip(context.Background(), &usecase.GetTripInput{UserID: "u1", TripID: "t1"})

	require.NoError(t, err)
	assert.Equal(t, model.MemberLeader, out.Role)
	assert.Len(t, out.Members, 1)
}

func TestAddMember_LeaderAddsAPersonByEMail(t *testing.T) {
	trips, members, users := new(mockTripService), new(mockMembers), new(mockUsers)
	trips.On("Get", mock.Anything, "t1").Return(model.Trip{ID: "t1", GroupID: "g1"}, nil)
	members.On("TripRole", mock.Anything, "t1", "leader").Return(model.MemberLeader, nil)
	users.On("ByEmail", mock.Anything, "ban@example.com").Return(model.User{ID: "u2"}, nil)
	members.On("Add", mock.Anything, "g1", "u2").Return(model.Member{UserID: "u2", Role: model.MemberTraveler}, nil)

	out, err := usecase.NewTripUsecase(trips, members, users, new(mockChat), nil, nil, noCovers).AddMember(context.Background(),
		&usecase.AddMemberInput{TripID: "t1", UserID: "leader", Email: "ban@example.com"})

	require.NoError(t, err)
	assert.Equal(t, "u2", out.Member.UserID)
}

func TestAddMember_RefusesANonLeader(t *testing.T) {
	trips, members := new(mockTripService), new(mockMembers)
	trips.On("Get", mock.Anything, "t1").Return(model.Trip{ID: "t1", GroupID: "g1"}, nil)
	members.On("TripRole", mock.Anything, "t1", "u2").Return(model.MemberTraveler, nil)

	_, err := usecase.NewTripUsecase(trips, members, new(mockUsers), new(mockChat), nil, nil, noCovers).AddMember(context.Background(),
		&usecase.AddMemberInput{TripID: "t1", UserID: "u2", OtherUserID: "11111111-1111-1111-1111-111111111111"})

	assert.ErrorIs(t, err, model.ErrForbidden)
	members.AssertNotCalled(t, "Add", mock.Anything, mock.Anything, mock.Anything)
}

func TestAddMember_RefusesAnEndedTrip(t *testing.T) {
	trips, members := new(mockTripService), new(mockMembers)
	trips.On("Get", mock.Anything, "t1").Return(model.Trip{ID: "t1", GroupID: "g1", Status: model.TripEnded}, nil)
	members.On("TripRole", mock.Anything, "t1", "leader").Return(model.MemberLeader, nil)

	_, err := usecase.NewTripUsecase(trips, members, new(mockUsers), new(mockChat), nil, nil, noCovers).AddMember(context.Background(),
		&usecase.AddMemberInput{TripID: "t1", UserID: "leader", OtherUserID: "11111111-1111-1111-1111-111111111111"})

	assert.ErrorIs(t, err, model.ErrTripEnded)
	members.AssertNotCalled(t, "Add", mock.Anything, mock.Anything, mock.Anything)
}
