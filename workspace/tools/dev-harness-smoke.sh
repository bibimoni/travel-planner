#!/usr/bin/env bash
# Dev-profile acceptance: the same Harness image used by OpenShell runs outbound-only against Gin.
#
#   docker compose up -d api
#   docker compose --profile dev up -d harness
#   workspace/tools/dev-harness-smoke.sh
set -uo pipefail

fail=0
command -v docker >/dev/null 2>&1 || { echo "dev harness smoke: docker not found" >&2; exit 2; }
check() {
  if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1 (expected $2, got $3)"; fail=1; fi
}
container=${HARMOTREK_DEV_HARNESS_CONTAINER:-harmotrek-harness-1}
image=${HARMOTREK_DEV_HARNESS_IMAGE:-harmotrek/harness:local}
api_host=${GIN_API_HOST:-172.28.0.20}

# The process has no HTTP listener; it stays alive claiming from Gin.
check "Harness poller is running" running "$(docker inspect "$container" --format '{{.State.Status}}')"
check "Harness uses the production image" "$image" \
  "$(docker inspect "$container" --format '{{.Config.Image}}')"
check "Harness has a service token" 0 \
  "$(docker exec "$container" sh -c 'test -n "$HARNESS_SERVICE_TOKEN"' >/dev/null 2>&1; echo $?)"
check "Harness config is readable and read-only" 0 \
  "$(docker exec "$container" sh -c 'test -r /config/harness/SYSTEM.md && ! touch /config/harness/SYSTEM.md' >/dev/null 2>&1; echo $?)"
check "Harness has no published host port" "" "$(docker port "$container" 2>/dev/null)"

# A claim through the actual transport proves outbound API reachability and token wiring.
check "Harness can make an outbound authenticated claim" 0 \
  "$(docker exec -e GIN_API_HOST="$api_host" "$container" node --input-type=module -e 'const r=await fetch(`http://${process.env.GIN_API_HOST}:8080/internal/harness/runs/claim`,{method:"POST",headers:{authorization:`Bearer ${process.env.HARNESS_SERVICE_TOKEN}`}});process.exit(r.status===204?0:1)' >/dev/null 2>&1; echo $?)"

if [ "$fail" -eq 0 ]; then echo "dev harness smoke: all checks passed"; else echo "dev harness smoke: FAILED"; fi
exit "$fail"
