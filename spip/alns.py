"""Fairness-aware Adaptive Large Neighborhood Search (SPEC_CORE §6).

Architecture follows the validated ALNS template of Ropke & Pisinger (2006):
random / worst / related (Shaw) / worst-day destroy operators (plus a gated
multi-base relocation destroy: active only when the instance has >1 base and
no pinned end base; plus a per-leg mode-flip destroy, active only when the
instance offers >1 leg mode), greedy and
regret-2/3 repair operators, adaptive operator weights updated per segment
with a reaction factor, and simulated-annealing acceptance on the scalarized
score. Fairness-awareness enters through the objective's worst-member (ν) and
worst-day (μ) terms and through the worst-day destroy operator, which removes
visits from the currently least-rewarding used day so repair can rebalance.

Everything is deterministic under a single integer seed. Feasibility is
preserved by construction: destroy only removes visits, repair inserts only
at positions whose full-plan evaluation is feasible.
"""

from __future__ import annotations

import math
import random
import sys

from .heuristics import Searcher
from .greedy import greedy_solve

SIGMA_BEST = 33.0      # new global best
SIGMA_BETTER = 9.0     # improving
SIGMA_ACCEPTED = 13.0  # accepted non-improving


# ---------------------------------------------------------------------- #
# Destroy operators
# ---------------------------------------------------------------------- #

def _remove_entries(routes, entries, modes=None):
    """Remove (d, pos, i) entries; when explicit leg-mode state is carried,
    apply the shared removal rule (heuristics module docstring): the removed
    stop's arrival leg is dropped, survivors keep their arrival modes."""
    nr = [list(r) for r in routes]
    nm = [list(m) for m in modes] if modes is not None else None
    for (d, pos, _i) in sorted(entries, key=lambda e: (e[0], -e[1])):
        nr[d].pop(pos)
        if nm is not None:
            nm[d].pop(pos)
    return [tuple(r) for r in nr], \
        ([tuple(m) for m in nm] if nm is not None else None)


def destroy_random(s: Searcher, routes, rng, q, modes=None):
    visited = s.visited(routes)
    rng.shuffle(visited)
    picked = []
    for e in visited:
        if s.inst.places[e[2]].mandatory:
            continue
        picked.append(e)
        if len(picked) >= q:
            break
    nr, nm = _remove_entries(routes, picked, modes)
    return nr, {e[2] for e in picked}, nm


def destroy_worst(s: Searcher, routes, end_bases, rng, q, modes=None):
    """Remove visits with the worst value-per-detour-cost ratio."""
    inst = s.inst
    scored = []
    for (d, pos, i) in s.visited(routes):
        p = inst.places[i]
        if p.mandatory:
            continue
        seq = routes[d]
        prev = seq[pos - 1] if pos > 0 else None
        nxt = seq[pos + 1] if pos + 1 < len(seq) else None
        # detour estimate at a mid-day departure bucket
        tau_mid = inst.config.day_start_abs[d] + inst.config.day_budget[d] // 2
        prev_idx = prev if prev is not None else _day_start_base(s, routes, d)
        nxt_idx = nxt if nxt is not None else None
        detour = inst.travel_min(prev_idx, i, tau_mid)
        if nxt_idx is not None:
            detour += inst.travel_min(i, nxt_idx, tau_mid) - inst.travel_min(prev_idx, nxt_idx, tau_mid)
        value = s.ev.gval[i]
        # ranking estimate only (never feasibility: repair/acceptance run the
        # shared Evaluator); mirrors the F5 fee rule incl. per_minute (fee x
        # q_i once per party, decision record item 6). Identical values on
        # every committed instance (none carry per_minute).
        fee = p.fee * (p.duration if p.fee_kind == "per_minute"
                       else (inst.n_members if p.fee_kind == "per_person" else 1.0))
        net = value - inst.config.cost_weight_time * detour - inst.config.cost_weight_money * fee
        scored.append((net + rng.random() * 1e-6, (d, pos, i)))
    scored.sort(key=lambda x: x[0])
    picked = [e for (_c, e) in scored[:q]]
    nr, nm = _remove_entries(routes, picked, modes)
    return nr, {e[2] for e in picked}, nm


