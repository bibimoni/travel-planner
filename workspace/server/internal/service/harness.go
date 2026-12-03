package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// RunRequest is one AG-UI RunAgentInput handed to the Harness.
type RunRequest struct {
	RequestID string
	RunToken  string
	Body      []byte
}

// RunStream is the Harness's answer: a channel of raw AG-UI events that is closed when the run ends.
type RunStream struct {
	Events <-chan []byte
}

// HarnessService is the HTTP client to the Harness (Pi in RPC mode behind OpenShell).
type HarnessService interface {
	Run(ctx context.Context, request RunRequest) (RunStream, error)
}

type HarnessConfig struct {
	URL            string
	RunPath        string
	Timeout        time.Duration
	StreamBuffer   int
	RequestTimeout time.Duration
}

type harnessService struct {
	config HarnessConfig
	client *http.Client
}

func NewHarnessService(config HarnessConfig) HarnessService {
	return &harnessService{
		config: config,
		// The run timeout bounds the whole exchange; the client must not cut a slow run first.
		client: &http.Client{Timeout: 0},
	}
}

func (s *harnessService) Run(ctx context.Context, request RunRequest) (RunStream, error) {
	// The run must finish even when the browser leaves, so it gets its own deadline.
	runCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.config.Timeout)
	httpRequest, err := http.NewRequestWithContext(runCtx, http.MethodPost,
		strings.TrimRight(s.config.URL, "/")+s.config.RunPath, bytes.NewReader(request.Body))
	if err != nil {
		cancel()
		return RunStream{}, fmt.Errorf("build harness request: %w", err)
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Accept", "text/event-stream")
	httpRequest.Header.Set("X-Run-Token", request.RunToken)
	response, err := s.client.Do(httpRequest)
	if err != nil {
		cancel()
		if errors.Is(err, context.DeadlineExceeded) {
			return RunStream{}, model.ErrAssistantUnavailable
		}
		return RunStream{}, fmt.Errorf("%w: call harness: %w", model.ErrAssistantUnavailable, err)
	}
	if response.StatusCode == http.StatusServiceUnavailable {
		response.Body.Close()
		cancel()
		return RunStream{}, model.ErrAssistantBusy
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		cancel()
		return RunStream{}, fmt.Errorf("%w: harness answered %d", model.ErrAssistantUnavailable, response.StatusCode)
	}

	buffer := s.config.StreamBuffer
	if buffer <= 0 {
		buffer = 16
	}
	events := make(chan []byte, buffer)
	go func() {
		defer cancel()
		defer response.Body.Close()
		defer close(events)
		relayStream(response.Body, events, runCtx)
	}()
	return RunStream{Events: events}, nil
}

// relayStream forwards the SSE data payloads one event at a time. A frame may carry
// several JSON events back to back, so the payload is split on JSON value boundaries.
func relayStream(body io.Reader, events chan<- []byte, ctx context.Context) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	var frame strings.Builder
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			if data, ok := strings.CutPrefix(line, "data:"); ok {
				frame.WriteString(strings.TrimSpace(data))
			}
			continue
		}
		for _, event := range splitJSONEvents(frame.String()) {
			select {
			case events <- event:
			case <-ctx.Done():
				return
			}
		}
		frame.Reset()
	}
	for _, event := range splitJSONEvents(frame.String()) {
		select {
		case events <- event:
		case <-ctx.Done():
			return
		}
	}
}

// splitJSONEvents cuts a payload into its top-level JSON objects, keeping each byte.
func splitJSONEvents(payload string) [][]byte {
	events := make([][]byte, 0, 4)
	depth, start, inString, escaped := 0, -1, false, false
	for i, r := range payload {
		switch {
		case escaped:
			escaped = false
		case inString && r == '\\':
			escaped = true
		case r == '"':
			inString = !inString
		case inString:
		case r == '{':
			if depth == 0 {
				start = i
			}
			depth++
		case r == '}':
			depth--
			if depth == 0 && start >= 0 {
				// Copy: the caller keeps each event after this loop moves on.
				events = append(events, []byte(payload[start:i+1]))
				start = -1
			}
		}
	}
	return events
}

// EventType reads the AG-UI event type of a raw event without decoding the whole payload.
func EventType(event []byte) string {
	var envelope struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(event, &envelope); err != nil {
		return ""
	}
	return envelope.Type
}
