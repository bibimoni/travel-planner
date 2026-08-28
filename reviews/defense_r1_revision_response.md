# Defense Round-1 Revision — Response and Evidence Map

**Artifact:** production tree of this repository at the revision freeze commit (see final line).
**Directive:** `reviews/supervisor_defense_r1_revision.md` (M1–M19, R1–R13, E1–E10, Part-6 gate).
**Base for all diffs:** defense-frozen commit `0ce925b`.
**Baseline CSVs for re-verification:** the committed CSVs at `0ce925b` (identical at `31b53f6`/`2e5a6c5`).

Every number displayed in paper/SPEC/notes is recomputed from a committed CSV by the quoted
command or generated file. All experiments were run with the independent checker invoked with
request-side pins; per-row pins are persisted in `experiments/out/manifest_*.json`.

## Commit series (oldest to newest)

| commit | scope |
|---|---|
| `1e97906` | M1/M2/M3 code + E1/E2/E3/E10 tests + F8 fixtures + determinism pre/post transcripts |
| `c65c7e3` | M4 provenance hygiene + NOTICE + byte-identity verifier + its 12/12 log |
| `d5a1d50` | driver: pins + manifests; E5 stats/E6 arm; E7; S2/S5 phases; aggregate (M15/M16/M10/M12) |
| `f5f1ed6` | SPEC/paper text (M8–M13, M17–M18, R-items), RUN_NOTES marker, M19 errata, S5 data (44/44), S2 data (120 rows) |
| `c2fe354` | aggregate driver edits (WLT n=100, SD column, error bars, U-bounds, q3 panel) |
| `ad5709f` | evidence logs: determinism transcripts, slack probe, full-grid reverify reports |
| `<final>` | canonical e2/e3 CSVs adopted post-M1 drift enumeration; aggregates rebuilt; LaTeX clean |

(Exact final hash and all walls: see the final section.)

## MUST items M1–M19

### M1 — hash-order nondeterminism (D1) FIXED
- **Code:** `spip/evaluate.py` — the `V_h` accumulation now iterates `for pid in sorted(visited):`
  (commit `1e97906`; diff vs `0ce925b` is the single renamed loop).
- **Test (E1):** `tests/test_smoke_lead.py::TestHashOrderDeterminism` — 2 instances × 2 methods
  (exact on `small_n6_d1_p2_s1` and `small_n10_d1_p2_s3`; alns on `pilot_hoankiem_n20_d1_p4` seed 10
  and smoke seed 42), each solved in 3 fresh subprocesses with `PYTHONHASHSEED` removed, byte-compared
  after stripping only the declared timing fields.
  - pre-fix transcript (FAIL, 3 distinct outputs): `experiments/out/rev2_logs/determinism_prefix_test.log`
  - post-fix transcript (PASS): `experiments/out/rev2_logs/determinism_postfix_test.log`
- **Full-grid 1e-9 re-verification (E4):** `experiments/reverify_full_grid.py --full-phase {e1,e2,e3,e4,e5}`
  against the frozen baseline CSVs; reports `experiments/out/rev2_logs/rr_{e1,e2,e3,e4,e5}.json`;
  committed statement incl. enumeration of every moved cell: `experiments/out/REV2_DETERMINISM.md`.
  Summary: e1 800/800 keys 0 changed; e4 28/28 0 changed; e2 384/384, 4 rows moved; e3 360/360,
  31 rows moved; e5 60 baseline keys, 5 rows moved (+5 new E6 arm rows). Mechanism and downstream
  re-derivation: REV2_DETERMINISM.md §3; all downstream tables/figures regenerated from the new CSVs.

### M2 — checker F8 crash FIXED
- **Code:** `spip/checker.py` — `inc = set()` (+ sorted iteration for deterministic verdict text).
- **Tests/fixtures (E3):** `tests/fixtures/f8_feasible.json` (6 POIs, q1/q2 mandatory, q5↔q6
  incompatible), `tests/fixtures/f8_infeasible.json` (q1,q2 mandatory AND mutually incompatible);
  `tests/test_smoke_lead.py::TestF8Fixtures` — 5 tests: evaluator enforces F8 (mandatory missing,
  incompatible both-visited); exact+checker pass on the feasible fixture under pins; planted F8
  violations are caught (incompatible pair AND missing mandatory); certified-infeasible path.
- **Suite:** 24 tests green under `-W error::ResourceWarning`.

