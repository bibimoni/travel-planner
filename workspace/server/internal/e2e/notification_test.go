package e2e

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type notificationView struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Link      string     `json:"link"`
	Read      bool       `json:"read"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type notificationListEnvelope struct {
	Success bool `json:"success"`
	Data    struct {
		Items    []notificationView `json:"items"`
		Page     int                `json:"page"`
		PageSize int                `json:"page_size"`
		Total    int64              `json:"total"`
	} `json:"data"`
	Code string `json:"code"`
}

type notificationOpenEnvelope struct {
	Success bool `json:"success"`
	Data    struct {
		notificationView
		Available bool `json:"available"`
	} `json:"data"`
	Code string `json:"code"`
}

func TestUC_05_0014_Basic_ListOpenAndReadByLink(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	owner := seedNotificationUser(t, app, "owner@example.com", "owner")
	other := seedNotificationUser(t, app, "other@example.com", "other")

	notifyForTest(t, app, []string{owner.id, other.id}, "conversation.shared", model.NotificationPayload{
		Title: "Linked", Body: "Public conversation summary", Link: "/conversations/shared",
	})
	notifyForTest(t, app, []string{owner.id}, "conversation.shared", model.NotificationPayload{
		Title: "Older", Body: "Older public summary", Link: "/conversations/shared",
	})
	notifyForTest(t, app, []string{owner.id}, model.NotificationEventFriendRequestReceived, model.NotificationPayload{
		Title: "Newest", Body: "A public profile sent a request", Link: "/friends/requests",
	})
	for title, age := range map[string]time.Duration{"Newest": time.Minute, "Linked": 2 * time.Minute, "Older": 3 * time.Minute} {
		require.NoError(t, app.DB.Exec("UPDATE notifications SET created_at = ? WHERE title = ?", time.Now().Add(-age), title).Error)
	}

	first := authorizedJSON(t, app, owner.token, http.MethodGet, "/api/v1/notifications?page=1&page_size=2", nil)
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	list := decodeNotificationList(t, first)
	require.True(t, list.Success)
	assert.Equal(t, 1, list.Data.Page)
	assert.Equal(t, 2, list.Data.PageSize)
	assert.Equal(t, int64(3), list.Data.Total)
	require.Len(t, list.Data.Items, 2)
	assert.Equal(t, "Newest", list.Data.Items[0].Title)
	assert.Equal(t, "Linked", list.Data.Items[1].Title)
	assert.False(t, list.Data.Items[0].Read)
	assert.Nil(t, list.Data.Items[0].ReadAt)
	assert.False(t, list.Data.Items[0].CreatedAt.IsZero())
	assert.NotContains(t, first.Body.String(), "password_hash")
	assert.NotContains(t, first.Body.String(), "private_fields")
	assert.NotContains(t, first.Body.String(), "owner@example.com")

	second := authorizedJSON(t, app, owner.token, http.MethodGet, "/api/v1/notifications?page=2&page_size=2", nil)
	require.Equal(t, http.StatusOK, second.Code, second.Body.String())
	pageTwo := decodeNotificationList(t, second)
	require.Len(t, pageTwo.Data.Items, 1)
	assert.Equal(t, "Older", pageTwo.Data.Items[0].Title)
	assert.Equal(t, int64(3), pageTwo.Data.Total)

	otherList := authorizedJSON(t, app, other.token, http.MethodGet, "/api/v1/notifications", nil)
	require.Equal(t, http.StatusOK, otherList.Code, otherList.Body.String())
	otherPage := decodeNotificationList(t, otherList)
	require.Len(t, otherPage.Data.Items, 1)
	assert.Equal(t, "Linked", otherPage.Data.Items[0].Title)

	count := authorizedJSON(t, app, owner.token, http.MethodGet, "/api/v1/notifications/unread-count", nil)
	require.Equal(t, http.StatusOK, count.Code, count.Body.String())
	assert.Equal(t, int64(3), decodeCount(t, count.Body.Bytes()))

	linkedID := notificationIDForUser(t, app, owner.id, "Linked")
	opened := authorizedJSON(t, app, owner.token, http.MethodPost, "/api/v1/notifications/"+linkedID+"/open", nil)
	require.Equal(t, http.StatusOK, opened.Code, opened.Body.String())
	open := decodeNotificationOpen(t, opened)
	assert.Equal(t, linkedID, open.Data.ID)
	assert.Equal(t, "Public conversation summary", open.Data.Body)
	assert.Equal(t, "/conversations/shared", open.Data.Link)
	assert.True(t, open.Data.Read)
	assert.NotNil(t, open.Data.ReadAt)
	assert.True(t, open.Data.Available)

	forbiddenOpen := authorizedJSON(t, app, other.token, http.MethodPost, "/api/v1/notifications/"+notificationIDForUser(t, app, owner.id, "Newest")+"/open", nil)
	assert.Equal(t, http.StatusNotFound, forbiddenOpen.Code)
	assert.False(t, notificationIsRead(t, app, owner.id, "Newest"), "another account cannot change this notification")
	assert.Equal(t, int64(2), decodeCount(t, authorizedJSON(t, app, owner.token, http.MethodGet, "/api/v1/notifications/unread-count", nil).Body.Bytes()))

	readByLink := authorizedJSON(t, app, owner.token, http.MethodPost, "/api/v1/notifications/read-by-link", map[string]any{"link": "/conversations/shared"})
	require.Equal(t, http.StatusOK, readByLink.Code, readByLink.Body.String())
	assert.Equal(t, int64(1), decodeCount(t, readByLink.Body.Bytes()), "only the remaining unread matching notification changes")
	assert.True(t, notificationIsRead(t, app, owner.id, "Older"))
	assert.False(t, notificationIsRead(t, app, other.id, "Linked"), "the same link on another account stays unread")
	assert.Equal(t, int64(1), decodeCount(t, authorizedJSON(t, app, owner.token, http.MethodGet, "/api/v1/notifications/unread-count", nil).Body.Bytes()))

	unauthenticated := postJSON(t, app, http.MethodGet, "/api/v1/notifications", nil)
	assert.Equal(t, http.StatusUnauthorized, unauthenticated.Code)
	manual := authorizedJSON(t, app, owner.token, http.MethodPost, "/api/v1/notifications/"+linkedID+"/read", nil)
	assert.Equal(t, http.StatusNotFound, manual.Code, "there is no manual mark-read route")
}

func TestUC_05_0014_Alternative_UnreadFilter(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	user := seedNotificationUser(t, app, "filter@example.com", "filter")
	notifyForTest(t, app, []string{user.id}, "test.read", model.NotificationPayload{Title: "Already read"})
	notifyForTest(t, app, []string{user.id}, "test.unread", model.NotificationPayload{Title: "Still unread"})
	opened := authorizedJSON(t, app, user.token, http.MethodPost, "/api/v1/notifications/"+notificationIDForUser(t, app, user.id, "Already read")+"/open", nil)
	require.Equal(t, http.StatusOK, opened.Code, opened.Body.String())

	filtered := authorizedJSON(t, app, user.token, http.MethodGet, "/api/v1/notifications?unread=true", nil)
	require.Equal(t, http.StatusOK, filtered.Code, filtered.Body.String())
	list := decodeNotificationList(t, filtered)
	require.Len(t, list.Data.Items, 1)
	assert.Equal(t, "Still unread", list.Data.Items[0].Title)
	assert.False(t, list.Data.Items[0].Read)
	assert.Equal(t, int64(1), list.Data.Total)
}

func TestUC_05_0014_Alternative_TargetUnavailable(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	user := seedNotificationUser(t, app, "unavailable@example.com", "unavailable")
	notifyForTest(t, app, []string{user.id}, "target.deleted", model.NotificationPayload{
		Title: "Kept content", Body: "The target was deleted",
	})

	opened := authorizedJSON(t, app, user.token, http.MethodPost, "/api/v1/notifications/"+notificationIDForUser(t, app, user.id, "Kept content")+"/open", nil)
	require.Equal(t, http.StatusOK, opened.Code, opened.Body.String())
	open := decodeNotificationOpen(t, opened)
	assert.Equal(t, "The target was deleted", open.Data.Body)
	assert.False(t, open.Data.Available)
	assert.True(t, open.Data.Read)
}

func TestUC_05_0014_Exception_ListFailureCanRetry(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	user := seedNotificationUser(t, app, "retry@example.com", "retry")
	notifyForTest(t, app, []string{user.id}, "test.retry", model.NotificationPayload{Title: "Previously loaded"})
	loaded := authorizedJSON(t, app, user.token, http.MethodGet, "/api/v1/notifications", nil)
	require.Equal(t, http.StatusOK, loaded.Code, loaded.Body.String())
	retained := loaded.Body.String()

	require.NoError(t, app.DB.Exec("ALTER TABLE notifications RENAME TO notifications_temporarily_unavailable").Error)
	failed := authorizedJSON(t, app, user.token, http.MethodGet, "/api/v1/notifications", nil)
	assert.Equal(t, http.StatusInternalServerError, failed.Code)
	assert.Equal(t, "INTERNAL_ERROR", decodeAuthResponse(t, failed).Code)
	assert.NotContains(t, failed.Body.String(), "notifications_temporarily_unavailable")
	assert.Contains(t, retained, "Previously loaded", "the client can retain what it already loaded")
	require.NoError(t, app.DB.Exec("ALTER TABLE notifications_temporarily_unavailable RENAME TO notifications").Error)

	retried := authorizedJSON(t, app, user.token, http.MethodGet, "/api/v1/notifications", nil)
	require.Equal(t, http.StatusOK, retried.Code, retried.Body.String())
	assert.Equal(t, retained, retried.Body.String())
}

func TestUC_05_0014_Extra_FanoutExceedsInsertBatch(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) { cfg.Notifications.BatchSize = 2 })
	seedTerms(t, app, testTermsVersion)
	users := make([]notificationTestUser, 0, 5)
	recipients := make([]string, 0, 5)
	for index := range 5 {
		user := seedNotificationUser(t, app, fmt.Sprintf("fanout-%d@example.com", index), fmt.Sprintf("fanout.%d", index))
		users = append(users, user)
		recipients = append(recipients, user.id)
	}
	notifyForTest(t, app, recipients, model.NotificationEventFriendRequestAccepted, model.NotificationPayload{Title: "Fan-out complete"})

	for _, user := range users {
		response := authorizedJSON(t, app, user.token, http.MethodGet, "/api/v1/notifications", nil)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		list := decodeNotificationList(t, response)
		require.Len(t, list.Data.Items, 1, user.id)
		assert.Equal(t, "Fan-out complete", list.Data.Items[0].Title)
	}
	var stored int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM notifications WHERE title = ?", "Fan-out complete").Scan(&stored).Error)
	assert.Equal(t, int64(5), stored)
}

func TestUC_05_0014_Extra_FanoutRollsBackAndRetriesWithoutDuplicates(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) { cfg.Notifications.BatchSize = 2 })
	seedTerms(t, app, testTermsVersion)
	recipients := make([]string, 5)
	for index := range recipients {
		recipients[index] = seedAuthUser(t, app, authUserFixture{
			Email: fmt.Sprintf("atomic-fanout-%d@example.com", index), Username: fmt.Sprintf("atomic.fanout.%d", index),
			Password: "Password1", TermsVersion: testTermsVersion,
		})
	}
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION fail_third_atomic_notification() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF (SELECT count(*) FROM notifications WHERE title = 'Atomic fan-out') >= 2 THEN
				RAISE EXCEPTION 'forced middle notification batch failure';
			END IF;
			RETURN NEW;
		END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER fail_third_atomic_notification BEFORE INSERT ON notifications
		FOR EACH ROW EXECUTE FUNCTION fail_third_atomic_notification()`).Error)

	streamCtx, stopStream := context.WithCancel(context.Background())
	defer stopStream()
	streams := make([]<-chan []byte, 0, len(recipients))
	subscriber := platform.NewRedisSubscriber(app.Redis)
	for _, recipient := range recipients {
		messages, err := subscriber.Subscribe(streamCtx, "notifications:"+recipient)
		require.NoError(t, err)
		streams = append(streams, messages)
	}
	err := app.Notifications.Notify(context.Background(), recipients, "test.atomic", model.NotificationPayload{Title: "Atomic fan-out"}, []model.NotificationChannel{model.NotifyChannelInApp})
	require.Error(t, err)
	var stored int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM notifications WHERE title = ?", "Atomic fan-out").Scan(&stored).Error)
	assert.Zero(t, stored, "the failed middle batch rolls back earlier batches too")
	for _, messages := range streams {
		select {
		case message := <-messages:
			t.Fatalf("an uncommitted fan-out was published: %s", message)
		case <-time.After(50 * time.Millisecond):
		}
	}

	require.NoError(t, app.DB.Exec("DROP FUNCTION fail_third_atomic_notification() CASCADE").Error)
	notifyForTest(t, app, recipients, "test.atomic", model.NotificationPayload{Title: "Atomic fan-out"})
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM notifications WHERE title = ?", "Atomic fan-out").Scan(&stored).Error)
	assert.Equal(t, int64(5), stored, "retrying the failed event stores each recipient exactly once")
	for _, messages := range streams {
		select {
		case <-messages:
		case <-time.After(time.Second):
			t.Fatal("committed notification was not published")
		}
	}
}

