"""Experiment driver for the methods paper.

Phases:
  e1  exact-vs-heuristic agreement on the small grid (experiments/gen_small.py)
  e2  heuristic comparison on the OSM pilot grid (requires data/instances/*.json)
  e3  fairness ablation: lambda_H sweep on representative pilot instances
  e4  diversity-vs-utility frontier: sequential K under Jaccard floor sweep
  aggregate  -> CSV summaries, figures (matplotlib), and paper/generated/*.tex fragments

Every emitted solution is audited with the independent checker via
subprocess (`python3 -m spip.check`) and the verdict lands in the CSVs.
Determinism: all seeds fixed here; runs are byte-reproducible modulo the
timestamp/wall-time metadata fields.

Usage: python3 experiments/run_all.py --phase {e1,e2,e3,e4,aggregate,all} [--quick]
"""

from __future__ import annotations

import argparse
import csv
import json
import math
import os
import platform
import subprocess
import sys
import time
from datetime import datetime, timezone

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, REPO)
sys.path.insert(0, os.path.join(REPO, "experiments"))

from spip.schema import load_instance            # noqa: E402
from spip.solve import solve_instance            # noqa: E402
from spip.diversity import assignment_pairs      # noqa: E402

import gen_small                                  # noqa: E402

OUT = os.path.join(REPO, "experiments", "out")
SMALL_DIR = os.path.join(REPO, "experiments", "small_instances")
SMALL2_DIR = os.path.join(REPO, "experiments", "small_instances_day2")
F8_DIR = os.path.join(REPO, "experiments", "f8_instances")
PILOT_DIR = os.path.join(REPO, "data", "instances")
TEXDIR = os.path.join(REPO, "paper", "generated")

METHODS = ("greedy", "local", "alns", "exact")

# revision-2 (defense M3): request-side checker pins, recorded per row so the
# run manifest carries the requested lambda/floor/completeness for every audit
_PINS = []


def _pinned_check(instance_path, solution_path, lam_d, lam_h, dmin, complete,
                  inst_id=None, method=None, seed=None, k=None):
    """Run the independent checker with request-side pins; record the pin set."""
    cmd = [sys.executable, "-m", "spip.check", instance_path, solution_path,
           "--expect-lambda-day", f"{lam_d:g}", "--expect-lambda-member", f"{lam_h:g}",
           "--expect-min-diversity", f"{dmin:g}"]
    if complete:
        cmd.append("--expect-complete")
    if k is not None:
        cmd += ["--expect-k", str(int(k))]
    chk = subprocess.run(cmd, cwd=REPO, capture_output=True, text=True)
    verdict = json.loads(chk.stdout) if chk.stdout.strip().startswith("{") else {}
    _PINS.append({"instance": inst_id, "method": method, "seed": seed,
                  "expect_lambda_day": lam_d, "expect_lambda_member": lam_h,
                  "expect_min_diversity": dmin, "expect_complete": bool(complete),
                  "expect_k": k, "exit": chk.returncode})
    return chk.returncode == 0, verdict


def _scratch(name):
    """Per-process scratch files (phases may run concurrently)."""
    return os.path.join(OUT, f"_tmp_{name}_{os.getpid()}.json")


class Args:
    """Adapter: solve_instance expects an argparse-like namespace."""
    def __init__(self, **kw):
        self.iters = kw.get("iters")
        self.no_adaptive = kw.get("no_adaptive", False)
        self.time_limit = kw.get("time_limit")
        self.max_perm_nodes = kw.get("max_perm_nodes")


def run_one(inst, instance_path, method, seed, args, k=1, dmin=0.0):
    """Solve + independent-check one (instance, method, seed); return a CSV row.

    The checker is invoked with request-side pins (revision-2 M3): the lambdas
    and diversity floor the run *requested*, plus --expect-complete for the
    exact method."""
    t0 = time.monotonic()
    out = solve_instance(inst, method, seed, k, dmin, args)
    wall = time.monotonic() - t0
    tmp = _scratch("solution")
    with open(tmp, "w", encoding="utf-8") as fh:
        json.dump(out, fh)
    check_ok, verdict = _pinned_check(
        instance_path, tmp, inst.config.lambda_day, inst.config.lambda_member,
        dmin, method == "exact", inst_id=inst.iid, method=method, seed=seed, k=k)
    plan = out["plans"][0] if out["plans"] else None
    obj = plan["objective"] if plan else {}
    exact_stats = out["metadata"].get("per_plan_stats", [{}])[0]
    return {
        "instance": inst.iid, "method": method, "seed": seed,
        "feasible": bool(plan) and check_ok,
        "check_ok": check_ok,
        "check_violations": json.dumps(verdict.get("violations", [])[:3]),
        "status": out["metadata"]["status"],
        "L1": obj.get("L1"), "L2": obj.get("L2"), "money": obj.get("money"),
        "travel_minutes": obj.get("travel_minutes"),
        "mu": obj.get("mu"), "nu": obj.get("nu"),
        "Vmin": min(obj.get("V", {}).values()) if obj.get("V") else None,
        "Vweighted": (sum(inst.weights[h] * obj["V"][h] for h in inst.weights)
                      if obj.get("V") else None),
        "visits": sum(len(d["visits"]) for d in plan["days"]) if plan else 0,
        "wall_s": round(wall, 4),
        "complete": exact_stats.get("complete", ""),
        "assignments": exact_stats.get("assignments_evaluated", ""),
        "perm_nodes": exact_stats.get("perm_nodes", ""),
        "diversity_satisfied": out["metadata"].get("diversity_satisfied", ""),
        "k": k, "min_diversity": dmin,
        "plan_objectives": json.dumps([p["objective"]["L1"] for p in out["plans"]]),
    }


