"""Independent feasibility checker (SPEC_CORE §7).

Deliberately shares NO code path with the search-time evaluator: it parses the
raw instance/output JSON and re-derives travel functions, schedules, budgets,
and objective values on its own. A niche gap between search and auditor shows
up here as a violation, never as a silent pass.

CLI: `python3 -m spip.check INSTANCE.json OUTPUT.json [--expect-lambda-day X]
[--expect-lambda-member X] [--expect-min-diversity X] [--expect-k N]
[--expect-complete]`
Exit codes: 0 = all plans feasible (incl. F9 diversity under the *requested*
floor) and objective blocks self-consistent, or a *certified* infeasibility
report; 1 = violations found (verdict JSON on stdout); 2 = usage / parse
error, or an uncertified infeasibility claim (verdict carries an "error" key).

Trust boundary (revision-2/-3, defense M3 + judge-1 Q2/Q4 + judge-2 D-series):
the `--expect-*` pins carry the *request* side. When a pin is supplied, the
output's metadata value is advisory only and any metadata/request mismatch is a
TRUST violation; the recomputation uses the pinned (requested) values.
Fortification details:
- `plans: []` + `"status": "infeasible"` passes only when (a) metadata.complete
  is true — a solver-provenance marker (only the exact method sets it); the
  marker is *schema-checked, not re-derived*: the checker certifies the
  document, not the computation — or (b) the instance's infeasibility is
  *statically proven* by the checker itself (a mandatory place pair sharing an
  incompatibility edge; `statically_proven_infeasible` advisory field). Else
  exit 2.
- Travel/L2 convention (pinned, SPEC §5): travel minutes = *traversal* minutes
  Σ t_leg at each leg's reported departure time. The checker accumulates the
  same `leg` it computes for F3; on canonical schedules this equals elapsed
  (arrive − dep_prev) identically, and the convention is now shared for delayed
  schedules too (waiting never enters L2).
- Plan-count trust (SPEC §6/§7): with `--expect-k N`, underdelivery of plans
  passes ONLY as a flagged shortfall (`diversity_satisfied: false`), never
  silently; independently of the pin, `diversity_satisfied: true` requires
  `len(plans) == metadata.k`.
- OBJ tolerance is relative: 1e-9 * max(1, |recomputed|).
"""

from __future__ import annotations

import argparse
import json
import math
import sys

EARTH_RADIUS_KM = 6371.0088
MINDAY = 1440
TOL = 1e-6
# Ledger comparisons (F7 running-peak fatigue, F5 money) use 1e-9 -- the same
# value as spip.schema.LEDGER_TOL, re-declared here as a LITERAL because the
# checker stays stdlib-only and spip-import-free (decision_r3_item2 amendment
# B3 / J1-Q3); a suite test asserts the two declarations match. The coarser
# TOL survives only for non-ledger timestamp/window replays over user-reported
# times (input-noise semantics, not part of the proof surface).
LEDGER_TOL = 1e-9


# Booking helpers: TEXTUAL mirror of spip/bookings.py (decision_r3_item4
# amendment A3 artifact 3: the checker stays spip-import-free, so the grouping
# helper is re-declared, not imported). tests/test_smoke_lead.py::
# TestBookingRunParity asserts bit-for-bit agreement of both declarations.
def booking_runs(day_leg_modes: list, car_modes: frozenset) -> list:
    """Maximal same-mode car runs within one day (start, end-exclusive)."""
    runs = []
    i, n = 0, len(day_leg_modes)
    while i < n:
        m = day_leg_modes[i]
        j = i + 1
        while j < n and day_leg_modes[j] == m:
            j += 1
        if m in car_modes:
            runs.append((i, j))
        i = j
    return runs


def booking_cost(run_mode: str, legs: list, mode_obj) -> float:
    """A1 fare: base_fare once per moved run (first base_km included) +
    cost_per_km on excess km + cost_per_min x bucket-free base minutes."""
    dist = 0.0
    minutes = 0.0
    for d, bm in legs:
        dist += d
        minutes += bm
    cost = mode_obj.cost_per_km * max(0.0, dist - mode_obj.base_km)
    cost += mode_obj.cost_per_min * minutes
    if dist > 0.0:
        cost += mode_obj.base_fare
    return cost