func TestUC_05_0014_Extra_SSEPublishesToEveryOpenTab(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	user := seedNotificationUser(t, app, "live@example.com", "live")
	server := httptest.NewServer(app.Handler)
	t.Cleanup(server.Close)
	first := openNotificationStream(t, server, user.token)
	second := openNotificationStream(t, server, user.token)

	notifyForTest(t, app, []string{user.id}, model.NotificationEventFriendRequestReceived, model.NotificationPayload{
		Title: "Live request", Body: "Arrives without a refresh", Link: "/friends/requests",
	})
	for _, stream := range []*notificationStream{first, second} {
		event := readNotificationEvent(t, stream.reader)
		assert.Contains(t, event, "event: notification\n")
		var view notificationView
		require.NoError(t, json.Unmarshal([]byte(sseData(t, event)), &view), event)
		assert.Equal(t, "Live request", view.Title)
		assert.Equal(t, "Arrives without a refresh", view.Body)
		assert.False(t, view.Read)
		assert.NotEmpty(t, view.ID)
	}
}

func TestUC_05_0014_Extra_SlowStreamClosesOnBufferOverflow(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) { cfg.Notifications.StreamBufferSize = 1 })
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{Email: "slow-stream@example.com", Username: "slow.stream", Password: "Password1", TermsVersion: testTermsVersion})
	var logs bytes.Buffer
	streamCtx, cancel := context.WithCancel(logger.WithContext(context.Background(), zerolog.New(&logs)))
	defer cancel()
	events, err := app.Notifications.Stream(streamCtx, userID)
	require.NoError(t, err)
	notifyForTest(t, app, []string{userID}, "test.slow", model.NotificationPayload{Title: "Buffered"})
	notifyForTest(t, app, []string{userID}, "test.slow", model.NotificationPayload{Title: "Second"})
	notifyForTest(t, app, []string{userID}, "test.slow", model.NotificationPayload{Title: "Overflow"})

	first, ok := <-events
	require.True(t, ok)
	assert.Equal(t, "Buffered", first.Title)
	select {
	case _, ok := <-events:
		assert.False(t, ok, "the overflowing event closes the stream instead of disappearing silently")
	case <-time.After(time.Second):
		t.Fatal("slow stream did not close after its bounded buffer overflowed")
	}
	assert.Contains(t, logs.String(), "close slow notification stream: buffer full")
}

