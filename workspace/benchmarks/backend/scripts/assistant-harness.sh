#!/usr/bin/env bash
# Run one external Harness for the assistant-stream benchmark; never alter the regular Harness.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/../../.env}"
ACTION="${1:-up}"
MODEL="${BENCH_MODEL:-deepseek-v4.1-flash}"
API_URL="${BENCH_API_URL:-http://host.docker.internal:18080/healthz}"
API_URL="${API_URL%/healthz}"
NAME="harmotrek-assistant-benchmark-harness"
IMAGE="harmotrek/harness:local"
NETWORK="${HARNESS_NETWORK:-harmotrek_default}"
RUNTIME="${HARNESS_RUNTIME_DIR:-/tmp/harmotrek-assistant-benchmark-harness}"
MAX_RUNS="${HARNESS_MAX_CONCURRENT_RUNS:-1}"
EXPECTED_QUOTA_CPU="4"
EXPECTED_QUOTA_MEMORY="4Gi"
EXPECTED_WORKERS=2

render_config() {
  local out="$1"
  awk -v url="$API_URL" -v model="$MODEL" -v limit="$MAX_RUNS" '
    /^api_url:/ { $0="api_url: " url }
    /^model:/ { $0="model: " model }
    /^max_concurrent_runs:/ { $0="max_concurrent_runs: " limit }
    { print }
  ' "$ROOT/config/harness/config.yaml" >"$out"
  chmod 600 "$out"
}

if [ "$ACTION" = "--validate-only" ]; then
  runtime="$(mktemp -d /tmp/harmotrek-assistant-config.XXXXXX)"
  render_config "$runtime/config.yaml"
  [ "$(rg -c '^api_url: http://host.docker.internal:18080$' "$runtime/config.yaml")" -eq 1 ]
  [ "$(rg -c '^model: deepseek-v4.1-flash$' "$runtime/config.yaml")" -eq 1 ]
  [ "$(rg -c '^max_concurrent_runs: 1$' "$runtime/config.yaml")" -eq 1 ]
  jq -e '[.providers[].models[].id] | index("deepseek-v4.1-flash") != null' "$ROOT/config/harness/models.json" >/dev/null
  printf 'External Harness configuration is valid; model id is registered.\n'
  rm -rf "$runtime"
  exit 0
fi

container_matches() {
  [ "$(docker inspect --format '{{ index .Config.Labels "harmotrek.benchmark" }}' "$NAME" 2>/dev/null || true)" = "assistant-harness" ]
}

case "$ACTION" in
  down)
    if container_matches; then docker rm -f "$NAME" >/dev/null; fi
    rm -rf "$RUNTIME"
    printf 'External assistant benchmark harness stopped.\n'
    exit 0
    ;;
  status)
    if container_matches; then
      docker inspect --format '{{ json .State }}' "$NAME" | jq '{running: .Running, exitCode: .ExitCode, error: .Error}'
      printf 'Configured model: %s\n' "$MODEL"
    else
      printf 'External assistant benchmark harness is not running.\n'
    fi
    exit 0
    ;;
  up) ;;
  *) printf 'usage: %s [up|down|status|--validate-only]\n' "$0" >&2; exit 2 ;;
esac

set -a
# shellcheck disable=SC1090
. "$ENV_FILE"
set +a
: "${HARNESS_SERVICE_TOKEN:?missing harness service token}"
: "${LLM_BASE_URL:?missing LLM base URL}"
LLM_API_KEY="${LLM_API_KEY:-openshell-placeholder}"
case "$API_URL" in
  http://*|https://*) ;;
  *) printf 'BENCH_API_URL must be an absolute HTTP(S) URL.\n' >&2; exit 2 ;;
