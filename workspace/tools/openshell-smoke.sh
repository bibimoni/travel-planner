#!/usr/bin/env bash
# Ticket 01 acceptance, run against the real stack. Proves from inside the sandbox that the
# OpenShell policy allows only the LLM host and the Gin API, that the LLM key never enters the
# sandbox, and that the sandboxed Harness talks to Gin.
#
#   workspace/tools/harness.sh up
#   workspace/tools/openshell-smoke.sh
#   OPENSHELL_SMOKE_SECONDS=45 workspace/tools/openshell-smoke.sh  # sustained no-restart check
#
# Needs `openshell` 0.1.11 on PATH or named by OPENSHELL_CLI.
set -uo pipefail

workspace=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
sandbox=${OPENSHELL_SANDBOX:-harmotrek-harness}
cli=${OPENSHELL_CLI:-openshell}
# Fail loudly instead of reporting blank checks when the CLI is not where we look.
command -v "$cli" >/dev/null 2>&1 || { echo "smoke: OpenShell CLI not found: $cli (set OPENSHELL_CLI)" >&2; exit 2; }
api_host=${GIN_API_HOST:-172.28.0.20}
sustain_seconds=${OPENSHELL_SMOKE_SECONDS:-0}
fail=0

check() { # name expected actual
  if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1 (expected $2, got $3)"; fail=1; fi
}

run() { "$cli" sandbox exec --name "$sandbox" -- sh -c "$1" 2>/dev/null | tail -1; }
sandbox_field() { "$cli" sandbox get "$sandbox" -o json 2>/dev/null | sed -n "s/.*\"$1\": *\"\{0,1\}\([^\" ,}]*\).*/\1/p" | head -1; }

# An HTTP status means the request left the sandbox; 000 means the policy refused it.
status_of() { run "curl -sS -m 20 -o /dev/null -w '%{http_code}' '$1' || true"; }

# A freshly created sandbox can refuse the first exec while its relay opens. Wait once for
# a working exec loop, so a cold start does not look like a policy denial (000 is a real
# verdict once the sandbox answers at all).
for _ in $(seq 1 20); do
  [ "$(run 'echo ready')" = ready ] && break
  sleep 1
done

llm_url=$(sed -n 's/^LLM_BASE_URL=//p' "$workspace/.env" | tail -1)
# A prefix is enough to find the secret on disk, and short enough not to leak it.
key_prefix=$(sed -n 's/^LLM_API_KEY=//p' "$workspace/.env" | tail -1 | cut -c1-12)

# Two 0.1.11 gateways on one Docker socket stop each other's sandboxes after supervisor timeouts.
gateway_count=$(docker ps --filter ancestor=quay.io/ai-openshell/gateway:0.1.11 --format '{{.Names}}' 2>/dev/null | wc -l | tr -d ' ')
check "one gateway owns this Docker replica" 1 "$gateway_count"

# 1. Allowed destinations, through the OpenShell proxy.
check "LLM host reachable" 200 \
  "$(run "curl -sS -m 20 -o /dev/null -H \"authorization: Bearer \$LLM_API_KEY\" -w '%{http_code}' '$llm_url/models' || true")"
check "Gin API reachable" 200 "$(status_of "http://$api_host:8080/healthz")"

# 2. The key is a placeholder: the proxy resolves it, the sandbox never holds the value.
# The snippet below runs inside the sandbox, where $LLM_API_KEY must stay unexpanded here.
# shellcheck disable=SC2016
check "LLM key is a placeholder" 1 \
  "$(run 'case "$LLM_API_KEY" in openshell:resolve:*) echo 1;; *) echo 0;; esac')"
check "LLM key not on the sandbox filesystem" 0 \
  "$(run "grep -rlF '${key_prefix}' /sandbox /tmp /home 2>/dev/null | wc -l | tr -d ' '")"

# 3. Everything else is denied.
check "example.com denied" 000 "$(status_of https://example.com/)"
check "postgres denied" 000 "$(status_of http://postgres:5432/)"

# 4. The real Harness is an outbound poller, with read-only prompts and a service token.
check "Harness poller process is running" 1 "$(run "ps -o args= | grep -cx '/usr/local/bin/node /sandbox/dist/src/index.js'")"
check "Harness config is readable and not writable" 0 "$(run 'test -r /config/harness/SYSTEM.md && ! touch /config/harness/SYSTEM.md 2>/dev/null; echo $?')"
check "Harness service token is present" 1 "$(run 'test -n "$HARNESS_SERVICE_TOKEN" && echo 1 || echo 0')"
check "Harness can claim outbound from Gin" 204 \
  "$(run "curl -sS -m 30 -o /dev/null -X POST -H \"authorization: Bearer \$HARNESS_SERVICE_TOKEN\" -w '%{http_code}' 'http://$api_host:8080/internal/harness/runs/claim' || true")"

if [ "$sustain_seconds" -gt 0 ]; then
  sleep "$sustain_seconds"
  check "sandbox stays Ready after ${sustain_seconds}s" Ready "$(sandbox_field phase)"
  check "Harness stays running after ${sustain_seconds}s" 1 "$(run "ps -o args= | grep -cx '/usr/local/bin/node /sandbox/dist/src/index.js'")"
  check "Harness never restarted during ${sustain_seconds}s" 0 "$(sandbox_field restart_count)"
fi

if [ "$fail" -eq 0 ]; then echo "openshell smoke: all checks passed"; else echo "openshell smoke: FAILED"; fi
exit "$fail"
