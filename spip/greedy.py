"""Greedy baseline: regret-2 insertion construction (SPEC_CORE §6).

Score-based greedy insertion with regret is a standard, well-performing
seed for time-window routing problems (and the seeding pattern of the SAILS
TOPTW pipeline). Deterministic given (instance, seed); `top_jitter` makes
seeded variants for K-diverse runs.
"""

from __future__ import annotations

import random

from .heuristics import Searcher


def greedy_solve(inst, seed: int = 0, top_jitter: int = 0, regret_k: int = 2):
    """Returns (routes, end_bases, eval). Never infeasible: empty plan is the floor."""
    rng = random.Random(seed)
    s = Searcher(inst)
    routes, end_bases = s.empty_plan()

    # Mandatory places first (they must be inserted; if they are jointly
    # infeasible the instance is infeasible and we report the empty plan).
    remaining = [i for i in s.poi_idx]
    mandatory = [i for i in remaining if inst.places[i].mandatory]
    for i in sorted(mandatory):
        hit = s.best_insertion(routes, end_bases, i)
        if hit is None:
            # Instance infeasible under its mandatory set: return the empty plan.
            routes, end_bases = s.empty_plan()
            return routes, end_bases, s.evaluate(routes, end_bases)
        _delta, routes, _ev = hit
        remaining.remove(i)

    while True:
        cands = [i for i in remaining if any(True for _ in s.insertion_options(routes, end_bases, i))]
        if not cands:
            break
        step = s.regret_insertion(routes, end_bases, cands, k=regret_k,
                                  rng=rng, top_jitter=top_jitter)
        if step is None:
            break
        delta, routes, _ev = step
        if delta <= 0:
            break  # keep greedy monotone: never accept a score-worsening insertion
        inserted = {i for seq in routes for i in seq}
        remaining = [i for i in remaining if i not in inserted]
    return routes, end_bases, s.evaluate(routes, end_bases)
