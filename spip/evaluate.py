"""Canonical schedule evaluation and objective values (SPEC_CORE §3–§5).

This is the search-time feasibility+objective evaluator. The standalone
checker (`spip.checker`) re-derives everything with its own code path; unit
tests use a third, independent oracle. `evaluate` returns an `Eval` with the
canonical earliest-departure schedule (depart the day's start base at A_d),
which by FIFO dominance (SPEC_CORE P3) is feasible iff any schedule for the
same day-sequence and bases is feasible.
"""

from __future__ import annotations

import math
from dataclasses import dataclass, field

from .schema import Instance

EPS = 1e-9


@dataclass
class VisitEval:
    place: int  # place index
    arrive: int
    start: int
    depart: int
    window: tuple  # (e, l) actually used


@dataclass
class DayEval:
    day: int
    seq: tuple  # tuple of place indices (POIs) in order
    start_base: int
    end_base: int
    feasible: bool
    violations: list = field(default_factory=list)  # [(constraint_id, detail)]
    visits: list = field(default_factory=list)  # list[VisitEval]
    arrive_end: int = 0  # arrival at end base
    depart_base: int = 0  # departure from start base (= A_d when feasible)
    travel_minutes: int = 0
    travel_cost: float = 0.0
    fees: float = 0.0
    lodging: float = 0.0
    utility: float = 0.0  # U_d (group value of stops this day)
    has_value_visit: bool = False


@dataclass
class Eval:
    feasible: bool
    violations: list  # [(constraint_id, detail)]
    days: list  # list[DayEval]
    # objective components
    V: dict = field(default_factory=dict)  # member -> V_h
    mu: float = 0.0
    nu: float = 0.0
    L1: float = 0.0
    L2: float = 0.0
    score: float = 0.0
    money: float = 0.0
    travel_minutes: int = 0
    per_day_utility: list = field(default_factory=list)

    def lex_key(self) -> tuple:
        """Lexicographic comparison key: maximize L1, then minimize L2."""
        return (round(self.L1, 9), -round(self.L2, 9))

    def better_than(self, other: "Eval") -> bool:
        if abs(self.L1 - other.L1) > EPS:
            return self.L1 > other.L1
        return self.L2 < other.L2 - EPS

    def objective_block(self, lexicographic_optimal: bool) -> dict:
        return {
            "L1": self.L1, "L2": self.L2, "mu": self.mu, "nu": self.nu,
            "V": dict(self.V), "money": self.money,
            "travel_minutes": self.travel_minutes,
            "per_day_utility": list(self.per_day_utility),
            "lexicographic_optimal": lexicographic_optimal,
        }