esac
case "$API_URL" in
  *[[:space:]]*|*[@\#\?]*) printf 'BENCH_API_URL must not contain whitespace, credentials, query or fragment.\n' >&2; exit 2 ;;
esac

# Validate the intended resource profile before allowing an external worker to claim jobs.
[ "$(kubectl -n harmotrek-core get resourcequota core-quota -o jsonpath='{.spec.hard.limits\.cpu}')" = "$EXPECTED_QUOTA_CPU" ]
[ "$(kubectl -n harmotrek-core get resourcequota core-quota -o jsonpath='{.spec.hard.limits\.memory}')" = "$EXPECTED_QUOTA_MEMORY" ]
[ "$(kubectl -n harmotrek-core get deployment worker -o jsonpath='{.spec.replicas}')" = "$EXPECTED_WORKERS" ]
[ "$(kubectl -n harmotrek-core get deployment worker -o jsonpath='{.spec.template.spec.containers[0].resources.limits.cpu}')" = "400m" ]
[ "$(kubectl -n harmotrek-core get deployment worker -o jsonpath='{.spec.template.spec.containers[0].resources.limits.memory}')" = "768Mi" ]
kubectl -n harmotrek-core rollout status deployment/api --timeout=120s >/dev/null
kubectl -n harmotrek-core rollout status deployment/worker --timeout=120s >/dev/null
curl -fsS http://127.0.0.1:8088/healthz >/dev/null

if container_matches; then docker rm -f "$NAME" >/dev/null; fi
if docker container inspect "$NAME" >/dev/null 2>&1; then
  printf '%s already belongs to another experiment; refusing to replace it.\n' "$NAME" >&2
  exit 1
fi

umask 077
mkdir -p "$RUNTIME"
render_config "$RUNTIME/config.yaml"
printf 'HARNESS_SERVICE_TOKEN=%s\nLLM_BASE_URL=%s\nLLM_API_KEY=%s\nLLM_MODEL=%s\nHARNESS_CONFIG=%s\n' \
  "$HARNESS_SERVICE_TOKEN" "$LLM_BASE_URL" "$LLM_API_KEY" "$MODEL" /config/harness/config.yaml >"$RUNTIME/harness.env"
chmod 600 "$RUNTIME/harness.env"
RECORDED_STARTUP=0
cleanup_failed_start() {
  if [ "$RECORDED_STARTUP" -eq 0 ]; then
    docker rm -f "$NAME" >/dev/null 2>&1 || true
    rm -rf "$RUNTIME"
  fi
}
trap cleanup_failed_start EXIT
docker run --detach --restart=no \
  --name "$NAME" \
  --label harmotrek.benchmark=assistant-harness \
  --label harmotrek.profile=profile-4 \
  --label "harmotrek.model=$MODEL" \
  --network "$NETWORK" \
  --add-host host.docker.internal:host-gateway \
  --env-file "$RUNTIME/harness.env" \
  --volume "$ROOT/config/harness:/config/harness:ro" \
  --volume "$RUNTIME/config.yaml:/config/harness/config.yaml:ro" \
  "$IMAGE" >/tmp/harmotrek-assistant-harness-container-id

# Check both the configured model identity and actual API reachability from the container.
CHECK_JS='const api=process.env.HARNESS_CONFIG; const model="'"$MODEL"'"; (async()=>{try{const health=await fetch("'"$API_URL"'/healthz",{signal:AbortSignal.timeout(5000)});if(!health.ok)throw new Error("health status "+health.status);const base=process.env.LLM_BASE_URL.replace(/\/+$/,"");const r=await fetch(base+"/models",{headers:{Authorization:`Bearer ${process.env.LLM_API_KEY}`},signal:AbortSignal.timeout(5000)});const data=r.ok?await r.json():{};const found=r.ok&&Array.isArray(data.data)&&data.data.some(m=>m.id===model);if(!found)throw new Error("model unavailable");console.log(JSON.stringify({model,api_ready:true,model_available:true}));}catch(e){process.exit(1);}})();'
READY=0
for _ in $(seq 1 10); do
  if [ "$(docker inspect --format '{{.State.Running}}' "$NAME" 2>/dev/null || true)" != "true" ]; then
    printf 'External harness exited during startup.\n' >&2
    exit 1
  fi
  if docker exec "$NAME" node -e "$CHECK_JS" >/tmp/harmotrek-assistant-harness-check.json; then
    READY=1
    break
  fi
  sleep 1
done
[ "$READY" -eq 1 ] || { printf 'External harness did not become ready.\n' >&2; exit 1; }
RECORDED_STARTUP=1
jq -n --arg model "$MODEL" --arg api "$API_URL" --arg id "$(cat /tmp/harmotrek-assistant-harness-container-id)" \
  '{configured_model:$model,api_entry_point:$api,container_id:$id,external_to_namespace:true}' >"$RUNTIME/runtime.json"
jq '.configured_model as $m | {configured_model:$m}' "$RUNTIME/runtime.json"
printf 'Harness ready; runtime directory: %s\n' "$RUNTIME"
