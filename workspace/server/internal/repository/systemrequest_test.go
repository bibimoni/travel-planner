package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/database"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

// Ticket 03 left one hole: when a cancel (or a run error) wins before the run's answer is
// written, the late answer was inserted with status `streaming` and nothing corrected it,
// because the first terminal write had already happened. The answer message must instead be
// born in the terminal state of the request it belongs to.
func TestSaveAnswerWritesATerminalStatusWhenTheRequestAlreadyEnded(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, dsn, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	repo := repository.NewSystemRequestRepository(db)

	for _, tc := range []struct {
		name   string
		status model.RequestStatus
		want   string
	}{
		{name: "cancelled", status: model.RequestCancelled, want: model.AIMessageCancelled},
		{name: "failed", status: model.RequestFailed, want: model.AIMessageFailed},
		{name: "completed", status: model.RequestCompleted, want: model.AIMessageCompleted},
		// Still processing: the answer streams and the run's own completion closes it.
		{name: "processing", status: model.RequestProcessing, want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requestID, senderID := seedLateAnswerRequest(t, db, tc.status)

			require.NoError(t, repo.SaveAnswer(ctx, repository.AnswerTurn{
				RequestID: requestID, SenderID: senderID, Asked: "Câu hỏi",
				Answer: "câu trả lời tới muộn",
			}))

			var status string
			var finishedAt *time.Time
			require.NoError(t, db.Raw(`SELECT a.status::text, a.finished_at FROM system_requests r
				JOIN ai_messages a ON a.message_id = r.result_message_id
				WHERE r.request_id = ?`, requestID).Row().Scan(&status, &finishedAt))

			if tc.want == "" {
				assert.Equal(t, model.AIMessageStreaming, status, "a running request's answer still streams")
				assert.Nil(t, finishedAt)
				return
			}
			assert.Equal(t, tc.want, status, "a late answer is born terminal, never left streaming")
			assert.NotNil(t, finishedAt, "a terminal answer records when it ended")
		})
	}
}

// A cancel can commit after SaveAnswer reads `processing` but before the answer insert.
// The request row lock must make Finish wait, so its terminal answer update cannot be lost.
func TestSaveAnswerRacingCancelEndsCancelled(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.NewPostgres(ctx, dsn, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	repo := repository.NewSystemRequestRepository(db)
	requestID, senderID := seedLateAnswerRequest(t, db, model.RequestProcessing)
	adminDSN := os.Getenv("MIGRATE_DATABASE_URL")
	if adminDSN == "" {
		t.Skip("MIGRATE_DATABASE_URL not set for the pause-trigger fixture")
	}
	admin, err := database.NewPostgres(ctx, adminDSN, time.Second, database.PoolConfig{})
	require.NoError(t, err)
	adminSQL, err := admin.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, adminSQL.Close()) })

	// Holding the answer insert open makes SaveAnswer's read/insert window deterministic.
	require.NoError(t, admin.Exec(`CREATE OR REPLACE FUNCTION t05_pause_streaming_answer() RETURNS trigger AS $$
		BEGIN
			IF NEW.status = 'streaming' THEN PERFORM pg_sleep(0.5); END IF;
			RETURN NEW;
		END $$ LANGUAGE plpgsql`).Error)
	require.NoError(t, admin.Exec(`CREATE TRIGGER t05_pause_streaming_answer BEFORE INSERT ON ai_messages
		FOR EACH ROW EXECUTE FUNCTION t05_pause_streaming_answer()`).Error)
	t.Cleanup(func() {
		admin.Exec(`DROP TRIGGER IF EXISTS t05_pause_streaming_answer ON ai_messages`)
		admin.Exec(`DROP FUNCTION IF EXISTS t05_pause_streaming_answer()`)
	})

	saved := make(chan error, 1)
	go func() {
		saved <- repo.SaveAnswer(ctx, repository.AnswerTurn{
			RequestID: requestID, SenderID: senderID, Asked: "Câu hỏi", Answer: "câu trả lời đang tới",
		})
	}()
	require.Eventually(t, func() bool {
		var inserts int
		if err := db.Raw(`SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND pid <> pg_backend_pid()
			AND lower(query) LIKE '%insert into%ai_messages%'`).Scan(&inserts).Error; err != nil {
			return false
		}
		return inserts > 0
	}, 2*time.Second, 10*time.Millisecond, "SaveAnswer never reached its held answer insert")

	finished, err := repo.Finish(ctx, repository.FinishSystemRequestParams{
		ID: requestID, Status: model.RequestCancelled, AnswerStatus: model.AIMessageCancelled,
	})
	require.NoError(t, err)
	require.True(t, finished)
	require.NoError(t, <-saved)

	var requestStatus, answerStatus string
	require.NoError(t, db.Raw(`SELECT r.status::text, a.status::text FROM system_requests r
		JOIN ai_messages a ON a.message_id = r.result_message_id WHERE r.request_id = ?`, requestID).
		Row().Scan(&requestStatus, &answerStatus))
	assert.Equal(t, string(model.RequestCancelled), requestStatus)
	assert.Equal(t, model.AIMessageCancelled, answerStatus, "the late answer must not remain streaming")
}

// seedLateAnswerRequest inserts a request that already reached `status` with no answer yet,
// the state a cancel or a run error leaves behind.
func seedLateAnswerRequest(t *testing.T, db *gorm.DB, status model.RequestStatus) (requestID, senderID string) {
	t.Helper()
	senderID = seedTripCreator(t, db)
	requestID = uuid.NewString()
	conversationID := "!late-" + requestID + ":test"
	groupID := uuid.NewString()
	require.NoError(t, db.Exec(`INSERT INTO groups (group_id) VALUES (?)`, groupID).Error)
	require.NoError(t, db.Exec(`INSERT INTO conversations (conversation_id, group_id) VALUES (?, ?)`,
		conversationID, groupID).Error)
	require.NoError(t, db.Exec(`INSERT INTO system_requests
		(request_id, sender_id, conversation_id, visibility, kind, body, status, finished_at)
		VALUES (?, ?, ?, 'private', 'question', 'Câu hỏi', ?, now())`,
		requestID, senderID, conversationID, status).Error)
	t.Cleanup(func() {
		// Ordered in one transaction: conversations reference the group, so the group can
		// only go after them, and a bare sequence of Exec calls would leak the group.
		err := db.Transaction(func(tx *gorm.DB) error {
			// The request points at its answer message, so it must go before the messages.
			if err := tx.Exec(`DELETE FROM system_requests WHERE request_id = ?`, requestID).Error; err != nil {
				return err
			}
			for _, statement := range []string{
				`DELETE FROM ai_messages WHERE message_id LIKE '` + requestID + `%'`,
				`DELETE FROM tool_calls WHERE message_id LIKE '` + requestID + `%'`,
				`DELETE FROM system_messages WHERE message_id LIKE '` + requestID + `%'`,
				`DELETE FROM member_messages WHERE message_id LIKE '` + requestID + `%'`,
				`DELETE FROM messages WHERE message_id LIKE '` + requestID + `%'`,
			} {
				if err := tx.Exec(statement).Error; err != nil {
					return err
				}
			}
			if err := tx.Exec(`DELETE FROM conversations WHERE conversation_id = ?`, conversationID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`DELETE FROM groups WHERE group_id = ?`, groupID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`DELETE FROM travelers WHERE user_id = ?`, senderID).Error; err != nil {
				return err
			}
			return tx.Exec(`DELETE FROM users WHERE user_id = ?`, senderID).Error
		})
		require.NoError(t, err, "clean up the late-answer fixture")
	})
	return requestID, senderID
}
