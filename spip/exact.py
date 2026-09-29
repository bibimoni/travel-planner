"""Exact small-instance solver: complete enumeration with live pruning
(SPEC_CORE §6).

Solution space (SPEC_CORE §3): every POI is assigned to a day in {1..D} or
left out; each day is an ordered route from the day's start base to the day's
end base; the day-1 start base is the instance start base; every later day
starts where the previous day ended. Cross-day coupling is exactly: the money
budget (F5), visit-once (F1), mandatory coverage (F8), the worst-day term μ,
and (optionally) the diversity floor against previously emitted plans.

Enumeration:
  1. enumerate end-base sequences (|B|^D combos, forced to `end_base_fixed`
     when the instance pins one);
  2. enumerate day assignments (D+1 choices per POI), pruning on
     capacity/accessibility eligibility, window-day availability, mandatory
     placement, and a partial-fees money bound;
  3. per (day, assigned-set, start-base, end-base) find the per-day route
     minimizing (money_d + travel_minutes_d) over all orders with window /
     horizon / fatigue pruning — cached, since many assignments share sets.

The returned plan is re-evaluated by the shared Evaluator, so what is
reported is exactly what the checker audits. `stats["complete"]` is False if a
time/node budget cut the search short (then the incumbent carries no
optimality certificate).
"""

from __future__ import annotations

import itertools
import math
import time

from .evaluate import Evaluator
from .schema import InstanceError, LEDGER_TOL
from .diversity import jaccard_distance


def earliest_service(inst, pidx: int, day: int, arrive: int):
    """Canonical earliest feasible service start at place pidx on day `day`,
    arriving at absolute minute `arrive`. Returns (start, (e, l)) or None."""
    p = inst.places[pidx]
    best = None
    for (e, l) in p.windows.get(day, ()):
        s = arrive if arrive > e else e
        if s + p.duration <= l:
            if best is None or s < best[0]:
                best = (s, (e, l))
    return best


def _fee_of(p, n_members):
    """F5 venue-fee arithmetic, single definition for BOTH exact-solver fee
    sites (decision record item 6, amendment A1 / J1-Q9: previously hard-coded
    two-kind at what was then exact.py:105-106 and :222/:224, which would
    under-bill a per_minute venue and mis-certify the budget comparison).
    Mirrors Evaluator/checker bit-for-bit:
      per_person -> fee * n_members;  per_minute -> fee * q_i once per party
      (Place.duration; realized dwell is never billed);  shared -> fee.
    """
    if p.fee_kind == "per_person":
        return p.fee * n_members
    if p.fee_kind == "per_minute":
        return p.fee * p.duration
    return p.fee  # "shared"


