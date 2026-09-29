# TODO — paper backlog

Candidate extensions and write-up tasks. Items here are **not** part of the
implemented core (SPEC_CORE.md stays the source of truth for what exists).

## LANDED (R3 round-4 autoresearch): per-leg mode choice (walk / GrabCar / …)

Implemented end-to-end (item 4 of the R3 defense): `spip/bookings.py` groups maximal
same-mode runs into bookings billed on bucket-free base durations (fixed-charge fare
structure, former hard part 1); per-arc mode assignment is bit-identical between
`spip/evaluate.py` and `spip/checker.py` (TestBookingRunParity battery); ALNS carries gated
mode-flip/mode-swap operators (former hard part 3); the exact lane refuses mixed instances
by explicit guard (its route tree stays mode-fixed). Evidence chain in the paper: A7
observability pre-pass (Table mode-observability), A6 w_c/w_t calibration
(q_modes_wc_sensitivity), A5 companion-gap chain (q_modes_companion_gap), full arm
(q_modes_arm). The stale viz fare fold mentioned below is superseded by the official freeze
(25k₫/2km + 8.5k₫/km + 400₫/min, grab.com/vn/car/ retrieved 2026-09-26).

Historical motivation (kept for origin trail): exploratory viz solves once showed

- at shoestring budgets the solver correctly refuses Grab hops between
  adjacent Hoàn Kiếm POIs (~36k₫/leg vs 46.8k₫ spare) — walk only;
- at 2000k₫ budgets it flips to car-heavy plans (12+ stops).

A mixed model now exists: the solver picks walk vs Grab **per leg** (walk within
a cluster, Grab between clusters), exactly as predicted here; the arm's flip report
(`q_modes_arm.tex`) reproduces the shoestring→car-heavy transition across budget
multipliers with the official fare freeze.

Hard parts (all closed, see the landed note above for pointers):

1. ~~**Fixed-charge fare structure**~~ — done via `spip/bookings.py` (maximal same-mode runs,
   billed on bucket-free base durations; evaluator/checker bit-identical).
2. ~~**Per-arc mode assignment**~~ — done in evaluate/checker with parity battery
   (F3/F5/F7 bit-identical).
3. **Search operators** — ALNS mode-flip/mode-swap done, gated; the exact enumerator
   deliberately does NOT gain a mode dimension (mode-fixed certification lane, guarded);
   the F7 prefix-prune was re-proven under per-mode rates in paper Lemma `lem:prefix`.
4. **Data**: walk + GrabCar HN are the two grounded modes; GrabBike remains an optional
   third (cheaper, 1 pax). Straight-line distance caveat stands.

Not in scope here: road-network routing, surge pricing, multi-day rentals.

## LANDED (R3 round 3 + round-4 observability): multi-base trips (hotel relocation)

