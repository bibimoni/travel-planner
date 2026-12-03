#!/usr/bin/env bash
# Ticket 01 fallback acceptance: Gin (the API container in Compose) reaches the plain `harness`
# service over HTTP when the stack runs with the `dev` profile.
#
#   docker compose up -d api
#   docker compose --profile dev up -d harness
#   workspace/tools/dev-harness-smoke.sh
#
# The fallback exists because an OpenShell sandbox does not listen on ports a container can
# reach (config/openshell/README.md): this is the local HTTP/SSE path for development.
set -uo pipefail

fail=0

command -v docker >/dev/null 2>&1 || { echo "dev harness smoke: docker not found" >&2; exit 2; }
check() { # name expected actual
  if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1 (expected $2, got $3)"; fail=1; fi
}

# The API image is `scratch` (no shell, no curl), so requests are made from a throwaway
# container that joins the API's network namespace: same DNS, same routes.
api_netns=$(docker inspect harmotrek-api-1 --format 'container:{{.Id}}')
ask() { docker run --rm --network "$api_netns" curlimages/curl:8.11.1 "$@" 2>/dev/null; }
status() { ask -s -m "${2:-5}" -o /dev/null -w '%{http_code}' "$1"; }

# 1. Compose resolves the service name from the API's network namespace.
check "harness resolvable from api" 200 "$(status http://harness:8080/health)"

# 2. The API reaches the fallback Harness. Its /probe is 502 on purpose: the fallback holds
#    no LLM key, so the probe reports the LLM as failed rather than pretending it is healthy.
check "api -> harness /health" 200 "$(status http://harness:8080/health)"
check "api -> harness /probe (no key: 502)" 502 "$(status http://harness:8080/probe 30)"

# 3. The probe's body must report each destination's real answer, not one wrapper status.
#    Gin must be 2xx. The LLM cannot be: the fallback holds no key on purpose (401), which is
#    exactly the trade-off that makes it a local-only fallback.
probe=$(ask -s -m 30 http://harness:8080/probe)
echo "     probe body: $probe"
check "probe reports api 2xx" 1 \
  "$(printf '%s' "$probe" | grep -qE '"api":\{"url":"[^"]+","status":2[0-9][0-9]\}' && echo 1 || echo 0)"
# 4xx or a failure, never 2xx: the gateway answers 401 without a key and 429 when it throttles.
check "probe reports llm not 2xx without a key" 1 \
  "$(printf '%s' "$probe" | grep -qE '"llm":\{"url":"[^"]+","(status":[^2]|[^"]*error)' && echo 1 || echo 0)"

# 4. The fallback is the un-sandboxed path, so it must not hold the LLM key either.
check "fallback harness has no LLM_API_KEY" "" \
  "$(docker exec harmotrek-harness-1 printenv LLM_API_KEY 2>/dev/null)"

# 5. And it must not be published outside the stack.
check "fallback harness has no host port" "" "$(docker port harmotrek-harness-1 2>/dev/null)"

if [ "$fail" -eq 0 ]; then echo "dev harness smoke: all checks passed"; else echo "dev harness smoke: FAILED"; fi
exit "$fail"
