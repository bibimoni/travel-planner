"""Revision-2 E4/E8: full-grid 1e-9 re-verification after the D1 determinism
fix, and the committed --row re-audit utility (M14).

--full (per phase):  python3 experiments/reverify_full_grid.py --full-phase e1 \
        --baseline /tmp/rev2_baseline --report /tmp/rr_e1.json
    Reruns every (instance, method, seed) of the phase through the post-M1
    code path with pinned checker audits and diffs every non-timing column
    against the pre-revision baseline CSVs (float columns at <=1e-9).

--row: |python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n20_d1_p4,alns,10 \
        [--csv e3_fairness.csv] [--lam LAM_MEMBER,LAM_DAY] [--dmin X] [--variant V]|
    Re-derives exactly one committed CSV row (any of e1/e1d2/e2/e3/e4/e5/e7/f8,
    disambiguated by `--csv` and the row's lambda/dmin/variant columns),
    re-audits it with the pinned checker, and diffs every non-timing column at
    1e-9 (empty CSV cells normalize against rerun Nones). FAIL-CLOSED: exit 2
    whenever the key resolves to zero or more than one row — an audit tool must
    error on unresolved ambiguity, never pick a first match. Exit 0 iff checker
    passes and the row reproduces.
"""

from __future__ import annotations

import csv
import json
import os
import re
import sys
import tempfile

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, REPO)
sys.path.insert(0, os.path.join(REPO, "experiments"))

import run_all  # noqa: E402
import gen_small  # noqa: E402
import gen_f8  # noqa: E402
from spip.schema import load_instance  # noqa: E402
from spip.solve import solve_instance  # noqa: E402

TIMING_COLS = {"wall_s"}
NUM_TOL = 1e-9

PHASE_CSV = {"e1": "e1_exact.csv", "e2": "e2_pilot.csv", "e3": "e3_fairness.csv",
             "e4": "e4_diversity.csv", "e5": "e5_operator.csv", "e7": "e7_compute_control.csv",
             "e1d2": "e1_day2.csv", "f8": "e_f8.csv"}
PHASE_FN = {"e1": "phase_e1", "e2": "phase_e2", "e3": "phase_e3", "e4": "phase_e4",
            "e5": "phase_e5", "e7": "phase_e7", "e1d2": "phase_e1d2", "f8": "phase_f8"}

KEYS = {"e1": ("instance", "method", "seed"), "e2": ("instance", "method", "seed"),
        "e3": ("instance", "method", "seed", "lambda_member", "lambda_day"),
        "e4": ("instance", "method", "seed", "min_diversity"),
        "e5": ("instance", "variant", "seed"),
        "e7": ("instance", "variant", "seed"),
        "e1d2": ("instance", "method", "seed"), "f8": ("instance", "method")}


def read_csv(path):
    with open(path, newline="", encoding="utf-8") as fh:
        return list(csv.DictReader(fh))


def cell_diffs(base, new):
    """Per-column (key, col, base_val, new_val, absdiff) discrepancies."""
    diffs = []
    for col in base:
        if col not in new or col in TIMING_COLS:
            continue
        b, n = base[col], new[col]
        b, n = str(b), str(n)  # CSV cells are strings; rerun rows carry raw values
        if b == n:
            continue
        if b == '' and n in ('None', ''):
            continue  # empty committed cell vs absent rerun value (same semantic: no value)
        ad = _num_diff(b, n)
        if ad is not None and ad <= NUM_TOL * max(1.0, abs(_safe_float(b)),
                                                abs(_safe_float(n))):
            continue
        diffs.append((col, b, n, ad))
    return diffs


def _safe_float(x):
    try:
        return float(x)
    except (TypeError, ValueError):
        return 0.0


def _num_diff(b, n):
    """Numeric diff for scalars and for JSON lists of numbers; None if the
    values are not numeric-shaped (then the diff is recorded verbatim)."""
    try:
        return abs(float(b) - float(n))
    except (TypeError, ValueError):
        pass
    try:  # list-of-numbers columns (e.g. plan_objectives)
        lb, ln = json.loads(b), json.loads(n)
        if (isinstance(lb, list) and isinstance(ln, list) and len(lb) == len(ln)
                and lb and all(isinstance(x, (int, float)) for x in lb + ln)):
            return max(abs(float(x) - float(y)) for x, y in zip(lb, ln))
    except (json.JSONDecodeError, TypeError):
        pass
    return None