The schema already allows it (`lodging_cost` per base, F2 chains days:
day d+1 starts at day d's end base), but built instances pin one hotel.
Solver state (corrected at R3 item 5, amendment A3; the previous sentence
that "the solvers hold `end_bases` fixed" was FALSE for the exact solver):
end bases: the exact solver enumerates |B|^D end-base combinations when
`end_base_fixed` is unset (`exact.py:179–184`); the heuristic stack (greedy
seed, ALNS/LS operators) held end bases fixed at the instance's
`end_base_fixed` and had no relocation operator — UNTIL the item-5 revision,
which added a gated ALNS `relocate` destroy op and a localsearch base-swap
neighborhood (multi-base unpinned instances only; gated so pinned/single-base
RNG streams are byte-identical). Lodging is charged per chosen base and the
identical replay in spip/checker.py needed no change (checker.py:273–280,
355–364 already per-chosen-base generic). Motivation pairs with per-leg mode
choice (walk in-cluster, Grab between clusters, sleep at the next cluster's
hotel). Still missing: builders emit only pinned-base instances and no
multi-base experiment family exists, so every reported number is single-base.
Interacts with viz base picker (tools/viz_server.py `base=` swaps the single
home base).

## Data plane: date-aware opening windows (solver untouched)

The core already keys windows per day (`windows.get(day, ())`; a missing day =
closed), so anchoring the trip to real dates is a **builder-only** change:
parse the raw OSM `opening_hours` strings currently kept verbatim in
`meta` (weekday rules incl. "museums closed Monday"), resolve them against
the trip's start date + holiday calendar, and emit absolute-minute windows
`{"1": …, "2": …}` per trip day. Days are otherwise anonymous
(`day k = 480 + 1440·(k−1)`), so evaluator/checker/solvers need zero changes.

Steps: day-1 anchoring option in `tools/build_instances.py`, an
`opening_hours` parser (weekday/day-range subset + documented fallbacks for
unparseable tags), weekday factors into the rush-hour buckets, provenance
note marking windows as real instead of synthetic archetypes.

Non-goals: solver-side recurrence expansion, realtime holiday APIs.

## LANDED (R3 item 6): Fee kind per-minute / per-hour pricing

Done: `fee_kind: "per_minute"` bills `fee × duration` per party (waiting/dwell never billed),
othogonal to the per_person/shared multiplier; implemented in `spip/schema.py`,
`spip/evaluate.py`, `spip/checker.py`, `spip/exact.py` (`_fee_of`); TNGo freeze in
`data/external/`; paper Section F5 + remark rem:perminute. Remaining product note below kept
as context:

F5 fees also include one-time variants (`fee × N` per_person, `fee × 1` shared,
`fee = 0` free). Real venues include time-priced offers (bike/boat rental,
karaoke, co-working): add `fee_kind: "per_minute"` with
`fee_eff = fee × duration_minutes (× N if per_person)`, preserving the
shared/per_person multiplier orthogonality.

Blast radius is deliberately small but must be exact: the fee line in
`spip/evaluate.py`, the identical replay in `spip/checker.py`, the allowed
`fee_kind` list in `spip/schema.py`, one instance builder example, and tests
for both evaluator and checker on a per-minute venue.

## Future arm: harsher-bucket sensitivity (envelope up to 1.5)

The R3 defense (J2-Q9) scoped the factor≡1 sensitivity arm to robustness
**toward flatter profiles only**. The TDVRP benchmark's rush-hour speed
divisors (Ichoua et al. 2003, α = 1.5–4) are vehicular and do **not** transfer
to a 4.5 km/h pedestrian profile over a ~1 km district — car congestion scales
motorized free-flow speed; walking speed is crowding-limited; no measured
pedestrian time-of-day instrument exists for Hanoi. Hence our 1.0–1.25
envelope stays labeled synthetic.

A harsher arm would be a one-flag extension of the flat-arm harness
(`BUCKETS_HARSH` alongside `BUCKETS_FLAT` in `experiments/gen_small.py`, same
`run_all.py` phase pattern), printing results exactly as emitted. Gate: it is
only worth running if a pedestrian-scale justification for a ≥1.5 walking
envelope is found — which does not exist at this round (the record is explicit
that even the mild envelope is ungrounded in magnitude).


## Car-mode divergence: solver embedded evaluator vs independent checker (KNOWN BUG, needs its own investigation cycle)

Observed 2026-09-29 during viz perf work on `pilot_vietnam_n502_d10_p4.json`
(`/tmp/vn_car.json` = HEAD bytes + `config.travel_mode = "car"`): the solvers
(greedy AND alns, python) exit `[ok]` with plans their own embedded evaluator
accepts, but the independent checker rejects the FIRST leg of day 1 with
`arrive 480.125 < earliest 480.49477812725326` — a ~0.37-minute drift at
exactly the 08:00 leg. Present at HEAD before the multibase migration; bug
scope is the car (non-default mode) matrix branch of `base_time_min_m` (per-leg
mode speed scaling). No test pins a car-mode solve against the independent
checker; `tests.test_smoke_lead` only covers walk/cart paths on small fixtures.
