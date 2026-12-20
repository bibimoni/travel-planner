#!/usr/bin/env python3
"""Build the disclosed synthetic n=80 stress instances from the n=60 pilot files."""
from __future__ import annotations

import copy
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent
PILOT = ROOT / "pilot"
OUT = ROOT / "large80"
OUT.mkdir(exist_ok=True)

SOURCES = [
    ("d1_p2", "pilot_hoankiem_n60_d1_p2.json"),
    ("d1_p4", "pilot_hoankiem_n60_d1_p4.json"),
    ("d2_p2", "pilot_hoankiem_n60_d2_p2.json"),
    ("d2_p4", "pilot_hoankiem_n60_d2_p4.json"),
]

for suffix, source_name in SOURCES:
    source = json.loads((PILOT / source_name).read_text())
    data = copy.deepcopy(source)
    base = [p for p in data["places"] if p["kind"] == "base"]
    pois = [p for p in data["places"] if p["kind"] == "poi"]
    assert len(pois) == 60, (source_name, len(pois))

    added = []
    for k in range(20):
        original = copy.deepcopy(pois[(k * 3) % len(pois)])
        original["id"] = f"synthetic_large80_poi_{k + 1:02d}"
        original["name"] = original["name"] + f" (synthetic extension {k + 1})"
        original["lat"] = round(original["lat"] + 0.00035 * ((k % 5) - 2), 7)
        original["lon"] = round(original["lon"] + 0.00035 * ((k // 5) - 1.5), 7)
        original["meta"] = {
            "synthetic_extension": True,
            "source_place_id": pois[(k * 3) % len(pois)]["id"],
            "source_osm_id": pois[(k * 3) % len(pois)].get("meta", {}).get("osm_id"),
        }
        added.append(original)

    data["id"] = f"large80_hoankiem_n80_{suffix}"
    data["places"] = base + pois + added
    data["provenance"]["extension"] = {
        "type": "synthetic-larger-stress-instance",
        "derived_from": source_name,
        "added_pois": 20,
        "method": "copy every third pilot POI with deterministic 0.00035-degree coordinate offsets; retain values, windows, fees, fatigue and capacity",
        "note": "the added 20 POIs are synthetic and are not part of the original OSM pilot snapshot",
    }
    out = OUT / f"large80_hoankiem_n80_{suffix}.json"
    out.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n")
    print(out, len([p for p in data["places"] if p["kind"] == "poi"]))
