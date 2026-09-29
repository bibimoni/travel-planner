# SPEC_CORE — Implemented-core semantics of the shared-party itinerary planner (SPIP)

This file is the **single source of truth** for the implemented experimental core of the methods
paper. It pins down the semantics that `src/spip/`, the independent checker, the test oracle, the
data builders, and the experiments all code against directly. The full model of the thesis
proposal (THESIS_PROPOSAL.md) is a strict superset; anything not listed here (visa chains C10/C11,
robust deadline chains C14, split/rejoin, multi-modal routing, overnight legs) is **not**
implemented and is discussed in the paper as a formal extension or future work only.

All times are **integer absolute minutes** from a trip epoch (day 1 start = 0). Money is a real
number in one abstract currency unit. Distances are kilometers (haversine on WGS84
latitude/longitude).

## 1. Instance schema (`spip-instance/1`, JSON)

```jsonc
{
  "schema": "spip-instance/1",
  "id": "string",
  "provenance": { "..." : "free-form provenance block (source, license, retrieved_at, synthetic flags)" },
  "config": {
    "days": 2,                    // D >= 1
    "day_start_abs": [0, 1440],   // A_d, absolute minutes, length D
    "day_budget": [720, 720],     // B_d minutes, length D; day d horizon = [A_d, A_d + B_d]
    "money_budget": 400.0,        // G >= 0
    "k_alternatives": 1,          // K >= 1
    "min_diversity": 0.0,         // D_min in [0,1], Jaccard distance floor
    "lambda_day": 0.5,            // λ_D >= 0, weight of worst-day utility μ
    "lambda_member": 1.0,         // λ_H >= 0, weight of worst-member utility ν
    "cost_weight_money": 0.002,   // w_c in scalarized score
    "cost_weight_time": 0.001,    // w_t in scalarized score
    "travel_mode": "walk"         // default mode; see leg_modes below for per-leg choice
    // "mu_day_mode": "used_only" (default, R1 semantics) | "rest_penalized" (opt-in;
    //   an empty day still enters mu = 0 when an unvisited POI has an open window on it;
    //   exhausted days are excused). Solver, exact, and checker replay the declared mode;
    //   output metadata pins it (TRUST on mismatch).
    // "night_pins": { "1": "base_b", ... }  // optional per-day night pin map:
    //   1-based day -> base id. Day d 's chain MUST end at that base. The exact solver
    //   filters its |B|^D combo enumeration by it, heuristics' empty plan starts pinned,
    //   heuristics' day-shift operators never touch pinned days; evaluator and
    //   independent checker reject violating plans (F2-pin). end_base_fixed + a day-D
    //   pin to a different base is a loader error.
  },
  "party": {
    "members": [ { "id": "h1", "weight": 0.5 }, { "id": "h2", "weight": 0.5 } ],
    "normalizers": { "h1": 250.0, "h2": 200.0 },   // R_h > 0
    "fatigue_limit": { "h1": 750.0, "h2": 710.4 }  // W_h energy budget, kcal/day (energy recast);
                                   // same every day; null/absent = no limit
  },
  "travel": {
    "modes": {
      "walk": { "speed_kmh": 4.5, "cost_per_km": 0.0,  "cost_kind": "flat",
                "fatigue_per_min": 2.8 },   // psi^m in kcal/min (walk amble 3.8 MET @60kg)
      "taxi": { "speed_kmh": 22.0, "cost_per_km": 1.1, "cost_kind": "flat",
                "fatigue_per_min": 1.0,     // riding rate (2.0 MET @60kg)
                "base_fare": 25.0, "base_km": 2.0, "cost_per_min": 0.4 }
                // booking fields (optional): fares billed per maximal same-mode run
                // (see bookings note below), metered on bucket-free base durations
    },
    "leg_modes": ["walk", "taxi"],  // optional; absent/absent-or-singleton = fixed travel_mode
    "buckets": [ [0, 510, 1.25], [510, 600, 1.0], [600, 960, 1.15], [960, 1440, 1.0] ],
    // buckets: [from_abs MOD 1440, to_abs MOD 1440, factor]; must cover [0,1440) without overlap;
    // factor multiplies base travel time when departure falls inside the bucket (per-day, repeated).
    "matrix": null  // optional "{i}|{j}": minutes override (base time, before bucket factor); symmetric or both directions given
  },
  "places": [
    {
      "id": "poi_0001", "name": "...", "kind": "poi",      // kind ∈ {"poi", "base"}
      "lat": 21.0285, "lon": 105.8542,
      "duration": 60,                  // q_i minutes, integer > 0 for poi; ignored for base
      "fee": 2.0,                      // money, >= 0
      "fee_kind": "per_person",        // "per_person" (x N), "shared" (x 1), or
                                        // "per_minute" (fee x q_i, ONCE PER PARTY; the
                                        // fixed service duration q_i is billed, realized
                                        // dwell / waiting never is)
      "windows": { "1": [[540, 1020]], "2": [[480, 720], [780, 1080]] },
      // windows: day-number (1-based) → list of [open, close] absolute minutes within that day.
      // Missing day ⇒ closed that day. A place with no usable window on any day is unpreferred.
      // Bases ignore windows (always "open" as day endpoints).
      "capacity": 8,                   // max party size; absent/null = unbounded
      "accessible": { "h2": false },   // per-member accessibility; absent member ⇒ true
      "mandatory": false,
      "fatigue": 2.0,                  // phi_i in kcal (same all members) or {"h1": 2.0, ...};
                                        // >= 0 per member UNLESS the stop is flagged (next fields)
      "recovers": false,               // true = recovery stop: phi may be NEGATIVE (e.g. meal)
      "recovery_cap": 550.0,           // required when recovers=true: bounds the signed credit
      "values": { "h1": 8.0, "h2": 3.0 },   // v_hi >= 0; bases must be all-zero
      "category": "museum",
      "meta": {}                       // source ids etc.
    }
  ],
  "start_base": "base_hotel",          // the base where the trip starts (night 0 lodging)
  "lodging_cost": { "base_hotel": 40.0 },   // h_b per night (party-effective); every base needs one; h_b >= 0 (zero explicitly allowed)
  "end_base_fixed": null               // null = optimizer picks end bases; or a base id forcing every day's end
}
```

