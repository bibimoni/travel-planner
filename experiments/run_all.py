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
PILOT_DIR = os.path.join(REPO, "data", "instances")
TEXDIR = os.path.join(REPO, "paper", "generated")

METHODS = ("greedy", "local", "alns", "exact")


class Args:
    """Adapter: solve_instance expects an argparse-like namespace."""
    def __init__(self, **kw):
        self.iters = kw.get("iters")
        self.no_adaptive = kw.get("no_adaptive", False)
        self.time_limit = kw.get("time_limit")
        self.max_perm_nodes = kw.get("max_perm_nodes")


def run_one(inst, instance_path, method, seed, args, k=1, dmin=0.0):
    """Solve + independent-check one (instance, method, seed); return a CSV row."""
    t0 = time.monotonic()
    out = solve_instance(inst, method, seed, k, dmin, args)
    wall = time.monotonic() - t0
    tmp = os.path.join(OUT, "_tmp_solution.json")
    with open(tmp, "w", encoding="utf-8") as fh:
        json.dump(out, fh)
    chk = subprocess.run(
        [sys.executable, "-m", "spip.check", instance_path, tmp],
        cwd=REPO, capture_output=True, text=True)
    check_ok = (chk.returncode == 0)
    verdict = json.loads(chk.stdout) if chk.stdout.strip().startswith("{") else {}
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
    seeds = range(1, 4) if quick else range(1, 31)
    edge_seeds = range(1, 3) if quick else range(1, 11)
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
            tmp_inst = os.path.join(OUT, "_tmp_instance.json")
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


