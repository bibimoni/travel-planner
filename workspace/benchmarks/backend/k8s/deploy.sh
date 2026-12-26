#!/usr/bin/env bash
# Deploy the benchmark core namespace on k3d with one resource profile.
# Usage: deploy.sh <profile-2|profile-4|profile-6|profile-8> [--validate-only]
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/../../.env}"
PROFILE="${1:-profile-2}"
WORKERS="${WORKERS:-2}"
NAMESPACE="harmotrek-core"

case "${2:-}" in
  ""|--validate-only) ;;
  *) echo "usage: $0 <profile-2|profile-4|profile-6|profile-8> [--validate-only]" >&2; exit 2 ;;
esac

if ! [[ "$WORKERS" =~ ^[0-9]+$ ]]; then
  echo "WORKERS must be numeric; got: $WORKERS" >&2
  exit 1
fi
case "$PROFILE" in
  profile-2)
    WORKER_POOL_CPU_M=400
    WORKER_POOL_MEMORY_MIB=768
    if [ "$WORKERS" -ne 1 ] && [ "$WORKERS" -ne 2 ]; then
      echo "profile-2 supports WORKERS=1 or 2 (4 workers would receive 192Mi each, below the observed ALNS memory requirement of approximately 216Mi)" >&2
      exit 1
    fi
    ;;
  profile-4)
    WORKER_POOL_CPU_M=800
    WORKER_POOL_MEMORY_MIB=1536
    ;;
  profile-6)
    WORKER_POOL_CPU_M=1200
    WORKER_POOL_MEMORY_MIB=2304
    ;;
  profile-8)
    WORKER_POOL_CPU_M=1600
    WORKER_POOL_MEMORY_MIB=3072
    ;;
  *)
    echo "unknown profile: $PROFILE (expected profile-2, profile-4, profile-6, or profile-8)" >&2
    exit 1
    ;;
esac
if [ "$WORKERS" -ne 1 ] && [ "$WORKERS" -ne 2 ] && [ "$WORKERS" -ne 4 ]; then
  echo "WORKERS must be 1, 2, or 4; got: $WORKERS" >&2
  exit 1
fi
WORKER_CPU="$((WORKER_POOL_CPU_M / WORKERS))m"
WORKER_MEMORY="$((WORKER_POOL_MEMORY_MIB / WORKERS))Mi"
RUN_SUMMARY="profile=$PROFILE WORKERS=$WORKERS worker-pool=${WORKER_POOL_CPU_M}m/${WORKER_POOL_MEMORY_MIB}Mi per-worker=$WORKER_CPU/$WORKER_MEMORY"

# Static validation is intentionally independent of env files and kubectl.
if [ "${2:-}" = "--validate-only" ]; then
  echo "$RUN_SUMMARY"
  exit 0
fi

if [ ! -f "$ENV_FILE" ]; then
  echo "missing env file: $ENV_FILE" >&2
  exit 1
fi
set -a
# shellcheck disable=SC1090
. "$ENV_FILE"
set +a

DB_URL="postgres://harmotrek_api:${HARMOTREK_API_PASSWORD:?}@postgres:5432/harmotrek?sslmode=disable"
MIGRATE_URL="postgres://harmotrek_migrator:${HARMOTREK_MIGRATOR_PASSWORD:?}@postgres:5432/harmotrek?sslmode=disable"
REDIS_URL="redis://:${REDIS_PASSWORD:?}@redis:6379/0"

