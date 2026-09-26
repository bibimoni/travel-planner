# TODO — paper backlog

Candidate extensions and write-up tasks. Items here are **not** part of the
implemented core (SPEC_CORE.md stays the source of truth for what exists).

## Candidate extension: per-leg mode choice (walk / GrabCar / …)

The implemented core fixes a single `travel_mode` per instance (`m` fixed,
SPEC_CORE §2). The viz experiments (tools/viz_server.py, GrabCar HN pricing
a STALE pre-freeze approximation folded from unverified fare digits — official GrabCar 4-seat HN fares per the item-4 freeze are 25k₫ min/2 km + 8.5k₫/km + 400₫/min, grab.com/vn/car/ retrieved 2026-09-26, `data/external/grab_vn_car_fares_2026-09-26.txt`)
show mode *choice* is where the interesting decisions live:

- at shoestring budgets the solver correctly refuses Grab hops between
  adjacent Hoàn Kiếm POIs (~36k₫/leg vs 46.8k₫ spare) — walk only;
- at 2000k₫ budgets it flips to car-heavy plans (12+ stops).

A mixed model would let the solver pick walk vs Grab **per leg**: walk within
a cluster, Grab between clusters.

Hard parts, in dependency order:

1. **Fixed-charge fare structure.** F5 travel cost is currently per-km
   (`arc_cost = cost_per_km · dist · mult`). Grab's 2-km minimum/base fare is
   a fixed charge per *booking* (per contiguous run of car arcs), which breaks
   the pure per-arc accounting — day evaluation must group consecutive car
   legs into bookings.
2. **Per-arc mode assignment** in `spip/evaluate.py` (timing + cost + fatigue
   per chosen mode) with the same replay in `spip/checker.py`; F3/F5/F7
   semantics must stay bit-identical between the two.
3. **Search operators**: ALNS destroy/repair must mutate per-leg modes, not
   just POI sets; exact enumerator state (route tree) gains a mode dimension —
   re-check the F7 prefix-prune and dominance arguments under per-mode
   fatigue rates.
4. **Data**: keep walk + GrabCar HN as the two grounded modes; GrabBike as
   optional third (cheaper, 1 pax). Straight-line distance caveat stands.

Not in scope here: road-network routing, surge pricing, multi-day rentals.

## Candidate extension: multi-base trips (hotel relocation)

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

## Fee kind: per-minute / per-hour pricing

F5 fees are currently one-time only (`fee × N` per_person, `fee × 1` shared,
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
