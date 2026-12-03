#!/bin/sh
# Creates the Harness sandbox once, then exits 0. Idempotent: an existing sandbox is left alone,
# so re-running `docker compose up` does not recreate it.
#
# Everything it needs comes from the Compose service environment: the gateway endpoint, the
# policy directory (rendered by tools/render-openshell.sh in the entrypoint), and the image that
# the `harness-image` service already built.
set -eu

sandbox=${OPENSHELL_SANDBOX:-harmotrek-harness}
endpoint=${OPENSHELL_GATEWAY_ENDPOINT:-http://127.0.0.1:8080}
out=${OPENSHELL_POLICY_DIR:-/out}

# Render first: OpenShell rejects a policy holding ${PLACEHOLDER} fields.
/tools/render-openshell.sh "$out"

openshell="openshell --gateway-endpoint $endpoint"

n=0
until $openshell status >/dev/null 2>&1; do
  n=$((n + 1))
  [ "$n" -lt 30 ] || { echo "provision: gateway unreachable at $endpoint" >&2; exit 1; }
  sleep 1
done

if $openshell sandbox get "$sandbox" >/dev/null 2>&1; then
  echo "provision: sandbox $sandbox already exists"
  exit 0
fi

# The gateway pulls by reference and this container has no Docker socket, so the image has to
# exist already: the `harness-image` service builds it and this service waits for that.
$openshell sandbox create --name "$sandbox" \
  --from "${HARNESS_IMAGE:-harmotrek/harness-stub:local}" \
  --policy "$out/policy.yaml" \
  ${OPENSHELL_PROVIDER:+--provider "$OPENSHELL_PROVIDER"} \
  --detach --no-tty \
  --env PORT=8080 \
  --env HARNESS_LLM_URL="$HARNESS_LLM_URL" \
  --env HARNESS_API_URL="$HARNESS_API_URL" \
  -- /usr/local/bin/node /sandbox/stub.mjs

echo "provision: sandbox $sandbox created"
