package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The Harness and Gin exchange AG-UI events one batch per post; the only thing Gin does to
// a batch's shape is refuse it whole, so the decoding is split out and tested here.

func TestDecodeRunEventsKeepsEveryEventInOrder(t *testing.T) {
	body := []byte(`[{"type":"RUN_STARTED","runId":"r1"},{"type":"TEXT_MESSAGE_CONTENT","delta":"xin chào"},{"type":"RUN_FINISHED"}]`)

	events, err := DecodeRunEvents(body)
	require.NoError(t, err)
	require.Len(t, events, 3)
	assert.Equal(t, []string{"RUN_STARTED", "TEXT_MESSAGE_CONTENT", "RUN_FINISHED"}, []string{
		EventType(events[0]), EventType(events[1]), EventType(events[2]),
	})
	// The bytes are passed on unchanged: the browser and the stored answer read them raw.
	assert.JSONEq(t, `{"type":"TEXT_MESSAGE_CONTENT","delta":"xin chào"}`, string(events[1]))
}

func TestDecodeRunEventsRefusesABatchItCannotRead(t *testing.T) {
	for _, body := range []string{"", "{}", `[{"type":1}]`, `[{"type":"RUN_STARTED"},null]`, `not json`} {
		_, err := DecodeRunEvents([]byte(body))
		assert.Error(t, err, "a malformed batch must be refused whole: %q", body)
	}
}

func TestRunEventTypeReadsTheEnvelopeOnly(t *testing.T) {
	assert.Equal(t, "RUN_ERROR", EventType([]byte(`{"type":"RUN_ERROR","message":"hết giờ","extra":[1,2]}`)))
	assert.Equal(t, "", EventType([]byte(`<html>`)))
}

func TestRunAgentInputRoundTripsAsTheHarnessSeesIt(t *testing.T) {
	input := RunAgentInput{
		ThreadID: "thread", RunID: "run",
		Messages: json.RawMessage(`[{"id":"m","role":"user","content":"chào"}]`),
	}
	encoded, err := json.Marshal(input)
	require.NoError(t, err)
	var decoded RunAgentInput
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	assert.Equal(t, "run", decoded.RunID)
	assert.JSONEq(t, string(input.Messages), string(decoded.Messages))
}
