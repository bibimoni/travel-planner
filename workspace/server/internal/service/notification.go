package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type NotificationConfig struct {
	BatchSize         int
	StreamBufferSize  int
	EmailBatchSize    int
	EmailRatePerSec   int
	EmailPollInterval time.Duration
	// SendAttempts and RetryWait repeat a save that failed.
	SendAttempts int
	RetryWait    time.Duration
}

type NotificationService interface {
	Notify(ctx context.Context, recipients []string, eventType model.NotificationEventType, payload model.NotificationPayload, channels []model.NotificationChannel) error
	List(ctx context.Context, userID string, unreadOnly bool, limit, offset int) ([]model.Notification, int64, error)
	UnreadCount(ctx context.Context, userID string) (int64, error)
	Open(ctx context.Context, userID, notificationID string) (model.Notification, error)
	MarkReadByLink(ctx context.Context, userID, link string) (int64, error)
	Stream(ctx context.Context, userID string) (<-chan model.Notification, error)
	RunEmailWorker(ctx context.Context) error
}

type notificationService struct {
	notifications repository.NotificationRepository
	publisher     Publisher
	subscriber    Subscriber
	queue         EmailQueue
	mailer        Mailer
	config        NotificationConfig
}

func NewNotificationService(notifications repository.NotificationRepository, publisher Publisher, subscriber Subscriber, queue EmailQueue, mailer Mailer, config NotificationConfig) NotificationService {
	return &notificationService{notifications: notifications, publisher: publisher, subscriber: subscriber, queue: queue, mailer: mailer, config: config}
}

// save stores the thông báo, sending them again after a failure (UC-08-0006 5.1). The insert is one
// transaction, so a failed one stored nothing and nobody is told twice.
func (s *notificationService) save(ctx context.Context, params []repository.CreateNotificationParams) ([]model.Notification, error) {
	for attempt := 1; ; attempt++ {
		created, err := s.notifications.CreateFanout(ctx, params, s.config.BatchSize)
		if err == nil || attempt >= s.config.SendAttempts {
			return created, err
		}
		time.Sleep(s.config.RetryWait)
	}
}

// Notify is the only producer boundary: callers supply public content and channels, never transport details.
func (s *notificationService) Notify(ctx context.Context, recipients []string, eventType model.NotificationEventType, payload model.NotificationPayload, channels []model.NotificationChannel) error {
	if len(recipients) == 0 || len(channels) == 0 {
		return nil
	}
	// What this tells about is already saved, so it is told even when the caller has gone.
	ctx = context.WithoutCancel(ctx)
	if strings.TrimSpace(string(eventType)) == "" {
		return model.InvalidFields{"type": model.RuleRequired}
	}
	if strings.TrimSpace(payload.Title) == "" {
		return model.InvalidFields{"title": model.RuleRequired}
	}
	if payload.Link != "" && (!strings.HasPrefix(payload.Link, "/") || strings.HasPrefix(payload.Link, "//") || strings.ContainsAny(payload.Link, "\\\r\n")) {
		return model.InvalidFields{"link": model.RuleFormat}
	}
	recipientIDs, err := uniqueUserIDs(recipients)
	if err != nil {
		return err
	}
	inApp, email := false, false
	seenChannels := map[model.NotificationChannel]bool{}
	for _, channel := range channels {
		if seenChannels[channel] {
			continue
		}
		seenChannels[channel] = true
		switch channel {
		case model.NotifyChannelInApp:
			inApp = true
		case model.NotifyChannelEmail:
			email = true
		default:
			return model.InvalidFields{"channels": model.RuleInvalid}
		}
	}

	var created []model.Notification
	if inApp {
		if s.config.BatchSize <= 0 {
			return errors.New("notifications batch size must be positive")
		}
		params := make([]repository.CreateNotificationParams, 0, len(recipientIDs))
		for _, userID := range recipientIDs {
			params = append(params, repository.CreateNotificationParams{
				UserID: userID, Type: string(eventType), Title: payload.Title, Body: payload.Body, Link: payload.Link,
			})
		}
		if created, err = s.save(ctx, params); err != nil {
			return err
		}
	}
	if email {
		messages, err := s.emailMessages(ctx, recipientIDs, payload)
		if err != nil {
			return err
		}
		if err := s.queue.Enqueue(ctx, messages...); err != nil {
			return err
		}
	}
	for _, notification := range created {
		encoded, err := json.Marshal(newNotificationEvent(notification))
		if err != nil {
			return fmt.Errorf("encode notification event: %w", err)
		}
		if err := s.publisher.Publish(ctx, notificationChannel(notification.UserID), encoded); err != nil {
			return err
		}
	}
	return nil
}

func uniqueUserIDs(recipients []string) ([]string, error) {
	unique := make([]string, 0, len(recipients))
	seen := make(map[string]bool, len(recipients))
	for _, recipient := range recipients {
		if _, err := uuid.Parse(recipient); err != nil {
			return nil, model.InvalidFields{"recipients": model.RuleFormat}
		}
		if !seen[recipient] {
			seen[recipient] = true
			unique = append(unique, recipient)
		}
	}
	return unique, nil
}

