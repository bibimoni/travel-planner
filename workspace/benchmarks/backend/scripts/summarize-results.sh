#!/usr/bin/env bash
# Build overall.csv from every recognized k6 summary JSON file.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RESULTS_DIR="$(cd "$SCRIPT_DIR/../results" && pwd)"
OUT="$RESULTS_DIR/overall.csv"
TMP=$(mktemp)
trap 'rm -f "$TMP"' EXIT
TAB=$(printf '\t')

for file in "$RESULTS_DIR"/read-profile-*.json "$RESULTS_DIR"/suggest-profile-*.json; do
  [ -f "$file" ] || continue
  name=$(basename "$file")
  if [[ "$name" =~ ^(read|suggest)-profile-(2|4|6|8)(-w([0-9]+))?\.json$ ]]; then
    scenario="${BASH_REMATCH[1]}"
    profile="profile-${BASH_REMATCH[2]}"
    profile_number="${BASH_REMATCH[2]}"
    workers="${BASH_REMATCH[4]:-2}"
  else
    continue
  fi
  scenario_order=0
  if [ "$scenario" = suggest ]; then scenario_order=1; fi
  row=$(jq -r --arg profile "$profile" --arg scenario "$scenario" --argjson workers "$workers" '
    .metrics.http_req_duration.values as $d
    | .metrics.http_reqs.values as $r
    | .metrics.http_req_failed.values as $f
    | [$profile, $workers, $scenario, ($r.count // 0), ($r.rate // 0), ($f.rate // 0),
       ($d.med // "NaN"), ($d["p(95)"] // "NaN"), ($d["p(99)"] // "NaN"),
       ($d.avg // "NaN"), ($d.min // "NaN"), ($d.max // "NaN")]
    | @csv
  ' "$file")
  printf '%s\t%s\t%s\t%s\n' "$profile_number" "$workers" "$scenario_order" "$row" >>"$TMP"
done

printf 'profile,workers,scenario,requests,rps,error_rate,p50_ms,p95_ms,p99_ms,avg_ms,min_ms,max_ms\n' >"$OUT"
LC_ALL=C sort -s -t "$TAB" -k1,1n -k2,2n -k3,3n "$TMP" | cut -f4- >>"$OUT"
cat "$OUT"
