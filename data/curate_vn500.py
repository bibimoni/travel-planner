#!/usr/bin/env python3
"""Curate the national Vietnam snapshot down to ~500 high-value POIs.

Input : data/raw/overpass_vnnational_latest.json (raw Overpass elements,
        fetched verbatim by data/fetch_overpass.py --wide --tag vnnational)
Output: data/datasets/vn500/places.json  (curated list, one record per POI,
        with destination + province labels used for quota allocation)
        data/datasets/vn500/hotels.json  (accommodation candidates kept raw,
        for the later multi-base discussion — nothing is decided here)

Curation policy (all decisions are data-proxied or openly editorial):
  - quota per destination bucket ~ tourist attractiveness (editorial weights,
    listed below); every bucket hard-bounded by what the raw data contains.
  - within a bucket: prefer elements with a `wikidata`/`wikipedia` tag
    (recognized-ness proxy), then OSM tag-kind priority, i.e.
    attraction > museum > archaeological_site > monument > viewpoint > ...
  - never fabricate: shortfalls are logged, not padded.

Confirmation points only -- nothing here invents coordinates or facts.
"""
from __future__ import annotations

import json
import math
import os
from collections import Counter

RAW = "data/raw/overpass_vnnational_latest.json"
OUT = "data/datasets/vn500"

# (destination, province, lat, lon, radius_km, target_quota)
DESTINATIONS = [
    ("Hanoi (core)",         "Hanoi",        21.028, 105.852, 12, 55),
    ("Ho Chi Minh City",     "HCMC",         10.780, 106.700, 14, 55),
    ("Da Nang",              "Da Nang",      16.054, 108.217, 14, 32),
    ("Hue",                  "Thua Thien Hue",16.467, 107.590, 12, 30),
    ("Nha Trang",            "Khanh Hoa",    12.245, 109.190, 14, 28),
    ("Hoi An",               "Quang Nam",    15.880, 108.338, 10, 22),
    ("Ninh Binh (Trang An)", "Ninh Binh",    20.253, 105.975, 16, 22),
    ("Ha Long",              "Quang Ninh",   20.971, 107.055, 18, 22),
    ("Da Lat",               "Lam Dong",     11.940, 108.437, 12, 22),
    ("Phu Quoc",             "Kien Giang",   10.227, 103.957, 20, 18),
    ("Sapa",                 "Lao Cai",      22.336, 103.844, 16, 16),
    ("Phan Thiet / Mui Ne",  "Binh Thuan",   10.946, 108.251, 14, 12),
    ("Can Tho",              "Can Tho",      10.034, 105.783, 12, 12),
    ("Hai Phong",            "Hai Phong",    20.865, 106.683, 12, 12),
    ("Phong Nha-Ke Bang",    "Quang Binh",   17.590, 106.286, 25, 12),
    ("Quy Nhon",             "Binh Dinh",    13.776, 109.224, 14, 10),
    ("Vung Tau",             "Ba Ria-Vung Tau",10.350, 107.075, 12, 10),
    ("Con Dao",              "Ba Ria-Vung Tau", 8.690, 106.610, 12, 10),
    ("Ha Giang (loop)",      "Ha Giang",     22.823, 104.983, 22, 10),
    ("Cao Bang (Ban Gioc)",  "Cao Bang",     22.665, 106.260, 30, 10),
    ("Pleiku / Kon Tum",     "Gia Lai/Kon Tum", 14.000, 108.000, 40, 10),
    ("Buon Ma Thuot",        "Dak Lak",      12.680, 108.037, 16, 10),
    ("Mai Chau / Pu Luong",  "Hoa Binh",     20.667, 105.083, 25, 8),
    ("Son La / Moc Chau",    "Son La",       21.327, 103.914, 25, 8),
    ("Dien Bien Phu",        "Dien Bien",    21.386, 103.016, 14, 8),
    ("DMZ / Dong Ha",        "Quang Tri",    16.820, 107.100, 25, 8),
    ("My Tho / Ben Tre",     "Mekong delta", 10.360, 106.360, 25, 8),
    ("Chau Doc",             "An Giang",     10.700, 105.117, 16, 8),
    ("Nam Dinh / Ninh Binh town", "Nam Dinh",20.420, 106.170, 20, 8),
    ("Ca Mau (cape)",        "Ca Mau",        9.177, 105.150, 25, 8),
]

# tag-kind priority inside a bucket (lower = stronger recognized signal)
KIND_PRIORITY = [
    ("tourism", "attraction"), ("tourism", "museum"),
    ("historic", "archaeological_site"), ("historic", "monument"),
    ("tourism", "viewpoint"), ("historic", "memorial"),
    ("tourism", "gallery"), ("tourism", "artwork"),
    ("amenity", "arts_centre"), ("amenity", "theatre"),
    ("amenity", "place_of_worship"), ("leisure", "park"), ("leisure", "garden"),
    ("amenity", "restaurant"), ("amenity", "cafe"), ("amenity", "bar"),
    ("amenity", "nightclub"), ("historic", "castle"), ("historic", "ruins"),
]
PRIORITY = {kv: i for i, kv in enumerate(KIND_PRIORITY)}

