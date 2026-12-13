package usecase

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestAskUserRelayKeepsGinsPrefilledForm(t *testing.T) {
	turn := &answerTurn{}
	toolEvents(t, turn, "s1", "suggest_itinerary", `{"check":true,"days":2}`,
		`{"status":"needs_input","form":`+issuedForm+`}`)
	toolEvents(t, turn, "a1", "ask_user",
		`{"questions":[{"id":"days","prompt":"Số ngày","type":"integer"}]}`, `{"status":"pending"}`)

	assert.JSONEq(t, issuedForm, string(turn.find("a1").Args), "the stored question carries Gin's values")
	assert.Equal(t, "a1", turn.pendingQuestion)
}

func TestAskUserOwnQuestionIsKept(t *testing.T) {
	turn := &answerTurn{}
	toolEvents(t, turn, "s1", "suggest_itinerary", `{"check":true}`, `{"status":"needs_input","form":`+issuedForm+`}`)
	own := `{"questions":[{"id":"area","prompt":"Bạn muốn đi khu nào?","type":"text"}]}`
	toolEvents(t, turn, "a1", "ask_user", own, `{"status":"pending"}`)

	assert.JSONEq(t, own, string(turn.find("a1").Args))
}

func TestAskUserIgnoresAFormALaterCheckReplaced(t *testing.T) {
	turn := &answerTurn{}
	toolEvents(t, turn, "s1", "suggest_itinerary", `{"check":true}`, `{"status":"needs_input","form":`+issuedForm+`}`)
	toolEvents(t, turn, "s2", "suggest_itinerary", `{"check":true,"must_visit":["X"]}`, `{"status":"invalid","errors":[]}`)
	asked := `{"questions":[{"id":"days","prompt":"Số ngày","type":"integer"}]}`
	toolEvents(t, turn, "a1", "ask_user", asked, `{"status":"pending"}`)

	assert.JSONEq(t, asked, string(turn.find("a1").Args), "only the latest check's form may replace the call")
}