class _ModeRec:
    """Tiny local per-mode record (mirrors schema.Mode's replay fields)."""

    def __init__(self, mm):
        self.speed_kmh = float(mm["speed_kmh"])
        self.cost_per_km = float(mm.get("cost_per_km", 0.0))
        self.cost_kind = mm.get("cost_kind", "flat")
        self.fpm = mm.get("fatigue_per_min", 0.0)
        self.base_fare = float(mm.get("base_fare", 0.0))
        self.base_km = float(mm.get("base_km", 0.0))
        self.cost_per_min = float(mm.get("cost_per_min", 0.0))

    def fpm_of(self, h):
        f = self.fpm
        if isinstance(f, dict):
            return float(f.get(h, 0.0))
        return float(f)


# ---------------------------------------------------------------------- #
# Independent travel / schedule machinery (checker's own implementation)
# ---------------------------------------------------------------------- #

def _hav(lat1, lon1, lat2, lon2):
    p1, p2 = math.radians(lat1), math.radians(lat2)
    a = (math.sin(math.radians(lat2 - lat1) / 2) ** 2
         + math.cos(p1) * math.cos(p2) * math.sin(math.radians(lon2 - lon1) / 2) ** 2)
    return 2 * EARTH_RADIUS_KM * math.asin(math.sqrt(a))


