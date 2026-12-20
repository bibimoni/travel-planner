# Assistant SSE streaming benchmark

This standalone Go client measures the **existing assistant SSE flow** through
`POST /api/v1/trips/{trip_id}/system-requests`: the AG-UI stream for the assistant that
calls `suggest_itinerary` internally. It does not change or replace any API, solver,
frontend, or Harness code. Direct `POST /api/v1/trips/{trip_id}/plans/suggest` remains a
single complete JSON response and is not measured here.

## Measurement stages

The itinerary assistant normally uses two runs on a fresh trip:

1. **Initial run**: the user prompt triggers `suggest_itinerary(check=true)`. Gin returns a
   prefilled review form and pauses the run. The probe reads the sender history
   (`GET /api/v1/trips/{trip_id}/system-requests`) to get the authoritative pending
   `ask_user` call ID and question definitions; it does not guess the derived ID.
2. **Answer run**: the probe posts `{"answer":{"tool_call_id":"...","answers":{...}}}` with
   the bench values. This starts a new run that calls `suggest_itinerary(check=false)`,
   waits for the solver, returns actual plans, and generates the final text answer.

A row is only considered a completed workflow when the final run contains an actual
non-empty `plans` result. A form-only stage is valid and is retained, but an iteration
that never produces a verified plan fails the probe.

## Metrics

- `headers_ms` (TTFB): request send to HTTP response headers.
- `first_event_ms`: request send to first complete, non-heartbeat AG-UI event. Heartbeat
  comments (`: heartbeat`) are ignored.
- `first_tool_result_ms`: request send to the first `suggest_itinerary` tool result
  (a review form can arrive here before an actual plan).
- `first_plan_ms`: request send to the first `suggest_itinerary` result containing
  non-empty `plans`.
- `first_text_ms` (TTFT): request send to the first non-whitespace
  `TEXT_MESSAGE_CONTENT.delta`.
- `run_finished_ms`: request send to the AG-UI `RUN_FINISHED` event.
- `end_to_end_ms`: request send until the HTTP response body reaches EOF.
- `max_text_stall_ms`: largest gap between consecutive non-empty text deltas.
- `word_count`: Unicode-whitespace-delimited fields of the complete assembled text
  response. Splitting is done after assembly, so deltas that split a word do not inflate
  the count.
- `stream_words_per_s`: `word_count` divided by the time between the first and last
  non-empty text deltas. It measures the active text-delivery window.
- `end_to_end_words_per_s`: `word_count` divided by end-to-end workflow-run latency.

A form-only stage has **empty** text metrics, not zero. The SSE/AG-UI stream does not
expose provider output-token usage; text deltas are not token counts. This tool therefore
reports words, not model tokens.

The CLI timestamps are captured on the client as bytes arrive; events are never reconstructed
from server logs.

## What the model metadata means

`--model-id` is the configured model identifier used by the benchmark Harness. It is
recorded as experimental metadata; the probe cannot identify an external LLM from an SSE
event. The companion launcher `../scripts/assistant-harness.sh` configures the separate
benchmark Harness with the same ID and verifies that ID is returned by the configured
gateway's `/models` endpoint.

## Run

From `workspace/benchmarks/backend/streambench`:

```sh
go test ./...

mkdir -m 700 ../results
TOKEN_FILE=$(mktemp)
chmod 600 "$TOKEN_FILE"
# Read only the local benchmark token from the fixture without printing it:
jq -r '.token' /tmp/harmotrek-bench-env-assistant.json > "$TOKEN_FILE"
TRIP_ID=$(jq -r '.trip_id' /tmp/harmotrek-bench-env-assistant.json)

go run . \
  --base-url http://127.0.0.1:8088 \
  --token-file "$TOKEN_FILE" \
  --trip-id "$TRIP_ID" \
  --model-id deepseek-v4.1-flash \
  --run-id assistant-sse-01 \
  --iterations 1 \
  --answers-file sample-answers.json \
  --out-dir ../results \
  --phase-timeout 300s
rm -f "$TOKEN_FILE"
```

Use a fresh trip per batch sample when comparing timings, because a trip's conversation
history grows across requests. The probe supports multiple serial iterations for
smoke-testing, but those rows are not independent samples.

## Artifacts

- `<run-id>.csv`: one row per HTTP run/phase (initial, answer), in milliseconds/floats.
  Empty cells indicate a metric that was not observable, e.g. TTFT on a form-only run.
- `<run-id>-<phase>.jsonl`: non-secret event timeline (offsets, event types, run IDs,
  tool names/IDs, result kind, text-delta rune counts). It never contains bearer tokens,
  prompts, generated text, or tool arguments/results.
- `<run-id>-summary.json`: batch metadata, including trip ID, configured model ID, prompt
  hash, iteration count, and wall time.

The Go tests use synthetic SSE chunks solely as parser fixtures; they are not benchmark
measurements.
