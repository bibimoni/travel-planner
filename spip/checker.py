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
        self.mode_id = c["travel_mode"]
        m = raw["travel"]["modes"][self.mode_id]
        self.speed = float(m["speed_kmh"])
        self.cost_km = float(m.get("cost_per_km", 0.0))
        self.cost_kind = m.get("cost_kind", "flat")
        self.fpm = float(m.get("fatigue_per_min", 0.0))
        self.buckets = [(int(a), int(b), float(f)) for a, b, f in raw["travel"]["buckets"]]
        self.matrix = raw["travel"].get("matrix") or {}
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

    def factor(self, tau):
        tod = tau % MINDAY
        for a, b, f in self.buckets:
            if a <= tod < b:
                return f
        raise ValueError(f"bucket gap at tod={tod}")

    def t_min(self, i_pid, j_pid, tau):
        """Independent re-implementation of SPEC_CORE §2 (rev. 2): integrate the
        time-of-day speed profile until dist(i,j) is covered. Real-valued minutes."""
        key = f"{i_pid}|{j_pid}"
        if key in self.matrix:
            base = float(self.matrix[key])
        else:
            a, b = self.places[i_pid], self.places[j_pid]
            base = 60.0 * _hav(a["lat"], a["lon"], b["lat"], b["lon"]) / self.speed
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
    utility = 0.0

    prev_pid = drec["start_base"]
    prev_dep = A_d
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
        leg = inst.t_min(prev_pid, pid, prev_dep)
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
        # F6
        cap = p.get("capacity")
        if cap is not None and inst.N > float(cap) + TOL:
            out.append(("F6", f"{pid} day {d}: capacity {cap} < party {inst.N}"))
        for h in inst.members:
            if p.get("accessible", {}).get(h, True) is False:
                out.append(("F6", f"{pid} day {d}: not accessible to {h}"))
        # money, fatigue, utility
        fee = float(p.get("fee", 0.0))
        money += fee * (inst.N if p.get("fee_kind", "per_person") == "per_person" else 1.0)
        for h in inst.members:
            fat = p.get("fatigue", 0.0)
            fatigue[h] += (fat.get(h, 0.0) if isinstance(fat, dict) else float(fat))
            Vsum[h] += p.get("values", {}).get(h, 0.0) / inst.R[h]
        # travel/L2 and F7-travel charge the *traversal* time of the leg at its
        # reported departure (SPEC §5 pin): identical to elapsed on canonical
        # schedules (arrive == dep_prev + leg there), and the shared convention
        # for delayed ones (genuine waiting never enters either).
        travel_min += leg
        for h in inst.members:
            fatigue[h] += inst.fpm * leg
        # group utility of this stop
        utility += sum(inst.weights[h] * p.get("values", {}).get(h, 0.0) / inst.R[h]
                       for h in inst.members) / inst.raw_weight_sum
        prev_pid, prev_dep = pid, dep

    # F4: return to the end base inside the day horizon
    end_pid = drec["end_base"]
    if end_pid not in inst.places or inst.places[end_pid].get("kind") != "base":
        out.append(("F2", f"day {d}: end base {end_pid} is not a base"))
        end_pid = inst.start_base
    back = inst.t_min(prev_pid, end_pid, prev_dep)
    travel_min += back
    for h in inst.members:
        fatigue[h] += inst.fpm * back
    if prev_dep + back > horizon + TOL:
        out.append(("F4", f"day {d}: return arrival {prev_dep + back} > horizon {horizon}"))
    # F7
    for h in inst.members:
        lim = inst.fatigue_limit.get(h)
        if lim is not None and fatigue[h] > float(lim) + TOL:
            out.append(("F7", f"member {h} day {d}: fatigue {fatigue[h]:.4f} > {lim}"))
    # arc cost + lodging
    cur = drec["start_base"]
    day_arc_cost = 0.0
    for rec in visits:
        day_arc_cost += inst.arc_cost(cur, rec["place"])
        cur = rec["place"]
    day_arc_cost += inst.arc_cost(cur, end_pid)
    money += day_arc_cost + inst.lodging.get(end_pid, 0.0)
    has_value = utility > 0
    return money, travel_min, fatigue, utility, has_value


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
        has_value_days = []
        for r in drecs:
            dm, tm, _fat, u, hv = _check_day(inst, plan, r, seen, out, Vsum)
            money += dm
            travel_total += tm
            per_day_u.append(u)
            has_value_days.append(hv)
        # F5
        if money > inst.G + TOL:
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
