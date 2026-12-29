#!/usr/bin/env bash
# Manual control of the OpenShell sandbox that hosts the Harness. `docker compose up -d` already
# provisions it (the one-shot `openshell-provision` service creates the profile, the provider and
# the sandbox); use this script to inspect, delete or recreate the sandbox by hand.
#
#   tools/harness.sh up      create the sandbox (idempotent)
#   tools/harness.sh down    delete it (the next `docker compose up -d` recreates it)
#   tools/harness.sh status  phase of the sandbox
#   tools/harness.sh policy  write the rendered policy to .openshell/policy.yaml
#
# `openshell` (0.1.12) must be on PATH or named by OPENSHELL_CLI. The Compose provisioner bundles
# its own copy, so this CLI is only needed for the manual commands above.
set -euo pipefail

workspace=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
sandbox=harmotrek-harness
gateway=${OPENSHELL_GATEWAY:-http://127.0.0.1:8080}
gateway_name=harmotrek
cli=${OPENSHELL_CLI:-openshell}

die() { echo "harness: $*" >&2; exit 1; }

# .env is the only source of the LLM settings; Compose reads it and so does this script.
env_value() { sed -n "s/^$1=//p" "$workspace/.env" 2>/dev/null | tail -1; }

llm_host() {
  local base=${LLM_BASE_URL:-$(env_value LLM_BASE_URL)}
  [ -n "$base" ] || die "LLM_BASE_URL is missing from workspace/.env"
  printf '%s' "$base" | sed -E 's#^[a-z]+://##; s#[:/].*$##'
}

# The Gin API's fixed address on the Compose network (compose.yaml). The policy names it
# because a sandbox is a plain container with host networking and no Docker DNS.
api_host() {
  docker inspect harmotrek-api-1 --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' 2>/dev/null \
    | grep . || echo 172.28.0.20
}

# OpenShell rejects unknown fields, so templates are rendered to real values before use.
render() { # out-dir
  LLM_BASE_URL=${LLM_BASE_URL:-$(env_value LLM_BASE_URL)} GIN_API_HOST=$(api_host) \
    "$workspace/tools/render-openshell.sh" "$1"
}

require_gateway() {
  "$cli" gateway add "$gateway" --local --name "$gateway_name" >/dev/null 2>&1 || true
  "$cli" gateway select "$gateway_name" >/dev/null 2>&1 || true
  "$cli" status >/dev/null 2>&1 ||
    die "OpenShell gateway unreachable at $gateway (docker compose up -d openshell-gateway)"
}

# The key stays in OpenShell's provider store; the sandbox only ever sees a placeholder.
ensure_provider() {
  if "$cli" provider list 2>/dev/null | awk '{print $1}' | grep -qx llm; then return; fi
  local key=${LLM_API_KEY:-$(env_value LLM_API_KEY)}
  [ -n "$key" ] || die "LLM_API_KEY is missing from workspace/.env"
  mkdir -p "$workspace/.openshell"
  # A profile is per machine and outlives the provider, so import it only when it is missing.
  render "$workspace/.openshell"
  if ! "$cli" profile describe harmotrek-llm >/dev/null 2>&1; then
    "$cli" profile import --file "$workspace/.openshell/llm-profile.yaml" >/dev/null
  fi
  LLM_API_KEY=$key "$cli" provider create --name llm --type harmotrek-llm --credential LLM_API_KEY >/dev/null
}

case ${1:-} in
policy)
  render "$workspace/.openshell"
  echo "$workspace/.openshell/policy.yaml"
  ;;
up)
  require_gateway
  ensure_provider
  if "$cli" sandbox get "$sandbox" >/dev/null 2>&1; then
    echo "sandbox $sandbox already exists"
    exit 0
  fi
  policy=$workspace/.openshell/policy.yaml
  render "$workspace/.openshell"
  # Build one image for both sandbox and dev; config is refreshed without rebuilding it for prompts.
  docker build -q -t harmotrek/harness:local "$workspace/harness" >/dev/null
  docker volume inspect harmotrek_harness-config >/dev/null 2>&1 || \
    docker volume create --label openshell.ai/sandbox-attachable=true \
      --label openshell.ai/sandbox-attachable-workspace=default harmotrek_harness-config >/dev/null
  docker run --rm -v "$workspace/config/harness:/config/harness:ro" \
    -v harmotrek_harness-config:/out alpine:3.25 sh -c 'cp -a /config/harness/. /out/' >/dev/null
  export HARNESS_SERVICE_TOKEN=${HARNESS_SERVICE_TOKEN:-$(env_value HARNESS_SERVICE_TOKEN)}
  [ -n "$HARNESS_SERVICE_TOKEN" ] || die "HARNESS_SERVICE_TOKEN is missing from workspace/.env"
  "$cli" sandbox create --name "$sandbox" \
    --from harmotrek/harness:local \
    --policy "$policy" \
    --provider llm \
    --detach --no-tty --restart-policy always \
    --driver-config-json '{"docker":{"mounts":[{"type":"volume","source":"harmotrek_harness-config","target":"/config/harness","read_only":true}]}}' \
    --env-from HARNESS_SERVICE_TOKEN \
    --env HARNESS_CONFIG=/config/harness/config.yaml \
    --env LLM_BASE_URL="$(env_value LLM_BASE_URL)" \
    --env LLM_MODEL="$(env_value LLM_MODEL)" \
    -- /usr/local/bin/node /sandbox/dist/src/index.js >/dev/null
  echo "sandbox $sandbox created (it reaches Gin at $(api_host):8080)"
  ;;
down)
  require_gateway
  "$cli" sandbox delete "$sandbox" >/dev/null 2>&1 || true
  echo "sandbox $sandbox deleted"
  ;;
status)
  require_gateway
  "$cli" sandbox get "$sandbox" -o json | grep -m1 -E '"phase"'
  ;;
*)
  die "usage: $0 up|down|status|policy"
  ;;
esac
