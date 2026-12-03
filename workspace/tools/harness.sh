#!/usr/bin/env bash
# The OpenShell sandbox that hosts the Harness. OpenShell is how the Harness gets its network
# policy, so this script is the only way to start it: `docker compose` starts the gateway,
# this file creates the sandbox.
#
#   tools/harness.sh up      create the sandbox (idempotent)
#   tools/harness.sh down    delete it
#   tools/harness.sh status  phase of the sandbox
#   tools/harness.sh policy  write the rendered policy and print its path
#
# `openshell` (0.1.11) must be on PATH or named by OPENSHELL_CLI.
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

# OpenShell rejects an unknown field, so the file must hold real values: fill ${LLM_HOST} and
# ${API_HOST} here, not in the sandbox (which has no DNS for the Compose service name).
render_policy() {
  local out=$1
  LLM_HOST=$(llm_host) API_HOST=$api_host perl -pe 's/\$\{(\w+)\}/$ENV{$1}/g' \
    "$workspace/config/openshell/policy.yaml" >"$out"
}

# The Gin API's fixed address on the Compose network (compose.yaml).
api_host() {
  docker inspect harmotrek-api-1 --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' 2>/dev/null \
    | grep . || echo 172.28.0.20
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
  LE_LLM_HOST=$(llm_host) "$cli" profile import --file "$workspace/config/openshell/llm-profile.yaml" >/dev/null
  LLM_API_KEY=$key "$cli" provider create --name llm --type harmotrek-llm --credential LLM_API_KEY >/dev/null
}

case ${1:-} in
policy)
  api_host=$(api_host)
  mkdir -p "$workspace/.openshell"
  render_policy "$workspace/.openshell/policy.yaml"
  echo "$workspace/.openshell/policy.yaml"
  ;;
up)
  require_gateway
  ensure_provider
  if "$cli" sandbox get "$sandbox" >/dev/null 2>&1; then
    echo "sandbox $sandbox already exists"
    exit 0
  fi
  api_host=$(api_host)
  mkdir -p "$workspace/.openshell"
  policy=$workspace/.openshell/policy.yaml
  render_policy "$policy"
  # Docker builds the stub image under the name the sandbox asks for; build it first so the
  # gateway never has to pull it.
  docker build -q -t harmotrek/harness-stub:local "$workspace/harness" >/dev/null
  "$cli" sandbox create --name "$sandbox" \
    --from harmotrek/harness-stub:local \
    --policy "$policy" \
    --provider llm \
    --detach --no-tty \
    --env HARNESS_HOST=0.0.0.0 \
    --env PORT=8080 \
    --env HARNESS_LLM_URL="$(env_value LLM_BASE_URL)/models" \
    --env HARNESS_API_URL="http://$api_host:8080/health" >/dev/null
  echo "sandbox $sandbox created (Gin at $api_host:8080)"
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