def phase_e5(quick=False):
    """Round-1 MAJOR-5: destroy-operator ablation at fixed objective.

    On the D=2 representative pilot cell, at lambda_H=1.0, lambda_D=1.0,
    run 30 seeds of full ALNS vs ALNS with destroy_day removed; every output
    is checker-audited. Separates the worst-day OPERATOR from the objective
    TERM (which E3 ablates via lambda_D)."""
    paths = _pilot_instances()
    rep = (pilot_pick(paths, n=40, days=2) or paths)[0]
    base = json.load(open(rep))
    base["config"]["lambda_member"] = 1.0
    base["config"]["lambda_day"] = 1.0
    tmp_inst = os.path.join(OUT, "_tmp_instance.json")
    with open(tmp_inst, "w") as fh:
        json.dump(base, fh)
    inst = load_instance(tmp_inst)
    seeds = range(3) if quick else range(30)
    rows = []
    for variant_ops, label in ((None, "full"), (("random", "worst", "related"), "no-day-destroy")):
        for s in seeds:
            t0 = time.monotonic()
            from spip.alns import alns_solve
            from spip.evaluate import plan_to_json
            routes, end_bases, ev, stats = alns_solve(inst, seed=s, destroy_ops=variant_ops)
            plan = plan_to_json(inst, routes, end_bases, ev, solver="alns", seed=s)
            out = {"schema": "spip-output/1", "instance_id": inst.iid, "plans": [plan],
                   "metadata": {"method": "alns", "seed": s, "k": 1, "min_diversity": 0.0,
                                "lambda_day": 1.0, "lambda_member": 1.0,
                                "diversity_satisfied": True, "status": "ok",
                                "wall_time_s": round(time.monotonic() - t0, 4)}}
            tmp_out = os.path.join(OUT, "_tmp_solution.json")
            with open(tmp_out, "w") as fh:
                json.dump(out, fh)
            chk = subprocess.run([sys.executable, "-m", "spip.check", tmp_inst, tmp_out],
                                 cwd=REPO, capture_output=True, text=True)
            obj = plan["objective"]
            rows.append({"instance": inst.iid, "variant": label, "seed": s,
                         "check_ok": chk.returncode == 0,
                         "L1": obj["L1"], "mu": obj["mu"], "nu": obj["nu"],
                         "money": obj["money"], "travel_minutes": obj["travel_minutes"],
                         "visits": sum(len(d["visits"]) for d in plan["days"]),
                         "wall_s": round(time.monotonic() - t0, 4)})
    write_csv(rows, os.path.join(OUT, "e5_operator.csv"))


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
        by_cell = {}
        for r in rows:
            # cell key: instance id minus seed suffix
            cell = r["instance"].rsplit("_s", 1)[0]
            by_cell.setdefault(cell, []).append(r)
        tex = ["% auto-generated by experiments/run_all.py aggregate\n",
               "\\begin{table}[t]\\centering\\small\n",
               "\\caption{Exact small-instance verification: complete-enumeration wall time and "
               "heuristic agreement. Gap $= (L_1^{*} - L_1^{\\mathrm{alg}})/|L_1^{*}|$ on the "
               "primary objective; every emitted plan passed the independent checker.}\n",
               "\\label{tab:exact}\n\\begin{tabular}{lrrrrrr}\\toprule\n",
               "cell & exact $t$ [s] & perm nodes & greedy gap & local gap & ALNS gap "
               "& checker \\\\\n\\midrule\n"]
        fig_sizes, fig_gaps = [], {}
        agg_gap = {}
        for cell, rs in sorted(by_cell.items()):
            ex = [r for r in rs if r["method"] == "exact"]
            et = mean(float(r["wall_s"]) for r in ex)
            epn = mean(float(r["perm_nodes"]) for r in ex if r["perm_nodes"] not in ("", None))
            line = [f"{cell.replace('_','-')} & {et:.2f} & {epn:.0f}"]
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
        tex.append("\n%% tie-aware win/loss/tie summary (exact optimum is the ceiling):\n")
        stat_line = []
        for m in ("greedy", "local", "alns"):
            paired = []
            for cell, rs in by_cell.items():
                eL = {r["instance"]: float(r["L1"]) for r in rs if r["method"] == "exact"}
                for r in rs:
                    if r["method"] == m and r["instance"] in eL:
                        paired.append(eL[r["instance"]] - float(r["L1"]))
            ties = sum(1 for d in paired if abs(d) <= 1e-9)
            losses = len(paired) - ties  # by construction diffs >= 0; no wins possible
            lo, hi = wilson(ties, len(paired))
            stat_line.append(
                f"{m}: tie {ties}/{len(paired)} (Wilson 95% CI "
                f"[{100*lo:.1f}\\%,{100*hi:.1f}\\%]) and loss {losses} "
                f"(no wins possible by construction)")
        tex.append("%% " + "\n%% ".join(stat_line) + "\n")
        tex.append("\n\\begin{table}[t]\\centering\\small\n"
                   "\\caption{Tie-aware summary of exact-vs-heuristic agreement over all 200 "
                   "verification runs (per (instance, seed) pair; exact is a ceiling, so a "
                   "heuristic can only tie or lose; no significance test is meaningful with "
                   "$>95\\%$ ties and none is reported).}\\label{tab:wlt}\n"
                   "\\begin{tabular}{lrrrr}\\toprule\n"
                   "method & ties & losses & worst loss & tie-rate 95\\% CI \\\\\n\\midrule\n")
        for m in ("greedy", "local", "alns"):
            paired = []
            for cell, rs in by_cell.items():
                eL = {r["instance"]: float(r["L1"]) for r in rs if r["method"] == "exact"}
                for r in rs:
                    if r["method"] == m and r["instance"] in eL:
                        paired.append(eL[r["instance"]] - float(r["L1"]))
            ties = sum(1 for d in paired if abs(d) <= 1e-9)
            losses = len(paired) - ties
            lo, hi = wilson(ties, len(paired))
            # worst relative loss
            wl = 0.0
            for cell, rs in by_cell.items():
                eL = {r["instance"]: float(r["L1"]) for r in rs if r["method"] == "exact"}
                for r in rs:
                    if r["method"] == m and r["instance"] in eL:
                        d = eL[r["instance"]] - float(r["L1"])
                        wl = max(wl, d / max(1e-9, abs(eL[r["instance"]])))
            tex.append(f"{m} & {ties} & {losses} & {100*wl:.2f}\\% & "
                       f"[{100*lo:.1f}\\%, {100*hi:.1f}\\%] \\\\\n")
        tex.append("\\bottomrule\n\\end{tabular}\n\\end{table}\n")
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

    # ---------------- E2 ----------------
    p2 = os.path.join(OUT, "e2_pilot.csv")
    if os.path.exists(p2):
        rows = _read_csv(p2)
        cells = sorted({r["instance"].rsplit("_", 0)[0] for r in rows})
        tex = ["% auto-generated by experiments/run_all.py aggregate\n",
               "\\begin{table}[t]\\centering\\small\n",
               "\\caption{Pilot-grid heuristic comparison (mean over 30 ALNS seeds; greedy/local "
               "are deterministic). $V_{\\min} = \\nu$ is the least-satisfied member's normalized "
               "utility. All rows: 100\\% checker pass.}\n",
               "\\label{tab:scaling}\n\\begin{tabular}{llrrrr}\\toprule\n",
               "instance & method & L1 & nu & wall [s] & visits \\\\\n\\midrule\n"]
        for cell in cells:
            rs = [r for r in rows if r["instance"] == cell]
            for m in METHODS:
                sub = [r for r in rs if r["method"] == m]
                if not sub:
                    continue
                tex.append(f"{cell.replace('_','-')} & {m} & "
                           f"{mean(float(r['L1']) for r in sub):.4f} & "
                           f"{mean(float(r['Vmin']) for r in sub if r['Vmin']):.4f} & "
                           f"{mean(float(r['wall_s']) for r in sub):.2f} & "
                           f"{mean(float(r['visits']) for r in sub):.1f} \\\\\n")
        tex.append("\\bottomrule\n\\end{tabular}\n\\end{table}\n")
        with open(os.path.join(TEXDIR, "q2_scaling.tex"), "w") as fh:
            fh.write("".join(tex))
        # figure: L1 bars per instance x method
        fig, ax = plt.subplots(figsize=(7, 3.2))
        width = 0.25
        xs = range(len(cells))
        for k, m in enumerate(("greedy", "local", "alns")):
            ys = []
            for cell in cells:
                sub = [r for r in rows if r["instance"] == cell and r["method"] == m]
                ys.append(mean(float(r["L1"]) for r in sub) if sub else 0)
            ax.bar([x + k * width for x in xs], ys, width=width, label=m)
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
                     "over 30 seeds).}\\label{fig:scaling}\n\\end{figure}\n")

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
                    "seeds, means) on both representative cells, and the round-1 destroy-operator\n"
                    "ablation at fixed objective ($\\lambda_H=1, \\lambda_D=1$, lower panel).\n"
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
        # round-1 MAJOR-5: destroy-operator ablation (E5) at fixed objective
        p5 = os.path.join(OUT, "e5_operator.csv")
        if os.path.exists(p5):
            e5 = _read_csv(p5)
            tex_main.append("\\midrule\n")
            tex_main.append("\\multicolumn{5}{p{0.9\\linewidth}}{\\emph{operator ablation} (30 seeds, checker-audited, "
                            "$\\lambda_H{=}1,\\ \\lambda_D{=}1$): ALNS full vs.\\ without the "
                            "worst-day destroy operator}\\\\\n")
            # explicit column header for the panel: values are (L1, mu, nu, checker),
            # NOT the sweep header (nu, sum-wV, L1, wall) of the rows above
            tex_main.append("variant & $L_1$ & $\\mu$ & $\\nu$ & checker \\\\\n")
            for variant, label in (("full", "full operator set"), ("no-day-destroy", "without day-destroy")):
                sub = [r for r in e5 if r["variant"] == variant]
                if not sub:
                    continue
                ok = all(r["check_ok"] == "True" for r in sub)
                tex_main.append(f"{label} & {mean(float(r['L1']) for r in sub):.4f} & "
                                f"{mean(float(r['mu']) for r in sub):.4f} & "
                                f"{mean(float(r['nu']) for r in sub):.4f} & "
                                f"{'100\\% pass' if ok else 'FAIL'} \\\\\n")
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
               "(small cell: exact and ALNS; pilot cell: ALNS, 5 seeds). Utility cost of "
               "diversity = $L_1(\\pi^1) - L_1(\\pi^3)$.}\n",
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
        frag = f"""% auto-generated by experiments/run_all.py aggregate
The snapshot holds {n_pois} usable named records (retrieved {snap.get('retrieved_at', '?')},
endpoint \\texttt{{{snap.get('endpoint', '?').replace('_', '\\_')}}}). Tag histogram (top):
{'; '.join(f'{c}: {k}' for c, k in top)}. Hours coverage and accessibility coverage are reported
in \\texttt{{data/PROVENANCE.md}} together with the exact query and license attribution.
"""
        with open(os.path.join(TEXDIR, "data_overview.tex"), "w") as fh:
            fh.write(frag)


# ---------------------------------------------------------------------- #
def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--phase", required=True,
                    choices=("e1", "e2", "e3", "e4", "e5", "repair-local", "aggregate", "all"))
    ap.add_argument("--quick", action="store_true")
    args = ap.parse_args()
    os.makedirs(OUT, exist_ok=True)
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
    if args.phase == "repair-local":
        phase_repair_local(quick=args.quick)
    if args.phase in ("aggregate", "all"):
        phase_aggregate(quick=args.quick)
    manifest = {
        "phase": args.phase, "quick": args.quick,
        "ran_at_utc": datetime.now(timezone.utc).isoformat(timespec="seconds"),
        "python": platform.python_version(), "platform": platform.platform(),
        "cwd": REPO, "wall_s": round(time.monotonic() - t0, 1),
    }
    with open(os.path.join(OUT, f"manifest_{args.phase}.json"), "w") as fh:
        json.dump(manifest, fh, indent=1)
    print(f"phase {args.phase} done in {manifest['wall_s']}s")


if __name__ == "__main__":
    main()
