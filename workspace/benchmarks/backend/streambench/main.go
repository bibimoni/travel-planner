package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type config struct {
	baseURL, tripID, token, model, runID, scenario, prompt string
	answers                                                map[string]any
	iterations                                             int
	timeout                                                time.Duration
	outDir                                                 string
}

type phaseInput struct {
	phase string
	body  any
}

func stringFlag(value, name string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return value, nil
}

func readConfig() (config, error) {
	base := flag.String("base-url", "http://127.0.0.1:8088", "public Nginx entry point")
	tokenFile := flag.String("token-file", "", "file containing only a benchmark access token")
	tripID := flag.String("trip-id", "", "benchmark trip UUID")
	model := flag.String("model-id", "", "configured model id (informational; verify the harness separately)")
	runID := flag.String("run-id", "assistant-pilot", "artifact/run label")
	scenario := flag.String("scenario", "assistant-sse", "X-Bench-Scenario value")
	prompt := flag.String("prompt", "Lên lịch Hoàn Kiếm trong 2 ngày. Sau khi có phương án, giải thích ngắn lý do chọn bằng tiếng Việt.", "first user request")
	promptFile := flag.String("prompt-file", "", "read the fixed first prompt from this file")
	answersFile := flag.String("answers-file", "", "JSON object of answer values, keyed by form question id")
	outDir := flag.String("out-dir", "../results", "directory for nonsecret artifacts")
	iterations := flag.Int("iterations", 1, "number of serial workflows (1-20)")
	timeout := flag.Duration("phase-timeout", 360*time.Second, "maximum duration of one run")
	flag.Parse()

	parsed := config{baseURL: strings.TrimRight(*base, "/"), tripID: strings.TrimSpace(*tripID), model: *model,
		runID: *runID, scenario: *scenario, prompt: *prompt, iterations: *iterations, timeout: *timeout, outDir: *outDir}
	var err error
	if parsed.token, err = readSecret(*tokenFile); err != nil {
		return parsed, err
	}
	for name, value := range map[string]string{"trip id": parsed.tripID, "model id": parsed.model, "run id": parsed.runID, "scenario": parsed.scenario} {
		if _, err := stringFlag(value, name); err != nil {
			return parsed, err
		}
	}
	if !uuidLike(parsed.tripID) {
		return parsed, fmt.Errorf("trip-id must be a UUID")
	}
	if strings.ContainsAny(parsed.runID, "/\\\x00") {
		return parsed, fmt.Errorf("run-id must not be a path")
	}
	if parsed.iterations < 1 || parsed.iterations > 20 {
		return parsed, fmt.Errorf("iterations must be between 1 and 20")
	}
	if parsed.timeout <= 0 {
		return parsed, fmt.Errorf("phase-timeout must be positive")
	}
	if *promptFile != "" {
		body, err := os.ReadFile(*promptFile)
		if err != nil {
			return parsed, err
		}
		parsed.prompt = string(body)
	}
	if strings.TrimSpace(parsed.prompt) == "" {
		return parsed, fmt.Errorf("prompt must not be empty")
	}
	body, err := os.ReadFile(*answersFile)
	if err != nil {
		return parsed, fmt.Errorf("read answers: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&parsed.answers); err != nil {
		return parsed, fmt.Errorf("parse answers JSON: %w", err)
	}
	return parsed, nil
}

func readSecret(name string) (string, error) {
	body, err := os.ReadFile(name)
	if err != nil {
		return "", fmt.Errorf("read token file: %w", err)
	}
	token := strings.TrimSpace(string(body))
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return "", fmt.Errorf("token file must contain one non-empty, single-line access token")
	}
	return token, nil
}

func uuidLike(id string) bool {
	if len(id) != 36 {
		return false
	}
	for index, char := range id {
		if index == 8 || index == 13 || index == 18 || index == 23 {
			if char != '-' {
				return false
			}
		} else if !strings.ContainsRune("0123456789abcdefABCDEF", char) {
			return false
		}
	}
	return true
}

func promptInput(cfg config, iteration int) any {
	return map[string]any{
		"threadId": cfg.tripID,
		"runId":    fmt.Sprintf("bench-stream-%d-%d", iteration, time.Now().UnixNano()),
		"messages": []map[string]any{{"id": fmt.Sprintf("bench-message-%d", iteration), "role": "user", "content": cfg.prompt}},
		"tools":    []any{}, "context": []any{}, "state": map[string]any{}, "forwardedProps": map[string]any{},
	}
}

func setError(result *streamResult, errorKind string) {
	if result.ErrorKind == "" {
		result.ErrorKind = errorKind
	}
}