kubectl create namespace "$NAMESPACE" --dry-run=client -o yaml | kubectl apply -f - >/dev/null
kubectl -n "$NAMESPACE" delete jobs --all --force --grace-period=0 --ignore-not-found >/dev/null 2>&1 || true
kubectl -n "$NAMESPACE" delete deployments --all --force --grace-period=0 --ignore-not-found >/dev/null 2>&1 || true
kubectl -n "$NAMESPACE" delete pods --all --force --grace-period=0 --ignore-not-found >/dev/null 2>&1 || true
kubectl -n "$NAMESPACE" delete services --all --ignore-not-found >/dev/null 2>&1 || true
kubectl -n "$NAMESPACE" delete resourcequota core-quota --ignore-not-found >/dev/null 2>&1 || true
kubectl -n "$NAMESPACE" delete configmap postgres-initdb api-config worker-config harness-config seed-file migrations terms-sql seaweedfs-config nginx-main nginx-site --ignore-not-found >/dev/null 2>&1 || true
kubectl -n "$NAMESPACE" delete secret bench-secrets --ignore-not-found >/dev/null 2>&1 || true
for _ in $(seq 1 30); do
  if [ -z "$(kubectl -n "$NAMESPACE" get pods --no-headers 2>/dev/null)" ]; then break; fi
  sleep 1
done

configmap() {
  local name="$1"
  shift
  kubectl -n "$NAMESPACE" create configmap "$name" "$@" --dry-run=client -o yaml | kubectl apply -f - >/dev/null
}
configmap postgres-initdb --from-file="01-roles-and-databases.sh=$ROOT/config/postgres/initdb/01-roles-and-databases.sh"
configmap api-config --from-file="config.yaml=$ROOT/config/api/config.yaml" --from-file="faq.md=$ROOT/config/api/faq.md"
configmap worker-config --from-file="config.yaml=$ROOT/config/worker/config.yaml"
configmap harness-config --from-file="config.yaml=$ROOT/config/harness/config.yaml" --from-file="SYSTEM.md=$ROOT/config/harness/SYSTEM.md" --from-file="models.json=$ROOT/config/harness/models.json"
configmap seed-file --from-file="$ROOT/seed/places/places.json" --from-file="$ROOT/seed/places/ai-activities.json" --from-file="$ROOT/seed/compendium/activities.csv"
configmap migrations --from-file="$ROOT/server/migrations/"
configmap terms-sql --from-file="01-terms.sql=$ROOT/config/postgres/seed/01-terms.sql"
configmap seaweedfs-config --from-file="start.sh=$ROOT/config/seaweedfs/start.sh"
configmap nginx-main --from-file="nginx.conf=$SCRIPT_DIR/base/nginx-main.conf"
configmap nginx-site --from-file="harmotrek.conf=$SCRIPT_DIR/base/nginx-site.conf"

