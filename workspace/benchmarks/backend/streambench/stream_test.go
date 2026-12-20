package main

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

type byteReader struct{ data string }

func (r *byteReader) Read(buffer []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	buffer[0] = r.data[0]
	r.data = r.data[1:]
	return 1, nil
}

func eventLine(t *testing.T, body any) string {
	t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return "event: message\r\ndata: " + string(encoded) + "\r\n\r\n"
}

func TestStreamReadsFragmentedEventsAndAssemblesWords(t *testing.T) {
	result := newStreamResult(1, "initial")
	stream := ": heartbeat\r\n\r\n" +
		eventLine(t, map[string]any{"type": "RUN_STARTED", "runId": "run-1"}) +
		eventLine(t, map[string]any{"type": "TEXT_MESSAGE_CONTENT", "delta": "Hoàn "}) +
		eventLine(t, map[string]any{"type": "TEXT_MESSAGE_CONTENT", "delta": "Kiếm"}) +
		eventLine(t, map[string]any{"type": "RUN_FINISHED"})
	reader := &byteReader{data: stream}
	if err := readStream(reader, result, func(eventRecord) error { return nil }); !errors.Is(err, io.EOF) {
		t.Fatalf("expected clean EOF, got %v", err)
	}
	result.finish(nil, 200, time.Since(result.started))
	if result.EventCount != 4 {
		t.Fatalf("events=%d", result.EventCount)
	}
	if result.FirstTextMS == nil {
		t.Fatal("missing first text timestamp")
	}
	if result.WordCount != 2 {
		t.Fatalf("split word miscounted: %d", result.WordCount)
	}
	if result.StreamWordsPerS == nil || *result.StreamWordsPerS <= 0 {
		t.Fatal("missing stream word rate")
	}
	if result.MaxTextStallMS == nil || *result.MaxTextStallMS < 0 {
		t.Fatal("missing maximum text stall")
	}
	if result.EndToEndWordsPer == nil || *result.EndToEndWordsPer <= 0 {
		t.Fatal("missing end-to-end word rate")
	}
	if result.Status != "completed" && result.Status != "no_itinerary_plan" {
		t.Fatalf("unexpected status %q", result.Status)
	}
}

func toolRun(t *testing.T, result any, finalType string) *streamResult {
	t.Helper()
	content, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	stream := eventLine(t, map[string]any{"type": "RUN_STARTED", "runId": "run-tool"}) +
		eventLine(t, map[string]any{"type": "TOOL_CALL_START", "toolCallId": "call-1", "toolCallName": "suggest_itinerary"}) +
		eventLine(t, map[string]any{"type": "TOOL_CALL_RESULT", "toolCallId": "call-1", "content": string(content)}) +
		eventLine(t, map[string]any{"type": finalType})
	r := newStreamResult(1, "answer")
	if err := readStream(strings.NewReader(stream), r, func(eventRecord) error { return nil }); !errors.Is(err, io.EOF) {
		t.Fatalf("clean event stream: %v", err)
	}
	r.finish(nil, 200, time.Since(r.started))
	return r
}

func TestFormResultIsNotAnActualPlan(t *testing.T) {
	result := toolRun(t, map[string]any{"data": map[string]any{
		"status": "needs_input",
		"form":   map[string]any{"questions": []any{map[string]any{"id": "budget_vnd", "type": "vnd", "required": true}}},
		"plans":  []any{map[string]any{"id": "an-existing-plan, not the new solver result"}},
	}}, "RUN_FINISHED")
	if result.pending == nil || result.pending.ToolCallID != "call-1" {
		t.Fatalf("pending form not retained: %#v", result.pending)
	}
	if len(result.pending.Questions) != 1 || result.pending.Questions[0].ID != "budget_vnd" {
		t.Fatal("missing parsed budget question")
	}
	if result.FirstToolResult == nil {
		t.Fatal("raw tool result time should be retained")
	}
	if result.FirstPlanMS != nil || result.PlanResultCount != 0 {
		t.Fatal("a form must not count as an actual plan")
	}
	if result.FirstTextMS != nil || result.StreamWordsPerS != nil || result.MaxTextStallMS != nil {
		t.Fatal("text-only metrics must stay absent for a form-only run")
	}
	if result.Status != "awaiting_answer" {
		t.Fatalf("status=%q", result.Status)
	}
}

