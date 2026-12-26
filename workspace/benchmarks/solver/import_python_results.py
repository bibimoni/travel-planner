#!/usr/bin/env python3
"""Convert Python spip.solve outputs (JSON files named <instance>-s<seed>.json)
into the Rust benchmark CSV shape, so both per-run files sit side by side."""
from __future__ import annotations

import csv
import json
import re
import sys
from pathlib import Path

COLUMNS = [
    "method", "instance", "n_pois", "days", "party", "seed", "repeat",
    "wall_ms", "inprocess_ms", "status", "complete", "plans", "l1", "l2", "iterations", "attempts",
]

STATUS = {
    "ok": "feasible",
    "infeasible": "no_feasible_plan",
    "no_feasible_plan_found": "not_found_in_time",
}


def main() -> None:
    json_dir = Path(sys.argv[1])
    out_path = Path(sys.argv[2])
    rows = []
    for path in sorted(json_dir.glob("*.json")):
        match = re.match(r"^(?P<name>.+)-s(?P<seed>\d+)\.json$", path.name)
        if not match:
            continue
        name, seed = match.group("name"), int(match.group("seed"))
        dims = re.search(r"_n(\d+)_d(\d+)_p(\d+)", name)
        if not dims:
            print(f"skipping {path.name}: cannot infer n/days/party", file=sys.stderr)
            continue
        data = json.loads(path.read_text())
        n_pois, days, party = (int(dims.group(i)) for i in (1, 2, 3))
        plans = data.get("plans") or []
        objective = plans[0].get("objective", {}) if plans else {}
        stats = (data.get("metadata", {}).get("per_plan_stats") or [{}])[0]
        wall_s = float(data.get("metadata", {}).get("wall_time_s", 0.0))
        raw_status = data.get("metadata", {}).get("status", "")
        rows.append({
            "method": "alns-python",
            "instance": name,
            "n_pois": n_pois,
            "days": days,
            "party": party,
            "seed": seed,
            "repeat": 1,
            "wall_ms": round(wall_s * 1000.0, 3),
            "inprocess_ms": round(wall_s * 1000.0, 3),
            "status": STATUS.get(raw_status, raw_status),
            "complete": "",
            "plans": len(plans),
            "l1": objective.get("L1", ""),
            "l2": objective.get("L2", ""),
            "iterations": stats.get("iterations", ""),
            "attempts": 1,
        })
    if not rows:
        raise SystemExit(f"no Python result JSON files found in {json_dir}; run the python3 -m spip.solve loop first")
    rows.sort(key=lambda row: (row["instance"], row["seed"]))
    with out_path.open("w", newline="") as fh:
        writer = csv.DictWriter(fh, fieldnames=COLUMNS)
        writer.writeheader()
        writer.writerows(rows)
    print(f"wrote {len(rows)} rows to {out_path}")


if __name__ == "__main__":
    main()
