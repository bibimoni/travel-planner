#!/usr/bin/env python3
"""Slack-certificate probe, re-derived under running-peak F7 semantics.

Item-2 rev2 (energy recast) amendment B2 / item-1 amendment A4 (J1-Q2): the
pre-recast formulas (`ub = fpm*0.25*travel`; day-total `fat`/`slack`) were
day-total mathematics and certify nothing under the shipped running-peak
semantics. The one-sided question is unchanged in kind -- *can some delayed
schedule sharing the canonical visit order shed enough travel fatigue to close
an F7 margin?* -- but the recoverable budget is now per-prefix, and post-peak
recovery is never credited (which is what makes the bound valid for signed
stop increments phi):

    s_h   = W_h - Pi_h          (peak slack)
    UB_h  = psi_h * (span_max - 1) * max_{P peak-attaining prefix}
                                    (sum of canonical arc minutes of legs in P)

with `span_max` the instance's own maximal bucket factor (parameterized, not
hard-coded: on flat buckets span_max = 1.0 so UB == 0 and the probe is
vacuous-consistent -- hence the flat arm is NOT probed, per item-1 A1/A2).
`Pi_h` and the peak-prefix leg sum come from the evaluator's canonical replay
(DayEval.fatigue_peak / DayEval.fatigue_peak_travel), where P is the LAST
peak-attaining prefix (max over ties).

Certificate conclusion (re-verdict-corrected, margin-robustness): delaying can
reduce the running peak by at most UB_h; any F7 verdict margin exceeding UB_h
cannot be closed by departure-time choice. A (plan, day, member) triple is
DECIDED when s_h > UB_h and UNDECIDED otherwise (standing one-sided
convention: the probe never asserts inexactness). Undecided exactly where an
order-preserving delayed schedule could in principle change the verdict.

Pin discipline (amendment A4 verbatim): the committed pinned-undecided list is
byte-identical to a `--write-pins` output; the default mode recomputes and
compares, so hand-edited pins fail; the small2_* family pins carry the
assertion d2_undecided == [].

Usage: python3 tools/slack_certificate_probe.py [--limit N] [--write-pins]
"""

from __future__ import annotations

import glob
import json
import os
import sys

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, REPO)

from spip.schema import load_instance  # noqa: E402
from spip.exact import exact_solve  # noqa: E402

PINS_PATH = os.path.join(REPO, "experiments", "out", "slack_certificate_pins.json")

# Grid globs: the two committed BUCKETED small grids. The flat smallf_* arm
# (item 1) is deliberately absent: UB == 0 there by construction.
GRIDS = {
    "small": os.path.join(REPO, "experiments", "small_instances",
                          "small_n*_d*_p2_s*.json"),
    "small2": os.path.join(REPO, "experiments", "small_instances_day2",
                           "small2_n*_d2_p2_s*.json"),
}


def probe(path):
    """Returns (undecided triples, margins): (iid, day, member, slack, ub)."""
    inst = load_instance(path)
    routes, end_bases, ev, stats = exact_solve(inst, seed=0,
                                               time_limit_s=180.0 if "n10" in inst.iid else 60.0)
    if routes is None:
        return [], []
    span_max = max(f for (_a, _b, f) in inst.buckets)
    fails, margins = [], []
    for de in ev.days:
        if not de.feasible:
            continue
        for h in inst.members:
            lim = inst.fatigue_limit.get(h)
            if lim is None:
                continue
            peak = de.fatigue_peak[h]
            slack = lim - peak
            ub = inst.mode.fatigue_rate(h) * (span_max - 1.0) * de.fatigue_peak_travel[h]
            margins.append((inst.iid, de.day, h, slack, ub, slack - ub))
            if slack <= ub:
                fails.append((inst.iid, de.day, h, slack, ub))
    return fails, margins


def compute_undecided(limit=None):
    """Rerun both bucketed grids; returns {grid: sorted undecided iid list} +
    the full margin/undecided detail for reporting."""
    undecided, detail = {}, {}
    for name, pattern in GRIDS.items():
        paths = sorted(glob.glob(pattern))
        if limit:
            paths = paths[:limit]
        all_fails, all_margins = [], []
        for i, p in enumerate(paths):
            f, m = probe(p)
            all_fails.extend(f)
            all_margins.extend(m)
            if (i + 1) % 20 == 0:
                print(f"... {name}: {i + 1}/{len(paths)} instances", flush=True)
        undecided[name] = sorted({x[0] for x in all_fails})
        detail[name] = (all_fails, all_margins)
    return undecided, detail


def pins_document(undecided):
    return {
        "schema": "slack-certificate-pins/1",
        "semantics": ("running-peak F7 (item2-rev2 B2/item1 A4): "
                      "s_h = W_h - Pi_h; UB_h = psi_h*(span_max-1)*peak-prefix leg minutes "
                      "(last peak-attaining prefix); undecided iff s_h <= UB_h"),
        "grids": {name: {"undecided_instances": ids}
                  for name, ids in undecided.items()},
    }


def main():
    limit = None
    if "--limit" in sys.argv:
        limit = int(sys.argv[sys.argv.index("--limit") + 1])
    write_pins = "--write-pins" in sys.argv

    undecided, detail = compute_undecided(limit=limit)

    for name in sorted(GRIDS):
        all_fails, all_margins = detail[name]
        if not all_margins:
            print(f"{name}: no margins (no feasible plans found)")
            continue
        worst_rec = min(all_margins, key=lambda x: x[5])
        print(f"{name}: checked {len(all_margins)} (plan,day,member) triples; "
              f"undecided (slack <= UB) {len(all_fails)} on "
              f"{len(undecided[name])} instances: {undecided[name]}")
        print(f"{name}: worst slack-UB margin {worst_rec[5]:+.6f} "
              f"({worst_rec[0]}, day {worst_rec[1]}, {worst_rec[2]}, "
              f"slack {worst_rec[3]:.6f}, UB {worst_rec[4]:.6f})")

    if limit:
        print("--limit run: pins neither read nor written")
        return 0

    doc = pins_document(undecided)
    text = json.dumps(doc, indent=1, sort_keys=True) + "\n"

    if write_pins:
        os.makedirs(os.path.dirname(PINS_PATH), exist_ok=True)
        with open(PINS_PATH, "w", encoding="utf-8") as fh:
            fh.write(text)
        print(f"wrote pins -> {os.path.relpath(PINS_PATH, REPO)}")
        return 0

    if not os.path.exists(PINS_PATH):
        print(f"no committed pins at {os.path.relpath(PINS_PATH, REPO)} -- "
              "run with --write-pins and commit", file=sys.stderr)
        return 1
    with open(PINS_PATH, encoding="utf-8") as fh:
        committed = fh.read()
    if committed != text:
        print("MISMATCH vs committed pins (hand-edited pins or moved math):",
              file=sys.stderr)
        got = json.loads(committed)["grids"]
        for name in sorted(GRIDS):
            old = set(got.get(name, {}).get("undecided_instances", []))
            new = set(undecided[name])
            if old != new:
                print(f"  {name}: extra {sorted(new - old)} missing {sorted(old - new)}",
                      file=sys.stderr)
        return 1
    print("probe output == committed pins (byte-identical)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
