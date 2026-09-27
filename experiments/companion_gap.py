"""A5 companion evidence chain (pre-registered, reviews/PREREGISTRATION_r3_mixed-mode.md +
decision_r3_item4_per-leg-modes.md amendment A5/J2-Q11).

For each frozen mixed-mode calibration cell, run the SAME instance with
leg_modes = ("walk",) — the mode-fixed companion — under the bucket-free A4 clause, at the
A6-selected (w_c, w_t) = (2e-4, 5e-4). The companion's certified exact governance is
ABSENT on these pilots (exact envelope n<=10; pilots n>=20) — the table states this
verbatim instead of implying certified gaps.

Also emits mixed-mode incumbent stats at the selected point, reusing
experiments/out/q_modes_wc_calibration.csv (mixed modes; same cells).
Output: experiments/out/q_modes_companion.csv
  columns: instance, multiplier, method, seed, feasible, status, L1, L2, money,
           minutes, wall_s
"""
import csv, json, os, sys
from concurrent.futures import ProcessPoolExecutor
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT))
from spip.schema import instance_from_dict  # noqa: E402
from spip.solve import solve_instance  # noqa: E402
from calibrate_wc import FAMILIES, MULTIPLIERS, variant_path, A  # noqa: E402

SEL_WC, SEL_WT = 2e-4, 5e-4  # A6 minimal-stable selection (q_modes_wc_sensitivity.tex)
OUT = ROOT / "experiments" / "out"
CSV = OUT / "q_modes_companion.csv"


def walk_variant(fam, mult):
    d = variant_path(fam, mult, SEL_WC, SEL_WT)
    d["travel"]["leg_modes"] = ["walk"]  # mode-fixed companion
    return d


def run_comp(job):
    fam, mult, method, seed = job
    d = walk_variant(fam, mult)
    d["id"] = f"{fam}_x{mult}_walkonly"
    inst = instance_from_dict(d)
    out = solve_instance(inst, method, seed, 1, 0.0, A)
    plan = out["plans"][0] if out["plans"] else None
    return (fam, mult, method, seed, bool(plan), out["metadata"].get("status", ""),
            plan["objective"]["L1"] if plan else "",
            plan["objective"]["L2"] if plan else "",
            plan["objective"]["money"] if plan else "",
            plan["objective"]["travel_minutes"] if plan else "",
            out["metadata"].get("wall_time_s", ""))


def main():
    os.makedirs(OUT, exist_ok=True)
    jobs = [(fam, mult, m, s)
            for fam in FAMILIES for mult in MULTIPLIERS
            for m in ("greedy", "local", "alns")
            for s in (range(5) if m == "alns" else range(1))]
    done = set()
    if CSV.exists():
        with open(CSV) as fh:
            done = {(r["instance"], float(r["multiplier"]), r["method"], int(r["seed"]))
                    for r in csv.DictReader(fh)}
        jobs = [j for j in jobs if (j[0], j[1], j[2], j[3]) not in done]
    print(f"companion: {len(jobs)} solves to run ({len(done)} on disk)", flush=True)
    new = not CSV.exists()
    with open(CSV, "a", newline="") as fh:
        w = csv.writer(fh)
        if new:
            w.writerow(["instance", "multiplier", "method", "seed", "feasible", "status",
                        "L1", "L2", "money", "minutes", "wall_s"])
        fh.flush()
        with ProcessPoolExecutor(max_workers=int(os.environ.get('PI_MAX_WORKERS', '2'))) as ex:
            for r in ex.map(run_comp, jobs, chunksize=1):
                w.writerow(r)
    print(f"companion done -> {CSV}", flush=True)


if __name__ == "__main__":
    main()
