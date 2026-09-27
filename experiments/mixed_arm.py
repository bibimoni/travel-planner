"""Mixed-mode arm (amendment-1 scope, pre-registered and pre-pass cleared 40/40).

Per pinned cell (10 Hoan Kiem pilot families, n<=60, x {0.5,1.0,1.5,2.0} budget multiplier),
run both arms at the A6-selected regime (w_c=2e-4, w_t=5e-4, bucket-free per A4, official
GrabCar HN fares per A8): mixed (leg_modes walk+grabcar_hn) and walk-only comparator
(mode-fixed). Methods: greedy, local (once per cell), ALNS seeds 0..4.

Output: experiments/out/q_modes_arm.csv
  columns: instance, multiplier, arm(mixed|walk), method, seed, feasible, status,
           L1, L2, money, minutes, wall_s, car_legs
"""
import csv, json, os, sys
from concurrent.futures import ProcessPoolExecutor
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT))
sys.path.insert(0, str(ROOT / "experiments"))
sys.path.insert(0, str(ROOT / "tools"))
from spip.schema import instance_from_dict  # noqa: E402
from spip.solve import solve_instance  # noqa: E402
from mode_observability import ARM_FAMILIES as FAMILIES, ARM_MULTIPLIERS as MULTIPLIERS  # noqa
from calibrate_wc import variant_path, A  # noqa: E402

SEL_WC, SEL_WT = 2e-4, 5e-4
OUT = ROOT / "experiments" / "out"
CSV = OUT / "q_modes_arm.csv"


def run_job(job):
    fam, mult, arm, method, seed = job
    d = variant_path(fam, mult, SEL_WC, SEL_WT)
    if arm == "walk":
        d["travel"]["leg_modes"] = ["walk"]
    d["id"] = f"{fam}_x{mult}_{arm}"
    inst = instance_from_dict(d)
    out = solve_instance(inst, method, seed, 1, 0.0, A)
    plan = out["plans"][0] if out["plans"] else None
    car_legs = 0
    if plan:
        for day in plan["days"]:
            car_legs += sum(1 for v in day["visits"] if v.get("mode") == "grabcar_hn")
            car_legs += 1 if day.get("return_mode") == "grabcar_hn" else 0
    return (fam, mult, arm, method, seed, bool(plan),
            out["metadata"].get("status", ""),
            plan["objective"]["L1"] if plan else "",
            plan["objective"]["L2"] if plan else "",
            plan["objective"]["money"] if plan else "",
            plan["objective"]["travel_minutes"] if plan else "",
            out["metadata"].get("wall_time_s", ""), car_legs)


def main():
    os.makedirs(OUT, exist_ok=True)
    jobs = [(fam, mult, arm, m, s)
            for fam in FAMILIES for mult in MULTIPLIERS
            for arm in ("mixed", "walk")
            for m in ("greedy", "local", "alns")
            for s in (range(5) if m == "alns" else range(1))]
    done = set()
    if CSV.exists():
        with open(CSV) as fh:
            done = {(r["instance"], float(r["multiplier"]), r["arm"], r["method"],
                     int(r["seed"])) for r in csv.DictReader(fh)}
        jobs = [j for j in jobs if (j[0], j[1], j[2], j[3], j[4]) not in done]
    print(f"arm: {len(jobs)} solves to run ({len(done)} on disk)", flush=True)
    new = not CSV.exists()
    with open(CSV, "a", newline="") as fh:
        w = csv.writer(fh)
        if new:
            w.writerow(["instance", "multiplier", "arm", "method", "seed", "feasible",
                        "status", "L1", "L2", "money", "minutes", "wall_s", "car_legs"])
        fh.flush()
        with ProcessPoolExecutor(max_workers=int(os.environ.get('PI_MAX_WORKERS', '2'))) as ex:
            for i, r in enumerate(ex.map(run_job, jobs, chunksize=1)):
                w.writerow(r)
                if i % 50 == 0:
                    fh.flush()
                    print(f"  {i}/{len(jobs)}", flush=True)
    print(f"arm done -> {CSV}", flush=True)


if __name__ == "__main__":
    main()
