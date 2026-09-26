#!/usr/bin/env python3
"""Deterministic pilot-instance builder: data/poi_snapshot.json -> spip-instance/1 JSON.

Real OSM fields (identity, name, coordinates, category_raw, hotel base) are
fetched data (ODbL). All experiment fields (preference values, time windows,
numeric fees, capacities, fatigue, travel buckets) are SYNTHETIC and generated
deterministically as SHA256(osm_id | member | field | master_seed) draws over
documented archetypes (SPEC_CORE §8). Every instance embeds a per-field
provenance block.

Usage:
  python3 tools/build_instances.py --snapshot data/poi_snapshot.json \
      --out-dir data/instances --seed 20260827 --sizes 20,40,60 --days 1,2 --parties 2,4
"""

from __future__ import annotations

import argparse
import csv
import hashlib
import json
import math
import os
import random

BUCKETS = [[0, 510, 1.25], [510, 570, 1.0], [570, 960, 1.15],
           [960, 1200, 1.0], [1200, 1440, 1.05]]
# Synthetic rush-hour speed-divisor profile (documented synthetic): walking
# speed is divided by `factor` per bucket; t(tau) integrates the profile
# (SPEC_CORE §2 rev. 2), which is FIFO by construction for any factors > 0.

# Pinned pilot lodging base: OSM node 335641430 ("Khách Sạn Đức Thái").
# Selection by hotels[0] (Overpass response order) is forbidden.
BASE_OSM_ID = 335641430

CATEGORY_OF_RAW = {
    "tourism=museum": "culture", "tourism=gallery": "art",
    "tourism=attraction": "leisure", "tourism=artwork": "art",
    "tourism=viewpoint": "view", "historic=monument": "history",
    "historic=memorial": "history", "historic=archaeological_site": "history",
    "amenity=theatre": "leisure",
}
CATEGORIES = ("culture", "art", "history", "leisure", "view")

# member archetypes: category affinities in [0,1]
ARCHETYPES = {
    "culture-lover": {"culture": 1.0, "art": 0.7, "history": 0.9, "leisure": 0.3, "view": 0.4},
    "foodie-stroller": {"culture": 0.4, "art": 0.4, "history": 0.5, "leisure": 0.9, "view": 0.6},
    "sightseer": {"culture": 0.6, "art": 0.7, "history": 0.7, "leisure": 0.5, "view": 1.0},
    "all-rounder": {"culture": 0.7, "art": 0.6, "history": 0.6, "leisure": 0.6, "view": 0.6},
}
# R3 item-2 energy recast (FROZEN prereg experiments/PREREGISTRATION_r3_energy.md
# S2 table): W_h = (PAL-1) x BMR (FAO 2004 Table 5.2/5.3, kcal/day), within-band
# picks disclosed fit-to-outcome there. Superseded abstract units:
# culture-lover 14.0, foodie-stroller 12.0, all-rounder 11.0, sightseer 10.0.
FATIGUE_LIMIT = {"culture-lover": 1571.6, "foodie-stroller": 1276.5,
                 "sightseer": 710.4, "all-rounder": 1031.8}
DURATION = {"culture": 75, "art": 60, "history": 40, "leisure": 45, "view": 25}
FEE_BASE_K = {"culture": 30.0, "art": 40.0, "history": 20.0, "leisure": 50.0, "view": 10.0}

# TNGo e-bike official block: 35,000 VND / 60 min = 583.3 VND/min per rider
# (tngo.vn, 2026-09-26); on the instance money scale (kVND, FEE_BASE_K units)
# => fee = 0.58 per minute. The classic-bike "diem TNGo" tariff
# (10,000 diem/60 min) is NOT used for pricing: no official diem<->VND cash
# rate was fetchable. Verbatim tariff lines frozen at
# data/external/tngo_vn_tariff_2026-09-26.txt (that file governs, per
# reviews/decision_r3_item6_per-minute-fees.md amendment A2).
TNGO_EBIKE_PER_MINUTE_K = 0.58

DAY1 = 480  # 08:00 absolute minutes
DAY_BUDGET = 780  # horizon [08:00, 21:00]