func TestUC_05_0014_Extra_SSEHeartbeatRechecksSessionAndLock(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query string
	}{
		{name: "revoked session", query: "UPDATE login_sessions SET revoked_at = NOW() WHERE user_id = ?"},
		{name: "expired session", query: "UPDATE login_sessions SET expires_at = NOW() - INTERVAL '1 second' WHERE user_id = ?"},
		{name: "locked account", query: "UPDATE users SET is_locked = TRUE WHERE user_id = ?"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, func(cfg *config.Config) { cfg.Notifications.HeartbeatInterval = 20 * time.Millisecond })
			seedTerms(t, app, testTermsVersion)
			user := seedNotificationUser(t, app, strings.ReplaceAll(tc.name, " ", ".")+"@example.com", strings.ReplaceAll(tc.name, " ", "."))
			server := httptest.NewServer(app.Handler)
			t.Cleanup(server.Close)
			stream := openNotificationStream(t, server, user.token)

			heartbeat := readNotificationEvent(t, stream.reader)
			assert.Equal(t, ": heartbeat\n\n", heartbeat)
			require.NoError(t, app.DB.Exec(tc.query, user.id).Error)
			assertNotificationStreamCloses(t, stream.reader)
		})
	}
}

func TestUC_05_0014_Extra_EmailWorkerDeliversQueuedBatches(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) {
		cfg.Notifications.Email.BatchSize = 2
		cfg.Notifications.Email.RatePerSec = 50
	})
	seedTerms(t, app, testTermsVersion)
	first := seedNotificationUser(t, app, "mail-one@example.com", "mail.one")
	second := seedNotificationUser(t, app, "mail-two@example.com", "mail.two")
	notifyForTest(t, app, []string{first.id, second.id}, "password.changed", model.NotificationPayload{
		Title: "Password changed", Body: "Your password changed", Link: "/me/sessions",
	}, model.NotifyChannelEmail)
	assert.Empty(t, app.Mailer.Messages(), "Notify queues mail without waiting for SMTP")

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() { workerDone <- app.Notifications.RunEmailWorker(workerCtx) }()
	require.Eventually(t, func() bool { return len(app.Mailer.Messages()) == 2 }, 3*time.Second, 10*time.Millisecond)
	messages := app.Mailer.Messages()
	assert.ElementsMatch(t, []string{"mail-one@example.com", "mail-two@example.com"}, []string{messages[0].To, messages[1].To})
	for _, message := range messages {
		assert.Equal(t, "Password changed", message.Subject)
		assert.Equal(t, "Your password changed", message.Body)
	}
	list := authorizedJSON(t, app, first.token, http.MethodGet, "/api/v1/notifications", nil)
	require.Equal(t, http.StatusOK, list.Code, list.Body.String())
	assert.Empty(t, decodeNotificationList(t, list).Data.Items, "email-only notification is not an in-app row")

	stopWorker()
	select {
	case err := <-workerDone:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("email worker did not stop cleanly")
	}
	queued, err := app.EmailQueue.Dequeue(context.Background(), 10)
	require.NoError(t, err)
	assert.Empty(t, queued)
}

