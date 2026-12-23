package usecase

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func toolEvents(t *testing.T, turn *answerTurn, id, name, args, result string) {
	t.Helper()
	for _, event := range []map[string]any{
		{"type": "TOOL_CALL_START", "toolCallId": id, "toolCallName": name},
		{"type": "TOOL_CALL_ARGS", "toolCallId": id, "delta": args},
		{"type": "TOOL_CALL_END", "toolCallId": id},
		{"type": "TOOL_CALL_RESULT", "toolCallId": id, "content": result},
	} {
		encoded, err := json.Marshal(event)
		require.NoError(t, err)
		turn.collect(encoded)
	}
}

const issuedForm = `{"kind":"plan_parameters","questions":[{"id":"days","prompt":"Số ngày","type":"integer","value":2,"source":"user"}]}`

func TestReviewFormBecomesGinsOwnPendingQuestion(t *testing.T) {
	turn := &answerTurn{}
	toolEvents(t, turn, "s1", "suggest_itinerary", `{"check":true,"days":2}`,
		`{"status":"needs_input","form":`+issuedForm+`}`)

	asked := turn.find("s1-form")
	require.NotNil(t, asked, "Gin asks the form itself; the model never relays it")
	assert.Equal(t, "ask_user", asked.Name)
	assert.JSONEq(t, issuedForm, string(asked.Args), "the question carries Gin's prefilled values")
	assert.Equal(t, "s1-form", turn.pendingQuestion)
}

func TestResultWithoutFormAsksNothing(t *testing.T) {
	turn := &answerTurn{}
	toolEvents(t, turn, "s1", "suggest_itinerary", `{"check":true}`, `{"status":"ready","input":{"days":2}}`)

	assert.Nil(t, turn.find("s1-form"))
	assert.Empty(t, turn.pendingQuestion)
}

func TestModelsOwnQuestionStaysPending(t *testing.T) {
	turn := &answerTurn{}
	own := `{"questions":[{"id":"area","prompt":"Bạn muốn đi khu nào?","type":"text"}]}`
	toolEvents(t, turn, "a1", "ask_user", own, `{"status":"pending"}`)

	assert.JSONEq(t, own, string(turn.find("a1").Args))
	assert.Equal(t, "a1", turn.pendingQuestion)
}

func TestStoredNumericOptionCanBeSkipped(t *testing.T) {
	request := model.SystemRequest{ToolCalls: []model.StoredToolCall{{
		ID: "q", Name: "ask_user",
		Args: json.RawMessage(`{"questions":[{"id":"choice","prompt":"Chọn một","type":"choice","options":[{"value":1,"label":"Một"}]}]}`),
	}}}

	completed, err := skippedQuestion(request, "q")
	require.NoError(t, err)
	assert.Equal(t, []string{"choice"}, completed.result.Skipped)
}

func TestModelRelayCannotReplaceGinsForm(t *testing.T) {
	turn := &answerTurn{}
	toolEvents(t, turn, "s1", "suggest_itinerary", `{"check":true}`, `{"status":"needs_input","form":`+issuedForm+`}`)
	toolEvents(t, turn, "a1", "ask_user",
		`{"questions":[{"id":"days","prompt":"Số ngày","type":"integer"}]}`, `{"status":"pending"}`)

	assert.Equal(t, "s1-form", turn.pendingQuestion, "the sender answers Gin's prefilled form, not the retyped copy")
}