*Party size* `N = |members|`; weights `ω_h` are nonnegative and sum to 1.

**Sign/domain pins (the exact enumerator's pruning soundness hypotheses — rev-4, energy recast):**
`fee >= 0`, `h_b >= 0`, `cost_per_km >= 0`, `fatigue_per_min >= 0`, `speed_kmh > 0`,
`money_budget >= 0`, and `fatigue(phi) >= 0` at every stop NOT flagged `recovers`; integer
`recovery_cap > 0` required when `recovers` is true (the signed credit is bounded and the
running-peak ledger's prefix causality preserves prune soundness — paper Lemma `lem:prefix`).
The loader (`spip/schema.py`) *enforces* all of them (`InstanceError` on violation).
All 269 executed instance files satisfy them (guard: `TestNonnegativeInputs`).

## 2. Travel-time function `t_ij^m(τ)`  (REVISION 2 — speed-integration model)

For the implemented core `m` is fixed (`config.travel_mode`). Distance:

    dist(i,j) = matrix["i|j"] · speed_kmh(m) / 60   if a matrix override exists (matrix stores minutes),
              = haversine_km(i,j)                    otherwise (WGS84, R = 6371.0088 km)

**Revision 2 (supersedes the earlier ceil(base×factor) model, which is not FIFO for long
arcs).** Time-of-day-dependent speed: at absolute time `t`, the effective speed is

    v(t) = speed_kmh(m) / factor(t mod 1440)

with `factor` from the bucket table. Travel time when departing `i` at absolute minute `τ` is the
exact traversal time under this time-dependent speed (piecewise integration across bucket
boundaries, crossing midnight as needed):

    t[i,j,m](τ) = min { s ≥ 0 : ∫_τ^{τ+s} v(u) du = dist(i,j) }

computed exactly by walking bucket boundaries. Times are **real-valued minutes** (no rounding);
integer minutes appear only in instance data (windows, durations, day starts). Because speed is
positive and time-independent inside each bucket, arrival time `τ + t(τ)` is continuous and
strictly increasing in `τ` — **FIFO holds by construction** (the loader still runs a sampled
sanity scan and rejects degenerate factors ≤ 0). Diagonal `t[i,i] = 0` is never used (no self
arcs).

## 3. Solution / plan format (`spip-plan/1`, JSON)

```jsonc
{
  "schema": "spip-plan/1",
  "instance_id": "poi_...",
  "solver": "greedy|local|alns|exact|...",
  "seed": 42,
  "days": [
    { "day": 1, "start_base": "base_hotel", "end_base": "base_hotel",
      "visits": [ { "place": "poi_a", "arrive": 505, "start": 540, "depart": 600 },
                  { "place": "poi_b", "arrive": 612, "start": 612, "depart": 672 } ] }
  ]
}
```

A K-plan output is `{ "schema": "spip-output/1", "plans": [ <plan>, ... ] }`.

**Canonical schedule.** Solvers emit the canonical earliest schedule: day `d` departs the start
base at exactly `A_d`; each visit has `arrive = dep_prev + t[prev,i](dep_prev)`,
`start = max(arrive, open(w))` for a chosen window `w` (earliest window that fits),
`depart = start + q_i`. Times in emitted JSON are real-valued (full float precision; comparisons carry tolerance 1e-6). The checker additionally accepts *delayed*
schedules (see §5); the canonical one is always feasible iff any schedule for the same
sequence+bases is feasible, by FIFO.

## 4. Hard constraints of the implemented core (L0)

Given plan π with per-day sequences `S_d = (i_1,…,i_{k_d})`, start base `b_{d-1}`, end base `b_d`:

- **F1 visit-once / well-formed**: every `poi` appears in at most one visit of one day; bases never
  appear as visits; every visit place exists in the instance; days are exactly `1..D` (empty days
  allowed: `k_d = 0` — the day is a single leg `b_{d-1} → b_d` with zero visits. A stay-put day
  (`b_{d-1} == b_d`, zero travel) and a **direct base-to-base relocation on an otherwise empty
  day** (`b_{d-1} != b_d`, one travel leg, charged to the day's horizon) are both legal; this is
  how inter-region moves on rest days are expressed in the core. Empty days still charge the
  night's lodging at `b_d`.
- **F2 end bases**: `start_base` of day 1 is the instance `start_base`; `start_base` of day `d+1`
  is `end_base` of day `d`; if `end_base_fixed` is set, every `end_base` equals it.
- **F3 timing & windows**: with `dep_0 = A_d` at the start base: for each visit
  `arrive_j ≥ dep_{j-1} + t[prev, i_j](dep_{j-1})`; `start_j ≥ max(arrive_j, A_d)`; there exists a
  window `[e,l] ∈ W_{i_j}^d` with `e ≤ start_j` and `start_j + q_{i_j} ≤ l`; `depart_j = start_j + q_{i_j}`.
- **F4 day horizon**: after the last visit (or directly from the start base when empty), arrival at
  the end base `a_end = dep_last + t[last, b_d](dep_last) ≤ A_d + B_d`. (Thus elapsed time —
  travel + visits + waiting — charges the day budget.)
- **F5 money budget**: `Σ_i fee_eff(i)·y_i + Σ_{arcs} cost_m(dist) + Σ_{d=1..D} lodging[b_d] ≤ G`
  with `fee_eff = fee × N` (`per_person`), `fee × q_i` once per party (`per_minute` — the
  fixed service duration `q_i` is billed; realized dwell, waiting included, is never billed),
  or `fee` (`shared`); travel `cost_m = cost_per_km(m) × dist`
  (× 1 because `cost_kind=flat` for the party; a `per_seat` mode would multiply by N — currently
  no such mode is used); lodging for every day `1..D` (night after day `d`) at `b_d`.
- **F6 capacity / accessibility**: for every visit `i` on day `d` and member `h`:
  `N ≤ capacity_i` (if set) and `accessible_i[h] = true`.
- **F7 per-day energy budget (running-peak ledger)**: for every member `h` and day `d`,
  increments are accumulated in canonical order --- travel-leg increment $\psi^m_h \cdot t$, then
  the stop increment $\phi_{hi}$ (signed at `recovers` stops), and the closing leg last --- and
  the ledger's **running peak** must satisfy `peak <= W_h` (if `W_h` set). When every increment
  is nonnegative this equals the former day-total form; signed meal credits are what make the
  running-peak formulation matter (a meal before a long walk helps; after, it doesn't).
- **F8 mandatory / incompatible**: every `mandatory` place is visited; no incompatible pair
  (`Exc`, listed per-place as `"incompatible_with": ["id",...]`) is jointly visited.
- **F9 K-diversity** (across the plans of one output): for every pair of plans `a,b`,
  `JaccardDist( {(i,d) : i visited on day d in a}, {(i,d) : ... b} ) ≥ D_min`, with
  `JaccardDist(X,Y) = 1 − |X∩Y| / |X∪|` and `Δ(∅,∅) := 0`.

Hard constraints are **lexicographically prior** to any utility: an infeasible plan is rejected,
never penalized into feasibility.

## 5. Objective (lexicographic)

Utility definitions given visit set `z`:

- `v_i^G = Σ_h ω_h · v_hi / R_h` (place's group value); day utility `U_d = Σ_{i on day d} v_i^G`.
- `V_h = Σ_{i,d} v_hi / R_h` (normalized member satisfaction, ∈ [0,1] for sane `R_h`).
- `μ = min { U_d : day d has ≥ 1 visit i with v_i^G > 0 }`, and `μ = 0` if no such day exists.
- `ν = min_h V_h`.

Compare plans by **L1 first, then L2** (tolerance 1e-9):

    L1(π) = Σ_h ω_h V_h + λ_D · μ + λ_H · ν      (maximize)
    L2(π) = money_total + travel_minutes_total    (minimize)   // reported; scalar score below

Search algorithms use the scalarization `score(π) = L1(π) − w_c·money_total − w_t·travel_minutes_total`
with `w_c, w_t` from config. Final rankings (and the exact method's tie-break) use the
lexicographic pair `(L1, −L2)`.

**Travel-minutes convention (pinned, rev-3 / defense J1-Q4):** `travel_minutes` counts
**traversal** minutes — the sum over arcs of `t_ij^m(dep_prev)` at the arc's reported departure
time. On canonical schedules this equals the checker's elapsed replay (`arrive − dep_prev` per
leg) identically, since canonical emission sets `arrive = dep_prev + t(dep_prev)` per leg; the
checker accumulates the same `leg` it computes for F3, so the two implementations agree on
*any* schedule (canonical or delayed). Genuine waiting (early arrival at a window, or a
later-than-earliest departure) never enters `L2`'s travel term under this convention; the §4.4/§6
canonical-gap caveat refers to traversal minutes under bucket-skipping. Every §7 artifact is
canonical-only, so the distinction is unreachable in all reported experiments (all four
constructors emit via the canonical replay).

## 6. Algorithms (contract)

- **`greedy`**: regret-2 insertion construction from empty days; feasible insertions only.
- **`local`**: hill-climbing over relocate-within-day, relocate-across-days, swap-across-days,
  remove, insert, and — on multi-base unpinned instances only — end-base relocation at a day
  boundary; best-improvement until local optimum; feasibility checked for every candidate.
  Acceptance is **lexicographic** (`Eval.better_than`: L1 first, then -L2): the local baseline
  never trades L1 away for cost savings (a scalar-score acceptance would, silently).
- **`alns`**: destroy {random, worst, related(Shaw), day} + repair {greedy, regret-2, regret-3};
  on multi-base unpinned instances the default destroy inventory additionally gains `relocate`
  (resite one day boundary's `end_bases[d]`; gated so single-base/pinned runs keep identical
  RNG streams and bytes, decision record r3 item 5);
  adaptive operator weights (segment update, reaction factor), SA acceptance on scalar score,
  restarts optional; deterministic under a single integer seed.
- **`exact`**: complete enumeration with live pruning (per-day route trees, budget/horizon cuts);
  exact optimum of the lexicographic objective over F1–F8 for small instances (|POI| ≤ 10,
  D ≤ 2 recommended). Reports node counts and gap = 0 when it completes. **Prune soundness
  hypotheses (rev-3):** every early-exit is infeasibility-only, and the ones that require sign
  hypotheses are: per-day money prune (`fees + travel + lodging > G` before the node increment;
  future arcs add ≥ 0), assignment-layer partial-fee + full-lodging prunes (future fees ≥ 0), and
  the F7 prefix prune inside the per-day route tree (rev-4: increments may be signed only at
  `recovers` stops bounded by `recovery_cap`; soundness hypotheses = paper Lemma `lem:prefix`,
  including the $\psi_h^m \ge 0$ pin). All are pinned in §1 and enforced by the
  loader; window/horizon/mandatory/static-eligibility prunes need no sign hypothesis (monotone
  arrival; static membership), and the diversity floor prunes nothing internally. The
  pruning-tense cross-check family (`tests/fixtures/tense_*.json`, money prunes demonstrably
  firing: 243⁄729 and 313⁄729 assignments evaluated) is asserted equal to a prune-free oracle
  (`TestTensePruneOracle`). **Scope:** exactness
  holds over the space of *canonical earliest-departure schedules* (§3) — by Proposition:
  canonical dominance covers F1–F6/F8; with nonzero travel fatigue (ψ > 0) and
  departure-dependent travel durations, a non-canonical (delayed) schedule can in principle carry
  less travel fatigue or fewer travel minutes, so the enumerator can marginally over-restrict F7
  and mis-rank L2 ties. All heuristics also emit canonical schedules, so comparisons remain
  apples-to-apples; no tolerance bound beyond canonical-schedule equality is asserted.
  Additionally, leaf recombination (per-day cost minima combined across days) assumes money is
  route-independent — satisfied on every executed instance (`cost_per_km = 0`); the general
  corner (minutes-for-money rerouting when `cost_per_km > 0`) is out of scope (paper §4.4).
- **Matrix override consistency:** when `travel.matrix["i|j"]` is present it stores base travel
  **minutes**; the implied distance used by money cost (F5) and travel minutes is
  `minutes × speed_kmh / 60` — evaluator and checker both derive cost from the override, never
  from haversine, on overridden arcs.
- **`diverse` (K)**: sequential — compute plan 1; plan k optimizes under the additional ban of
  plans violating F9 vs plans 1..k−1; the search rejects violating final candidates and retries
  with fresh derive-seeds; if it cannot satisfy the floor within the restart budget it returns the
  plans found so far and marks `"diversity_satisfied": false` (never silently).

Every algorithm must (a) only emit plans passing the embedded evaluator — search-time
intermediate states may tolerate *pending* mandatory places (F8's mandatory-not-visited half is
relaxed while construction/repair is still inserting; the incompatible-pair half is never
relaxed), but final plans are evaluated strictly, and a heuristic that cannot reach strict
feasibility emits **no plan**: the output then carries `"plans": []` with
`status: "no_feasible_plan_found"` (never a silent or mislabeled infeasible plan; only the
exact solver's completeness marker grounds a certified `"status": "infeasible"`), (b) be fully
determined by `(instance, seed, parameters)`, (c) record wall-time and its parameters.

## 7. Independent checker

`python3 -m spip.check INSTANCE.json OUTPUT.json` re-derives everything from the two JSON files,
shares **no code path** with the search-time feasibility fast path, and must be run on every
emitted output in every experiment.

**Certification semantics (revision 2).** A passing verdict (exit 0) certifies: (i) feasibility
of every emitted plan under F1–F9, and (ii) self-consistency of the reported objective blocks —
both **under the *requested* parameters**, not merely the output's self-declared ones. The
request side is carried by the optional pins `--expect-lambda-day`, `--expect-lambda-member`,
`--expect-min-diversity`, `--expect-complete` (the experiment driver passes them from its run
manifest; see `experiments/run_all.py`). When a pin is supplied, the corresponding
`metadata` value in the output is **advisory only**: the recomputation uses the pinned value,
and any metadata/request mismatch is itself a violation (`TRUST`). Without pins, metadata
values act as advisories (ablation overrides), falling back to the instance config. Objective
component comparisons use relative tolerance `1e-9 * max(1, |recomputed|)`.

**Infeasibility certification — precise trust model (rev-3, defense J1-Q2).** The checker
certifies a *document*, not a *computation*: `"plans": []` with `status: "infeasible"` passes
(exit 0, `"certified_infeasible": true`) iff
(a) `metadata.complete == true` — a **solver-provenance marker** set only by the exact
enumerator (`solve.py`); the marker is *schema-checked, not re-derived*: re-enumerating would
duplicate the solver inside the checker and destroy the code-independence the checker is for —
or (b) the checker can *prove* infeasibility itself: when a `mandatory` place pair shares an
`incompatible_with` edge the verdict also carries `"statically_proven_infeasible": true` with
the evidence — that claim is marker-free. Anything else with empty plans exits 2. A heuristic
run has no completeness certificate, so it must not claim infeasibility at all.

**Plan-count trust (rev-3, defense J1-Q3).** F9 is certified *pairwise among the emitted
plans*; delivery-versus-request is a separate axis: `len(plans) == metadata.k` is required
whenever `metadata.diversity_satisfied == true`, and under `--expect-k N` underdelivery passes
only as a flagged shortfall (`diversity_satisfied: false`) — never silently (SPEC §6's
`diverse` contract, now checker-enforced). `status` and `diversity_satisfied` are advisory
metadata, cross-checked only by this arithmetic.

**Exit codes.** `0` = pass (feasibility F1–F9 + objective self-consistency under the requested
parameters, delivery-vs-request arithmetic, or certified infeasibility) · `1` = violations found
(verdict JSON lists them with constraint ids F1..F9 / OBJ / SCHEMA / TRUST and evidence) ·
`2` = usage error, parse error, or uncertified infeasibility claim (verdict carries an
`"error"` detail).

The checker's travel/cost re-derivation mirrors §2 exactly: one-direction matrix lookup
with haversine fallback, real-valued elapsed minutes charged per leg (waiting never double
counts, since travel minutes accumulate true inter-departure/arrival spans).


## 8. Data integrity rules

- Real POI records come only from the recorded Overpass/OSM fetch (see `data/`); every record keeps
  `osm_id`, coordinates, name, and the ODbL attribution. Nothing is fabricated as "real".
- Preferences, windows, fees, capacities, fatigue values are **synthetic**, deterministically
  derived from `(osm_id, member, seed)` hashes by `tools/build_instances.py`, and are labeled
  `"synthetic": true` per field group in the instance provenance.
- All experiment seeds are fixed in `experiments/` scripts; all **data artifacts** (instances,
  CSVs, solution JSON) are byte-reproducible across reruns **after excluding exactly these four
  declared timing fields**: CSV column `wall_s`; solution-JSON `metadata.timestamp_utc`,
  `metadata.wall_time_s`, and `metadata.per_plan_stats[].wall_time_s`. Run **manifests**
  (`experiments/out/manifest_*.json`) are run records, not data artifacts: their `ran_at_utc` and
  `wall_s` are declared non-reproducible, and aggregate-phase manifests carry an empty
  `checker_pins` list by construction (the aggregate phase performs no audits). (Revision-2
  determinism statement and full-grid re-verification: `experiments/out/REV2_DETERMINISM.md`.)
  Figures/PDFs are content-reproducible
  but may differ byte-wise across builds (tool versions embed creation timestamps in PDF
  metadata); tables/values in them are generated from the byte-stable CSVs.