func TestUC_05_0014_Extra_EmailRateIsGlobalAcrossWorkers(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	recipients := make([]string, 7)
	for index := range recipients {
		recipients[index] = seedAuthUser(t, app, authUserFixture{
			Email: fmt.Sprintf("rate-%d@example.com", index), Username: fmt.Sprintf("rate.%d", index), Password: "Password1", TermsVersion: testTermsVersion,
		})
	}
	notifyForTest(t, app, recipients, "password.changed", model.NotificationPayload{Title: "Rate limited", Body: "Body"}, model.NotifyChannelEmail)
	workerConfig := service.NotificationConfig{EmailBatchSize: 1, EmailRatePerSec: 3, EmailPollInterval: 5 * time.Millisecond}
	repository := repository.NewNotificationRepository(app.DB)
	firstWorker := service.NewNotificationService(repository, nil, nil, app.EmailQueue, app.Mailer, workerConfig)
	secondWorker := service.NewNotificationService(repository, nil, nil, app.EmailQueue, app.Mailer, workerConfig)
	ctx, stopWorkers := context.WithCancel(context.Background())
	defer stopWorkers()
	done := make(chan error, 2)
	started := time.Now()
	go func() { done <- firstWorker.RunEmailWorker(ctx) }()
	go func() { done <- secondWorker.RunEmailWorker(ctx) }()

	require.Eventually(t, func() bool { return len(app.Mailer.Messages()) == len(recipients) }, 8*time.Second, 10*time.Millisecond)
	assert.GreaterOrEqual(t, time.Since(started), 1800*time.Millisecond, "two workers share one three-per-second Redis window")
	stopWorkers()
	for range 2 {
		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(time.Second):
			t.Fatal("email worker did not stop cleanly")
		}
	}
}

