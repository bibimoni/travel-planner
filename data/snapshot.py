#!/usr/bin/env python3
"""Curate data/raw/overpass_*_latest.json into data/poi_snapshot.json.

Keeps every NAMED element (drops unnamed, count recorded); dedupes by
(osm_type, osm_id); ways use their Overpass 'center' geometry. Records are
real OSM fields only; everything experimental (values/windows/fees-as-numbers/
capacities/fatigue) is synthesized later by tools/build_instances.py and is
labeled synthetic there.
"""

from __future__ import annotations

import json
import sys
from collections import Counter

RAW = "data/raw/overpass_hoankiem_latest.json"
OUT = "data/poi_snapshot.json"

CANDIDATE_TAGS = ("tourism", "historic", "amenity", "leisure")


def category_raw(tags: dict) -> str:
    for k in CANDIDATE_TAGS:
        if k in tags:
            return f"{k}={tags[k]}"
    return "unknown"


def main() -> int:
    import argparse
    ap = argparse.ArgumentParser()
    ap.add_argument("--input", default=RAW)
    ap.add_argument("--out", default=OUT)
    ap.add_argument("--meta", default="data/raw/overpass_hoankiem_fetch_meta.json")
    ap.add_argument("--bbox", default="21.0195,105.8410,21.0395,105.8615")
    args = ap.parse_args()
    raw = json.load(open(args.input, encoding="utf-8"))
    elements = raw.get("elements", [])
    seen = set()
    pois, hotels = [], []
    dropped_unnamed = 0
    for el in elements:
        key = (el["type"], el["id"])
        if key in seen:
            continue
        seen.add(key)
        tags = el.get("tags", {})
        name = tags.get("name") or tags.get("name:en") or tags.get("alt_name")
        if not name:
            dropped_unnamed += 1
            continue
        if el["type"] == "node":
            lat, lon, geom = el.get("lat"), el.get("lon"), "node"
        else:
            c = el.get("center") or {}
            lat, lon, geom = c.get("lat"), c.get("lon"), "center"
        if lat is None or lon is None:
            dropped_unnamed += 1
            continue
        rec = {
            "osm_type": el["type"],
            "osm_id": el["id"],
            "name": name,
            "lat": lat, "lon": lon,
            "category_raw": category_raw(tags),
            "opening_hours": tags.get("opening_hours"),
            "fee": tags.get("fee"), "charge": tags.get("charge"),
            "wheelchair": tags.get("wheelchair"),
            "website": tags.get("website"), "phone": tags.get("phone"),
            "real": True, "geom": geom,
        }
        if tags.get("tourism") == "hotel":
            hotels.append(rec)
        else:
            pois.append(rec)
    # hotels: persist ALL named records, deterministically sorted so the file
    # no longer depends on Overpass response order. pois stay in response
    # order: tools/build_instances.py samples pois positionally.
    hotels.sort(key=lambda h: (h["osm_type"], h["osm_id"]))
    fetch_meta = {}
    try:
        fetch_meta = json.load(open(args.meta, encoding="utf-8"))
    except OSError:
        pass
    snap = {
        "retrieved_at": fetch_meta.get("retrieved_at_utc"),
        "endpoint": fetch_meta.get("endpoint", "https://overpass-api.de/api/interpreter"),
        "bbox": args.bbox,
        "source_query_file": "data/fetch_overpass.py (QUERY or WIDE_QUERY constant)",
        "license": "OpenStreetMap data (c) OpenStreetMap contributors, ODbL 1.0",
        "license_url": "https://opendatacommons.org/licenses/odbl/1-0/",
        "named_pois": len(pois),
        "named_hotels": len(hotels),
        "hotel_records_stored": f"all {len(hotels)} named hotels, sorted by (osm_type, osm_id)",
        "dropped_unnamed": dropped_unnamed,
        "category_histogram": dict(Counter(p["category_raw"] for p in pois)),
        "opening_hours_coverage": sum(1 for p in pois if p["opening_hours"]) / max(1, len(pois)),
        "wheelchair_coverage": sum(1 for p in pois if p["wheelchair"]) / max(1, len(pois)),
        "pois": pois,
        "hotels": hotels,
    }
    osm3 = raw.get("osm3s")
    if isinstance(osm3, dict) and osm3.get("timestamp_osm_base"):
        snap["osm_base_timestamp"] = osm3["timestamp_osm_base"]
    with open(args.out, "w", encoding="utf-8") as fh:
        json.dump(snap, fh, indent=1, ensure_ascii=False)
    print(json.dumps({k: snap[k] for k in
                      ("named_pois", "named_hotels", "dropped_unnamed",
                       "opening_hours_coverage", "wheelchair_coverage")}, indent=1))
    print("categories:", json.dumps(snap["category_histogram"], indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
