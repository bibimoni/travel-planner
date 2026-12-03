#!/usr/bin/env bash
# Smoke test for the OpenShell deployment shape (ticket 01). Checks the sandbox's network
# policy from inside the sandbox, and that the sandboxed Harness answers on the host.
#
#   source ~/.zshrc && cp .env.example .env   # or fill workspace/.env
#   docker compose up -d openshell-gateway
#   tools/harness.sh up
#   tools/openshell-smoke.sh
#
# Needs `openshell` 0.1.11 on PATH or named by OPENSHELL_CLI.
set -uo pipefail

workspace=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
sandbox=${OPENSHELL_SANDBOX:-harmotrek-harness}
cli=${OPENSHELL_CLI:-openshell}
harness_url=${HARNESS_URL:-http://127.0.0.1:17671}
fail=0

check() { # name expected actual
  if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1 (expected $2, got $3)"; fail=1; fi
}

run() { "$cli" sandbox exec --name "$sandbox" -- sh -c "$1"; }

# Any HTTP status means the request left the sandbox; 000 means the policy blocked it.
status_of() { run "curl -sS -m 20 -o /dev/null -w '%{http_code}' '$1' 2>/dev/null || true" | tail -1; }

llm_url=$(sed -n 's/^LLM_BASE_URL=//p' "$workspace/.env" | tail -1)
api_url=${GIN_API_URL:-http://172.28.0.20:8080}

# 1. Allowed destinations.
check "LLM host reachable" 200 \
  "$(run "curl -sS -m 20 -o /dev/null -H \"authorization: Bearer \$LLM_API_KEY\" -w '%{http_code}' '$llm_url/models' 2>/dev/null || true" | tail -1)"
check "Gin API reachable" 200 "$(status_of "$api_url/health")"

# 2. The key is a placeholder: the proxy, not the sandbox, knows the value.
check "LLM key is a placeholder" 1 \
  "$(run 'case "$LLM_API_KEY" in openshell:resolve:*) echo 1;; *) echo 0;; esac' | tail -1)"

# 3. Everything else is denied (000 = connection refused, never an HTTP status).
check "example.com denied" 000 "$(status_of https://example.com/)"
check "postgres denied" 000 "$(status_of http://postgres:5432/)"

# 4. The sandboxed Harness is reachable from the host, i.e. from anything on the stack.
check "sandboxed Harness health" 200 \
  "$(curl -sS -m 10 -o /dev/null -w '%{http_code}' "$harness_url/health" 2>/dev/null || true)"

[ "$fail" -eq 0 ] && echo "openshell smoke: all checks passed" || echo "openshell smoke: FAILED"
exit "$fail"