# model categories (must match tools/build_instances.py conventions)
CATEGORY = {("tourism", "attraction"): "culture", ("tourism", "museum"): "history",
            ("tourism", "gallery"): "art", ("tourism", "artwork"): "art",
            ("tourism", "viewpoint"): "view",
            ("historic", "monument"): "history", ("historic", "memorial"): "history",
            ("historic", "archaeological_site"): "history",
            ("historic", "castle"): "history", ("historic", "ruins"): "history",
            ("amenity", "theatre"): "culture", ("amenity", "arts_centre"): "art",
            ("amenity", "place_of_worship"): "culture",
            ("leisure", "park"): "leisure", ("leisure", "garden"): "leisure",
            ("amenity", "restaurant"): "leisure", ("amenity", "cafe"): "leisure",
            ("amenity", "bar"): "leisure", ("amenity", "nightclub"): "leisure"}

SKIP_ACCOMMODATION = {"hotel", "guest_house", "hostel", "motel", "apartment",
                      "camp_site", "resort", "alpine_hut", "chalet"}


def haversine_km(lat1: float, lon1: float, lat2: float, lon2: float) -> float:
    r = 6371.0
    p1, p2 = math.radians(lat1), math.radians(lat2)
    dp = math.radians(lat2 - lat1)
    dl = math.radians(lon2 - lon1)
    a = math.sin(dp / 2) ** 2 + math.cos(p1) * math.cos(p2) * math.sin(dl / 2) ** 2
    return 2 * r * math.asin(math.sqrt(a))


def tag_kind(tags: dict) -> tuple:
    for k in ("tourism", "historic", "amenity", "leisure"):
        v = tags.get(k)
        if v and v != "yes":
            return (k, v)
    return ("", "")


def main() -> int:
    if not os.path.exists(RAW):
        print(f"missing {RAW} — run data/fetch_overpass.py first")
        return 1
    elements = json.load(open(RAW)).get("elements", [])
    print(f"raw elements: {len(elements)}")

    all_pois, hotels = [], []
    seen = set()
    for el in elements:
        tags = el.get("tags") or {}
        name = tags.get("name") or tags.get("name:en") or tags.get("name:vi")
        lat = el.get("lat", (el.get("center") or {}).get("lat"))
        lon = el.get("lon", (el.get("center") or {}).get("lon"))
        if not (name and lat and lon):
            continue
        kind = tag_kind(tags)
        if kind[1] in SKIP_ACCOMMODATION or tags.get("tourism") == "information":
            if kind[1] in SKIP_ACCOMMODATION:
                hotels.append({"osm_id": f"{el['type']}/{el['id']}", "name": name,
                               "lat": lat, "lon": lon,
                               "stars": tags.get("stars") or "", "kind": kind[1]})
            continue
        cat = CATEGORY.get(kind)
        if not cat:
            continue
        key = (name.strip().lower(), round(lat, 5), round(lon, 5))
        if key in seen:
            continue
        seen.add(key)
        all_pois.append({
            "osm_id": f"{el['type']}/{el['id']}", "name": name, "lat": lat, "lon": lon,
            "category": cat, "kind": kind[1],
            "wikidata": tags.get("wikidata") or "", "wikipedia": tags.get("wikipedia") or "",
            "website": tags.get("website") or tags.get("contact:website") or "",
        })
    print(f"named POIs: {len(all_pois)} | accommodation kept raw: {len(hotels)}")

    # priority inside a destination: recognized-ness proxy (wikidata/wikipedia)
    # then tag-kind priority; kind values are namespace-unique in this pipeline
    kind_rank = {v: i for i, (_, v) in enumerate(KIND_PRIORITY)}
    priority_key = lambda p: (
        0 if p["wikidata"] else (1 if p["wikipedia"] else 2),
        kind_rank.get(p["kind"], 99),
        len(p["name"]))

    CULTURE_CAP = 0.55  # national fetch is temple/monument-heavy (81% culture);
    # cap per-destination culture share so every archetype has targets (openly editorial)
    selected, shortfalls = [], []
    for dest, prov, dlat, dlon, rad, quota in DESTINATIONS:
        cand = [p for p in all_pois
                if haversine_km(p["lat"], p["lon"], dlat, dlon) <= rad]
        cand.sort(key=priority_key)
        cap = math.ceil(quota * CULTURE_CAP)
        cult, other = [p for p in cand if p["category"] == "culture"][:cap], \
                      [p for p in cand if p["category"] != "culture"]
        take = (cult + other)[:quota]
        for p in take:
            p["destination"] = dest
            p["province"] = prov
        if len(take) < quota:
            shortfalls.append((dest, quota - len(take), len(cand)))
        selected.extend(take)
    # de-dup across overlapping radii
    sel, seen2 = [], set()
    for p in selected:
        if p["osm_id"] in seen2:
            continue
        seen2.add(p["osm_id"])
        sel.append(p)
    print(f"selected: {len(sel)} (target ~500); category mix: "
          f"{dict(Counter(p['category'] for p in sel))}")
    if shortfalls:
        print("shortfalls (destination, missing, available):", shortfalls)

    os.makedirs(OUT, exist_ok=True)
    with open(f"{OUT}/places.json", "w", encoding="utf-8") as fh:
        json.dump(sel, fh, ensure_ascii=False, indent=1)
    with open(f"{OUT}/hotels.json", "w", encoding="utf-8") as fh:
        json.dump(hotels, fh, ensure_ascii=False, indent=1)
    print(f"wrote {OUT}/places.json ({len(sel)}) and hotels.json ({len(hotels)})")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
