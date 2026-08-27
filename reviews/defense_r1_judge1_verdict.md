# Defense Round 1 — Judge 1 (Theory): Individual Verdict

**Artifact defended:** production `0ce925b` (frozen); answers in `reviews/defense_r1_answers.md` at commit `31b53f6`.
**Scope:** my six questions only (`reviews/defense_r1_judge1_questions.md`). Concessions owed to other judges are noted where they intersect theory but are not re-adjudicated here.
**Method:** every bounded quantitative claim in the answers that touches my questions was independently re-derived or re-run read-only (full log in §Verification). Two arithmetic slips were found in the answers; both conclusions were independently re-established after repair.

## Per-question assessment

### Q1 — canonical dominance: ADEQUATE DEFENSE, one arithmetic erratum required
The full induction is correct: Lemma 0 (compression to service-end departures) is sound — all F3/F4 constraints are arrival-upper-bound inequalities and arrival maps are monotone; the base and inductive step handle the endogenous earliest-fitting-window choice correctly (the reference window remains usable from an earlier arrival, since `max(a,e)` only shrinks). The meet-semilattice question is answered exactly right: closure under componentwise min is proven (zippered replay, `min`-paced arrivals bounded by both paces) and correctly identified as inessential to dominance. The F7 failure step is correctly located: the induction consumes only monotonicity of the *arrival* map `τ + t(τ)`, while F7 needs control of *duration* `t(τ)`, which is non-monotone. One-sidedness (canonical acceptance ⇒ concrete feasible schedule; rejection inconclusive ⇒ enumerator optimum is a subset-constrained lower bound on true L1*) is stated and justified properly. Channel census (F7 + L2-minutes only) is correct; I verified schedule-independence of F1/F2/F5/F6/F8 and of L1 in code.

**Erratum (nonblocking, must fix in revision text):** the displayed counterexample quotes `t(505) = 1.25·5 + 1.0·3 = 9.25` — that is the superseded duration-multiplication arithmetic, not SPEC §2 Revision-2 speed integration. Recomputed against the engine (`spip/schema.py::travel_min`, 8-base-minute arc on the small-instance bucket table): `t(505) = 9.0`, `t(510) = 8.0`, arrivals 514 < 518. Non-monotonicity of duration and the one-sidedness conclusion are unaffected.

### Q2 — exactness-gap realizability: ADEQUATE DEFENSE; the concession is the correct outcome
Part 1: the candidate ran the requested slack certificate over the grid and honestly reports it **fails on 8/100 instances** (n10 s6–s9, d1+d2; worst margin −0.397). I independently reproduced the worst flagged triple by rerunning `exact` on `small_n10_d1_p2_s6` and recomputing F7 slack vs the delay-recoverable upper bound from the emitted plan's timestamps: **slack 0.082727 vs UB 0.479318 for both members on day 1 — matching the answers to every printed digit**, certificate failure confirmed. The interpretation is also correct: the UB is loose, so failure ⇒ the gap is *undecided* on those 8 instances, not that a delay-feasible improvement exists; the candidate correctly declines the overclaim (no "certificate holds on the grid" assertion). The stated remedy — §4.4/§7 must name the canonical-class qualifier as non-vacuous on the n=10 F7-live cells, or add departure-delay refinement — is the right cure and is mandatory in revision.
Part 2: L1 assignment-determined — correct; verified against `exact.py::_eval_assignment` (`used = [u for u in per_day_u if u > 0]`; V_h/μ/ν are set/partition functions only). L1 differs across schedule classes only via F7-feasibility of a day's set. ∎

### Q3 — enumeration accounting: ADEQUATE DEFENSE; prose concession appropriate
The unit separation resolves the apparent contradiction and I verified every number:
- The closed-form worst case for the measured unit (cache-cold prefix-tree expansions) `U₁(n) = Σ_m C(n,m)·e(m)`, `e(m) = Σ_{j≥1} P(m,j)`, recomputed independently: **5232 / 37072 / 297600 / 26812160** for n = 6/7/8/10 — exact match to the answers; all four Table-1 cells lie below their unit's bound.
- Per-instance d2/d1 perm-node ratio: **exactly 2.000000 on all 100 instance pairs** (verified from `experiments/out/e1_exact.csv`); the structural argument is verified in code (each distinct `(day, S)` solved once; generator day-2 windows are +1440 shifts; the full-G money prune fires at `exact.py:108` before the node increment at line 141, so the 300-vs-520 budget difference costs zero nodes). Table-1's ±1 deviations are mean-rounding artifacts (n6 d1 mean 3570.87 ✓ as claimed).
- Assignment-layer counters reach the unpruned bound exactly (max per cell: 1024 = 2¹⁰, 59049 = 3¹⁰, and equal powers at n6–n8 ✓).
The conceded sentence ("grows as predicted (Proposition 2)") is indeed imprecise; the promised amendment (define leaf-evaluation vs expansion counters, restate Table 1 against U₁/U₂) is the complete fix. Corollary (b): the D=2 closed form `n·n!·S_n + 1` with error `1 − n·n!·R_n ∈ (0,1)` vs `e·n·n!` checks out (n=6: 11743 vs 11742.98 ✓).

