# Supervisor Synthesis — Defense Round 1 Revision Directive

**Defense:** Round 1, artifact frozen at `0ce925b`; answers `reviews/defense_r1_answers.md` @ `31b53f6`.
**Verdicts:** Judge 1 (theory) **ACCEPT** · Judge 2 (algorithms/software/reproducibility) **ACCEPT (conditional on 5 blockers)** · Judge 3 (methodology/statistics) **REJECT**.
**Supervisor gate:** strict — **one rejection means revision**. The revised artifact is gated against the union of all three judges' blockers before a fresh three-judge cycle is convened.
**This document** consolidates the 17-row concession matrix + all judge blockers into one ordered work plan. Nothing here is optional relabeling: every MUST traces to at least one judge blocker or conceded defect.

**Decisive framing (Judge 3, endorsed):** concession ≠ correction. The answers demonstrate cures in `/tmp`; the committed artifact still carries the overclaims and two latent code defects (hash-order nondeterminism; checker F8 crash). The revision lands every demonstrated cure in production, with evidence.

---

## Part 1 — MUST fix (ordered; each with files, tests, exact evidence)

Ordering rule: **code that can perturb float results lands first** (M1), then code that cannot (M2–M3), then data/provenance hygiene with byte-identity proof (M4), then the bounded experiment arms that must run on the fixed code (M5–M7), then all text/table/figure regenerations (M8–M18), then the answers-record errata (M19).

### M1 — Hash-order nondeterminism (D1). [J2-Q1 bl.1; J3 cross-bl.7; concession #3]
- **Fix:** `spip/evaluate.py` — iterate `for pid in sorted(visited):` in the `V_h` accumulation (instance order equally acceptable; sorted is cheapest).
- **Test:** commit hardened determinism test into `tests/test_smoke_lead.py`: ≥2 instances × ≥2 methods (e.g. exact on `small_n6_d1_p2_s1` + `small_n10_d1_p2_s3`; alns on `pilot_hoankiem_n20_d1_p4` seed 10 + smoke seed 42), each in ≥2 fresh subprocesses with `PYTHONHASHSEED` **unset**, byte-compare after stripping only the four declared timing fields.
- **Evidence:** (a) transcript showing pre-fix FAIL on ≥1 case and post-fix PASS on all; (b) scripted full-grid re-verification at 1e-9 over all 1,632 CSV rows (rerun every `(instance, method, seed)` and diff every non-timing column) with a committed diff statement (`experiments/out/REV2_DETERMINISM.md`): expected zero changes; any cell that moves must be enumerated and every downstream table/figure prose re-derived. Rationale (accepted in defense): incumbent keys round at 1e-9, checker audits at 1e-6, so the expectation is no displayed change — this must be *shown*, not assumed.

### M2 — Checker F8 crash. [J3-Q5 bl.5; J2 verdict note; concession #14]
- **Fix:** `spip/checker.py` — `inc = {}` → `inc = set()` (l.~269–272 `dict.add` on the `incompatible_with` path).
- **Tests:** commit the two `/tmp` probe instances as F8 fixtures (mandatory+incompatible instance → evaluator+checker pass; two mandatory mutually-incompatible POIs → certified infeasible path `status:"infeasible"` once M3 lands) into `tests/` with checker regression tests.
- **Evidence:** suite output; both fixtures exercised under evaluator, exact, and checker.

### M3 — Checker trust boundary. [J2-Q3 bl.3; J3 cross-bl.7; concession #6]
- **Fix (CLI):** `python3 -m spip.check` gains request-side pins `--expect-lambda-day`, `--expect-lambda-member`, `--expect-min-diversity`, `--expect-complete`; when supplied, metadata values become advisory and any metadata/request mismatch is a violation. `plans: []` + `status:"infeasible"` accepted **only** with `metadata.complete == True`; otherwise exit code 2 ("infeasibility claim not certified"). OBJ tolerance becomes relative: `1e-9 · max(1, |recomputed|)`.
- **Driver:** `experiments/run_all.py` per-row checker invocations pass the pins from the run manifest (the manifest gains the requested λ/floor per row).
- **Tests:** two forgery regression tests — (i) triplicated plans with metadata floor edited to 0.0 must fail when the request pin carries 0.4; (ii) empty plans + `status:"infeasible"` on the feasible smoke instance must exit nonzero.
- **Text:** SPEC_CORE §7 certification-semantics paragraph: what a passing verdict certifies (feasibility F1–F9 + objective self-consistency under the *requested* parameters), and the exit-code table (0 pass / 1 violation / 2 uncertified infeasibility claim).
- **Evidence:** forgery tests fail the forged files; E5/E3 driver invocations audited with pins and still 100% pass.

