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

# R3 item-1 (decision_r3_item1_speed-profile.md, ADOPT-MODIFIED A2): the
# pre-registered factor==1 sensitivity arm (experiments/PREREGISTRATION_r3_flat-arm.md).
# Opt-in variant of the SAME generator: buckets forced flat, id prefix
# `smallf_`, every other byte identical to the `small_` twin (the pairing
# invariant is pinned by tests/test_smoke_lead.py::TestFlatPairing). The
# `small_`/`small2_` families keep their byte-frozen buckets.
BUCKETS_FLAT = [[0, 1440, 1.0]]


def _u01(*parts) -> float:
    h = hashlib.sha256("|".join(str(p) for p in parts).encode()).hexdigest()
    return int(h[:8], 16) / 0xFFFFFFFF


def gen_small(n: int, days: int, party: int, seed: int, day2_binding: bool = False,
              flat_buckets: bool = False) -> dict:
    """A small same-city instance around a synthetic downtown grid.

    day2_binding=True (revision-2 SHOULD S2 family, requires days=2): the top
    ceil(n/3) value POIs get day-2-ONLY windows and a 50% value boost, so no
    optimum can concentrate on day 1 — the exact anchor becomes genuinely
    multi-day. Ids are prefixed `small2_` to keep the original grid byte-frozen.

    flat_buckets=True (R3 item-1 sensitivity arm): buckets are replaced by
    BUCKETS_FLAT and the id prefix becomes `smallf_`; nothing else changes
    (byte-level twin of the `small_` instance modulo those two fields). The
    flat arm is defined over the main grid only."""
    assert not (day2_binding and flat_buckets), "flat arm is defined over the main grid only"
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
            # R3 item-2 energy recast (FROZEN pre-registration:
            # experiments/PREREGISTRATION_r3_energy.md S2): stop phi =
            # duration x 1.3 kcal/min (Compendium amble 2.3 MET code 17151,
            # flat M = 60 kg). SCALE CHANGE ONLY vs the superseded abstract
            # unit phi = 1.0/stop: seeds, draws, and family structure are
            # byte-identical; 45 min -> 58.5 kcal, 60 min -> 78.0 kcal.
            "fatigue": dur * 1.3, "category": "culture",
        }
        if _u01(seed, i, "cap") < 0.15:
            p["capacity"] = 4  # binding only for party 4
        if party >= 2 and _u01(seed, i, "acc") < 0.1:
            p["accessible"] = {members[-1]: False}
        places.append(p)
    if day2_binding:
        assert days == 2, "day2_binding requires days=2"
        pois = places[1:]
        # both days get value-heavy ONLY-day cohorts (alternating value ranks,
        # 1.5x boost), so every high-value plan must split across days — the
        # mu-driven single-day degeneracy of the main grid cannot occur.
        totals = sorted(range(len(pois)),
                        key=lambda i: -sum(pois[i]["values"][h] for h in members))
        heavy = totals[: max(2, (2 * n) // 3)]
        for rank, i in enumerate(heavy):
            keep = 2 if rank % 2 else 1
            move = {"1": [], "2": []}
            for dstr, wins in pois[i]["windows"].items():
                move[dstr] = wins if int(dstr) == keep else []
            pois[i]["windows"] = {d: [list(w) for w in wl]
                                  for d, wl in move.items() if wl}
            pois[i]["values"] = {h: round(1.5 * v, 2) for h, v in pois[i]["values"].items()}
    norm = {h: round(sum(pla["values"][h] for pla in places[1:]), 2) for h in members}
    prefix = "smallf" if flat_buckets else ("small2" if day2_binding else "small")
    return {
        "schema": "spip-instance/1",
        "id": f"{prefix}_n{n}_d{days}_p{party}_s{seed}",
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
            # Prereg S2 (fits the 1.33 corner, disclosed fit-to-outcome):
            # W = 750 kcal for both members (implied PAL ~1.47/1.55, inside
            # the cited sedentary-light band 1.40-1.69). Superseded W = 12.0.
            "fatigue_limit": {h: 750.0 for h in members},
        },
        "travel": {
            "modes": {"walk": {"speed_kmh": 4.5, "cost_per_km": 0.0,
                               # Prereg S2: psi^walk = 2.8 kcal/min (3.8 MET
                               # walk, net-above-rest, flat M = 60 kg).
                               # Superseded 0.04 abstract units/min.
                               "cost_kind": "flat", "fatigue_per_min": 2.8}},
            "buckets": BUCKETS_FLAT if flat_buckets else BUCKETS,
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


def write_grid_flat(outdir: str, seeds: range, envelope_edge_seeds: range):
    """R3 item-1 flat-bucket family: the `small_` grid with BUCKETS_FLAT, ids
    prefixed `smallf_` (same cells and seed budget as write_grid)."""
    os.makedirs(outdir, exist_ok=True)
    paths = []
    for (n, d, p) in grid_cells(envelope_edge=True):
        use = envelope_edge_seeds if n == 10 else seeds
        for s in use:
            inst = gen_small(n, d, p, s, flat_buckets=True)
            path = os.path.join(outdir, f"{inst['id']}.json")
            with open(path, "w", encoding="utf-8") as fh:
                json.dump(inst, fh, indent=1)
            paths.append(path)
    return paths


def write_grid_day2(outdir: str, sizes=(6, 8, 10), seeds=range(101, 111)):
    """Revision-2 S2 family: day-2-binding D=2 instances, disjoint seed budget
    (101+) from the main grid."""
    os.makedirs(outdir, exist_ok=True)
    paths = []
    for n in sizes:
        for s in seeds:
            inst = gen_small(n, 2, 2, s, day2_binding=True)
            path = os.path.join(outdir, f"{inst['id']}.json")
            with open(path, "w", encoding="utf-8") as fh:
                json.dump(inst, fh, indent=1)
            paths.append(path)
    return paths


if __name__ == "__main__":
    ps = write_grid(os.path.join(os.path.dirname(__file__), "small_instances"),
                    range(1, 31), range(1, 31))  # camera-ready: edge = 30 seeds (J3-Q2)
    print(f"wrote {len(ps)} small instances")
    ps = write_grid_day2(os.path.join(os.path.dirname(__file__), "small_instances_day2"))
    print(f"wrote {len(ps)} day-2-binding instances")
    # Keep the flat arm's twins regenerable from THIS entry point: a constants
    # migration that refreshes small_ but not smallf_ breaks the byte-twin
    # invariant pinned by tests/test_smoke_lead.py::TestFlatPairing. Same seed
    # budget as write_grid (range(1,31), edge range(1,31)) per run_all.flat_arm.
    ps = write_grid_flat(os.path.join(os.path.dirname(__file__), "small_instances_flat"),
                         range(1, 31), range(1, 31))
    print(f"wrote {len(ps)} flat-bucket instances")