### M3 — checker trust boundary FIXED
- **CLI:** `python3 -m spip.check` gains `--expect-lambda-day/--expect-lambda-member/
  --expect-min-diversity/--expect-complete`; metadata becomes advisory; mismatch = `TRUST`
  violation. `plans: []` + `status: infeasible` passes only with `metadata.complete == true`
  (else exit 2). OBJ tolerance relative: `1e-9 * max(1, |recomputed|)` (scalars and per-member V).
- **Driver:** every `run_all.run_one` / arm helper audits via `_pinned_check`; pins recorded per
  row in the phase manifests (`experiments/out/manifest_*.json`, key `checker_pins`).
- **Tests (E2):** `TestCheckerTrustBoundary` — (i) triplicated plans with metadata floor edited to
  0.0 are accepted by advisory metadata alone (documents the old trust model) but FAIL (exit 1, F9)
  under `--expect-min-diversity 0.4`; (ii) `plans: []` + `status: infeasible` on the feasible smoke
  instance exits 2; (iii) pin mismatch on λ exits 1; correct pins pass.
- **SPEC:** §7 certification-semantics paragraph + exit-code table (0/1/2) added.
- **Evidence:** forgery tests in suite; reverify reports show pins on every row and 100% pass
  (`rr_e2.json: checker_pins 384, all pass`; e3 360/360; e5 65/65; e1 800/800).

### M4 — snapshot/provenance hygiene, 12/12 byte-identity proven
- **Code/data:** `data/snapshot.py` now persists ALL 367 named hotels sorted by `(osm_type, osm_id)`
  and the header is truthful (`named_hotels == len(hotels)`; `pois` array byte-identical);
  `tools/build_instances.py` selects the base by pinned `BASE_OSM_ID = 335641430` (never
  `hotels[0]`; `--base-osm-id` arg defaults to the pin).
- **Text:** `data/PROVENANCE.md` — corrected snapshot content line + explicit pin section;
  top-level `NOTICE` aggregates the ODbL attribution for the derived dataset.
- **Evidence:** `tools/verify_pilot_byte_identity.py` run log `experiments/out/rev2_logs/m4_byte_identity.log`:
  12/12 pilot instances sha256-identical to the committed files; base `base_335641430` everywhere;
  snapshot pois unchanged. Instance bytes are frozen, so the truncation/base rule is disclosed in
  PROVENANCE/snapshot header/builder rather than by editing instance provenance fields.

### M5 — E5 operator statistics persisted + paired restatement
- **Rerun:** `phase_e5` persists `used_destroy/weights_destroy/used_repair/weights_repair`,
  `iterations`, per-arm `lambda_day/lambda_member` into `experiments/out/e5_operator.csv`
  (65 rows: 30 full + 30 no-day-destroy + 5 combined arm). 65/65 pinned checker pass.
- **Diff statement:** in REV2_DETERMINISM.md §4. Committed-cell identity at 4 decimals does NOT
  hold for 5 of the 60 baseline-keyed rows (post-M1 trajectory flips; enumerated). New committed
  means: full 0.8347 vs ablated 0.8434; paired Δ mean −0.0087, SD 0.1729, min −0.359, max +0.354;
  ablated wins 14/30, 4 ties; worst-day firing share 12.8–18.9% per run (persisted stats).
- **Text:** §7-Q3 operator paragraph rewritten to the paired coin-flip-zero-mean statement; the
  pooled-mean difference, `μ 0.1509→0.1547`, `ν 0.3361→0.3403`, and firing share are cited from
  the CSV; the "sub-0.5%" misstatement removed (M18). Aggregate panel (`q3_fairness.tex`) regenerates
  the same numbers from the CSV.

### M6 — combined worst-day ablation committed
- **Arm:** `E5_ARMS["no-worst-day-machinery"]` = (λ_D = 0, λ_H = 1, ops = (random, worst, related)),
  5 seeds, pinned audits — rows in `e5_operator.csv` (variant column); mean L1 0.8755, SD 0.0043,
  min 0.8700, max 0.8816 (was probe-estimated 0.8753 — the committed number governs).
- **Text:** §7-Q2 mechanism sentence retracted and replaced with the generic destroy-repair
  mechanism + combined-ablation sentence citing Table `tab:fairness` (lower panel).

