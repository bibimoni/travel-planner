#!/usr/bin/env bash
# Xuất khối mermaid trong các file UC-xx-yyyy-*.md ra SEQ-xx-yyyy.png.
# Dùng: scripts/export-mermaid-png.sh [thư_mục_md] [thư_mục_png]
set -euo pipefail

SRC="${1:-docs/diagrams/sequence}"
OUT="${2:-$SRC/png}"
mkdir -p "$OUT"

for md in "$SRC"/UC-*.md; do
  code="$(basename "$md" | sed -E 's/^UC-([0-9]+-[0-9]+)-.*/\1/')"
  # mmdc đặt tên <out>-1.png khi đầu vào là markdown
  npx -y @mermaid-js/mermaid-cli -i "$md" -o "$OUT/SEQ-$code.png" -s 2 -b white --quiet
  mv -f "$OUT/SEQ-$code-1.png" "$OUT/SEQ-$code.png"
  echo "ok  SEQ-$code.png"
done
