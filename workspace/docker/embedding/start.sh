#!/bin/sh
set -eu

config="${EMBEDDING_API_CONFIG:-/config/api/config.yaml}"
model=$(awk '
  /^embedding:/ { inside = 1; next }
  /^[^[:space:]]/ { inside = 0 }
  inside && $1 == "model:" { print $2; exit }
' "$config")
if [ -z "$model" ]; then
  echo "embedding.model is missing from $config" >&2
  exit 1
fi
exec ollama pull "$model"