### M7 — λ_H=0 compute control committed
- **Arm:** `phase_e7` → `experiments/out/e7_compute_control.csv` (5 rows, seeds 0–4, 10,000
  iterations, λ_H = 0, λ_D = 0.5 on `n40_d2_p2`), 5/5 pinned checker pass. Per-seed utilitarian
  0.3173→0.3943 / 0.3012→0.4244 / 0.2878→0.3233 / 0.3369→0.3966 / 0.3133→0.3761.
- **Text:** the "+42% recovers genuinely missed value" sentence is replaced by the
  gradient-as-search-signal statement with the dispersion decomposition (ν SD ±0.014→±0.001;
  utilitarian SD 0.0301 at λ_H=0 vs 0.0022 at λ_H=4; compute-alone closure recomputed from the
  committed CSVs — see final numbers section).

### M8 — canonical-exactness non-vacuity named on the grid
- **Text:** §4.4 scope paragraph + §7-Q1 name the 8 instances
  (`small_n10_{d1,d2}_p2_s{6,7,8,9}`, worst slack−UB margin −0.397 h); the n=10 cells' gaps are
  stated as canonical-class gaps. `tab:exact` caption carries the qualifier.
- **Tool (E9):** `tools/slack_certificate_probe.py` reproduces exactly the 16 failing
  (instance, day, member) triples on exactly the 8 named instances and asserts against the
  documented list; transcript `experiments/out/rev2_logs/slack_probe.log`.

### M9 — hardness parenthetical replaced + SPEC pin
- **Paper:** Prop. 3 parenthetical replaced by the Hamiltonian-cycle-at-s argument with the
  co-located-dummy and dummy-service-time clauses (no un-arithmetized 2n−3→2n−1 figure).
- **SPEC:** §1 schema comment pins `lodging_cost h_b ≥ 0` (zero explicitly allowed).

### M10 — enumeration accounting
- **Paper:** Prop. 2 restated with both counters — (a) leaf evaluations with the D=1 identity
  `⌊e·n!⌋` (incl. the n=1 direct-evaluation clause, e−2<1) and the D=2 closed form
  `n·n!·S_n + 1` with the error term; (b) the measured cache-cold prefix-expansion unit with
  `U₁(n) = Σ_m C(n,m)e(m)` (5232/37072/297600/26812160) and `U₂ = 2·U₁`. The §7-Q1 sentence
  "grows as predicted" is replaced by the unit-correct statement incl. the exact 2.0000×
  ratio mechanism; `tab:exact` gained the `U_D(n)` bound column.
- **Tool (M10 evidence):** `tools/enumeration_accounting.py` prints the four U₁ cells, measured
  means vs bounds, both leaf closed forms, and asserts the exact 2.0000× ratio on all 100 pairs
  (transcript embedded below in the final section).

### M11 — exactness-scope money hypothesis
- **Text:** §4.4 scope paragraph states leaf recombination assumes money route-independent,
  satisfied on every executed instance (`cost_per_km = 0`), general corner out of scope;
  SPEC §6 exact bullet mirrors it.
- **Test (E10):** `TestCostPerKmZero` asserts `cost_per_km == 0` for the used mode across all
  212+ executed instance files (12 pilot + 200 small + 30 day-2 + f8 family + fixtures + smoke).

### M12 — sequential-diversity qualifiers
- **Driver:** `tab:diversity` caption states ALNS rows upper-bound true slot-conditional cost;
  satisfaction scoped to tested cells/seeds.
