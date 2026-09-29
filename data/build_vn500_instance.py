#!/usr/bin/env python3
"""Build a solvable SPIP instance from the curated national dataset.

Input : data/datasets/vn500/places.json  (real OSM selection, ODbL)
        data/datasets/vn500/hotels.json  (raw accommodation candidates)
Output: data/instances/pilot_vietnam_n<len(places)>_d10_p4.json (n=502 today)

Bases: one hotel per destination cluster (30 destinations, real OSM
`hotels.json` candidates, nearest named hotel to the cluster centroid).
The Hanoi base stays the pinned start; the end base is free, so the solver
must schedule travel days between regions. National distances are real; the
default mode ships as `car` so inter-province hauls are survivable for
demos.

Synthetic fields (values/windows/fees/fatigue) follow the repo's archetype
recipe exactly and are labeled in provenance.fields.
"""
from __future__ import annotations

import json
import math
import sys

sys.path.insert(0, ".")
from tools.build_instances import (ARCHETYPES, BUCKETS, DAY1, DAY_BUDGET,
                                   DURATION, FATIGUE_LIMIT, FEE_BASE_K,
                                   u01, windows_for)

PLACES = "data/datasets/vn500/places.json"
HOTELS = "data/datasets/vn500/hotels.json"
# Output path is derived from inst["id"] in main() (n == len(rows); the curated
# set has 502 POIs). The historical hardcoded n500 name was renamed by hand.
OUT_DIR = "data/instances"
SEED = 20260923
DAYS = 10
PARTY = 4

GRABCAR_HN = {"speed_kmh": 25.0, "cost_per_km": 25.14 + 11.0,
              "fixed_cost": 15.66, "cost_kind": "flat",
              # Prereg R3 energy (ψ^riding = 1.0 kcal/min, 2.0 MET code passthrough
              # of sedentary ride); superseded abstract value was 0.01.
              "fatigue_per_min": 1.0}


def hav_km(a, b, c, d):
    r = 6371.0
    p1, p2 = math.radians(a), math.radians(c)
    dp, dl = math.radians(c - a), math.radians(d - b)
    x = math.sin(dp / 2) ** 2 + math.cos(p1) * math.cos(p2) * math.sin(dl / 2) ** 2
    return 2 * r * math.asin(math.sqrt(x))