func executeStage(cfg config, httpClient *http.Client, input phaseInput) (*streamResult, error) {
	result := newStreamResult(0, input.phase)
	body, err := json.Marshal(input.body)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.baseURL+"/api/v1/trips/"+url.PathEscape(cfg.tripID)+"/system-requests", bytes.NewReader(body))
	if err != nil {
		return result, err
	}
	request.Header.Set("Authorization", "Bearer "+cfg.token)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "text/event-stream")
	request.Header.Set("Accept-Encoding", "identity")
	request.Header.Set("X-Bench-Scenario", cfg.scenario)
	response, err := httpClient.Do(request)
	if err != nil {
		setError(result, "transport_error")
		result.finish(err, 0, time.Since(result.started))
		return result, nil
	}
	defer response.Body.Close()
	headersMS := durationMS(time.Since(result.started))
	result.HeadersMS = headersMS
	if response.StatusCode != http.StatusOK {
		text, readErr := io.ReadAll(io.LimitReader(response.Body, 8192))
		errorKind := fmt.Sprintf("http_%d", response.StatusCode)
		var payload map[string]any
		if json.Unmarshal(text, &payload) == nil {
			if code, ok := payload["code"].(string); ok && code != "" {
				errorKind += ":" + code
			}
		}
		setError(result, errorKind)
		if readErr == nil {
			readErr = errors.New("non-200 status")
		}
		result.finish(readErr, response.StatusCode, time.Since(result.started))
		return result, nil
	}
	if !strings.HasPrefix(strings.ToLower(response.Header.Get("Content-Type")), "text/event-stream") {
		setError(result, "not_event_stream")
		result.headersError(response.StatusCode)
		return result, nil
	}

	eventPath := filepath.Join(cfg.outDir, fmt.Sprintf("%s-%s-events.jsonl", cfg.runID, input.phase))
	eventFile, createErr := os.Create(eventPath)
	if createErr != nil {
		return result, createErr
	}
	encoder := json.NewEncoder(eventFile)
	logEvent := func(event eventRecord) error { return encoder.Encode(event) }
	readErr := readStream(response.Body, result, logEvent)
	closeErr := eventFile.Close()
	if errors.Is(readErr, io.EOF) {
		readErr = nil
	}
	if readErr == nil && closeErr != nil {
		readErr = closeErr
	}
	result.finish(readErr, response.StatusCode, time.Since(result.started))
	return result, nil
}

func (r *streamResult) headersError(status int) {
	r.finish(errors.New("HTTP response is not an AG-UI SSE stream"), status, time.Since(r.started))
}

type senderRequest struct {
	ID     string `json:"id"`
	Result struct {
		PendingQuestion string `json:"pending_question"`
	} `json:"result"`
	ToolCalls []struct {
		ToolCallID string          `json:"tool_call_id"`
		ToolName   string          `json:"tool_name"`
		Args       json.RawMessage `json:"args"`
	} `json:"tool_calls"`
}

func discoverPendingForm(cfg config, httpClient *http.Client, runID string) (*pendingForm, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		cfg.baseURL+"/api/v1/trips/"+url.PathEscape(cfg.tripID)+"/system-requests?page=1&page_size=50", nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+cfg.token)
	response, err := httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pending-question lookup returned HTTP %d", response.StatusCode)
	}
	var envelope struct {
		Data struct {
			Requests []senderRequest `json:"requests"`
		} `json:"data"`
	}
	decoder := json.NewDecoder(io.LimitReader(response.Body, 2*1024*1024))
	decoder.UseNumber()
	if err := decoder.Decode(&envelope); err != nil {
		return nil, fmt.Errorf("decode sender history: %w", err)
	}
	var selected *senderRequest
	for index := range envelope.Data.Requests {
		item := &envelope.Data.Requests[index]
		if item.Result.PendingQuestion == "" {
			continue
		}
		if selected == nil || item.ID == runID {
			selected = item
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("API has no pending question for run %s", runID)
	}
	for _, call := range selected.ToolCalls {
		if call.ToolCallID != selected.Result.PendingQuestion || call.ToolName != "ask_user" {
			continue
		}
		var args struct {
			Questions []question `json:"questions"`
		}
		argsDecoder := json.NewDecoder(bytes.NewReader(call.Args))
		argsDecoder.UseNumber()
		if err := argsDecoder.Decode(&args); err != nil {
			return nil, fmt.Errorf("decode pending ask_user form: %w", err)
		}
		if len(args.Questions) == 0 {
			return nil, fmt.Errorf("pending ask_user form has no questions")
		}
		return &pendingForm{ToolCallID: selected.Result.PendingQuestion, Questions: args.Questions}, nil
	}
	return nil, fmt.Errorf("pending question %s has no matching ask_user call", selected.Result.PendingQuestion)
}