### M4 — Snapshot/provenance hygiene WITHOUT moving any committed artifact. [J2-Q5 bl.5; concession #9]
- **Constraint (hard):** the 12 committed pilot instances must remain **byte-identical** after this fix; the pinned base stays OSM node 335641430 ("Khách Sạn Đức Thái"). Regenerating hotels in a way that changes `hotels[0]` re-derivation would invalidate E2/E3/E5 — forbidden.
- **Fix:** `data/snapshot.py` persists all 367 named hotels (or a disclosed deterministic subset **containing** node 335641430, rule stated); `tools/build_instances.py` selects the base by **pinned osm_id** 335641430, not `hotels[0]`; snapshot header counts describe the file; each instance's `provenance`/`meta.base` records the truncation/base rule.
- **Text:** `data/PROVENANCE.md` — base osm_id pin + accurate content description; top-level `NOTICE` aggregating ODbL attribution for the derived dataset.
- **Evidence:** rebuild script transcript showing 12/12 pilot instances byte-identical vs committed; snapshot header truthful (named_hotels == stored count or disclosed rule).

### M5 — E5 operator statistics persisted + paired restatement. [J2-Q4 bl.4; concession #7, #8-text]
- **Fix/rerun (bounded, 60 rows):** `phase_e5` writes the already-computed ALNS `stats` (`used_destroy`, `weights_destroy` per seed) into `experiments/out/e5_operator.csv`; rerun E5 **after M1 lands**; diff statement vs committed means (expected: identical at 4 decimals; same seeds, deterministic).
- **Text:** E5 prose becomes the paired statement — mean +0.0011, SD 0.1793, min −0.357, max +0.360, **13/30 seeds prefer the ablated variant, 5 ties**; conclusion "coin flip per seed with zero mean on the tested cell (n40_d2_p2, λ_H=λ_D=1)"; worst-day operator firing share 14–18% per run (from the persisted `used_destroy`) cited as evidence the operator was exercised. Fix the "sub-0.5%" misstatement (μ difference is 0.69%).
- **Evidence:** CSV columns present; prose numbers recompute from CSV; aggregate regenerates `q3_fairness.tex` consistently.

### M6 — Combined worst-day ablation committed. [J3-Q3 bl.3; concession #12]
- **Experiment (bounded):** commit the λ_D=0 **and** day-destroy-removed arm (probe result: mean L1 0.8753, +117% over greedy on `n40_d2_p2`) as a run_all.py arm — e.g. extend `phase_e5` with variant `no-worst-day-machinery` (λ_D=0, ops=(random,worst,related), λ_H=1) at ≥5 seeds; every row checker-pinned (M3) and audited.
- **Text:** §7-Q2 mechanism sentence **retracted** and replaced (with cite to the committed CSV): gap carried by generic destroy-repair crossing the μ-valley; neither the worst-day term nor operator is the driver.
- **Evidence:** CSV rows + checker pass; the retraction diff-visible against `0ce925b` wording.

### M7 — λ_H=0 compute control committed. [J3-Q4 bl.4; concession #13]
- **Experiment (bounded):** commit the 5×-iteration control (λ_H=0 cell, 10000 iters, seeds 0–4: utilitarian 0.3112→0.3829, ~54% of the gap closed by compute alone) as a `run_all.py` phase/arm with checker audits.
- **Text:** "+42% recovers genuinely missed value" **retracted**; replaced by the gradient-as-search-signal statement with the supplied dispersion decomposition (ν SD ±0.010→±0.001; utilitarian SD 0.0301 at λ_H=0 vs 0.0022 at λ_H=4).
- **Evidence:** CSV rows; §7-Q3 diff-visible.

