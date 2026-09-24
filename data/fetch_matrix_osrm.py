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

# NOTE: requesting ONLY annotations=distance makes the public demo return
# duration-second values inside `distances` (silent!). Asking for both
# annotations returns a correct distances matrix — verified 2026-09-24.
OSRM = ("https://router.project-osrm.org/table/v1/{profile}/{coords}"
        "?annotations=duration,distance")
CHUNK = 90          # public-server politeness: keep n locations per call small
PAUSE = 1.2         # seconds between chunked calls


def table(profile: str, pts: list[tuple[float, float]], src: list[int],
          dst: list[int], annot: str = "duration") -> list[list]:
    qs = ";".join(f"{lo},{la}" for lo, la in pts)
    src_q = ";".join(map(str, src))
    dst_q = ";".join(map(str, dst))
    url = (f"{OSRM.format(profile=profile, coords=qs, annot=annot)}"
           f"&sources={src_q}&destinations={dst_q}")
    req = urllib.request.Request(
        url, headers={"User-Agent": "travel-planner-research/0.1 (OSM deriv.)"})
    with urllib.request.urlopen(req, timeout=180) as r:
        d = json.loads(r.read())
    if d.get("code") != "Ok":
        raise RuntimeError(f"OSRM table failed: {d.get('code')} {d.get('message','')}")
    out = d["durations"] if annot == "duration" else d["distances"]
    # sanity: with both annotations requested, durations are seconds and
    # distances are meters; on sane road pairs km >= min/60 * 1 (avg >= 1 km/h)
    if annot == "distance":
        durs = d["durations"]
        # sanity that catches the silent duration-seconds-in-distances bug:
        # real driving medians land ~25-45 km/h; the bug pins everything to 3.6
        import statistics
        def avg_kmh(dist_m, dur_s):
            return (dist_m / 1000.0) / (dur_s / 3600.0)
        avgs = [avg_kmh(out[r][c], durs[r][c])
                for r in range(len(out)) for c in range(len(out[0]))
                if out[r][c] is not None and durs[r][c]]
        if avgs and statistics.median(avgs) < 15.0:
            raise RuntimeError(
                f"OSRM distances suspicious (median avg {statistics.median(avgs):.1f} km/h) "
                "— likely duration-shaped values; aborting")
    return out


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--instance", required=True)
    ap.add_argument("--osrm-profile", default="driving")
    ap.add_argument("--mode", default="car", help="instance travel mode name")
    ap.add_argument("--annot", choices=["duration", "distance"], default="duration")
    args = ap.parse_args()

    inst = json.load(open(args.instance))
    places = inst["places"]
    ids = [p["id"] for p in places]
    pts = [(p["lon"], p["lat"]) for p in places]
    n = len(pts)
    print(f"n={n} places; chunked {CHUNK}×{n} columns per source block")

    matrix: dict = {}
    unreachable = 0
    scale = 60.0 if args.annot == "duration" else 1000.0  # -> minutes or km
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
                         [remap[i] for i in src], [remap[j] for j in dst],
                         annot=args.annot)
            cols = [remap[j] for j in dst]  # column k of durs == dst[k]
            for r, i in enumerate(src):
                row = durs[r]
                for k, j in enumerate(dst):
                    v = row[k]
                    if v is None:
                        unreachable += 1
                        continue
                    if i != j:
                        matrix[f"{ids[i]}|{ids[j]}"] = round(v / scale, 1)
            time.sleep(PAUSE)
        print(f"  block {s0}-{src[-1]}: {len(matrix)} pairs so far")

    travel = inst.setdefault("travel", {})
    key = "matrix" if args.annot == "duration" else "matrix_km"
    nested = travel.get(key)
    if not isinstance(nested, dict) or not any(isinstance(v, dict) for v in nested.values()):
        nested = {}
    nested[args.mode] = matrix
    travel[key] = nested
    prov = inst.setdefault("provenance", {}).setdefault("fields", {})
    prov[f"travel_{key}_{args.mode}"] = (
        f"real OSRM ({args.osrm_profile}) durations over OSM data (ODbL), "
        f"retrieved from router.project-osrm.org; unreachable pairs omitted "
        f"({unreachable}), haversine fallback applies to them")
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
