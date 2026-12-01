package usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type mockNotificationService struct{ mock.Mock }

func (m *mockNotificationService) Notify(ctx context.Context, recipients []string, eventType model.NotificationEventType, payload model.NotificationPayload, channels []model.NotificationChannel) error {
	return m.Called(ctx, recipients, eventType, payload, channels).Error(0)
}
func (m *mockNotificationService) List(ctx context.Context, userID string, unreadOnly bool, limit, offset int) ([]model.Notification, int64, error) {
	args := m.Called(ctx, userID, unreadOnly, limit, offset)
	notifications, _ := args.Get(0).([]model.Notification)
	return notifications, args.Get(1).(int64), args.Error(2)
}
func (m *mockNotificationService) UnreadCount(ctx context.Context, userID string) (int64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(int64), args.Error(1)
}
func (m *mockNotificationService) Open(ctx context.Context, userID, notificationID string) (model.Notification, error) {
	args := m.Called(ctx, userID, notificationID)
	notification, _ := args.Get(0).(model.Notification)
	return notification, args.Error(1)
}
func (m *mockNotificationService) MarkReadByLink(ctx context.Context, userID, link string) (int64, error) {
	args := m.Called(ctx, userID, link)
	return args.Get(0).(int64), args.Error(1)
}
func (m *mockNotificationService) Stream(ctx context.Context, userID string) (<-chan model.Notification, error) {
	args := m.Called(ctx, userID)
	notifications, _ := args.Get(0).(<-chan model.Notification)
	return notifications, args.Error(1)
}
func (m *mockNotificationService) RunEmailWorker(ctx context.Context) error {
	return m.Called(ctx).Error(0)
}

func TestNotificationListDefaultsAndPageOffset(t *testing.T) {
	notifications := new(mockNotificationService)
	notifications.On("List", mock.Anything, "user-1", true, 20, 0).
		Return([]model.Notification{{ID: "one"}}, int64(1), nil).Once()
	uc := newNotificationUsecase(notifications)

	out, err := uc.ListNotifications(context.Background(), &usecase.NotificationListInput{UserID: "user-1", UnreadOnly: true})
	require.NoError(t, err)
	assert.Equal(t, 1, out.Page)
	assert.Equal(t, 20, out.PageSize)
	assert.Equal(t, int64(1), out.Total)
	assert.Len(t, out.Notifications, 1)
	notifications.AssertExpectations(t)
}

func TestNotificationListRejectsInvalidPage(t *testing.T) {
	notifications := new(mockNotificationService)
	uc := newNotificationUsecase(notifications)

	_, err := uc.ListNotifications(context.Background(), &usecase.NotificationListInput{UserID: "user-1", Page: 2, PageSize: 51})
	assert.ErrorIs(t, err, model.ErrInvalidInput)
	notifications.AssertNotCalled(t, "List", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestOpenNotificationReportsTargetAvailability(t *testing.T) {
	for _, tc := range []struct {
		name      string
		link      string
		available bool
	}{
		{name: "available", link: "/trips/trip", available: true},
		{name: "unavailable", available: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			notifications := new(mockNotificationService)
			notifications.On("Open", mock.Anything, "user-1", "notification-1").
				Return(model.Notification{ID: "notification-1", Link: tc.link}, nil).Once()
			uc := newNotificationUsecase(notifications)

			out, err := uc.OpenNotification(context.Background(), &usecase.NotificationOpenInput{UserID: "user-1", NotificationID: "notification-1"})
			require.NoError(t, err)
			assert.Equal(t, tc.available, out.Available)
			notifications.AssertExpectations(t)
		})
	}
}

func TestReadNotificationsByLinkRejectsExternalLink(t *testing.T) {
	notifications := new(mockNotificationService)
	uc := newNotificationUsecase(notifications)

	_, err := uc.ReadNotificationsByLink(context.Background(), &usecase.NotificationLinkInput{UserID: "user-1", Link: "https://outside.example/phish"})
	assert.ErrorIs(t, err, model.ErrInvalidInput)
	notifications.AssertNotCalled(t, "MarkReadByLink", mock.Anything, mock.Anything, mock.Anything)
}

var _ service.NotificationService = (*mockNotificationService)(nil)

func newNotificationUsecase(notifications service.NotificationService) usecase.NotificationUsecase {
	return usecase.NewNotificationUsecase(notifications, usecase.NotificationConfig{DefaultPageSize: 20, MaxPageSize: 50})
}
