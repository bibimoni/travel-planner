"""Local-search baseline: best-improvement hill climbing (SPEC_CORE §6).

Neighborhoods: relocate within a day, relocate across days, 2-opt within a
day, swap across days, remove a visit, insert an unvisited place, and --- on
multi-base unpinned instances only --- end-base relocation at a day boundary.
Every
candidate is fully re-evaluated; moves are accepted only when feasible AND
lexicographically better on (L1, -L2) (Eval.better_than) — the baseline never
trades the primary objective for cost (see paper Remark 3.1 / MAJOR-1 fix).
Deterministic (fixed neighborhood scan order).
"""

from __future__ import annotations

from .heuristics import Searcher
from .greedy import greedy_solve


def _neighbors(s: Searcher, routes, end_bases):
    inst = s.inst
    D = inst.config.days
    visited = [(d, pos, i) for d, seq in enumerate(routes) for pos, i in enumerate(seq)]
    unvisited = s.unvisited(routes)

    def without(d, pos):
        return tuple(routes[d][:pos]) + tuple(routes[d][pos + 1:])

    # relocate within day / across days
    for (d, pos, i) in visited:
        base_seq = without(d, pos)
        for d2 in range(D):
            upto = len(base_seq) + 1 if d2 == d else len(routes[d2]) + 1
            for pos2 in range(upto):
                if d2 == d and pos2 == pos:
                    continue
                nr = list(routes)
                nr[d] = base_seq
                tgt = nr[d2]
                if d2 == d:
                    tgt = base_seq
                nr[d2] = tuple(tgt[:pos2]) + (i,) + tuple(tgt[pos2:])
                if nr[d] == routes[d] and d == d2:
                    continue
                yield nr, end_bases

    # 2-opt within a day
    for d in range(D):
        seq = routes[d]
        for a in range(len(seq)):
            for b in range(a + 2, len(seq) + 1):
                nr = list(routes)
                nr[d] = tuple(seq[:a]) + tuple(reversed(seq[a:b])) + tuple(seq[b:])
                if nr[d] != routes[d]:
                    yield nr, end_bases

    # swap across days
    for (d1, p1, i1) in visited:
        for (d2, p2, i2) in visited:
            if d2 <= d1:
                continue
            nr = list(routes)
            s1 = list(routes[d1]); s2 = list(routes[d2])
            s1[p1], s2[p2] = i2, i1
            nr[d1] = tuple(s1); nr[d2] = tuple(s2)
            yield nr, end_bases

    # removal (only non-mandatory)
    for (d, pos, i) in visited:
        if inst.places[i].mandatory:
            continue
        nr = list(routes)
        nr[d] = without(d, pos)
        yield nr, end_bases

    # insertion of unvisited
    for i in unvisited:
        for d in range(D):
            for pos in range(len(routes[d]) + 1):
                nr = list(routes)
                nr[d] = tuple(routes[d][:pos]) + (i,) + tuple(routes[d][pos:])
                yield nr, end_bases

    # end-base relocation (decision record r3 item 5): resite one day
    # boundary's end base, routes untouched. Gated off on single-base or
    # pinned instances, where nothing extra is yielded and pinned
    # trajectories are unchanged.
    if inst.end_base_fixed is None and len(inst.bases) > 1:
        for d in range(D):
            for b in inst.bases:
                if b.idx != end_bases[d]:
                    yield [tuple(r) for r in routes], \
                        end_bases[:d] + [b.idx] + end_bases[d + 1:]


def local_search_solve(inst, seed: int = 0, max_rounds: int = 200, init: str = "greedy",
                       start=None, start_jitter: int = 0):
    """Hill climbing from a greedy seed (or a provided start). Returns (routes, end_bases, eval)."""
    s = Searcher(inst)
    if start is not None:
        routes, end_bases = start
    else:
        routes, end_bases, _ = greedy_solve(inst, seed=seed, top_jitter=start_jitter)
    cur = s.evaluate(routes, end_bases)
    cur_bases = list(end_bases)
    routes = [tuple(r) for r in routes]

    for _round in range(max_rounds):
        best = None  # (eval, routes, end_bases)
        for nr, neb in _neighbors(s, routes, cur_bases):
            ev = s.evaluate(nr, neb)
            if not ev.feasible:
                continue
            # lexicographic acceptance (L1 first, L2 second): the local-search
            # baseline must never trade the primary objective away for cost
            # savings (MAJOR-3 fix; scalar score remains the ALNS acceptance
            # currency, by design, there only)
            if ev.better_than(cur) and (best is None or ev.better_than(best[0])):
                best = (ev, nr, list(neb))
        if best is None:
            break
        cur, routes, cur_bases = best
    return routes, cur_bases, s.evaluate(routes, cur_bases)
