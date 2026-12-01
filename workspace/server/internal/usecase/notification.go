package usecase

import (
	"context"
	"strings"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type NotificationUsecase interface {
	ListNotifications(ctx context.Context, in *NotificationListInput) (*NotificationListOutput, error)
	UnreadNotificationCount(ctx context.Context, in *NotificationUserInput) (*NotificationCountOutput, error)
	OpenNotification(ctx context.Context, in *NotificationOpenInput) (*NotificationOpenOutput, error)
	ReadNotificationsByLink(ctx context.Context, in *NotificationLinkInput) (*NotificationCountOutput, error)
	StreamNotifications(ctx context.Context, in *NotificationUserInput) (<-chan model.Notification, error)
}

type NotificationListInput struct {
	UserID     string
	Page       int
	PageSize   int
	UnreadOnly bool
}

type NotificationUserInput struct{ UserID string }

type NotificationOpenInput struct {
	UserID         string
	NotificationID string
}

type NotificationLinkInput struct {
	UserID string
	Link   string
}

type NotificationListOutput struct {
	Notifications []model.Notification
	Page          int
	PageSize      int
	Total         int64
}

type NotificationCountOutput struct{ Count int64 }

type NotificationOpenOutput struct {
	Notification model.Notification
	Available    bool
}

type NotificationConfig struct {
	DefaultPageSize int
	MaxPageSize     int
}

type notificationUsecase struct {
	notifications service.NotificationService
	config        NotificationConfig
}

func NewNotificationUsecase(notifications service.NotificationService, config NotificationConfig) NotificationUsecase {
	return &notificationUsecase{notifications: notifications, config: config}
}

func (u *notificationUsecase) ListNotifications(ctx context.Context, in *NotificationListInput) (*NotificationListOutput, error) {
	page, pageSize := in.Page, in.PageSize
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = u.config.DefaultPageSize
	}
	fields := model.InvalidFields{}
	if page < 1 {
		fields["page"] = model.RuleInvalid
	}
	if pageSize < 1 || pageSize > u.config.MaxPageSize {
		fields["page_size"] = model.RuleInvalid
	}
	if len(fields) > 0 {
		return nil, fields
	}
	notifications, total, err := u.notifications.List(ctx, in.UserID, in.UnreadOnly, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	return &NotificationListOutput{Notifications: notifications, Page: page, PageSize: pageSize, Total: total}, nil
}

func (u *notificationUsecase) UnreadNotificationCount(ctx context.Context, in *NotificationUserInput) (*NotificationCountOutput, error) {
	count, err := u.notifications.UnreadCount(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &NotificationCountOutput{Count: count}, nil
}

func (u *notificationUsecase) OpenNotification(ctx context.Context, in *NotificationOpenInput) (*NotificationOpenOutput, error) {
	notification, err := u.notifications.Open(ctx, in.UserID, in.NotificationID)
	if err != nil {
		return nil, err
	}
	return &NotificationOpenOutput{Notification: notification, Available: notification.Link != ""}, nil
}

func (u *notificationUsecase) ReadNotificationsByLink(ctx context.Context, in *NotificationLinkInput) (*NotificationCountOutput, error) {
	if in.Link == "" {
		return nil, model.InvalidFields{"link": model.RuleRequired}
	}
	if !strings.HasPrefix(in.Link, "/") || strings.HasPrefix(in.Link, "//") || strings.ContainsAny(in.Link, "\\\r\n") {
		return nil, model.InvalidFields{"link": model.RuleFormat}
	}
	count, err := u.notifications.MarkReadByLink(ctx, in.UserID, in.Link)
	if err != nil {
		return nil, err
	}
	return &NotificationCountOutput{Count: count}, nil
}

func (u *notificationUsecase) StreamNotifications(ctx context.Context, in *NotificationUserInput) (<-chan model.Notification, error) {
	return u.notifications.Stream(ctx, in.UserID)
}
