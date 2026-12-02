package e2e

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

func TestSessionCleanupDeletesOnlyRetainedClosedHistory(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) {
		cfg.Auth.SessionCleanupInterval = 5 * time.Millisecond
		cfg.Auth.SessionHistoryRetention = time.Hour
	})
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{Email: "cleanup@example.com", Username: "cleanup.user", Password: "Password1", TermsVersion: testTermsVersion})
	now := time.Now()
	sessions := map[string]struct {
		id        string
		expiresAt time.Time
		revokedAt *time.Time
	}{
		"active":       {uuid.NewString(), now.Add(time.Hour), nil},
		"freshRevoked": {uuid.NewString(), now.Add(time.Hour), &now},
		"oldRevoked":   {uuid.NewString(), now.Add(time.Hour), timePointer(now.Add(-2 * time.Hour))},
		"expired":      {uuid.NewString(), now.Add(-2 * time.Hour), nil},
	}
	for name, session := range sessions {
		require.NoError(t, app.DB.Exec(`INSERT INTO login_sessions
			(session_id, user_id, refresh_token_hash, expires_at, revoked_at) VALUES (?, ?, ?, ?, ?)`,
			session.id, userID, "hash-"+name, session.expiresAt, session.revokedAt).Error)
	}
	require.NoError(t, app.DB.Exec(`INSERT INTO used_refresh_tokens (refresh_token_hash, session_id, rotated_at)
		VALUES ('active-old-token', ?, ?), ('revoked-old-token', ?, ?), ('expired-old-token', ?, ?)`,
		sessions["active"].id, now.Add(-2*time.Hour), sessions["oldRevoked"].id, now.Add(-2*time.Hour),
		sessions["expired"].id, now.Add(-2*time.Hour)).Error)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Sessions.RunCleanup(ctx) }()
	require.Eventually(t, func() bool {
		var count int64
		require.NoError(t, app.DB.Raw("SELECT count(*) FROM login_sessions WHERE session_id IN (?, ?)",
			sessions["oldRevoked"].id, sessions["expired"].id).Scan(&count).Error)
		return count == 0
	}, time.Second, 5*time.Millisecond)

	for _, name := range []string{"active", "freshRevoked"} {
		var present bool
		require.NoError(t, app.DB.Raw("SELECT EXISTS (SELECT 1 FROM login_sessions WHERE session_id = ?)", sessions[name].id).Scan(&present).Error)
		assert.True(t, present, "%s session must survive cleanup", name)
	}
	var usedTokens int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM used_refresh_tokens").Scan(&usedTokens).Error)
	assert.Equal(t, int64(1), usedTokens, "old replay history on an active session is retained; closed history cascades away")
	var activeToken bool
	require.NoError(t, app.DB.Raw("SELECT EXISTS (SELECT 1 FROM used_refresh_tokens WHERE refresh_token_hash = 'active-old-token')").Scan(&activeToken).Error)
	assert.True(t, activeToken)

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("session cleanup did not stop")
	}
}

func timePointer(value time.Time) *time.Time { return &value }
