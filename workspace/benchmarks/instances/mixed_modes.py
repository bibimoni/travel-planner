#!/usr/bin/env python3
"""What the choice of walking or car on every leg gives, against walking only, on the pilots.

    python3 mixed_modes.py build <out-dir>     instances per variant, from the pilots
    python3 mixed_modes.py compare <csv-dir>   markdown table from <variant>-s<seed>.csv of the solver bench

`near` is a pilot as it is, `far` the same trip with every place SPREAD times as far from the hotel. `walk` allows
walking only, `mixed` walking up to the configured minutes and GrabCar at the high end of the configured fares.
"""
from __future__ import annotations

import copy
import csv
import json
import statistics
import sys
from pathlib import Path

from hourly_sensitivity import FATIGUE_PER_MIN, PILOTS, SPEED_KMH, configured_factors, km

SPREAD = 5
MAX_WALK_MINUTES = 30
# GrabCar in Hà Nội in thousand VND, as config/api/config.yaml had it on 2026-12-24 (source and date are there).
CAR_FARE = {"base_fare": 28.473, "base_km": 2, "cost_per_km": 9.818, "cost_per_min": 0.442, "ride_fee": 9, "seats": 4,
            "fare_buckets": [[0, 420, 1.2], [420, 540, 1.5], [540, 990, 1.2], [990, 1140, 1.6], [1140, 1440, 1.2]]}


def modes(walk: dict) -> dict:
    """The pilot's own walking without its old hourly profile, and the car as Gin sends it."""
    return {
        "walk": {**walk, "buckets": [[0, 1440, 1.0]]},
        "car": {**CAR_FARE, "speed_kmh": SPEED_KMH["car"], "fatigue_per_min": FATIGUE_PER_MIN["car"],
                "buckets": configured_factors("car")},
    }


def build(out: Path) -> None:
    for path in sorted(PILOTS.glob("*.json")):
        for distance, spread in (("near", 1), ("far", SPREAD)):
            data = json.loads(path.read_text())
            base = next(p for p in data["places"] if p["id"] == data["start_base"])
            origin = (base["lat"], base["lon"])
            for place in data["places"]:
                place["lat"] = origin[0] + (place["lat"] - origin[0]) * spread
                place["lon"] = origin[1] + (place["lon"] - origin[1]) * spread
            by_mode = modes(data["travel"]["modes"]["walk"])
            roads = {f"{a['id']}|{b['id']}": km(a, b) for a in data["places"] for b in data["places"] if a is not b}
            data["travel"] = {
                "modes": by_mode,
                "matrix": {m: {pair: 60 * road / spec["speed_kmh"] for pair, road in roads.items()}
                           for m, spec in by_mode.items()},
                "matrix_km": {m: roads for m in by_mode},
            }
            mixed = copy.deepcopy(data)
            mixed["config"]["leg_modes"] = ["walk", "car"]
            mixed["travel"]["modes"]["walk"]["max_minutes"] = MAX_WALK_MINUTES
            for name, variant in ((f"{distance}-walk", data), (f"{distance}-mixed", mixed)):
                (out / name).mkdir(parents=True, exist_ok=True)
                (out / name / path.name).write_text(json.dumps(variant))


def compare(results: Path) -> None:
    def read(name: str) -> dict:
        rows: dict = {}
        for path in sorted(results.glob(f"{name}-s*.csv")):
            with path.open(newline="") as fh:
                for row in csv.DictReader(fh):
                    rows[row["instance"], row["seed"]] = row
        return rows

    def visits(row: dict) -> int:
        return len(row["places"].replace("|", " ").split())

    def legs(row: dict) -> list[str]:
        return row["leg_modes"].replace("|", " ").split()

    print("| pilots | plans found, walking → mixed | mean L1 (better / same / worse) | mean visits | mean travel minutes "
          "| legs by car | mean solve time |")
    print("|---|---|---|---|---|---|---|")
    for distance in ("near", "far"):
        a, b = read(f"{distance}-walk"), read(f"{distance}-mixed")
        both = [k for k in a if a[k]["status"] == b[k]["status"] == "feasible"]
        gain = [float(b[k]["l1"]) - float(a[k]["l1"]) for k in both]
        mean = lambda rows, f: statistics.mean(f(rows[k]) for k in both)
        taken = [mode for k in both for mode in legs(b[k])]
        pair = lambda f, digits: f"{mean(a, f):.{digits}f} → {mean(b, f):.{digits}f}"
        found = [sum(r["status"] == "feasible" for r in rows.values()) for rows in (a, b)]
        print(f"| {distance} | {found[0]}/{len(a)} → {found[1]}/{len(b)} | {pair(lambda r: float(r['l1']), 3)} "
              f"({sum(g > 1e-9 for g in gain)} / {sum(abs(g) <= 1e-9 for g in gain)} / {sum(g < -1e-9 for g in gain)}) "
              f"| {pair(visits, 1)} | {pair(lambda r: float(r['travel_minutes']), 1)} "
              f"| {taken.count("car")}/{len(taken)} | {pair(lambda r: float(r['inprocess_ms']) / 1000, 1)} s |")


if __name__ == "__main__":
    if len(sys.argv) != 3 or sys.argv[1] not in ("build", "compare"):
        sys.exit(__doc__)
    {"build": build, "compare": compare}[sys.argv[1]](Path(sys.argv[2]))
