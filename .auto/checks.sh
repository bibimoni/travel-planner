#!/bin/bash
# Backpressure: the R3 solver suite must stay green while editing paper/.
set -euo pipefail
cd "$(dirname "$0")/.."
python3 -m unittest discover -s tests -t . -q 2>&1 | tail -15