def u01(*parts) -> float:
    h = hashlib.sha256("|".join(str(p) for p in parts).encode()).hexdigest()
    return int(h[:10], 16) / float(0xFFFFFFFFFF)


def windows_for(cat: str, day: int, seed: int, osm_id) -> list:
    """Window archetypes per category, absolute minutes incl. (day-1)*1440."""
    off = (day - 1) * 1440
    lo_day, hi_day = DAY1 + off, DAY1 + DAY_BUDGET + off  # horizon bounds
    def j(lo, hi):
        e = max(lo_day, int(lo + off))
        l = min(hi_day, int(hi + off))
        return [e, max(e + 30, l)]  # keep a >=30min usable width
    r = u01(seed, osm_id, "win", day)
    jit = int(30 * (r - 0.5))  # +/-15 min jitter, deterministic
    if cat == "history":
        return [j(480 + jit, 1080 - jit)]            # morning-early open
    if cat == "view":
        return [j(480 + jit, 1200 - jit)]            # long opening
    if cat in ("culture", "art"):                    # lunch split
        return [j(510 + jit, 690), j(810, 1020 - jit)]
    if cat == "leisure":
        return [j(600 + jit, 1255 - jit)]            # late opening
    return [j(480, 1080)]


def build_one(snapshot: dict, n: int, days: int, party: int, master_seed: int,
              base_osm_id: int = BASE_OSM_ID, snap_path: str = "data/poi_snapshot.json",
              label: str = "hoankiem", time_priced: bool = False) -> dict:
    rng = random.Random(f"{master_seed}|{n}|{days}|{party}")
    pool = list(snapshot["pois"])
    if n > len(pool):
        raise SystemExit(f"snapshot has {len(pool)} POIs, cannot sample n={n}")
    sample = rng.sample(pool, n)

    arch_names = list(ARCHETYPES)
    members = []
    for j in range(party):
        arch = arch_names[j % len(arch_names)]
        members.append({"id": f"h{j+1}", "weight": round(1.0 / party, 6),
                        "archetype": arch})
    member_ids = [m["id"] for m in members]
    member_arch = {m["id"]: m["archetype"] for m in members}

    places = []
    # lodging base: pinned OSM node, selected by osm_id (never list position)
    hotel = next((h for h in snapshot["hotels"]
                  if h["osm_type"] == "node" and h["osm_id"] == base_osm_id),
                 None)
    if hotel is None:
        raise SystemExit(
            f"pinned lodging base node/{base_osm_id} not found among the "
            f"{len(snapshot['hotels'])} hotel records in the snapshot")
    base_id = f"base_{hotel['osm_id']}"
    places.append({
        "id": base_id, "name": hotel["name"] + " (base)", "kind": "base",
        "lat": hotel["lat"], "lon": hotel["lon"], "duration": 0, "fee": 0.0,
        "fee_kind": "shared", "windows": {},
        "values": {h: 0.0 for h in member_ids},
        "category": "base",
        "meta": {"osm_type": hotel["osm_type"], "osm_id": hotel["osm_id"],
                 "synthetic": {"identity": False}},
    })

    total_value = {h: 0.0 for h in member_ids}
    poi_rows = []
    for rec in sample:
        raw = rec["category_raw"]
        cat = CATEGORY_OF_RAW.get(raw, "leisure")
        vals = {}
        for h in member_ids:
            aff = ARCHETYPES[member_arch[h]][cat]
            jit = 0.75 + 0.5 * u01(rec["osm_id"], h, "value", master_seed)
            vals[h] = round(10.0 * aff * jit, 2)
        for h in member_ids:
            total_value[h] += vals[h]
        poi_rows.append((rec, cat, vals))
    normalizers = {h: round(total_value[h], 2) for h in member_ids}

    for k, (rec, cat, vals) in enumerate(poi_rows):
        dur = int(DURATION.get(cat, 45) + 15 * (u01(rec["osm_id"], "dur", master_seed) - 0.5))
        dur = max(20, dur)
        fee = 0.0
        fee_base = FEE_BASE_K.get(cat, 20.0)
        if u01(rec["osm_id"], "feez", master_seed) > 0.15:
            fee = round(fee_base * (0.8 + 0.4 * u01(rec["osm_id"], "fee", master_seed)), 2)
        entry = {
            "id": f"poi_{rec['osm_type']}_{rec['osm_id']}",
            "name": rec["name"], "kind": "poi",
            "lat": rec["lat"], "lon": rec["lon"],
            "duration": dur,
            "fee": fee,
            "fee_kind": "per_person" if fee > 0 else "shared",
            "windows": {str(d): windows_for(cat, d, master_seed, rec["osm_id"])
                        for d in range(1, days + 1)},
            "values": vals,
            # Prereg S2: stop phi = duration x 1.3 kcal/min (amble 2.3 MET code
            # 17151). Multiplicative +/-jitter structure preserved from the
            # superseded (dur/45 abstract units) line; scale changes only.
            "fatigue": round(dur * 1.3 * (1.0 + 0.25 * (u01(rec["osm_id"], "fat", master_seed) - 0.5)), 2),
            "category": cat,
            "meta": {"osm_type": rec["osm_type"], "osm_id": rec["osm_id"],
                     "geom": rec["geom"],
                     "category_raw": rec["category_raw"],
                     "osm_opening_hours": rec["opening_hours"],
                     "osm_fee": rec["fee"], "osm_wheelchair": rec["wheelchair"],
                     "synthetic": {"values": True, "windows": True, "fee_numeric": True,
                                   "capacity": True, "fatigue": True}},
        }
        if u01(rec["osm_id"], "cap", master_seed) < 0.25:
            entry["capacity"] = [2, 4, 8][int(3 * u01(rec["osm_id"], "capv", master_seed))]
        # accessibility policy: wheelchair=no blocks only the designated
        # mobility-limited member (last member); unknown is treated as
        # accessible (documented pilot policy; "unknown" != "inaccessible").
        if rec["wheelchair"] == "no" and party >= 2:
            entry["accessible"] = {member_ids[-1]: False}
        places.append(entry)

    # time-metered example (item 6): with --time-priced, ONE venue (first
    # leisure POI of the sample, else the first POI) becomes a per-minute
    # rental grounded on the TNGo e-bike block (see TNGO_EBIKE_PER_MINUTE_K).
    # Opt-in only: default pilot builds never set the flag, so no committed
    # pilot instance bytes change (record I5 / amendment A4).
    if time_priced:
        tgt = next((p for p in places[1:] if p.get("category") == "leisure"),
                   places[1])
        tgt["fee"] = TNGO_EBIKE_PER_MINUTE_K
        tgt["fee_kind"] = "per_minute"
        tgt["meta"].setdefault("synthetic", {})["fee_numeric"] = False
        tgt["meta"]["time_pricing"] = {
            "fee_kind": "per_minute",
            "party_rule": "fee x q_i once per party (realized dwell never billed)",
            "source": "TNGo e-bike block 35,000 VND/60 min = 583.3 VND/min per rider (tngo.vn)",
            "retrieved": "2026-09-26",
            "freeze": "data/external/tngo_vn_tariff_2026-09-26.txt"}

    # binding-but-not-starving budget: 0.7 x (fees of the cheapest-60% POI set
    # for the whole party + lodging for all nights), rounded
    fees = sorted(p["fee"] * (p["duration"] if p["fee_kind"] == "per_minute"
                              else (party if p["fee_kind"] == "per_person" else 1.0))
                  for p in places[1:])
    take = fees[: max(1, math.ceil(0.6 * len(fees)))]
    lodging = 300.0 * days
    budget = round(0.7 * (sum(take) + lodging), 1)

    fatigue_limit = {m["id"]: FATIGUE_LIMIT[member_arch[m["id"]]] for m in members}

    inst = {
        "schema": "spip-instance/1",
        "id": f"pilot_{label}_n{n}_d{days}_p{party}",
        "provenance": {
            "source_snapshot": snap_path,
            "snapshot_retrieved_at": snapshot.get("retrieved_at"),
            "osm_base_timestamp": snapshot.get("osm_base_timestamp"),
            "master_seed": master_seed,
            "builder": "tools/build_instances.py v1",
            "fields": {"poi_identity/name/coords/category_raw": "real OSM (ODbL)",
                       "base_hotel_identity": "real OSM (ODbL)",
                       "preferences": "synthetic (archetype x hash jitter)",
                       "windows": "synthetic archetypes (OSM opening_hours kept raw in meta)",
                       "fees_numeric": "synthetic (OSM fee tag kept raw in meta)",
                       "capacities": "synthetic", "fatigue": "synthetic",
                       "travel_buckets": "synthetic rush-hour profile"},
            "license": snapshot["license"], "license_url": snapshot["license_url"],
        },
        "config": {
            "days": days,
            "day_start_abs": [DAY1 + 1440 * (d - 1) for d in range(1, days + 1)],
            "day_budget": [DAY_BUDGET] * days,
            "money_budget": budget,
            "k_alternatives": 1, "min_diversity": 0.0,
            "lambda_day": 0.5, "lambda_member": 1.0,
            "cost_weight_money": 0.002, "cost_weight_time": 0.001,
            "travel_mode": "walk",
        },
        "party": {
            "members": [{"id": m["id"], "weight": m["weight"]} for m in members],
            "archetypes": member_arch,
            "normalizers": normalizers,
            "fatigue_limit": fatigue_limit,
        },
        "travel": {
            "modes": {"walk": {"speed_kmh": 4.5, "cost_per_km": 0.0,
                               # Prereg S2: psi^walk = 2.8 kcal/min (3.8 MET walk,
                               # net-above-rest, M = 60). Superseded 0.04.
                               "cost_kind": "flat", "fatigue_per_min": 2.8}},
            "buckets": BUCKETS,
            "matrix": None,
        },
        "places": places,
        "start_base": base_id,
        "lodging_cost": {base_id: 300.0},
        "end_base_fixed": base_id,
    }
    return inst


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--snapshot", default="data/poi_snapshot.json")
    ap.add_argument("--out-dir", default="data/instances")
    ap.add_argument("--seed", type=int, default=20260827)
    ap.add_argument("--sizes", default="20,40,60")
    ap.add_argument("--days", default="1,2")
    ap.add_argument("--parties", default="2,4")
    ap.add_argument("--label", default="hoankiem", help="city label used in instance ids")
    ap.add_argument("--base-osm-id", type=int, default=BASE_OSM_ID,
                    help="pinned lodging base OSM node id (default: pilot pin)")
    ap.add_argument("--time-priced", action="store_true",
                    help="convert one leisure venue to a TNGo-grounded per_minute rental "
                         "(item-6 example; OFF in all default/pilot builds)")
    args = ap.parse_args()

    snap = json.load(open(args.snapshot, encoding="utf-8"))
    os.makedirs(args.out_dir, exist_ok=True)
    rows = []
    for n in [int(x) for x in args.sizes.split(",")]:
        for d in [int(x) for x in args.days.split(",")]:
            for p in [int(x) for x in args.parties.split(",")]:
                inst = build_one(snap, n, d, p, args.seed, args.base_osm_id, args.snapshot, args.label,
                                 time_priced=args.time_priced)
                path = os.path.join(args.out_dir, inst["id"] + ".json")
                with open(path, "w", encoding="utf-8") as fh:
                    json.dump(inst, fh, indent=1, ensure_ascii=False)
                rows.append({"path": path, "id": inst["id"], "n_pois": n,
                             "days": d, "party": p, "money_budget": inst["config"]["money_budget"],
                             "seed": args.seed})
                print("built", inst["id"], "budget", inst["config"]["money_budget"])
    idx = os.path.join(os.path.dirname(args.out_dir) or ".", "instances_index.csv")
    # keep index next to out-dir's parent (data/instances_index.csv)
    with open(idx, "w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(rows[0].keys()))
        w.writeheader()
        w.writerows(rows)
    print(f"wrote {len(rows)} instances; index {idx}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