func (s *notificationService) emailMessages(ctx context.Context, recipients []string, payload model.NotificationPayload) ([]EmailMessage, error) {
	emails, err := s.notifications.Emails(ctx, recipients)
	if err != nil {
		return nil, err
	}
	body := payload.Body
	if body == "" {
		body = payload.Title
	}
	messages := make([]EmailMessage, 0, len(recipients))
	for _, recipient := range recipients {
		if emails[recipient] == "" {
			return nil, fmt.Errorf("notification recipient %s: %w", recipient, model.ErrNotFound)
		}
		messages = append(messages, EmailMessage{To: emails[recipient], Subject: payload.Title, Body: body})
	}
	return messages, nil
}

func (s *notificationService) List(ctx context.Context, userID string, unreadOnly bool, limit, offset int) ([]model.Notification, int64, error) {
	return s.notifications.List(ctx, userID, unreadOnly, limit, offset)
}

func (s *notificationService) UnreadCount(ctx context.Context, userID string) (int64, error) {
	return s.notifications.UnreadCount(ctx, userID)
}

func (s *notificationService) Open(ctx context.Context, userID, notificationID string) (model.Notification, error) {
	if _, err := uuid.Parse(notificationID); err != nil {
		return model.Notification{}, model.InvalidFields{"notification_id": model.RuleFormat}
	}
	return s.notifications.Open(ctx, userID, notificationID)
}

func (s *notificationService) MarkReadByLink(ctx context.Context, userID, link string) (int64, error) {
	return s.notifications.MarkReadByLink(ctx, userID, link)
}

type notificationEvent struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Link      string     `json:"link"`
	Read      bool       `json:"read"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

func newNotificationEvent(n model.Notification) notificationEvent {
	return notificationEvent{ID: n.ID, Type: n.Type, Title: n.Title, Body: n.Body, Link: n.Link,
		Read: n.ReadAt != nil, ReadAt: n.ReadAt, CreatedAt: n.CreatedAt}
}

func notificationChannel(userID string) string { return "notifications:" + userID }

func (s *notificationService) Stream(ctx context.Context, userID string) (<-chan model.Notification, error) {
	if s.config.StreamBufferSize <= 0 {
		return nil, errors.New("notification stream buffer size must be positive")
	}
	streamCtx, cancel := context.WithCancel(ctx)
	messages, err := s.subscriber.Subscribe(streamCtx, notificationChannel(userID))
	if err != nil {
		cancel()
		return nil, err
	}
	notifications := make(chan model.Notification, s.config.StreamBufferSize)
	go func() {
		defer close(notifications)
		defer cancel()
		for {
			select {
			case <-streamCtx.Done():
				return
			case message, ok := <-messages:
				if !ok {
					return
				}
				var event notificationEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Get(ctx).Error().Err(err).Msg("ignore malformed notification event")
					continue
				}
				n := model.Notification{ID: event.ID, UserID: userID, Type: event.Type, Title: event.Title,
					Body: event.Body, Link: event.Link, ReadAt: event.ReadAt, CreatedAt: event.CreatedAt}
				select {
				case notifications <- n:
				case <-streamCtx.Done():
					return
				default:
					logger.Get(ctx).Warn().Str("user_id", userID).Msg("close slow notification stream: buffer full")
					return
				}
			}
		}
	}()
	return notifications, nil
}

func (s *notificationService) RunEmailWorker(ctx context.Context) error {
	if s.config.EmailBatchSize <= 0 || s.config.EmailRatePerSec <= 0 || s.config.EmailPollInterval <= 0 {
		return errors.New("notification email batch size, rate and poll interval must be positive")
	}
	poll := time.NewTicker(s.config.EmailPollInterval)
	defer poll.Stop()
	for {
		if err := s.sendEmailBatch(ctx); err != nil && ctx.Err() == nil {
			logger.Get(ctx).Error().Err(err).Msg("notification email batch failed")
		}
		select {
		case <-ctx.Done():
			return nil
		case <-poll.C:
		}
	}
}

func (s *notificationService) sendEmailBatch(ctx context.Context) error {
	deliveries, err := s.queue.Dequeue(ctx, s.config.EmailBatchSize)
	if err != nil {
		return err
	}
	for index, delivery := range deliveries {
		if err := s.waitEmailRate(ctx); err != nil {
			return errors.Join(err, s.releaseEmails(ctx, deliveries[index:], false))
		}
		if err := s.mailer.Send(ctx, delivery.Message); err != nil {
			return errors.Join(fmt.Errorf("send notification email: %w", err),
				s.queue.Release(ctx, delivery, true), s.releaseEmails(ctx, deliveries[index+1:], false))
		}
		if err := s.queue.Acknowledge(ctx, delivery); err != nil {
			return errors.Join(err, s.releaseEmails(ctx, deliveries[index+1:], false))
		}
	}
	return nil
}

func (s *notificationService) waitEmailRate(ctx context.Context) error {
	for {
		allowed, err := s.queue.Allow(ctx, "notifications:email:global", s.config.EmailRatePerSec, time.Second)
		if err != nil {
			return err
		}
		if allowed {
			return nil
		}
		timer := time.NewTimer(s.config.EmailPollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (s *notificationService) releaseEmails(ctx context.Context, deliveries []EmailDelivery, failed bool) error {
	ctx = context.WithoutCancel(ctx)
	var errs []error
	for _, delivery := range deliveries {
		if err := s.queue.Release(ctx, delivery, failed); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