type notificationTestUser struct {
	id    string
	token string
}

func seedNotificationUser(t *testing.T, app *testApp, email, username string) notificationTestUser {
	t.Helper()
	id := seedAuthUser(t, app, authUserFixture{Email: email, Username: username, Password: "Password1", TermsVersion: testTermsVersion})
	auth, _ := loginForTest(t, app, username)
	return notificationTestUser{id: id, token: auth.Data.AccessToken}
}

func notifyForTest(t *testing.T, app *testApp, recipients []string, eventType model.NotificationEventType, payload model.NotificationPayload, channels ...model.NotificationChannel) {
	t.Helper()
	if len(channels) == 0 {
		channels = []model.NotificationChannel{model.NotifyChannelInApp}
	}
	require.NoError(t, app.Notifications.Notify(context.Background(), recipients, eventType, payload, channels))
}

func decodeNotificationList(t *testing.T, response *httptest.ResponseRecorder) notificationListEnvelope {
	t.Helper()
	var envelope notificationListEnvelope
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &envelope), response.Body.String())
	return envelope
}

func decodeNotificationOpen(t *testing.T, response *httptest.ResponseRecorder) notificationOpenEnvelope {
	t.Helper()
	var envelope notificationOpenEnvelope
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &envelope), response.Body.String())
	return envelope
}

