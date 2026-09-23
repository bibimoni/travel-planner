#!/usr/bin/env python3
"""Fetch the pilot POI snapshot from OpenStreetMap via the Overpass API.

Writes the raw response verbatim to data/raw/overpass_hoankiem_<UTC>.json and
data/raw/overpass_hoankiem_latest.json, and prints endpoint, HTTP status,
byte/element counts, and the UTC retrieval timestamp. Never fabricates data:
if all endpoints fail the script exits nonzero.

License of fetched data: OpenStreetMap data (c) OpenStreetMap contributors,
ODbL 1.0 (https://opendatacommons.org/licenses/odbl/1-0/). Attribution and
share-alike obligations apply to derived datasets; see data/PROVENANCE.md.
"""

from __future__ import annotations

import argparse
import json
import sys
import urllib.parse
import urllib.request
from datetime import datetime, timezone

# Hoan Kiem district, Hanoi: south, west, north, east
BBOX = "21.0195,105.8410,21.0395,105.8615"

QUERY = f"""[out:json][timeout:60];
(
  node["tourism"~"^(attraction|museum|gallery|viewpoint|artwork)$"]({BBOX});
  way["tourism"~"^(attraction|museum|gallery|viewpoint|artwork)$"]({BBOX});
  node["historic"~"^(monument|memorial|archaeological_site)$"]({BBOX});
  way["historic"~"^(monument|memorial|archaeological_site)$"]({BBOX});
  node["amenity"="theatre"]({BBOX});
  way["amenity"="theatre"]({BBOX});
  node["tourism"="hotel"]({BBOX});
  way["tourism"="hotel"]({BBOX});
);
out center tags;"""

ENDPOINTS = [
    "https://overpass-api.de/api/interpreter",
    "https://overpass.private.coffee/api/interpreter",
]

# --wide: central-area broad POI set (tourism/historic/dining/worship/parks).
# Default bbox = central Hanoi; override with --bbox "S,W,N,E" for other cities.
BBOX_WIDE = "21.0000,105.8000,21.0480,105.8900"


def wide_query(bbox: str) -> str:
    return f"""[out:json][timeout:180];
(
  node["tourism"]({bbox});
  way["tourism"]({bbox});
  node["historic"]({bbox});
  way["historic"]({bbox});
  node["amenity"~"^(theatre|restaurant|cafe|bar|place_of_worship|arts_centre|nightclub)$"]({bbox});
  way["amenity"~"^(theatre|restaurant|cafe|bar|place_of_worship|arts_centre|nightclub)$"]({bbox});
  node["leisure"~"^(park|garden)$"]({bbox});
  way["leisure"~"^(park|garden)$"]({bbox});
);
out center tags;"""

USER_AGENT = "travel-planner-methods-paper/0.1 (research pilot; contact: repo)"


def fetch(endpoint: str, query: str, timeout: float) -> tuple[int, bytes]:
    data = urllib.parse.urlencode({"data": query}).encode()
    req = urllib.request.Request(
        endpoint + "?" + urllib.parse.urlencode({"data": query}),
        headers={"User-Agent": USER_AGENT}, method="GET")
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return resp.status, resp.read()


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--timeout", type=float, default=90.0)
    ap.add_argument("--wide", action="store_true",
                    help="broad category query (default bbox: central Hanoi; override with --bbox)")
    ap.add_argument("--bbox", default=None, help='"south,west,north,east" override')
    ap.add_argument("--tag", default=None, help="output tag: data/raw/overpass_<tag>_*.json")
    args = ap.parse_args()

    if args.wide:
        bbox = args.bbox or BBOX_WIDE
        query = wide_query(bbox)
        tag = args.tag or ("hanoiwide" if not args.bbox else "wide")
    else:
        query = QUERY
        tag = args.tag or "hoankiem"
    ts = datetime.now(timezone.utc)
    print(f"query (len {len(query)}):\n{query}\n", file=sys.stderr)

    last_err = None
    for endpoint in ENDPOINTS:
        try:
            status, body = fetch(endpoint, query, args.timeout)
        except Exception as e:  # transport or HTTP error: try next mirror
            last_err = e
            print(f"endpoint {endpoint} failed: {e}", file=sys.stderr)
            continue
        try:
            parsed = json.loads(body)
        except json.JSONDecodeError as e:
            last_err = e
            print(f"endpoint {endpoint} returned non-JSON: {e}", file=sys.stderr)
            continue
        n_el = len(parsed.get("elements", []))
        stamp = ts.strftime("%Y%m%dT%H%M%SZ")
        raw_path = f"data/raw/overpass_{tag}_{stamp}.json"
        latest = f"data/raw/overpass_{tag}_latest.json"
        for path in (raw_path, latest):
            with open(path, "wb") as fh:
                fh.write(body)
        meta = {"endpoint": endpoint, "http_status": status, "bytes": len(body),
                "elements": n_el, "retrieved_at_utc": ts.isoformat(timespec="seconds"),
                "raw_path": raw_path}
        with open(f"data/raw/overpass_{tag}_fetch_meta.json", "w", encoding="utf-8") as fh:
            json.dump(meta, fh, indent=1)
        print(json.dumps(meta, indent=1))
        return 0
    print(f"ALL endpoints failed (last error: {last_err}); no data written "
          f"(no fabrication fallback).", file=sys.stderr)
    return 1


if __name__ == "__main__":
    raise SystemExit(main())