class RawInstance:
    """Minimal independently-parsed view of the instance JSON."""

    def __init__(self, raw: dict):
        if raw.get("schema") != "spip-instance/1":
            raise ValueError("not a spip-instance/1 document")
        self.raw = raw
        self.id = raw["id"]
        c = raw["config"]
        self.days = int(c["days"])
        self.A = [int(x) for x in c["day_start_abs"]]
        self.B = [int(x) for x in c["day_budget"]]
        self.G = float(c["money_budget"])
        self.lambda_day = float(c.get("lambda_day", 0.0))
        self.lambda_member = float(c.get("lambda_member", 0.0))
        self.mu_day_mode = str(c.get("mu_day_mode", "used_only"))
        # Per-day night pins: independent view of config.night_pins (F2-pin.
        # days are 1-based in the config and on the wire).
        self.night_pins = {int(d): str(b)
                           for d, b in (c.get("night_pins") or {}).items()}
        self.mode_id = c["travel_mode"]
        m = raw["travel"]["modes"][self.mode_id]
        self.speed = float(m["speed_kmh"])
        self.cost_km = float(m.get("cost_per_km", 0.0))
        self.cost_kind = m.get("cost_kind", "flat")
        self.fpm = m.get("fatigue_per_min", 0.0)  # float or per-member dict
        # Per-leg modes (decision_r3_item4): every travel.modes entry parsed
        # into a local record; a mode is a "car" (billed per booking run)
        # when base_fare > 0 or cost_per_min > 0 (shipped convention).
        self.modes = {mid: _ModeRec(mm) for mid, mm in raw["travel"]["modes"].items()}
        self.car_modes = frozenset(mid for mid, mm in self.modes.items()
                                   if mm.base_fare > 0 or mm.cost_per_min > 0)
        self.buckets = [(int(a), int(b), float(f)) for a, b, f in raw["travel"]["buckets"]]
        # matrix rows are stored nested per mode by the bake pipeline
        # (fetch_matrix_osrm.py): {"car": {"i|j": min}}. The independent
        # checker must flatten them exactly like schema.load_instance,
        # otherwise every key lookup misses and the checker silently
        # recomputes a DIFFERENT (haversine) travel time than the solver.
        matrix = raw["travel"].get("matrix") or {}
        if matrix and isinstance(next(iter(matrix.values())), dict):
            matrix = matrix.get(raw["config"]["travel_mode"]) or {}
        self.matrix = matrix
        matrix_km = raw["travel"].get("matrix_km") or {}
        if matrix_km and isinstance(next(iter(matrix_km.values())), dict):
            matrix_km = matrix_km.get(raw["config"]["travel_mode"]) or {}
        self.matrix_km = matrix_km
        self.members = [x["id"] for x in raw["party"]["members"]]
        self.N = len(self.members)
        self.weights = {x["id"]: float(x.get("weight", 1.0)) for x in raw["party"]["members"]}
        wsum = sum(self.weights.values())
        # weights are normalized at load time by the schema; recompute raw sums to compare
        self.raw_weight_sum = wsum
        self.R = {h: float(v) for h, v in raw["party"]["normalizers"].items()}
        self.fatigue_limit = dict(raw["party"].get("fatigue_limit") or {})
        self.places = {p["id"]: p for p in raw["places"]}
        self.start_base = raw["start_base"]
        self.lodging = {k: float(v) for k, v in raw.get("lodging_cost", {}).items()}
        self.end_fixed = raw.get("end_base_fixed")
        self.dmin = float(c.get("min_diversity", 0.0))

    def fpm_of(self, h):
        """Per-member leg fatigue rate psi_h (kcal/min); flat float or dict."""
        f = self.fpm
        if isinstance(f, dict):
            return float(f.get(h, 0.0))
        return float(f)

    def factor(self, tau):
        tod = tau % MINDAY
        for a, b, f in self.buckets:
            if a <= tod < b:
                return f
        raise ValueError(f"bucket gap at tod={tod}")

    def base_min(self, i_pid, j_pid, mode):
        """Bucket-free base duration of the arc under `mode` (schema
        base_time_min_m): default-mode base minutes x default.speed/mode.speed,
        identical op order."""
        key = f"{i_pid}|{j_pid}"
        if key in self.matrix:
            base = float(self.matrix[key])
        else:
            a, b = self.places[i_pid], self.places[j_pid]
            base = 60.0 * _hav(a["lat"], a["lon"], b["lat"], b["lon"]) / self.speed
        return base * self.speed / mode.speed_kmh

    def t_min(self, i_pid, j_pid, tau, mode=None):
        """Independent re-implementation of SPEC_CORE §2 (rev. 2): integrate the
        time-of-day speed profile until dist(i,j) is covered. Real-valued minutes."""
        if mode is None:
            mode = self.modes[self.mode_id]
        base = self.base_min(i_pid, j_pid, mode)
        remaining = base  # base minutes at full speed
        t = float(tau)
        dur = 0.0
        for _ in range(100):
            tod = t % MINDAY
            span = None
            for (a, b, f) in self.buckets:
                if a <= tod < b:
                    span = b - tod
                    cover = span / f
                    if cover >= remaining - 1e-12:
                        return dur + remaining * f
                    remaining -= cover
                    dur += span
                    t += span
                    break
            if span is None:
                raise ValueError(f"bucket gap at tod={tod}")
        raise ValueError("t_min did not converge")

    def dist(self, i_pid, j_pid):
        """SPEC_CORE §2: a matrix override stores base minutes; the implied
        distance is minutes x speed/60 (cost must use it too, MAJOR-7 fix)."""
        key = f"{i_pid}|{j_pid}"
        if key in self.matrix:
            # matrix_km keeps the REAL road kilometres (immune to speed
            # overrides); without it the implied = minutes x speed/60
            real_km = self.matrix_km.get(key)
            if real_km is not None:
                return float(real_km)
            return float(self.matrix[key]) * self.speed / 60.0
        a, b = self.places[i_pid], self.places[j_pid]
        return _hav(a["lat"], a["lon"], b["lat"], b["lon"])

    def arc_cost(self, i_pid, j_pid):
        mult = 1.0 if self.cost_kind == "flat" else float(self.N)
        return self.cost_km * self.dist(i_pid, j_pid) * mult


# ---------------------------------------------------------------------- #
# Constraint replay
# ---------------------------------------------------------------------- #

