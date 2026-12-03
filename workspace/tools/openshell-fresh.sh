#!/usr/bin/env bash
# Ticket 01 guard: provisioning must work on a machine that has never seen HarmoTrek, not one
# that happens to hold a leftover OpenShell provider. It wipes the gateway's own state (its
# sqlite volume and the sandbox volume) and the CLI's local state, then proves that a plain
# `docker compose up -d` creates the provider, the profile and a Ready sandbox by itself.
#
#   workspace/tools/openshell-fresh.sh
#
# Destructive for this project only: it removes harmotrek's openshell volumes and the sandboxes
# this project created. It never touches other Compose projects or other worktrees.
set -uo pipefail

workspace=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cli=${OPENSHELL_CLI:-openshell}
fail=0

command -v docker >/dev/null 2>&1 || { echo "fresh: docker not found" >&2; exit 2; }
# `docker compose` is a CLI plugin, so it needs the invoking HOME; the CLI state isolation
# below must not be applied to docker itself.
# `docker compose` is a CLI plugin resolved through HOME, so it needs the invoking HOME: the
# CLI-state isolation below must never be applied to docker itself.
docker compose version >/dev/null 2>&1 || { echo "fresh: the docker compose plugin is not reachable" >&2; exit 2; }
command -v "$cli" >/dev/null 2>&1 || { echo "fresh: OpenShell CLI not found: $cli (set OPENSHELL_CLI)" >&2; exit 2; }

check() { # name expected actual
  if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1 (expected $2, got $3)"; fail=1; fi
}

compose() { (cd "$workspace" && docker compose "$@"); }

# Everything this project started, so `down` can release its network and volumes.
remove_containers() { docker ps -aq --filter "name=harmotrek" | xargs -r docker rm -f >/dev/null 2>&1; }

# A throwaway home for the CLI, so nothing from the developer's own `openshell` state leaks in.
home=$(mktemp -d)
trap 'rm -rf "$home"' EXIT
os() { HOME=$home "$cli" --gateway-endpoint http://127.0.0.1:8080 "$@"; }

echo "--- resetting OpenShell state for this project"
compose rm -sf openshell-provision openshell-gateway openshell-init >/dev/null 2>&1
docker ps -aq --filter 'name=openshell-default--harmotrek' | xargs -r docker rm -f >/dev/null 2>&1
remove_containers
compose down --remove-orphans >/dev/null 2>&1
docker volume rm harmotrek_openshell-data harmotrek_openshell-provision-out >/dev/null 2>&1
docker volume prune -f --filter label=com.docker.compose.project=harmotrek >/dev/null 2>&1

# Compose releases the project network asynchronously, and a fresh `up` that races the
# teardown fails to start. Wait until the network is gone before starting anything.
for _ in $(seq 1 30); do
  docker network ls --format '{{.Name}}' | grep -qx harmotrek_default || break
  sleep 1
done

check "provider store is empty before up" 0 \
  "$(docker volume ls --format '{{.Name}}' | grep -cx harmotrek_openshell-data)"
check "no sandbox before up" 0 \
  "$(docker ps -aq --filter 'name=openshell-default--harmotrek' | wc -l | tr -d ' ')"

echo "--- docker compose up -d --build (nothing pre-made: no volume, no provider, no sandbox)"
up_log=$(compose up -d --build 2>&1)
up_rc=$?
check "compose up -d succeeded" 0 "$up_rc"
[ "$up_rc" -eq 0 ] || printf '%s\n' "$up_log" | tail -5

# The provisioner must have done the provider work itself, not inherited it.
check "provisioner exited 0" 0 \
  "$(docker inspect harmotrek-openshell-provision-1 --format '{{.State.ExitCode}}' 2>/dev/null || echo missing)"

echo "--- gateway state after up"
check "profile harmotrek-llm imported" 1 \
  "$(os profile describe harmotrek-llm >/dev/null 2>&1 && echo 1 || echo 0)"
check "provider llm created" 1 "$(os provider list 2>/dev/null | awk '{print $1}' | grep -qx llm && echo 1 || echo 0)"
check "profile endpoint is the real LLM host" 1 \
  "$(os profile describe harmotrek-llm -o yaml 2>/dev/null | grep -qE '^  - host: [a-z0-9.-]+$' && echo 1 || echo 0)"
check "profile holds no placeholder" 0 \
  "$(os profile describe harmotrek-llm -o yaml 2>/dev/null | grep -c '[$]{')"

# And the sandbox that depends on that provider is actually Ready.
phase=$("$cli" --gateway-endpoint http://127.0.0.1:8080 sandbox get harmotrek-harness -o json 2>/dev/null \
  | sed -n 's/.*"phase": "\([A-Za-z]*\)".*/\1/p' | head -1)
check "sandbox phase" Ready "$phase"

# The provisioner log must never print the key it used.
check "provisioner log holds no key" 0 \
  "$(docker logs harmotrek-openshell-provision-1 2>&1 | grep -cE 'sk-[A-Za-z0-9]{8,}')"

if [ "$fail" -eq 0 ]; then echo "openshell fresh: all checks passed"; else echo "openshell fresh: FAILED"; fi
exit "$fail"
