#!/usr/bin/env bash
# Seed one API user, one active trip and one JWT for the k6 backend benchmark.
# Usage: seed-bench-data.sh <output.json>
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
OUT="${1:-/tmp/harmotrek-bench-env.json}"
BASE_URL="${BASE_URL:-http://127.0.0.1:8088}"
EMAIL="${BENCH_EMAIL:-bench@harmotrek.local}"
PASSWORD="${BENCH_PASSWORD:-BenchPass123!}"
NAMESPACE="harmotrek-core"

HASH="$(htpasswd -bnBC 10 "" "$PASSWORD" | tr -d ':\n' | sed 's/^\$2y\$/\$2a\$/')"
SQL=$(cat <<SQL
INSERT INTO terms (version, content) VALUES ('2026-12-01', 'Benchmark terms') ON CONFLICT (version) DO NOTHING;
WITH u AS (
  INSERT INTO users (email, password_hash, type, email_verified_at)
  VALUES ('${EMAIL}', '${HASH}', 'traveler', now()) RETURNING user_id
), r AS (
  INSERT INTO reference_objects DEFAULT VALUES RETURNING ref_id
)
INSERT INTO travelers (user_id, ref_id, display_name)
SELECT u.user_id, r.ref_id, 'Bench User' FROM u, r;
INSERT INTO terms_acceptances (user_id, terms_version)
SELECT user_id, '2026-12-01' FROM users WHERE lower(email) = lower('${EMAIL}');
WITH u AS (SELECT user_id FROM users WHERE lower(email) = lower('${EMAIL}')),
     g AS (INSERT INTO groups DEFAULT VALUES RETURNING group_id),
     c AS (INSERT INTO conversations (conversation_id, group_id)
           SELECT 'bench-' || group_id::text, group_id FROM g RETURNING group_id),
     t AS (INSERT INTO trips (group_id, name, description, start_date, end_date)
           SELECT group_id, 'Benchmark Trip', 'backend benchmark', DATE '2026-12-20', DATE '2026-12-22' FROM c
           RETURNING trip_id, group_id)
INSERT INTO group_members (group_id, user_id, joined_at, role)
SELECT t.group_id, u.user_id, now(), 'leader' FROM t, u;
SELECT trip_id FROM trips WHERE name = 'Benchmark Trip' ORDER BY created_at DESC LIMIT 1;
SQL
)
TRIP_ID="$(kubectl -n "$NAMESPACE" exec -i deploy/postgres -- psql -qAt1 -U postgres -d harmotrek -v ON_ERROR_STOP=1 <<<"$SQL" | tail -n 1 | tr -d '[:space:]')"
if [ -z "$TRIP_ID" ]; then
  echo "failed to create benchmark trip" >&2
  exit 1
fi

LOGIN="$(curl -fsS -X POST "$BASE_URL/api/v1/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"${EMAIL}\",\"password\":\"${PASSWORD}\"}")"
TOKEN="$(jq -r '.data.access_token // empty' <<<"$LOGIN")"
USER_ID="$(jq -r '.data.user.id // empty' <<<"$LOGIN")"
if [ -z "$TOKEN" ] || [ -z "$USER_ID" ]; then
  echo "login failed: $LOGIN" >&2
  exit 1
fi

jq -n --arg base_url "$BASE_URL" --arg email "$EMAIL" --arg password "$PASSWORD" \
  --arg token "$TOKEN" --arg trip_id "$TRIP_ID" --arg user_id "$USER_ID" \
  '{base_url:$base_url,email:$email,password:$password,token:$token,trip_id:$trip_id,user_id:$user_id}' >"$OUT"
echo "wrote $OUT (trip $TRIP_ID)"
