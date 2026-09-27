"""R3 item-5 §3.C multi-base family: end_base-free 2-base twins of the small grid.

For each twin, the POI draw is byte-identical to the `small_` instance of the same
(n, D, p, seed); a second synthetic base (`base_b`) is added at a deterministic offset
(0.006 deg lon ≈ 0.6 km east of the home base — inside the ~1 km district), with its own
lodging price, and `end_base_fixed` is lifted so the search can relocate.

Properties pinned by construction (mirroring gen_small's twins):
  - POI sets byte-equal to the same-seed small_ twin (asserted);
  - bases and lodging are SYNTHETIC (disclosed, same class as every small-grid entity);
  - relabel id prefix `smallb_`; nothing else changes.

Usage: python3 experiments/gen_multibase.py
"""
import json, os, sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import gen_small  # noqa: E402

HID = "base_h"
BID = "base_b"
B_LODGE = 25.0  # vs home 20.0 — relocation must earn its rent difference
OFFSET_LON = 0.006
SIZES = (8, 10)
SEEDS = range(1, 6)


def gen_multibase(n, days, party, seed):
    inst = gen_small.gen_small(n, days, party, seed)
    assert inst["places"][0]["id"] == HID
    home = inst["places"][0]
    members = [m["id"] for m in inst["party"]["members"]]
    inst["id"] = f"smallb_n{n}_d{days}_p{party}_s{seed}"
    inst["provenance"]["generator"] = "experiments/gen_multibase.py"
    inst["places"].append({
        "id": BID, "name": "Second Hotel (synthetic)", "kind": "base",
        "lat": home["lat"], "lon": home["lon"] + OFFSET_LON, "duration": 0, "fee": 0.0,
        "fee_kind": "shared", "windows": {}, "values": {h: 0.0 for h in members},
    })
    inst["lodging_cost"][BID] = B_LODGE
    inst["end_base_fixed"] = None
    return inst


def write_grid(outdir, sizes=SIZES, days=(1, 2), seeds=SEEDS):
    os.makedirs(outdir, exist_ok=True)
    paths = []
    for n in sizes:
        for d in days:
            for s in seeds:
                inst = gen_multibase(n, d, 2, s)
                path = os.path.join(outdir, f"{inst['id']}.json")
                with open(path, "w", encoding="utf-8") as fh:
                    json.dump(inst, fh, indent=1)
                paths.append(path)
    return paths


if __name__ == "__main__":
    ps = write_grid(os.path.join(os.path.dirname(__file__), "multibase_instances"))
    print(f"wrote {len(ps)} multibase instances")