**Nit (nonblocking):** corollary (a)'s tail bound `n!·Σ_{j>n}1/j! < 1/n` proves `< 1` only for n ≥ 2; at n = 1 the bound gives ≤ 1. The identity still holds (actual tail e − 2 ≈ 0.718 < 1); add the n = 1 direct evaluation in one clause.

### Q4 — hardness bookkeeping and the parenthetical: ADEQUATE DEFENSE; concession text is correct
Part 1 (REBUTTAL): sound. On the reduction instance money is identically zero (fees 0, lodging 0 permitted — SPEC requires presence, not positivity, verified; `cost_per_km = 0`), so `G = ∞` reads as any polynomial unary bound; all numbers linear in n; the 1–2 metric is correctly stated to enter via the `matrix` override with the identity bucket table, haversine never consulted. Part 3 (REBUTTAL): decision threshold `L1 ≥ 1 ⇔ k = n−2 ⇔ s–t Hamiltonian path` with `R_1 = n−2`; no super-polynomial number. Correct.
Part 2 (CONCESSION): judged correct on re-examination, including against the earlier Round-2 sign-off — visit-once constrains one *place*, not two distinct co-located dummies; the true obstruction to the closed-depot variant is the changed reduction **source** (budgeted all-visit at s becomes a Hamiltonian-cycle requirement once the spokes are zeroed) plus the schema's `q_i > 0` dummy tax. The proposed amendment text is logically correct and names all three components. **Minor:** the answer body's loose "shifting the budget from 2n−3 to 2n−1" should not be copied verbatim into the paper without the dummy-count/route-length arithmetic made explicit (the paper-side amendment text the candidate proposes is appropriately non-committal — keep it that way or carry the arithmetic).

### Q5 — exact-solver soundness: FULLY ADEQUATE DEFENSE; candidate surfaced a real corner in my question's framing
Part 1: verified in code. Cache key is `(day, S, sb, eb)`; the in-day money prune uses the **full** budget (`exact.py:108`, comment as quoted); all cross-day affordability is decided at the leaf (`money_total > G + 1e-9` reject); assignment-layer prunes (static eligibility, mandatory placement, partial-fee+lodging) are nonnegativity-based infeasibility discards; and — decisive — there is **no dominance pruning against the incumbent anywhere** (the update at `_eval_assignment` is a pure lexicographic `(round(L1,9), −round(L2,9))` max over evaluated leaves). Variant (b) it is; the soundness lemma (every discard infeasibility-only) holds.
Part 2 (QUALIFICATION): the per-day criterion is `money_d + travel_minutes_d`, the same 1:1 functional as L2 ✓. The corner the candidate raises is genuine and I had not priced it into my question: with `cost_per_km > 0`, money is route-dependent, so "per-day cost-minimal route blows the budget ⇒ reject assignment" would not certify that a minutes-for-money rerouting of the same assignment is budget-infeasible. Scoped correctly as **vacuous on every executed instance** — verified: `cost_per_km = 0.0` in all 200 small + 12 pilot instances. The one-line hypothesis ("money route-independent on the executed grid") must be stated in the §4.4 exactness scope in revision.
Part 3 (REBUTTAL): verified — the floor is consulted only at complete-assignment leaves (`_eval_assignment`, `banned_skips`), never at internal nodes; the stated non-anti-monotonicity of Jaccard under partial pair-sets is the right reason internal pruning would be unsound. Sequential-exact over the floor-satisfying leaf set: correct.