### M8 — Canonical-exactness non-vacuity named on the grid. [J1-Q2 bl.B1; concession #1]
- **Text:** §4.4 + §7-Q1 must state the canonical-class certificate is **non-vacuously unproven on 8/100 small instances** (`small_n10_{d1,d2}_p2_s{6,7,8,9}`; worst slack−UB margin −0.397); the n=10 cells' "optimality gaps" are canonical-class gaps. Optionally (see S1) land departure-delay refinement and delete this caveat.
- **Evidence:** text; the slack-certificate probe script committed under `tools/` so the 8-instance list is reproducible.

### M9 — Hardness parenthetical replaced + SPEC pin. [J1-Q4 bl.B2; concession #2]
- **Text:** Prop. 3 parenthetical replaced by the conceded argument (two distinct co-located dummies are legal; zeroed spokes turn the all-visit condition at s into a Hamiltonian-**cycle** requirement; dummy `q_i > 0` shifts B; we keep the specified-endpoint reduction). Do **not** copy the loose "2n−3 → 2n−1" figure without the arithmetic — the proposed non-committal wording is the ceiling.
- **SPEC:** pin `lodging_cost h_b ≥ 0` (zero explicitly allowed) so the reduction's legality is not an omission.
- **Evidence:** diff; recompiled proof paragraph.

### M10 — Enumeration accounting. [J1-Q3 bl.B3; answers Q3]
- **Text:** define both counters (leaf evaluations vs cache-cold prefix expansions); restate Table 1 against the closed forms `U₁(n)=Σ_m C(n,m)e(m)`, `U₂` (5232/37072/297600/26812160); delete "grows as predicted (Proposition 2)" in favor of the unit-correct sentence; corollary (a) gains the n=1 direct-evaluation clause (`e−2<1`); corollary (b) states the D=2 closed form `n·n!·S_n + 1` with error term.
- **Evidence:** recomputation snippet in the revision response matching all four cells and the exact 2.0000× ratio.

### M11 — Exactness-scope money hypothesis. [J1-Q5 bl.B5]
- **Text:** §4.4 exactness scope gains one line: leaf recombination assumes money is route-independent (satisfied on every executed instance: `cost_per_km = 0`); the general corner (minutes-for-money rerouting) named as out-of-scope.
- **Evidence:** text; the 212-instance `cost_per_km == 0` check committed as a test or assertion in the driver's aggregate phase.

