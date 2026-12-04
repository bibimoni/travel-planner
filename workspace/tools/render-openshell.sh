#!/bin/sh
# Renders the OpenShell templates into a directory: ${LLM_HOST}, ${API_HOST} and ${LE_LLM_HOST}
# become real values (OpenShell rejects unknown fields, so a variable cannot reach it live).
#
#   tools/render-openshell.sh <out-dir>
#
# Reads LLM_BASE_URL and GIN_API_HOST from the environment, so both callers pass them:
# tools/harness.sh from .env, the Compose provisioner from its service environment.
set -eu

out=${1:?usage: render-openshell.sh <out-dir>}
dir=$(cd "$(dirname "$0")/.." && pwd)
: "${LLM_BASE_URL:?LLM_BASE_URL is missing}"
api_host=${GIN_API_HOST:-${HARNESS_API_HOST:-172.28.0.20}}
llm_host=$(printf '%s' "$LLM_BASE_URL" | sed -E 's#^[a-z]+://##; s#[:/].*$##')

mkdir -p "$out"
LLM_HOST=$llm_host API_HOST=$api_host LE_LLM_HOST=$llm_host \
  sed -E "s#\\\$\{LLM_HOST\}#$llm_host#g; s#\\\$\{API_HOST\}#$api_host#g; s#\\\$\{LE_LLM_HOST\}#$llm_host#g" \
  "$dir/config/openshell/policy.yaml" >"$out/policy.yaml"
LLM_HOST=$llm_host API_HOST=$api_host LE_LLM_HOST=$llm_host \
  sed -E "s#\\\$\{LLM_HOST\}#$llm_host#g; s#\\\$\{API_HOST\}#$api_host#g; s#\\\$\{LE_LLM_HOST\}#$llm_host#g" \
  "$dir/config/openshell/llm-profile.yaml" >"$out/llm-profile.yaml"