class Evaluator:
    """Caches day evaluations; keyed by (day, seq, start_base, end_base)."""

    def __init__(self, inst: Instance):
        self.inst = inst
        self._day_cache: dict = {}
        # group value per place index: v_i^G = sum_h omega_h * v_hi / R_h
        self.gval = {}
        for p in inst.places:
            self.gval[p.idx] = sum(
                inst.weights[h] * p.values.get(h, 0.0) / inst.normalizers[h]
                for h in inst.members
            )

    # ------------------------------------------------------------------ #
    def eval_day(self, day: int, seq: tuple, start_base: int, end_base: int) -> DayEval:
        key = (day, seq, start_base, end_base)
        hit = self._day_cache.get(key)
        if hit is not None:
            return hit
        out = self._eval_day(day, seq, start_base, end_base)
        self._day_cache[key] = out
        return out

    def _eval_day(self, day: int, seq: tuple, start_base: int, end_base: int) -> DayEval:
        inst = self.inst
        A_d = inst.config.day_start_abs[day - 1]
        horizon_end = A_d + inst.config.day_budget[day - 1]
        de = DayEval(day=day, seq=seq, start_base=start_base, end_base=end_base,
                     feasible=True, depart_base=A_d, lodging=inst.lodging_cost[inst.places[end_base].pid])

        # F6 capacity / accessibility and F7 fatigue-per-visit (timing-independent parts)
        for idx in seq:
            p = inst.places[idx]
            if p.kind != "poi":
                de.feasible = False
                de.violations.append(("F1", f"base {p.pid} used as a visit"))
                continue
            if inst.n_members > p.capacity + EPS:
                de.feasible = False
                de.violations.append(
                    ("F6", f"capacity {p.capacity:g} < party size {inst.n_members} at {p.pid}"))
            for h in inst.members:
                if not p.accessible.get(h, True):
                    de.feasible = False
                    de.violations.append(("F6", f"place {p.pid} not accessible to member {h}"))
            de.fees += p.fee * (inst.n_members if p.fee_kind == "per_person" else 1.0)
            de.utility += self.gval[idx]
            if self.gval[idx] > 0:
                de.has_value_visit = True

        # F3/F4: canonical earliest schedule replay
        t = A_d
        cur = start_base
        travel_min = 0
        travel_cost = 0.0
        for idx in seq:
            p = inst.places[idx]
            leg = inst.travel_min(cur, idx, t)
            travel_min += leg
            travel_cost += inst.arc_cost(cur, idx)
            arrive = t + leg
            # earliest service start inside one window with enough room
            best = None
            for (e, l) in p.windows.get(day, ()):
                s = max(arrive, e)
                if s + p.duration <= l:
                    if best is None or s < best[0]:
                        best = (s, (e, l))
            if best is None:
                de.feasible = False
                de.violations.append(
                    ("F3", f"place {p.pid} day {day}: arrive {arrive}, "
                           f"cannot fit duration {p.duration} in windows {p.windows.get(day, [])}"))
                break
            s, win = best
            depart = s + p.duration
            de.visits.append(VisitEval(place=idx, arrive=arrive, start=s, depart=depart, window=win))
            t = depart
            cur = idx
        if de.feasible:
            leg_end = inst.travel_min(cur, end_base, t)
            travel_min += leg_end
            travel_cost += inst.arc_cost(cur, end_base)
            arrive_end = t + leg_end
            de.arrive_end = arrive_end
            if arrive_end > horizon_end:
                de.feasible = False
                de.violations.append(
                    ("F4", f"day {day}: arrival at end base {arrive_end} > horizon {horizon_end}"))
        de.travel_minutes = travel_min
        de.travel_cost = travel_cost

        # F7 fatigue per member (visits + travel), per day
        for h in inst.members:
            limit = inst.fatigue_limit.get(h)
            if limit is None:
                continue
            total = sum(inst.places[idx].fatigue.get(h, 0.0) for idx in seq)
            total += inst.mode.fatigue_per_min * travel_min
            if total > limit + EPS:
                de.feasible = False
                de.violations.append(
                    ("F7", f"member {h} day {day}: fatigue {total:.3f} > limit {limit:g}"))
        return de

    # ------------------------------------------------------------------ #
    def evaluate(self, routes: list, end_bases: list, mandatory_pending: bool = False) -> Eval:
        """Full plan evaluation. routes[d] = tuple of place indices (day d+1).

        end_bases[d] = base index hosting the night after day d+1.
        Day d+1's start base is end_bases[d-1]; day 1 starts at inst.start_base.

        mandatory_pending=True skips the "mandatory place not yet visited" F8
        violation -- used for *intermediate* search states while mandatory
        places are still being inserted (the incompatible-pair half of F8 is
        always enforced). Anything emitted as a final plan is evaluated with
        the default strict semantics.
        """
        inst = self.inst
        violations = []
        days = []
        # structural checks F1/F2
        seen = {}
        for d, seq in enumerate(routes, start=1):
            for idx in seq:
                pid = inst.places[idx].pid
                if inst.places[idx].kind != "poi":
                    violations.append(("F1", f"non-poi {pid} scheduled as visit"))
                if pid in seen:
                    violations.append(
                        ("F1", f"place {pid} visited twice (day {seen[pid]} and day {d})"))
                seen[pid] = d
        sb = inst.place_index[inst.start_base]
        for d in range(inst.config.days):
            eb = end_bases[d]
            if inst.end_base_fixed is not None:
                if inst.places[eb].pid != inst.end_base_fixed:
                    violations.append(("F2", f"day {d+1}: end base must be {inst.end_base_fixed}"))
            days.append(self.eval_day(d + 1, tuple(routes[d]), sb, eb))
            sb = eb
        de_ok = all(x.feasible for x in days)
        money = sum(x.fees + x.travel_cost + x.lodging for x in days)
        travel_minutes = sum(x.travel_minutes for x in days)

        # F5 money budget
        if money > inst.config.money_budget + EPS:
            violations.append(
                ("F5", f"money {money:.3f} > budget {inst.config.money_budget:g}"))

        # F8 mandatory / incompatible
        visited = set(seen.keys())
        if not mandatory_pending:
            for p in inst.places:
                if p.mandatory and p.pid not in visited:
                    violations.append(("F8", f"mandatory place {p.pid} not visited"))
        for p in inst.places:
            if p.pid in visited:
                for q in p.incompatible_with:
                    if q in visited:
                        violations.append(("F8", f"incompatible pair ({p.pid}, {q}) both visited"))

        # objective components (defined even when infeasible, but scoring uses feasible only)
        # NOTE: iterate in sorted order — `visited` is a set of string ids and hash
        # randomization would otherwise permute the float summation order across
        # processes (defense-r1 defect D1; regression test TestHashOrderDeterminism).
        V = {}
        for h in inst.members:
            tot = 0.0
            for pid in sorted(visited):
                tot += inst.places[inst.place_index[pid]].values.get(h, 0.0)
            V[h] = tot / inst.normalizers[h]
        per_day_utility = [x.utility for x in days]
        mu_days = [x.utility for x in days if x.has_value_visit]
        mu = min(mu_days) if mu_days else 0.0
        nu = min(V.values()) if V else 0.0
        L1 = (sum(inst.weights[h] * V[h] for h in inst.members)
              + inst.config.lambda_day * mu
              + inst.config.lambda_member * nu)
        L2 = money + travel_minutes
        score = (L1 - inst.config.cost_weight_money * money
                 - inst.config.cost_weight_time * travel_minutes)

        feasible = de_ok and not violations
        all_viol = list(violations)
        for x in days:
            all_viol.extend(x.violations)
        return Eval(feasible=feasible, violations=all_viol, days=days, V=V, mu=mu, nu=nu,
                    L1=L1, L2=L2, score=score, money=money,
                    travel_minutes=travel_minutes, per_day_utility=per_day_utility)