### M12 — Sequential-diversity qualifiers. [J1-Q6 bl.B4; answers Q6]
- **Text/tables:** Table 4 (`tab:diversity`) ALNS rows carry the qualifier "measured slot cost **upper-bounds** true slot-conditional cost"; §4.5 states the three-point guarantee (pairwise floor-feasible by construction; per-slot optimal conditional on emitted prefix under exact; π¹ unconstrained-optimal; **no global gap claim**); the plateau reading gains the one-paragraph step-function characterization (breakpoints = order statistics of the near-optimal family's min-distances).
- **Files:** `run_all.py` q4 writer/caption + `paper/main.tex` §4.5/§7-Q4.
- **Evidence:** regenerated fragment; text diff.

### M13 — 9.8M brute-force cross-check sentence. [J3-Q6 bl.6; concession #15]
- **Text:** retract "equals a fully independent brute force (9.8M-eval replay sharing no code) to five decimals" from §7-Q1; rest cross-validation on (i) the 4-POI independent fixture, (ii) the U₁/U₂ accounting cross-check, (iii) checker independence — unless S4 lands (commit the replay script + artifact), in which case keep the sentence with a repo pointer.
- **Evidence:** diff; (if S4) script + output artifact committed.

### M14 — Byte-reproducibility scope + durable per-row audit. [J2-Q2 bl.2; concessions #4, #5]
- **Text:** SPEC §8 and paper §6 enumerate exactly the four non-reproducible fields (CSV `wall_s`; JSON `metadata.timestamp_utc`, `metadata.wall_time_s`, `per_plan_stats[].wall_time_s`); all other data artifacts byte-reproducible (post-M1 this becomes true again).
- **Tooling:** committed `--row INST,METHOD,SEED` re-audit utility (re-derives one CSV row, re-checks at pins, diffs every non-timing column) **or** persisted per-row audited solution JSONs.
- **Evidence:** `--row` transcripts for the three TRANSIENT_REPAIR rows (n20_d1_p4 s10; n20_d2_p2 s18, s29) + worst-loss row (n10_d1_p2 s9 alns), all exit 0 with 1e-9 float equality.
- **Answers errata (folds into M19):** the `ν …357 vs CSV …583` transcript slip — committed CSV is `…357`; correct the record.

### M15 — W/L/T at honest sample size + multi-day scope sentence. [J3-Q1 bl.1; concession #10]
- **Aggregate:** `tab:wlt` recomputed at **n = 100** (pair d1/d2 rows per generator draw): ALNS 99/100 [94.55%, 99.82%]; greedy/local 98/100 [93.00%, 99.45%]; per-row counts (200) kept but footnoted as 100 independent observations; day-2 degeneracy disclosed (0/100 exact optima use day 2; ALNS d1=d2 in 99/100).
- **Text:** §7-Q1 scope sentence: the anchor certifies the effectively single-day slice; the multi-day/worst-day machinery is exercised by the pilot heuristics, not by E1. (S2 makes the anchor genuinely multi-day.)
- **Evidence:** aggregate regenerates `q1_exact.tex`; revision response re-derives both CIs.

### M16 — Q2 dispersion + restated dominance. [J3-Q2 bl.2; concession #11]
- **Tables/figures:** `tab:scaling` gains an ALNS SD column; `fig_scaling` gains error bars (30 seeds); `fig_fairness` unchanged except as needed.
- **Text:** replace "dominates both baselines on 11 of 12 cells" with: significant (z ≥ 2) on **8 of 12** cells; within seed noise on `n40_d1_p4` (0.76 SD) and `n60_d1_p4` (0.96 SD); weak on `n20_d1_p4` (1.57 SD); exact tie on `n20_d2_p2`; **no ALNS seed ever strictly loses to greedy** (worst per-seed outcome 0.000000 across 360 runs).
- **Evidence:** regenerated artifacts; all numbers recomputed from `e2_pilot.csv`.

### M17 — F8 contribution scoping. [J3-Q5a bl. (text half); concession #14-text]
- **Text:** contribution bullet scoped to "mandatory and incompatible places **implemented and checked** (checker F8 audit, exact assignment-layer pruning), not empirically exercised"; the TOP-ST-MIN motivation sentence gains the adjacent scoping clause; no hardness-of-feasibility claim leans on unexercised code.
- **Evidence:** diff. (S5 upgrades this from scoping to exercised.)

### M18 — C7/RUN_NOTES/bib patches. [J3 C6a, C7; concessions #16, #17]
- `experiments/out/RUN_NOTES.md`: prepend `[SUPERSEDED — see addendum]` to anomaly 1.
- Paper: E5 μ difference stated as 0.69% (not "sub-0.5%"); "coincide to the third decimal" → "within 10⁻³"; Q4 satisfaction scoped ("tested cells and seeds: 1 small + 5 pilot per D_min"); bibliography trimmed of the 6 uncited entries (or cited where appropriate).
- **Evidence:** diffs; rebuild.

### M19 — Answers-record errata (review-file hygiene). [J1 bl.B6; J2 Q2 transcript nit]
- **File:** append an `## Errata` section to `reviews/defense_r1_answers.md` (do not rewrite history inline): (i) Q1 counterexample recomputed under Revision-2 speed integration: `t(505)=9.0`, `t(510)=8.0`, arrivals 514 < 518 (conclusion unchanged); (ii) Q6.2 counterexample repaired: `C = {1,3,5}` (Δ(B,C)=0.8; as printed, Δ(B,C)=0.5 was defective); (iii) Q2(b) transcript slip: committed CSV ν is `…357` (the `…583` suffix does not occur).
- **Evidence:** the errata section itself.

---

## Part 2 — Claims to retract / reframe (consolidated; every entry must be diff-visible)

| # | Committed claim (location) | Defect | Replacement |
|---|---|---|---|
| R1 | §7-Q2: mechanism = "with the worst-day term active … destroy-repair crosses the valley" | contradicted by own ablations (Q3 panel + E5 + combined arm) | generic destroy-repair mechanism; combined ablation retains +117% (M6) |
| R2 | §7-Q3: fairness-guided moves "recover genuinely missed value" (+42% ΣωV) | search-dynamics confound (λ_H=0 under-optimized; 5× control closes ≈54%) | ν gradient improves search trajectories; value-recovery magnitude withdrawn (M7) |
| R3 | `tab:wlt` CIs at n=200; Q1 framed as multi-day verification anchor | ~√2 over-precise; 0/100 optima use day 2 | n=100 CIs + independence footnote + effectively-single-day scope (M15) |
| R4 | "ALNS dominates both baselines on 11 of 12 cells" | no dispersion; 2 cells within seed noise, 1 weak | 8/12 significant + named noise/weak/tie cells; no-strict-loss statement (M16) |
| R5 | §7-Q1: "equals a fully independent brute force (9.8M-eval …) to five decimals" | artifact not in repo | retract; rest on 4-POI fixture + U₁/U₂ accounting (M13), or commit replay (S4) |
| R6 | Prop. 3 parenthetical: closed-depot "impossible under visit-once" | visit-once constrains one place, not two co-located dummies | Hamiltonian-cycle-at-s + dummy-service argument (M9) |
| R7 | SPEC §8 / paper: unqualified "byte-reproducible" | 4 timing fields; pre-M1, D1 falsified it outright | enumerate the 4 fields; true after M1 (M14) |
| R8 | Checker pass ≈ certifies the requested run | self-declared λ/floor; free infeasibility pass | certification semantics + request-side pins + exit-2 (M3) |
| R9 | n=10 "optimality gaps" unqualified (beyond canonical scoping) | slack certificate fails on 8/100 | named-instance qualifier (M8) |
| R10 | E5 "neutral operator" via pooled means | hides 13/30 ablated wins, ±0.36 swings; operator-firing evidence not persisted | paired coin-flip-zero-mean statement + used_destroy/weights_destroy columns (M5) |
| R11 | Contribution: "mandatory and incompatible places" | unexercised + checker path crashed | "implemented and checked, not empirically exercised" (M17; S5 upgrades) |
| R12 | "utility cost of diversity" read as true cost | per-slot non-convergence (≥0.026/≥0.172 on seeds 1–3) makes it an upper bound; no global gap | upper-bound qualifier + three-point guarantee + step-function plateau paragraph (M12) |
| R13 | C7 miscellany | μ "sub-0.5%" (is 0.69%); "third decimal" (within 10⁻³); "100% satisfaction" base 1+5; 6 dead bib entries | honest patches (M18) |

---

## Part 3 — Bounded new experiments / tests required (nothing long-running)

| ID | Item | Type | Size | Lands in |
|---|---|---|---|---|
| E1 | Hardened determinism test (multi-instance × multi-method × fresh subprocesses, hash seed unset) | test | seconds | `tests/test_smoke_lead.py` (M1) |
| E2 | Checker forgery regression tests ×2 (floor-edit forgery; empty-infeasible forgery) | test | seconds | `tests/` (M3) |
| E3 | F8 checker fixtures ×2 (mandatory+incompatible feasible; mandatory-contradiction infeasible) | test+fixtures | 0.06 s each | `tests/`, fixtures dir (M2) |
| E4 | Full-grid 1e-9 re-verification after D1 fix | script | ~1 h unattended | `experiments/out/REV2_DETERMINISM.md` (M1) |
| E5 | E5 rerun emitting operator stats (60 rows, same seeds, post-M1) | experiment | ~25 min | `e5_operator.csv` + diff note (M5) |
| E6 | Combined mechanism ablation (λ_D=0 + no day-destroy, λ_H=1, n40_d2_p2) | experiment | ≥5 seeds, minutes | new E5 variant rows (M6) |
| E7 | λ_H=0 5×-iteration control (10000 iters, seeds 0–4) | experiment | ~2 min | new CSV arm (M7) |
| E8 | `--row` re-audit transcripts (3 TRANSIENT_REPAIR rows + worst-loss row) | tooling run | minutes | `experiments/out/` note + utility (M14) |
| E9 | Slack-certificate probe committed as reproducible script | tooling | minutes | `tools/` (M8) |
| E10 | `cost_per_km == 0` assertion across executed grid | test/assertion | seconds | aggregate phase or tests (M11) |

## Part 4 — SHOULD (accept-eligible either way; strengthen the artifact)

- **S1 — Departure-delay refinement** over bucket breakpoints in the exact enumerator: converts M8 from a named-instance caveat into a vacuum (then the n=10 certificates become true optimality gaps). If landed, delete the M8 caveat and re-verify E1.
- **S2 — Day-2-binding small-instance family** (day-2-only windows on value-heavy POIs): makes the E1 anchor genuinely multi-day; regenerate the small grid or add a parallel family. Distinct seed budget; keep the old grid for continuity.
- **S3 — E5 extra arms**: λ_D=0.5 arm + a ν-responsive cell (`n40_d2_p4`). Camera-ready needs only the scoped sentence (M5); arms may defer to the extended version.
- **S4 — Commit the 9.8M-eval brute-force replay** script + output for the n=10,D=1 instance (minutes of compute); restores R5 as a reproducible claim instead of a retraction.
- **S5 — Mandatory/incompatible instance family** exercising F8 empirically (incl. one envelope-edge run); upgrades M17 from scoped text to evidence.
- **S6 — Checker asymmetry cleanup** (D3 minors): document the one-direction matrix fallback and the stricter elapsed-minutes charging (or align with SPEC); delete dead code (`routes_from_plan_json`).

## Part 5 — Execution order & dependency notes

1. **M1 first.** The determinism fix can shift float summation at ULP level; every solvable artifact must be regenerated or re-verified after it. E4 (full-grid 1e-9 diff) is the proof this is benign.
2. **M2–M3 next** (code, no CSV impact): F8 crash, trust-boundary pins, forgery tests. Driver calls gain pins — re-audit one row per phase to prove pins-compatible.
3. **M4 with byte-identity gate:** the revision fails this item if any of the 12 pilot instances changes by one byte; base must remain node 335641430 by explicit pin.
4. **M5–M7 experiment arms** run on the post-M1/M3 code only, checker-pinned, then E8 transcripts.
5. **All text/table/figure items (M8–M18)** after the data layer is stable; `--phase aggregate` regenerates the four `q*.tex`; full `latexmk` rebuild with 0 overfull / 0 undefined and page count recorded in the revision response.
6. **M19 last** (errata appended, not inline-rewritten).
7. One commit series, then a **revision response** mapping every M/R/S id to commit hunk + evidence command.

## Part 6 — Objective evidence required before a fresh three-judge cycle

The gate re-opens only when **all** of the following are presented and independently re-checkable:

1. **Suite:** old 14 + new tests green, incl. `-W error::ResourceWarning`; E1's pre/post determinism transcript committed.
2. **REV2_DETERMINISM.md:** full-grid 1e-9 diff statement over 1,632 rows; every changed value (if any) enumerated with downstream table/figure impact re-derived.
3. **CSVs:** E5 with operator-stat columns; E6/E7 arms with check_ok 100% under pinned checker; manifests updated; the four retraction-affected tables (`tab:wlt`, `tab:scaling`, `tab:fairness`, `tab:diversity`) regenerate from CSVs and every displayed number recomputes.
4. **Checker:** both forgeries exit nonzero under pins; SPEC §7 semantics text; exit-code table; relative OBJ tolerance implemented.
5. **Provenance:** 12/12 pilot instances byte-identical after snapshot/builder hygiene (transcript); snapshot header truthful; base pinned at osm_id 335641430; top-level NOTICE present.
6. **Paper:** all 13 retractions/reframes (R1–R13) diff-visible against `0ce925b`; aggregates rebuilt; `latexmk` clean (0 overfull, 0 undefined refs/citations, page count stated).
7. **Records:** RUN_NOTES superseded marker; answers-file errata (3 items); revision response mapping each item to evidence.
8. **Freeze discipline:** as in this defense cycle — production frozen at the revision commit while the fresh three-judge cycle runs, verdicts on the artifact-as-committed.

## Supervisor disposition

Judge 3's REJECT is adopted as the controlling verdict: the artifact at `0ce925b` overclaims in four places (R1–R4), carries a non-reproducible cross-check claim (R5), a crashing advertised path (concession #14), two arithmetically defective answer exhibits (corrected, propositions intact), and a falsified byte-reproducibility claim until M1 lands. Judges 1 and 2 ACCEPT precisely because every blocker has a demonstrated, bounded cure — so the path is: apply M1–M19 in the stated order, produce the Part-6 evidence pack, then a **fresh three-judge cycle on the new artifact**. No partial application: a revision with open MUSTs will not be re-circulated.

**REVISION GATE: REVISE — re-review only after M1–M19 land with the Part-6 evidence pack (SHOULDs optional; S1/S2 are the two upgrade paths that change the paper's ceiling).**
