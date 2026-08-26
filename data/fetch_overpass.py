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
    args = ap.parse_args()

    ts = datetime.now(timezone.utc)
    print(f"query (len {len(QUERY)}):\n{QUERY}\n", file=sys.stderr)

    last_err = None
    for endpoint in ENDPOINTS:
        try:
            status, body = fetch(endpoint, QUERY, args.timeout)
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
        raw_path = f"data/raw/overpass_hoankiem_{stamp}.json"
        latest = "data/raw/overpass_hoankiem_latest.json"
        for path in (raw_path, latest):
            with open(path, "wb") as fh:
                fh.write(body)
        meta = {"endpoint": endpoint, "http_status": status, "bytes": len(body),
                "elements": n_el, "retrieved_at_utc": ts.isoformat(timespec="seconds"),
                "raw_path": raw_path}
        with open("data/raw/overpass_hoankiem_fetch_meta.json", "w", encoding="utf-8") as fh:
            json.dump(meta, fh, indent=1)
        print(json.dumps(meta, indent=1))
        return 0
    print(f"ALL endpoints failed (last error: {last_err}); no data written "
          f"(no fabrication fallback).", file=sys.stderr)
    return 1


if __name__ == "__main__":
    raise SystemExit(main())
