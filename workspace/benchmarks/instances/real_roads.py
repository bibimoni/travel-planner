#!/usr/bin/env python3
"""The pilots with real walking roads instead of straight lines.

    python3 real_roads.py build <router-url> <out-dir>     the pilots with `matrix` from a Valhalla server
    python3 real_roads.py compare <csv-dir>                markdown table from straight-s<seed>.csv and
                                                           road-s<seed>.csv of the solver bench, seed by seed

The router is the one of tools/road-matrix.sh. Roads are asked for as the road job asks (roads in
config/api/config.yaml); the hourly profile of the pilots is kept, so only the roads differ.
"""
from __future__ import annotations

import csv
import json
import re
import statistics
import sys
import urllib.request
from pathlib import Path

PILOTS = Path(__file__).resolve().parent / "pilot"
CONFIG = Path(__file__).resolve().parents[2] / "config" / "api" / "config.yaml"


def build(router: str, out: Path) -> None:
    config = CONFIG.read_text()
    snap = {key: int(re.search(rf"^  {name}: (\d+)", config, re.M).group(1))
            for key, name in (("radius", "radius_m"), ("minimum_reachability", "minimum_reachability"))}
    out.mkdir(parents=True, exist_ok=True)
    for path in sorted(PILOTS.glob("*.json")):
        data = json.loads(path.read_text())
        places = data["places"]
        points = [{"lat": p["lat"], "lon": p["lon"], **snap} for p in places]
        durations, distances = [], []
        # Valhalla's matrix takes at most 2500 pairs at once.
        for start in range(0, len(points), 40):
            body = {"sources": points[start:start + 40], "targets": points, "costing": "pedestrian",
                    "units": "kilometers", "verbose": False}
            request = urllib.request.Request(f"{router}/sources_to_targets", json.dumps(body).encode(),
                                             {"Content-Type": "application/json"})
            with urllib.request.urlopen(request, timeout=300) as response:
                table = json.load(response)["sources_to_targets"]
            durations += table["durations"]
            distances += table["distances"]
        pairs = [(f"{a['id']}|{b['id']}", i, j) for i, a in enumerate(places) for j, b in enumerate(places) if i != j]
        data["travel"]["matrix"] = {"walk": {k: durations[i][j] / 60 for k, i, j in pairs}}
        data["travel"]["matrix_km"] = {"walk": {k: distances[i][j] for k, i, j in pairs}}
        (out / path.name).write_text(json.dumps(data))


def compare(results: Path) -> None:
    def read(path: Path) -> dict:
        with path.open(newline="") as fh:
            return {row["instance"]: row for row in csv.DictReader(fh)}

    groups: dict = {}
    for path in sorted(results.glob("straight-s*.csv")):
        straight, road = read(path), read(results / path.name.replace("straight", "road"))
        for name, before in straight.items():
            n = int(re.search(r"_n(\d+)_", name).group(1))
            groups.setdefault(n, []).append((before, road[name]))
    print("| places | runs | plans found | mean L1 | mean share of places changed | mean visits | mean travel minutes |")
    print("|---|---|---|---|---|---|---|")
    for n, rows in sorted(groups.items()):
        found = [sum(r["status"] == "feasible" for r in side) for side in zip(*rows)]
        sets = [[set(re.split(r"[ |]", r["places"])) - {""} for r in pair] for pair in rows]
        changed = statistics.mean(1 - len(a & b) / len(a | b) for a, b in sets)
        mean = lambda column, at: statistics.mean(float(pair[at][column]) for pair in rows)
        visits = [statistics.mean(len(pair[at]) for pair in sets) for at in (0, 1)]
        print(f"| {n} | {len(rows)} | {found[0]} → {found[1]} | {mean('l1', 0):.3f} → {mean('l1', 1):.3f} "
              f"| {changed:.1%} | {visits[0]:.1f} → {visits[1]:.1f} "
              f"| {mean('travel_minutes', 0):.1f} → {mean('travel_minutes', 1):.1f} |")


if __name__ == "__main__":
    if len(sys.argv) == 4 and sys.argv[1] == "build":
        build(sys.argv[2], Path(sys.argv[3]))
    elif len(sys.argv) == 3 and sys.argv[1] == "compare":
        compare(Path(sys.argv[2]))
    else:
        sys.exit(__doc__)