def full_phase(phase, baseline_dir, report_path, out_root=None):
    """Rerun `phase` into a scratch OUT and diff its CSV against baseline."""
    out_tmp = out_root or tempfile.mkdtemp(prefix=f"reverify_{phase}_")
    run_all.OUT = out_tmp
    run_all._PINS = []
    getattr(run_all, PHASE_FN[phase])(quick=False)
    new_rows = read_csv(os.path.join(out_tmp, PHASE_CSV[phase]))
    base_rows = read_csv(os.path.join(baseline_dir, PHASE_CSV[phase]))
    keys = KEYS[phase]

    def key(r):
        return tuple(str(r[k]) for k in keys)

    base_idx = {key(r): r for r in base_rows}
    new_idx = {key(r): r for r in new_rows}
    compared, missing, changed = 0, [], []
    cells_checked = 0
    max_abs = 0.0
    for k, br in base_idx.items():
        nr = new_idx.get(k)
        if nr is None:
            missing.append(k)
            continue
        compared += 1
        for col, b, n, ad in cell_diffs(br, nr):
            cells_checked += 1
            if ad:
                max_abs = max(max_abs, ad)
            changed.append({"key": k, "column": col, "baseline": b, "rerun": n,
                            "abs_diff": ad})
    added = [k for k in new_idx if k not in base_idx]
    pins_all_pass = all(p["exit"] == 0 for p in run_all._PINS)
    report = {"phase": phase, "csv": PHASE_CSV[phase], "baseline_rows": len(base_rows),
              "rerun_rows": len(new_rows), "compared_keys": compared,
              "missing_in_rerun": missing, "added_in_rerun": added,
              "changed_cells": changed, "max_abs_numeric_diff": max_abs,
              "checker_pins": len(run_all._PINS), "checker_pins_all_pass": pins_all_pass}
    with open(report_path, "w") as fh:
        json.dump(report, fh, indent=1)
    print(json.dumps({k: v for k, v in report.items() if k != "changed_cells"}, indent=1))
    print(f"changed cells: {len(changed)}")
    return report


# ---------------------------------------------------------------------- #
# --row re-audit
# ---------------------------------------------------------------------- #

def _n_of(iid):
    m = re.search(r"_n(\d+)_", iid)
    return int(m.group(1))


def _pilot_path(iid):
    return os.path.join(REPO, "data", "instances", f"{iid}.json")


def _small_path(iid, day2=False):
    d = "small_instances_day2" if day2 else "small_instances"
    return os.path.join(REPO, "experiments", d, f"{iid}.json")


def rederive_row(inst_id, method, seed, ctx=None):
    """Re-run one committed row with pinned audit. ctx: dict carrying the
    disambiguators found in the committed row (lambda_member/day for e3/e5,
    min_diversity+k for e4, variant for e5/e7)."""
    ctx = ctx or {}
    seed = int(seed)
    tmp_dir = tempfile.mkdtemp(prefix="rowaudit_")
    run_all.OUT = tmp_dir
    run_all._PINS = []
    args = run_all.Args(time_limit=(120.0 if _n_of(inst_id) == 10 else 60.0))
    day2 = inst_id.startswith("small2_")
    if inst_id.startswith(("f8_", "f8_contradiction_")):
        path = os.path.join(run_all.F8_DIR, inst_id + ".json")
    elif inst_id.startswith("small"):
        path = _small_path(inst_id, day2)
        if not os.path.exists(path):  # on-demand regeneration (deterministic)
            os.makedirs(os.path.dirname(path), exist_ok=True)
            n = _n_of(inst_id)
            s = int(inst_id.rsplit("_s", 1)[1])
            d = 2 if day2 else int(re.search(r"_d(\d)_", inst_id).group(1))
            inst_raw = (gen_small.gen_small(n, d, 2, s, day2_binding=day2))
            with open(path, "w") as fh:
                json.dump(inst_raw, fh, indent=1)
    else:
        path = _pilot_path(inst_id)
    inst = load_instance(path)
    if "variant" in ctx:  # e5 / e7 arm row
        lam_d, lam_h, ops = run_all.E5_ARMS.get(ctx["variant"], (None, None, None))
        if lam_d is None:
            lam_d, lam_h = float(ctx["lambda_day"]), float(ctx["lambda_member"])
            ops = None
        with open(path, encoding="utf-8") as fh:
            base = json.load(fh)
        base["config"]["lambda_member"] = lam_h
        base["config"]["lambda_day"] = lam_d
        tmp_inst = run_all._scratch("instance")
        with open(tmp_inst, "w") as fh:
            json.dump(base, fh)
        inst = load_instance(tmp_inst)
        iters = int(ctx["iters_requested"]) if ctx.get("iters_requested") else None
        row = run_all.alns_arm_row(inst, tmp_inst, {"variant": ctx["variant"]},
                                   lam_d, lam_h, ops, iters, seed)
        path = tmp_inst
        return row, run_all._PINS[-1]
    if "lambda_member" in ctx:  # e3 grid row
        with open(path, encoding="utf-8") as fh:
            base = json.load(fh)
        base["config"]["lambda_member"] = float(ctx["lambda_member"])
        base["config"]["lambda_day"] = float(ctx["lambda_day"])
        tmp_inst = run_all._scratch("instance")
        with open(tmp_inst, "w") as fh:
            json.dump(base, fh)
        inst = load_instance(tmp_inst)
        row = run_all.run_one(inst, tmp_inst, method, seed, args)
        return row, run_all._PINS[-1]
    k = int(ctx.get("k", 1))
    dmin = float(ctx.get("min_diversity", 0.0))
    row = run_all.run_one(inst, path, method, seed, args, k=k, dmin=dmin)
    return row, run_all._PINS[-1]