# ---------------------------------------------------------------------- #
# Plan JSON rendering
# ---------------------------------------------------------------------- #

def plan_to_json(inst: Instance, routes: list, end_bases: list, ev: Eval,
                 solver: str, seed: int) -> dict:
    """Render an evaluated plan in the `spip-plan/1` format with canonical times."""
    out_days = []
    for x in ev.days:
        visits = [{
            "place": inst.places[v.place].pid,
            "arrive": v.arrive, "start": v.start, "depart": v.depart,
        } for v in x.visits]
        out_days.append({
            "day": x.day,
            "start_base": inst.places[x.start_base].pid,
            "end_base": inst.places[x.end_base].pid,
            "visits": visits,
        })
    return {
        "schema": "spip-plan/1",
        "instance_id": inst.iid,
        "solver": solver,
        "seed": seed,
        "days": out_days,
        "objective": ev.objective_block(lexicographic_optimal=(solver == "exact")),
    }


def routes_from_plan_json(inst: Instance, plan: dict):
    """Parse a spip-plan/1 dict back into (routes, end_bases) place-index form."""
    routes = []
    end_bases = []
    for drec in sorted(plan["days"], key=lambda r: r["day"]):
        routes.append(tuple(inst.place_index[v["place"]] for v in drec["visits"]))
        end_bases.append(inst.place_index[drec["end_base"]])
    # fill missing days with empty routes ending at the running base
    while len(routes) < inst.config.days:
        last = end_bases[-1] if end_bases else inst.place_index[inst.start_base]
        routes.append(tuple())
        end_bases.append(last)
    return routes, end_bases
