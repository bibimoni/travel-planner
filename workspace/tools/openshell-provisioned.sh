#!/usr/bin/env bash
# Ticket 01 guard: `docker compose up -d` alone must leave a Ready Harness sandbox, without the
# operator running tools/harness.sh up. The one-shot `openshell-provision` service does that.
#
#   docker compose up -d && workspace/tools/openshell-provisioned.sh
set -uo pipefail

workspace=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
fail=0

command -v docker >/dev/null 2>&1 || { echo "provisioned: docker not found" >&2; exit 2; }

check() { # name expected actual
  if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1 (expected $2, got $3)"; fail=1; fi
}

# 1. Compose declares the provisioner, and it waits for the gateway, so a plain `up` runs it.
check "openshell-provision service exists" 1 \
  "$(grep -cx '  openshell-provision:' "$workspace/compose.yaml")"
check "waits for the gateway and the image" 1 \
  "$(sed -n '/^  openshell-provision:/,/^  [a-z]/p' "$workspace/compose.yaml" \
     | grep -c 'openshell-gateway: { condition: service_healthy }')"

# 2. It finished successfully on the last `up` (a one-shot, not a daemon).
check "openshell-provision exited 0" 0 \
  "$(docker inspect harmotrek-openshell-provision-1 --format '{{.State.ExitCode}}' 2>/dev/null || echo missing)"

# 3. It left a Running workload container behind (the supervisor is the other one).
check "sandbox workload running" 1 \
  "$(docker ps --filter 'name=openshell-default--harmotrek-harness-' --format '{{.Names}} {{.Status}}' \
     | grep -v supervisor | grep -c ' Up ')"

# 4. Re-running provisioning is a no-op, not a second sandbox.
again=$(docker start -a harmotrek-openshell-provision-1 2>&1)
check "provisioning is idempotent" 1 "$(printf '%s' "$again" | grep -q 'already exists' && echo 1 || echo 0)"

if [ "$fail" -eq 0 ]; then echo "openshell provisioned: all checks passed"; else echo "openshell provisioned: FAILED"; fi
exit "$fail"
