#!/usr/bin/env python3
"""How much the plans change when the assumed hourly factors are lower or higher.

    python3 hourly_sensitivity.py build <out-dir>     instances per variant, from the pilots
    python3 hourly_sensitivity.py compare <csv-dir>   markdown table from <variant>-s<seed>.csv of the solver bench,
                                                      where `-s*` is the best of all seeds

Variants per mode: `base` holds the factors of config/api/config.yaml, `low` has no rush hour (all 1.0), `high`
doubles what every factor adds. `walk-flat` is walking without the old profile, to compare with the pilots.
"""
from __future__ import annotations

import copy
import csv
import json
import math
import re
import statistics
import sys
from pathlib import Path

PILOTS = Path(__file__).resolve().parent / "pilot"
CONFIG = Path(__file__).resolve().parents[2] / "config" / "api" / "config.yaml"
# The pilots have no road data: straight line x the median detour of ticket 03, at an assumed speed without traffic.
DETOUR = 1.66
SPEED_KMH = {"motorbike": 25.0, "car": 25.0}
# Compendium 16030 (motor scooter) and 16015 (riding in a car): (MET - 1) x 60 kg / 60 minutes.
FATIGUE_PER_MIN = {"motorbike": 1.8, "car": 0.3}
SCALES = {"low": 0.0, "base": 1.0, "high": 2.0}


def configured_factors(mode: str) -> list[list[float]]:
    section = CONFIG.read_text().split("hourly_factors:", 1)[1]
    rows = re.search(rf"^      {mode}:\n((?:        - \[.*\n)+)", section, re.M).group(1)
    return [[float(x) for x in row.split(",")] for row in re.findall(r"\[(.*?)\]", rows)]


def km(a: dict, b: dict) -> float:
    lat = math.radians((a["lat"] + b["lat"]) / 2)
    return 111.195 * math.hypot(a["lat"] - b["lat"], (a["lon"] - b["lon"]) * math.cos(lat)) * DETOUR


def build(out: Path) -> None:
    for path in sorted(PILOTS.glob("*.json")):
        source = json.loads(path.read_text())
        variants = {}
        flat = copy.deepcopy(source)
        flat["travel"]["buckets"] = [[0, 1440, 1.0]]
        variants["walk-flat"] = flat
        for mode, speed in SPEED_KMH.items():
            for name, scale in SCALES.items():
                data = copy.deepcopy(source)
                data["config"]["travel_mode"] = mode
                roads = {f"{a['id']}|{b['id']}": km(a, b) for a in data["places"] for b in data["places"] if a is not b}
                data["travel"] = {
                    "modes": {mode: {
                        "speed_kmh": speed, "cost_per_km": 0.0, "cost_kind": "flat",
                        "fatigue_per_min": FATIGUE_PER_MIN[mode],
                        "buckets": [[a, b, 1 + scale * (f - 1)] for a, b, f in configured_factors(mode)],
                    }},
                    "matrix": {mode: {pair: 60 * road / speed for pair, road in roads.items()}},
                    "matrix_km": {mode: roads},
                }
                variants[f"{mode}-{name}"] = data
        for name, data in variants.items():
            (out / name).mkdir(parents=True, exist_ok=True)
            (out / name / path.name).write_text(json.dumps(data))


def compare(results: Path) -> None:
    def read(name: str) -> dict:
        """The best run per instance over the files that match: one seed, or all seeds of a variant."""
        best: dict = {}
        for path in sorted(results.glob(f"{name}.csv")):
            with path.open(newline="") as fh:
                for row in csv.DictReader(fh):
                    if row["instance"] not in best or float(row["l1"]) > float(best[row["instance"]]["l1"]):
                        best[row["instance"]] = row
        return best

    pairs = [("walk-old-s1", "walk-old-s2"), ("walk-old-s*", "walk-flat-s*")]
    for mode in SPEED_KMH:
        pairs += [(f"{mode}-base-s1", f"{mode}-base-s2"), (f"{mode}-base-s*", f"{mode}-low-s*"),
                  (f"{mode}-base-s*", f"{mode}-high-s*")]
    print("| from | to | same places | mean share of places changed (max) | mean L1 change (worst) | mean travel minutes |")
    print("|---|---|---|---|---|---|")
    for left, right in pairs:
        a, b = read(left), read(right)
        changed, gain = [], []
        for name in a:
            first, second = (set(re.split(r"[ |]", rows[name]["places"])) - {""} for rows in (a, b))
            changed.append(1 - len(first & second) / len(first | second))
            gain.append((float(b[name]["l1"]) / float(a[name]["l1"]) - 1) * 100)
        minutes = [statistics.mean(float(r["travel_minutes"]) for r in rows.values()) for rows in (a, b)]
        print(f"| `{left}` | `{right}` | {sum(c == 0 for c in changed)}/{len(changed)} "
              f"| {statistics.mean(changed):.1%} ({max(changed):.1%}) "
              f"| {statistics.mean(gain):+.2f}% ({min(gain):+.2f}%) | {minutes[0]:.1f} → {minutes[1]:.1f} |")


if __name__ == "__main__":
    if len(sys.argv) != 3 or sys.argv[1] not in ("build", "compare"):
        sys.exit(__doc__)
    {"build": build, "compare": compare}[sys.argv[1]](Path(sys.argv[2]))
