package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type mockTripService struct{ mock.Mock }

func (m *mockTripService) Create(ctx context.Context, d model.TripDraft, conversationID string) (model.Trip, error) {
	args := m.Called(ctx, d, conversationID)
	return args.Get(0).(model.Trip), args.Error(1)
}

func (m *mockTripService) Get(ctx context.Context, id string) (model.Trip, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(model.Trip), args.Error(1)
}

type mockChat struct{ mock.Mock }

func (m *mockChat) CreateRoom(ctx context.Context, name string) (string, error) {
	args := m.Called(ctx, name)
	return args.String(0), args.Error(1)
}

func TestCreateTrip_CreatesRoomThenStoresTrip(t *testing.T) {
	trips, chat := new(mockTripService), new(mockChat)
	chat.On("CreateRoom", mock.Anything, "Đà Lạt").Return("!room:test", nil).Once()
	trips.On("Create", mock.Anything, model.TripDraft{Name: "Đà Lạt", Description: "3 ngày"}, "!room:test").
		Return(model.Trip{ID: "t1", ConversationID: "!room:test"}, nil).Once()

	out, err := usecase.NewTripUsecase(trips, chat).CreateTrip(context.Background(),
		&usecase.CreateTripInput{Name: "  Đà Lạt ", Description: " 3 ngày "})

	require.NoError(t, err)
	assert.Equal(t, "!room:test", out.Trip.ConversationID)
	chat.AssertExpectations(t)
	trips.AssertExpectations(t)
}

func TestCreateTrip_RejectsBadNameBeforeAnySideEffect(t *testing.T) {
	for name, input := range map[string]string{"blank": "   ", "too long": strings.Repeat("á", 201)} {
		t.Run(name, func(t *testing.T) {
			trips, chat := new(mockTripService), new(mockChat)

			_, err := usecase.NewTripUsecase(trips, chat).CreateTrip(context.Background(), &usecase.CreateTripInput{Name: input})

			assert.ErrorIs(t, err, model.ErrInvalidInput)
			chat.AssertNotCalled(t, "CreateRoom", mock.Anything, mock.Anything)
			trips.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestCreateTrip_StopsWhenRoomCreationFails(t *testing.T) {
	trips, chat := new(mockTripService), new(mockChat)
	chat.On("CreateRoom", mock.Anything, "Đà Lạt").Return("", errors.New("synapse down"))

	_, err := usecase.NewTripUsecase(trips, chat).CreateTrip(context.Background(), &usecase.CreateTripInput{Name: "Đà Lạt"})

	assert.ErrorContains(t, err, "synapse down")
	trips.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
}

func TestGetTrip_PassesThroughServiceErrors(t *testing.T) {
	trips := new(mockTripService)
	trips.On("Get", mock.Anything, "x").Return(model.Trip{}, model.ErrNotFound)

	_, err := usecase.NewTripUsecase(trips, new(mockChat)).GetTrip(context.Background(), &usecase.GetTripInput{TripID: "x"})

	assert.ErrorIs(t, err, model.ErrNotFound)
}