def _day_start_base(s: Searcher, routes, d):
    # detour estimates only: the worst-removal operator needs a left-neighbor
    # approximation for the first stop of day d. The correct value is the end
    # base of day d-1; with end_base_fixed pilots it equals the start base,
    # and in general the estimate only ranks (never rejects), so using the
    # trip start base uniformly is an acceptable heuristic approximation.
    return s.inst.place_index[s.inst.start_base]


def destroy_related(s: Searcher, routes, rng, q, modes=None):
    """Shaw-style related removal: seed + the most related other visits."""
    inst = s.inst
    visited = [(d, pos, i) for (d, pos, i) in s.visited(routes)
               if not inst.places[i].mandatory]
    if not visited:
        return [tuple(r) for r in routes], set(), modes
    seed_e = visited[rng.randrange(len(visited))]
    seed_p = inst.places[seed_e[2]]
    seed_open = seed_p.windows.get(seed_e[0] + 1, [(0, 0)])[0][0]

    def relatedness(e):
        p = inst.places[e[2]]
        dist = inst.dist_km(seed_e[2], e[2]) + 1e-9
        p_open = p.windows.get(e[0] + 1, [(0, 0)])[0][0]
        time_diff = abs(p_open - seed_open) / 1440.0
        cat = 0.0 if p.category == seed_p.category else 1.0
        day_diff = 0.0 if e[0] == seed_e[0] else 1.0
        return 4.0 * dist + 8.0 * time_diff + 2.0 * cat + 3.0 * day_diff

    ranked = sorted(visited, key=relatedness)
    picked = ranked[:q]
    nr, nm = _remove_entries(routes, picked, modes)
    return nr, {e[2] for e in picked}, nm


def destroy_relocate(s: Searcher, routes, end_bases, rng, modes=None):
    """Multi-base relocation (decision record r3 item 5): resite one day
    boundary's end base. Routes are untouched --- empty days are already F1
    relocation legs, used days simply close at the new base; candidates go
    through full evaluate_partial before acceptance like every other op.
    Night-pinned days (Config.night_pins) are excluded from the choice set."""
    free = [d for d in range(len(end_bases)) if d not in s.inst.night_pin_idx]
    if s.inst.end_base_fixed is not None:
        free = [d for d in free if d != len(end_bases) - 1]
    if not free:
        return [tuple(r) for r in routes], set(), end_bases, modes
    d = free[rng.randrange(len(free))]
    others = [b.idx for b in s.inst.bases if b.idx != end_bases[d]]
    nb = list(end_bases)
    nb[d] = others[rng.randrange(len(others))]
    return [tuple(r) for r in routes], set(), nb, modes


def destroy_mode_flip(s: Searcher, routes, end_bases, modes, rng):
    """Per-leg mode flip (decision record r3 item 4): reassign one leg's mode
    to a different member of the instance choice set. Routes untouched; the
    flipped candidate is re-evaluated (booking fares + per-mode timing) during
    repair/acceptance like every other op. Never registered on single-mode
    instances (the gate below), so their RNG stream is untouched."""
    d = rng.randrange(len(routes))
    k = rng.randrange(len(routes[d]) + 1)
    cur = modes[d][k]
    others = [m for m in s.inst.leg_modes if m != cur]
    if not others:
        return [tuple(r) for r in routes], set(), modes
    nm = list(modes)
    row = list(nm[d])
    row[k] = others[rng.randrange(len(others))]
    nm[d] = tuple(row)
    return [tuple(r) for r in routes], set(), nm


def destroy_day(s: Searcher, routes, end_bases, rng, modes=None):
    """Fairness-oriented: clear the least-rewarding used day (worst-day destroy)."""
    per_day = []
    for d, seq in enumerate(routes):
        u = sum(s.ev.gval[i] for i in seq)
        if seq:
            per_day.append((u, d))
    if not per_day:
        return [tuple(r) for r in routes], set(), modes
    per_day.sort()
    d = per_day[0][1]
    removed = {i for i in routes[d] if not s.inst.places[i].mandatory}
    nr = list(routes)
    nr[d] = tuple(i for i in routes[d] if s.inst.places[i].mandatory)
    nm = None
    if modes is not None:
        kept = [pos for pos, i in enumerate(routes[d]) if i not in removed]
        nm = list(modes)
        nm[d] = tuple(modes[d][p] for p in kept) + (modes[d][-1],)
    return nr, removed, nm


