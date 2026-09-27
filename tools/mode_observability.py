"""A7/J2-Q14 observability pre-pass for the mixed-mode arm (pre-registered,
reviews/PREREGISTRATION_r3_mixed-mode.md + decision_r3_item4_per-leg-modes.md).

For every pilot family x budget-grid cell in the frozen Q12 sweep {0.5,1.0,1.5,2.0,3.0}x,
and for each of the three frozen calibration families, computes:

  min_car_leg_cost(cell) = 25.0  [GrabCar HN base, covers first 2 km]
                         + 0                      if min-arc <= 2 km
                           8.5 * (d_min - 2)      if min-arc >  2 km
                         + 0.4 * t_min
  d_min = minimum haversine base-km arc over all place pairs of the instance
  t_min = d_min / (20/60)  (car city speed preset, 20 km/h, in minutes)
  min_mandatory_other_spend = sum of min fees over the mandatory set + per-night lodging
                              (both are lower bounds for any feasible plan's spend)
  car_leg_budget_feasible   := min_car_leg_cost + min_mandatory_other_spend <= G_cell

Output: experiments/out/mode_observability.json (committed pre-registration artifact).
Pure arithmetic; deterministic; no solving happens here (runs BEFORE the arm).
"""
import json, math, glob
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
FAMILIES = ["pilot_hoankiem_n20_d1_p2", "pilot_hoankiem_n20_d1_p4", "pilot_hoankiem_n40_d1_p2"]
MULTIPLIERS = (0.5, 1.0, 1.5, 2.0, 3.0)
# Amendment-1 arm scope (pre-pass extended BEFORE the arm runs; do not reorder):
ARM_FAMILIES = ("pilot_hoankiem_n20_d1_p2", "pilot_hoankiem_n20_d1_p4",
                "pilot_hoankiem_n20_d2_p2", "pilot_hoankiem_n20_d2_p4",
                "pilot_hoankiem_n40_d1_p2", "pilot_hoankiem_n40_d1_p4",
                "pilot_hoankiem_n40_d2_p2", "pilot_hoankiem_n40_d2_p4",
                "pilot_hoankiem_n60_d1_p2", "pilot_hoankiem_n60_d1_p4")
ARM_MULTIPLIERS = (0.5, 1.0, 1.5, 2.0)
CAR_SPEED_KMH = 20.0  # GrabCar HN city preset (viz note; also the frozen fare source speed class)


def hav_km(a, b):
    R = 6371.0088
    p1, p2 = math.radians(a["lat"]), math.radians(b["lat"])
    dp = p2 - p1
    dl = math.radians(b["lon"] - a["lon"])
    h = math.sin(dp / 2) ** 2 + math.cos(p1) * math.cos(p2) * math.sin(dl / 2) ** 2
    return 2 * R * math.asin(math.sqrt(h))


def run():
    out = {"spec": "R3 item-4 A7 observability pre-pass", "prereg": "reviews/PREREGISTRATION_r3_mixed-mode.md",
           "fares_kVND": {"base_25k_2km": 25.0, "per_km_after_2km": 8.5, "per_min": 0.4},
           "multiplier_grid": list(MULTIPLIERS), "cells": []}
    for fam in FAMILIES:
        f = ROOT / "data" / "instances" / f"{fam}.json"
        inst = json.loads(f.read_text())
        places = inst["places"]
        d_min = min(hav_km(a, b) for i, a in enumerate(places) for b in places[i + 1:])
        t_min = d_min / (CAR_SPEED_KMH / 60.0)
        car_cost = 25.0 + (8.5 * (d_min - 2.0) if d_min > 2.0 else 0.0) + 0.4 * t_min
        mandatory_min_fee = sum(p.get("fee", 0.0) for p in places if p.get("mandatory"))
        lodging = inst["config"].get("lodging_cost") or []
        lodging_spend = sum(lodging)
        spend_floor = mandatory_min_fee + lodging_spend
        g = inst["config"]["money_budget"]
        for m in MULTIPLIERS:
            cell_budget = round(g * m, 3)
            feasible = (car_cost + spend_floor) <= cell_budget
            out["cells"].append({"instance": fam, "multiplier": m, "G_cell_kVND": cell_budget,
                                 "min_arc_km": round(d_min, 4), "min_car_leg_cost_kVND": round(car_cost, 3),
                                 "min_other_spend_kVND": round(spend_floor, 3),
                                 "car_leg_budget_feasible": feasible})
    feasible = [c for c in out["cells"] if c["car_leg_budget_feasible"]]
    out["summary"] = {"cells": len(out["cells"]), "car_feasible": len(feasible),
                      "car_infeasible": len(out["cells"]) - len(feasible)}
    # amendment-1 arm pre-pass block (same arithmetic, arm's pinned cell set)
    arm_cells = []
    for fam in ARM_FAMILIES:
        f = ROOT / "data" / "instances" / f"{fam}.json"
        if not f.is_file():
            continue
        inst = json.loads(f.read_text())
        places = inst["places"]
        d_min = min(hav_km(a, b) for i, a in enumerate(places) for b in places[i + 1:])
        t_min = d_min / (CAR_SPEED_KMH / 60.0)
        car_cost = 25.0 + (8.5 * (d_min - 2.0) if d_min > 2.0 else 0.0) + 0.4 * t_min
        spend_floor = sum(p.get("fee", 0.0) for p in places if p.get("mandatory")) \
            + sum(inst["config"].get("lodging_cost") or [])
        g = inst["config"]["money_budget"]
        for m in ARM_MULTIPLIERS:
            cell_budget = round(g * m, 3)
            arm_cells.append({"instance": fam, "multiplier": m, "G_cell_kVND": cell_budget,
                              "min_arc_km": round(d_min, 4),
                              "min_car_leg_cost_kVND": round(car_cost, 3),
                              "min_other_spend_kVND": round(spend_floor, 3),
                              "car_leg_budget_feasible":
                                  (car_cost + spend_floor) <= cell_budget})
    af = [c for c in arm_cells if c["car_leg_budget_feasible"]]
    out["arm_cells"] = arm_cells
    out["arm_summary"] = {"cells": len(arm_cells), "car_feasible": len(af),
                          "car_infeasible": len(arm_cells) - len(af)}
    return out


if __name__ == "__main__":
    res = run()
    path = ROOT / "experiments" / "out" / "mode_observability.json"
    path.write_text(json.dumps(res, indent=2, sort_keys=True))
    s = res["summary"]
    print(f"mode_observability: {s['car_feasible']}/{s['cells']} cells car-budget-feasible "
          f"({s['car_infeasible']} car-infeasible) -> {path}")
