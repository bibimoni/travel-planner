#!/bin/sh
# Creates everything the Harness sandbox needs, then exits 0. Idempotent: an existing profile,
# provider or sandbox is left alone, so re-running `docker compose up` changes nothing.
#
# On a fresh machine there is no provider profile and no provider: both are created here from
# the rendered llm-profile.yaml and LLM_API_KEY. The key is used only for `provider create`,
# which stores it in the gateway; it is never written to a file and never reaches the sandbox.
set -eu

sandbox=${OPENSHELL_SANDBOX:-harmotrek-harness}
endpoint=${OPENSHELL_GATEWAY_ENDPOINT:-http://127.0.0.1:8080}
out=${OPENSHELL_POLICY_DIR:-/out}
profile=${OPENSHELL_PROFILE:-harmotrek-llm}
provider=${OPENSHELL_PROVIDER:-llm}

# Both are required arguments to the commands below, so fail on an empty value rather than on
# a confusing "missing argument" from the CLI.
[ -n "$profile" ] || { echo "provision: OPENSHELL_PROFILE is empty" >&2; exit 1; }
[ -n "$provider" ] || { echo "provision: OPENSHELL_PROVIDER is empty" >&2; exit 1; }
[ -n "${HARNESS_SERVICE_TOKEN:-}" ] || { echo "provision: HARNESS_SERVICE_TOKEN is empty" >&2; exit 1; }

# Render first: OpenShell rejects a policy holding ${PLACEHOLDER} fields.
/tools/render-openshell.sh "$out"

openshell="openshell --gateway-endpoint $endpoint"

n=0
until $openshell status >/dev/null 2>&1; do
  n=$((n + 1))
  [ "$n" -lt 30 ] || { echo "provision: gateway unreachable at $endpoint" >&2; exit 1; }
  sleep 1
done

# The profile is the provider's type; without it `provider create` cannot resolve --type.
if ! $openshell profile describe "$profile" >/dev/null 2>&1; then
  $openshell profile import --file "$out/llm-profile.yaml"
  echo "provision: profile $profile imported"
fi

# The key arrives in the environment only; OpenShell stores it, the sandbox gets a placeholder.
if ! $openshell provider list 2>/dev/null | awk '{print $1}' | grep -qx "$provider"; then
  [ -n "${LLM_API_KEY:-}" ] || {
    echo "provision: LLM_API_KEY is empty; set it in workspace/.env to create provider $provider" >&2
    exit 1
  }
  # `--credential KEY` reads the value from the environment, so it stays out of argv and logs.
  $openshell provider create --name "$provider" --type "$profile" --credential LLM_API_KEY
  echo "provision: provider $provider created"
fi

if $openshell sandbox get "$sandbox" >/dev/null 2>&1; then
  echo "provision: sandbox $sandbox already exists"
  exit 0
fi

# The gateway pulls by reference and this container has no Docker socket, so the image has to
# exist already: the `harness-image` service builds it and this service waits for that.
config_volume=${HARNESS_CONFIG_VOLUME:-harmotrek_harness-config}
case $config_volume in
  *[!A-Za-z0-9_.-]*) echo "provision: invalid HARNESS_CONFIG_VOLUME" >&2; exit 1 ;;
esac
driver_config="{\"docker\":{\"mounts\":[{\"type\":\"volume\",\"source\":\"$config_volume\",\"target\":\"/config/harness\",\"read_only\":true}]}}"
$openshell sandbox create --name "$sandbox" \
  --from "${HARNESS_IMAGE:-harmotrek/harness:local}" \
  --policy "$out/policy.yaml" \
  --provider "$provider" \
  --detach --no-tty --restart-policy always \
  --driver-config-json "$driver_config" \
  --env-from HARNESS_SERVICE_TOKEN \
  --env HARNESS_CONFIG=/config/harness/config.yaml \
  --env LLM_BASE_URL="$LLM_BASE_URL" \
  --env LLM_MODEL="${LLM_MODEL:-}" \
  -- /usr/local/bin/node /sandbox/dist/src/index.js

echo "provision: sandbox $sandbox created"