DESTROY_OPS = ["random", "worst", "related", "day"]
REPAIR_OPS = ["greedy", "regret2", "regret3"]


# ---------------------------------------------------------------------- #
# Repair operators
# ---------------------------------------------------------------------- #

# Large-instance guard: opportunistic fill over ALL unvisited POIs is O(n²)
# per repair. Above BIG_N, fill only from the top-POOL_CAP unvisited by group
# value. Deliberately gated so n<=200 behavior (and every pinned experiment)
# stays bit-identical; the cap only changes search trajectories at n>>200,
# where the unpruned pass is computationally infeasible anyway.
BIG_N, POOL_CAP = 200, 60


def _fill_pool(s: Searcher, routes):
    extra = [i for i in s.unvisited(routes) if not s.inst.places[i].mandatory]
    if len(s.poi_idx) > BIG_N:
        extra.sort(key=lambda i: -s.ev.gval.get(i, 0.0))
        del extra[POOL_CAP:]
    return extra


def repair_greedy(s: Searcher, routes, end_bases, removed, rng,
                  modes=None, fill_unvisited: bool = True):
    routes = [tuple(r) for r in routes]
    remaining = list(removed)
    while remaining:
        best = None  # (ratio, i, new_routes, ev, dL1, new_modes)
        for i in remaining:
            hit = s.best_insertion(routes, end_bases, i, modes=modes)
            if hit is not None and (best is None or (hit[1], hit[0]) > (best[0], best[3])):
                best = (hit[1], i, hit[2], hit[3], hit[0], hit[6])
        if best is None:
            break
        _ratio, i, routes, _ev, _dL1, modes = best
    if fill_unvisited:
        # opportunistic fill (bounded): insert never-visited places while they
        # add primary value (standard OP-style LNS enhancement; also creates
        # set-level diversity for K-alternatives)
        for _fill in range(3):
            best2 = None
            for i in _fill_pool(s, routes):
                hit = s.best_insertion(routes, end_bases, i, modes=modes)
                if hit is not None and hit[0] > 1e-12 and \
                        (best2 is None or (hit[1], hit[0]) > (best2[0], best2[3])):
                    best2 = (hit[1], i, hit[2], hit[3], hit[0], hit[6])
            if best2 is None:
                break
            _ratio, i, routes, _ev, _dL1, modes = best2
    return routes, s.evaluate_partial(routes, end_bases, modes), modes


def repair_regret(s: Searcher, routes, end_bases, removed, rng, k: int,
                  modes=None, fill_unvisited: bool = True):
    routes = [tuple(r) for r in routes]
    remaining = list(removed)
    while True:
        pool = list(remaining)
        if fill_unvisited:
            pool += [i for i in _fill_pool(s, routes) if i not in pool]
        step = s.regret_insertion(routes, end_bases, pool, k=k, modes=modes)
        if step is None:
            break
        _dL1, routes, _ev, modes = step
        now = {i for seq in routes for i in seq}
        remaining = [i for i in remaining if i not in now]
        if not remaining:
            # one regret pass over unvisited has already filled the plan
            break
    return routes, s.evaluate_partial(routes, end_bases, modes), modes


# ---------------------------------------------------------------------- #
# Main loop
# ---------------------------------------------------------------------- #

