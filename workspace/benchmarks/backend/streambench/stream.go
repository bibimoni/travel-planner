package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"
)

const maxEventBytes = 2 * 1024 * 1024

type question struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	ReadOnly bool   `json:"read_only"`
	Value    any    `json:"value"`
}

type pendingForm struct {
	ToolCallID string
	Questions  []question
}

type eventRecord struct {
	OffsetMS   float64 `json:"offset_ms"`
	Type       string  `json:"type"`
	RunID      string  `json:"run_id,omitempty"`
	ToolCallID string  `json:"tool_call_id,omitempty"`
	ToolName   string  `json:"tool_name,omitempty"`
	ResultKind string  `json:"result_kind,omitempty"`
	TextRunes  int     `json:"text_runes,omitempty"`
}

type streamResult struct {
	RunID            string   `json:"run_id"`
	Iteration        int      `json:"iteration"`
	Phase            string   `json:"phase"`
	Status           string   `json:"status"`
	ErrorKind        string   `json:"error_kind"`
	HTTPStatus       int      `json:"http_status"`
	StartedAt        string   `json:"started_at"`
	HeadersMS        *float64 `json:"headers_ms"`
	FirstEventMS     *float64 `json:"first_event_ms"`
	FirstTextMS      *float64 `json:"first_text_ms"`
	FirstToolResult  *float64 `json:"first_tool_result_ms"`
	FirstPlanMS      *float64 `json:"first_plan_ms"`
	RunFinishedMS    *float64 `json:"run_finished_ms"`
	EndToEndMS       *float64 `json:"end_to_end_ms"`
	MaxTextStallMS   *float64 `json:"max_text_stall_ms"`
	StreamWordsPerS  *float64 `json:"stream_words_per_s"`
	EndToEndWordsPer *float64 `json:"end_to_end_words_per_s"`
	WordCount        int      `json:"word_count"`
	RuneCount        int      `json:"rune_count"`
	EventCount       int      `json:"event_count"`
	TextDeltaCount   int      `json:"text_delta_count"`
	ToolCallCount    int      `json:"tool_call_count"`
	PlanResultCount  int      `json:"plan_result_count"`
	FormResultCount  int      `json:"form_result_count"`
	started          time.Time
	firstText        *time.Time
	lastText         *time.Time
	maxGap           time.Duration
	finished         bool
	prose            strings.Builder
	calls            map[string]*toolCall
	pending          *pendingForm
}

type toolCall struct {
	ID   string
	Name string
	Args strings.Builder
}

func newStreamResult(iteration int, phase string) *streamResult {
	return &streamResult{
		Iteration: iteration, Phase: phase, StartedAt: time.Now().UTC().Format(time.RFC3339Nano),
		started: time.Now(), calls: make(map[string]*toolCall),
	}
}

func fieldString(data map[string]json.RawMessage, key string) string {
	var value string
	if len(data[key]) > 0 {
		_ = json.Unmarshal(data[key], &value)
	}
	return value
}

func durationMS(value time.Duration) *float64 {
	ms := float64(value) / float64(time.Millisecond)
	return &ms
}

