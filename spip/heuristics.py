"""Shared search machinery for greedy / local search / ALNS.

A solution is `(routes, end_bases)`: routes[d] is the tuple of place indices
visited on day d+1 in order; end_bases[d] is the base index hosting the night
after day d+1. Day d+1 starts at end_bases[d-1]; day 1 starts at the instance
start base. All operators preserve feasibility by construction (destroy never
breaks feasibility; repair inserts only at positions whose full-plan
evaluation is feasible).

Per-leg modes (decision_r3_item4 slice C): on instances whose choice set has
>1 member, solvers additionally carry `modes`: modes[d] is a tuple of
len(routes[d])+1 mode ids --- entry k is the mode of the leg INTO routes[d][k],
the last entry the return-leg mode. `modes=None` is the single-mode fast path
and changes nothing (evaluators default every leg to the instance mode).
Remap rules (deterministic, shared by every move):
 * removing routes[d][pos] drops modes[d][pos] (the removed stop's arrival
   leg); every survivor keeps its arrival mode and the merged arc inherits
   the next surviving leg's mode;
 * inserting at (d, pos) mints the new leg in the default mode
   (`config.travel_mode`, or `leg_modes[0]` if the default is outside the
   choice set) --- construction/repair stays default-mode on minted legs.
"""

from __future__ import annotations

from .evaluate import Evaluator, Eval
from .schema import Instance


