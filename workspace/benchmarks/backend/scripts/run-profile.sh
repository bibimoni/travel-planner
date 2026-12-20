#!/usr/bin/env bash
# Run read + suggest benchmark scenarios for one Kustomize profile.
# Usage: WORKERS=2 run-profile.sh <profile-2|profile-4|profile-6|profile-8>
set -euo pipefail

PROFILE="${1:-profile-2}"
WORKERS="${WORKERS:-2}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="${BACKEND_DIR:-$(cd "$SCRIPT_DIR/.." && pwd)}"
ENV_FILE="${ENV_FILE:-$BACKEND_DIR/../../../../.env}"
RESULTS_DIR="$BACKEND_DIR/results"
MONITOR_DIR="$BACKEND_DIR/monitoring"
SUGGEST_VUS="${SUGGEST_VUS:-$WORKERS}"
SUGGEST_ITERATIONS="${SUGGEST_ITERATIONS:-8}"
MAX_DURATION="${MAX_DURATION:-15m}"
TRACE_SETTLE_SECONDS="${TRACE_SETTLE_SECONDS:-8}"
WAIT_METRIC_ATTEMPTS="${WAIT_METRIC_ATTEMPTS:-60}"

RUN_SUMMARY="$(WORKERS="$WORKERS" "$BACKEND_DIR/k8s/deploy.sh" "$PROFILE" --validate-only)"
RUN_ID="$PROFILE"
if [ "$WORKERS" -ne 2 ]; then RUN_ID="$PROFILE-w$WORKERS"; fi
ENV_JSON="${ENV_JSON:-/tmp/harmotrek-bench-env-${RUN_ID}.json}"

mkdir -p "$RESULTS_DIR"
SERVICES_CSV="$RESULTS_DIR/services-$RUN_ID.csv"
rm -f "$SERVICES_CSV"
echo "$RUN_SUMMARY run-id=$RUN_ID suggest-vus=$SUGGEST_VUS iterations-per-vu=$SUGGEST_ITERATIONS"

wait_url() {
  local url="$1"
  for _ in $(seq 1 60); do
    if curl -sS -o /dev/null "$url" >/dev/null 2>&1; then return 0; fi
    sleep 1
  done
  echo "timed out waiting for $url" >&2
  return 1
}

wait_metric() {
  local scenario="$1"
  local expected="${2:-0}"
  for _ in $(seq 1 "$WAIT_METRIC_ATTEMPTS"); do
    local selector count worker_count
    if [ "$expected" -gt 0 ] 2>/dev/null; then
      selector='service_name="harmotrek-api",span_name!~"postgres.*|redis.*",'
    else
      selector=''
    fi
    count=$(curl -fsS --get 'http://127.0.0.1:9091/api/v1/query' \
      --data-urlencode "query=sum(traces_span_metrics_duration_milliseconds_count{${selector}bench_scenario=\"${scenario}\"})" \
      | jq -r 'if (.data.result|length)>0 then .data.result[0].value[1] else "0" end')
    if [ "$expected" -gt 0 ] 2>/dev/null; then
      worker_count=$(curl -fsS --get 'http://127.0.0.1:9091/api/v1/query' \
        --data-urlencode "query=sum(traces_span_metrics_duration_milliseconds_count{service_name=\"harmotrek-worker\",bench_scenario=\"${scenario}\"})" \
        | jq -r 'if (.data.result|length)>0 then .data.result[0].value[1] else "0" end')
      if [ "${count%.*}" -ge "$expected" ] && [ "${worker_count%.*}" -ge "$expected" ] 2>/dev/null; then return 0; fi
    elif [ "${count%.*}" -gt 0 ] 2>/dev/null; then return 0; fi
    sleep 1
  done
  echo "timed out waiting for spanmetrics scenario=$scenario (expected API count=$expected)" >&2
  return 1
}

reset_monitoring() {
  docker compose --env-file "$ENV_FILE" -f "$MONITOR_DIR/docker-compose.yaml" down -v >/dev/null 2>&1 || true
  docker compose --env-file "$ENV_FILE" -f "$MONITOR_DIR/docker-compose.yaml" up -d >/dev/null
  wait_url 'http://127.0.0.1:9091/-/ready'
  wait_url 'http://127.0.0.1:3200/ready'
  for _ in $(seq 1 30); do
    if curl -sS -o /dev/null --max-time 1 http://127.0.0.1:4318/ 2>/dev/null; then return 0; fi
    sleep 1
  done
  echo "alloy OTLP HTTP endpoint did not start" >&2
  return 1
}

echo "[$RUN_ID] reset monitoring"
reset_monitoring

echo "[$RUN_ID] deploy k8s core"
WORKERS="$WORKERS" "$BACKEND_DIR/k8s/deploy.sh" "$PROFILE"

echo "[$RUN_ID] seed user/trip"
"$BACKEND_DIR/k8s/seed-bench-data.sh" "$ENV_JSON"
BASE_URL=$(jq -r .base_url "$ENV_JSON")
TOKEN=$(jq -r .token "$ENV_JSON")
TRIP_ID=$(jq -r .trip_id "$ENV_JSON")

echo "[$RUN_ID] check nginx/API"
curl -fsS "$BASE_URL/nginx-health" >/dev/null
curl -fsS "$BASE_URL/healthz" >/dev/null

echo "[$RUN_ID] read scenario"
k6 run \
  -e BASE_URL="$BASE_URL" -e TOKEN="$TOKEN" -e TRIP_ID="$TRIP_ID" \
  -e SCENARIO=read -e VUS="${READ_VUS:-5}" -e DURATION="${READ_DURATION:-30s}" \
  -e SUMMARY_OUT="$RESULTS_DIR/read-$RUN_ID.json" \
  "$BACKEND_DIR/k6/bench.js" >"$RESULTS_DIR/read-$RUN_ID.log" 2>&1
sleep "$TRACE_SETTLE_SECONDS"
wait_metric read
"$SCRIPT_DIR/collect-services.sh" "$RUN_ID" read "$SERVICES_CSV"

echo "[$RUN_ID] suggest scenario"
k6 run \
  -e BASE_URL="$BASE_URL" -e TOKEN="$TOKEN" -e TRIP_ID="$TRIP_ID" \
  -e SCENARIO=suggest -e VUS="$SUGGEST_VUS" -e ITERATIONS="$SUGGEST_ITERATIONS" \
  -e MAX_DURATION="$MAX_DURATION" \
  -e SUMMARY_OUT="$RESULTS_DIR/suggest-$RUN_ID.json" \
  "$BACKEND_DIR/k6/bench.js" >"$RESULTS_DIR/suggest-$RUN_ID.log" 2>&1
sleep "$TRACE_SETTLE_SECONDS"
EXPECTED_API_SPANS=$(jq -r '.metrics.http_reqs.values.count' "$RESULTS_DIR/suggest-$RUN_ID.json")
wait_metric suggest "$EXPECTED_API_SPANS"
"$SCRIPT_DIR/collect-services.sh" "$RUN_ID" suggest "$SERVICES_CSV"

kubectl -n harmotrek-core logs deploy/nginx >"$RESULTS_DIR/nginx-$RUN_ID.log" 2>/dev/null || true
kubectl -n harmotrek-core get resourcequota core-quota -o json >"$RESULTS_DIR/quota-$RUN_ID.json"
kubectl -n harmotrek-core get deployment -o json >"$RESULTS_DIR/deployments-$RUN_ID.json"

echo "[$RUN_ID] done"
column -s, -t "$SERVICES_CSV" || cat "$SERVICES_CSV"
