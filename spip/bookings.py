"""Booking-run grouping and fares for per-leg multi-modal billing
(decision_r3_item4_per-leg-modes.md, R3 defense amendments A1/A2).

Trust-boundary contract (amendment A3, J1-Q7 Artifact 3): this module is
PURE STDLIB and imports nothing from `spip`. The search-time evaluator
(`spip/evaluate.py`) imports it; the independent checker (`spip/checker.py`,
stdlib-only and spip-import-free) re-declares the same two functions
TEXTUALLY, and a suite regression battery asserts the two declarations
agree bit-for-bit. Any change here changes the auditor's contract.

Definitions (verbatim semantics from the record):
- A *booking* = a maximal run of consecutive legs within ONE day that share
  the same mode id AND that mode is a car mode (§1c + A2 "maximal same-mode
  runs within a day"). A walk leg between two car legs splits them into two
  bookings (re-hail); the day boundary also ends a booking.
- Fare (A1 pinned formula): "bill base_fare once per booking (the first
  base_km km of the booking's summed distance included) + cost_per_km on the
  excess km + cost_per_min x the summed BUCKET-FREE base duration of the
  run's legs". Realized (bucket-scaled) traversal sets timing only and never
  enters any money quantity -- this is what keeps money a function of
  (sequences, modes, bases) and Prop. 1's money clause true (A2 re-proof).
"""

from __future__ import annotations


def booking_runs(day_leg_modes: list, car_modes: frozenset) -> list:
    """Group one day's leg-mode sequence into booking runs.

    day_leg_modes: mode id per leg, legs in traversal order including the
        closing return-to-base leg (len == len(visits) + 1).
    car_modes: ids of modes billed per booking (base_fare > 0 or
        cost_per_min > 0 per the shipped convention).

    Returns list of (start, end) index pairs, end EXCLUSIVE, each maximal
    same-mode with the mode in car_modes. Non-runs (walk stretches) are
    simply absent from the output. Empty for car-free days.
    """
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
    """Money cost of one booking run.

    run_mode: the run's mode id (audited parity label; the numbers all come
        from mode_obj so the checker's own re-declared mode record works).
    legs: [(dist_km, base_time_min), ...] plain floats per traversed leg --
        bucket-free base minutes (schema.base_time_min_m), NEVER realized
        traversal minutes (A1 schedule-independence pin).
    mode_obj: duck-typed, needs base_fare, base_km, cost_per_km,
        cost_per_min attributes.

    A1 fare text applied: `base_fare` once per booking when the run moved
    (summed distance > 0; the first `base_km` km are included in the base
    fare) + `cost_per_km * max(0, summed_km - base_km)` excess +
    `cost_per_min * summed base minutes`. With the record's default fields
    all 0.0 this reduces to the old per-leg `cost_per_km * km` billing.
    """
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
