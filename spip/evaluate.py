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

from .bookings import booking_cost, booking_runs
from .schema import Instance, LEDGER_TOL

# Unified ledger/objective comparison tolerance (decision_r3_item2 amendment
# B3 / J1-Q3): value lives in spip.schema; the checker re-declares it
# literally (stdlib-only) and the suite asserts the declarations match.
EPS = LEDGER_TOL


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
    # Per-leg modes actually replayed (decision_r3_item4): one mode id per
    # traversed leg, len == len(seq) + 1, last entry = return-leg mode.
    # Always filled (default mode repeated for single-mode instances).
    leg_modes: tuple = ()
    # F7 running-peak diagnostics (energy recast, decision_r3_item2 rev2):
    # per-member running ledger peak, peak slack W_h - peak (members with a
    # limit), and canonical leg minutes inside the (last) peak-attaining
    # prefix (the slack-certificate UB span, item1 amendment A4). Additive
    # only; no pre-existing key renamed.
    fatigue_peak: dict = field(default_factory=dict)  # member -> peak ledger
    fatigue_slack: dict = field(default_factory=dict)  # member -> W_h - peak
    fatigue_peak_travel: dict = field(default_factory=dict)  # member -> leg minutes inside peak prefix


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
        # hoisted F8 data: scanning all places per evaluate() call dominates at n>>100
        self._mandatory = [p.pid for p in inst.places if p.mandatory]  # instance order: keep violation text/ordering identical
        self._incompat = [(p.pid, p.incompatible_with) for p in inst.places
                          if p.incompatible_with]
        # hoisted per-place member values in member order (kills dict.get per pair)
        self._vals = {p.pid: [p.values.get(h, 0.0) for h in inst.members]
                      for p in inst.places}
        # group value per place index: v_i^G = sum_h omega_h * v_hi / R_h
        self.gval = {}
        for p in inst.places:
            self.gval[p.idx] = sum(
                inst.weights[h] * p.values.get(h, 0.0) / inst.normalizers[h]
                for h in inst.members
            )
        # Per-leg modes (decision_r3_item4): mode registry and the set of
        # "car" modes billed per booking run (A1: base_fare > 0 or
        # cost_per_min > 0). Empty car set => old per-leg billing everywhere.
        self._modes_by_id = dict(inst.modes) if inst.modes else {inst.mode.mid: inst.mode}
        self._car_modes = frozenset(
            mid for mid, mm in self._modes_by_id.items()
            if mm.base_fare > 0 or mm.cost_per_min > 0)

    def _arc_cost_m(self, i: int, j: int, mobj) -> float:
        """Per-leg money cost under `mobj` -- NON-car modes only (car modes
        bill per booking run instead). Identical float arithmetic to
        Instance.arc_cost on the default-mode fast path."""
        inst = self.inst
        if mobj.mid == inst.mode.mid:
            return inst.arc_cost(i, j)
        mult = 1.0 if mobj.cost_kind == "flat" else float(inst.n_members)
        return mobj.cost_per_km * inst.dist_km(i, j) * mult

    def _mu_days(self, days: list, viewed: set) -> list:
        """Day population for worst-day fairness mu (used-day utilities).

        'used_only' (default): only days containing a value visit -- rest/transfer
        days are invisible to mu (R1 semantics).
        'rest_penalized': a day with no value visit still enters mu at 0.0 when
        the trip left value on the table that could have been placed on that day --
        i.e. some unvisited POI has an open window on it. Days that are empty
        because nothing feasible-was-left remain excused. This removes the
        sign-inversion where lambda_day>0 made day-packing MORE attractive than
        a sparse second day (defense finding, opt-in via config mu_day_mode)."""
        if self.inst.config.mu_day_mode != "rest_penalized":
            return [x.utility for x in days if x.has_value_visit]
        out = []
        for di, x in enumerate(days, start=1):
            if x.has_value_visit:
                out.append(x.utility)
                continue
            wasted = any(p.pid not in viewed and p.windows.get(di)
                         for p in self.inst.places)
            out.append(0.0 if wasted else None)
        return [u for u in out if u is not None]

    # ------------------------------------------------------------------ #
    def eval_day(self, day: int, seq: tuple, start_base: int, end_base: int,
                 leg_modes: tuple | None = None) -> DayEval:
        # leg_modes[k] = mode of the leg into seq[k]; leg_modes[len(seq)] =
        # return-leg mode (spip-plan/2). None => default mode on every leg
        # (spip-plan/1 semantics; every committed instance behaves as before).
        if leg_modes is None:
            leg_modes = (self.inst.config.travel_mode,) * (len(seq) + 1)
        else:
            leg_modes = tuple(str(m) for m in leg_modes)
            if len(leg_modes) != len(seq) + 1:
                raise ValueError(
                    f"leg_modes has {len(leg_modes)} entries, want len(seq)+1 "
                    f"= {len(seq) + 1}")
            for m in leg_modes:
                if m not in self._modes_by_id:
                    raise ValueError(f"unknown leg mode {m!r}")
        key = (day, seq, start_base, end_base, leg_modes)
        hit = self._day_cache.get(key)
        if hit is not None:
            return hit
        out = self._eval_day(day, seq, start_base, end_base, leg_modes)
        self._day_cache[key] = out
        return out

    def _eval_day(self, day: int, seq: tuple, start_base: int, end_base: int,
                  leg_modes: tuple) -> DayEval:
        inst = self.inst
        A_d = inst.config.day_start_abs[day - 1]
        horizon_end = A_d + inst.config.day_budget[day - 1]
        de = DayEval(day=day, seq=seq, start_base=start_base, end_base=end_base,
                     feasible=True, depart_base=A_d, lodging=inst.lodging_cost[inst.places[end_base].pid],
                     leg_modes=leg_modes)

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
            if p.fee_kind == "per_minute":
                # time-metered venue fee: the FIXED service duration q_i is
                # billed, once per party; realized dwell / waiting is never
                # billed (decision record item 6, A3/Q8(iii); I2 invariant)
                de.fees += p.fee * p.duration
            elif p.fee_kind == "per_person":
                de.fees += p.fee * inst.n_members
            else:  # "shared"
                de.fees += p.fee
            de.utility += self.gval[idx]
            if self.gval[idx] > 0:
                de.has_value_visit = True

        # F3/F4: canonical earliest schedule replay, with the F7 energy ledger
        # accumulated in the mandated running-peak order (amendment B1): per
        # stop -- (i) leg increment psi_h * leg, peak-check; (ii) stop
        # increment phi_hj, peak-check; after the route, the closing return-leg
        # increment, peak-check. Under the shipped phi >= 0 instances the peak
        # coincides with the old day-total; signed recovery phi at
        # `recovers: true` stops lowers the SUBSEQUENT ledger, never the past.
        fatigue = {h: 0.0 for h in inst.members}
        peak = {h: 0.0 for h in inst.members}
        peak_travel = {h: 0.0 for h in inst.members}
        legs_done = 0.0  # canonical leg minutes accumulated so far

        def _f7_increment(h, amount, verb, place_pid=None):
            fatigue[h] += amount
            if fatigue[h] >= peak[h]:
                # "max over peak-attaining prefixes": on ties keep the LATEST
                # prefix (more canonical leg minutes inside it)
                peak[h] = fatigue[h]
                peak_travel[h] = legs_done
            lim = inst.fatigue_limit.get(h)
            if lim is not None and fatigue[h] > lim + LEDGER_TOL:
                de.feasible = False
                where = f" at {place_pid}" if place_pid else ""
                de.violations.append(
                    ("F7", f"member {h} day {day}: {verb} raises running fatigue peak "
                           f"to {peak[h]:.6g} > limit {lim:g}{where}"))

        t = A_d
        cur = start_base
        travel_min = 0
        travel_cost = 0.0
        windows_ok = True
        # Per-leg booking ledgers (decision_r3_item4): mode id, distance and
        # BUCKET-FREE base minutes per traversed leg, billed per booking run
        # below. Money thus depends on (seq, modes, bases) only; realized
        # bucket-scaled traversal sets timing/L2 minutes/F7, never money
        # (amendments A1/A2 -- the schedule-independence re-proof).
        leg_mode_ids: list = []
        leg_dists: list = []
        leg_bmins: list = []
        for k, idx in enumerate(seq):
            p = inst.places[idx]
            mobj = self._modes_by_id[leg_modes[k]]
            leg_base = inst.base_time_min_m(cur, idx, mobj)
            leg = inst.travel_min_m(cur, idx, t, mobj)
            travel_min += leg
            if mobj.mid not in self._car_modes:
                travel_cost += self._arc_cost_m(cur, idx, mobj)
            leg_mode_ids.append(mobj.mid)
            leg_dists.append(inst.dist_km(cur, idx))
            leg_bmins.append(leg_base)
            legs_done += leg
            for h in inst.members:
                _f7_increment(h, mobj.fatigue_rate(h) * leg, "travel leg")
            arrive = t + leg
            # earliest service start inside one window with enough room
            best = None
            for (e, l) in p.windows.get(day, ()):
                s = max(arrive, e)
                if s + p.duration <= l:
                    if best is None or s < best[0]:
                        best = (s, (e, l))
            if best is None:
                windows_ok = False
                de.feasible = False
                de.violations.append(
                    ("F3", f"place {p.pid} day {day}: arrive {arrive}, "
                           f"cannot fit duration {p.duration} in windows {p.windows.get(day, [])}"))
                break
            s, win = best
            depart = s + p.duration
            de.visits.append(VisitEval(place=idx, arrive=arrive, start=s, depart=depart, window=win))
            for h in inst.members:
                _f7_increment(h, p.fatigue.get(h, 0.0), "stop visit", p.pid)
            t = depart
            cur = idx
        # The closing return leg exists whenever the visit chain timed out
        # cleanly -- including on days already ruled infeasible by an F7 peak
        # mid-route (the checker charges it identically; only an F3 window
        # break leaves the day without a complete timing chain).
        if windows_ok:
            mobj = self._modes_by_id[leg_modes[len(seq)]]
            leg_base = inst.base_time_min_m(cur, end_base, mobj)
            leg_end = inst.travel_min_m(cur, end_base, t, mobj)
            travel_min += leg_end
            if mobj.mid not in self._car_modes:
                travel_cost += self._arc_cost_m(cur, end_base, mobj)
            leg_mode_ids.append(mobj.mid)
            leg_dists.append(inst.dist_km(cur, end_base))
            leg_bmins.append(leg_base)
            legs_done += leg_end
            for h in inst.members:
                _f7_increment(h, mobj.fatigue_rate(h) * leg_end, "return leg")
            arrive_end = t + leg_end
            de.arrive_end = arrive_end
            if arrive_end > horizon_end:
                de.feasible = False
                de.violations.append(
                    ("F4", f"day {day}: arrival at end base {arrive_end} > horizon {horizon_end}"))
        # Booking fares (decision_r3_item4, amendment A1 formula): one
        # base_fare per maximal same-mode car run (first base_km km included)
        # + cost_per_km on excess km + cost_per_min on summed bucket-free
        # base minutes. Runs cover exactly the traversed legs (an F3 window
        # break still bills the legs that happened, matching the old
        # per-leg accumulation order). All-zero booking fields (every
        # committed instance) => no runs => byte-identical money.
        for (ra, rb) in booking_runs(leg_mode_ids, self._car_modes):
            travel_cost += booking_cost(
                leg_mode_ids[ra],
                list(zip(leg_dists[ra:rb], leg_bmins[ra:rb])),
                self._modes_by_id[leg_mode_ids[ra]],
            )
        de.fatigue_peak = peak
        de.fatigue_peak_travel = peak_travel
        de.fatigue_slack = {h: inst.fatigue_limit[h] - peak[h]
                            for h in inst.members
                            if inst.fatigue_limit.get(h) is not None}
        de.travel_minutes = travel_min
        de.travel_cost = travel_cost
        return de

    # ------------------------------------------------------------------ #
    def evaluate(self, routes: list, end_bases: list, mandatory_pending: bool = False,
                 leg_modes: list | None = None) -> Eval:
        """Full plan evaluation. routes[d] = tuple of place indices (day d+1).

        end_bases[d] = base index hosting the night after day d+1.
        Day d+1's start base is end_bases[d-1]; day 1 starts at inst.start_base.

        mandatory_pending=True skips the "mandatory place not yet visited" F8
        violation -- used for *intermediate* search states while mandatory
        places are still being inserted (the incompatible-pair half of F8 is
        always enforced). Anything emitted as a final plan is evaluated with
        the default strict semantics.

        leg_modes[d] (optional) = tuple of mode ids for day d+1's legs,
        len(seq)+1 entries, last = return-leg mode (decision_r3_item4);
        None => the instance default mode on every leg.
        """
        inst = self.inst
        if leg_modes is None:
            leg_modes = [None] * inst.config.days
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
            # F2-pin: a night-pinned day must end at its named base
            pin = inst.night_pin_idx.get(d)
            if pin is not None and eb != pin:
                violations.append(
                    ("F2", f"day {d + 1}: night pin requires {inst.places[pin].pid}, got {inst.places[eb].pid}"))
            if inst.end_base_fixed is not None:
                if inst.places[eb].pid != inst.end_base_fixed:
                    violations.append(("F2", f"day {d+1}: end base must be {inst.end_base_fixed}"))
            days.append(self.eval_day(d + 1, tuple(routes[d]), sb, eb, leg_modes[d]))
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
            for pid in self._mandatory:
                if pid not in visited:
                    violations.append(("F8", f"mandatory place {pid} not visited"))
        for pid, qs in self._incompat:
            if pid in visited:
                for q in qs:
                    if q in visited:
                        violations.append(("F8", f"incompatible pair ({pid}, {q}) both visited"))

        # objective components (defined even when infeasible, but scoring uses feasible only)
        # NOTE: iterate in sorted order — `visited` is a set of string ids and hash
        # randomization would otherwise permute the float summation order across
        # processes (defense-r1 defect D1; regression test TestHashOrderDeterminism).
        sv = sorted(visited)
        V = {}
        for j, h in enumerate(inst.members):
            tot = 0.0
            for pid in sv:
                tot += self._vals[pid][j]
            V[h] = tot / inst.normalizers[h]
        per_day_utility = [x.utility for x in days]
        mu_days = self._mu_days(days, visited)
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
    """Render an evaluated plan with canonical times. Multi-mode instances
    emit `spip-plan/2` (per-leg `mode` on visits, `return_mode` per day;
    decision_r3_item4 §1c); single-mode instances emit byte-identical
    `spip-plan/1` documents."""
    from .schema import plan_format_version
    fmt = plan_format_version(inst)
    out_days = []
    for x in ev.days:
        visits = []
        for k, v in enumerate(x.visits):
            rec = {
                "place": inst.places[v.place].pid,
                "arrive": v.arrive, "start": v.start, "depart": v.depart,
            }
            if fmt == "spip-plan/2":
                rec["mode"] = x.leg_modes[k]
            visits.append(rec)
        drec = {
            "day": x.day,
            "start_base": inst.places[x.start_base].pid,
            "end_base": inst.places[x.end_base].pid,
            "visits": visits,
        }
        if fmt == "spip-plan/2":
            drec["return_mode"] = x.leg_modes[-1]
        out_days.append(drec)
    return {
        "schema": fmt,
        "instance_id": inst.iid,
        "solver": solver,
        "seed": seed,
        "days": out_days,
        "objective": ev.objective_block(lexicographic_optimal=(solver == "exact")),
    }
