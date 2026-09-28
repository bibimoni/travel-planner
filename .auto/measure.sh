#!/bin/bash
# Autoresearch measure: build paper, then run the alignment audit.
set -uo pipefail
cd "$(dirname "$0")/.."
python3 -c "import ast; ast.parse(open('.auto/audit.py').read())" || exit 2
(cd paper && latexmk -pdf -interaction=nonstopmode main.tex >/dev/null 2>&1) || true
(cd report && latexmk -pdf -interaction=nonstopmode main.tex >/dev/null 2>&1) || true
python3 .auto/audit.py
exit 0
