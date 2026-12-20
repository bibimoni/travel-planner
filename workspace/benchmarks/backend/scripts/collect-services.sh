#!/usr/bin/env bash
# Append per-service latency percentiles for one scenario.
# Usage: collect-services.sh <run-id> <read|suggest> <out.csv>
set -euo pipefail

RUN_ID="$1"
SCENARIO="$2"
OUT="$3"
PROM_URL="${PROM_URL:-http://127.0.0.1:9091}"

query() {
  curl -fsS --get "$PROM_URL/api/v1/query" --data-urlencode "query=$1" \
    | jq -r 'if (.data.result | length) > 0 then .data.result[0].value[1] else "NaN" end'
}

fmt() {
  awk -v value="$1" 'BEGIN { if (value == "" || value == "NaN") print "NaN"; else printf "%.3f", value }'
}

percentile() {
  local file="$1" p="$2" n idx
  n=$(wc -l <"$file" | tr -d ' ')
  if [ "$n" -eq 0 ]; then echo NaN; return; fi
  idx=$(awk -v n="$n" -v p="$p" 'BEGIN { x=n*p; i=int(x); if (x>i) i++; if (i<1) i=1; if (i>n) i=n; print i }')
  sort -n "$file" | sed -n "${idx}p"
}

prom_row() {
  local service="$1" selector="$2"
  local p50 p95 p99 count
  p50=$(query "histogram_quantile(0.50, sum by (le) (traces_span_metrics_duration_milliseconds_bucket{bench_scenario=\"${SCENARIO}\",${selector}}))")
  p95=$(query "histogram_quantile(0.95, sum by (le) (traces_span_metrics_duration_milliseconds_bucket{bench_scenario=\"${SCENARIO}\",${selector}}))")
  p99=$(query "histogram_quantile(0.99, sum by (le) (traces_span_metrics_duration_milliseconds_bucket{bench_scenario=\"${SCENARIO}\",${selector}}))")
  count=$(query "sum(traces_span_metrics_duration_milliseconds_count{bench_scenario=\"${SCENARIO}\",${selector}})")
  if [ "$count" = "NaN" ] || [ -z "$count" ]; then return; fi
  printf '%s,%s,%s,%s,%s,%s,%s\n' "$RUN_ID" "$SCENARIO" "$service" "$(fmt "$p50")" "$(fmt "$p95")" "$(fmt "$p99")" "$count" >>"$OUT"
}

nginx_logs() {
  local pod uid node dir
  pod=$(kubectl -n harmotrek-core get pods -l app=nginx -o jsonpath='{.items[0].metadata.name}' 2>/dev/null || true)
  if [ -z "$pod" ]; then
    kubectl -n harmotrek-core logs deploy/nginx 2>/dev/null
    return
  fi
  uid=$(kubectl -n harmotrek-core get pod "$pod" -o jsonpath='{.metadata.uid}')
  node=$(kubectl -n harmotrek-core get pod "$pod" -o jsonpath='{.spec.nodeName}')
  dir="/var/log/pods/harmotrek-core_${pod}_${uid}/nginx"
  if docker exec "$node" sh -c "ls ${dir}/*.log* >/dev/null 2>&1"; then
    # CRI gzip-rotated logs must be decompressed before the JSON parser sees them.
    docker exec "$node" sh -c 'for file in '"${dir}"'/*; do
      [ -f "$file" ] || continue
      case "$file" in
        *.gz) gzip -dc -- "$file" ;;
        *) cat -- "$file" ;;
      esac
    done' 2>/dev/null
  else
    kubectl -n harmotrek-core logs "$pod" 2>/dev/null
  fi
}

nginx_row() {
  local tmp n p50 p95 p99
  tmp=$(mktemp)
  nginx_logs \
    | LC_ALL=C sed -E 's/^[^ ]+ (stdout|stderr) [FP] //' \
    | jq -Rr --arg scenario "$SCENARIO" '
        fromjson? // empty
        | select(type == "object" and .uri != null)
        | select(if $scenario == "read" then
              (.method == "GET" and (.uri | startswith("/api/v1/trips/")) and ((.uri | contains("/plans/")) | not))
            else
              (.method == "POST" and (.uri | endswith("/plans/suggest")))
            end)
        | ((.request_time | tonumber) * 1000)
      ' >"$tmp" || true
  n=$(wc -l <"$tmp" | tr -d ' ')
  p50=$(percentile "$tmp" 0.50)
  p95=$(percentile "$tmp" 0.95)
  p99=$(percentile "$tmp" 0.99)
  rm -f "$tmp"
  printf '%s,%s,%s,%s,%s,%s,%s\n' "$RUN_ID" "$SCENARIO" "nginx" "$(fmt "$p50")" "$(fmt "$p95")" "$(fmt "$p99")" "$n" >>"$OUT"
}

if [ ! -f "$OUT" ]; then
  printf 'run_id,scenario,service,p50_ms,p95_ms,p99_ms,samples\n' >"$OUT"
fi

prom_row api 'service_name="harmotrek-api",span_name!~"postgres.*|redis.*"'
prom_row postgres 'span_name=~"postgres.*"'
prom_row redis 'span_name=~"redis.*"'
prom_row worker 'service_name="harmotrek-worker"'
nginx_row
