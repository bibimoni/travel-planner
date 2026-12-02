package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type notificationRow struct {
	NotificationID string     `gorm:"column:notification_id;type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID         string     `gorm:"column:user_id;type:uuid"`
	Type           string     `gorm:"column:type"`
	Title          string     `gorm:"column:title"`
	Body           *string    `gorm:"column:body"`
	Channel        string     `gorm:"column:channel"`
	Link           *string    `gorm:"column:link"`
	ReadAt         *time.Time `gorm:"column:read_at"`
	CreatedAt      time.Time  `gorm:"column:created_at;default:now()"`
}

func (notificationRow) TableName() string { return "notifications" }

func (r notificationRow) toModel() model.Notification {
	n := model.Notification{
		ID: r.NotificationID, UserID: r.UserID, Type: r.Type, Title: r.Title,
		ReadAt: r.ReadAt, CreatedAt: r.CreatedAt,
	}
	if r.Body != nil {
		n.Body = *r.Body
	}
	if r.Link != nil {
		n.Link = *r.Link
	}
	return n
}

type CreateNotificationParams struct {
	UserID string
	Type   string
	Title  string
	Body   string
	Link   string
}

type NotificationRepository interface {
	CreateFanout(ctx context.Context, notifications []CreateNotificationParams, batchSize int) ([]model.Notification, error)
	CreateBatch(ctx context.Context, notifications []CreateNotificationParams) ([]model.Notification, error)
	List(ctx context.Context, userID string, unreadOnly bool, limit, offset int) ([]model.Notification, int64, error)
	UnreadCount(ctx context.Context, userID string) (int64, error)
	Open(ctx context.Context, userID, notificationID string) (model.Notification, error)
	MarkReadByLink(ctx context.Context, userID, link string) (int64, error)
	Emails(ctx context.Context, userIDs []string) (map[string]string, error)
}

type notificationRepository struct{ db *gorm.DB }

func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) CreateFanout(ctx context.Context, notifications []CreateNotificationParams, batchSize int) ([]model.Notification, error) {
	if batchSize <= 0 {
		return nil, fmt.Errorf("notifications batch size must be positive")
	}
	var created []model.Notification
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		transactional := &notificationRepository{db: tx}
		for start := 0; start < len(notifications); start += batchSize {
			batch, err := transactional.CreateBatch(ctx, notifications[start:min(start+batchSize, len(notifications))])
			if err != nil {
				return err
			}
			created = append(created, batch...)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (r *notificationRepository) CreateBatch(ctx context.Context, notifications []CreateNotificationParams) ([]model.Notification, error) {
	rows := make([]notificationRow, 0, len(notifications))
	for _, n := range notifications {
		rows = append(rows, notificationRow{
			UserID: n.UserID, Type: n.Type, Title: n.Title, Body: nullable(n.Body),
			Channel: string(model.NotifyChannelInApp), Link: nullable(n.Link),
		})
	}
	if err := r.db.WithContext(ctx).Create(&rows).Error; err != nil {
		return nil, fmt.Errorf("insert notifications: %w", err)
	}
	created := make([]model.Notification, 0, len(rows))
	for _, row := range rows {
		created = append(created, row.toModel())
	}
	return created, nil
}

func (r *notificationRepository) List(ctx context.Context, userID string, unreadOnly bool, limit, offset int) ([]model.Notification, int64, error) {
	query := r.db.WithContext(ctx).Model(&notificationRow{}).
		Where("user_id = ? AND channel = ?", userID, model.NotifyChannelInApp)
	if unreadOnly {
		query = query.Where("read_at IS NULL")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count notifications: %w", err)
	}
	var rows []notificationRow
	if err := query.Order("created_at DESC").Order("notification_id DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list notifications: %w", err)
	}
	notifications := make([]model.Notification, 0, len(rows))
	for _, row := range rows {
		notifications = append(notifications, row.toModel())
	}
	return notifications, total, nil
}

func (r *notificationRepository) UnreadCount(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&notificationRow{}).
		Where("user_id = ? AND channel = ? AND read_at IS NULL", userID, model.NotifyChannelInApp).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}
	return count, nil
}

func (r *notificationRepository) Open(ctx context.Context, userID, notificationID string) (model.Notification, error) {
	var row notificationRow
	result := r.db.WithContext(ctx).Raw(`UPDATE notifications SET read_at = COALESCE(read_at, now())
		WHERE notification_id = ? AND user_id = ? AND channel = 'in_app'
		RETURNING *`, notificationID, userID).Scan(&row)
	if result.Error != nil {
		return model.Notification{}, fmt.Errorf("open notification: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return model.Notification{}, model.ErrNotificationNotFound
	}
	return row.toModel(), nil
}

func (r *notificationRepository) MarkReadByLink(ctx context.Context, userID, link string) (int64, error) {
	result := r.db.WithContext(ctx).Model(&notificationRow{}).
		Where("user_id = ? AND channel = ? AND link = ? AND read_at IS NULL", userID, model.NotifyChannelInApp, link).
		Update("read_at", time.Now())
	if result.Error != nil {
		return 0, fmt.Errorf("mark notifications read by link: %w", result.Error)
	}
	return result.RowsAffected, nil
}

func (r *notificationRepository) Emails(ctx context.Context, userIDs []string) (map[string]string, error) {
	var rows []struct {
		UserID string `gorm:"column:user_id"`
		Email  string `gorm:"column:email"`
	}
	if err := r.db.WithContext(ctx).Table("users").Select("user_id, email").Where("user_id IN ?", userIDs).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("find notification recipients: %w", err)
	}
	emails := make(map[string]string, len(rows))
	for _, row := range rows {
		emails[row.UserID] = row.Email
	}
	return emails, nil
}