def find_committed_row(inst_id, method, seed, selectors=None):
    """Locate exactly one committed CSV row. selectors may carry csv /
    lambda_member / lambda_day / min_diversity / variant. FAIL-CLOSED: errors
    unless exactly one row survives."""
    selectors = selectors or {}
    found = []
    for phase, csvname in PHASE_CSV.items():
        p = os.path.join(run_all.OUT, csvname)
        if not os.path.exists(p):
            p = os.path.join(REPO, "experiments", "out", csvname)
        if not os.path.exists(p):
            continue
        if selectors.get("csv") and csvname != selectors["csv"]:
            continue
        for r in read_csv(p):
            if r.get("instance") != inst_id:
                continue
            if method and r.get("method", "alns") != method:
                continue
            if seed is not None and str(r.get("seed")) != str(seed):
                continue
            found.append((csvname, r))
    for col in ("lambda_member", "lambda_day", "min_diversity", "variant"):
        if col in selectors:
            found = [c for c in found if str(c[1].get(col)) == str(selectors[col])]
    if not found:
        raise SystemExit(f"no matching row ({inst_id},{method},{seed}) under "
                         f"selectors {selectors} — exit 2 (fail-closed)")
    if len(found) > 1:
        remain = [c + ":{" + ", ".join(
            f"{k}={r.get(k)}" for k in ("lambda_member", "lambda_day", "min_diversity",
                                        "k", "variant") if r.get(k) not in (None, "")) + "}"
                  for c, r in found]
        raise SystemExit(f"AMBIGUOUS — selectors resolve to {len(found)} rows; remaining "
                         f"candidates: {remain} — exit 2 (fail-closed)")
    csvname, row = found[0]
    ctx = {}
    for col in ("lambda_member", "lambda_day", "min_diversity", "k", "variant",
                "iters_requested"):
        if row.get(col) not in (None, ""):
            ctx[col] = row[col]
    return csvname, row, ctx


def parse_row_args(argv):
    selectors = {}
    i = 0
    while i < len(argv):
        if argv[i] == "--csv":
            selectors["csv"] = argv[i + 1]
        elif argv[i] == "--lam":
            selectors["lambda_member"], selectors["lambda_day"] = argv[i + 1].split(",")
        elif argv[i] == "--dmin":
            selectors["min_diversity"] = argv[i + 1]
        elif argv[i] == "--variant":
            selectors["variant"] = argv[i + 1]
        else:
            raise SystemExit(f"unknown --row selector {argv[i]}")
        i += 2
    return selectors


def row_audit(inst_id, method, seed, selectors=None):
    old_out = run_all.OUT
    import tempfile as _tf
    run_all.OUT = _tf.mkdtemp(prefix="rowaudit_out_")
    csvname, committed, ctx = find_committed_row(inst_id, method, seed, selectors)
    rerun, pin = rederive_row(inst_id, method, seed, ctx)
    run_all.OUT = old_out
    diffs = cell_diffs(committed, rerun)
    print(f"csv: {csvname}")
    print(f"pin: {json.dumps(pin)}")
    print(f"checker: {'PASS' if pin['exit'] == 0 else 'FAIL (exit %d)' % pin['exit']}")
    if diffs:
        print("NON-TIMING COLUMN DIFFS (>1e-9):")
        for col, b, n, ad in diffs:
            print(f"  {col}: committed={b}  rerun={n}  |diff|={ad}")
    else:
        print("all non-timing columns reproduce at <=1e-9 float equality")
    return pin["exit"] == 0 and not diffs


def main(argv=None):
    argv = argv if argv is not None else sys.argv[1:]
    if argv and argv[0] == "--full-phase":
        phase = argv[1]
        bdir = argv[argv.index("--baseline") + 1]
        rep = argv[argv.index("--report") + 1]
        r = full_phase(phase, bdir, rep)
        return 0 if not r["changed_cells"] and not r["missing_in_rerun"] and r["checker_pins_all_pass"] else 1
    if argv and argv[0] == "--row":
        inst_id, method, seed = argv[1].split(",")
        selectors = parse_row_args(argv[2:])
        try:
            ok = row_audit(inst_id, method, seed, selectors)
        except SystemExit as e:
            if isinstance(e.code, str):  # row resolution failure: fail closed
                print(e.code, file=sys.stderr)
                return 2
            raise
        return 0 if ok else 1
    print(__doc__)
    return 2


if __name__ == "__main__":
    raise SystemExit(main())