- **Paper:** §4.5 gains the three-point guarantee (pairwise floor-feasible by construction;
  per-slot exact conditional optimum on the emitted prefix; π¹ unconstrained-optimal; explicit
  no-global-gap claim with the repaired 3-set counterexample and the upper-bound sign argument)
  and the step-function plateau characterization (breakpoints = order statistics of the
  near-optimal family's min-distances); §7-Q4 updated ("within 10⁻³", upper-bound qualifier).

### M13 — 9.8M brute-force sentence retracted
- **Paper:** §7-Q1 now rests on (i) the 4-POI single-member brute-force fixture in the test suite
  (committed, machine-tested), (ii) the per-instance node accounting vs the closed forms with the
  exact 2.0000× regularity, and (iii) checker independence. The replay-not-in-repo sentence is gone.

### M14 — byte-reproducibility scope + durable per-row audit
- **Text:** SPEC §8 and paper §6 enumerate exactly the four non-reproducible fields (CSV `wall_s`;
  JSON `metadata.timestamp_utc`, `metadata.wall_time_s`, `per_plan_stats[].wall_time_s`).
- **Tooling:** `experiments/reverify_full_grid.py --row INST,METHOD,SEED` re-derives one CSV row,
  re-checks at pins, diffs every non-timing column (float ≤1e-9; list cells elementwise).
- **Evidence (E8):** `experiments/out/REV2_ROW_AUDIT.md` — the three TRANSIENT_REPAIR rows
  (n20_d1_p4 s10; n20_d2_p2 s18, s29) and the worst-loss row (n10_d1_p2 s9 alns) all exit 0 with
  1e-9 float equality.
- **Erratum:** folded into the answers-file errata (item iii): committed CSV ν is the `…357`
  variant; the `…583` transcript was a /tmp leftover.

### M15 — W/L/T at honest n = 100 + multi-day scope sentence
- **Aggregate:** `tab:wlt` recomputed pairing d1/d2 rows per generator draw (n = 100):
  ALNS 99/100 [94.55%, 99.82%]; greedy/local 98/100 [93.00%, 99.45%]; per-row counts (200) kept as
  flagged footnote ([94.97, 99.22] / [97.22, 99.91]); day-2 degeneracy disclosed with the
  CSV-computed figures (exact L1/visits/μ identical on 100/100 draws; ALNS identical L1 on 99).
- **Text:** §7-Q1 scope sentence + pointer to the S2 family (`tab:day2`).

### M16 — Q2 dispersion + restated dominance
- **Tables/figures:** `tab:scaling` gained the ALNS SD column; `fig_scaling` gained 30-seed error
  bars; per-cell z/tie/loss diagnostics are emitted as comments into `q2_scaling.tex`.
- **Text:** the "dominates both baselines on 11 of 12 cells" claim replaced by: significant
  (z ≥ 2) on 8 of 12, named weak/noise/tie cells, and "no ALNS seed ever strictly loses to greedy
  (worst per-seed outcome 0.000000 across 360 runs)" — all recomputed from the post-M1
  `e2_pilot.csv` (final values in the numbers section).

### M17 — F8 contribution scoping (+ S5 upgrade landed)
- Contribution bullet + TOP-ST-MIN motivation sentence scoped; upgraded from "not empirically
  exercised" to empirically exercised via the S5 family (new §7 F8 instrumentation paragraph).

### M18 — C7/RUN_NOTES/bib patches
- `experiments/out/RUN_NOTES.md`: "[SUPERSEDED — see addendum]" prepended to anomaly 1.
- Paper: μ difference stated honestly; "third decimal" → "within 10⁻³"; Q4 satisfaction scoped
  ("tested cells and seeds: 1 small + 5 pilot per D_min"); bibliography trimmed of the 6 uncited
  entries (`chao1996top`, `souffriau2013mctop`, `ttp2017`, `verbeeck2017tdop`, `ortools2024cpsat`,
  `ford2021patent`) — 22 entries remain, all cited (checked by script).

### M19 — answers-record errata
- `reviews/defense_r1_answers.md` `## Errata` appended: (i) Q1 counterexample recomputed under
  rev-2 speed integration (`t(505)=9.0`, `t(510)=8.0`, arrivals 514 < 518; conclusion unchanged);
  (ii) Q6.2 counterexample repaired to `C = {1,3,5}` (Δ(B,C) = 0.8); (iii) Q2(b) transcript slip
  (committed CSV carries `…357`).

## Retraction/reframe map R1–R13 (all diff-visible vs `0ce925b` in `paper/main.tex`)

| # | where | what changed |
|---|---|---|
| R1 | §7-Q2 | mechanism sentence replaced: generic destroy-repair crossing the μ-valley; combined arm row cited from `e5_operator.csv` (mean 0.8755, +117% over greedy) |
| R2 | §7-Q3 | "+42% recovers genuinely missed value" withdrawn → gradient-as-search-signal + 5×-compute control (e7) and dispersion decomposition |
| R3 | `tab:wlt` + §7-Q1 | n = 100 CIs + independence footnote + effectively-single-day scope sentence |
| R4 | §7-Q2 + `tab:scaling`/`fig:scaling` | 8-of-12 significance with SDs, named noise/weak/tie cells, no-strict-loss; dominance sentence replaced |
| R5 | §7-Q1 | 9.8M-eval sentence retracted; three committed cross-checks cited |
| R6 | Prop. 3 | parenthetical replaced (Hamiltonian-cycle-at-s + dummy service time clause) |
| R7 | SPEC §8, paper §6 | four timing fields enumerated; byte-reproducibility claim re-scoped |
| R8 | SPEC §7, §4.6 checker | certification semantics + request-side pins + exit-2 gate |
| R9 | §4.4, §7-Q1, `tab:exact` caption | named-instance canonical-class qualifier (8/100) |
| R10 | §7-Q3 + `q3_fairness.tex` panel | paired coin-flip-zero-mean statement; operator stats columns persisted |
| R11 | contributions, §2 | scoped to implemented+checked; upgraded by S5 to empirically exercised (`e_f8.csv`, §7 F8 paragraph) |
| R12 | §4.5, §7-Q4, `tab:diversity` caption | upper-bound qualifier + three-point guarantee + step-function plateau derivation |
| R13 | §7-Q3/Q4, `references.bib`, RUN_NOTES | 0.69%-class misstatement fixed (paired numbers now from CSV), 10⁻³, scoped satisfaction, 6 uncited entries trimmed, superseded marker |

## Bounded experiments/tests E1–E10

| ID | status | where | size/result |
|---|---|---|---|
| E1 | done | TestHashOrderDeterminism + rev2_logs/determinism_{pre,post}fix_test.log | pre-fix FAIL (3 distinct outputs), post-fix PASS |
| E2 | done | TestCheckerTrustBoundary | both forgeries nonzero under pins |
| E3 | done | tests/fixtures/f8_*.json + TestF8Fixtures | evaluator/exact/checker all exercised; both fixtures |
| E4 | done | reverify_full_grid.py --full-phase + rr_*.json + REV2_DETERMINISM.md | ALL 1,632 baseline-keyed rows rerun, pins 100% pass |
| E5 | done | e5_operator.csv (65 rows) + diff note | stats persisted; 5 moved rows enumerated |
| E6 | done | e5_operator.csv no-worst-day-machinery rows | 5 seeds, mean 0.8755 (+117% over greedy) |
| E7 | done | e7_compute_control.csv | 5 seeds, 10,000 iters, 5/5 pass |
| E8 | done | experiments/out/REV2_ROW_AUDIT.md | 4/4 rows exit 0, 1e-9 equality |
| E9 | done | tools/slack_certificate_probe.py + slack_probe.log | 16 triples on exactly the 8 named instances |
| E10 | done | TestCostPerKmZero | all executed instances cost_per_km == 0 |

## SHOULD items
- **S1** (departure-delay refinement in the exact enumerator): NOT implemented — the named-instance
  qualifier (M8) is the accepted fallback; S1 is a real enumerator extension and not a bounded patch.
- **S2** (day-2-binding family): DONE — `gen_small(..., day2_binding=True)`, 30 instances
  (n ∈ {6,8,10}, d2, seeds 101–110, disjoint budget), `experiments/out/e1_day2.csv` (120 rows,
  100% pinned checker; exact optima use day 2 in 30/30 and BOTH days in all of them; ALNS mean gap
  0.00% per cell, worst 0.03%); `tab:day2` generated.
- **S3** (extra E5 arms): deferred to extended version (allowed by the directive).
- **S4** (commit 9.8M brute-force replay): NOT implemented — retraction (R5) is the baseline route.
- **S5** (F8 family): DONE — `experiments/gen_f8.py`, 24 instances (4 cells × 5 seeds +
  4 contradiction), `experiments/out/e_f8.csv` 44/44 pinned checker pass: 20 exact + 20 ALNS rows
  on feasible instances (mandatory coverage everywhere, incl. envelope-edge n10 d2 ≤ 0.51 s), and 4
  certified-infeasible contradiction rows; M17 upgraded to "implemented, checked, and empirically
  exercised" (paper §7 F8 instrumentation paragraph). Side effect: a genuine solver-contract defect
  found and fixed (heuristics could emit F8-violating plans labeled "ok"; now pending-mandatory
  search semantics + strict final evaluation + `no_feasible_plan_found`; regression-tested).
- **S6** (checker asymmetry cleanup): partial — deterministic verdict ordering (sorted) added;
  `routes_from_plan_json` deleted (dead code; commit `29e4fd3`);

(the final-figures section with re-derived numbers, walls, and test totals follows below)

## Final numbers, counts, walls (all recomputed from committed CSVs at the freeze commit)

Enumeration accounting transcript (M10 evidence), `python3 tools/enumeration_accounting.py`:

```
n | U1(n) (perm-node worst case) | floor(e*n!) D1 | leaf | n*n!*S_n+1 D2 | leaf
 6 |       5232 |         1957 = 1957 |   11743.0000 = 11743.0
 7 |      37072 |        13700 = 13700 |   95901.0000 = 95901.0
 8 |     297600 |       109601 = 109601 |  876809.0000 = 876809.0000000001
10 |   26812160 |      9864101 = 9864101 | 98641011.0000 = 98641011.0

measured perm-node cell means vs U1/U2 bounds:
  n=6 D=1: mean    3570.9  max      5232  bound U1 = 5232
  n=6 D=2: mean    7141.7  max     10464  bound U2 = 10464
  n=7 D=1: mean   24605.3  max     37072  bound U1 = 37072
  n=7 D=2: mean   49210.6  max     74144  bound U2 = 74144
  n=8 D=1: mean  185767.6  max    297600  bound U1 = 297600
  n=8 D=2: mean  371535.1  max    595200  bound U2 = 595200
  n=10 D=1: mean 7643722.5  max  24082284  bound U1 = 26812160
  n=10 D=2: mean 15287445.0  max  48164568  bound U2 = 53624320
d2/d1 perm-node ratio per instance pair: min 2.0000 max 2.0000 over 100 pairs
U1 cells and the exact 2.0000x ratio reproduce -- OK
```

Slack probe (M8/E9), `python3 tools/slack_certificate_probe.py`: 600 (plan,day,member) triples;
16 failing triples on exactly `small_n10_{d1,d2}_p2_s{6,7,8,9}`; min slack−UB margin −0.396591 h
(`small_n10_d1_p2_s6`, day 1, h1); script asserts equality with the documented list (exit 0).

Rows and audits at freeze:

| CSV | rows | checker (pinned) | note |
|---|---|---|---|
| e1_exact.csv | 800 | 800/800 (reverify) | unchanged vs baseline (0 moved cells) |
| e2_pilot.csv | 384 | 384/384 | adopted post-M1 rerun; 4 moved rows enumerated |
| e3_fairness.csv | 360 | 360/360 | adopted post-M1 rerun; 31 moved rows enumerated |
| e4_diversity.csv | 28 | 28/28 (reverify) | unchanged (0 moved cells) |
| e5_operator.csv | 65 | 65/65 | new schema: operator stats + λ columns + E6 arm |
| e7_compute_control.csv | 5 | 5/5 | λ_H=0 ×10⁴-iter control |
| e1_day2.csv | 120 | 120/120 | S2 family |
| e_f8.csv | 44 | 44/44 | S5 family (incl. 4 certified-infeasible) |

Tests: 24 tests, all green under `python3 -W error::ResourceWarning -m unittest discover -s tests -t .`
(14 pre-revision + TestHashOrderDeterminism + TestF8Fixtures×5 + TestCheckerTrustBoundary×3 +
checker's TestCheckerViolations retained + TestCostPerKmZero + others).

Experiment walls (this machine; several phases ran concurrently):
canonical adoption reruns e2 = 3008.0 s, e3 = 3660.5 s (manifests), e5 = 690.5 s, e7 = 160.8 s,
e1d2+f8 ≈ 19 s; reverify (E4) walls from log mtimes: e1+e4 = 9.0 min, e2 = 54.3 min,
e3 = 65.4 min, e5 = 10.5 min; slack probe ≈ 5.8 min; row audits ≈ 10–40 s each.
Paper: `latexmk` clean — 0 overfull, 0 undefined refs/citations, 18 pages.

Open deviations vs the directive, stated honestly:
- M1's E4 expectation was "zero changes"; observed 40 moved ALNS rows (of 1,632). Per the
  directive's fallback every moved cell is enumerated (REV2_DETERMINISM.md §3 + rr_*.json), the
  affected CSVs were re-committed from canonical post-fix reruns, and every downstream
  table/figure/prose number was re-derived from the adopted CSVs. Mechanism documented.
- M5's expected "identical at 4 decimals" does not hold for the 5 moved E5 rows — stated in
  REV2_DETERMINISM.md §4 with the re-derived paired statistics (the mandated paper numbers were
  updated to the committed CSV values: Δ mean −0.0087 (not +0.0011), 14/30 wins (not 13), 4 ties
  (not 5), firing share 12.8–18.9% (not 14–18%); qualitative conclusion unchanged: coin flip,
  zero mean).
- M6 probe estimate 0.8753 vs committed 0.8755 (last-digit drift); paper cites the committed
  value.
- M4: instance bytes frozen ⇒ the truncation/base rule is disclosed in PROVENANCE.md + snapshot
  header + builder code (BASE_OSM_ID pin), not by adding provenance fields to the frozen
  instances (the alternative would have broken the hard byte-identity gate).
- S1, S4 not implemented (fallbacks accepted by the directive); S3 deferred to extended version;
  S6 done partially (dead code deleted, symmetry semantics documented; the one-direction matrix
  caveat is documented in SPEC §7).

Independent audit (companion "paper-audit", read-only vs base `0ce925b`): displayed numbers
recomputed from committed CSVs — PASS; retractions R1–R13 diff-visible — PASS 13/13; SPEC §7
semantics match `spip/checker.py` behavior (exit codes 0/1/2 verified on smoke output) — PASS;
paper diagnostics 0 overfull / 0 undefined / 18 pages — PASS. Two flagged stale prose numbers
were fixed in response (the Q2 wall-time sentence and the TOP-ST-MIN adjacent scoping clause;
commit `3e2187e`).

Freeze record (amended at the rereview-correction touch): the finalized response body landed at
pre-freeze HEAD `3e2187e`; the revision freeze commit was `1dfd4b5` (which contained this
response). A fresh strict rereview (`reviews/supervisor_defense_r1_rereview.md`) then found
blockers B1–B3 and nits N1–N6, all text-level; the present rereview-correction commit (parent:
`1dfd4b5`) lands exactly those fixes — its own hash is intentionally not self-referenced here
(`git log -1` shows it). Production tree frozen anew at that commit for the fresh three-judge
cycle.

## Fresh strict rereview (`reviews/supervisor_defense_r1_rereview.md`, HEAD `1dfd4b5`) — corrections

The rereview passed all M1–M19, R1–R13, E1–E10 and the Part-6 pack with independent
recomputation, but gated on three factual text defects plus advised nits. All landed here
(text-only; no CSV/code/experiment changes):

- **B1** — `paper/main.tex` §6: the sentence claiming the full-grid 1e-9 re-verification "found no
  non-timing cell moved" contradicted `REV2_DETERMINISM.md` (its own enumeration: 40 of 1,632
  baseline rows moved). Rewritten to state both facts: all 1,632 committed rows reproduce at 1e-9
  under the fixed code, and the post-fix drift vs the frozen round-1 baseline was 40 ALNS rows,
  fully enumerated with re-derivation.
- **B2** — §4.5 prefix-lock witness: defective `C = {1,3,4}` (Δ(B,C) = 0.5 < 0.75 — no diverse
  pair at all) re-introduced into the paper; corrected to the erratum'd `C = {1,3,5}`
  (Δ(B,C) = 0.8 ≥ 0.75; Δ(A,B) = Δ(A,C) = 0.5).
- **B3** — §7-Q2 range: "+3.8% to +133.5%" over the significant-8 claim was internally
  inconsistent (+3.8% belongs to an excluded within-noise cell). Now "+14.0% to +133.5%" over the
  8 significant cells, with the excluded cells' spans stated (+3.8%..+11.7%, tie +0.0%).
- **N1** — §7-Q2 `n20_d2_p2`: "identical plan" → identical primary objective `L_1` on every seed;
  `L_2` differs by 0.15 travel minutes, so schedule identity is no longer claimed.
- **N2** — this document's M7 body: stale probe ν SD ±0.010→±0.001 corrected to the CSV-derived
  ±0.014→±0.001.
- **N3** — this document's S6 row: stale "left in place" cell corrected; `routes_from_plan_json`
  was deleted (commit `29e4fd3`).
- **N4** — answers erratum (ii): its own parenthetical arithmetic corrected to `1 − 2/4 = 0.5`.
- **N5** — freeze-hash handling: the impossible self-reference replaced by an explicit parent/
  freeze description (see "Freeze record" above).
- **N6** — answers erratum (iii): digit-level clarification (17-digit vs shortest round-trip
  prints of adjacent doubles, 1 ULP) added.

Post-fix verification this session: 24/24 tests green (`-W error::ResourceWarning`);
`--phase aggregate` regenerated fragments byte-identical to committed (the corrections touch
`main.tex` prose only); `latexmk` clean (0 overfull, 0 undefined refs/citations, 18 pages).