def _check_day(inst: RawInstance, plan: dict, drec: dict, seen: dict, out: list, Vsum: dict):
    d = int(drec["day"])
    A_d = inst.A[d - 1]
    horizon = A_d + inst.B[d - 1]
    visits = drec["visits"]
    money = 0.0
    travel_min = 0
    fatigue = {h: 0.0 for h in inst.members}
    peak = {h: 0.0 for h in inst.members}
    utility = 0.0

    prev_pid = drec["start_base"]
    prev_dep = A_d
    # Per-leg mode ledger (decision_r3_item4, spip-plan/2): visit record
    # `mode`, day record `return_mode`; absent => default mode. Booking fares
    # bill BUCKET-FREE base minutes (amendment A1) per maximal same-mode car
    # run (A3); intermediate walk legs break a run but are billed per-leg.
    leg_mode_ids = []
    leg_dists = []
    leg_bmins = []
    day_arc_cost = 0.0

    def _resolve_mode(mid, ctx):
        if mid not in inst.modes:
            out.append(("SCHEMA", f"day {d}: unknown {ctx} {mid!r}"))
            return inst.mode_id
        return mid

    def _bill_leg(a_pid, b_pid, mode_id, mrec, bm):
        nonlocal day_arc_cost
        leg_mode_ids.append(mode_id)
        leg_dists.append(inst.dist(a_pid, b_pid))
        leg_bmins.append(bm)
        if mode_id not in inst.car_modes:
            if mode_id == inst.mode_id:
                day_arc_cost += inst.arc_cost(a_pid, b_pid)
            else:
                mult = 1.0 if mrec.cost_kind == "flat" else float(inst.N)
                day_arc_cost += mrec.cost_per_km * inst.dist(a_pid, b_pid) * mult

    for rec in visits:
        pid = rec["place"]
        p = inst.places.get(pid)
        if p is None:
            out.append(("F1", f"unknown place {pid}"))
            continue
        if p.get("kind") != "poi":
            out.append(("F1", f"non-poi {pid} scheduled as visit"))
        if pid in seen:
            out.append(("F1", f"place {pid} visited twice (days {seen[pid]} and {d})"))
        seen[pid] = d
        lmode = _resolve_mode(rec.get("mode", inst.mode_id), "mode")
        mrec = inst.modes[lmode]
        leg = inst.t_min(prev_pid, pid, prev_dep, mrec)
        _bill_leg(prev_pid, pid, lmode, mrec, inst.base_min(prev_pid, pid, mrec))
        arr = float(rec["arrive"]); st = float(rec["start"]); dep = float(rec["depart"])
        if arr < prev_dep + leg - TOL:
            out.append(("F3", f"{pid} day {d}: arrive {arr} < earliest {prev_dep + leg}"))
        if st < max(arr, A_d) - TOL:
            out.append(("F3", f"{pid} day {d}: start {st} < max(arrive, day start {A_d})"))
        wins = p.get("windows", {}).get(str(d), [])
        dur = int(p.get("duration", 0))
        if not any(e - TOL <= st and st + dur <= l + TOL for (e, l) in wins):
            out.append(("F3", f"{pid} day {d}: no window covers start {st} + dur {dur}"
                              f" (windows {wins})"))
        if abs(dep - (st + dur)) > TOL:
            out.append(("F3", f"{pid} day {d}: depart {dep} != start {st} + duration {dur}"))
        # F7 running-ledger, mandated increment order (item2-rev2 amendment B1):
        # the leg INTO this stop first, then the stop increment, with a peak
        # check after EACH increment. Signed stop increments (recovery stops)
        # lower the current ledger, never the recorded peak.
        for h in inst.members:
            fatigue[h] += mrec.fpm_of(h) * leg
            if fatigue[h] > peak[h]:
                peak[h] = fatigue[h]
            lim = inst.fatigue_limit.get(h)
            if lim is not None and fatigue[h] > float(lim) + LEDGER_TOL:
                out.append(("F7", f"member {h} day {d}: leg into {pid} raises running "
                                  f"fatigue peak to {peak[h]:.6g} > limit {lim}"))
        # F6
        cap = p.get("capacity")
        if cap is not None and inst.N > float(cap) + TOL:
            out.append(("F6", f"{pid} day {d}: capacity {cap} < party {inst.N}"))
        for h in inst.members:
            if p.get("accessible", {}).get(h, True) is False:
                out.append(("F6", f"{pid} day {d}: not accessible to {h}"))
        # money, fatigue (stop increment, second), utility
        # (venue-fee rule mirrors the evaluator bit-for-bit: per_minute bills
        # fee x q_i once per party -- the fixed service duration only, never
        # realized dwell/waiting; decision record item 6, A3/Q8(iii))
        fee = float(p.get("fee", 0.0))
        fkind = p.get("fee_kind", "per_person")
        if fkind == "per_minute":
            money += fee * int(p.get("duration", 0))
        elif fkind == "per_person":
            money += fee * inst.N
        else:  # "shared"
            money += fee
        for h in inst.members:
            fat = p.get("fatigue", 0.0)
            fatigue[h] += (fat.get(h, 0.0) if isinstance(fat, dict) else float(fat))
            if fatigue[h] > peak[h]:
                peak[h] = fatigue[h]
            lim = inst.fatigue_limit.get(h)
            if lim is not None and fatigue[h] > float(lim) + LEDGER_TOL:
                out.append(("F7", f"member {h} day {d}: stop {pid} raises running "
                                  f"fatigue peak to {peak[h]:.6g} > limit {lim}"))
            Vsum[h] += p.get("values", {}).get(h, 0.0) / inst.R[h]
        # travel/L2 charges the *traversal* time of the leg at its reported
        # departure (SPEC §5 pin): identical to elapsed on canonical schedules
        # (arrive == dep_prev + leg there), and the shared convention for
        # delayed ones (genuine waiting never enters L2).
        travel_min += leg
        # group utility of this stop
        utility += sum(inst.weights[h] * p.get("values", {}).get(h, 0.0) / inst.R[h]
                       for h in inst.members) / inst.raw_weight_sum
        prev_pid, prev_dep = pid, dep

    # F4: return to the end base inside the day horizon
    end_pid = drec["end_base"]
    if end_pid not in inst.places or inst.places[end_pid].get("kind") != "base":
        out.append(("F2", f"day {d}: end base {end_pid} is not a base"))
        end_pid = inst.start_base
    # F2-pin (night_pins): a pinned day must end at its named base
    pin = inst.night_pins.get(d)
    if pin is not None and end_pid != pin:
        out.append(("F2", f"day {d}: night pin requires {pin}, got {end_pid}"))
    rmode = _resolve_mode(drec.get("return_mode", inst.mode_id), "return_mode")
    rmrec = inst.modes[rmode]
    back = inst.t_min(prev_pid, end_pid, prev_dep, rmrec)
    _bill_leg(prev_pid, end_pid, rmode, rmrec, inst.base_min(prev_pid, end_pid, rmrec))
    travel_min += back
    for h in inst.members:
        fatigue[h] += rmrec.fpm_of(h) * back
        if fatigue[h] > peak[h]:
            peak[h] = fatigue[h]
        lim = inst.fatigue_limit.get(h)
        if lim is not None and fatigue[h] > float(lim) + LEDGER_TOL:
            out.append(("F7", f"member {h} day {d}: return leg raises running "
                              f"fatigue peak to {peak[h]:.6g} > limit {lim}"))
    if prev_dep + back > horizon + TOL:
        out.append(("F4", f"day {d}: return arrival {prev_dep + back} > horizon {horizon}"))
    # Booking fares (mirror of the evaluator's run billing, amendment A1):
    # maximal same-mode car runs within the day, billed on bucket-free base
    # minutes; the day boundary always ends a run (two bookings across a
    # midnight split, base fare charged twice -- standing per-used-day
    # convention).
    for (ra, rb) in booking_runs(leg_mode_ids, inst.car_modes):
        day_arc_cost += booking_cost(
            leg_mode_ids[ra],
            list(zip(leg_dists[ra:rb], leg_bmins[ra:rb])),
            inst.modes[leg_mode_ids[ra]])
    money += day_arc_cost + inst.lodging.get(end_pid, 0.0)
    has_value = utility > 0
    return money, travel_min, fatigue, peak, utility, has_value


