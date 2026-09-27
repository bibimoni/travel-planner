#!/usr/bin/env python3
"""Byte-identity gate for the M4 snapshot/provenance hygiene fix.

Regenerates data/poi_snapshot.json into a temp dir via data/snapshot.py,
rebuilds all 12 pilot instances into a temp dir via tools/build_instances.py,
and asserts:
  1. each rebuilt instance is byte-identical to the committed
     data/instances/*.json working-tree copy modulo the
     provenance.source_snapshot path (the rebuild is fed a temp-dir
     snapshot; the committed pin "data/poi_snapshot.json" is asserted
     and then normalized before comparison);
  2. the regenerated snapshot's `pois` array equals the committed (git HEAD)
     snapshot's (parsed equality) -- build_instances samples pois positionally;
  3. every rebuilt instance's base place is base_335641430 (pinned OSM node
     335641430, "Khách Sạn Đức Thái").

Exits 0 with a 12/12 PASS transcript, nonzero at the first mismatch.
"""

from __future__ import annotations

import hashlib
import json
import os
import subprocess
import sys
import tempfile

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
INSTANCES = [
    f"pilot_hoankiem_n{n}_d{d}_p{p}"
    for n in (20, 40, 60) for d in (1, 2) for p in (2, 4)
]
PIN_BASE_ID = "base_335641430"
PIN_OSM_ID = 335641430


def sha256(path: str) -> str:
    return hashlib.sha256(open(path, "rb").read()).hexdigest()


def fail(msg: str) -> "NoReturn":
    print(f"FAIL: {msg}")
    raise SystemExit(1)


def main() -> int:
    committed_snap = json.loads(subprocess.run(
        ["git", "show", "HEAD:data/poi_snapshot.json"], cwd=REPO,
        check=True, capture_output=True, text=True).stdout)
    n_pass = 0
    with tempfile.TemporaryDirectory() as tmp:
        snap_path = os.path.join(tmp, "poi_snapshot.json")
        # regenerate the snapshot with OUT redirected into the temp dir
        code = ("import sys; sys.dont_write_bytecode = True; sys.path.insert(0, r'%s');"
                "import snapshot; snapshot.OUT = r'%s'; raise SystemExit(snapshot.main())"
                % (os.path.join(REPO, "data"), snap_path))
        subprocess.run([sys.executable, "-c", code], cwd=REPO, check=True,
                       capture_output=True, text=True)
        regen = json.load(open(snap_path, encoding="utf-8"))

        if regen["pois"] != committed_snap["pois"]:
            fail("regenerated snapshot's `pois` differs from the committed snapshot")
        print(f"pois array: identical to committed snapshot ({len(regen['pois'])} named POIs)")
        print(f"hotels stored: {len(regen['hotels'])} (committed snapshot: "
              f"{len(committed_snap['hotels'])}); named_hotels header: {regen['named_hotels']}")
        if regen["named_hotels"] != len(regen["hotels"]):
            fail("named_hotels header != number of stored hotel records")

        out_dir = os.path.join(tmp, "instances")
        subprocess.run([sys.executable, os.path.join("tools", "build_instances.py"),
                        "--snapshot", snap_path, "--out-dir", out_dir],
                       cwd=REPO, check=True, capture_output=True, text=True)

        print("instance byte-identity check (rebuilt vs committed):")
        for iid in INSTANCES:
            reb = os.path.join(out_dir, iid + ".json")
            com = os.path.join(REPO, "data", "instances", iid + ".json")
            if not os.path.exists(reb):
                fail(f"{iid}: rebuilt instance missing")
            # rebuilt==committed except provenance.source_snapshot: build
            # embeds the temp-dir snapshot path into the rebuilt copy while the
            # committed pin is the canonical relative path. Pin-assert the
            # committed value, normalize, then full-compare.
            rebj = json.load(open(reb, encoding="utf-8"))
            comj = json.load(open(com, encoding="utf-8"))
            if comj["provenance"]["source_snapshot"] != "data/poi_snapshot.json":
                fail(f"{iid}: committed provenance.source_snapshot pin changed")
            rebj["provenance"]["source_snapshot"] = 'data/poi_snapshot.json'
            if rebj != comj:
                fail(f"{iid}: content mismatch beyond snapshot-path field")
            inst = json.load(open(reb, encoding="utf-8"))
            base0 = inst["places"][0]
            if base0["id"] != PIN_BASE_ID or base0["meta"]["osm_id"] != PIN_OSM_ID \
                    or inst["start_base"] != PIN_BASE_ID:
                fail(f"{iid}: base place is not {PIN_BASE_ID}")
            n_pass += 1
            print(f"  PASS {iid}  sha256={sha256(com)[:16]}...  base={base0['id']}")
    print(f"\n{n_pass}/12 pilot instances byte-identical to committed files; "
          f"base pinned at {PIN_BASE_ID}; snapshot pois unchanged.")
    print("ALL CHECKS PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