class Searcher:
    def __init__(self, inst: Instance):
        self.inst = inst
        self.ev = Evaluator(inst)
        self.poi_idx = [p.idx for p in inst.pois]
        self.base_idx = [p.idx for p in inst.bases]
        # decision_r3_item4: mode minted on a leg created by an insertion when
        # explicit mode state is carried -- stay default-mode unless the choice
        # set excludes the default mode.
        tm = inst.config.travel_mode
        self._new_leg_mode = tm if tm in inst.leg_modes else inst.leg_modes[0]

    def modes_default(self, routes):
        """All-default leg-mode vector for `routes` (multi-mode instances)."""
        m = self._new_leg_mode
        return [tuple([m] * (len(r) + 1)) for r in routes]

    # ------------------------------------------------------------------ #
    def empty_plan(self):
        start_idx = self.inst.place_index[self.inst.start_base]
        if self.inst.end_base_fixed is not None:
            eb = self.inst.place_index[self.inst.end_base_fixed]
            end_bases = [eb] * self.inst.config.days
        else:
            end_bases = [start_idx] * self.inst.config.days
        # Night pins (Config.night_pins): a pinned day always ends at its named
        # base even in the empty plan, so every downstream move starts pinned.
        for d, b in self.inst.night_pin_idx.items():
            end_bases[d] = b
        return [tuple() for _ in range(self.inst.config.days)], end_bases

    def evaluate(self, routes, end_bases, modes=None) -> Eval:
        """Strict plan evaluation (anything emitted as a final plan)."""
        return self.ev.evaluate([tuple(r) for r in routes], list(end_bases),
                                leg_modes=modes)

    def evaluate_partial(self, routes, end_bases, modes=None) -> Eval:
        """Search-state evaluation: tolerates as-yet uninserted mandatory places
        (F8 incompatible pairs still enforced). Used only inside construction
        and repair; final plans always go through `evaluate`."""
        return self.ev.evaluate([tuple(r) for r in routes], list(end_bases),
                                mandatory_pending=True, leg_modes=modes)

    # ------------------------------------------------------------------ #
    def insertion_options(self, routes, end_bases, place_idx, modes=None):
        """Yield (day, pos, new_routes, eval, new_modes) for every feasible
        insertion of place_idx. new_modes is None on the single-mode path."""
        inst = self.inst
        for d in range(inst.config.days):
            seq = routes[d]
            for pos in range(len(seq) + 1):
                new_routes = list(routes)
                new_routes[d] = tuple(seq[:pos]) + (place_idx,) + tuple(seq[pos:])
                nm = None
                if modes is not None:
                    nm = list(modes)
                    nm[d] = tuple(modes[d][:pos]) + (self._new_leg_mode,) \
                        + tuple(modes[d][pos:])
                ev = self.evaluate_partial(new_routes, end_bases, nm)
                if ev.feasible:
                    yield d, pos, new_routes, ev, nm

    def unvisited(self, routes):
        seen = {i for seq in routes for i in seq}
        return [i for i in self.poi_idx if i not in seen]

    def visited(self, routes):
        return [(d, pos, i) for d, seq in enumerate(routes)
                for pos, i in enumerate(seq)]

    # ------------------------------------------------------------------ #
    def _efficiency(self, base_ev: Eval, ev: Eval):
        """Insertion ranking: (ΔL1, ΔL1 / (1 + Δcost)). Δcost = w_c·Δmoney + w_t·Δtravel.

        Ranking by the efficiency ratio with a ΔL1-dominance pre-key is the
        standard prize-per-detour pattern of OP/TOPTW insertion heuristics
        (cf. score²/Δtime seeding in SAILS); scalar L1 alone starves whenever
        cost weights make marginal detours look expensive, while cost alone
        ignores value.
        """
        dL1 = ev.L1 - base_ev.L1
        dcost = (self.inst.config.cost_weight_money * (ev.money - base_ev.money)
                 + self.inst.config.cost_weight_time * (ev.travel_minutes - base_ev.travel_minutes))
        return dL1, dL1 / (1.0 + max(0.0, dcost))

    def best_insertion(self, routes, end_bases, place_idx, modes=None, rng=None,
                       top_jitter=0):
        """Best feasible insertion ranked by _efficiency; returns
        (dL1, ratio, new_routes, ev, d, pos, new_modes) or None if nothing is
        feasible.

        With top_jitter > 1 and an rng, sample uniformly among the top
        `top_jitter` candidates (deterministic under the seeded rng) — used to
        diversify sequential-K runs of otherwise deterministic construction.
        """
        base_ev = self.evaluate_partial(routes, end_bases, modes)
        cands = []
        for d, pos, new_routes, ev, nm in self.insertion_options(
                routes, end_bases, place_idx, modes):
            dL1, ratio = self._efficiency(base_ev, ev)
            cands.append((dL1, ratio, new_routes, ev, d, pos, nm))
        if not cands:
            return None
        cands.sort(key=lambda x: (-x[1], x[4], x[5]))
        if rng is not None and top_jitter > 1 and len(cands) > 1:
            pick = rng.randrange(min(top_jitter, len(cands)))
            return cands[pick]
        return cands[0]

    def regret_insertion(self, routes, end_bases, candidates, k=2, modes=None,
                         rng=None, top_jitter=0):
        """Regret-k insertion over efficiency-ranked options.

        regret(p) = sum_{j=1..k-1} (ratio_j(p) - ratio_1(p)) — the loss of
        efficiency if the best option becomes unavailable; insert the place
        with maximal regret at its best position. Places whose best insertion
        has ΔL1 <= 0 are skipped (never worth visiting under the primary
        objective).
        """
        base_ev = self.evaluate_partial(routes, end_bases, modes)
        best_choice = None  # ((regret, ratio1, dL1), (ratio, new_routes, ev, nm))
        for i in candidates:
            opts = []
            for d, pos, new_routes, ev, nm in self.insertion_options(
                    routes, end_bases, i, modes):
                dL1, ratio = self._efficiency(base_ev, ev)
                opts.append((dL1, ratio, new_routes, ev, nm))
            if not opts:
                continue
            opts.sort(key=lambda x: -x[1])
            if opts[0][0] <= 1e-12 and not self.inst.places[i].mandatory:
                continue
            regret = sum(opts[0][1] - opts[j][1] for j in range(1, min(k, len(opts))))
            if len(opts) == 1:  # only one feasible spot: treat as very urgent
                regret += 10.0
            if rng is not None and top_jitter > 1 and len(opts) > 1:
                pick = rng.randrange(min(top_jitter, len(opts)))
                chosen = opts[pick]
            else:
                chosen = opts[0]
            key = (regret, chosen[1], chosen[0])
            if best_choice is None or key > best_choice[0]:
                best_choice = (key, chosen)
        if best_choice is None:
            return None
        (_key, (dL1, ratio, new_routes, ev, nm)) = best_choice
        return dL1, new_routes, ev, nm