func TestStructuredPlanResultIsRecognized(t *testing.T) {
	result := toolRun(t, map[string]any{"data": map[string]any{"status": "ready", "plans": []any{map[string]any{"id": "p1"}}}}, "RUN_FINISHED")
	if result.FirstPlanMS == nil || result.PlanResultCount != 1 {
		t.Fatalf("actual plan not recognized: %#v", result)
	}
	if result.pending != nil {
		t.Fatal("no form should be pending")
	}
	if result.Status != "completed" {
		t.Fatalf("status=%q", result.Status)
	}
}

func TestDoubleEncodedToolResultAndAskUserArguments(t *testing.T) {
	result := map[string]any{"data": map[string]any{"plans": []any{map[string]any{"id": "p1"}}}}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	stream := eventLine(t, map[string]any{"type": "TOOL_CALL_START", "toolCallId": "question-1", "toolCallName": "ask_user"}) +
		eventLine(t, map[string]any{"type": "TOOL_CALL_ARGS", "toolCallId": "question-1", "delta": `{"questions":[{"id":"budget_vnd",`}) +
		eventLine(t, map[string]any{"type": "TOOL_CALL_ARGS", "toolCallId": "question-1", "delta": `"type":"vnd","required":true}]}`}) +
		eventLine(t, map[string]any{"type": "TOOL_CALL_END", "toolCallId": "question-1"})
	r := newStreamResult(1, "initial")
	if err := readStream(strings.NewReader(stream), r, func(eventRecord) error { return nil }); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	if r.pending == nil || r.pending.ToolCallID != "question-1" {
		t.Fatalf("ask_user form not collected: %#v", r.pending)
	}
	if root, ok := decodeJSON(strings.TrimSpace(string(encoded)) + ""); !ok || root == nil {
		t.Fatal("ordinary result JSON should decode")
	}
	double, err := json.Marshal(string(encoded))
	if err != nil {
		t.Fatal(err)
	}
	root, ok := decodeJSON(string(double))
	if !ok || !containsPlans(root) {
		t.Fatal("a once-quoted JSON tool result should be unwrapped")
	}
}

func TestAnswerEnvelopeDefaultsOverridesAndMissingRequiredValues(t *testing.T) {
	form := &pendingForm{ToolCallID: "call-1", Questions: []question{
		{ID: "days", Type: "integer", Required: true, Value: json.Number("2")},
		{ID: "budget_vnd", Type: "vnd", Required: true},
		{ID: "reviewed", Type: "confirm", Required: true, ReadOnly: true, Value: true},
		{ID: "optional_note", Type: "text", Required: false},
	}}
	envelope, err := answerEnvelope(form, map[string]any{"budget_vnd": json.Number("2000000")})
	if err != nil {
		t.Fatal(err)
	}
	answer := envelope["answer"].(map[string]any)
	if answer["tool_call_id"] != "call-1" {
		t.Fatalf("tool call=%v", answer["tool_call_id"])
	}
	values := answer["answers"].(map[string]any)
	if values["days"] != json.Number("2") || values["budget_vnd"] != json.Number("2000000") {
		t.Fatalf("answers=%#v", values)
	}
	if _, present := values["reviewed"]; present {
		t.Fatal("read-only fields must not be answered")
	}
	if _, present := values["optional_note"]; present {
		t.Fatal("optional missing values must be omitted, not null")
	}

	_, err = answerEnvelope(form, nil)
	if err == nil || !strings.Contains(err.Error(), "budget_vnd (vnd, default=false)") {
		t.Fatalf("unexpected missing-field error: %v", err)
	}
}

func TestEOFWithoutTerminalIsNotCompletion(t *testing.T) {
	r := newStreamResult(1, "initial")
	if err := r.observe(map[string]json.RawMessage{"type": json.RawMessage(`"TEXT_MESSAGE_CONTENT"`), "delta": json.RawMessage(`"partial"`)}, nil); err != nil {
		t.Fatal(err)
	}
	r.finish(nil, 200, time.Since(r.started))
	if r.Status != "incomplete_stream" || r.ErrorKind != "missing_terminal_event" {
		t.Fatalf("unexpected terminal status: %#v", r)
	}
	if r.EndToEndWordsPer != nil {
		t.Fatal("a partial stream must not count completed word throughput")
	}
}

func TestEventWriterErrorsAreNotIgnored(t *testing.T) {
	r := newStreamResult(1, "initial")
	expected := errors.New("event file is not writable")
	err := r.observe(map[string]json.RawMessage{"type": json.RawMessage(`"RUN_STARTED"`)}, func(eventRecord) error { return expected })
	if !errors.Is(err, expected) {
		t.Fatalf("writer error was ignored: %v", err)
	}
}