def _statically_infeasible(inst) -> str | None:
    """Cheap self-verifiable infeasibility proof: some pair of mandatory places
    forms an incompatibility edge. Returns the evidence string or None."""
    mand = {pid for pid, p in inst.places.items() if bool(p.get("mandatory"))}
    edges = set()
    for pid, p in inst.places.items():
        for q in p.get("incompatible_with", []) or []:
            edges.add((min(pid, q), max(pid, q)))
    for a, b in sorted(edges):
        if a in mand and b in mand:
            return f"mandatory places {a} and {b} are incompatible"
    return None


def _pin(name, expect, meta, fallback, out):
    """Resolve a trust-boundary value: request pin wins; metadata is advisory;
    instance config is the fallback. A metadata/request mismatch is recorded
    as a TRUST violation."""
    want = expect.get(name)
    declared = meta.get(name)
    if want is not None:
        if declared is None or abs(float(declared) - float(want)) > 1e-9:
            out.append(("TRUST", f"request pin {name}={want} but output metadata "
                                 f"declares {declared}"))
        return float(want)
    if declared is not None:
        return float(declared)
    return float(fallback)


def check_output(inst: RawInstance, output: dict, expect: dict | None = None) -> dict:
    expect = expect or {}
    verdict = {"feasible": True, "violations": [], "objective": None}
    if output.get("schema") != "spip-output/1":
        verdict["feasible"] = False
        verdict["violations"].append({"plan": None, "constraint": "SCHEMA",
                                      "detail": "output is not spip-output/1"})
        return verdict
    if output.get("instance_id") != inst.id:
        verdict["violations"].append({"plan": None, "constraint": "SCHEMA",
                                      "detail": "instance_id mismatch"})
    meta = output.get("metadata", {})
    pin_violations = []
    lam_d = _pin("lambda_day", expect, meta, inst.lambda_day, pin_violations)
    lam_h = _pin("lambda_member", expect, meta, inst.lambda_member, pin_violations)
    dmin = _pin("min_diversity", expect, meta, inst.dmin, pin_violations)
    mu_mode_declared = meta.get("mu_day_mode")
    if mu_mode_declared is not None and mu_mode_declared != inst.mu_day_mode:
        pin_violations.append(("TRUST", f"output metadata declares mu_day_mode="
                                        f"{mu_mode_declared!r} but instance config is "
                                        f"{inst.mu_day_mode!r}"))
    if expect.get("complete") and meta.get("complete") is not True:
        pin_violations.append(("TRUST", "request requires complete certification but "
                                        "metadata.complete is not true"))
    for cid, detail in pin_violations:
        verdict["violations"].append({"plan": None, "constraint": cid, "detail": detail})

    plans = output.get("plans", [])
    if not plans:
        # infeasibility claims pass only when certified by (a) an
        # exact-enumeration completeness marker (a solver-provenance marker —
        # schema-checked, not re-derived: heuristics may not claim
        # infeasibility at all) or (b) a proof the checker can verify itself:
        # a mandatory place pair sharing an incompatibility edge.
        certified = (meta.get("status") == "infeasible"
                     and meta.get("complete") is True)
        if expect.get("complete") and meta.get("complete") is not True:
            certified = False
        static_ok = _statically_infeasible(inst)
        if static_ok:
            verdict["statically_proven_infeasible"] = True
            verdict["static_proof"] = static_ok
        if (certified or static_ok) and not verdict["violations"]:
            verdict["objective"] = None
            verdict["certified_infeasible"] = True
            if not static_ok:
                verdict["certified_by"] = ("solver-provenance 'complete' marker "
                                           "(document checked, computation trusted)")
            else:
                verdict["certified_by"] = "static mandatory-and-incompatibility proof"
            return verdict
        verdict["feasible"] = False
        verdict["error"] = ("infeasibility claim not certified (plans empty and "
                            "neither a true 'complete' marker with "
                            "status 'infeasible' nor a static proof applies)")
        return verdict
    # plan-count arithmetic (request trust + advisory cross-check)
    meta_k = meta.get("k")
    expect_k = expect.get("k")
    if expect_k is not None:
        if meta_k is None or int(meta_k) != int(expect_k):
            verdict["violations"].append({"plan": None, "constraint": "TRUST",
                                          "detail": f"request pin k={expect_k} but metadata k={meta_k}"})
        if len(plans) > int(expect_k):
            verdict["violations"].append({"plan": None, "constraint": "SCHEMA",
                                          "detail": f"emitted {len(plans)} plans > requested k={expect_k}"})
        elif len(plans) < int(expect_k):
            if meta.get("diversity_satisfied") is not False:
                verdict["violations"].append({
                    "plan": None, "constraint": "SCHEMA",
                    "detail": f"{len(plans)} < k={expect_k} plans emitted without a "
                              f"'diversity_satisfied: false' shortfall flag — never silently"})
    if meta.get("diversity_satisfied") is True and meta_k is not None \
            and len(plans) != int(meta_k):
        verdict["violations"].append({"plan": None, "constraint": "SCHEMA",
                                      "detail": f"diversity_satisfied=true but len(plans){len(plans)} != metadata.k {meta_k}"})

    pair_sets = []
    plan_peaks = []
    first_objective = None
    for pi, plan in enumerate(plans):
        out = []  # per-plan violations as (cid, detail)
        if plan.get("instance_id") != inst.id:
            out.append(("SCHEMA", "plan instance_id mismatch"))
        drecs = sorted(plan.get("days", []), key=lambda r: int(r["day"]))
        if [int(r["day"]) for r in drecs] != list(range(1, inst.days + 1)):
            out.append(("F1", f"days must be exactly 1..{inst.days}"))
        # F2 chaining
        if drecs:
            if drecs[0]["start_base"] != inst.start_base:
                out.append(("F2", f"day 1 must start at instance start_base {inst.start_base}"))
            for a, b in zip(drecs, drecs[1:]):
                if a["end_base"] != b["start_base"]:
                    out.append(("F2", f"day {b['day']} starts where day {a['day']} ended"))
            if inst.end_fixed is not None:
                for r in drecs:
                    if r["end_base"] != inst.end_fixed:
                        out.append(("F2", f"day {r['day']}: end base fixed to {inst.end_fixed}"))
        seen = {}
        Vsum = {h: 0.0 for h in inst.members}
        money = 0.0
        travel_total = 0
        per_day_u = []
        day_peaks = {}  # day -> {member: F7 running-peak ledger} (diagnostic)
        has_value_days = []
        for r in drecs:
            dm, tm, _fat, dpeak, u, hv = _check_day(inst, plan, r, seen, out, Vsum)
            money += dm
            travel_total += tm
            per_day_u.append(u)
            has_value_days.append(hv)
            day_peaks[int(r["day"])] = dpeak
        # F5 (ledger-class comparison: unified 1e-9 gate, amendment B3/J2-Q6)
        if money > inst.G + LEDGER_TOL:
            out.append(("F5", f"money {money:.4f} > budget {inst.G}"))
        # F8 mandatory / incompatible
        for pid, p in inst.places.items():
            if p.get("mandatory") and pid not in seen:
                out.append(("F8", f"mandatory {pid} not visited"))
        inc = set()
        for pid, p in inst.places.items():
            for q in p.get("incompatible_with", []):
                inc.add((min(pid, q), max(pid, q)))
        for (a, b) in sorted(inc):
            if a in seen and b in seen:
                out.append(("F8", f"incompatible pair {a},{b} both visited"))
        # objective recomputation under the pinned (or, absent pins, the
        # metadata/advisory) fairness weights
        V = {h: Vsum[h] for h in inst.members}
        used = [u for u, hv in zip(per_day_u, has_value_days) if hv]
        if inst.mu_day_mode == "rest_penalized":
            # parity with Evaluator._mu_days ('rest_penalized'): a visitless
            # day enters mu at 0.0 when an unvisited POI still has an open
            # window on it; genuinely exhausted days are excused.
            used = []
            for di, (u, hv) in enumerate(zip(per_day_u, has_value_days), start=1):
                if hv:
                    used.append(u)
                elif any(pid not in seen and p.get("windows", {}).get(str(di))
                         for pid, p in inst.places.items()):
                    used.append(0.0)
        mu = min(used) if used else 0.0
        nu = min(V.values()) if V else 0.0
        wnorm = {h: w / inst.raw_weight_sum for h, w in inst.weights.items()}
        L1 = (sum(wnorm[h] * V[h] for h in inst.members)
              + lam_d * mu + lam_h * nu)
        L2 = money + travel_total
        recomputed = {"L1": L1, "L2": L2, "mu": mu, "nu": nu, "V": V,
                      "money": money, "travel_minutes": travel_total,
                      "per_day_utility": per_day_u}
        rep = plan.get("objective", {})
        for keyname in ("L1", "L2", "mu", "nu", "money", "travel_minutes"):
            tol = 1e-9 * max(1.0, abs(float(recomputed[keyname])))  # relative OBJ tolerance
            if abs(float(rep.get(keyname, float("nan"))) - float(recomputed[keyname])) > tol:
                out.append(("OBJ", f"reported {keyname}={rep.get(keyname)} "
                                   f"!= recomputed {recomputed[keyname]} (tol {tol:g})"))
        for h in inst.members:
            tol = 1e-9 * max(1.0, abs(V[h]))
            if abs(float(rep.get("V", {}).get(h, float("nan"))) - V[h]) > tol:
                out.append(("OBJ", f"reported V[{h}] != recomputed (tol {tol:g})"))
        if first_objective is None:
            first_objective = recomputed
        for cid, detail in out:
            verdict["violations"].append({"plan": pi, "constraint": cid, "detail": detail})
        plan_peaks.append({str(dd): dict(day_peaks[dd]) for dd in sorted(day_peaks)})
        pair_sets.append({(pid, d) for (pid, d) in
                          [(v["place"], int(r["day"])) for r in drecs for v in r["visits"]]})

    # F9 diversity under the pinned (or advisory) floor
    if len(plans) > 1:
        for i in range(len(pair_sets)):
            for j in range(i + 1, len(pair_sets)):
                A, Bs = pair_sets[i], pair_sets[j]
                dist = 0.0 if (not A and not Bs) else 1 - len(A & Bs) / max(1, len(A | Bs))
                if dist < dmin - 1e-9:
                    verdict["violations"].append({
                        "plan": j, "constraint": "F9",
                        "detail": f"Jaccard({i},{j}) = {dist:.4f} < floor {dmin}"})
    verdict["feasible"] = not verdict["violations"]
    verdict["objective"] = first_objective
    # additive diagnostics (running-peak F7): per plan, per day, per member
    verdict["fatigue_peaks"] = plan_peaks
    return verdict


