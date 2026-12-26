package usecase

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func contextTestConfig() ContextConfig {
	return ContextConfig{
		MaxInputTokens: 200, CompactAtTokens: 80, KeepRecentTokens: 30,
		SummaryMaxTokens: 50, RawToolResults: 1,
	}
}

func historyRequest(id, body, answer string) model.SystemRequest {
	return model.SystemRequest{ID: id, Body: body, Answer: answer, Status: model.RequestCompleted,
		Input: []model.InputMessage{{ID: id + ":asked", Role: "user", Content: body}}}
}

func contextMessageText(messages []model.InputMessage) string {
	var out strings.Builder
	for _, message := range messages {
		out.WriteString(message.Content)
	}
	return out.String()
}

func TestRequestContextOrdersFiveBlocksAndUsesCeilingCharsPerFour(t *testing.T) {
	previous := []model.SystemRequest{historyRequest("r1", "123456789", "")}
	built := buildRequestContext("12345678", "1234", previous, nil, "abcd", true,
		model.ContextSummary{Text: "12345"}, contextTestConfig())

	assert.Equal(t, [5]int{2, 1, 2, 3, 1}, built.BlockTokens)
	assert.Equal(t, 9, built.EstimatedTokens)
	assert.Equal(t, "12345", built.Run.Summary)
	assert.Equal(t, "123456789", built.Run.Recent[0].Content)
	assert.Equal(t, "abcd", built.Run.NewTurn[0].Content)
	assert.Empty(t, built.Run.Fold, "exactly below the compaction threshold must not compact")
}

func TestRequestContextCompactsOnlyAboveThresholdAndKeepsRecentTurns(t *testing.T) {
	cfg := contextTestConfig()
	cfg.MaxInputTokens = 500
	cfg.CompactAtTokens = 35
	cfg.KeepRecentTokens = 12
	previous := []model.SystemRequest{
		historyRequest("r1", strings.Repeat("old-1-", 8), "answer one"),
		historyRequest("r2", strings.Repeat("old-2-", 8), "answer two"),
		historyRequest("r3", strings.Repeat("new-3-", 8), "answer three"),
	}

	built := buildRequestContext("system", "trip", previous, nil, "latest question", true,
		model.ContextSummary{}, cfg)

	require.NotEmpty(t, built.Run.Fold)
	assert.Contains(t, contextMessageText(built.Run.Fold), "old-1-")
	assert.NotContains(t, contextMessageText(built.Run.Recent), "old-1-")
	assert.Contains(t, contextMessageText(built.Run.Recent), "new-3-")
	assert.Equal(t, "r2", built.Run.LastFoldedRequestID)
	assert.Equal(t, "latest question", built.Run.NewTurn[len(built.Run.NewTurn)-1].Content)

	cfg.CompactAtTokens = 52
	atThreshold := buildRequestContext("system", "trip", previous, nil, "latest question", true,
		model.ContextSummary{}, cfg)
	assert.Empty(t, atThreshold.Run.Fold, "the trigger is strictly above compact_at_tokens")
}

func TestRequestContextTruncatesOnlyToolResultsOutsideRawWindow(t *testing.T) {
	plan := func(id string) string {
		return `{"status":"ok","plan_id":"` + id + `","total_cost_vnd":449480,"days":[{},{}],"detail":"FULL PLAN MUST NOT BE REPLAYED"}`
	}
	requests := []model.SystemRequest{
		historyRequest("r1", "first", "first answer"),
		historyRequest("r2", "second", "second answer"),
		historyRequest("r3", "third", "third answer"),
	}
	for i, id := range []string{"P1", "P2", "P3"} {
		requests[i].ToolCalls = []model.StoredToolCall{{ID: "call-" + id, Name: "suggest_itinerary", Args: json.RawMessage(`{}`), Result: plan(id)}}
	}
	cfg := contextTestConfig()
	cfg.RawToolResults = 1
	cfg.MaxInputTokens = 1000
	cfg.CompactAtTokens = 900

	built := buildRequestContext("system", "trip", requests, nil, "latest", true, model.ContextSummary{}, cfg)
	text := contextMessageText(built.Run.Recent)
	assert.Equal(t, 1, strings.Count(text, "FULL PLAN MUST NOT BE REPLAYED"), "only the newest raw turn may retain the full plan")
	assert.Contains(t, text, "suggest_itinerary → !P1: 2 ngày, 449.480 VND")
	assert.Contains(t, text, "suggest_itinerary → !P2: 2 ngày, 449.480 VND")
	assert.Contains(t, text, `"plan_id":"P3"`, "the newest turn keeps its full tool result")
}