func (r *streamResult) observe(data map[string]json.RawMessage, log func(eventRecord) error) (err error) {
	kind := fieldString(data, "type")
	now := time.Now()
	elapsed := durationMS(now.Sub(r.started))
	r.EventCount++
	if r.FirstEventMS == nil {
		r.FirstEventMS = elapsed
	}
	record := eventRecord{OffsetMS: *elapsed, Type: kind, RunID: fieldString(data, "runId")}
	if r.RunID == "" {
		r.RunID = record.RunID
	}
	record.ToolCallID = fieldString(data, "toolCallId")
	record.ToolName = fieldString(data, "toolCallName")
	record.ResultKind = "event"
	defer func() {
		if log != nil {
			if logErr := log(record); logErr != nil && err == nil {
				err = logErr
			}
		}
	}()

	switch kind {
	case "RUN_FINISHED":
		r.finished = true
		r.RunFinishedMS = elapsed
	case "RUN_ERROR", "RUN_CANCELLED":
		r.ErrorKind = strings.ToLower(kind)
		r.finished = true
	case "TEXT_MESSAGE_CONTENT":
		delta := fieldString(data, "delta")
		r.TextDeltaCount++
		record.TextRunes = utf8.RuneCountInString(delta)
		r.prose.WriteString(delta)
		if strings.TrimSpace(delta) == "" {
			return nil
		}
		if r.firstText == nil {
			t := now
			r.firstText = &t
			r.FirstTextMS = elapsed
		} else {
			gap := now.Sub(*r.lastText)
			if gap > r.maxGap {
				r.maxGap = gap
			}
		}
		t := now
		r.lastText = &t
	case "TOOL_CALL_START":
		r.ToolCallCount++
		r.calls[record.ToolCallID] = &toolCall{ID: record.ToolCallID, Name: record.ToolName}
	case "TOOL_CALL_ARGS":
		if call := r.calls[record.ToolCallID]; call != nil {
			call.Args.WriteString(fieldString(data, "delta"))
		}
	case "TOOL_CALL_END":
		call := r.calls[record.ToolCallID]
		if call != nil && call.Name == "ask_user" {
			root, valid := decodeJSON(call.Args.String())
			if valid {
				if form, ok := findForm(root); ok {
					r.pending = &pendingForm{ToolCallID: call.ID, Questions: form.Questions}
					r.FormResultCount++
					record.ResultKind = "form"
				}
			}
		}
	case "TOOL_CALL_RESULT":
		call := r.calls[record.ToolCallID]
		if call == nil {
			return nil
		}
		record.ToolName = call.Name
		if call.Name == "suggest_itinerary" && r.FirstToolResult == nil {
			r.FirstToolResult = elapsed
		}
		content := fieldString(data, "content")
		root, valid := decodeJSON(content)
		if !valid {
			if call.Name == "suggest_itinerary" {
				r.ErrorKind = "tool_result_not_json"
				record.ResultKind = "invalid_json"
			}
			return nil
		}
		if form, ok := findForm(root); ok {
			r.pending = &pendingForm{ToolCallID: record.ToolCallID, Questions: form.Questions}
			r.FormResultCount++
			record.ResultKind = "form"
			return nil
		}
		if call.Name == "suggest_itinerary" && containsPlans(root) {
			if r.FirstPlanMS == nil {
				r.FirstPlanMS = elapsed
			}
			r.PlanResultCount++
			record.ResultKind = "plans"
		}
	}
	return nil
}

func readStream(body io.Reader, result *streamResult, log func(eventRecord) error) error {
	reader := bufio.NewReader(body)
	var data []string
	total := 0
	for {
		line, err := reader.ReadString('\n')
		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSuffix(line, "\r")
		if line == "" && len(data) > 0 {
			payload := strings.Join(data, "\n")
			var event map[string]json.RawMessage
			if unmarshalErr := json.Unmarshal([]byte(payload), &event); unmarshalErr != nil {
				return fmt.Errorf("invalid AG-UI event payload")
			}
			if observeErr := result.observe(event, log); observeErr != nil {
				return observeErr
			}
			data = data[:0]
			total = 0
		} else if len(line) > 0 {
			total += len(line)
			if total > maxEventBytes {
				return fmt.Errorf("SSE event exceeds %d bytes", maxEventBytes)
			}
			if !strings.HasPrefix(line, ":") && strings.HasPrefix(line, "data:") {
				value := strings.TrimPrefix(line, "data:")
				value = strings.TrimPrefix(value, " ")
				data = append(data, value)
			}
		}
		if err != nil {
			if len(data) > 0 {
				payload := strings.Join(data, "\n")
				var event map[string]json.RawMessage
				if unmarshalErr := json.Unmarshal([]byte(payload), &event); unmarshalErr != nil {
					return fmt.Errorf("truncated AG-UI event payload")
				}
				if observeErr := result.observe(event, log); observeErr != nil {
					return observeErr
				}
			}
			return err
		}
	}
}