def main(argv=None) -> int:
    ap = argparse.ArgumentParser(prog="spip.check")
    ap.add_argument("instance")
    ap.add_argument("output")
    ap.add_argument("--expect-lambda-day", type=float, default=None,
                    help="request-side pin: metadata lambda_day becomes advisory")
    ap.add_argument("--expect-lambda-member", type=float, default=None,
                    help="request-side pin: metadata lambda_member becomes advisory")
    ap.add_argument("--expect-min-diversity", type=float, default=None,
                    help="request-side pin: metadata min_diversity becomes advisory")
    ap.add_argument("--expect-complete", action="store_true",
                    help="request-side pin: output must carry metadata.complete=true")
    ap.add_argument("--expect-k", type=int, default=None,
                    help="request-side pin: requested plan count K")
    args = ap.parse_args(argv)
    try:
        with open(args.instance, "r", encoding="utf-8") as fh:
            inst_raw = json.load(fh)
        with open(args.output, "r", encoding="utf-8") as fh:
            out_raw = json.load(fh)
        inst = RawInstance(inst_raw)
    except (OSError, ValueError, KeyError) as e:
        print(json.dumps({"feasible": False, "error": str(e)}))
        return 2
    expect = {"lambda_day": args.expect_lambda_day,
              "lambda_member": args.expect_lambda_member,
              "min_diversity": args.expect_min_diversity,
              "complete": args.expect_complete,
              "k": args.expect_k}
    verdict = check_output(inst, out_raw, expect=expect)
    print(json.dumps(verdict, indent=2))
    if "error" in verdict and not verdict["violations"]:
        return 2  # uncertified infeasibility claim
    return 0 if verdict["feasible"] else 1


if __name__ == "__main__":  # pragma: no cover
    raise SystemExit(main())
