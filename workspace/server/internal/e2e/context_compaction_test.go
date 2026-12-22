package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

func contextSummaryEvent(t *testing.T, call harnessCall, summary string) string {
	t.Helper()
	last, ok := call.Input["last_folded_request_id"].(string)
	require.True(t, ok && last != "", "a compacted run must name its last folded request")
	revision, ok := call.Input["context_summary_revision"].(float64)
	require.True(t, ok, "a compacted run must carry its original summary revision")
	event := map[string]any{"type": "CUSTOM", "name": "context_summary", "value": map[string]any{
		"summary": summary, "last_folded_request_id": last, "base_revision": int64(revision),
	}}
	encoded, err := json.Marshal(event)
	require.NoError(t, err)
	return string(encoded)
}

func finishWithContextSummary(t *testing.T, app *testApp, poller *fakePoller, call harnessCall, summary string, failed bool) {
	t.Helper()
	terminal := runFinished(call.RunID)
	if failed {
		terminal = `{"type":"RUN_ERROR","threadId":"t","runId":"` + call.RunID + `","message":"force a retry"}`
	}
	require.Equal(t, http.StatusOK, poller.postEvents(t, call, runStarted(call.RunID), contextSummaryEvent(t, call, summary), terminal))
}

func storedContextSummary(t *testing.T, app *testApp, member requestUser) (string, int64, string) {
	t.Helper()
	var row struct {
		Summary  string
		Revision int64
		LastID   string `gorm:"column:last_folded_request_id"`
	}
	require.NoError(t, app.DB.Raw(`SELECT summary, revision, last_folded_request_id FROM context_summaries
		WHERE sender_id = ?`, member.id).Scan(&row).Error)
	return row.Summary, row.Revision, row.LastID
}

// TestUC_05_0007_Extra_ContextCompactionUsesRecentThenOriginalRetrySummary covers the
// cross-run boundary end to end: real HTTP and Postgres/Redis, with only Pi replaced.
func TestUC_05_0007_Extra_ContextCompactionUsesRecentThenOriginalRetrySummary(t *testing.T) {
	app, poller := newRequestApp(t, func(cfg *config.Config) {
		cfg.Agent.Context.MaxInputTokens = 600
		cfg.Agent.Context.CompactAtTokens = 320
		cfg.Agent.Context.KeepRecentTokens = 100
		cfg.Agent.Context.SummaryMaxTokens = 60
		cfg.Agent.Context.RawToolResults = 1
		cfg.Agent.Context.SystemPrompt = "system"
	})
	member := seedRequestUser(t, app, "context-compaction", "An")
	var firstCompact harnessCall
	var firstBody string
	for i := 0; i < 6; i++ {
		body := fmt.Sprintf("turn-%d-%s", i, strings.Repeat("budget history ", 12))
		if i == 0 {
			firstBody = body
		}
		var claimed harnessCall
		sendRequest(t, app, member.token, member.tripID, runAgentInput("", body), func() {
			claimed = poller.next(t)
			if _, compact := claimed.Input["fold"]; compact {
				firstCompact = claimed
				finishWithContextSummary(t, app, poller, claimed, "FIRST SUMMARY: budget 1000000, !P1", false)
				return
			}
			require.Equal(t, http.StatusOK, answerWith(t, poller, claimed, "answer-"+body))
		})
		if firstCompact.RunID != "" {
			break
		}
	}
	require.NotEmpty(t, firstCompact.RunID, "history never crossed compact_at_tokens")
	summary, revision, lastID := storedContextSummary(t, app, member)
	assert.Equal(t, "FIRST SUMMARY: budget 1000000, !P1", summary)
	assert.Equal(t, int64(1), revision)
	assert.Equal(t, firstCompact.Input["last_folded_request_id"], lastID)

	var next harnessCall
	secondBody := "next-after-summary-" + strings.Repeat("new request details ", 12)
	sendRequest(t, app, member.token, member.tripID, runAgentInput("", secondBody), func() {
		next = poller.next(t)
		assert.Equal(t, summary, next.Input["previous_summary"])
		assert.Equal(t, summary, next.Input["context_summary"])
		assert.NotContains(t, callJSON(t, next), firstBody, "already folded raw turns must not be replayed beside their summary")
		assert.Contains(t, callJSON(t, next), "recent", "only the recent window and new turn remain raw")
		finishWithContextSummary(t, app, poller, next, "SECOND SUMMARY: budget 2000000, !P1", true)
	})
	summary, revision, _ = storedContextSummary(t, app, member)
	require.Equal(t, "SECOND SUMMARY: budget 2000000, !P1", summary)
	require.Equal(t, int64(2), revision)

	var retry harnessCall
	sendRequest(t, app, member.token, member.tripID, nil, func() {
		retry = poller.next(t)
		assert.NotEqual(t, next.RunID, retry.RunID, "retry is a new run linked to the original")
		assert.Equal(t, "FIRST SUMMARY: budget 1000000, !P1", retry.Input["previous_summary"],
			"retry must use its original run's summary, not the newer stored checkpoint")
		assert.Equal(t, "FIRST SUMMARY: budget 1000000, !P1", retry.Input["context_summary"])
		assert.Equal(t, next.Input["fold"], retry.Input["fold"])
		finishWithContextSummary(t, app, poller, retry, "STALE RETRY SUMMARY MUST NOT OVERWRITE", false)
	})
	assert.NotEmpty(t, retry.RunID)
	summary, revision, _ = storedContextSummary(t, app, member)
	assert.Equal(t, "SECOND SUMMARY: budget 2000000, !P1", summary, "a stale retry cannot overwrite a newer revision")
	assert.Equal(t, int64(2), revision)
}

func callJSON(t *testing.T, call harnessCall) string {
	t.Helper()
	encoded, err := json.Marshal(call.Input)
	require.NoError(t, err)
	return string(encoded)
}
