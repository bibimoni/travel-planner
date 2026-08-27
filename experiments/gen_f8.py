"""Revision-2 S5: deterministic F8 (mandatory/incompatible) experiment family.

Derived from the small-instance generator on a disjoint seed stream
(5000+seed): per instance, the value-ranked POIs alternate into a mandatory
cohort (ceil(n/4)) and a pair of incompatible cohorts (next value ranks,
paired adjacently). ids are prefixed `f8_`. Also emits `f8_contradiction_*`
variants whose mandatory cohort is pairwise-incompatible (certified
infeasibility path).
"""

from __future__ import annotations

import json
import os

import gen_small


def gen_f8(n: int, days: int, party: int, seed: int, contradiction: bool = False) -> dict:
    inst = gen_small.gen_small(n, days, party, 5000 + seed)
    pois = [p for p in inst["places"] if p["kind"] == "poi"]
    members = [m["id"] for m in inst["party"]["members"]]
    ranked = sorted(range(len(pois)),
                    key=lambda i: -sum(pois[i]["values"].get(h, 0.0) for h in members))
    # mandatory cohort: value-ranked but only places EVERY member can access
    # and with unbounded capacity -- a mandatory place the party cannot all
    # visit is certified-infeasible, which is not what this family measures
    # (that path is covered by the contradiction instances).
    pool = [i for i in ranked
            if not pois[i].get("accessible") and pois[i].get("capacity") is None]
    n_mand = max(1, (n + 3) // 4)  # ceil(n/4)
    mand_idx = pool[:n_mand]
    for i in mand_idx:
        pois[i]["mandatory"] = True
    prefix = "f8_contradiction" if contradiction else "f8"
    if contradiction:
        # pin a pairwise-incompatible mandatory pair -> no feasible plan exists
        a, b = mand_idx[0], mand_idx[1] if len(mand_idx) > 1 else pool[n_mand]
        pois[a].setdefault("incompatible_with", []).append(pois[b]["id"])
        pois[b].setdefault("incompatible_with", []).append(pois[a]["id"])
    else:
        # incompatible pairs among the next-ranked accessible non-mandatory POIs
        rest = [i for i in pool if i not in mand_idx]
        for a, b in zip(rest[0::2], rest[1::2]):
            pois[a].setdefault("incompatible_with", []).append(pois[b]["id"])
            pois[b].setdefault("incompatible_with", []).append(pois[a]["id"])
    inst["id"] = f"{prefix}_n{n}_d{days}_p{party}_s{seed}"
    inst["provenance"] = {"generator": "experiments/gen_f8.py", "seed": seed,
                          "synthetic": True,
                          "f8": f"mandatory={n_mand}, incompatible_pairs injected",
                          "base": f"gen_small(n={n}, d={days}, p={party}, seed={5000 + seed})"}
    return inst


def write_family(outdir: str, cells=((6, 1), (6, 2), (10, 1), (10, 2)),
                 seeds=range(1, 6)):
    """Family: 4 cells x 5 seeds feasible F8 instances (n10 d2 = envelope edge),
    plus one certified-infeasible contradiction instance per cell at seed 99."""
    os.makedirs(outdir, exist_ok=True)
    paths = []
    for (n, d) in cells:
        for s in seeds:
            inst = gen_f8(n, d, 2, s)
            p = os.path.join(outdir, f"{inst['id']}.json")
            with open(p, "w", encoding="utf-8") as fh:
                json.dump(inst, fh, indent=1)
            paths.append(p)
        contra = gen_f8(n, d, 2, 99, contradiction=True)
        p = os.path.join(outdir, f"{contra['id']}.json")
        with open(p, "w", encoding="utf-8") as fh:
            json.dump(contra, fh, indent=1)
        paths.append(p)
    return paths


if __name__ == "__main__":
    ps = write_family(os.path.join(os.path.dirname(__file__), "f8_instances"))
    print(f"wrote {len(ps)} f8 instances")