func writeCSV(outDir, runID, scenario, model, tripID string, rows []*streamResult) error {
	output, err := os.Create(filepath.Join(outDir, runID+".csv"))
	if err != nil {
		return err
	}
	defer output.Close()
	writer := csv.NewWriter(output)
	header := []string{"scenario", "trip_id", "model", "batch_run_id", "run_id", "iteration", "phase", "status", "error_kind", "http_status", "started_at", "headers_ms", "first_event_ms", "first_text_ms", "first_tool_result_ms", "first_plan_ms", "run_finished_ms", "end_to_end_ms", "max_text_stall_ms", "word_count", "rune_count", "stream_words_per_s", "end_to_end_words_per_s", "event_count", "text_delta_count", "tool_call_count", "plan_result_count", "form_result_count"}
	if err := writer.Write(header); err != nil {
		return err
	}
	for _, row := range rows {
		write := []string{scenario, tripID, model, runID, row.RunID, strconv.Itoa(row.Iteration), row.Phase, row.Status, row.ErrorKind, strconv.Itoa(row.HTTPStatus), row.StartedAt}
		for _, value := range []*float64{row.HeadersMS, row.FirstEventMS, row.FirstTextMS, row.FirstToolResult, row.FirstPlanMS, row.RunFinishedMS, row.EndToEndMS, row.MaxTextStallMS} {
			write = append(write, nullable(value))
		}
		write = append(write, strconv.Itoa(row.WordCount), strconv.Itoa(row.RuneCount), nullable(row.StreamWordsPerS), nullable(row.EndToEndWordsPer), strconv.Itoa(row.EventCount), strconv.Itoa(row.TextDeltaCount), strconv.Itoa(row.ToolCallCount), strconv.Itoa(row.PlanResultCount), strconv.Itoa(row.FormResultCount))
		if err := writer.Write(write); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func nullable(value *float64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatFloat(*value, 'f', 3, 64)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := readConfig()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.outDir, 0o750); err != nil {
		return err
	}
	httpClient := &http.Client{
		Transport:     &http.Transport{DisableCompression: true},
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}
	started := time.Now()
	var rows []*streamResult
	completed := 0
	for iteration := 1; iteration <= cfg.iterations; iteration++ {
		input := phaseInput{phase: fmt.Sprintf("initial-%02d", iteration), body: promptInput(cfg, iteration)}
		initial, stageErr := executeStage(cfg, httpClient, input)
		if stageErr != nil {
			return stageErr
		}
		initial.Iteration = iteration
		rows = append(rows, initial)
		if initial.ErrorKind != "" || !initial.finished {
			if writeErr := writeCSV(cfg.outDir, cfg.runID, cfg.scenario, cfg.model, cfg.tripID, rows); writeErr != nil {
				return writeErr
			}
			return fmt.Errorf("initial run did not complete: %s", initial.ErrorKind)
		}
		if initial.PlanResultCount == 0 {
			serverPending, pendingErr := discoverPendingForm(cfg, httpClient, initial.RunID)
			if pendingErr != nil {
				if initial.pending != nil {
					initial.Status = "pending_form_unavailable"
				}
				if writeErr := writeCSV(cfg.outDir, cfg.runID, cfg.scenario, cfg.model, cfg.tripID, rows); writeErr != nil {
					return writeErr
				}
				return pendingErr
			}
			initial.pending = serverPending
			secondBody, buildErr := answerEnvelope(initial.pending, cfg.answers)
			if buildErr != nil {
				initial.Status = "missing_required_answers"
				setError(initial, "missing_required_answers")
				_ = writeCSV(cfg.outDir, cfg.runID, cfg.scenario, cfg.model, cfg.tripID, rows)
				return buildErr
			}
			second, answerErr := executeStage(cfg, httpClient, phaseInput{phase: fmt.Sprintf("answer-%02d", iteration), body: secondBody})
			if answerErr != nil {
				return answerErr
			}
			second.Iteration = iteration
			rows = append(rows, second)
			if second.ErrorKind != "" || !second.finished || second.PlanResultCount == 0 {
				_ = writeCSV(cfg.outDir, cfg.runID, cfg.scenario, cfg.model, cfg.tripID, rows)
				return fmt.Errorf("answer run produced no validated itinerary: %s (plans=%d)", second.ErrorKind, second.PlanResultCount)
			}
			if second.pending != nil {
				_ = writeCSV(cfg.outDir, cfg.runID, cfg.scenario, cfg.model, cfg.tripID, rows)
				return fmt.Errorf("assistant requested another unanswered form")
			}
		}
		completed++
		if writeErr := writeCSV(cfg.outDir, cfg.runID, cfg.scenario, cfg.model, cfg.tripID, rows); writeErr != nil {
			return writeErr
		}
	}
	summary := map[string]any{
		"scenario": cfg.scenario, "model": cfg.model, "trip_id": cfg.tripID,
		"iterations": cfg.iterations, "completed_iterations": completed,
		"wall_ms":       float64(time.Since(started)) / float64(time.Millisecond),
		"prompt_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(cfg.prompt))),
		"started_at":    started.UTC().Format(time.RFC3339Nano), "timeouts_are_errors": true,
	}
	metadata, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(cfg.outDir, cfg.runID+"-summary.json"), append(metadata, '\n'), 0o640); err != nil {
		return err
	}
	fmt.Printf("completed %d/%d workflows; artifacts: %s/%s.csv\n", completed, cfg.iterations, cfg.outDir, cfg.runID)
	return nil
}
