# Supervisor — Fresh Strict Rereview of Revision (HEAD `1dfd4b5`)

**Scope:** independent verification of M1–M19, R1–R13, E1–E10 and the Part-6 evidence pack in the
current paper/code/tests/CSV/provenance/logs, against the directive
`reviews/supervisor_defense_r1_revision.md` and the response `reviews/defense_r1_revision_response.md`.
**Method:** read-only code/doc inspection + bounded reruns (test suite, one `--row` audit ×2,
`--limit 12` slack probe, enumeration tool, aggregate regeneration, byte-identity verifier,
latexmk rebuild). No long phase reruns. All CSV numbers below recomputed independently from the
committed CSVs, not transcribed from the response.

**Grade: 8.0 / 10** — the revision is substantively complete and auditable: every MUST's code,
data, and evidence is present, internally consistent, and recomputes. Deducted for three
residual factual defects in paper text (1 moderate, 2 minor-but-must-fix) and small
response-document slips: in a revision whose defense turns on numeric trustworthiness, any
remaining number/sentence that contradicts the artifact's own CSVs/evidence docs is gate-blocking.

---

## A. Live re-verification results (bounded reruns this session)

| check | command | result |
|---|---|---|
| Full suite | `python3 -W error::ResourceWarning -m unittest discover -s tests -t .` | **24 tests, OK, 74.3 s** |
| M4 byte identity | `python3 tools/verify_pilot_byte_identity.py` | **12/12 PASS**, exit 0; 367 hotels, header truthful, base `base_335641430` everywhere |
| M10 accounting | `python3 tools/enumeration_accounting.py` | exit 0; U1 cells 5232/37072/297600/26812160, d2/d1 ratio exactly 2.0000 on 100 pairs — matches response transcript verbatim |
| E8 row audits (live) | `--row pilot_hoankiem_n20_d2_p2,alns,18` and `--row small_n10_d1_p2_s9,alns,9` | both exit 0, checker PASS at pins, all non-timing cols ≤1e-9 |
| E9 slack probe (bounded) | `tools/slack_certificate_probe.py --limit 12` | reproduces d1 failing subset + exact worst margin −0.396591 h (full 16-triple/8-instance list asserted in committed log; script exits 1 on mismatch by construction) |
| Aggregate regeneration | `run_all.py --phase aggregate` | 0.7 s; all `paper/generated/*.tex` **byte-identical**; only `manifest_aggregate.json` `ran_at_utc`/`wall_s` and PDF figure timestamps moved (declared timing/tooling fields; SPEC §8 discloses PDF caveat) |
| LaTeX rebuild | `latexmk -pdf main.tex` | exit 0; **0 Overfull; no undefined refs/citations** (single benign `OMS/cmtt` font-shape warning); **18 pages**; rebuilt `main.pdf` byte-identical to committed |
| Working tree after all reruns | `git status` | clean at `1dfd4b5` (freeze discipline holds) |

## B. MUST items M1–M19 — pass/fail

- **M1 PASS.** `spip/evaluate.py:253` iterates `for pid in sorted(visited)` with the D1 comment.
  `TestHashOrderDeterminism` (2 instances × 2 methods × 3 fresh subprocesses, `PYTHONHASHSEED`
  popped, strips only the 4 declared timing fields) present and green. Pre-fix transcript shows
  real FAIL (3 distinct outputs on `small_n6_d1_p2_s1`); post-fix PASS.
  Full-grid: `rr_e1` 800/800 / `rr_e4` 28/28 **zero changed cells**; `rr_e2` 4 / `rr_e3` 31 /
  `rr_e5` 5 moved rows = **40/1,632 (all ALNS)**, every moved cell enumerated. **Adoption
  consistency independently verified: committed e2/e3/e5 CSVs equal the reverify `rerun` values
  on 37/37, 255/255, 23/23 changed cells verbatim — zero mismatches.** Mechanism (ULP →
  near-tied insertion-order flip → deterministic trajectory divergence) is plausible and
  documented; expectation-of-zero was NOT met and is documented as such (directive fallback
  route taken correctly).
