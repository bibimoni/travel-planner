package usecase

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// ContextConfig bounds the five blocks of one fresh Pi prompt.
type ContextConfig struct {
	MaxInputTokens   int
	CompactAtTokens  int
	KeepRecentTokens int
	SummaryMaxTokens int
	RawToolResults   int
}

type historyTurn struct {
	requestID string
	messages  []model.InputMessage
}

type builtRequestContext struct {
	Input           []model.InputMessage
	Run             model.RequestRunContext
	BlockTokens     [5]int
	EstimatedTokens int
	OverLimit       bool
}

// buildRequestContext creates SYSTEM, trip, summary, recent and new-turn estimates in that
// order. SYSTEM itself stays in Pi's --system-prompt; the other four travel with the run.
func buildRequestContext(
	systemPrompt, tripBlock string,
	previous []model.SystemRequest,
	closed *questionCompletion,
	asked string,
	appendUser bool,
	summary model.ContextSummary,
	config ContextConfig,
) builtRequestContext {
	turns, newTurn := rebuildTurns(previous, closed, asked, appendUser)
	start := 0
	if summary.LastFoldedRequestID != "" {
		for i, turn := range turns {
			if turn.requestID == summary.LastFoldedRequestID {
				start = i + 1
				break
			}
		}
	}
	active := turns[start:]
	stored := flattenTurns(active)
	stored = append(stored, cloneMessages(newTurn)...)

	working := pruneToolResults(active, config.RawToolResults)
	before := estimateBlocks(systemPrompt, tripBlock, summary.Text, flattenTurns(working), newTurn)
	compact := sumTokens(before) > config.CompactAtTokens && len(working) > 0
	cut := 0
	if compact {
		kept := 0
		for i := len(working) - 1; i >= 0; i-- {
			kept += turnTokens(working[i])
			if kept >= config.KeepRecentTokens {
				cut = i
				break
			}
		}
	}
	foldTurns := working[:cut]
	recentTurns := working[cut:]
	recent := flattenTurns(recentTurns)
	fold := flattenTurns(foldTurns)
	lastFolded := ""
	if compact && len(foldTurns) > 0 {
		lastFolded = foldTurns[len(foldTurns)-1].requestID
	}

	// A length-cut summary falls back to this already-trimmed old-summary context. When
	// compacting, trimmed turns move into fold instead of disappearing from the checkpoint.
	var shortlist []string
	var part *model.PlanPartRef
	var limits *model.PlanLimits
	var outline *model.Outline
	if closed != nil {
		shortlist, part, limits, outline = closed.shortlist, closed.part, closed.limits, closed.outline
	}
	for {
		blocks := estimateBlocks(systemPrompt, tripBlock, summary.Text, recent, newTurn)
		tokens := sumTokens(blocks)
		if tokens <= config.MaxInputTokens || len(recentTurns) == 0 {
			return builtRequestContext{
				Input: stored,
				Run: model.RequestRunContext{
					Summary: summary.Text, SummaryRevision: summary.Revision,
					Recent: recent, NewTurn: cloneMessages(newTurn), Fold: fold,
					LastFoldedRequestID: lastFolded, PlanParametersAnswered: closed != nil && closed.planParameters,
					PlanShortlist: shortlist, PlanPart: part, PlanLimits: limits, Outline: outline,
				},
				BlockTokens: blocks, EstimatedTokens: tokens, OverLimit: tokens > config.MaxInputTokens,
			}
		}
		oldest := recentTurns[0]
		recentTurns = recentTurns[1:]
		recent = flattenTurns(recentTurns)
		if compact {
			fold = append(fold, cloneMessages(oldest.messages)...)
			lastFolded = oldest.requestID
		}
	}
}

// ownHistory is defense in depth behind the sender-scoped repository query.
func ownHistory(requests []model.SystemRequest, senderID string) []model.SystemRequest {
	own := make([]model.SystemRequest, 0, len(requests))
	for _, request := range requests {
		if request.SenderID == senderID {
			own = append(own, request)
		}
	}
	return own
}

