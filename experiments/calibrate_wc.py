"""A6 w_c/w_t calibration — verbatim pre-registered protocol
(reviews/PREREGISTRATION_r3_mixed-mode.md, decision_r3_item4_per-leg-modes.md amendment A6).

Frozen cells: pilot n20_d1_p2, n20_d1_p4, n40_d1_p2 (Hoan Kiem) converted to mixed-mode
variants per the A4 bucket clause (BUCKETS := [[0,1440,1.0]]) at money-budget multipliers
{0.5, 1.0, 1.5, 2.0} around shipped budgets => 12 cells.
Frozen grid: w_c in {2e-4,5e-4,1e-3,2e-3,5e-3,1e-2}; w_t in {5e-4,1e-3,2e-3} => 18 points.
Frozen seeds: 0..4 for ALNS; greedy/local once per (cell, point) (deterministic).

ALNS iteration budget: solve-along default (max_iter = clamp(40*n*D, 1500, 2000) per
alns.py) — the protocol freezes cells/grid/seeds, and inherits the pilot arm's solver
budget (phase e2 runs with the library default). Recorded here as the arm's *de facto*
budget before first launch.

Output: experiments/out/q_modes_wc_calibration.csv
  columns: instance, multiplier, wc, wt, method, seed, feasible, check_ok, L1, L2,
           money, minutes, wall_s, incumbent_car_legs
car legs counted as incumbent plan legs with mode == grabcar_hn (spip-plan/2).
"""
import csv, json, os, sys, time
from concurrent.futures import ProcessPoolExecutor
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT))
from spip.schema import load_instance  # noqa: E402
from spip.solve import solve_instance  # noqa: E402

OUT = ROOT / "experiments" / "out"
CSV = OUT / "q_modes_wc_calibration.csv"
FAMILIES = ("pilot_hoankiem_n20_d1_p2", "pilot_hoankiem_n20_d1_p4", "pilot_hoankiem_n40_d1_p2")
MULTIPLIERS = (0.5, 1.0, 1.5, 2.0)
WC_GRID = (2e-4, 5e-4, 1e-3, 2e-3, 5e-3, 1e-2)
WT_GRID = (5e-4, 1e-3, 2e-3)
SEEDS = range(5)
GRAB = {"speed_kmh": 20.0, "cost_per_km": 8.5, "base_fare": 25.0, "base_km": 2.0,
        "cost_per_min": 0.4, "cost_kind": "flat", "fatigue_per_min": 1.0}


def variant_path(fam, mult, wc, wt):
    src = json.loads((ROOT / "data" / "instances" / f"{fam}.json").read_text())
    src["travel"]["buckets"] = [[0, 1440, 1.0]]  # A4 bucket clause
    src["travel"]["modes"]["grabcar_hn"] = dict(GRAB)
    src["travel"]["leg_modes"] = ["walk", "grabcar_hn"]
    cfg = src["config"] = dict(src["config"])
    cfg["money_budget"] = round(float(src["config"]["money_budget"]) * mult, 3)
    cfg["cost_weight_money"] = wc
    cfg["cost_weight_time"] = wt
    return src


class A:
    iters = None
    time_limit = None
    progress = False
    no_adaptive = False
    max_perm_nodes = None


def run_point(job):
    fam, mult, wc, wt, method, seed = job
    inst = load_instance_bytes(variant_path(fam, mult, wc, wt), label=f"{fam}_x{mult}")
    out = solve_instance(inst, method, seed, 1, 0.0, A)
    plan = out["plans"][0] if out["plans"] else None
    car_legs = 0
    if plan:
        for d in plan["days"]:
            car_legs += sum(1 for v in d["visits"] if v.get("mode") == "grabcar_hn")
            car_legs += 1 if d.get("return_mode") == "grabcar_hn" else 0
    return (fam, mult, wc, wt, method, seed,
            bool(plan), out["metadata"].get("status", ""),
            plan["objective"]["L1"] if plan else "",
            plan["objective"]["L2"] if plan else "",
            plan["objective"]["money"] if plan else "",
            plan["objective"]["travel_minutes"] if plan else "",
            out["metadata"].get("wall_time_s", ""), car_legs)


def load_instance_bytes(data: dict, label: str):
    from spip.schema import instance_from_dict
    data = dict(data)
    data["id"] = label
    return instance_from_dict(data)


def job_key(r):
    return r[4]  # method


def main():
    os.makedirs(OUT, exist_ok=True)
    jobs = []
    for fam in FAMILIES:
        for mult in MULTIPLIERS:
            for wc in WC_GRID:
                for wt in WT_GRID:
                    for method in ("greedy", "local"):
                        jobs.append((fam, mult, wc, wt, method, 0))
                    for s in SEEDS:
                        jobs.append((fam, mult, wc, wt, "alns", s))
    done = set()
    if CSV.exists():
        with open(CSV) as fh:
            done = {(r["instance"], float(r["multiplier"]), float(r["wc"]),
                 float(r["wt"]), r["method"], int(r["seed"])) for r in csv.DictReader(fh)}
        jobs = [j for j in jobs
                if (j[0], j[1], j[2], j[3], j[4], j[5]) not in done]
    print(f"calibration: {len(jobs)} solves to run ({len(done)} already on disk)", flush=True)
    new = not CSV.exists()
    with open(CSV, "a", newline="") as fh:
        w = csv.writer(fh)
        if new:
            w.writerow(["instance", "multiplier", "wc", "wt", "method", "seed",
                        "feasible", "status", "L1", "L2", "money", "minutes",
                        "wall_s", "car_legs"])
        fh.flush()
        with ProcessPoolExecutor(max_workers=int(os.environ.get('PI_MAX_WORKERS', '2'))) as ex:
            for i, r in enumerate(ex.map(run_point, jobs, chunksize=1)):
                w.writerow(r)
                if i % 50 == 0:
                    fh.flush()
                    print(f"  {i}/{len(jobs)}", flush=True)
    print(f"calibration done -> {CSV}", flush=True)


if __name__ == "__main__":
    main()