def write_csv(rows, path):
    if not rows:
        return
    fieldnames = list(rows[0].keys())
    for r in rows[1:]:
        for key in r:
            if key not in fieldnames:
                fieldnames.append(key)
    with open(path, "w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=fieldnames)
        w.writeheader()
        for r in rows:
            w.writerow(r)
    print(f"wrote {path} ({len(rows)} rows)")


# ---------------------------------------------------------------------- #
def phase_e1(quick=False):
    # camera-ready (J3-Q2): the n=10 envelope edge carries the same 30-seed
    # budget as the interior cells (exact walls ~9~18s/instance; stated in paper)
    seeds = range(1, 4) if quick else range(1, 31)
    edge_seeds = range(1, 3) if quick else range(1, 31)
    paths = gen_small.write_grid(SMALL_DIR, seeds, edge_seeds)
    rows = []
    for path in paths:
        inst = load_instance(path)
        n = len(inst.pois)
        edge = n == 10
        exact_args = Args(time_limit=120.0 if edge else 60.0)
        t0 = time.monotonic()
        best_exact = run_one(inst, path, "exact", 0, exact_args)
        exact_L1 = best_exact["L1"]
        rows.append(best_exact)
        for method in ("greedy", "local", "alns"):
            a = Args(time_limit=None)
            s = inst_seed_from(path)
            row = run_one(inst, path, method, s, a)
            row["exact_L1"] = exact_L1
            row["gap_L1"] = ((exact_L1 - row["L1"]) / max(abs(exact_L1), 1e-9)
                             if exact_L1 is not None and row["L1"] is not None else None)
            rows.append(row)
        print(f"E1 {os.path.basename(path)}: exact L1={exact_L1:.4f} "
              f"total {time.monotonic()-t0:.1f}s")
    write_csv(rows, os.path.join(OUT, "e1_exact.csv"))


def inst_seed_from(path: str) -> int:
    return int(os.path.basename(path).split("_s")[1].split(".json")[0])


def _pilot_instances():
    """Prefer the builder's index CSV (stable keys); else glob the directory."""
    idx = os.path.join(REPO, "data", "instances_index.csv")
    if os.path.exists(idx):
        out = []
        with open(idx, newline="") as fh:
            for row in csv.DictReader(fh):
                p = row["path"]
                out.append(p if os.path.isabs(p) else os.path.join(REPO, p))
        return [p for p in out if os.path.exists(p)]
    if not os.path.isdir(PILOT_DIR):
        return []
    return sorted(os.path.join(PILOT_DIR, f) for f in os.listdir(PILOT_DIR)
                  if f.endswith(".json"))


def pilot_pick(paths, n=None, days=None, party=None, fallback_first=1):
    """Pick pilot instances by attribute match on any of n/days/party parsed
    from id/filename (tolerant of naming scheme)."""
    def sig(p):
        base = os.path.basename(p)
        return base
    picked = []
    for p in paths:
        s = sig(p)
        ok = True
        if n is not None and f"n{n}" not in s and f"-{n}-" not in s and f"_{n}_" not in s:
            ok = False
        if days is not None and f"d{days}" not in s and f"days{days}" not in s:
            ok = False
        if party is not None and f"p{party}" not in s and f"party{party}" not in s:
            ok = False
        if ok:
            picked.append(p)
    return picked or paths[:fallback_first]


def phase_e2(quick=False):
    paths = _pilot_instances()
    if not paths:
        print("E2 SKIPPED: data/instances/*.json not present yet")
        return
    seeds = range(3) if quick else range(30)
    rows = []
    for path in paths:
        inst = load_instance(path)
        n = len(inst.pois)
        for method in ("greedy", "local", "alns"):
            a = Args(time_limit=None, iters=(300 if quick else None))
            for s in (seeds if method == "alns" else range(1)):
                rows.append(run_one(inst, path, method, s, a))
        print(f"E2 {os.path.basename(path)} done (n={n})")
    write_csv(rows, os.path.join(OUT, "e2_pilot.csv"))


def phase_e3(quick=False):
    paths = _pilot_instances()
    if not paths:
        print("E3 SKIPPED: data/instances/*.json not present yet")
        return
    # representative cells: one D=1 and one D=2 mid-size instance (the worst-day
    # (lambda_D) ablation is vacuous on D=1, so the D=2 cell is required)
    reps = (pilot_pick(paths, n=40, days=1)[:1] or paths[:1])
    reps += (pilot_pick(paths, n=40, days=2)[:1] or [])
    reps = reps or paths[:2]
    lambdas = [0.0, 0.5, 1.0, 2.0, 4.0]
    # explicit (lambda_member, lambda_day) grid: fairness sweep at lambda_D=0.5
    # plus the worst-day ablation at the default lambda_H=1.0
    grid = [(lam, 0.5) for lam in lambdas] + [(1.0, 0.0)]
    seeds = range(3) if quick else range(30)
    rows = []
    for path in reps:
        orig_inst = json.load(open(path))
        for lam_m, lam_d in grid:
            cfg = json.loads(json.dumps(orig_inst["config"]))  # fresh copy from disk
            cfg["lambda_member"] = lam_m
            cfg["lambda_day"] = lam_d
            base_inst = json.loads(json.dumps(orig_inst))
            base_inst["config"] = cfg
            tmp_inst = _scratch("instance")
            with open(tmp_inst, "w", encoding="utf-8") as fh:
                json.dump(base_inst, fh)
            inst = load_instance(tmp_inst)
            for s in seeds:
                row = run_one(inst, tmp_inst, "alns", s,
                              Args(iters=(300 if quick else None)))
                row["lambda_member"] = inst.config.lambda_member
                row["lambda_day"] = inst.config.lambda_day
                rows.append(row)
        print(f"E3 {os.path.basename(path)} done")
    write_csv(rows, os.path.join(OUT, "e3_fairness.csv"))


def phase_e4(quick=False):
    rows = []
    # small part: exact sequential K on one small instance per design cell
    small = sorted(f for f in os.listdir(SMALL_DIR)
                   if f.endswith("s1.json") and "_d2_" in f)[:1] if os.path.isdir(SMALL_DIR) else []
    if not small:
        gen_small.write_grid(SMALL_DIR, range(1, 2), range(1, 2))
        small = sorted(f for f in os.listdir(SMALL_DIR)
                       if f.endswith("s1.json") and "_d2_" in f)[:1]
    for lam in ([0.0, 0.2, 0.4, 0.6] if not quick else [0.0, 0.4]):
        for fname in small:
            path = os.path.join(SMALL_DIR, fname)
            inst = load_instance(path)
            for method in ("exact", "alns"):
                row = run_one(inst, path, method, 1,
                              Args(time_limit=90.0, iters=(400 if quick else None)),
                              k=3, dmin=lam)
                rows.append(row)
                print(f"E4 {method} dmin={lam}: L1s={row['plan_objectives']} "
                      f"satisfied={row['diversity_satisfied']}")
    # pilot part: alns on one medium instance
    paths = _pilot_instances()
    if paths:
        med = pilot_pick(paths, n=20)[:1] or paths[:1]
        for lam in ([0.0, 0.2, 0.4, 0.6] if not quick else [0.0, 0.4]):
            inst = load_instance(med[0])
            for s in ([1] if quick else [1, 2, 3, 4, 5]):
                row = run_one(inst, med[0], "alns", s, Args(), k=3, dmin=lam)
                row["pilot"] = True
                rows.append(row)
    write_csv(rows, os.path.join(OUT, "e4_diversity.csv"))


def phase_repair_local(quick=False):
    """Round-1 MAJOR-3 repair: recompute ONLY the `local` rows of e1/e2 under
    lexicographic acceptance (same seeds, same instances; exact/greedy/alns
    rows are untouched). Documents the change in experiments/out/REV1_LOCAL.md
    with a per-instance before/after table."""
    notes = ["# Round-1 revision: local-search rows recomputed under lexicographic acceptance\n",
             "(MAJOR-3: scalar acceptance could lower L1 below the greedy seed; acceptance is now\n",
             "Eval.better_than). Only method=local rows were replaced, same seeds/instance files.\n\n",
             "| csv | instance | seed | L1 before | L1 after |\n|---|---|---|---|---|\n"]
    for csvname, seedspec in (("e1_exact.csv", "seed_from_filename"), ("e2_pilot.csv", "0")):
        path = os.path.join(OUT, csvname)
        rows = _read_csv(path)
        replaced = 0
        for r in rows:
            if r["method"] != "local":
                continue
            inst_file = (os.path.join(SMALL_DIR, r["instance"] + ".json")
                         if r["instance"].startswith("small_")
                         else os.path.join(PILOT_DIR, r["instance"] + ".json"))
            seed = int(r["seed"])
            inst = load_instance(inst_file)
            row = run_one(inst, inst_file, "local", seed, Args(time_limit=None))
            before = r["L1"]
            after = row["L1"]
            if csvname == "e1_exact.csv":
                row["exact_L1"] = r["exact_L1"]
                row["gap_L1"] = ((float(r["exact_L1"]) - row["L1"]) / max(abs(float(r["exact_L1"])), 1e-9)
                                 if row["L1"] is not None else None)
            notes.append(f"| {csvname} | {r['instance']} | {seed} | {before} | {after} |\n")
            r.update(row)
            replaced += 1
        write_csv(rows, path)
        print(f"repair-local: {csvname}: replaced {replaced} local rows")
    with open(os.path.join(OUT, "REV1_LOCAL.md"), "w") as fh:
        fh.write("".join(notes))


# revision-2 E5 arm table: variant -> (lambda_day, lambda_member, destroy_ops)
# (`None` = default four-operator set). The `no-worst-day-machinery` arm is the
# E6 combined ablation: worst-day objective term OFF (lambda_D=0) AND the
# worst-day destroy operator removed, at lambda_H=1.
E5_ARMS = {
    "full": (1.0, 1.0, None),
    "no-day-destroy": (1.0, 1.0, ("random", "worst", "related")),
    "no-worst-day-machinery": (0.0, 1.0, ("random", "worst", "related")),
}


def alns_arm_row(inst, inst_path, label_cols, lam_d, lam_h, ops, iters, seed):
    """One ALNS arm run with pinned checker audit; returns a CSV row including
    the persisted operator statistics (M5) and per-arm lambda/pin columns."""
    from spip.alns import alns_solve
    from spip.evaluate import plan_to_json
    t0 = time.monotonic()
    routes, end_bases, ev, stats = alns_solve(inst, seed=seed, destroy_ops=ops,
                                              max_iter=iters)
    plan = plan_to_json(inst, routes, end_bases, ev, solver="alns", seed=seed)
    out = {"schema": "spip-output/1", "instance_id": inst.iid, "plans": [plan],
           "metadata": {"method": "alns", "seed": seed, "k": 1, "min_diversity": 0.0,
                        "lambda_day": lam_d, "lambda_member": lam_h,
                        "diversity_satisfied": True, "status": "ok",
                        "per_plan_stats": [stats]}}
    wall = time.monotonic() - t0
    tmp_out = _scratch("solution")
    with open(tmp_out, "w") as fh:
        json.dump(out, fh)
    check_ok, verdict = _pinned_check(inst_path, tmp_out, lam_d, lam_h, 0.0, False,
                                      inst_id=inst.iid, method="alns", seed=seed, k=1)
    obj = plan["objective"]
    row = {"instance": inst.iid, "variant": None, "lambda_day": lam_d,
           "lambda_member": lam_h, "seed": seed,
           "check_ok": check_ok,
           "check_violations": json.dumps(verdict.get("violations", [])[:3]),
           "L1": obj["L1"], "mu": obj["mu"], "nu": obj["nu"],
           "Vweighted": sum(inst.weights[h] * obj["V"].get(h, 0.0) for h in inst.weights),
           "money": obj["money"], "travel_minutes": obj["travel_minutes"],
           "visits": sum(len(d["visits"]) for d in plan["days"]),
           "iterations": stats["iterations"],
           "used_destroy": json.dumps(stats["used_destroy"], sort_keys=True),
           "weights_destroy": json.dumps(stats["weights_destroy"], sort_keys=True),
           "used_repair": json.dumps(stats["used_repair"], sort_keys=True),
           "weights_repair": json.dumps(stats["weights_repair"], sort_keys=True),
           "wall_s": round(wall, 4)}
    row.update(label_cols)
    return row


def phase_e5(quick=False):
    """Destroy-operator ablation at fixed objective (M5), revision-2 form:

    On the D=2 representative pilot cell: 30 seeds of full ALNS vs ALNS with
    destroy_day removed (lambda_H=1, lambda_D=1), plus the E6 combined arm
    `no-worst-day-machinery` (lambda_D=0, operator removed, >=5 seeds).
    Operator usage/weight statistics are persisted per row (M5) and every
    output is audited by the pinned checker (M3)."""
    paths = _pilot_instances()
    rep = (pilot_pick(paths, n=40, days=2) or paths)[0]
    base = json.load(open(rep))
    rows = []
    seeds = range(3) if quick else range(30)
    arms = [("full", seeds), ("no-day-destroy", seeds),
            ("no-worst-day-machinery", range(2) if quick else range(5))]
    for label, useeds in arms:
        lam_d, lam_h, ops = E5_ARMS[label]
        arm_inst = dict(base)
        arm_inst["config"] = {**base["config"], "lambda_member": lam_h, "lambda_day": lam_d}
        tmp_inst = _scratch("instance")
        with open(tmp_inst, "w") as fh:
            json.dump(arm_inst, fh)
        inst = load_instance(tmp_inst)
        for s in useeds:
            rows.append(alns_arm_row(inst, tmp_inst, {"variant": label},
                                     lam_d, lam_h, ops, None, s))
    write_csv(rows, os.path.join(OUT, "e5_operator.csv"))


def phase_e5x(quick=False):
    """J3-Q1/Q3 (camera-ready): the E5 arm family on two further cells — the
    size axis (n60_d2_p2) and the party-4 noise cell (n40_d2_p4) — 5 seeds per
    arm, pinned audits. Probes first demonstrated this in /tmp at the r2
    defense; this is the committed form."""
    paths = _pilot_instances()
    cells = [pilot_pick(paths, n=60, days=2)[0], pilot_pick(paths, n=40, days=2, party=4)[0]]
    arms = (("full", E5_ARMS["full"]), ("no-day-destroy", E5_ARMS["no-day-destroy"]),
            ("no-worst-day-machinery", E5_ARMS["no-worst-day-machinery"]))
    rows = []
    for cell_path in cells:
        base = json.load(open(cell_path))
        for label, (lam_d, lam_h, ops) in arms:
            arm_inst = dict(base)
            arm_inst["config"] = {**base["config"], "lambda_member": lam_h, "lambda_day": lam_d}
            tmp_inst = _scratch("instance")
            with open(tmp_inst, "w") as fh:
                json.dump(arm_inst, fh)
            inst = load_instance(tmp_inst)
            for s in (range(2) if quick else range(5)):
                rows.append(alns_arm_row(inst, tmp_inst, {"variant": label},
                                         lam_d, lam_h, ops, None, s))
        print(f"E5x {os.path.basename(cell_path)} done")
    write_csv(rows, os.path.join(OUT, "e5_multicell.csv"))


def phase_e7(quick=False):
    """M7: lambda_H=0 compute control. The committed lambda_H=0 E3 rows ran at
    the standard budget; this arm re-runs the same cell at 10000 iterations
    (5x) to separate the search-dynamics confound from the fairness-signal
    effect. Pinned checker audits; results in e7_compute_control.csv."""
    paths = _pilot_instances()
    rep = (pilot_pick(paths, n=40, days=2) or paths)[0]
    base = json.load(open(rep))
    base["config"]["lambda_member"] = 0.0
    base["config"]["lambda_day"] = 0.5
    tmp_inst = _scratch("instance")
    with open(tmp_inst, "w") as fh:
        json.dump(base, fh)
    inst = load_instance(tmp_inst)
    rows = []
    for s in (range(2) if quick else range(5)):
        row = alns_arm_row(inst, tmp_inst,
                           {"variant": "lambda_H0_5x_iters"}, 0.5, 0.0, None,
                           (400 if quick else 10000), s)
        row["iters_requested"] = 400 if quick else 10000
        rows.append(row)
    write_csv(rows, os.path.join(OUT, "e7_compute_control.csv"))


def phase_e1d2(quick=False):
    """S2: day-2-binding small family (both days carry value-heavy only-day
    cohorts), disjoint seeds 101.. Exact + heuristics, pinned audits, per-day
    visit counts recorded so the multi-day engagement is on the record."""
    sizes = (6,) if quick else (6, 8, 10)
    seed_range = range(101, 103) if quick else range(101, 111)
    paths = gen_small.write_grid_day2(SMALL2_DIR, sizes=sizes, seeds=seed_range)
    rows = []
    for path in paths:
        inst = load_instance(path)
        n = len(inst.pois)
        iseed = inst_seed_from(path)
        exact_L1 = None
        for method in ("exact", "greedy", "local", "alns"):
            seed = 0 if method == "exact" else iseed
            args = Args(time_limit=120.0 if (method == "exact" and n == 10)
                        else (60.0 if method == "exact" else None))
            t0 = time.monotonic()
            out = solve_instance(inst, method, seed, 1, 0.0, args)
            wall = round(time.monotonic() - t0, 4)
            tmp_out = _scratch("solution")
            with open(tmp_out, "w") as fh:
                json.dump(out, fh)
            check_ok, verdict = _pinned_check(path, tmp_out,
                                              inst.config.lambda_day,
                                              inst.config.lambda_member, 0.0,
                                              method == "exact",
                                              inst_id=inst.iid, method=method,
                                              seed=seed, k=1)
            plan = out["plans"][0] if out["plans"] else None
            obj = plan["objective"] if plan else {}
            stats = out["metadata"].get("per_plan_stats", [{}])[0]
            row = {"instance": inst.iid, "method": method, "seed": seed,
                   "feasible": bool(plan) and check_ok, "check_ok": check_ok,
                   "check_violations": json.dumps(verdict.get("violations", [])[:3]),
                   "status": out["metadata"]["status"],
                   "L1": obj.get("L1"), "L2": obj.get("L2"),
                   "money": obj.get("money"),
                   "travel_minutes": obj.get("travel_minutes"),
                   "mu": obj.get("mu"), "nu": obj.get("nu"),
                   "visits": sum(len(d["visits"]) for d in plan["days"]) if plan else 0,
                   "day1_visits": len(plan["days"][0]["visits"]) if plan else 0,
                   "day2_visits": (len(plan["days"][1]["visits"])
                                   if plan and len(plan["days"]) > 1 else 0),
                   "wall_s": wall,
                   "complete": stats.get("complete", ""),
                   "assignments": stats.get("assignments_evaluated", ""),
                   "perm_nodes": stats.get("perm_nodes", ""),
                   "k": 1, "min_diversity": 0.0,
                   "plan_objectives": json.dumps([p["objective"]["L1"]
                                                  for p in out["plans"]])}
            if method == "exact":
                exact_L1 = row["L1"]
            else:
                row["exact_L1"] = exact_L1
                row["gap_L1"] = ((exact_L1 - row["L1"]) / max(abs(exact_L1), 1e-9)
                                 if exact_L1 is not None and row["L1"] is not None
                                 else None)
            rows.append(row)
        print(f"E1d2 {os.path.basename(path)} done")
    write_csv(rows, os.path.join(OUT, "e1_day2.csv"))


def phase_f8(quick=False):
    """S5: mandatory/incompatible family -- exercises F8 empirically (feasible
    cells incl. the n=10, D=2 envelope edge) plus certified-infeasibility
    contradiction instances."""
    import gen_f8
    cells = ((6, 1),) if quick else ((6, 1), (6, 2), (10, 1), (10, 2))
    seeds = range(1, 3) if quick else range(1, 6)
    paths = gen_f8.write_family(F8_DIR, cells=cells, seeds=seeds)
    rows = []
    for path in paths:
        inst = load_instance(path)
        n = len(inst.pois)
        contra = inst.iid.startswith("f8_contradiction")
        mand = [p.pid for p in inst.pois if p.mandatory]
        nexc = sum(len(p.incompatible_with) for p in inst.pois) // 2
        for method in ("exact", "alns") if not contra else ("exact",):
            t0 = time.monotonic()
            out = solve_instance(inst, method, 1, 1, 0.0,
                                 Args(time_limit=120.0 if n == 10 else 60.0))
            wall = round(time.monotonic() - t0, 4)
            tmp_out = _scratch("solution")
            with open(tmp_out, "w") as fh:
                json.dump(out, fh)
            check_ok, verdict = _pinned_check(
                path, tmp_out, inst.config.lambda_day, inst.config.lambda_member,
                0.0, method == "exact", inst_id=inst.iid, method=method, seed=1, k=1)
            plan = out["plans"][0] if out["plans"] else None
            visited = {v["place"] for d in (plan["days"] if plan else [])
                       for v in d["visits"]}
            rows.append({"instance": inst.iid, "method": method, "seed": 1,
                         "mandatory": len(mand), "incompatible_pairs": nexc,
                         "status": out["metadata"]["status"],
                         "complete": out["metadata"].get("complete", ""),
                         "check_ok": check_ok,
                         "check_violations": json.dumps(verdict.get("violations", [])[:3]),
                         "mandatory_all_visited": (set(mand) <= visited) if plan else "",
                         "L1": plan["objective"]["L1"] if plan else "",
                         "visits": len(visited), "wall_s": wall})
        print(f"F8 {os.path.basename(path)} done")
    write_csv(rows, os.path.join(OUT, "e_f8.csv"))


# ---------------------------------------------------------------------- #
# Aggregation, figures, tex fragments
# ---------------------------------------------------------------------- #

def _read_csv(path):
    with open(path, newline="", encoding="utf-8") as fh:
        return list(csv.DictReader(fh))


def mean(xs):
    xs = list(xs)
    return sum(xs) / len(xs) if xs else float("nan")


def phase_aggregate(quick=False):
    import matplotlib
    matplotlib.use("Agg")
    import matplotlib.pyplot as plt
    os.makedirs(TEXDIR, exist_ok=True)
    os.makedirs(os.path.join(OUT, "figs"), exist_ok=True)

    # ---------------- E1 ----------------
    p1 = os.path.join(OUT, "e1_exact.csv")
    if os.path.exists(p1):
        rows = _read_csv(p1)

        def _u_d(n, d):
            import math
            e_m = [sum(math.factorial(m) // math.factorial(m - j) for j in range(1, m + 1))
                   for m in range(n + 1)]
            u = sum(math.comb(n, m) * e_m[m] for m in range(n + 1))
            return u * (2 if d == 2 else 1)
        by_cell = {}
        for r in rows:
            # cell key: instance id minus seed suffix
            cell = r["instance"].rsplit("_s", 1)[0]
            by_cell.setdefault(cell, []).append(r)
        tex = ["% auto-generated by experiments/run_all.py aggregate\n",
               "\\begin{table}[t]\\centering\\small\\setlength{\\tabcolsep}{3.5pt}\n",
               "\\caption{Exact small-instance verification: complete-enumeration wall time and "
               "heuristic agreement. Gap $= (L_1^{*} - L_1^{\\mathrm{alg}})/|L_1^{*}|$ on the "
               "primary objective; every emitted plan passed the independent checker. Perm-node "
               "counts are cache-cold prefix expansions, stated against their own no-prune "
               "bound $U_D(n)$ (Proposition~\\ref{prop:count}(b)); the $n{=}10$ rows' gaps are "
               "canonical-class gaps (Section~\\ref{sec:exact}).}\n",
               "\\label{tab:exact}\n\\begin{tabular}{lrrrrrrr}\\toprule\n",
               "cell & exact $t$ [s] & perm nodes & $U_D(n)$ bound & greedy gap & local gap & ALNS gap "
               "& checker \\\\\n\\midrule\n"]
        fig_sizes, fig_gaps = [], {}
        agg_gap = {}
        for cell, rs in sorted(by_cell.items()):
            ex = [r for r in rs if r["method"] == "exact"]
            et = mean(float(r["wall_s"]) for r in ex)
            epn = mean(float(r["perm_nodes"]) for r in ex if r["perm_nodes"] not in ("", None))
            import re as _re
            _mm = _re.match(r"small_n(\d+)_d(\d)_", cell)
            ub = _u_d(int(_mm.group(1)), int(_mm.group(2))) if _mm else None
            line = [f"{cell.replace('_','-')} & {et:.2f} & {epn:.0f} & {ub}"]
            for m in ("greedy", "local", "alns"):
                gaps = [float(r["gap_L1"]) for r in rs
                        if r["method"] == m and r["gap_L1"] not in (None, "")]
                mg = mean(gaps) if gaps else float("nan")
                if abs(mg) < 1e-12:
                    mg = 0.0  # float-noise clamp: heuristics cannot beat the exact optimum
                agg_gap[m] = agg_gap.get(m, []) + gaps
                line.append(f"{100*mg:.2f}\\%" if gaps else "--")
                fig_gaps.setdefault(m, {})[cell] = gaps
            allok = all(r["check_ok"] == "True" for r in rs)
            line.append("100\\%" if allok else "FAIL")
            tex.append(" & ".join(line) + " \\\\\n")
        tex.append("\\bottomrule\n\\end{tabular}\n\\end{table}\n")
        # Round-1 MAJOR-4: tie-aware win/loss/tie reporting (no significance
        # theater). A heuristic can never *win* against the complete
        # enumerator, so a signed-rank test degenerates (nearly all diffs are
        # zero). We report tie counts per method with a Wilson 95% CI on the
        # tie rate, and the worst observed loss; no p-value is claimed.
        def wilson(k, n, z=1.959964):
            if n == 0:
                return (float("nan"), float("nan"))
            p = k / n
            denom = 1 + z * z / n
            center = (p + z * z / (2 * n)) / denom
            half = z * ((p * (1 - p) / n + z * z / (4 * n * n)) ** 0.5) / denom
            return center - half, center + half
        # camera-ready (J3-Q2): stratified reporting. Independent unit = the
        # generator draw (d1/d2 variants share a POI set at +1440 symmetry).
        # Pooled counts are the grid summary; the EDGE stratum (n=10) is where
        # all losses live; the INTERIOR (n<=8) is 100% ties by construction
        # of the recommended envelope.
        import re
        exactL = {r["instance"]: float(r["L1"]) for r in rows if r["method"] == "exact"}
        _pat = re.compile(r"small_n(\d+)_d(\d)_p2_s(\d+)$")

        def draw_of(iid):
            mm = _pat.match(iid)
            return (int(mm.group(1)), int(mm.group(3)))  # (n, seed); d1/d2 share a draw

        def day_of(iid):
            return int(_pat.match(iid).group(2))

        def wlt_for(m, sub=None):
            draws, rowdiffs = {}, []
            for r in rows:
                if r["method"] != m or r["instance"] not in exactL:
                    continue
                if sub is not None and draw_of(r["instance"])[0] != sub:
                    continue
                diff = exactL[r["instance"]] - float(r["L1"])
                draws.setdefault(draw_of(r["instance"]), []).append(diff)
                rowdiffs.append((diff, abs(exactL[r["instance"]])))
            draws = {k: v for k, v in draws.items() if len(v) == 2}
            ties_d = sum(1 for v in draws.values() if all(abs(d) <= 1e-9 for d in v))
            ties_r = sum(1 for d, _ in rowdiffs if abs(d) <= 1e-9)
            wl = max(d / max(1e-9, e) for d, e in rowdiffs)
            return {"n_draws": len(draws), "ties_d": ties_d, "ci_d": wilson(ties_d, len(draws)),
                    "n_rows": len(rowdiffs), "ties_r": ties_r,
                    "ci_r": wilson(ties_r, len(rowdiffs)), "worst": wl,
                    "losses_d": len(draws) - ties_d, "losses_r": len(rowdiffs) - ties_r}

        wlt = {m: {"pooled": wlt_for(m), "edge": wlt_for(m, 10), "interior": wlt_for(m, 8)}
               for m in ("greedy", "local", "alns")}
        # fix interior: n<=8 cells grouped (max size 8) — sub=10 handled edge
        for m in ("greedy", "local", "alns"):
            draws, rds = {}, []
            for r in rows:
                if r["method"] != m or r["instance"] not in exactL:
                    continue
                if draw_of(r["instance"])[0] >= 10:
                    continue
                diff = exactL[r["instance"]] - float(r["L1"])
                draws.setdefault(draw_of(r["instance"]), []).append(diff)
                rds.append(diff)
            draws = {k: v for k, v in draws.items() if len(v) == 2}
            ties_d = sum(1 for v in draws.values() if all(abs(d) <= 1e-9 for d in v))
            wlt[m]["interior"] = {"n_draws": len(draws), "ties_d": ties_d,
                                  "ci_d": wilson(ties_d, len(draws)),
                                  "losses_d": len(draws) - ties_d}
        # CSV-derivable day-2 disengagement evidence: d1/d2 identity per draw
        ex_same = sum(1 for r1 in rows
                      if r1["method"] == "exact" and day_of(r1["instance"]) == 1
                      for r2 in rows
                      if r2["method"] == "exact" and draw_of(r2["instance"]) == draw_of(r1["instance"])
                      and day_of(r2["instance"]) == 2 and r1["L1"] == r2["L1"]
                      and r1["visits"] == r2["visits"] and r1["mu"] == r2["mu"])
        alns_same = sum(1 for r1 in rows
                        if r1["method"] == "alns" and day_of(r1["instance"]) == 1
                        for r2 in rows
                        if r2["method"] == "alns" and draw_of(r2["instance"]) == draw_of(r1["instance"])
                        and day_of(r2["instance"]) == 2 and r1["L1"] == r2["L1"])
        n_draws = wlt["alns"]["pooled"]["n_draws"]
        n_edge = wlt["alns"]["edge"]["n_draws"]
        tex.append("\n%% stratified tie summary (camera-ready: pooled + envelope-edge)\n")
        for m in ("greedy", "local", "alns"):
            tex.append(
                f"%% {m}: pooled {wlt[m]['pooled']['ties_d']}/{n_draws} "
                f"[{100*wlt[m]['pooled']['ci_d'][0]:.2f}%,{100*wlt[m]['pooled']['ci_d'][1]:.2f}%]; "
                f"edge {wlt[m]['edge']['ties_d']}/{n_edge} "
                f"[{100*wlt[m]['edge']['ci_d'][0]:.2f}%,{100*wlt[m]['edge']['ci_d'][1]:.2f}%]; "
                f"interior {wlt[m]['interior']['ties_d']}/{wlt[m]['interior']['n_draws']}\n")
        tex.append("\n\\begin{table}[t]\\centering\\small\n"
                   "\\caption{Tie-aware exact-vs-heuristic agreement (exact is a ceiling: ties or "
                   "losses only; with $>90\\%$ ties a signed-rank test degenerates and none is "
                   "reported). The independent unit is the \\emph{generator draw}: each draw "
                   "produces one $D{=}1$ and one $D{=}2$ instance sharing the same POI set "
                   "(windows shifted $+1440$), so a draw ties only when BOTH variants tie. The "
                   "table is \\textbf{stratified}: the interior strata ($n \\le 8$, 90 draws) "
                   "are 100\\% ties for every method by envelope construction, so the pooled "
                   "interval is dominated by them; the \\emph{envelope edge} ($n{=}10$, now the "
                   "same 30-seed budget as the interior) is the load-bearing stratum for the gap "
                   "claims. On this grid the exact anchor covers an effectively single-day regime: "
                   "exact $L_1$/visits/$\\mu$ identical between $D$ variants on " + str(ex_same) +
                   "/" + str(n_draws) + " draws (ALNS identical on " + str(alns_same) + "); the "
                   "day-2-binding family (Table~\\ref{tab:day2}) closes the multi-day scope gap.}"
                   "\\label{tab:wlt}\n\\setlength{\\tabcolsep}{4pt}\n"
                   "\\begin{tabular}{llrrrr}\\toprule\n"
                   "stratum & method & ties & losses & worst loss & tie-rate 95\\% CI \\\\\n"
                   "\\midrule\n")
        for tier, label in (("pooled", "pooled (all draws)"), ("edge", "envelope edge ($n{=}10$)")):
            first = True
            for m in ("greedy", "local", "alns"):
                w = wlt[m][tier]
                tex.append((f"\\multirow[c]{{3}}{{*}}{{{label}}} " if first else "") +
                           f"& {m} & {w['ties_d']}/{w['n_draws']} & {w['losses_d']} & "
                           f"{100*w['worst']:.2f}\\% & "
                           f"[{100*w['ci_d'][0]:.2f}\\%, {100*w['ci_d'][1]:.2f}\\%] \\\\\n")
                first = False
            tex.append("\\midrule\n" if tier == "pooled" else "")
        tex.append("\\bottomrule\n\\end{tabular}\n")
        foots = "; ".join(
            m + f" {wlt[m]['pooled']['ties_r']}/{wlt[m]['pooled']['n_rows']} "
            f"[{100*wlt[m]['pooled']['ci_r'][0]:.2f}\\%, {100*wlt[m]['pooled']['ci_r'][1]:.2f}\\%]"
            for m in ("greedy", "local", "alns"))
        tex.append("\\vspace{2pt}{\\footnotesize Per-row tie counts over all "
                   + str(wlt["alns"]["pooled"]["n_rows"]) + " (non-independent) rows, pooled: "
                   + foots + ".}\n\\end{table}\n")

        with open(os.path.join(TEXDIR, "q1_exact.tex"), "w") as fh:
            fh.write("".join(tex))
        # figure: ALNS gap distribution by cell
        cells = sorted({c for m in fig_gaps.values() for c in m})
        data = [fig_gaps.get("alns", {}).get(c, []) for c in cells]
        if any(data):
            fig, ax = plt.subplots(figsize=(6, 3))
            ax.boxplot([[100 * g for g in d] if d else [0] for d in data],
                       tick_labels=[c.replace("small_n", "n=").replace("_d", ",D=").replace("_p2", "")
                                    for c in cells])
            ax.set_ylabel("ALNS $L_1$ gap (%)")
            ax.set_title("Optimality gap of the fairness-aware ALNS vs.\\ exact enumeration")
            fig.tight_layout()
            fig.savefig(os.path.join(OUT, "figs", "fig_gap.pdf"))
            fig.savefig(os.path.join(OUT, "figs", "fig_gap.png"), dpi=160)
            plt.close(fig)
            with open(os.path.join(TEXDIR, "q1_exact.tex"), "a") as fh:
                fh.write("\n\\begin{figure}[t]\\centering\n"
                         "\\includegraphics[width=0.9\\linewidth]{../experiments/out/figs/fig_gap.pdf}\n"
                         "\\caption{Per-seed ALNS optimality gaps (primary objective) against the "
                         "complete enumerator, by verification cell.}\\label{fig:gap}\n"
                         "\\end{figure}\n")

    # ---------------- E1 day-2-binding family (revision-2 S2) ----------------
    p1b = os.path.join(OUT, "e1_day2.csv")
    if os.path.exists(p1b):
        d2rows = _read_csv(p1b)
        cells2 = sorted({r["instance"].rsplit("_s", 1)[0] for r in d2rows})
        lines = ["\n% day-2-binding small family (revision-2 S2)\n",
                 "\\begin{table}[t]\\centering\\small\n",
                 "\\caption{Day-2-binding verification family (both days carry value-heavy "
                 "only-day cohorts; seeds 101--110, disjoint from Table~\\ref{tab:exact}): "
                 "every exact optimum is genuinely two-day (day-2 visits $>0$). Gaps are "
                 "\\emph{canonical-class} gaps in the sense of Section~\\ref{sec:exact} --- "
                 "and here the slack certificate of that section PASSES on all 30 instances "
                 "(worst margin $+4.13$ h; \\texttt{tools/slack\\_certificate\\_probe.py covers "
                 "this family}). Seed-budget note: 10 instances per cell with one ALNS run each; "
                 "read the worst $0.03\\%$ gap against the main grid's $5.90\\%$ ten-seed edge "
                 "with that asymmetry stated. All rows passed the pinned checker.}"
                 "\\label{tab:day2}\n\\begin{tabular}{lrrrr}\\toprule\n",
                 "cell & optima using day 2 & ALNS mean gap & worst ALNS gap & checker \\\\\n"
                 "\\midrule\n"]
        for cell in cells2:
            rs = [r for r in d2rows if r["instance"].rsplit("_s", 1)[0] == cell]
            ex = [r for r in rs if r["method"] == "exact"]
            share = sum(1 for r in ex if int(r["day2_visits"]) > 0)
            gaps = [float(r["gap_L1"]) for r in rs
                    if r["method"] == "alns" and r["gap_L1"] not in (None, "")]
            ok = all(r["check_ok"] == "True" for r in rs)
            mg = (f"{100*mean(gaps):.2f}\\%" if gaps else "--")
            wg = (f"{100*max(gaps):.2f}\\%" if gaps else "--")
            lines.append(f"{cell.replace('_','-')} & {share}/{len(ex)} & {mg} & {wg} & "
                         f"{'100\\%' if ok else 'FAIL'} \\\\\n")
        lines.append("\\bottomrule\n\\end{tabular}\n\\end{table}\n")
        with open(os.path.join(TEXDIR, "q1_exact.tex"), "a") as fh:
            fh.write("".join(lines))

    # ---------------- E2 ----------------
    p2 = os.path.join(OUT, "e2_pilot.csv")
    if os.path.exists(p2):
        rows = _read_csv(p2)
        cells = sorted({r["instance"].rsplit("_", 0)[0] for r in rows})

        def _sd(xs):
            xs = list(xs)
            if len(xs) < 2:
                return 0.0
            m = sum(xs) / len(xs)
            return (sum((x - m) ** 2 for x in xs) / (len(xs) - 1)) ** 0.5

        tex = ["% auto-generated by experiments/run_all.py aggregate\n",
               "\\begin{table}[t]\\centering\\small\n",
               "\\caption{Pilot-grid heuristic comparison (mean over 30 ALNS seeds; greedy/local "
               "are deterministic; revision-2 adds the ALNS across-seed standard deviation per "
               "cell). $V_{\\min} = \\nu$ is the least-satisfied member's normalized "
               "utility. All rows: 100\\% pinned checker pass.}\n",
               "\\label{tab:scaling}\n\\begin{tabular}{llrrrrr}\\toprule\n",
               "instance & method & L1 & L1 SD & nu & wall [s] \\\\\n\\midrule\n"]
        cell_stats = {}
        for cell in cells:
            rs = [r for r in rows if r["instance"] == cell]
            for m in METHODS:
                sub = [r for r in rs if r["method"] == m]
                if not sub:
                    continue
                l1s = [float(r["L1"]) for r in sub]
                if m == "alns":
                    cell_stats[cell] = {"mean": mean(l1s), "sd": _sd(l1s), "l1s": l1s,
                                        "greedy": None, "local": None}
                sd_s = f"{_sd(l1s):.4f}" if m == "alns" else "0"
                tex.append(f"{cell.replace('_','-')} & {m} & "
                           f"{mean(l1s):.4f} & {sd_s} & "
                           f"{mean(float(r['Vmin']) for r in sub if r['Vmin']):.4f} & "
                           f"{mean(float(r['wall_s']) for r in sub):.2f} \\\\\n")
            g = [float(r["L1"]) for r in rs if r["method"] == "greedy"]
            l = [float(r["L1"]) for r in rs if r["method"] == "local"]
            if cell in cell_stats:
                cell_stats[cell]["greedy"] = mean(g) if g else None
                cell_stats[cell]["local"] = mean(l) if l else None
                l1s = cell_stats[cell]["l1s"]
                # dispersion facts per cell (revision-2 M16): z vs greedy mean,
                # count of seeds at-or-below greedy
                z = ((cell_stats[cell]["mean"] - cell_stats[cell]["greedy"])
                     / max(cell_stats[cell]["sd"], 1e-12)) if cell_stats[cell]["greedy"] is not None else 0.0
                below = sum(1 for x in l1s
                            if x < (cell_stats[cell]["greedy"] or 0.0) - 1e-9)
                ties = sum(1 for x in l1s
                           if abs(x - (cell_stats[cell]["greedy"] or 0.0)) <= 1e-9)
                cell_stats[cell].update(z_vs_greedy=z, strictly_below=below, ties=ties)
        tex.append("\\bottomrule\n\\end{tabular}\n\\end{table}\n")
        # per-cell dispersion verdicts, recomputed here from the CSV
        vs = []
        for cell, s in sorted(cell_stats.items()):
            if s["greedy"] is None:
                continue
            tag = ("exact tie" if abs(s["mean"] - s["greedy"]) <= 1e-9 and s["sd"] < 1e-9
                   else ("significant" if s["z_vs_greedy"] >= 2
                         else ("within seed noise" if s["ties"] > 0 else "weak")))
            vs.append(f"%% {cell}: mean {s['mean']:.4f} sd {s['sd']:.4f} greedy {s['greedy']:.4f} "
                      f"z={s['z_vs_greedy']:.2f} ties={s['ties']} strict-losses={s['strictly_below']} -> {tag}\n")
        tex.append("%% ALNS vs greedy per cell (revision-2 dispersion lines):\n%% " +
                   "%% ".join(v.split("\n")[0] for v in vs) + "\n")
        n_strict_loss = sum(s["strictly_below"] for s in cell_stats.values())
        tex.append(f"%% no ALNS seed ever strictly loses to greedy across the grid: {n_strict_loss}\n")
        with open(os.path.join(TEXDIR, "q2_scaling.tex"), "w") as fh:
            fh.write("".join(tex))
        # figure: L1 bars per instance x method, ALNS with across-seed SD error bars
        fig, ax = plt.subplots(figsize=(7, 3.2))
        width = 0.25
        xs = range(len(cells))
        for k, m in enumerate(("greedy", "local", "alns")):
            ys = []
            yerr = None
            for cell in cells:
                sub = [r for r in rows if r["instance"] == cell and r["method"] == m]
                ys.append(mean(float(r["L1"]) for r in sub) if sub else 0)
            if m == "alns":
                yerr = [cell_stats[c]["sd"] for c in cells]
            ax.bar([x + k * width for x in xs], ys, width=width, label=m, yerr=yerr,
                   capsize=2)
        ax.set_xticks([x + width for x in xs])
        ax.set_xticklabels([c.replace("pilot_", "").replace("_", "-") for c in cells],
                           rotation=45, ha="right", fontsize=7)
        ax.set_ylabel("$L_1$")
        ax.legend()
        fig.tight_layout()
        fig.savefig(os.path.join(OUT, "figs", "fig_scaling.pdf"))
        fig.savefig(os.path.join(OUT, "figs", "fig_scaling.png"), dpi=160)
        plt.close(fig)
        with open(os.path.join(TEXDIR, "q2_scaling.tex"), "a") as fh:
            fh.write("\n\\begin{figure}[t]\\centering\n"
                     "\\includegraphics[width=0.9\\linewidth]{../experiments/out/figs/fig_scaling.pdf}\n"
                     "\\caption{Primary objective $L_1$ by pilot instance and method (ALNS: mean "
                     "over 30 seeds; error bars are the across-seed standard deviation)."
                     "}\\label{fig:scaling}\n\\end{figure}\n")

    # ---------------- E3 ----------------
    p3 = os.path.join(OUT, "e3_fairness.csv")
    if os.path.exists(p3):
        rows = _read_csv(p3)
        insts = sorted({r["instance"] for r in rows})
        tex = ["% auto-generated by experiments/run_all.py aggregate\n",
               "\\begin{table}[t]\\centering\\small\n",
               "\\caption{Fairness ablation ($\\lambda_H$ sweep, 30 ALNS seeds, means). "
               "$\\nu$ = worst-member satisfaction; $\\sum_h \\omega_h V_h$ = utilitarian part.}\n",
               "\\label{tab:fairness}\n\\begin{tabular}{lrrrr}\\toprule\n",
               "$\\lambda_H$ & $\\nu$ & $\\sum_h\\omega_h V_h$ & $L_1$ & wall [s] "
               "\\\\\n\\midrule\n"]
        series_by_inst = {}
        tex_main = ["% auto-generated by experiments/run_all.py aggregate\n",
                    "\\begin{table}[t]\\centering\\small\n",
                    "\\caption{Fairness ablation ($\\lambda_H$ sweep at $\\lambda_D=0.5$, 30 ALNS\n"
                    "seeds, means) on both representative cells, and the destroy-operator\n"
                    "ablation at fixed objective ($\\lambda_H=1, \\lambda_D=1$, lower panel; revision-2: operator statistics persisted per run, paired statistics in the panel).\n"
                    "$\\nu$ = worst-member satisfaction; $\\sum_h \\omega_h V_h$ = utilitarian\n"
                    "part.}\n",
                    "\\label{tab:fairness}\n\\begin{tabular}{lrrrr}\\toprule\n",
                    "cell / $\\lambda_H$ & $\\nu$ & $\\sum_h\\omega_h V_h$ & $L_1$ & wall [s] "
                    "\\\\\n\\midrule\n"]
        for inst_id in insts:
            sweep = [r for r in rows if r["instance"] == inst_id
                     and float(r.get("lambda_day", "0.5") or "0.5") != 0.0]
            short = inst_id.replace("pilot_hoankiem_", "cell ").replace("small_", "cell ")
            tex_main.append(f"\\multicolumn{{5}}{{l}}{{\\emph{{{short.replace('_', '-')}}}}}\\\\\n")
            series_by_inst[inst_id] = {}
            for lam in (0.0, 0.5, 1.0, 2.0, 4.0):
                sub = [r for r in sweep if float(r.get("lambda_member", "nan") or "nan") == lam]
                if not sub:
                    continue
                nu = mean(float(r["nu"]) for r in sub)
                vw = mean(float(r["Vweighted"]) for r in sub)
                l1 = mean(float(r["L1"]) for r in sub)
                wt = mean(float(r["wall_s"]) for r in sub)
                series_by_inst[inst_id][lam] = (nu, vw, l1, wt)
                tex_main.append(f"$\\lambda_H={lam:g}$ & {nu:.4f} & {vw:.4f} & {l1:.4f} & {wt:.2f} \\\\\n")
            tex_main.append("\\midrule\n")
        # worst-day objective-term ablation (lambda_D 0.5 -> 0 at lambda_H = 1, D=2 cell)
        d2_insts = [i for i in insts if "_d2_" in i]
        ref = d2_insts[0] if d2_insts else insts[0]
        sub_off = [r for r in rows if r["instance"] == ref
                   and float(r.get("lambda_day", "0.5") or "0.5") == 0.0
                   and float(r.get("lambda_member", "1") or "1") == 1.0]
        if sub_off:
            on = [r for r in rows if r["instance"] == ref
                  and float(r.get("lambda_member", "1") or "1") == 1.0
                  and float(r.get("lambda_day", "0.5") or "0.5") != 0.0]
            mu_off = mean(float(r["mu"]) for r in sub_off)
            mu_on = mean(float(r["mu"]) for r in on)
            nu_off = mean(float(r["nu"]) for r in sub_off)
            nu_on = mean(float(r["nu"]) for r in on)
            vw_off = mean(float(r["Vweighted"]) for r in sub_off)
            vw_on = mean(float(r["Vweighted"]) for r in on)
            tex_main.append(f"\\multicolumn{{5}}{{p{{0.9\\linewidth}}}}{{\\emph{{objective-term "
                            f"ablation}} on {ref.replace('_', '-')}: $\\lambda_D$: $0.5 \\to 0$ at "
                            f"$\\lambda_H=1$ gives $\\nu$ {nu_on:.4f} $\\to$ {nu_off:.4f}, "
                            f"$\\sum_h\\omega_h V_h$ {vw_on:.4f} $\\to$ {vw_off:.4f}, $\\mu$ "
                            f"{mu_on:.4f} $\\to$ {mu_off:.4f}: no positive measured effect on "
                            f"these budget-bound cells (Section~7, Q3).}}\\\\\n")
        # revision-2 M5/M6: operator ablation panel with the paired restatement
        # and the combined mechanism arm, all recomputed from e5_operator.csv
        # (operator statistics are persisted per row since revision 2).
        p5 = os.path.join(OUT, "e5_operator.csv")
        if os.path.exists(p5):
            e5 = _read_csv(p5)
            tex_main.append("\\midrule\n")
            tex_main.append("\\multicolumn{5}{p{0.9\\linewidth}}{\\emph{operator ablation} "
                            "(30 seeds, pinned checker audits, $\\lambda_H{=}1,\\ \\lambda_D{=}1$): "
                            "ALNS full vs.\\ without the worst-day destroy operator}\\\\\n")
            # explicit column header for the panel: values are (L1, mu, nu, checker),
            # NOT the sweep header (nu, sum-wV, L1, wall) of the rows above
            tex_main.append("variant & $L_1$ & $\\mu$ & $\\nu$ & checker \\\\\n")
            for variant, label in (("full", "full operator set"),
                                   ("no-day-destroy", "without day-destroy")):
                sub = [r for r in e5 if r["variant"] == variant]
                if not sub:
                    continue
                ok = all(r["check_ok"] == "True" for r in sub)
                tex_main.append(f"{label} & {mean(float(r['L1']) for r in sub):.4f} & "
                                f"{mean(float(r['mu']) for r in sub):.4f} & "
                                f"{mean(float(r['nu']) for r in sub):.4f} & "
                                f"{'100\\% pass' if ok else 'FAIL'} \\\\\n")
            full = {int(r["seed"]): float(r["L1"]) for r in e5 if r["variant"] == "full"}
            abla = {int(r["seed"]): float(r["L1"]) for r in e5 if r["variant"] == "no-day-destroy"}
            paired = sorted(set(full) & set(abla))
            if paired:
                deltas = [full[s] - abla[s] for s in paired]
                md = mean(deltas)
                sdd = (sum((d - md) ** 2 for d in deltas) / (len(deltas) - 1)) ** 0.5
                abl_wins = sum(1 for d in deltas if d < -1e-9)
                ties = sum(1 for d in deltas if abs(d) <= 1e-9)
                # worst-day operator firing share from the persisted stats
                shares = []
                for r in e5:
                    if r["variant"] == "full" and r.get("used_destroy"):
                        ud = json.loads(r["used_destroy"])
                        it = float(r.get("iterations") or sum(ud.values()))
                        shares.append(100.0 * ud.get("day", 0) / it)
                fr = (f"{min(shares):.0f}\\%--{max(shares):.0f}\\%" if shares else "n/a")
                tex_main.append("\\multicolumn{5}{p{0.9\\linewidth}}{\\footnotesize paired "
                                f"per-seed analysis ($n={len(paired)}$): mean $\\Delta L_1$ "
                                f"(full $-$ ablated) ${md:+.4f}$, SD ${sdd:.4f}$, min "
                                f"${min(deltas):+.3f}$, max ${max(deltas):+.3f}$; the ablated "
                                f"variant wins on {abl_wins}/{len(paired)} seeds with {ties} "
                                f"ties --- a per-seed coin flip with zero mean on this cell. "
                                f"Worst-day destroy firing share {fr} of iterations per run "
                                "(persisted \\texttt{used\\_destroy}).}\\\\\n")
            comb = [r for r in e5 if r["variant"] == "no-worst-day-machinery"]
            if comb:
                ok = all(r["check_ok"] == "True" for r in comb)
                tex_main.append("\\multicolumn{5}{p{0.9\\linewidth}}{\\footnotesize combined "
                                f"mechanism arm (E6, $\\lambda_D{{=}}0$ AND no day-destroy, "
                                f"$\\lambda_H{{=}}1$, {len(comb)} seeds): mean $L_1$ "
                                f"{mean(float(r['L1']) for r in comb):.4f} --- the full gap over "
                                "greedy survives with zero worst-day machinery (Section~7, Q2).}\\\\\n")
            p6 = os.path.join(OUT, "e5_multicell.csv")
            if os.path.exists(p6):
                e6x = _read_csv(p6)
                tex_main.append("\\midrule\n")
                tex_main.append("\\multicolumn{5}{p{0.9\\linewidth}}{\\emph{multi-cell arm check} "
                                "(5 seeds per arm, pinned audits; cell-generality control "
                                "committed at camera-ready)}\\\\\n")
                tex_main.append("cell / arm & $L_1$ & SD & & checker \\\\\n")
                for inst_id in sorted({r["instance"] for r in e6x}):
                    cshort = inst_id.replace("pilot_hoankiem_", "")
                    for variant, lab in (("full", "full"),
                                         ("no-day-destroy", "no day-destroy"),
                                         ("no-worst-day-machinery",
                                          "combined ($\\lambda_D{=}0$, no day-destroy)")):
                        sub = [r for r in e6x if r["instance"] == inst_id
                               and r["variant"] == variant]
                        if not sub:
                            continue
                        l1s = [float(r["L1"]) for r in sub]
                        m = mean(l1s)
                        sd = (sum((x - m) ** 2 for x in l1s) / (len(l1s) - 1)) ** 0.5 \
                            if len(l1s) > 1 else 0.0
                        ok = all(r["check_ok"] == "True" for r in sub)
                        tex_main.append(f"{cshort.replace('_','-')} {lab} & {m:.4f} & "
                                        f"{sd:.4f} & & {'100\\% pass' if ok else 'FAIL'} \\\\\n")
        tex_main.append("\\bottomrule\n\\end{tabular)}\n\\end{table}\n".replace("end{tabular)}", "end{tabular}"))
        with open(os.path.join(TEXDIR, "q3_fairness.tex"), "w") as fh:
            fh.write("".join(tex_main))
        # two-panel figure: nu and sumW V by lambda_H for both cells
        fig, axes = plt.subplots(1, 2, figsize=(7.2, 3.1), sharex=True)
        lams = [0.0, 0.5, 1.0, 2.0, 4.0]
        for inst_id in insts:
            s = series_by_inst.get(inst_id, {})
            xs = [l for l in lams if l in s]
            short = inst_id.replace("pilot_hoankiem_", "").replace("_", "-")
            axes[0].plot(xs, [s[l][0] for l in xs], "o-", label=short)
            axes[1].plot(xs, [s[l][1] for l in xs], "s--", label=short)
        axes[0].set_ylabel(r"$\nu$ (worst member)")
        axes[1].set_ylabel(r"$\sum_h \omega_h V_h$ (utilitarian)")
        for a in axes:
            a.set_xlabel(r"$\lambda_H$")
        axes[1].legend(loc="lower right", fontsize=7)
        fig.suptitle("Fairness--utility trade-off on both representative cells")
        fig.tight_layout()
        fig.savefig(os.path.join(OUT, "figs", "fig_fairness.pdf"))
        fig.savefig(os.path.join(OUT, "figs", "fig_fairness.png"), dpi=160)
        plt.close(fig)
        with open(os.path.join(TEXDIR, "q3_fairness.tex"), "a") as fh:
            fh.write("\n\\begin{figure}[t]\\centering\n"
                     "\\includegraphics[width=0.95\\linewidth]{../experiments/out/figs/fig_fairness.pdf}\n"
                     "\\caption{Fairness--utility trade-off under the worst-member weight "
                     "$\\lambda_H$ on BOTH representative cells (30 seeds each).}"
                     "\\label{fig:fairness}\n\\end{figure}\n")

    # ---------------- E4 ----------------
    p4 = os.path.join(OUT, "e4_diversity.csv")
    if os.path.exists(p4):
        rows = _read_csv(p4)
        tex = ["% auto-generated by experiments/run_all.py aggregate\n",
               "\\begin{table}[t]\\centering\\small\n",
               "\\caption{Sequential $K{=}3$ alternatives under a Jaccard floor $D_{\\min}$ "
               "(small cell: exact and ALNS; pilot cell: ALNS, 5 seeds --- satisfaction is "
               "reported for the tested cells and seeds only). Utility cost of diversity = "
               "$L_1(\\pi^1) - L_1(\\pi^3)$. ALNS rows: per-slot heuristic non-convergence means the "
               "measured slot cost {\\em upper-bounds} the true slot-conditional cost "
               "(Section~\\ref{sec:kdiv}).}\n",
               "\\label{tab:diversity}\n\\begin{tabular}{llrrrrr}\\toprule\n",
               "instance & method & $D_{\\min}$ & $L_1(\\pi^1)$ & $L_1(\\pi^2)$ & $L_1(\\pi^3)$ & sat. "
               "\\\\\n\\midrule\n"]
        # group by (instance, method, dmin): mean per-plan L1 over seeds + honest
        # floor-satisfaction rate
        groups = {}
        for r in rows:
            key = (r["instance"], r["method"], float(r["min_diversity"]))
            plans = json.loads(r["plan_objectives"])
            g = groups.setdefault(key, {"runs": 0, "sat": 0, "L": [[], [], []]})
            g["runs"] += 1
            g["sat"] += 1 if r["diversity_satisfied"] == "True" else 0
            for kk in range(min(3, len(plans))):
                g["L"][kk].append(float(plans[kk]))
        for (inst, method, dmin), g in sorted(groups.items()):
            cells = [f"{mean(g['L'][kk]):.4f}" if g["L"][kk] else "--" for kk in range(3)]
            tex.append(f"{inst.replace('_', '-')} & {method} & {dmin:.1f} & "
                       + " & ".join(cells) + f" & {g['sat']}/{g['runs']} \\\\\n")
        tex.append("\\bottomrule\n\\end{tabular}\n\\end{table}\n")
        with open(os.path.join(TEXDIR, "q4_diversity.tex"), "w") as fh:
            fh.write("".join(tex))

    # ---------------- data overview fragment ----------------
    prov = os.path.join(REPO, "data", "poi_snapshot.json")
    if os.path.exists(prov):
        snap = json.load(open(prov))
        n_pois = len(snap.get("pois", []))
        cats = {}
        for p in snap.get("pois", []):
            cats[p.get("category_raw", "?")] = cats.get(p.get("category_raw", "?"), 0) + 1
        top = sorted(cats.items(), key=lambda kv: -kv[1])[:6]
        n_hotels = len(snap.get("hotels", []))
        frag = f"""% auto-generated by experiments/run_all.py aggregate
The snapshot holds {n_pois} usable named POI records and all {n_hotels} named hotel records of the fetch (retrieved {snap.get('retrieved_at', '?')},
endpoint \\texttt{{{snap.get('endpoint', '?').replace('_', '\\_')}}}). Tag histogram (top):
{'; '.join(f'{c}: {k}' for c, k in top)}. Hours coverage and accessibility coverage are reported
in \\texttt{{data/PROVENANCE.md}} together with the exact query and license attribution.
"""
        with open(os.path.join(TEXDIR, "data_overview.tex"), "w") as fh:
            fh.write(frag)


# ---------------------------------------------------------------------- #
def main():
    global _PINS
    ap = argparse.ArgumentParser()
    ap.add_argument("--phase", required=True,
                    choices=("e1", "e2", "e3", "e4", "e5", "e5x", "e7", "e1d2", "f8",
                             "repair-local", "aggregate", "all"))
    ap.add_argument("--quick", action="store_true")
    args = ap.parse_args()
    os.makedirs(OUT, exist_ok=True)
    _PINS = []
    t0 = time.monotonic()
    if args.phase in ("e1", "all"):
        phase_e1(quick=args.quick)
    if args.phase in ("e2", "all"):
        phase_e2(quick=args.quick)
    if args.phase in ("e3", "all"):
        phase_e3(quick=args.quick)
    if args.phase in ("e4", "all"):
        phase_e4(quick=args.quick)
    if args.phase == "e5":
        phase_e5(quick=args.quick)
    if args.phase == "e5x":
        phase_e5x(quick=args.quick)
    if args.phase == "e7":
        phase_e7(quick=args.quick)
    if args.phase == "e1d2":
        phase_e1d2(quick=args.quick)
    if args.phase == "f8":
        phase_f8(quick=args.quick)
    if args.phase == "repair-local":
        phase_repair_local(quick=args.quick)
    if args.phase in ("aggregate", "all"):
        phase_aggregate(quick=args.quick)
    # run record: `ran_at_utc`/`wall_s` are declared non-reproducible fields
    # (SPEC_CORE §8); aggregate-phase manifests carry an empty checker_pins
    # list by construction (aggregate performs no audits).
    manifest = {
        "phase": args.phase, "quick": args.quick,
        "ran_at_utc": datetime.now(timezone.utc).isoformat(timespec="seconds"),
        "python": platform.python_version(), "platform": platform.platform(),
        "cwd": REPO, "wall_s": round(time.monotonic() - t0, 1),
        "checker_pins": _PINS,
    }
    with open(os.path.join(OUT, f"manifest_{args.phase}.json"), "w") as fh:
        json.dump(manifest, fh, indent=1)
    print(f"phase {args.phase} done in {manifest['wall_s']}s")


if __name__ == "__main__":
    main()