// rebuildTurns keeps runs whole so folding never separates a tool call from its result.
func rebuildTurns(previous []model.SystemRequest, closed *questionCompletion, asked string, appendUser bool) ([]historyTurn, []model.InputMessage) {
	turns := make([]historyTurn, 0, len(previous))
	for _, request := range previous {
		turn := historyTurn{requestID: request.ID}
		answerRun := len(request.Input) > 0 && request.Input[len(request.Input)-1].Role == "tool"
		if !answerRun {
			turn.messages = append(turn.messages, model.InputMessage{ID: request.ID + ":asked", Role: "user", Content: request.Body})
		}
		if request.Answer != "" || len(request.ToolCalls) > 0 {
			assistant := model.InputMessage{ID: request.ID + ":answer", Role: "assistant", Content: request.Answer}
			toolAnswers := make([]model.InputMessage, 0, len(request.ToolCalls))
			for _, call := range request.ToolCalls {
				args := string(call.Args)
				if args == "" {
					args = "{}"
				}
				assistant.ToolCalls = append(assistant.ToolCalls, model.InputToolCall{
					ID: call.ID, Type: "function",
					Function: model.InputToolCallFunction{Name: call.Name, Arguments: args},
				})
				if call.Result != "" && (closed == nil || closed.requestID != request.ID || closed.toolCallID != call.ID) {
					toolAnswers = append(toolAnswers, model.InputMessage{
						ID: request.ID + ":tool:" + call.ID, Role: "tool", ToolCallID: call.ID, Content: call.Result,
					})
				}
			}
			turn.messages = append(turn.messages, assistant)
			turn.messages = append(turn.messages, toolAnswers...)
		}
		turns = append(turns, turn)
	}
	newTurn := []model.InputMessage{}
	if closed != nil {
		newTurn = append(newTurn, model.InputMessage{
			ID: "answer:tool:" + closed.toolCallID, Role: "tool", ToolCallID: closed.toolCallID, Content: closed.resultJSON(),
		})
	}
	if appendUser {
		newTurn = append(newTurn, model.InputMessage{ID: uuid.NewString(), Role: "user", Content: asked})
	}
	return turns, newTurn
}

func flattenTurns(turns []historyTurn) []model.InputMessage {
	messages := []model.InputMessage{}
	for _, turn := range turns {
		messages = append(messages, turn.messages...)
	}
	return cloneMessages(messages)
}

func cloneMessages(messages []model.InputMessage) []model.InputMessage {
	cloned := make([]model.InputMessage, len(messages))
	copy(cloned, messages)
	return cloned
}

func estimateBlocks(system, trip, summary string, recent, newTurn []model.InputMessage) [5]int {
	return [5]int{estimateText(system), estimateText(trip), estimateText(summary), estimateMessages(recent), estimateMessages(newTurn)}
}

func sumTokens(blocks [5]int) int {
	total := 0
	for _, tokens := range blocks {
		total += tokens
	}
	return total
}

func turnTokens(turn historyTurn) int { return estimateMessages(turn.messages) }

// estimateText mirrors Pi 1.7.0's UTF-16 chars/4 heuristic, including its ceiling.
func estimateText(text string) int {
	return (len(utf16.Encode([]rune(text))) + 3) / 4
}

func estimateMessages(messages []model.InputMessage) int {
	total := 0
	for _, message := range messages {
		chars := len(utf16.Encode([]rune(message.Content)))
		for _, call := range message.ToolCalls {
			chars += len(utf16.Encode([]rune(call.Function.Name))) + len(utf16.Encode([]rune(call.Function.Arguments)))
		}
		total += (chars + 3) / 4
	}
	return total
}

func pruneToolResults(turns []historyTurn, rawTurns int) []historyTurn {
	pruned := make([]historyTurn, len(turns))
	rawFrom := len(turns) - rawTurns
	for i, turn := range turns {
		messages := cloneMessages(turn.messages)
		if i < rawFrom {
			calls := map[string]string{}
			for _, message := range messages {
				for _, call := range message.ToolCalls {
					calls[call.ID] = call.Function.Name
				}
			}
			for j := range messages {
				if messages[j].Role == "tool" {
					name := calls[messages[j].ToolCallID]
					messages[j].Content = briefToolResult(name, messages[j].Content)
				}
			}
		}
		pruned[i] = historyTurn{requestID: turn.requestID, messages: messages}
	}
	return pruned
}

// briefToolResult keeps the conclusion of old tools while full plans remain only in Postgres.
func briefToolResult(name, raw string) string {
	if name == "suggest_itinerary" {
		var outcome struct {
			Status       string            `json:"status"`
			PlanID       string            `json:"plan_id"`
			TotalCostVND int64             `json:"total_cost_vnd"`
			Days         []json.RawMessage `json:"days"`
		}
		if json.Unmarshal([]byte(raw), &outcome) == nil && outcome.Status == "ok" && outcome.PlanID != "" {
			return fmt.Sprintf("%s → !%s: %d ngày, %s VND", name, outcome.PlanID, len(outcome.Days), formatContextVND(outcome.TotalCostVND))
		}
	}
	line := strings.Join(strings.Fields(raw), " ")
	const maxChars = 2000
	if utf8.RuneCountInString(line) > maxChars {
		runes := []rune(line)
		line = string(runes[:maxChars]) + fmt.Sprintf(" [...%d ký tự đã cắt]", len(runes)-maxChars)
	}
	if name == "" {
		return line
	}
	return name + " → " + line
}