def main() -> int:
    curated = json.load(open(PLACES))
    hotels = json.load(open(HOTELS))
    named = [h for h in hotels if h.get("name")]
    base = min(named, key=lambda h: hav_km(h["lat"], h["lon"], 21.028, 105.852))

    # one lodging base per destination cluster: nearest named hotel to the
    # cluster centroid (clusters keyed by curated `destination` label)
    import collections
    cent = collections.defaultdict(lambda: [0.0, 0.0, 0])
    for rec in curated:
        c = cent[rec["destination"]]
        c[0] += rec["lat"]; c[1] += rec["lon"]; c[2] += 1
    dest_bases = []
    for dest, (la, lo, n) in sorted(cent.items()):
        best = min(named, key=lambda h: hav_km(h["lat"], h["lon"], la / n, lo / n))
        dest_bases.append((dest, best))
    # dedupe (same hotel picked for two clusters) and keep Hanoi base first
    seen, bases = set(), [base]
    for dest, h in dest_bases:
        if h["osm_id"] not in seen and h["osm_id"] != base["osm_id"]:
            bases.append(h); seen.add(h["osm_id"])

    arch = list(ARCHETYPES)
    members = [{"id": f"h{j+1}", "weight": round(1.0 / PARTY, 6),
                "archetype": arch[j % len(arch)]} for j in range(PARTY)]
    mids = [m["id"] for m in members]
    m_arch = {m["id"]: m["archetype"] for m in members}

    def base_entry(h):
        return {"id": "base_" + h["osm_id"].split("/")[-1],
                "name": h["name"] + " (base)", "kind": "base", "lat": h["lat"],
                "lon": h["lon"], "duration": 0, "fee": 0.0, "fee_kind": "shared",
                "windows": {}, "values": {m: 0.0 for m in mids}, "category": "base",
                "meta": {"osm_type": h["osm_id"].split("/")[0],
                         "osm_id": int(h["osm_id"].split("/")[-1]),
                         "synthetic": {"identity": False}}}
    places = [base_entry(b) for b in bases]

    total = {h: 0.0 for h in mids}
    rows = []
    for rec in curated:
        cat = rec["category"]
        oid = rec["osm_id"].split("/")[-1]
        vals = {}
        for h in mids:
            aff = ARCHETYPES[m_arch[h]][cat]
            jit = 0.75 + 0.5 * u01(oid, h, "value", SEED)
            vals[h] = round(10.0 * aff * jit, 2)
        for h in mids:
            total[h] += vals[h]
        rows.append((rec, cat, vals))
    normalizers = {h: round(total[h], 2) for h in mids}

    for rec, cat, vals in rows:
        otype, oid = rec["osm_id"].split("/")
        dur = max(20, int(DURATION.get(cat, 45) + 15 * (u01(oid, "dur", SEED) - 0.5)))
        fee = 0.0
        if u01(oid, "feez", SEED) > 0.15:
            fee = round(FEE_BASE_K.get(cat, 20.0) * (0.8 + 0.4 * u01(oid, "fee", SEED)), 2)
        entry = {
            "id": f"poi_{otype}_{oid}", "name": rec["name"], "kind": "poi",
            "lat": rec["lat"], "lon": rec["lon"], "duration": dur, "fee": fee,
            "fee_kind": "per_person" if fee > 0 else "shared",
            "windows": {str(d): windows_for(cat, d, SEED, oid)
                        for d in range(1, DAYS + 1)},
            "values": vals,
            # Prereg S2: stop phi = duration x 1.3 kcal/min (amble 2.3 MET code
            # 17151). Multiplicative +/-jitter structure preserved from the
            # superseded (dur/45 abstract units) line; scale changes only.
            "fatigue": round(dur * 1.3 * (1.0 + 0.25 * (u01(oid, "fat", SEED) - 0.5)), 2),
            "category": cat,
            "meta": {"osm_type": otype, "osm_id": int(oid), "geom": "point",
                     "category_raw": rec["kind"],
                     "destination": rec["destination"], "province": rec["province"],
                     "wikidata": rec["wikidata"], "wikipedia": rec["wikipedia"],
                     "synthetic": {"values": True, "windows": True,
                                   "fee_numeric": True, "capacity": True,
                                   "fatigue": True, "category": False,
                                   "destination_label": True}},
        }
        if u01(oid, "cap", SEED) < 0.25:
            entry["capacity"] = [2, 4, 8][int(3 * u01(oid, "capv", SEED))]
        places.append(entry)

    fees = sorted(p["fee"] * (PARTY if p["fee_kind"] == "per_person" else 1.0)
                  for p in places if p["kind"] == "poi")
    take = fees[: max(1, math.ceil(0.6 * len(fees)))]
    # 0.7 x (typical fees + lodging) recipe, PLUS one explicit car haul
    # allowance so multi-region tours are feasible: 150 km x 36.14/km x 2
    # (out + back) x DAYS budgeted legs is far over; ~540 km once (Hanoi
    # round-trip to Ninh Binh) is the sized grand-tour hop.
    budget = round(0.7 * (sum(take) + 300.0 * DAYS), 1) + 19500.0
    fatigue = {m["id"]: FATIGUE_LIMIT[m_arch[m["id"]]] for m in members}

    inst = {
        "schema": "spip-instance/1",
        "id": f"pilot_vietnam_n{len(rows)}_d{DAYS}_p{PARTY}",
        "provenance": {
            "source_dataset": "data/datasets/vn500 (curate_vn500.py over "
                              "data/raw/overpass_vnnational_20260923T175255Z.json)",
            "master_seed": SEED,
            "builder": "data/build_vn500_instance.py v1",
            "stepping_stone": "multi-base national tour: one real hotel per "
                              f"destination cluster ({len(bases)} bases), pinned "
                              "Hanoi start, free end base — travel days between "
                              "regions are the solver's job (F2 chaining)",
            "fields": {"poi identity/name/coords/category/destination": "real OSM (ODbL)",
                       "prefs": "synthetic (archetype x hash jitter)",
                       "windows": "synthetic recipe; real OSM non-standard hours "
                                  "not yet turned into date-aware windows (TODO #4)",
                       "fees_numeric": "synthetic recipe",
                       "car_rates": "GrabCar Hanoi reference (Apr 2025), labeled"},
            "license": "OpenStreetMap data (c) OSM contributors, ODbL 1.0",
            "license_url": "https://opendatacommons.org/licenses/odbl/1-0/",
        },
        "config": {
            "days": DAYS,
            "day_start_abs": [DAY1 + 1440 * (d - 1) for d in range(1, DAYS + 1)],
            "day_budget": [DAY_BUDGET] * DAYS,
            "money_budget": budget,
            "k_alternatives": 1, "min_diversity": 0.0,
            "lambda_day": 0.5, "lambda_member": 1.0,
            "cost_weight_money": 0.002, "cost_weight_time": 0.001,
            "travel_mode": "walk",  # hub default: route-independent money (E10/M11
                                    # guard in tests); switch to car via viz override
        },
        "party": {"members": [{"id": m["id"], "weight": m["weight"]} for m in members],
                  "archetypes": m_arch, "normalizers": normalizers,
                  "fatigue_limit": fatigue},
        "travel": {"modes": {
                       "walk": {"speed_kmh": 4.5, "cost_per_km": 0.0,
                                # Prereg S2: psi^walk = 2.8 kcal/min (3.8 MET walk,
                                # net-above-rest, M = 60). Superseded 0.04.
                                "cost_kind": "flat", "fatigue_per_min": 2.8},
                       "car": GRABCAR_HN},
                   "buckets": BUCKETS, "matrix": None},
        "places": places,
        "start_base": places[0]["id"],
        "lodging_cost": {p["id"]: 300.0 for p in places if p["kind"] == "base"},
        "end_base_fixed": None,
    }
    out = f"{OUT_DIR}/{inst['id']}.json"
    with open(out, "w", encoding="utf-8") as fh:
        json.dump(inst, fh, ensure_ascii=False, indent=1)
    print(f"wrote {out}: n={len(rows)} d={DAYS} p={PARTY} base={base['name']}"
          f" budget={budget} kVND")
    print("NOTE: travel.matrix/matrix_km are baked separately by "
          "data/fetch_matrix_osrm.py (--annot duration, then --annot distance)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