def alns_solve(inst, seed: int = 0, max_iter: int | None = None, segment: int = 100,
               reaction: float = 0.1, q_fraction: float = 0.35, init: str = "greedy",
               destroy_ops=None, repair_ops=None, adaptive: bool = True,
               banned_assignments=None, diversity_penalty: float = 0.0,
               time_limit_s: float | None = None, progress: bool = False):
    """Returns (routes, end_bases, eval_best, stats dict).

    banned_assignments: optional list of assignment pair-sets from earlier
    diversity rounds; candidate finals violating the floor against any of them
    receive `diversity_penalty` subtracted from their scalar score, steering
    the search away from near-duplicates of previously emitted plans.
    """
    import time as _time
    rng = random.Random(seed)
    s = Searcher(inst)
    if not destroy_ops:
        destroy_ops = list(DESTROY_OPS)
        # Relocation enters the default inventory ONLY on multi-base unpinned
        # instances (decision r3 item 5, criterion E1): single-base or
        # pinned-base runs consume the identical RNG stream, so every pinned
        # experiment number is preserved byte-for-byte (the gate is pinned by
        # test_alns_byte_deterministic and the gate-pin tests in
        # TestRelocationOperators). Callers passing an explicit op list are
        # untouched.
        if len(inst.bases) > 1 and inst.end_base_fixed is None:
            destroy_ops.append("relocate")
        elif len(inst.bases) > 1 and inst.night_pin_idx:
            # pins shrink the shift space but don't disable it
            destroy_ops.append("relocate")
        # Mode-flip enters the default inventory ONLY on multi-mode instances
        # (decision r3 item 4, slice C): single-mode runs consume the
        # identical RNG stream, so every pinned experiment number is preserved
        # byte-for-byte (gate pinned by test_alns_byte_deterministic and the
        # gate tests in TestModeFlipOperators).
        if len(inst.leg_modes) > 1:
            destroy_ops.append("mode_flip")
    repair_ops = repair_ops or REPAIR_OPS
    D = inst.config.days
    n = max(1, len(inst.pois))
    if max_iter is None:
        # size-adaptive, capped: 40 iterations per POI-day with a floor that
        # small instances can afford; documented in SPEC_CORE/paper Sec. 4
        max_iter = int(min(2000, max(1500, 40 * n * D)))

    routes, end_bases, _ = greedy_solve(inst, seed=seed, top_jitter=(3 if banned_assignments else 0))
    # Explicit leg-mode state is carried only on multi-mode instances; None
    # keeps the single-mode fast path (and all pinned trajectories) untouched.
    cur_modes = s.modes_default(routes) if len(inst.leg_modes) > 1 else None
    cur_ev = s.evaluate_partial(routes, end_bases, cur_modes)
    cur_routes = [tuple(r) for r in routes]
    cur_bases = list(end_bases)

    def augmented_score(routes_, ev):
        if diversity_penalty and banned_assignments:
            pairs = {(inst.places[i].pid, d + 1) for d, seq in enumerate(routes_) for i in seq}
            from .diversity import jaccard_distance
            for banned in banned_assignments:
                if jaccard_distance(pairs, banned) < inst.config.min_diversity - 1e-9:
                    return ev.score - diversity_penalty
        return ev.score

    cur_aug = augmented_score(cur_routes, cur_ev)
    best_routes, best_ev = [tuple(r) for r in cur_routes], cur_ev
    best_bases = list(cur_bases)
    best_modes = list(cur_modes) if cur_modes is not None else None
    best_aug = cur_aug

    weights_d = {op: 1.0 for op in destroy_ops}
    weights_r = {op: 1.0 for op in repair_ops}
    used_d = {op: 0 for op in destroy_ops}
    used_r = {op: 0 for op in repair_ops}
    seg_score_d = {op: 0.0 for op in destroy_ops}
    seg_score_r = {op: 0.0 for op in repair_ops}
    seg_used_d = {op: 0 for op in destroy_ops}
    seg_used_r = {op: 0 for op in repair_ops}

    delta0 = max(1e-6, abs(cur_ev.score) * 0.05)
    T = delta0 / math.log(2.0)
    cooling = (1e-3) ** (1.0 / max_iter)  # reach T_end = 1e-3 * T0 at max_iter

    t_start = _time.monotonic()
    it_done = 0
    for it in range(max_iter):
        it_done = it
        if time_limit_s is not None and _time.monotonic() - t_start > time_limit_s:
            break
        # roulette-wheel selection
        dop = _roulette(weights_d, rng)
        rop = _roulette(weights_r, rng)
        used_d[dop] += 1
        used_r[rop] += 1
        seg_used_d[dop] += 1
        seg_used_r[rop] += 1

        q = max(1, int(q_fraction * max(1, sum(len(r) for r in cur_routes))))
        q = rng.randint(1, q)
        cand_bases = cur_bases
        if dop == "random":
            cand_routes, removed, cand_modes = destroy_random(s, cur_routes, rng, q, cur_modes)
        elif dop == "worst":
            cand_routes, removed, cand_modes = destroy_worst(s, cur_routes, cur_bases, rng, q, cur_modes)
        elif dop == "related":
            cand_routes, removed, cand_modes = destroy_related(s, cur_routes, rng, q, cur_modes)
        elif dop == "relocate":
            cand_routes, removed, cand_bases, cand_modes = destroy_relocate(s, cur_routes, cur_bases, rng, cur_modes)
        elif dop == "mode_flip":
            cand_routes, removed, cand_modes = destroy_mode_flip(s, cur_routes, cur_bases, cur_modes, rng)
        else:
            cand_routes, removed, cand_modes = destroy_day(s, cur_routes, cur_bases, rng, cur_modes)

        if rop == "greedy":
            cand_routes, cand_ev, cand_modes = repair_greedy(s, cand_routes, cand_bases, removed, rng, cand_modes)
        elif rop == "regret2":
            cand_routes, cand_ev, cand_modes = repair_regret(s, cand_routes, cand_bases, removed, rng, 2, cand_modes)
        else:
            cand_routes, cand_ev, cand_modes = repair_regret(s, cand_routes, cand_bases, removed, rng, 3, cand_modes)

        if progress:
            step = max(1, max_iter // 100)
            if (it + 1) % step == 0:
                print(f"PROGRESS {it + 1}/{max_iter}", file=sys.stderr, flush=True)

        cand_aug = augmented_score(cand_routes, cand_ev)
        reward = 0.0
        if cand_ev.feasible:
            # incumbent tracks the augmented score when a diversity ban list is
            # active (so near-duplicates of earlier plans never win), else the
            # true lexicographic objective.
            better_incumbent = (cand_aug > best_aug + 1e-9) if banned_assignments \
                else cand_ev.better_than(best_ev)
            if better_incumbent:
                best_routes, best_ev = [tuple(r) for r in cand_routes], cand_ev
                best_bases = list(cand_bases)
                best_modes = (list(cand_modes) if cand_modes is not None else None)
                best_aug = cand_aug
                reward = SIGMA_BEST
            if cand_aug > cur_aug + 1e-9:
                cur_routes, cur_ev = [tuple(r) for r in cand_routes], cand_ev
                cur_bases = list(cand_bases)
                cur_modes = (list(cand_modes) if cand_modes is not None else None)
                cur_aug = cand_aug
                if reward == 0.0:
                    reward = SIGMA_BETTER
            elif rng.random() < math.exp((cand_aug - cur_aug) / T):
                cur_routes, cur_ev = [tuple(r) for r in cand_routes], cand_ev
                cur_bases = list(cand_bases)
                cur_modes = (list(cand_modes) if cand_modes is not None else None)
                cur_aug = cand_aug
                reward = SIGMA_ACCEPTED

        # segment-wise adaptive weight update (Ropke & Pisinger 2006 pattern):
        # w <- w*(1-r) + r*(score/uses) at each segment boundary, then reset.
        seg_score_d[dop] += reward
        seg_score_r[rop] += reward
        if adaptive and (it + 1) % segment == 0:
            for op in destroy_ops:
                if seg_used_d[op] > 0:
                    weights_d[op] = (weights_d[op] * (1 - reaction)
                                     + reaction * seg_score_d[op] / seg_used_d[op])
                seg_score_d[op] = 0.0
                seg_used_d[op] = 0
            for op in repair_ops:
                if seg_used_r[op] > 0:
                    weights_r[op] = (weights_r[op] * (1 - reaction)
                                     + reaction * seg_score_r[op] / seg_used_r[op])
                seg_score_r[op] = 0.0
                seg_used_r[op] = 0
        T *= cooling

    stats = {
        "iterations": it_done + 1,
        "weights_destroy": dict(weights_d), "weights_repair": dict(weights_r),
        "used_destroy": dict(used_d), "used_repair": dict(used_r),
        "adaptive": adaptive, "seed": seed,
    }
    # final plan: strict evaluation (mandatory coverage enforced) -- if the
    # greedy seed could not cover a (jointly unsatisfiable) mandatory set, this
    # carries the F8 violation and the driver will not emit it as "ok".
    return best_routes, best_bases, s.evaluate(best_routes, best_bases, best_modes), stats


def _roulette(weights: dict, rng: random.Random):
    total = sum(weights.values())
    if total <= 0:
        weights = {k: 1.0 for k in weights}
        total = float(len(weights))
    r = rng.random() * total
    acc = 0.0
    for k, w in weights.items():
        acc += w
        if r <= acc:
            return k
    return next(reversed(weights))