func decodeJSON(text string) (any, bool) {
	if strings.TrimSpace(text) == "" {
		return nil, false
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, false
	}
	if encoded, ok := value.(string); ok {
		decoder = json.NewDecoder(strings.NewReader(encoded))
		decoder.UseNumber()
		if err := decoder.Decode(&value); err != nil {
			return nil, false
		}
	}
	return value, true
}

func findForm(value any) (*pendingForm, bool) {
	if object, ok := value.(map[string]any); ok {
		if questions, ok := object["questions"].([]any); ok && len(questions) > 0 {
			encoded, err := json.Marshal(object)
			if err != nil {
				return nil, false
			}
			var form pendingForm
			if err := json.Unmarshal(encoded, &form); err != nil {
				return nil, false
			}
			return &form, true
		}
		for _, child := range object {
			if form, ok := findForm(child); ok {
				return form, true
			}
		}
	}
	if values, ok := value.([]any); ok {
		for _, child := range values {
			if form, ok := findForm(child); ok {
				return form, true
			}
		}
	}
	return nil, false
}

func containsPlans(value any) bool {
	switch node := value.(type) {
	case map[string]any:
		for key, child := range node {
			if key == "plans" {
				if plans, ok := child.([]any); ok && len(plans) > 0 {
					return true
				}
			}
			if containsPlans(child) {
				return true
			}
		}
	case []any:
		for _, child := range node {
			if containsPlans(child) {
				return true
			}
		}
	}
	return false
}

func (r *streamResult) finish(readErr error, httpStatus int, elapsed time.Duration) {
	r.HTTPStatus = httpStatus
	if readErr != nil && r.ErrorKind == "" {
		r.ErrorKind = "stream_read_error"
	}
	if r.ErrorKind != "" {
		r.Status = "failed"
	} else if r.finished {
		switch {
		case r.PlanResultCount > 0:
			r.Status = "completed"
		case r.pending != nil:
			r.Status = "awaiting_answer"
		default:
			r.Status = "no_itinerary_plan"
		}
	} else {
		r.Status = "incomplete_stream"
		if r.ErrorKind == "" {
			r.ErrorKind = "missing_terminal_event"
		}
	}
	r.EndToEndMS = durationMS(elapsed)
	r.WordCount = len(strings.Fields(r.prose.String()))
	r.RuneCount = utf8.RuneCountInString(r.prose.String())
	if r.firstText != nil && r.lastText != nil {
		r.MaxTextStallMS = durationMS(r.maxGap)
		window := r.lastText.Sub(*r.firstText).Seconds()
		if r.WordCount > 0 && window > 0 {
			value := float64(r.WordCount) / window
			r.StreamWordsPerS = &value
		}
		if r.WordCount > 0 && r.finished && r.ErrorKind == "" && elapsed > 0 {
			value := float64(r.WordCount) / elapsed.Seconds()
			r.EndToEndWordsPer = &value
		}
	}
}

func answerEnvelope(form *pendingForm, supplied map[string]any) (map[string]any, error) {
	if form == nil {
		return nil, fmt.Errorf("no pending form")
	}
	answers := make(map[string]any)
	var missing []string
	for _, item := range form.Questions {
		if item.ReadOnly {
			continue
		}
		value, overridden := supplied[item.ID]
		if !overridden {
			value = item.Value
		}
		if value != nil {
			answers[item.ID] = value
			continue
		}
		if item.Required {
			missing = append(missing, fmt.Sprintf("%s (%s, default=%t)", item.ID, item.Type, item.Value != nil))
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required answers: %s", strings.Join(missing, ", "))
	}
	return map[string]any{"answer": map[string]any{"tool_call_id": form.ToolCallID, "answers": answers}}, nil
}
