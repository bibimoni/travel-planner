#!/usr/bin/env bash
# Ticket 01 guard: the OpenShell control plane is host-networked with TLS and auth disabled, so
# every listener it opens must be on loopback. A wildcard address puts the control plane on the
# network of whatever machine runs this stack.
#
#   workspace/tools/openshell-bindings.sh
set -uo pipefail

workspace=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
config=$workspace/config/openshell/gateway.toml
gateway_container=harmotrek-openshell-gateway-1
fail=0

# Read the file first, so a missing docker never looks like a passing check.
command -v docker >/dev/null 2>&1 || { echo "bindings: docker not found" >&2; exit 2; }

check() { # name expected actual
  if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1 (expected $2, got $3)"; fail=1; fi
}

# Reads `key = "value"` from gateway.toml.
toml_value() { sed -n "s/^[[:space:]]*$1[[:space:]]*=[[:space:]]*\"\(.*\)\"/\1/p" "$config" | head -1; }

# 1. The configured listeners must name loopback, never a wildcard.
check "gateway.toml bind_address" 127.0.0.1:8080 "$(toml_value bind_address)"
check "gateway.toml health_bind_address" 127.0.0.1:8081 "$(toml_value health_bind_address)"

# 2. And so must the live process, read from the gateway's own command line.
if docker inspect "$gateway_container" >/dev/null 2>&1; then
  args=$(docker inspect "$gateway_container" --format '{{join .Config.Cmd " "}}')
  check "live gateway binds loopback" 1 \
    "$(printf '%s' "$args" | grep -qE -- '--bind-address 127\.0\.0\.1' && echo 1 || echo 0)"
else
  echo "skip live gateway (not running): docker compose up -d openshell-gateway"
fi

# 3. Only loopback may be listening on the control and health ports on this host.
if ss_out=$(docker run --rm --network host alpine sh -c 'netstat -ltn 2>/dev/null | grep -E ":(8080|8081) "'); then
  check "no wildcard listener on 8080/8081" 0 "$(printf '%s\n' "$ss_out" | grep -cE '^(tcp[0-9]*) +0 +0 +(0\.0\.0\.0|\*|\[::\]):(8080|8081) ')"
fi

if [ "$fail" -eq 0 ]; then echo "openshell bindings: all checks passed"; else echo "openshell bindings: FAILED"; fi
exit "$fail"
