package service_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type notificationRepoStub struct {
	mu         sync.Mutex
	batchSizes []int
}

func (r *notificationRepoStub) CreateFanout(ctx context.Context, params []repository.CreateNotificationParams, batchSize int) ([]model.Notification, error) {
	var created []model.Notification
	for start := 0; start < len(params); start += batchSize {
		batch, err := r.CreateBatch(ctx, params[start:min(start+batchSize, len(params))])
		if err != nil {
			return nil, err
		}
		created = append(created, batch...)
	}
	return created, nil
}

func (r *notificationRepoStub) CreateBatch(_ context.Context, params []repository.CreateNotificationParams) ([]model.Notification, error) {
	r.mu.Lock()
	r.batchSizes = append(r.batchSizes, len(params))
	r.mu.Unlock()
	created := make([]model.Notification, 0, len(params))
	for _, param := range params {
		created = append(created, model.Notification{
			ID: uuid.NewString(), UserID: param.UserID, Type: param.Type, Title: param.Title,
			Body: param.Body, Link: param.Link, CreatedAt: time.Now(),
		})
	}
	return created, nil
}

func (*notificationRepoStub) List(context.Context, string, bool, int, int) ([]model.Notification, int64, error) {
	return nil, 0, nil
}
func (*notificationRepoStub) UnreadCount(context.Context, string) (int64, error) { return 0, nil }
func (*notificationRepoStub) Open(context.Context, string, string) (model.Notification, error) {
	return model.Notification{}, nil
}
func (*notificationRepoStub) MarkReadByLink(context.Context, string, string) (int64, error) {
	return 0, nil
}
func (*notificationRepoStub) Emails(_ context.Context, userIDs []string) (map[string]string, error) {
	emails := make(map[string]string, len(userIDs))
	for _, id := range userIDs {
		emails[id] = id + "@example.com"
	}
	return emails, nil
}

type recordingPublisher struct {
	mu       sync.Mutex
	channels []string
	payloads [][]byte
}

func (p *recordingPublisher) Publish(_ context.Context, channel string, payload []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.channels = append(p.channels, channel)
	p.payloads = append(p.payloads, append([]byte(nil), payload...))
	return nil
}

type testEmailQueue struct {
	mu           sync.Mutex
	messages     []service.EmailMessage
	dequeueSizes []int
}

func (q *testEmailQueue) Enqueue(_ context.Context, messages ...service.EmailMessage) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.messages = append(q.messages, messages...)
	return nil
}

func (q *testEmailQueue) Dequeue(_ context.Context, max int) ([]service.EmailDelivery, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.dequeueSizes = append(q.dequeueSizes, max)
	count := min(max, len(q.messages))
	messages := append([]service.EmailMessage(nil), q.messages[:count]...)
	q.messages = q.messages[count:]
	deliveries := make([]service.EmailDelivery, len(messages))
	for index, message := range messages {
		deliveries[index] = service.EmailDelivery{Message: message, Token: fmt.Sprint(index)}
	}
	return deliveries, nil
}

func (*testEmailQueue) Acknowledge(context.Context, service.EmailDelivery) error   { return nil }
func (*testEmailQueue) Release(context.Context, service.EmailDelivery, bool) error { return nil }
func (*testEmailQueue) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return true, nil
}
func (*testEmailQueue) Check(context.Context, string, int, time.Duration) (bool, error) {
	return true, nil
}

func (q *testEmailQueue) sizes() []int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]int(nil), q.dequeueSizes...)
}

type timedMailer struct {
	mu       sync.Mutex
	messages []service.EmailMessage
	times    []time.Time
}

func (m *timedMailer) Send(_ context.Context, message service.EmailMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, message)
	m.times = append(m.times, time.Now())
	return nil
}

func (m *timedMailer) snapshot() ([]service.EmailMessage, []time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]service.EmailMessage(nil), m.messages...), append([]time.Time(nil), m.times...)
}

