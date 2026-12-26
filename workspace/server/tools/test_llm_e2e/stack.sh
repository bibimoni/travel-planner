#!/usr/bin/env bash
# Talk to the real agent in the terminal, on its own copy of the stack. See README.md.
#
#   stack.sh up                 build and start the copy with the AI (uses LLM_* of workspace/.env)
#   stack.sh chat [arguments]   chat with the agent; arguments as in chat.py
#   stack.sh down               remove the copy and its data
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
workspace=$(cd "$here/../../.." && pwd)
state=$workspace/.e2e

export E2E_PROJECT=${E2E_PROJECT:-harmotrek-try} E2E_SUBNET=${E2E_SUBNET:-172.31}
export E2E_HTTP_PORT=${E2E_HTTP_PORT:-18080} E2E_MAIL_PORT=${E2E_MAIL_PORT:-18026}
export E2E_OVERRIDE=$here/compose.yaml

die() { echo "test_llm_e2e: $*" >&2; exit 1; }

# e2e-stack.sh gives the copy a closed LLM address on purpose, so the real one travels under other names.
load_llm() {
  [ -f "$workspace/.env" ] || die "workspace/.env is missing; copy .env.example and set LLM_API_KEY"
  eval "$(grep -E '^LLM_(BASE_URL|API_KEY|MODEL)=' "$workspace/.env")"
  case ${LLM_API_KEY:-} in '' | change-me) die "set LLM_API_KEY in workspace/.env" ;; esac
  export TEST_LLM_BASE_URL=${LLM_BASE_URL:?set it in workspace/.env} TEST_LLM_API_KEY=$LLM_API_KEY TEST_LLM_MODEL=${LLM_MODEL:-}
}

case ${1:-} in
  up)
    load_llm
    mkdir -p "$state"
    # The harness joins the copy's network, where Gin is `api`; everything else stays as deployed.
    sed 's|^api_url:.*|api_url: http://api:8080|' "$workspace/config/harness/config.yaml" >"$state/harness-config.yaml"
    "$workspace/tools/e2e-stack.sh" up harness
    ;;
  chat)
    shift
    [ -f "$state/env" ] || die "not started yet; run: stack.sh up"
    eval "$(grep -E '^E2E_(HTTP|MAIL)_PORT=' "$state/env")" # the ports it was created with
    CHAT_WEB=http://127.0.0.1:$E2E_HTTP_PORT CHAT_MAIL=http://127.0.0.1:$E2E_MAIL_PORT \
      CHAT_HARNESS=$E2E_PROJECT-harness-1 exec python3 "$here/chat.py" "$@"
    ;;
  down)
    # Compose reads the whole file set even to remove it.
    TEST_LLM_BASE_URL=unused TEST_LLM_API_KEY=unused "$workspace/tools/e2e-stack.sh" down
    ;;
  *) die "usage: stack.sh up | chat [question ...] [--full] | down" ;;
esac
