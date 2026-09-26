# Pre-registration — R3 mixed-mode arm: w_c/w_t recalibration protocol (item 4, amendment A6 of J2-Q12)

**Status: FROZEN before any mixed-mode experiment run.** No mixed-mode experiment runs happen
before (i) this file is committed AND (ii) the kcal migration commit (item-2 regeneration)
exists; `git log` ordering is checkable and is the standing voiding tripwire.

Source: `reviews/decision_r3_item4_per-leg-modes.md`, amendment A6 — the protocol below is
carried verbatim from that record. The concession mechanism: every `w_c`-calibrated ALNS behavior
on record was measured where money never moves with routing (`cost_per_km = 0` everywhere on the
shipped grid); under the official three-component Grab fare one priced leg moves money by tens of
k₫, 2–3 orders of magnitude inside the acceptance objective, flipping the search's trade-off
regime.

> 1. **Calibration cells (frozen):** pilot `n20_d1_p2`, `n20_d1_p4`, `n40_d1_p2` mixed-mode
>    variants at money-budget multipliers `{0.5, 1.0, 1.5, 2.0}` around the shipped budgets.
> 2. **Candidate grid (frozen):** `w_c ∈ {2e-4, 5e-4, 1e-3, 2e-3, 5e-3, 1e-2}` (2e-3 = the
>    inherited point); `w_t ∈ {5e-4, 1e-3, 2e-3}` (1e-3 = inherited). 18 points × 12 cells ×
>    seeds 0–4.
> 3. **Selection rule (frozen):** choose the **smallest** `w_c` (at `w_t` selected by the same
>    minimality tongue) such that the per-cell ranking of {ALNS, greedy, local} by mean L1 is
>    **identical to the ranking at both adjacent grid points** (stability = tie-aware rank
>    equality against `w_c/2` and `2·w_c` neighbors; cells where no stable `w_c` exists are
>    reported as *unstable* and excluded from mode-flip conclusions). Smallest-stable keeps money
>    pressure minimal while decoupling conclusions from the arbitrary inherited point.
> 4. **Sensitivity panel (generated, printed):** the full 18-point table
>    `paper/generated/q_modes_wc_sensitivity.tex` ships in the paper — the selected point is one
>    cell of a printed grid, not a hidden constant. **No re-shopping:** the seed set and grid are
>    frozen here; running additional seeds/points after seeing results voids the
>    pre-registration (same voiding rule as the energy arm).

Two standing arm-configuration clauses amend the arm beyond this protocol:

- **Bucket clause (A4, J2-Q13):** every mixed-mode variant runs on `BUCKETS = [[0,1440,1.0]]`
  (factor≡1 data; reuses the item-1 flat-arm generator flag). Under this clause money is
  schedule-independent as a *data property of the arm*, not as an invariant claim; the clause is
  stated on every mixed table.
- **Observability pre-pass clause (A7, J2-Q14):** before the arm runs,
  `tools/mode_observability.py` emits the per-cell car-budget-feasibility counts (committed
  output); every mixed-mode table prefixes the flip report ("cells with ≥1 observed incumbent
  car leg" over "car-feasible cells"); car-infeasible cells are labeled and excluded from
  mode-choice conclusions (never silently dropped).

Everything the arm measures inherits this protocol's selected `(w_c, w_t)`; the arm's paper
paragraph names the protocol and the sensitivity table, and the item-3 gauge caveat is
cross-referenced in print.