func formatContextVND(value int64) string {
	digits := fmt.Sprintf("%d", value)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "." + digits[i:]
	}
	return digits
}

// tripBlockClock carries what the model needs to resolve "ngày mai" or "cuối tuần này" and
// to tell the trip's điểm đến and the existing destinations apart from must-visit places.
type tripBlockClock struct {
	now          time.Time
	destination  string
	destinations []string
	// fallback is the điểm đến of a suggestion when neither the chuyến đi nor the sender names one.
	fallback string
	// outline is the khung of a long chuyến đi; nil without one.
	outline *model.TripOutline
}

var vietnameseWeekdays = [...]string{"Chủ nhật", "Thứ hai", "Thứ ba", "Thứ tư", "Thứ năm", "Thứ sáu", "Thứ bảy"}

func buildTripBlock(trip model.Trip, memberCount int, kept []model.Plan, previous []model.SystemRequest, senderID string, clock tripBlockClock) string {
	start, end := "chưa chọn", "chưa chọn"
	if !trip.StartDate.IsZero() {
		start = trip.StartDate.Format(time.DateOnly)
	}
	if !trip.EndDate.IsZero() {
		end = trip.EndDate.Format(time.DateOnly)
	}
	today := clock.now
	if location, err := time.LoadLocation(service.TripTimeZone); err == nil {
		today = today.In(location)
	}
	destination := clock.destination
	if destination == "" {
		destination = "chưa chọn"
		if slices.Contains(clock.destinations, clock.fallback) {
			destination += "; khi thành viên không nêu nơi nào, hệ thống lập cho " + clock.fallback
		}
	}
	destinations := strings.Join(clock.destinations, ", ")
	if destinations == "" {
		destinations = "chưa có"
	}
	lines := []string{
		fmt.Sprintf("Hôm nay: %s, %s (giờ Việt Nam).", vietnameseWeekdays[today.Weekday()], today.Format(time.DateOnly)),
		fmt.Sprintf("Điểm đến của chuyến đi: %s.", destination),
		fmt.Sprintf("Các điểm đến hiện có: %s.", destinations),
		fmt.Sprintf("Chuyến đi: %s đến %s; trạng thái: %s; thành viên: %d.", start, end, trip.Status, memberCount),
	}
	if trip.Status == model.TripInProgress && trip.ScheduleID != "" {
		lines = append(lines, fmt.Sprintf("Lịch trình đang theo: !%s; hôm nay là ngày %d của chuyến đi.", trip.ScheduleID,
			service.DayOfPlan(model.Plan{StartDate: trip.StartDate, EndDate: trip.EndDate}, clock.now)))
	}
	if outline := clock.outline; outline != nil {
		state := "bản nháp, chưa được xác nhận"
		if outline.Status == model.OutlineConfirmed {
			state = "đã xác nhận"
		}
		starts := "chưa có ngày bắt đầu"
		if !outline.StartDate.IsZero() {
			starts = "từ " + outline.StartDate.Format(time.DateOnly)
		}
		lines = append(lines, fmt.Sprintf("Khung chuyến đi (%s): %s, %s, ngân sách %s VND.", state, outline.Text(), starts, formatContextVND(outline.BudgetVND)))
	}
	lines = append(lines, "Phương án đã giữ của thành viên:")
	for _, plan := range kept {
		if plan.KeptBy != senderID {
			continue
		}
		days := len(plan.Days)
		if days == 0 && !plan.StartDate.IsZero() && !plan.EndDate.IsZero() {
			days = int(plan.EndDate.Sub(plan.StartDate).Hours()/24) + 1
		}
		lines = append(lines, fmt.Sprintf("- !%s: %d ngày, %s VND", plan.ID, days, formatContextVND(plan.TotalCostVND)))
	}
	if request, callID, open := latestOpenQuestion(previous); open {
		for _, call := range request.ToolCalls {
			if call.ID != callID {
				continue
			}
			parsed, err := model.ParseAskUser(call.Args)
			if err != nil {
				continue
			}
			prompts := make([]string, 0, len(parsed.Questions))
			for _, question := range parsed.Questions {
				prompts = append(prompts, question.Prompt)
			}
			lines = append(lines, fmt.Sprintf("Câu hỏi đang mở %s: %s", callID, strings.Join(prompts, " | ")))
		}
	}
	return strings.Join(lines, "\n")
}