func TestRequestContextHardTrimNeverDropsTheNewTurn(t *testing.T) {
	cfg := contextTestConfig()
	cfg.MaxInputTokens = 45
	cfg.CompactAtTokens = 20
	cfg.KeepRecentTokens = 15
	previous := []model.SystemRequest{
		historyRequest("r1", strings.Repeat("a", 80), "old answer"),
		historyRequest("r2", strings.Repeat("b", 80), "less old"),
		historyRequest("r3", strings.Repeat("c", 80), "recent"),
	}

	built := buildRequestContext("s", "t", previous, nil, "THE NEW TURN MUST SURVIVE", true,
		model.ContextSummary{Text: "old summary"}, cfg)

	assert.Equal(t, "THE NEW TURN MUST SURVIVE", built.Run.NewTurn[0].Content)
	assert.Contains(t, contextMessageText(append(built.Run.Recent, built.Run.NewTurn...)), "THE NEW TURN MUST SURVIVE")
	assert.LessOrEqual(t, built.EstimatedTokens, cfg.MaxInputTokens)
	assert.NotContains(t, contextMessageText(built.Run.Recent), strings.Repeat("a", 80))
	assert.Contains(t, contextMessageText(built.Run.Fold), strings.Repeat("a", 80), "trimmed compactable turns are folded, not silently lost")
}

func TestRequestContextMarksFixedOverflowWithoutDroppingTheNewTurn(t *testing.T) {
	cfg := contextTestConfig()
	cfg.MaxInputTokens = 20
	cfg.CompactAtTokens = 10
	built := buildRequestContext("system", "trip", nil, nil, strings.Repeat("oversized new turn ", 10), true, model.ContextSummary{}, cfg)
	assert.True(t, built.OverLimit)
	assert.Equal(t, strings.Repeat("oversized new turn ", 10), built.Run.NewTurn[0].Content)
}

func TestRequestContextPrivacyFiltersOtherMembersTurnsAndKeptPlans(t *testing.T) {
	mine := historyRequest("mine", "my private budget", "my answer")
	mine.SenderID = "me"
	other := historyRequest("other", "OTHER MEMBER SECRET", "OTHER MEMBER ANSWER")
	other.SenderID = "other"
	trip := model.Trip{ID: "trip", GroupID: "group", ConversationID: "conversation", Status: model.TripPlanning,
		StartDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)}
	plans := []model.Plan{
		{ID: "mine-plan", KeptBy: "me", Days: []model.PlanDay{{Day: 1}, {Day: 2}}, TotalCostVND: 500000},
		{ID: "OTHER-MEMBER-PLAN", KeptBy: "other", Days: []model.PlanDay{{Day: 1}}, TotalCostVND: 999999},
	}
	block := buildTripBlock(trip, 2, plans, []model.SystemRequest{mine}, "me", tripBlockClock{now: time.Now(), destination: "Hà Nội", destinations: []string{"Hà Nội", "TP. Hồ Chí Minh"}})
	own := ownHistory([]model.SystemRequest{mine, other}, "me")
	built := buildRequestContext("system", block, own, nil, "next", true, model.ContextSummary{}, contextTestConfig())

	joined := block + contextMessageText(built.Run.Recent) + contextMessageText(built.Run.NewTurn)
	assert.Contains(t, joined, "my private budget")
	assert.Contains(t, joined, "!mine-plan")
	assert.NotContains(t, joined, "OTHER MEMBER SECRET")
	assert.NotContains(t, joined, "OTHER-MEMBER-PLAN")
	assert.Contains(t, block, "thành viên: 2")
	assert.Contains(t, block, "2026-12-20")
}

func TestTripBlockStatesTodayAndDestination(t *testing.T) {
	trip := model.Trip{ID: "trip", Status: model.TripPlanning}
	// 2026-12-12 20:30 UTC is already Sunday 13 in Hà Nội.
	now := time.Date(2026, 12, 12, 20, 30, 0, 0, time.UTC)
	block := buildTripBlock(trip, 1, nil, nil, "me", tripBlockClock{now: now, destination: "Hà Nội", destinations: []string{"Hà Nội", "Đà Nẵng"}})
	assert.Contains(t, block, "Hôm nay: Chủ nhật, 2026-12-13")
	assert.Contains(t, block, "Điểm đến của chuyến đi: Hà Nội")
	assert.Contains(t, block, "Các điểm đến hiện có: Hà Nội, Đà Nẵng")
	empty := buildTripBlock(trip, 1, nil, nil, "me", tripBlockClock{now: now})
	assert.Contains(t, empty, "Điểm đến của chuyến đi: chưa chọn.")
	unset := buildTripBlock(trip, 1, nil, nil, "me", tripBlockClock{now: now, fallback: "Hà Nội", destinations: []string{"Hà Nội", "Đà Nẵng"}})
	assert.Contains(t, unset, "Điểm đến của chuyến đi: chưa chọn; khi thành viên không nêu nơi nào, hệ thống lập cho Hà Nội.")
	assert.Contains(t, empty, "Các điểm đến hiện có: chưa có")
}
