"""CLI: solve an instance with a chosen method (SPEC_CORE §6).

Usage:
  python3 -m spip.solve --instance I.json --method {greedy,local,alns,exact}
      [--seed INT] [--k INT] [--dmin FLOAT] [--iters INT] [--no-adaptive]
      [--time-limit SEC] [--out O.json]

With --k > 1, plans are computed sequentially: plan j optimizes under the
Jaccard floor vs. plans 1..j-1 (SPEC_CORE §6 "diverse"). The floor comes from
--dmin if given, else instance config `min_diversity`.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import platform
import sys
import time
from datetime import datetime, timezone

from . import __version__
from .schema import load_instance, plan_format_version
from .evaluate import plan_to_json, Evaluator
from .diversity import jaccard_distance, assignment_pairs, pairwise_ok
from .greedy import greedy_solve
from .localsearch import local_search_solve
from .alns import alns_solve
from .exact import exact_solve

METHODS = ("greedy", "local", "alns", "exact")


def _derive_seed(master: int, k: int, attempt: int, salt: str = "") -> int:
    h = hashlib.sha256(f"{master}|{k}|{attempt}|{salt}".encode()).hexdigest()
    return int(h[:8], 16)


def _run_single(inst, method: str, seed: int, args, banned):
    """One solve under optional banned assignment sets. Returns (plan_json, ev, stats)."""
    t0 = time.monotonic()
    stats = {}
    if method == "greedy":
        routes, end_bases, ev = greedy_solve(inst, seed=seed,
                                             top_jitter=(3 if banned else 0))
    elif method == "local":
        routes, end_bases, ev = local_search_solve(inst, seed=seed,
                                                   start_jitter=(3 if banned else 0))
    elif method == "alns":
        routes, end_bases, ev, stats = alns_solve(
            inst, seed=seed, max_iter=args.iters,
            adaptive=not args.no_adaptive,
            banned_assignments=banned,
            diversity_penalty=(1.0 if banned else 0.0),
            time_limit_s=args.time_limit, progress=getattr(args, "progress", False))
    elif method == "exact":
        routes, end_bases, ev, stats = exact_solve(
            inst, seed=seed, time_limit_s=args.time_limit,
            max_perm_nodes=args.max_perm_nodes, banned_assignments=banned)
        if routes is None:
            return None, None, {"wall_time_s": time.monotonic() - t0, **stats,
                                "infeasible": True}
    else:  # pragma: no cover
        raise SystemExit(f"unknown method {method}")
    stats["wall_time_s"] = round(time.monotonic() - t0, 6)
    return plan_to_json(inst, routes, end_bases, ev, solver=method, seed=seed), ev, stats


def solve_instance(inst, method: str, seed: int, k: int, dmin: float, args) -> dict:
    """Solve (sequentially for k > 1) and return the spip-output/1 dict."""
    # the effective diversity floor is the CLI override when given; make it
    # visible to the solvers' diversity-steering internals
    import dataclasses
    inst.config = dataclasses.replace(inst.config, min_diversity=dmin)
    plans = []
    banned = []
    per_plan_stats = []
    satisfied = True
    infeasible_certified = False  # exact solver ran to completeness with no plan
    search_failed = False         # heuristic could not reach evaluator-feasibility
    for j in range(1, k + 1):
        found = None
        max_attempts = 1 if k == 1 else 8
        for attempt in range(max_attempts):
            s = _derive_seed(seed, j, attempt, method)
            plan, ev, stats = _run_single(inst, method, s, args, banned)
            if plan is None:
                per_plan_stats.append(stats)  # keep the exact solver's completeness marker
                infeasible_certified = (method == "exact")
                break  # instance infeasible
            if not ev.feasible:
                # heuristic's final plan fails the embedded evaluator (e.g. an
                # unsatisfiable mandatory set): never emit it as "ok".
                search_failed = True
                break
            if not banned or pairwise_ok(plans + [plan], dmin):
                found = (plan, stats)
                break
        if found is None:
            satisfied = False
            break
        plan, stats = found
        plans.append(plan)
        banned.append(assignment_pairs(plan))
        per_plan_stats.append(stats)
    out = {
        "schema": "spip-output/1",
        "instance_id": inst.iid,
        "plans": plans,
        "metadata": {
            "method": method,
            "seed": seed,
            "k": k,
            "min_diversity": dmin,
            "lambda_day": inst.config.lambda_day,
            "lambda_member": inst.config.lambda_member,
            "mu_day_mode": inst.config.mu_day_mode,
            "diversity_satisfied": satisfied,
            "status": ("ok" if plans else
                       "infeasible" if infeasible_certified
                       else "no_feasible_plan_found"),
            "spip_version": __version__,
            "format_version": plan_format_version(inst),
            "python": platform.python_version(),
            "platform": platform.platform(),
            "wall_time_s": round(sum(s.get("wall_time_s", 0.0) for s in per_plan_stats), 6),
            "per_plan_stats": per_plan_stats,
            "timestamp_utc": datetime.now(timezone.utc).isoformat(timespec="seconds"),
        },
    }
    if method == "exact":
        # completeness marker is emitted for exact runs whether or not plans
        # exist: it is what lets the checker certify (or refuse) an
        # infeasibility claim (`plans: []`, status infeasible -> SPEC_CORE §7).
        out["metadata"]["complete"] = all(s.get("complete", True) for s in per_plan_stats)
    return out


def main(argv=None) -> int:
    ap = argparse.ArgumentParser(prog="spip.solve")
    ap.add_argument("--instance", required=True)
    ap.add_argument("--method", choices=METHODS, required=True)
    ap.add_argument("--seed", type=int, default=0)
    ap.add_argument("--k", type=int, default=None)
    ap.add_argument("--dmin", type=float, default=None)
    ap.add_argument("--lambda-member", type=float, default=None,
                    help="override config lambda_member (fairness ablation)")
    ap.add_argument("--lambda-day", type=float, default=None,
                    help="override config lambda_day")
    ap.add_argument("--mu-day-mode", choices=("used_only", "rest_penalized"),
                    default=None, help="mu day semantics: penalize rest days that "
                    "still have feasible unvisited POIs (opt-in day-usage fix)")
    ap.add_argument("--iters", type=int, default=None, help="ALNS iterations")
    ap.add_argument("--progress", action="store_true", help="print PROGRESS it/total lines to stderr (for streaming dashboards)")
    ap.add_argument("--no-adaptive", action="store_true", help="ALNS: fix operator weights")
    ap.add_argument("--time-limit", type=float, default=None, help="per-plan wall seconds")
    ap.add_argument("--max-perm-nodes", type=int, default=None,
                    help="exact: cap on permutation nodes (marks output incomplete)")
    ap.add_argument("--out", default=None)
    args = ap.parse_args(argv)

    inst = load_instance(args.instance)
    if args.lambda_member is not None or args.lambda_day is not None or args.mu_day_mode is not None:
        import dataclasses
        repl = {}
        if args.lambda_member is not None:
            repl["lambda_member"] = args.lambda_member
        if args.lambda_day is not None:
            repl["lambda_day"] = args.lambda_day
        if args.mu_day_mode is not None:
            repl["mu_day_mode"] = args.mu_day_mode
        inst.config = dataclasses.replace(inst.config, **repl)
    k = args.k if args.k is not None else inst.config.k_alternatives
    dmin = args.dmin if args.dmin is not None else inst.config.min_diversity
    out = solve_instance(inst, args.method, args.seed, k, dmin, args)

    text = json.dumps(out, indent=2, sort_keys=False)
    if args.out:
        with open(args.out, "w", encoding="utf-8") as fh:
            fh.write(text + "\n")
        print(f"wrote {args.out} [{out['metadata']['status']}] "
              f"plans={len(out['plans'])} wall={out['metadata']['wall_time_s']}s")
    else:
        print(text)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
