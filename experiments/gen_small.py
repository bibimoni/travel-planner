"""Deterministic small-instance generator for the exact-verification grid.

All fields synthetic by construction; seeds are the cell's own. Instances
follow `spip-instance/1` and are written to experiments/small_instances/.
The generator is deliberately independent of data/poi_snapshot.json (the
small-instance questions are verification questions, not data questions).
"""

from __future__ import annotations

import hashlib
import json
import os

BUCKETS = [[0, 510, 1.25], [510, 570, 1.0], [570, 960, 1.15],
           [960, 1200, 1.0], [1200, 1440, 1.05]]


def _u01(*parts) -> float:
    h = hashlib.sha256("|".join(str(p) for p in parts).encode()).hexdigest()
    return int(h[:8], 16) / 0xFFFFFFFF


def gen_small(n: int, days: int, party: int, seed: int) -> dict:
    """A small same-city instance around a synthetic downtown grid."""
    members = [f"h{j+1}" for j in range(party)]
    places = [{
        "id": "base_h", "name": "Hotel (synthetic)", "kind": "base",
        "lat": 21.0285, "lon": 105.8542, "duration": 0, "fee": 0.0,
        "fee_kind": "shared", "windows": {}, "values": {h: 0.0 for h in members},
    }]
    for i in range(n):
        lat = 21.0285 + (_u01(seed, i, "lat") - 0.5) * 0.012
        lon = 105.8542 + (_u01(seed, i, "lon") - 0.5) * 0.012
        wm = {}
        for d in range(1, days + 1):
            off = (d - 1) * 1440
            if _u01(seed, i, "split") < 0.35:  # lunch-split windows
                wm[str(d)] = [[510 + off, 690 + off], [810 + off, 1050 + off]]
            else:
                wm[str(d)] = [[480 + off, 1260 + off]]
        dur = 45 if _u01(seed, i, "dur") < 0.5 else 60
        fee = 0.0 if _u01(seed, i, "feez") < 0.4 else (10.0 if _u01(seed, i, "fee") < 0.8 else 20.0)
        vals = {h: round(1.0 + 9.0 * _u01(seed, i, h, "v"), 2) for h in members}
        p = {
            "id": f"q{i}", "name": f"POI {i} (synthetic)", "kind": "poi",
            "lat": lat, "lon": lon, "duration": dur, "fee": fee,
            "fee_kind": "per_person", "windows": wm, "values": vals,
            "fatigue": 1.0, "category": "culture",
        }
        if _u01(seed, i, "cap") < 0.15:
            p["capacity"] = 4  # binding only for party 4
        if party >= 2 and _u01(seed, i, "acc") < 0.1:
            p["accessible"] = {members[-1]: False}
        places.append(p)
    norm = {h: round(sum(pla["values"][h] for pla in places[1:]), 2) for h in members}
    return {
        "schema": "spip-instance/1",
        "id": f"small_n{n}_d{days}_p{party}_s{seed}",
        "provenance": {"generator": "experiments/gen_small.py", "seed": seed,
                       "synthetic": True},
        "config": {
            "days": days,
            "day_start_abs": [480 + 1440 * (d - 1) for d in range(1, days + 1)],
            "day_budget": [780] * days,
            "money_budget": 300.0 if days == 1 else 520.0,
            "k_alternatives": 1, "min_diversity": 0.0,
            "lambda_day": 0.5, "lambda_member": 1.0,
            "cost_weight_money": 0.002, "cost_weight_time": 0.001,
            "travel_mode": "walk",
        },
        "party": {
            "members": [{"id": h, "weight": 1.0 / party} for h in members],
            "normalizers": norm,
            "fatigue_limit": {h: 12.0 for h in members},
        },
        "travel": {
            "modes": {"walk": {"speed_kmh": 4.5, "cost_per_km": 0.0,
                               "cost_kind": "flat", "fatigue_per_min": 0.04}},
            "buckets": BUCKETS,
            "matrix": None,
        },
        "places": places,
        "start_base": "base_h",
        "lodging_cost": {"base_h": 20.0},
        "end_base_fixed": "base_h",
    }


def grid_cells(envelope_edge: bool = False):
    cells = []
    for n in (6, 7, 8):
        for d in (1, 2):
            for party in (2,):
                cells.append((n, d, party))
    if envelope_edge:
        cells.append((10, 1, 2))  # recommended envelope edge
        cells.append((10, 2, 2))
    return cells


def write_grid(outdir: str, seeds: range, envelope_edge_seeds: range):
    os.makedirs(outdir, exist_ok=True)
    paths = []
    for (n, d, p) in grid_cells(envelope_edge=True):
        use = envelope_edge_seeds if n == 10 else seeds
        for s in use:
            inst = gen_small(n, d, p, s)
            path = os.path.join(outdir, f"{inst['id']}.json")
            with open(path, "w", encoding="utf-8") as fh:
                json.dump(inst, fh, indent=1)
            paths.append(path)
    return paths


if __name__ == "__main__":
    ps = write_grid(os.path.join(os.path.dirname(__file__), "small_instances"),
                    range(1, 31), range(1, 11))
    print(f"wrote {len(ps)} small instances")
