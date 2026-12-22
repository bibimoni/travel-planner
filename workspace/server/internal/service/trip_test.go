package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type mockTripRepo struct {
	mock.Mock
	repository.TripRepository
}

func (m *mockTripRepo) Create(ctx context.Context, p repository.CreateTripParams) (model.Trip, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(model.Trip), args.Error(1)
}

func (m *mockTripRepo) GetByID(ctx context.Context, id string) (model.Trip, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(model.Trip), args.Error(1)
}

func (m *mockTripRepo) SetDates(ctx context.Context, tripID string, start, end time.Time) error {
	args := m.Called(ctx, tripID, start, end)
	return args.Error(0)
}

const testCreatorID = "3f2a1c9e-7b64-4d21-9a5e-0c8b1d2e3f40"

func TestTripService_Create(t *testing.T) {
	repo := new(mockTripRepo)
	repo.On("Create", mock.Anything, repository.CreateTripParams{Name: "Đà Lạt", ConversationID: "!r:x", CreatorID: testCreatorID}).
		Return(model.Trip{ID: "t1"}, nil).Once()

	trip, err := service.NewTripService(repo).Create(context.Background(), model.TripDraft{Name: "Đà Lạt"}, testCreatorID, "!r:x")

	require.NoError(t, err)
	assert.Equal(t, "t1", trip.ID)
	repo.AssertExpectations(t)
}

func TestTripService_CreateNeedsACreator(t *testing.T) {
	repo := new(mockTripRepo)

	_, err := service.NewTripService(repo).Create(context.Background(), model.TripDraft{Name: "Đà Lạt"}, "", "!r:x")

	assert.ErrorIs(t, err, model.ErrInvalidInput)
	repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestTripService_CreateNeedsRoom(t *testing.T) {
	repo := new(mockTripRepo)

	_, err := service.NewTripService(repo).Create(context.Background(), model.TripDraft{Name: "Đà Lạt"}, testCreatorID, "")

	assert.ErrorIs(t, err, model.ErrInvalidInput)
	repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestTripService_GetRejectsMalformedID(t *testing.T) {
	repo := new(mockTripRepo)

	_, err := service.NewTripService(repo).Get(context.Background(), "abc")

	assert.ErrorIs(t, err, model.ErrInvalidInput)
	repo.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
}

func TestMatrixStub_RoomIDFormat(t *testing.T) {
	id, err := service.NewMatrixStub("harmotrek.local").CreateRoom(context.Background(), "Đà Lạt")

	require.NoError(t, err)
	assert.Regexp(t, `^![0-9a-f-]{36}:harmotrek\.local$`, id)
}
