#!/usr/bin/env bash
# An isolated copy of the Compose stack for frontend/e2e: own project, images, subnet, loopback
# ports, volumes and generated secrets. It never touches the `harmotrek` project.
#
#   tools/e2e-stack.sh up      build and start it, then wait until it answers
#   tools/e2e-stack.sh down    remove its containers, network, volumes and secrets; images stay
#   tools/e2e-stack.sh ps | logs | start | stop | restart | exec [arguments]   as in docker compose
#
#   tools/e2e-stack.sh up harness   build and start optional services as well
#
# E2E_HTTP_PORT and E2E_MAIL_PORT, set before the first `up`, change ports 18080 and 18025.
# For a second copy beside another, set on every call: E2E_PROJECT (name of the project and of its images) and
# E2E_SUBNET (first two bytes of its /16). E2E_OVERRIDE names one more compose file.
set -euo pipefail

workspace=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
export E2E_PROJECT=${E2E_PROJECT:-harmotrek-e2e}
project=$E2E_PROJECT
state=$workspace/.e2e
env_file=$state/env

usage="usage: tools/e2e-stack.sh up | down | ps | logs | start | stop | restart | exec [arguments]"

die() { echo "e2e-stack: $*" >&2; exit 1; }

# Every `change-me` of .env.example gets its own random value, so a new secret needs no edit here.
make_env() {
  mkdir -p "$state"
  umask 077
  {
    while IFS= read -r line; do
      case $line in
        '#'* | '') ;;
        *=change-me) echo "${line%change-me}$(openssl rand -hex 32)" ;;
        *) echo "$line" ;;
      esac
    done <"$workspace/.env.example"
    # A closed port: nothing here may call a real model.
    echo "LLM_BASE_URL=http://127.0.0.1:9"
    echo "OTEL_ENABLED=false"
    echo "E2E_HTTP_PORT=${E2E_HTTP_PORT:-18080}"
    echo "E2E_MAIL_PORT=${E2E_MAIL_PORT:-18025}"
  } >"$env_file.new"
  mv "$env_file.new" "$env_file"
}

compose() {
  docker compose --project-name "$project" --env-file "$env_file" --profile dev \
    -f "$workspace/compose.yaml" -f "$workspace/compose.e2e.yaml" ${E2E_OVERRIDE:+-f "$E2E_OVERRIDE"} "$@"
}

wait_for() {
  local tries=90
  until curl -fsS -o /dev/null --max-time 3 "$1" 2>/dev/null; do
    tries=$((tries - 1))
    [ "$tries" -gt 0 ] || die "$1 did not answer; see: tools/e2e-stack.sh logs"
    sleep 2
  done
}

command=${1:-}
[ -n "$command" ] || die "$usage"
shift

if [ "$command" = up ] && [ ! -f "$env_file" ]; then
  # New secrets cannot open the database an older stack left behind.
  [ -z "$(docker volume ls -q --filter "label=com.docker.compose.project=$project")" ] ||
    die "$env_file is gone but its volumes are not; run: tools/e2e-stack.sh down"
  make_env
fi
[ -f "$env_file" ] || { [ "$command" = down ] && make_env; } || die "not set up yet; run: tools/e2e-stack.sh up"

# Exported so that the caller's own variables, such as SMTP_HOST, cannot win over the file.
set -a
# shellcheck disable=SC1090
. "$env_file"
set +a

case $command in
  up)
    # One image at a time keeps a laptop usable.
    for image in postgres worker api web "$@"; do compose build "$image"; done
    compose up -d nginx mailpit worker "$@"
    wait_for "http://localhost:$E2E_HTTP_PORT/healthz"
    wait_for "http://localhost:$E2E_HTTP_PORT/_matrix/client/versions"
    wait_for "http://localhost:$E2E_HTTP_PORT/login"
    echo "Web app http://localhost:$E2E_HTTP_PORT, mail http://localhost:$E2E_MAIL_PORT"
    ;;
  down)
    compose down --volumes --remove-orphans
    rm -f "$env_file"
    ;;
  # Nothing that can build, pull or name another project: some services still carry the main project's images.
  ps | logs | start | stop | restart | exec) compose "$command" "$@" ;;
  *) die "$usage" ;;
esac
