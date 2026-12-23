#!/usr/bin/env python3
"""Derive 5- and 7-day n=60 pilot instances from the shipped 2-day pilots.

Usage: python3 build_long_pilot.py <out-dir>
Days 1-2 keep the source windows; later days repeat the source day-1/day-2 windows
shifted by 1440 minutes. The money budget grows by the extra nights' lodging only.
"""
from __future__ import annotations

import copy
import json
import sys
from pathlib import Path

PILOT = Path(__file__).resolve().parent / "pilot"
SOURCES = [
    ("pilot_hoankiem_n60_d2_p2.json", "p2"),
    ("pilot_hoankiem_n60_d2_p4.json", "p4"),
]


def extend(source: dict, days: int, suffix: str) -> dict:
    data = copy.deepcopy(source)
    src_days = int(data["config"]["days"])
    assert src_days == 2, src_days
    day_start = data["config"]["day_start_abs"]
    day_budget = data["config"]["day_budget"]
    while len(day_start) < days:
        day_start.append(day_start[-1] + 1440)
        day_budget.append(day_budget[-1])
    for place in data["places"]:
        windows = place.get("windows") or {}
        for d in range(src_days + 1, days + 1):
            source_day = (d - 1) % src_days + 1
            offset = (d - source_day) * 1440
            spans = windows.get(str(source_day)) or []
            if spans:
                windows[str(d)] = [[a + offset, b + offset] for a, b in spans]
        if windows:
            place["windows"] = windows
    lodging = sum(float(v) for v in (data.get("lodging_cost") or {}).values())
    data["config"]["money_budget"] = round(
        float(data["config"]["money_budget"]) + (days - 2) * lodging, 6
    )
    data["config"]["days"] = days
    old_id = data["id"]
    data["id"] = f"long_hoankiem_n60_d{days}_{suffix}"
    data["provenance"]["extension"] = {
        "type": "extended-pilot",
        "derived_from": old_id,
        "days": days,
        "method": "repeat day 1/2 windows shifted by 1440 minutes; add lodging for extra nights to money_budget",
    }
    return data


def main() -> None:
    out_dir = Path(sys.argv[1] if len(sys.argv) > 1 else ".").resolve()
    out_dir.mkdir(parents=True, exist_ok=True)
    for source_name, suffix in SOURCES:
        source = json.loads((PILOT / source_name).read_text())
        for days in (5, 7):
            data = extend(source, days, suffix)
            path = out_dir / f"{data['id']}.json"
            path.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n")
            print(path)


if __name__ == "__main__":
    main()
