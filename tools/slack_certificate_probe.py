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
enough travel fatigue to admit a better assignment. Expected result (defense
r1): exactly 16 failing triples, all on small_n10_{d1,d2}_p2_s{6,7,8,9}, worst
margin -0.3966 h; the script asserts against that documented list so the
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

EXPECTED_FAIL_INSTANCES = {f"small_n10_{d}_p2_s{s}"
                           for d in ("d1", "d2") for s in (6, 7, 8, 9)}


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
    paths = sorted(glob.glob(os.path.join(REPO, "experiments", "small_instances",
                                          "small_n*_d*_p2_s*.json")))
    if limit:
        paths = paths[:limit]
    all_fails, all_margins = [], []
    for i, p in enumerate(paths):
        f, m = probe(p)
        all_fails.extend(f)
        all_margins.extend(m)
        if (i + 1) % 20 == 0:
            print(f"... {i + 1}/{len(paths)} instances", flush=True)
    print(f"checked {len(all_margins)} (plan,day,member) triples over {len(paths)} instances")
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
