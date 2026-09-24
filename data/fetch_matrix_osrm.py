#!/usr/bin/env python3
"""Bake real road-network travel times into an instance's travel.matrix.

Source: public OSRM demo server (router.project-osrm.org), which routes over
OpenStreetMap data — durations/distance derive from ODbL OSM data, so results
are committable, unlike Google Maps Platform output (GMP ToS §3.2.3 forbids
caching/bulk-downloading distance-matrix results).

Writes nested per-mode base minutes: travel.matrix = {"car": {"pid|pid": min}}
(only the mode queried). Missing/unreachable pairs (islands off the road
network) are omitted — the evaluator's haversine fallback covers them, and
this is labelled in provenance.

Usage: python3 data/fetch_matrix_osrm.py --instance data/instances/XXX.json \
          --osrm-profile driving --mode car

Reproducing without the public demo (recommended for reruns):
  curl -LO https://download.geofabrik.de/asia/vietnam-latest.osm.pbf
  osrm-extract -p /path/to/profiles/car.lua vietnam-latest.osm.pbf
  osrm-contract vietnam-latest.osmch  (CH)  &&  osrm-routed --algorithm=ch vietnam-latest.osmch
  then set OSRM=http://localhost:5000/table/v1/{profile}/{coords}?annotations=duration
"""
from __future__ import annotations

import argparse
import json
import time
import urllib.request

OSRM = "https://router.project-osrm.org/table/v1/{profile}/{coords}?annotations=duration"
CHUNK = 90          # public-server politeness: keep n locations per call small
PAUSE = 1.2         # seconds between chunked calls


def table(profile: str, pts: list[tuple[float, float]], src: list[int],
          dst: list[int]) -> list[list]:
    qs = ";".join(f"{lo},{la}" for lo, la in pts)
    src_q = ";".join(map(str, src))
    dst_q = ";".join(map(str, dst))
    url = (f"{OSRM.format(profile=profile, coords=qs)}"
           f"&sources={src_q}&destinations={dst_q}")
    req = urllib.request.Request(
        url, headers={"User-Agent": "travel-planner-research/0.1 (OSM deriv.)"})
    with urllib.request.urlopen(req, timeout=180) as r:
        d = json.loads(r.read())
    if d.get("code") != "Ok":
        raise RuntimeError(f"OSRM table failed: {d.get('code')} {d.get('message','')}")
    return d["durations"]  # seconds; None where unreachable


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--instance", required=True)
    ap.add_argument("--osrm-profile", default="driving")
    ap.add_argument("--mode", default="car", help="instance travel mode name")
    args = ap.parse_args()

    inst = json.load(open(args.instance))
    places = inst["places"]
    ids = [p["id"] for p in places]
    pts = [(p["lon"], p["lat"]) for p in places]
    n = len(pts)
    print(f"n={n} places; chunked {CHUNK}×{n} columns per source block")

    matrix: dict = {}
    unreachable = 0
    # double chunking: public server caps URL length (414), so each call only
    # carries the coordinates of the involved sources+destinations
    for s0 in range(0, n, CHUNK):
        src = list(range(s0, min(s0 + CHUNK, n)))
        for d0 in range(0, n, CHUNK):
            dst = list(range(d0, min(d0 + CHUNK, n)))
            used = src + [j for j in dst if j not in set(src)]
            remap = {g: k for k, g in enumerate(used)}
            sub = [pts[g] for g in used]
            durs = table(args.osrm_profile, sub,
                         [remap[i] for i in src], [remap[j] for j in dst])
            cols = [remap[j] for j in dst]  # column k of durs == dst[k]
            for r, i in enumerate(src):
                row = durs[r]
                for k, j in enumerate(dst):
                    v = row[k]
                    if v is None:
                        unreachable += 1
                        continue
                    if i != j:
                        matrix[f"{ids[i]}|{ids[j]}"] = round(v / 60.0, 1)
            time.sleep(PAUSE)
        print(f"  block {s0}-{src[-1]}: {len(matrix)} pairs so far")

    travel = inst.setdefault("travel", {})
    nested = travel.get("matrix") if isinstance(travel.get("matrix"), dict) else None
    if nested and any(isinstance(v, dict) for v in nested.values()):
        nested[args.mode] = matrix
    elif travel.get("matrix"):
        travel["matrix"] = {args.mode: matrix, "_flat_migrated": travel["matrix"]}
    else:
        travel["matrix"] = {args.mode: matrix}
    prov = inst.setdefault("provenance", {}).setdefault("fields", {})
    prov["travel_matrix_" + args.mode] = (
        f"real OSRM ({args.osrm_profile}) durations over OSM data (ODbL), "
        f"retrieved from router.project-osrm.org; unreachable island pairs "
        f"omitted ({unreachable}), haversine fallback applies to them")
    from datetime import datetime, timezone
    inst["provenance"]["matrix_retrieved_at"] = \
        datetime.now(timezone.utc).isoformat(timespec="seconds")
    with open(args.instance, "w", encoding="utf-8") as fh:
        json.dump(inst, fh, ensure_ascii=False)
    print(f"done: {len(matrix)} {args.mode} pairs, {unreachable} unreachable"
          f" → {args.instance}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