- **M2 PASS.** `spip/checker.py:318` `inc = set()` (+ sorted iteration). Fixtures
  `tests/fixtures/f8_{feasible,infeasible}.json` committed; `TestF8Fixtures` 5 tests green:
  evaluator enforcement (mandatory missing, incompatible joint), exact+checker-under-pins pass,
  planted F8 caught both ways, certified-infeasible path exit 0 with `complete:true`.
- **M3 PASS (live-verified CLI semantics).** `--expect-{lambda-day,lambda-member,
  min-diversity,complete}` exist; `_pin` makes metadata advisory and mismatch a `TRUST`
  violation; empty plans + `status:"infeasible"` accepted only with `metadata.complete==true`.
  Live probe on a fresh smoke solve: correct pins → exit 0; λ pin +1 → exit 1; empty+infeasible
  with `complete` false/None → exit 2; relative OBJ tolerance `1e-9·max(1,|rec|)` at
  `checker.py:341` and V-vector likewise. Driver `_pinned_check` used at all four audit sites;
  per-row pins persisted: e2 384 / e3 360 / e5 65 / e7 5 / e1d2 120 / f8 44, **all exit 0**;
  e1/e4 manifests predate pins but reverify reports cover them with pins 800/800 and 28/28.
- **M4 PASS (live).** All 367 named hotels persisted, sorted by `(osm_type, osm_id)`; header
  `named_hotels == len(hotels)` truthful; builder pins `BASE_OSM_ID = 335641430` (never
  `hotels[0]`, `--base-osm-id` override); 12/12 pilot instances sha256-identical to committed
  bytes (re-ran the verifier myself); `data/PROVENANCE.md` discloses pin + truncation rule;
  top-level `NOTICE` aggregates ODbL. Frozen-byte constraint honored (rule disclosed in docs,
  not instance fields).
- **M5 PASS (recomputed).** `e5_operator.csv` 65 rows with `used_destroy/weights_destroy/
  used_repair/weights_repair/iterations/λ-column`s; 65/65 pinned pass. Paired stats recompute
  exactly: pooled full 0.8347 vs ablated 0.8434; Δ (full−ablated) mean −0.0087, SD 0.1729,
  min −0.359, max +0.354; ablated wins 14/30, 4 ties; worst-day firing share **12.8–18.9%**
  from persisted `used_destroy.day/iterations`; μ 0.1509→0.1547, ν 0.3361→0.3403. Paper §7-Q3
  carries the paired coin-flip-zero-mean statement; "sub-0.5%" gone.
- **M6 PASS (recomputed).** `E5_ARMS["no-worst-day-machinery"] = (λ_D=0, λ_H=1, (random, worst,
  related))` — exactly the directive spec; 5 rows in CSV pinned-audited. Mean L1 0.8755,
  SD 0.0043, min 0.8700, max 0.8816; greedy `n40_d2_p2` L1 = 0.4030 → **+117.3%** ≈ "+117%"
  in §7-Q2; mechanism sentence retracted → generic destroy-repair crossing the μ-valley.
- **M7 PASS (recomputed).** `e7_compute_control.csv` 5 rows, seeds 0–4, 10,000 iters (checked
  `iterations` + `iters_requested`), 5/5 pass. Per-seed utilitarian 0.3173→0.3943,
  0.3012→0.4244, 0.2878→0.3233, 0.3369→0.3966, 0.3133→0.3761 (LHS from e3 λ_H=0 rows, RHS from
  e7 — both verified). Paper: 0.3113→0.3829, "≈55%" (recompute 55.4%), λ_H=4 mean 0.4406
  SD 0.0022, λ_H=0 SD 0.0301; "+42% recovers genuinely missed value" replaced by the
  gradient-as-search-signal statement ("round-1 reading is withdrawn").
- **M8 PASS.** §4.4 scope + §7-Q1 + `tab:exact` caption name `small_n10_{d1,d2}_p2_s{6,7,8,9}`,
  worst margin −0.397 (probe: −0.396591), canonical-class gaps. `tools/slack_certificate_probe.py`
  asserts vs the documented 8-instance/16-triple list (exit 1 on mismatch); committed full log
  matches; bounded `--limit 12` re-run reproduced the d1 half and the exact margin.