kubectl -n "$NAMESPACE" create secret generic bench-secrets \
  --from-literal="POSTGRES_PASSWORD=${POSTGRES_PASSWORD:?}" \
  --from-literal="HARMOTREK_MIGRATOR_PASSWORD=${HARMOTREK_MIGRATOR_PASSWORD:?}" \
  --from-literal="HARMOTREK_API_PASSWORD=${HARMOTREK_API_PASSWORD:?}" \
  --from-literal="SYNAPSE_DB_PASSWORD=${SYNAPSE_DB_PASSWORD:-bench-synapse}" \
  --from-literal="MONITOR_DB_PASSWORD=${MONITOR_DB_PASSWORD:-bench-monitor}" \
  --from-literal="REDIS_PASSWORD=${REDIS_PASSWORD:?}" \
  --from-literal="S3_ACCESS_KEY=${S3_ACCESS_KEY:?}" \
  --from-literal="S3_SECRET_KEY=${S3_SECRET_KEY:?}" \
  --from-literal="HARMOTREK_DATABASE__URL=$DB_URL" \
  --from-literal="HARMOTREK_REDIS__URL=$REDIS_URL" \
  --from-literal="MIGRATE_DATABASE_URL=$MIGRATE_URL" \
  --from-literal="HARMOTREK_AUTH__ACCESS_TOKEN_SECRET=${AUTH_ACCESS_TOKEN_SECRET:-bench-access-token-secret}" \
  --from-literal="HARMOTREK_MATRIX__JWT_SECRET=${MATRIX_JWT_SECRET:-bench-matrix-jwt-secret}" \
  --from-literal="HARMOTREK_MATRIX__REGISTRATION_SECRET=${SYNAPSE_REGISTRATION_SHARED_SECRET:-bench-registration-secret}" \
  --from-literal="HARMOTREK_AGENT__RUN_TOKEN_SECRET=${AGENT_RUN_TOKEN_SECRET:-bench-run-token-secret}" \
  --from-literal="HARMOTREK_HARNESS__SERVICE_TOKEN=${HARNESS_SERVICE_TOKEN:-bench-service-token}" \
  --from-literal="HARMOTREK_STORAGE__ACCESS_KEY=${S3_ACCESS_KEY:?}" \
  --from-literal="HARMOTREK_STORAGE__SECRET_KEY=${S3_SECRET_KEY:?}" \
  --from-literal="HARMOTREK_EMBEDDING__INTERPRETER__BASE_URL=${LLM_BASE_URL:-http://embedding:11434/v1}" \
  --from-literal="HARMOTREK_EMBEDDING__INTERPRETER__API_KEY=${LLM_API_KEY:-bench-llm-key}" \
  --from-literal="HARMOTREK_EMBEDDING__INTERPRETER__MODEL=${LLM_MODEL:-kimi-k3.1-pro}" \
  --from-literal="HARMOTREK_EMBEDDING__API_KEY=${EMBEDDING_API_KEY:-}" \
  --from-literal="HARMOTREK_EMBEDDING__WORKER_ENABLED=false" \
  --from-literal="AUTH_SECRET=${AUTH_SECRET:-bench-auth-secret}" \
  --from-literal="HARMOTREK_SMTP__HOST=${SMTP_HOST:-127.0.0.1}" \
  --from-literal="HARMOTREK_SMTP__PORT=${SMTP_PORT:-1025}" \
  --from-literal="HARMOTREK_SMTP__FROM=${SMTP_FROM:-no-reply@harmotrek.local}" \
  --dry-run=client -o yaml | kubectl apply -f - >/dev/null

kubectl apply -k "$SCRIPT_DIR/overlays/$PROFILE"
# Keep API and workers off the quota while migrate/seed jobs run (quota counts job pods);
# clear embedding jobs before starting the API so background retries add no benchmark noise.
kubectl -n "$NAMESPACE" scale deployment/api --replicas=0
kubectl -n "$NAMESPACE" scale deployment/worker --replicas=0
kubectl -n "$NAMESPACE" patch deployment/worker --type=strategic --patch "$(cat <<JSON
{"spec":{"template":{"spec":{"containers":[{"name":"worker","resources":{"requests":{"cpu":"$WORKER_CPU","memory":"$WORKER_MEMORY"},"limits":{"cpu":"$WORKER_CPU","memory":"$WORKER_MEMORY"}}}]}}}}
JSON
)"

kubectl -n "$NAMESPACE" rollout status deployment/postgres --timeout=180s
kubectl -n "$NAMESPACE" wait --for=condition=complete job/migrate --timeout=240s
kubectl -n "$NAMESPACE" wait --for=condition=complete job/seed --timeout=240s
kubectl -n "$NAMESPACE" wait --for=condition=complete job/seed-terms --timeout=120s
kubectl -n "$NAMESPACE" exec deploy/redis -- sh -c 'for k in $(redis-cli -a "$REDIS_PASSWORD" --scan --pattern "embedding:*"); do redis-cli -a "$REDIS_PASSWORD" DEL "$k" >/dev/null; done' || true
kubectl -n "$NAMESPACE" scale deployment/api --replicas=1
kubectl -n "$NAMESPACE" scale deployment/worker --replicas="$WORKERS"
kubectl -n "$NAMESPACE" rollout status deployment/api --timeout=240s
kubectl -n "$NAMESPACE" rollout status deployment/nginx --timeout=120s
kubectl -n "$NAMESPACE" rollout status deployment/worker --timeout=120s
kubectl -n "$NAMESPACE" rollout status deployment/web --timeout=60s || true

echo "$RUN_SUMMARY is ready"
kubectl -n "$NAMESPACE" get pods,svc,resourcequota