func TestNotifyChunksPublishesAndQueues(t *testing.T) {
	repo := new(notificationRepoStub)
	publisher := new(recordingPublisher)
	queue := new(testEmailQueue)
	notifications := service.NewNotificationService(repo, publisher, nil, queue, nil, service.NotificationConfig{
		BatchSize: 2, EmailBatchSize: 50, EmailRatePerSec: 10,
	})
	recipients := []string{uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()}

	err := notifications.Notify(context.Background(), recipients, "friend_request.received", model.NotificationPayload{
		Title: "New request", Body: "Public content", Link: "/friends/requests",
	}, []model.NotificationChannel{model.NotifyChannelInApp, model.NotifyChannelEmail})
	require.NoError(t, err)

	assert.Equal(t, []int{2, 2, 1}, repo.batchSizes)
	assert.Equal(t, []string{
		"notifications:" + recipients[0], "notifications:" + recipients[1], "notifications:" + recipients[2],
		"notifications:" + recipients[3], "notifications:" + recipients[4],
	}, publisher.channels)
	require.Len(t, publisher.payloads, 5)
	for _, payload := range publisher.payloads {
		assert.Contains(t, string(payload), `"title":"New request"`)
		assert.Contains(t, string(payload), `"read":false`)
	}
	assert.Empty(t, queue.sizes(), "Notify does not dequeue mail")
	for index, message := range queue.messages {
		assert.Equal(t, recipients[index]+"@example.com", message.To)
		assert.Equal(t, "New request", message.Subject)
		assert.Equal(t, "Public content", message.Body)
	}
}

func TestNotifyEmailOnlySkipsInAppTransports(t *testing.T) {
	repo := new(notificationRepoStub)
	publisher := new(recordingPublisher)
	queue := new(testEmailQueue)
	notifications := service.NewNotificationService(repo, publisher, nil, queue, nil, service.NotificationConfig{BatchSize: 2})
	recipient := uuid.NewString()

	require.NoError(t, notifications.Notify(context.Background(), []string{recipient}, "password.changed", model.NotificationPayload{
		Title: "Password changed",
	}, []model.NotificationChannel{model.NotifyChannelEmail}))
	assert.Empty(t, repo.batchSizes)
	assert.Empty(t, publisher.channels)
	require.Len(t, queue.messages, 1)
	assert.Equal(t, "Password changed", queue.messages[0].Body, "mail body falls back to the title")
}

func TestNotifyDeduplicatesRecipients(t *testing.T) {
	repo := new(notificationRepoStub)
	publisher := new(recordingPublisher)
	notifications := service.NewNotificationService(repo, publisher, nil, new(testEmailQueue), nil, service.NotificationConfig{BatchSize: 10})
	recipient := uuid.NewString()

	require.NoError(t, notifications.Notify(context.Background(), []string{recipient, recipient}, "test.event", model.NotificationPayload{
		Title: "Once",
	}, []model.NotificationChannel{model.NotifyChannelInApp}))
	assert.Equal(t, []int{1}, repo.batchSizes)
	assert.Len(t, publisher.channels, 1)
}

func TestEmailWorkerBatchesRatesAndStops(t *testing.T) {
	queue := new(testEmailQueue)
	mailer := new(timedMailer)
	for index := range 5 {
		require.NoError(t, queue.Enqueue(context.Background(), service.EmailMessage{
			To: fmt.Sprintf("recipient-%d@example.com", index), Subject: "Subject", Body: "Body",
		}))
	}
	notifications := service.NewNotificationService(new(notificationRepoStub), nil, nil, queue, mailer, service.NotificationConfig{
		BatchSize: 10, EmailBatchSize: 2, EmailRatePerSec: 50,
		EmailPollInterval: time.Millisecond,
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- notifications.RunEmailWorker(ctx) }()

	require.Eventually(t, func() bool {
		messages, _ := mailer.snapshot()
		return len(messages) == 5
	}, 3*time.Second, 5*time.Millisecond)
	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
	messages, _ := mailer.snapshot()
	require.Len(t, messages, 5)
	sizes := queue.sizes()
	require.GreaterOrEqual(t, len(sizes), 3)
	assert.Equal(t, []int{2, 2, 2}, sizes[:3], "each dequeue is capped by email batch size; the third contains the last message")
}
