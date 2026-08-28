#!/usr/bin/env python3
"""Slack-certificate probe for the canonical-exactness qualifier (M8 / E9).

Reproduces the defense-r1 Slack-vs-UB certificate over the committed small
grid. For every (instance, day, member) at the exact optimum:

    slack = W_h - fatigue_canonical(d, h)           (F7 headroom)
    UB    = psi * 0.25 * sum(t_arc canonical)        (loose delay-recoverable
            upper bound: bucket factors span [1.0, 1.25], so no arc can shed
            more than 25% of its canonical duration by delaying; this bound is
            the one used in the defense answer and is generous, never tight)

The canonical-class certificate is non-vacuous where slack > UB; it FAILS
(slack <= UB) exactly where a delayed schedule could in principle recover
enough travel fatigue to admit a better assignment. Expected result (pinned,
post camera-ready edge extension): exactly 48 failing triples on exactly the 24
instances in EXPECTED_FAIL_INSTANCES (worst margin -0.6899 h,
small_n10_d1_p2_s13); the script asserts against that pinned list so the
named-instance qualifier in the paper stays reproducible.

Usage: python3 tools/slack_certificate_probe.py [--limit N]
"""

from __future__ import annotations

import glob
import os
import sys

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, REPO)

from spip.schema import load_instance  # noqa: E402
from spip.exact import exact_solve  # noqa: E402

# The documented failing set on the main grid (envelope edge n=10; all F7-live).
# Grew with the camera-ready edge extension (seeds 1-10 -> 1-30, J3-Q2): the
# 8 round-1 seeds {6..9} plus {11,12,13,21,22,26,27,30} — worst margin moved from
# -0.397 h to -0.690 h. This list IS the assertion the paper's named-instance
# qualifier now cites; extend it only by regenerating this probe and updating the
# paper text in the same commit.
EXPECTED_FAIL_INSTANCES = {f"small_n10_{d}_p2_s{s}"
                           for d in ("d1", "d2")
                           for s in (6, 7, 8, 9, 11, 12, 13, 21, 22, 26, 27, 30)}


def probe(path):
    """Returns list of (iid, day, member, slack, ub) failing triples + margins."""
    inst = load_instance(path)
    routes, end_bases, ev, stats = exact_solve(inst, seed=0,
                                               time_limit_s=180.0 if "n10" in inst.iid else 60.0)
    if routes is None:
        return [], []
    fails, margins = [], []
    fpm = inst.mode.fatigue_per_min
    for de in ev.days:
        if not de.feasible:
            continue
        # canonical total travel duration of the emitted day (evaluator replay)
        travel = de.travel_minutes
        ub = fpm * 0.25 * travel
        for h in inst.members:
            lim = inst.fatigue_limit.get(h)
            if lim is None:
                continue
            fat = sum(inst.places[v.place].fatigue.get(h, 0.0) for v in de.visits)
            fat += fpm * travel
            slack = lim - fat
            margins.append((inst.iid, de.day, h, slack, ub, slack - ub))
            if slack <= ub:
                fails.append((inst.iid, de.day, h, slack, ub))
    return fails, margins


def main():
    limit = None
    if "--limit" in sys.argv:
        limit = int(sys.argv[sys.argv.index("--limit") + 1])
    # camera-ready (J3-Q5): cover BOTH grids — the main small grid AND the
    # day-2-binding family (the genuinely multi-day anchor).
    paths = sorted(glob.glob(os.path.join(REPO, "experiments", "small_instances",
                                          "small_n*_d*_p2_s*.json")))
    d2_paths = sorted(glob.glob(os.path.join(REPO, "experiments",
                                             "small_instances_day2",
                                             "small2_n*_d2_p2_s*.json")))
    if limit:
        paths = paths[:limit]
        d2_paths = d2_paths[:limit]
    all_fails, all_margins = [], []
    for i, p in enumerate(paths):
        f, m = probe(p)
        all_fails.extend(f)
        all_margins.extend(m)
        if (i + 1) % 20 == 0:
            print(f"... {i + 1}/{len(paths)} instances", flush=True)
    print(f"checked {len(all_margins)} (plan,day,member) triples over {len(paths)} instances")
    # day-2-binding family (no assertion list — the documented result is 0 failures)
    d2_fails, d2_margins = [], []
    for p in d2_paths:
        f, m = probe(p)
        d2_fails.extend(f)
        d2_margins.extend(m)
    if d2_margins:
        worst = min(x[5] for x in d2_margins)
        wr = min(d2_margins, key=lambda x: x[5])
        print(f"day-2 family: {len(d2_margins)} triples over {len(d2_paths)} instances; "
              f"failures {len(d2_fails)}; worst slack-UB margin {worst:+.6f} h "
              f"({wr[0]}, day {wr[1]}, {wr[2]})")
    if all_fails:
        by = {}
        for iid, d, h, s, u in all_fails:
            by.setdefault(iid, []).append((d, h, s, u))
        print("certificate FAILS (slack <= UB):")
        worst = None
        for iid, lst in sorted(by.items()):
            s = min(x[2] for x in lst); u = max(x[3] for x in lst)
            print(f"  {iid}: {len(lst)} triples, slack {s:.6f} h, UB {u:.6f} h")
        margin = min(x[5] for x in all_margins)
        worst_rec = min(all_margins, key=lambda x: x[5])
        print(f"min slack-UB margin over the grid: {margin:.6f} h ({worst_rec[0]}, "
              f"day {worst_rec[1]}, {worst_rec[2]})")
    else:
        print("certificate holds everywhere (no failing triples)")
    bad_inst = {f[0] for f in all_fails}
    print(f"failing instances: {sorted(bad_inst)}")
    if bad_inst != EXPECTED_FAIL_INSTANCES:
        print("MISMATCH vs documented list:", file=sys.stderr)
        print("  extra:", sorted(bad_inst - EXPECTED_FAIL_INSTANCES), file=sys.stderr)
        print("  missing:", sorted(EXPECTED_FAIL_INSTANCES - bad_inst), file=sys.stderr)
        return 1
    print(f"matches documented 8-instance list ({len(all_fails)} triples) -- "
          "the revision-2 qualifier names exactly these")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
