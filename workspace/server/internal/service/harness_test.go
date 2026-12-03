package service

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The Harness writes AG-UI events as SSE. Pi emits one event per frame, but a frame may
// carry several events back to back, so the relay must never merge or split a value.

func collect(t *testing.T, body string) []string {
	t.Helper()
	events := make(chan []byte)
	// Run closes the channel; the relay only writes to it.
	go func() {
		defer close(events)
		relayStream(io.NopCloser(strings.NewReader(body)), events, context.Background())
	}()
	collected := make([]string, 0, 16)
	for event := range events {
		collected = append(collected, string(event))
	}
	return collected
}

func TestRelayStreamKeepsOneEventPerFrame(t *testing.T) {
	body := strings.Join([]string{
		"data: {\"type\":\"RUN_STARTED\"}\n\n",
		"data: {\"type\":\"TEXT_MESSAGE_CONTENT\",\"delta\":\"xin chào\"}\n\n",
		"data: {\"type\":\"RUN_FINISHED\"}\n\n",
	}, "")

	assert.Equal(t, []string{
		`{"type":"RUN_STARTED"}`,
		`{"type":"TEXT_MESSAGE_CONTENT","delta":"xin chào"}`,
		`{"type":"RUN_FINISHED"}`,
	}, collect(t, body))
}

func TestRelayStreamSplitsEventsSharingAFrame(t *testing.T) {
	body := "data: {\"type\":\"RUN_STARTED\"}{\"type\":\"RUN_FINISHED\"}\n\n"

	assert.Equal(t, []string{`{"type":"RUN_STARTED"}`, `{"type":"RUN_FINISHED"}`}, collect(t, body))
}

func TestRelayStreamIgnoresHeartbeatCommentsAndFlushesTheTail(t *testing.T) {
	body := ": heartbeat\n\ndata: {\"type\":\"A\",\"text\":\"}\"}\n\n" +
		"data: {\"type\":\"B\"}"

	assert.Equal(t, []string{`{"type":"A","text":"}"}`, `{"type":"B"}`}, collect(t, body),
		"a brace inside a string is data, and a final payload without a blank line still arrives")
}

func TestRelayStreamHandlesALargeDelta(t *testing.T) {
	delta := strings.Repeat("ộ", 200_000)
	body := "data: {\"type\":\"TEXT_MESSAGE_CONTENT\",\"delta\":\"" + delta + "\"}\n\n"

	events := collect(t, body)
	require.Len(t, events, 1)
	assert.True(t, strings.HasSuffix(events[0], `"}`))
	assert.Greater(t, len(events[0]), len(delta), "the scanner buffer grows past the default 64 KiB")
}

func TestSplitJSONEventsKeepsNestedObjectsWhole(t *testing.T) {
	payload := `{"type":"TOOL_CALL_ARGS","delta":"{\"q\":\"hoàn kiếm\"}"}`

	assert.Equal(t, [][]byte{[]byte(payload)}, splitJSONEvents(payload))
	assert.True(t, bytes.Equal([]byte(payload), splitJSONEvents(payload)[0]))
}