class ExactSolver:
    def __init__(self, inst, banned_assignments=None, time_limit_s: float | None = None,
                 max_perm_nodes: int | None = None):
        self.inst = inst
        self.banned = list(banned_assignments or [])
        self.time_limit_s = time_limit_s
        self.max_perm_nodes = max_perm_nodes
        self.ev = Evaluator(inst)
        self.stats = {
            "assignments_evaluated": 0,
            "day_route_solves": 0,
            "day_cache_hits": 0,
            "perm_nodes": 0,
            "banned_skips": 0,
            "complete": True,
        }
        self._t0 = None
        self._day_cache: dict = {}
        poi = inst.pois
        # static eligibility (F6 is membership-static): capacity + accessibility
        self._eligible = {}
        for p in poi:
            ok = inst.n_members <= p.capacity + 1e-9
            if ok:
                for h in inst.members:
                    if not p.accessible.get(h, True):
                        ok = False
                        break
            self._eligible[p.idx] = ok
        self._window_days = {p.idx: sorted(p.windows.keys()) for p in poi}
        self._mandatory = [p.idx for p in poi if p.mandatory]
        self._pois = [p.idx for p in poi]
        self._exc = _exc_pairs(inst)

    # ------------------------------------------------------------------ #
    def _timed_out(self) -> bool:
        return (self.time_limit_s is not None
                and time.monotonic() - self._t0 > self.time_limit_s)

    def _best_day_route(self, day: int, S: tuple, sb: int, eb: int):
        """Min (money_d + travel_d) feasible order of S, or None. Cached."""
        key = (day, S, sb, eb)
        hit = self._day_cache.get(key, None)
        if hit is not None:
            self.stats["day_cache_hits"] += 1
            return hit[1]
        self.stats["day_route_solves"] += 1
        result = self._enumerate_day(day, S, sb, eb)
        self._day_cache[key] = (True, result)
        return result

    def _enumerate_day(self, day: int, S: tuple, sb: int, eb: int):
        inst = self.inst
        A_d = inst.config.day_start_abs[day - 1]
        horizon_end = A_d + inst.config.day_budget[day - 1]
        fees = sum(_fee_of(inst.places[i], inst.n_members) for i in S)
        lodging = inst.lodging_cost[inst.places[eb].pid]
        budget_left = inst.config.money_budget  # per-day upper bound prune uses full G
        psi = [inst.mode.fatigue_rate(h) for h in inst.members]  # per-member kcal/min
        limits = [inst.fatigue_limit.get(h) for h in inst.members]

        best = {"cost": math.inf, "seq": None, "travel": 0, "money": 0.0}

        def rec(prefix, pool, cur, t, travel_min, travel_cost, fatigue):
            if self._timed_out() or (self.max_perm_nodes is not None
                                     and self.stats["perm_nodes"] >= self.max_perm_nodes):
                self.stats["complete"] = False
                return
            if fees + travel_cost + lodging > budget_left + 1e-9:
                return  # money prune (other days add nonnegatively)
            if not pool:
                leg = inst.travel_min(cur, eb, t)
                if t + leg > horizon_end:
                    return  # F4
                new_fatigue = [fatigue[m] + psi[m] * leg for m in range(len(inst.members))]
                for m, h in enumerate(inst.members):
                    lim = limits[m]
                    if lim is not None and new_fatigue[m] > lim + LEDGER_TOL:
                        return  # F7 on the closing leg (evaluator charges it too)
                money_d = fees + travel_cost + inst.arc_cost(cur, eb) + lodging
                travel_d = travel_min + leg
                cost = money_d + travel_d
                if cost < best["cost"] - 1e-9:
                    best["cost"] = cost
                    best["seq"] = prefix
                    best["travel"] = travel_d
                    best["money"] = money_d
                return
            for k in range(len(pool)):
                j = pool[k]
                self.stats["perm_nodes"] += 1
                leg_min = inst.travel_min(cur, j, t)
                arrive = t + leg_min
                es = earliest_service(inst, j, day, arrive)
                if es is None:
                    continue
                s, _win = es
                pj = inst.places[j]
                okf = True
                new_fatigue = []
                for m, h in enumerate(inst.members):
                    lim = limits[m]
                    # Running-peak F7 with leg-then-stop endpoint checks
                    # (item2-rev2 amendment B1): the merged leg+stop check
                    # could let a negative stop increment mask an after-leg
                    # peak violation; checking each endpoint separately is
                    # exactly the lemma's hypotheses (i)-(ii). The prune needs
                    # NO sign condition on phi: a violated endpoint peak is
                    # inherited by every completion (prefix causality).
                    after_leg = fatigue[m] + psi[m] * leg_min
                    if lim is not None and after_leg > lim + LEDGER_TOL:
                        okf = False
                        break
                    after_stop = after_leg + pj.fatigue.get(h, 0.0)
                    new_fatigue.append(after_stop)
                    if lim is not None and after_stop > lim + LEDGER_TOL:
                        okf = False
                        break
                if not okf:
                    continue
                rec(prefix + (j,), pool[:k] + pool[k + 1:], j, s + pj.duration,
                    travel_min + leg_min, travel_cost + inst.arc_cost(cur, j),
                    new_fatigue)

        rec(tuple(), list(S), sb, A_d, 0, 0.0, [0.0] * len(inst.members))
        if best["seq"] is None:
            return None  # infeasible set on this day
        return (best["seq"], best["money"], best["travel"])

    # ------------------------------------------------------------------ #
    def solve(self):
        inst = self.inst
        D = inst.config.days
        self._t0 = time.monotonic()

        if any(not self._eligible[i] or not self._window_days[i] for i in self._mandatory):
            return None, None, None, {**self.stats, "complete": True,
                                      "infeasible": "mandatory place is static-ineligible"}

        if inst.end_base_fixed is not None:
            fixed = inst.place_index[inst.end_base_fixed]
            base_combos = [(fixed,) * D]
        else:
            bases = [b.idx for b in inst.bases]
            base_combos = list(itertools.product(bases, repeat=D))
        # Per-day night pins (Config.night_pins): restrict combo enumeration to
        # chains whose day-d end base equals the pin. Sitting next to the pin
        # filter, not inside _assign_rec, so honestly-certified 'complete' still
        # means every feasible chain was actually scored.
        if inst.night_pin_idx:
            base_combos = [tuple(b if d not in inst.night_pin_idx else inst.night_pin_idx[d]
                                 for d, b in enumerate(combo))
                           for combo in base_combos]
            base_combos = sorted(set(base_combos))

        best = {"key": None, "routes": None, "end_bases": None}
        for end_bases in base_combos:
            if self._timed_out():
                self.stats["complete"] = False
                break
            self._assign_rec(0, [[] for _ in range(D)], end_bases, best, fees_so_far=0.0)
        stats = dict(self.stats)
        if best["routes"] is None:
            return None, None, None, {**stats, "infeasible": True}
        ev = self.ev.evaluate(best["routes"], best["end_bases"])
        return best["routes"], best["end_bases"], ev, stats

    # ------------------------------------------------------------------ #
    def _assign_rec(self, k, day_sets, end_bases, best, fees_so_far):
        inst = self.inst
        D = inst.config.days
        if self._timed_out():
            self.stats["complete"] = False
            return
        pois = self._pois
        lodging_total = sum(inst.lodging_cost[inst.places[b].pid] for b in end_bases)
        if fees_so_far + lodging_total > inst.config.money_budget + 1e-9:
            return  # money prune: even with zero travel cost the budget is blown
        if k == len(pois):
            self._eval_assignment(day_sets, end_bases, best)
            return
        i = pois[k]
        if not self._eligible[i] or not self._window_days[i]:
            # cannot ever be visited: force day 0
            if inst.places[i].mandatory:
                return
            self._assign_rec(k + 1, day_sets, end_bases, best, fees_so_far)
            return
        # day 0 (skip) — forbidden for mandatory places
        if not inst.places[i].mandatory:
            self._assign_rec(k + 1, day_sets, end_bases, best, fees_so_far)
        fee_i = _fee_of(inst.places[i], inst.n_members)
        for d in self._window_days[i]:
            if fees_so_far + fee_i + lodging_total > inst.config.money_budget + 1e-9:
                continue  # money prune: adding i can only make money worse
            day_sets[d - 1].append(i)
            self._assign_rec(k + 1, day_sets, end_bases, best, fees_so_far + fee_i)
            day_sets[d - 1].pop()

    def _eval_assignment(self, day_sets, end_bases, best):
        inst = self.inst
        D = inst.config.days
        self.stats["assignments_evaluated"] += 1
        visited = set()
        day_routes = []
        money_total = 0.0
        travel_total = 0
        sb = inst.place_index[inst.start_base]
        # F8 incompatible pairs at assignment level
        for d in range(D):
            S = tuple(sorted(day_sets[d]))
            visited.update(S)
        for (a, b) in self._exc:
            if a in visited and b in visited:
                return
        # mandatory coverage
        for i in self._mandatory:
            if i not in visited:
                return
        # diversity floor vs banned assignments
        if self.banned:
            pairs = {(inst.places[i].pid, d + 1) for d in range(D) for i in day_sets[d]}
            for banned in self.banned:
                if jaccard_distance(pairs, banned) < inst.config.min_diversity - 1e-9:
                    self.stats["banned_skips"] += 1
                    return
        for d in range(D):
            S = tuple(sorted(day_sets[d]))
            res = self._best_day_route(d + 1, S, sb, end_bases[d])
            if res is None:
                return
            seq, money_d, travel_d = res
            money_total += money_d
            travel_total += travel_d
            day_routes.append(seq)
            sb = end_bases[d]
        if money_total > inst.config.money_budget + 1e-9:
            return

        # objective
        gval = self.ev.gval
        per_day_u = [sum(gval[i] for i in day_routes[d]) for d in range(D)]
        if inst.config.mu_day_mode == "rest_penalized":
            # parity with Evaluator._mu_days: a visitless day enters mu at 0.0
            # when some unvisited POI still has an open window on it; days that
            # are empty because the trip is exhausted stay excused.
            visited_idx = {i for r in day_routes for i in r}
            remain = [p for p in inst.places if p.idx not in visited_idx]
            used = []
            for d in range(D):
                if per_day_u[d] > 0:
                    used.append(per_day_u[d])
                elif any(p.windows.get(d + 1) for p in remain):
                    used.append(0.0)
        else:
            used = [u for u in per_day_u if u > 0]
        mu = min(used) if used else 0.0
        V = {}
        for h in inst.members:
            tot = sum(inst.places[i].values.get(h, 0.0) for d in range(D) for i in day_routes[d])
            V[h] = tot / inst.normalizers[h]
        nu = min(V.values()) if V else 0.0
        L1 = (sum(inst.weights[h] * V[h] for h in inst.members)
              + inst.config.lambda_day * mu + inst.config.lambda_member * nu)
        L2 = money_total + travel_total
        key = (round(L1, 9), -round(L2, 9))
        if best["key"] is None or key > best["key"]:
            best["key"] = key
            best["routes"] = [tuple(r) for r in day_routes]
            best["end_bases"] = list(end_bases)


def _exc_pairs(inst):
    pairs = set()
    for p in inst.places:
        for q in p.incompatible_with:
            pairs.add((min(p.pid, q), max(p.pid, q)))
    return {(inst.place_index[a], inst.place_index[b]) for (a, b) in pairs}


def exact_solve(inst, seed: int = 0, time_limit_s: float | None = None,
                max_perm_nodes: int | None = None, banned_assignments=None):
    if len(inst.leg_modes) > 1:
        raise InstanceError("exact solver certifies mode-fixed instances only "
                            "(D3): len(leg_modes) > 1; use the heuristic stack")
    solver = ExactSolver(inst, banned_assignments=banned_assignments,
                         time_limit_s=time_limit_s, max_perm_nodes=max_perm_nodes)
    routes, end_bases, ev, stats = solver.solve()
    return routes, end_bases, ev, stats