func decodeCount(t *testing.T, body []byte) int64 {
	t.Helper()
	var envelope struct {
		Data struct {
			Count int64 `json:"count"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(body, &envelope), string(body))
	return envelope.Data.Count
}

func notificationIDForUser(t *testing.T, app *testApp, userID, title string) string {
	t.Helper()
	var id string
	require.NoError(t, app.DB.Raw("SELECT notification_id FROM notifications WHERE user_id = ? AND title = ?", userID, title).Scan(&id).Error)
	require.NotEmpty(t, id)
	return id
}

func notificationIsRead(t *testing.T, app *testApp, userID, title string) bool {
	t.Helper()
	var read bool
	require.NoError(t, app.DB.Raw("SELECT read_at IS NOT NULL FROM notifications WHERE user_id = ? AND title = ?", userID, title).Scan(&read).Error)
	return read
}

type notificationStream struct {
	body   *http.Response
	reader *bufio.Reader
}

func openNotificationStream(t *testing.T, server *httptest.Server, token string) *notificationStream {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/notifications/stream", nil)
	require.NoError(t, err)
	request.Header.Set(common.HeaderAuthorization, common.AuthorizationSchemeBearer+" "+token)
	request.Header.Set(common.HeaderAccept, common.ContentTypeEventStream)
	response, err := server.Client().Do(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, common.ContentTypeEventStream, response.Header.Get(common.HeaderContentType))
	t.Cleanup(func() {
		cancel()
		require.NoError(t, response.Body.Close())
	})
	return &notificationStream{body: response, reader: bufio.NewReader(response.Body)}
}

func assertNotificationStreamCloses(t *testing.T, reader *bufio.Reader) {
	t.Helper()
	for {
		_, err := reader.ReadString('\n')
		if err == nil {
			continue
		}
		require.ErrorIs(t, err, io.EOF)
		return
	}
}

func readNotificationEvent(t *testing.T, reader *bufio.Reader) string {
	t.Helper()
	var event strings.Builder
	for {
		line, err := reader.ReadString('\n')
		require.NoError(t, err, event.String())
		event.WriteString(line)
		if line == "\n" {
			return event.String()
		}
	}
}

func sseData(t *testing.T, event string) string {
	t.Helper()
	for line := range strings.SplitSeq(event, "\n") {
		if data, ok := strings.CutPrefix(line, "data: "); ok {
			return data
		}
	}
	t.Fatal("SSE event has no data", event)
	return ""
}