- **M9 PASS.** Prop. 3 parenthetical is the Hamiltonian-cycle-at-s argument with co-located
  zero-prize dummies + dummy-service budget shift; B = 2n−3 arithmetized ((n−1) travel + (n−2)
  service); no un-arithmetized 2n−3→2n−1 figure. SPEC §1 pins `lodging_cost h_b ≥ 0` ("zero
  explicitly allowed", line 72).
- **M10 PASS.** Prop. 2 carries both counters: (a) leaf evaluations `⌊e·n!⌋` with the n=1
  direct-evaluation clause (e−2 < 1) and the D=2 closed form `n·n!·S_n + 1` with error term;
  (b) cache-cold prefix expansions `U₁(n)=Σ_m C(n,m)e(m)` = 5232/37072/297600/26812160,
  `U₂ = 2·U₁` with the exact 2.0000× mechanism; `tab:exact` has the `U_D(n)` column;
  "grows as predicted" → unit-correct sentence. Tool re-run matches all four cells.
- **M11 PASS.** §4.4 states the route-independent-money hypothesis + `cost_per_km = 0` on every
  executed instance + general corner out of scope; SPEC §6 mirrors it. `TestCostPerKmZero` globs
  all executed instance dirs (pilot/small/day2/f8 + fixtures + smoke) and is green.
- **M12 PASS with one defect (see Blocker B2).** `tab:diversity` caption carries the ALNS
  upper-bound qualifier; §4.5 has the three-point guarantee, explicit no-global-gap, sign
  argument (ĉ_j ≥ c_j*), per-slot non-convergence margins (≥0.026/0.172 seeds 1–3), and the
  step-function plateau paragraph (order-statistic breakpoints); §7-Q4 "within 10⁻³"
  (verified: exact vs ALNS slot-3 costs differ by 0.00076 < 10⁻³) and satisfaction scoping
  ("tested cells and seeds: 1 small + 5 pilot per D_min"). Small-cell `c3 = 0.20235` flat over
  {0.2, 0.4} matches the **exact** rows (π1−π3 = 1.969556−1.767203); table π-values recompute.
- **M13 PASS.** The 9.8M-eval/"fully independent brute force" sentence is absent; §7-Q1 rests on
  the 4-POI machine-tested fixture (`test_exact_matches_bruteforce_and_n1_semantics`), the
  U₁/U₂ accounting with exact 2.0000×, and checker independence (checker imports only stdlib —
  verified no shared module import with the evaluator).
- **M14 PASS.** SPEC §8 and paper §6 enumerate exactly the four timing fields; SPEC §8 adds the
  figure/PDF byte-drift caveat (correct — aggregate did move PDF timestamps). `--row` utility
  exists and was re-run live (2/2 exit 0, 1e-9). `REV2_ROW_AUDIT.md` documents all four
  mandated rows (n20_d1_p4 s10; n20_d2_p2 s18, s29 — the TRANSIENT_REPAIR rows; n10_d1_p2 s9 —
  worst loss).
- **M15 PASS (recomputed).** From `e1_exact.csv` replicates: ALNS 99/100 draws
  [94.55, 99.82]; greedy 98/100 and local 98/100 [93.00, 99.45]; per-row footnote 199/200
  [97.22, 99.91] and 196/200 [94.97, 99.22]; Wilson implementation replicated independently.
  Day-2 degeneracy: exact L1/visits/μ identical on 100/100 draws; ALNS identical L1 on 99.
  Scope sentence + `tab:day2` pointer present.
- **M16 PASS with one defect (Blocker B3).** `tab:scaling` has the ALNS SD column;
  `fig_scaling` has yerr error bars (regenerated from CSV); q2 comment block recomputes from
  CSV: 8/12 significant (z≥2: 27.92/29.01/6.45/22.47/7.33/4.34/9.85/5.63), `n40_d1_p4` 0.76
  (ties=9) + `n60_d1_p4` 0.96 (ties=3) within noise, `n20_d1_p4` 1.57 weak (cushion +0.0115
  verified), `n20_d2_p2` exact tie (ties=30); **no strict losses; worst per-seed diff 0.0 over
  360 runs** (verified). §7-Q2 restates all of it.
- **M17 PASS (+S5).** Contribution bullet scoped ("implemented and checked ... verified
  machinery, not an empirically stressed regime of the pilot"); TOP-ST-MIN adjacent clause
  ("no hardness-of-feasibility claim ... leans on pilot-grid evidence"); §7 F8 instrumentation
  paragraph present. `e_f8.csv` 44/44 pinned pass, 40 feasible rows all
  `mandatory_all_visited=True`, 4 contradiction rows `status=infeasible, complete=True`,
  ALNS-vs-exact gap mean 0.38%/worst 2.87% (paper: 0.4%/2.9%), envelope n10_d2 max 0.509s
  (paper: ≤0.6s). Honest record of the solver-contract defect found+fixed (pending-mandatory
  semantics, `no_feasible_plan_found`).
- **M18 PASS.** `RUN_NOTES.md:52` anomaly 1 prepended `[SUPERSEDED — see addendum]`;
  bibliography 22 entries, **all cited, no dangling \cite keys** (script-checked); "0.69%" and
  "sub-0.5%" and "third decimal" absent; Q4 scoped as mandated.
- **M19 PASS.** `reviews/defense_r1_answers.md` `## Errata` appended (not inline-rewritten),
  items (i),(ii),(iii) present; (i) arithmetic self-consistent (t(505)=9.0, t(510)=8.0,
  514<518); (iii) — the committed CSV's ν parses to the same full-precision double family
  (0.35018743713998357 at `0ce925b`), i.e. the …357 variant, not …583.

## C. Retractions R1–R13 — all present/diff-visible vs `0ce925b` (226-line main.tex diff)

| R # | status | evidence |
|---|---|---|
| R1 | PASS | §7-Q2 mechanism = generic destroy-repair over the μ-valley; combined-arm citation (0.8755, +117%) recomputed |
| R2 | PASS | "+42% … missed value" withdrawn→search-signal reading; dispersion decomposition numbers recompute (±0.014→±0.001 = 0.0144/0.0010) |
| R3 | PASS | n=100 CIs + independence footnote + effectively-single-day scope (all recomputed) |
| R4 | PASS | 8-of-12 + SD column + error bars + named three noise/weak/tie cells + no-strict-loss (all recomputed) |
| R5 | PASS | 9.8M sentence absent; three committed cross-checks cited |
| R6 | PASS | new Prop. 3 parenthetical as mandated (dummy pair + cycle-at-s + service-time shift) |
| R7 | PASS | four fields enumerated in SPEC §8 and paper §6; re-scoped correctly post-M1 |
| R8 | PASS | SPEC §7 certification-semantics + exit-code table; paper §4.6 request-side pinning sentence; semantics live-verified |
| R9 | PASS | named-instance qualifier in §4.4, §7-Q1, `tab:exact` caption; probe reproducible |
| R10 | PASS | paired coin-flip-zero-mean statement; stats columns persisted; panel regenerates from CSV |
| R11 | PASS | scoped contribution; upgraded to exercised via S5 with the F8 paragraph |
| R12 | PASS | table caption + three-point guarantee + sign argument + step-function plateau (one witness defect — B2) |
| R13 | PASS | all four miscellany patches verified (RUN_NOTES, μ phrasing, 10⁻³, 22/22 cited, satisfaction scope) |

## D. Bounded experiments/tests E1–E10

E1✓ E2✓ E3✓ (suite, transcripts, fixtures — reran). E4✓ (rr_*.json + REV2_DETERMINISM.md;
adoption equality verified cell-by-cell this session). E5✓ (CSV, paired restatement recomputed).
E6✓ (arm spec + numbers recomputed). E7✓ (arm + closure recomputed). E8✓ (4 documented + 2
live row audits). E9✓ (asserting probe + bounded live re-run + full log). E10✓ (globbing test,
green).

## E. SHOULD items

S2 **done and verified**: `e1_day2.csv` 120 rows, 100% pinned pass; all 30 exact optima use day 2
(day2_visits>0 on 30/30) and both days (30/30); ALNS gap mean 0.00%, worst 0.03%; seeds 101–110
disjoint; `tab:day2` generated. S5 done (above). S1/S4 not implemented (accepted fallbacks,
directive-permitted). S3 deferred (allowed). S6 partial per response: dead code
`routes_from_plan_json` deleted (verified absent), SPEC §7 documents one-direction matrix
fallback + elapsed-minutes charging.

## F. Part-6 gate evidence

1. Suite green (24/24 under `-W error::ResourceWarning`) ✓ — reran this session.
2. REV2_DETERMINISM.md ✓ — 1,632 rows; 40 moved ALNS rows enumerated with mechanism; adoption
   equality independently re-verified (315/315 changed cells match rerun values in committed CSVs).
3. CSVs ✓ — e5 operator columns, E6/E7 arms, manifests with per-row pins, four retraction-affected
   tables regenerate byte-identical from CSVs; every spot-checked displayed number recomputes
   (q3 panel 10/10 rows, q1 tab:exact 8/8 cells incl. walls/perm-nodes/gaps, q2 comments 12/12,
   q4 π values; n7 −2.6e-16 negative-gap blips are 1-ULP noise, benign).
4. Checker ✓ — both forgery tests in suite + live CLI probe of TRUST/exit-2 semantics;
   SPEC §7 text matches implementation; relative OBJ tolerance implemented.
5. Provenance ✓ — 12/12 byte-identity re-ran live; 367-hotel header truthful; base osm_id pin;
   NOTICE present.
6. Paper ✓/defects — R1–R13 diff-visible; aggregates rebuilt; latexmk clean (0 overfull,
   0 undefined, 18 pages, byte-identical PDF); but see B1–B3.
7. Records ✓ — RUN_NOTES marker; errata appended; response maps items to commits (all commits
   `1e97906…1dfd4b5` exist and match claims).
8. Freeze ✓ — clean tree at `1dfd4b5`; response committed.

## G. Blockers (must fix before the fresh 3-judge cycle)

**B1 (moderate — factual contradiction with own evidence doc).** `paper/main.tex` §6 (~l.561):
*"a full-grid 1e-9 re-verification over all 1,632 CSV rows found no non-timing cell moved
(experiments/out/REV2_DETERMINISM.md)"*. The cited document says the opposite for the baseline
comparison: **"Expectation was zero moved cells. Not met: 40 of 1,632 rows moved"** (its §2/§3),
with full enumeration and downstream re-derivation. The determinism property that *is* true
(current code reproduces the committed CSVs at 1e-9; byte-reproducibility after excluding the 4
timing fields) is real and proven (rerun-vs-adopted equality, 315/315). A fresh J2 reading the
sentence then the doc will flag this as a concealed drift. **Fix (one sentence):** state both
facts — "…re-verification reproduces all 1,632 committed rows at 1e-9; the post-fix drift vs the
frozen round-1 baseline was 40 ALNS rows, all enumerated with downstream re-derivation in
REV2_DETERMINISM.md."

**B2 (minor, one token — defective counterexample witness re-introduced in the paper).**
`paper/main.tex` §4.5 (~l.483): the 3-set prefix-lock counterexample prints
`A={1,2,3}, B={1,2,4}, C={1,3,4}` at `D_min=0.75` and claims "a diverse pair (B,C) can exist".
Jaccard distance Δ(B,C) = 1 − 2/4 = **0.5 < 0.75**: as printed no diverse pair exists at all,
so the witness fails. This is precisely the defect the artifact's own M19 erratum (ii) repairs
in the answers file (repaired C = {1,3,5}: Δ(B,C) = 1−1/5 = 0.8 ≥ 0.75 while Δ(A,B)=Δ(A,C)=0.5).
The revision corrected the review document but re-introduced the defective numbers into the
gated paper. **Fix:** `{1,3,4}` → `{1,3,5}` (verified arithmetic).

**B3 (minor, one number — range inconsistent with own scoping).** §7-Q2: "ALNS improves over
both baselines significantly on 8 of 12 pilot cells — vs. greedy by +3.8% to +133.5% in L1".
Recomputed from `e2_pilot.csv`: over the 8 significant cells the range is **+14.0% to +133.5%**
(min `n60_d1_p2`); over all 12 cells it is **+0.0% to +133.5%** (the exact-tie cell). The
printed +3.8% belongs to `n40_d1_p4`, the within-seed-noise cell the same sentence excludes
(z=0.76). **Fix:** pick one reading and its number ("+14.0% to +133.5%" for the significant 8,
or re-anchor the range over the grid with +0.0%).

## H. Minors / nits (fix advised; not gate-blocking alone)

- **N1.** §7-Q2 `n20_d2_p2` clause: "all three methods return the identical plan (ALNS on each of
  its 30 seeds)". CSV shows identical L1/money/μ/ν but `travel_minutes` 69.0041 (ALNS) vs
  69.1541 (greedy/local) — a 0.15-min difference, so plans/schedules are **not** observed
  identical. "Identical objective" is supported; "identical plan" is not. (Present already at
  `0ce925b` values; not a moved-row artifact.)
- **N2.** `defense_r1_revision_response.md` M7 body cites the stale probe numbers
  "ν SD ±0.010→±0.001"; the response's own final section, commit `c6f73c2`, and the paper use
  the correct re-derived ±0.014→±0.001 (CSV: 0.0144/0.0010). Also its E5 expectation "identical
  at 4 decimals" is honestly flagged as not met — good.
- **N3.** Response SHOULD/table states "`routes_from_plan_json` left in place (public API)" while
  the deviations row, commit `29e4fd3`, and the tree itself confirm it was deleted. Stale cell.
- **N4.** M19 erratum (ii)'s parenthetical computes the defective pair as "1 − 2/5 = 0.6"; the
  correct arithmetic for the printed defective sets is 1 − 2/4 = 0.5 (∪ has 4 elements).
  Conclusion (defective) unchanged; the erratum contains its own slip.
- **N5.** Response "Final freeze … = 3e2187e" is a forward reference; the actual freeze commit is
  HEAD `1dfd4b5` (which contains the finalized response). Cosmetic but worth amending at next
  touch.
- **N6.** Erratum (iii)'s "…357" suffix appears in the baseline's 17-digit repr
  (0.35018743713998357); the current committed CSV stores the 16-digit round-trip
  (…13935-family, same double). Statement is correct at float level; a reader grepping the CSV
  literally for "357" won't find it — one clarifying parenthetical would help.
- **N7 (pre-existing, disclose-not-fix).** `tab:wlt` worst loss is 5.90% for all three methods
  (same n10 instance, verified) — fine, just noting my independent check agrees.

## I. What was verified vs trusted

- **Independently recomputed from CSVs/code:** every displayed number listed in B/C/D (WLT CIs,
  z-classifications, paired E5 stats, E6/E7 arms, fairness/sweep panels, diversity π values,
  exact-table walls/nodes/gaps, day2 and f8 CSV claims, wall-time sentence, gap ranges).
- **Re-executed live (bounded):** 24-test suite, checker CLI forgery/pin semantics, byte-identity
  gate, enumeration tool, slack probe (subset), 2 × `--row` audits, aggregate regeneration
  (byte-identical), latexmk (clean, 18 pp, byte-identical PDF).
- **Taken from committed transcripts (not re-run; plausibility-checked):** full-grid reverify
  walls (~2.3 h total), full slack probe (~5.8 min, but partially re-run live), determinism
  pre/post logs (post-fix PASS independently re-confirmed by the green suite, which contains the
  same test).

## Supervisor disposition

The revision lands M1–M19 and E1–E10 with a genuinely auditable evidence pack: pins are real and
live-verified, the determinism story is honest about its 40 moved rows with complete enumeration
and CSV/rerun equality, provenance byte-identity is machine-gated, and every sampled displayed
number recomputes from committed CSVs. However, B1–B3 are factual text defects in the gated paper
itself — one contradicts the artifact's own determinism document, one re-introduces an
already-errata'd defective witness, one miscounts a range against its own sentence scope. In a
cycle whose entire premise is numeric trustworthiness, these are cheap one-line fixes that must
land before exposing the artifact to a fresh three-judge panel. Everything else passes strict
re-verification.

Required to re-gate (estimated <1 h, no recomputation):
1. B1: rewrite the §6 sentence to state the 40-row drift + reproducibility of committed CSVs.
2. B2: `C={1,3,4}` → `C={1,3,5}` in §4.5.
3. B3: correct the Q2 improvement range (+14.0%/+133.5% for the significant 8, or re-anchor).
4. Optional: N1–N6 touch-ups in the same commit; rerun aggregate+latexmk; note the delta in the
   revision response.

GATE: REVISE