### Q6 — sequential K-diversity: ADEQUATE DEFENSE with quantified concession; one defective counterexample, repaired and verified
Part 1: per-seed trajectories verified **digit-for-digit** from `e4_diversity.csv` (pilot n20_d1_p2, D_min=0.6, seeds 1–5: π¹ = 1.0061479 constant; π² = 0.9355339/0.9355339/0.7892481/0.9612284/0.9612284; π³ > π² on seeds 1–3). The nest-monotone argument is mine and their concession is correct: ≥ 0.026 (seeds 1–2) and ≥ 0.172 (≈18%, seed 3) certified per-slot non-convergence. The bound-sign derivation is **correct**: measured slot cost upper-bounds the true conditional cost along the emitted prefix (the emitted plan is one concrete member of the slot's feasible set), clean at slot 2 (identical fixed prefix), genuinely unsigned at slot 3 (prefix differs), and the telescoped total upper-bounds the minimal aggregate loss over prefix-π¹ tuples — the subtle case split is handled right.
Part 2: the prefix-lock refutation claim is **true**, but the counterexample **as printed is arithmetically wrong**: with C = {1,3,4}, `Δ(B,C) = 1 − 2/4 = 0.5`, not `1 − 1/5 = 0.8` — the (B,C) pair violates the 0.75 floor, so the printed triple refutes nothing. Repaired with C = {1,3,5}: `Δ(A,B) = 0.5`, `Δ(A,C) = 0.5`, `Δ(B,C) = 0.8` — verified; a diverse pair (B,C) exists while no pair containing the unique optimum A satisfies the floor. Prefix-lock stands refuted; the printed Δ(B,C) entry must be corrected (one symbol: C = {1,3,5}) in the answers/revision record. The corrected three-point guarantee statement (pairwise feasibility by construction; per-slot optimality conditional on emitted prefix; π¹ unconstrained-optimal; no global gap claim) is the right ceiling and matches what the exact path actually certifies.
Part 3: the plateau characterization is mathematically correct — with `δ(π) := min_i Δ(π, π^i)`, `g_j(D) = max{L1(π) : δ(π) ≥ D}` is a non-increasing step function with breakpoints at order statistics of the candidate family's δ-values; the small-cell readings (c₃ = 0.20235 constant on {0.2, 0.4}, +0.00076 at 0.6) are consistent with Table 4's digits. Their correction that the small cell is D=2 (my "D=1 cell" aside) is accurate and appropriately polite.
The Table-4 "upper bound" qualifier for ALNS rows is mandatory in revision.

## Verification log (bounded, read-only; production untouched)

| # | Claim (answers) | Check | Result |
|---|---|---|---|
| 1 | Q1 counterexample dynamics | engine `travel_min`, 8-base-min arc, small buckets: t(505), t(510) | 9.0 / 8.0 — dynamics ✓, printed 9.25 ✗ (superseded model's arithmetic) |
| 2 | Q2 slack certificate fails, worst margin | reran `exact` on `small_n10_d1_p2_s6` (28 s), recomputed F7 slack & UB from plan timestamps | slack 0.082727 vs UB 0.479318, both members — matches answers to all digits; failure confirmed |
| 3 | Q3 U₁ closed form & cell compatibility | recomputed Σ C(n,m)e(m), n=6,7,8,10 | 5232/37072/297600/26812160 — exact match; all 4 cells below bound ✓ |
| 4 | Q3 d2/d1 ratio exactly 2.0000 | per-instance perm_nodes ratio over `e1_exact.csv`, 100 pairs | min=max=2.0 exactly ✓; assignment counters hit (D+1)ⁿ exactly (1024/59049) ✓ |
| 5 | Q5 cache/prune structure | read `spip/exact.py` | full-G prune (l.108) pre-increment (l.141); leaf money/floor/F8; zero dominance pruning ✓ |
| 6 | Q5.2 corner vacuity | `cost_per_km` across all 212 instances | 0.0 everywhere ✓ |
| 7 | Q6.1 per-seed inversion table | `e4_diversity.csv` pilot D_min=0.6 rows | digit-for-digit match; inversions seeds 1–3 as claimed ✓ |
| 8 | Q6.2 counterexample | recomputed all three Jaccard distances, as printed and repaired | as printed: FALSE (Δ(B,C)=0.5); repaired C={1,3,5}: refutation valid ✓ |
| 9 | L1 assignment-determined; used-days semantics | `exact.py::_eval_assignment` | confirmed ✓ |

## Remaining issues

**Blocking for the revision (all text-level or already-specified; none undermine the defense):**
- B1 (Q2): §4.4/§7 must state the canonical-exactness certificate is non-vacuously unproven on 8/100 small instances (n10 s6–s9, d1+d2); the n=10 "optimality gaps" carry the canonical-class qualifier (or departure-delay refinement lands).
- B2 (Q4): replace the closed-depot parenthetical with the conceded Hamiltonian-cycle/dummy argument (amendment text as proposed is acceptable).
- B3 (Q3): define both counters (leaf evaluations vs prefix expansions), restate Table 1 against U₁/U₂, replace "grows as predicted".
- B4 (Q6): Table 4 ALNS rows carry the "measured cost upper-bounds true conditional cost" qualifier; the three-point sequential guarantee replaces any implied global-bound reading of §4.5.
- B5 (Q5.2): one-line money-route-independence hypothesis in the §4.4 exactness scope (vacuous on the executed grid, cost_per_km = 0).
- B6 (answers-record errata): Q1 counterexample recomputed under Revision-2 integration semantics (9.0/8.0); Q6.2 counterexample repaired to C = {1,3,5}.

**Nonblocking nits:** Q3 n=1 tail clause (direct evaluation e−2 < 1); Q4 answer body's "2n−3 → 2n−1" budget figure must be re-derived or omitted from the paper text.

## Summary

The defense on the theory axis is strong: every rebuttal that carries weight (canonical induction, enumeration accounting, exact-solver soundness) survived independent re-derivation and code inspection; every concession is the one the evidence forces, is correctly quantified (I reproduced the worst Q2 certificate failure and the Q6 inversions to full precision), and comes with a correct, bounded cure. The candidate caught one corner my question under-specified (Q5.2 route-dependent money) and one sign error in an earlier sign-off's reading (Q4 parenthetical) — both handled correctly. Two printed arithmetic slips (Q1's 9.25, Q6's Δ(B,C)) are defective as written but their propositions are true and I verified the repaired versions myself. Blocking items above are mandatory amendments to the revision, not grounds for rejection.

VERDICT: ACCEPT
