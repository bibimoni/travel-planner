# Defense Round 2 — Student Answers

**Commit defended:** `21d2809` (review payload `8d20bd0`; HEAD adds only the supervisor regate
record). Prepared by the student agent; **production tree untouched** while answering.
**Labels:** **REBUTTAL** = claim stands, with proof/rerunnable probe; **QUALIFICATION** = claim
stands with a narrowed scope, stated here; **CONCESSION / REVISION REQUIRED** = explanation cannot
cure; fix specified, applied only in revision.
**Evidence discipline:** every witness was reconstructed or re-executed by me this session in
`/tmp/j1` and `/tmp/j2` (commands quoted inline; rerunnable). CSV numbers recomputed from the
committed CSVs. Probe walls: multi-cell ablations ≈ 22 min (background), everything else seconds
to minutes. Suite re-verified at the freeze: 24/24 under `-W error::ResourceWarning`.
**Round-1 discipline kept:** cures demonstrated in `/tmp`, production frozen; the revision
column of each concession says exactly what lands.

---

## Judge 1 (Theory)

### Q1 — F7 prefix-prune soundness hole (negative-fatigue witness) — **CONCESSION / REVISION REQUIRED**

**Reproduction (my own run, this session).** I rebuilt the witness from the judge's parameters
(`/tmp/j1/negfat_trap.json`; D=1, N=1, G=500, lodging 10, horizon [480,1260], flat buckets,
`fatigue_per_min=0`, W=10; q1: win [480,720], dur 30, value 50, **fatigue +12**, mandatory;
q2: win [900,1100], dur 30, value 40, **fatigue −5**, mandatory; R=90):

```
production Evaluator.evaluate([(q1,q2)],[b])     → feasible=True (day-total F7: 12−5=7 ≤ 10)
python3 -m spip.solve --instance negfat_trap.json --method exact
                                                 → plans: [], status "infeasible", complete: true
python3 -m spip.check negfat_trap.json out_inf.json --expect-complete
                                                 → exit 0, certified_infeasible: true
python3 -m spip.check negfat_trap.json out_true.json   (hand-written (q1,q2) plan, canonical times)
                                                 → exit 0, zero violations
non-mandatory twin (mandatory:false both) exact  → q2-only plan, wrong certified optimum
```

(The judge's printed L1 2.25 / L2 10.4448 differ from my instance's 2.5 / 27.017 only through my
normalizer choice R=90 and cost weights; the *mechanism* — checker certifying both "no feasible
plan exists" and a feasible plan on one schema-legal instance — reproduces exactly.) **Conceded
in full.** Root cause, confirmed in code: `exact.py::_enumerate_day.rec` tests cumulative F7
(visits+travel) at every *prefix* and at the closing leg, while SPEC §4-F7 is a day-total
inequality and `evaluate.py`/`checker.py` implement the day total. Prefix pruning equals day-total
filtering iff all fatigue contributions are nonnegative — and neither SPEC §1 nor
`schema.py::instance_from_dict` pins or enforces that sign (everything else about F7, including the
census in R1-J1-Q1, is untouched: this is a domain-of-validity defect, not a scheduling defect).

**Chosen route — the judge's (a):** F7 remains the day-total constraint (as written in SPEC §4 and
implemented by evaluator/checker); the prefix prune stays, licensed by pinned nonnegativity:

1. SPEC §1 pins: `fatigue φ_hi ≥ 0` (per member), `fatigue_per_min ψ^m ≥ 0` per mode (joining the
   already-pinned `fee ≥ 0`, and the rev-2-pinned `h_b ≥ 0`), and pins `cost_per_km ≥ 0`.
2. `schema.py` loader enforcement: `InstanceError` on any negative φ/ψ/cost_per_km (the same place
   that already enforces bucket factors > 0, bucket tiling, R_h > 0 — the pattern is established).
3. A committed guard test in the style of `TestCostPerKmZero` scanning all executed instance
   trees (pilot 12 + small 200 + day-2 30 + f8 24 + fixtures + smoke = 269 files) for
   φ,ψ,cost_per_km,fee,h_b ≥ 0. **Verified this session:** min over all 269 files is
   φ = 0.0, ψ = 0.04, cost_per_km = 0.0, fee = 0.0, lodging = 10.0 — the defect class is vacuous
   on every executed/committed instance, so no reported number is affected.
4. The witness enters `tests/` as a regression fixture (exact must emit the (q1,q2) optimum after
   the loader-guard semantics are pinned it loads identically), incl. the certified-infeasible
   regression guard against prefix-overprune.

**Q1.2 — the complete prune-hypothesis list** (audited against `exact.py` line by line):

| prune site | hypothesis needed | status in artifact |
|---|---|---|
| `_enumerate_day` F7 prefix prune | φ_hi ≥ 0, ψ^m ≥ 0 | **conceded hole** → pinned+enforced (route (a)) |
| `_enumerate_day` money prune (`fees+travel_cost+lodging > G` before node increment) | arc costs ≥ 0 in-future ⇒ `cost_per_km ≥ 0` (dist ≥ 0 always); fees ≥ 0, h_b ≥ 0 | fee/h_b pinned, not loader-enforced; cost_per_km unpinned → **all three enforced at load** |
| `_enumerate_day` window/horizon prefix skips | F3/F4 are arrival-upper-bound inequalities; arrival monotone ⇒ extensions never cure | sound by monotonicity (no sign hypothesis) |
| `_assign_rec` full-lodging prune (`fees_so_far + lodging_total > G`) | future fees ≥ 0 (`fee ≥ 0`, pinned; → enforced), travel ≥ 0 (`cost_per_km ≥ 0` → enforced) | text → load-time after fix |
| `_assign_rec` static-eligibility / window-day / mandatory-forces-some-day prunes | none (static membership facts) | sound |
| leaf diversity-floor skips | none (floor consulted only at complete leaves; Jaccard non-anti-monotonicity hence irrelevant) | sound as implemented |

All are "pinned in SPEC §1 AND enforced at load AND vacuous-on-executed-grid (guarded by the new
test)" after the revision; until then the executed-grid vacuity is the complete factual picture.

*Failure direction note:* even in the hole, the error is one-sided (over-prune ⇒ at worst a
missed plan / false infeasibility claim, never a certified infeasible plan presented as
feasible — the checker contradicts the anchor only because the anchor's certificate was wrong,
not because feasibility was mis-audited).

### Q2 — What `certified_infeasible` certifies: self-declared marker — **QUALIFICATION (semantics stated precisely) + small CONCESSION (static witness for the contradiction family)**

**Reproduction confirmed** (`/tmp/j1`): forgery `{"plans": [], "metadata": {"status":
"infeasible", "complete": true}}` on the feasible smoke instance exits **0** with
`certified_infeasible: true`, also under `--expect-complete`. Conceded: the pin *requires* the
marker; it cannot audit it (re-enumeration would duplicate the solver inside the checker,
destroying the code-independence the checker is for).

**(1) The trust model, stated precisely (and now written down):** the checker certifies a
*document*, not a *computation*. `certified_infeasible` means: "this document is consistent with
the claim that a complete exact enumeration returned no feasible plan" — the `complete` flag is
a provenance marker about the producing solver run (only the exact method can set it; the driver
emits it from the enumerator's own stats; heuristics get exit 2). It is a certificate in exactly
the sense a signed journal-result table is: schema-checkable, not recomputation-checkable. Every
*feasible* plan is fully re-derived by the checker; the infeasibility *claim* is marker-trusted.
This is what SPEC §7 will say verbatim in revision (replacing the current "certified by an exact
enumeration" phrasing which reads one level stronger).

**(2) Contradiction family: static witness accepted (revision, bounded).** The four
`f8_contradiction` instances are statically witnessable: a mandatory place pair inside one
incompatibility edge. A ~10-line static check in the checker — mandatory set M, incompatibility
edges E: if ∃ p,q ∈ M with (p,q) ∈ E then instance is *provably* infeasible independent of any
marker — makes those four rows independently certifiable. The checker will emit
`statically_proven_infeasible: true` for that witness class and still require `complete:true` for
all other infeasibility claims.

**(3) Pin/marker disagreement:** today, `--expect-complete` + metadata complete=false ⇒ `TRUST`
violation exit 1 (verified live; correct and kept). `diversity_satisfied`/`status` are advisory
metadata only — made explicit in SPEC §7 revision text, and folded into the Q3 fix (see next).

### Q3 — Plan count K outside the certificate — **CONCESSION (bounded), fix demonstrated in /tmp**

**Reproduction confirmed:** exact `--k 3 --dmin 0.4` smoke output truncated to 2 plans → exit 0.
The `metadata.k` vs `len(plans)` arithmetic and `diversity_satisfied` are unverified today.

**Fix chosen (the honest one, matching the pin pattern):**
- Checker gains `--expect-k N` (request-side pin from the manifest, joining the existing four).
- Independent arithmetic check (not the pin): `len(plans) == metadata.k` is required whenever
  `metadata.diversity_satisfied == true`; underdelivery with `diversity_satisfied: false` passes
  *as a flagged shortfall* (never silent). Under a pin, `len(plans) < N` with
  `diversity_satisfied: true` is a violation; underdelivery must be flagged to pass.
- SPEC §6's "never silently under-delivers" then becomes checker-enforced rather than
  honored-by-convention.
- Driver: `_pinned_check` gains the k pin (one line; manifest records it per row).

/Q3.2: the F9 certificate is and remains **pairwise-among-emitted**; the `sat.` column reports
the request-coverage notion (N plans delivered). Revision text states both, distinctly.

### Q4 — travel_minutes semantics for delayed schedules — **REBUTTAL (mechanism explained, probe re-derived) + QUALIFICATION (one-line SPEC pin)**

**Firsthand re-derivation (my run, `/tmp/j1`):** smoke exact plan (day within flat buckets)
reports `travel_minutes = 40.8440411467124`; the whole day shifted +5 min passes F3/F4 but fails
OBJ with recomputed `45.844… ` — exactly the judge's figure. Confirmed.

**The definitional portfolio, made precise.** Evaluator: `travel_minutes = Σ legs t(τ)` at the
canonical departure times (*traversal*). Checker: `Σ (arrive − dep_prev)` from the reported
timestamps (*elapsed*). On a **canonical** plan they coincide identically, because canonical
emission sets `arrive = dep_prev + t(dep_prev)` for every leg (and day 1 departs each day's start
base at exactly `A_d`); waiting *before service* sits between `arrive` and `start` and enters
neither sum, and `depart = start + q` closes the chain. So the OBJ audit is exact on every
emitted artifact, and the two conventions are provably equal on the canonical class. (Direct
consequence the probes verify: waiting-*after*-arrival shifts pass the checker untouched.)

**Which convention, pinned.** L2's travel term is defined by what the solvers optimize and
report — canonical *traversal* minutes. The revision pins this in SPEC §5 (one line: `travel
minutes = Σ over arcs of t(...)` at the parsed schedule's leg departures, which for canonical
plans equals elapsed `arrive − dep_prev` per leg), aligns the checker to accumulate the same
quantity (it already computes each `t_min` for F3 bounds, so this is a one-accumulator change,
making the two implementations provably identical on **all** schedules, canonical or delayed),
and states in §4.4's caveat which convention the residual channel refers to: *traversal* under
bucket-skipping — genuine waiting never enters L2 under that convention. The judge's
waiting-at-origin probe is precisely the (previously implicit) edge the pin closes.

**Why no §7 artifact can exhibit the asymmetry:** every constructor (greedy, local, ALNS, exact)
emits canonical schedules only (`plan_to_json` takes times from the canonical replay), so the
audited pipeline never contains a delayed plan; the discrepancy class needs delay, which is
unreachable in all emitted artifacts. That sentence goes into SPEC §7/paper §4.6 with the pin.

### Q5 — What the enumeration accounting certifies — **QUALIFICATION (conceded clause) + REBUTTAL (prune firing is measurable in the grid)**

1. **Conceded and corrected:** the Tab. 1 / `prop:count`(b) accounting certifies
   *workload/termination under the cache discipline* — not pruning soundness. The §7-Q1
   "cross-validated by three committed artifacts" sentence is amended to name which artifact
   certifies what: node accounting ⇒ termination/workload envelope; optimality retention ⇒ the
   4-POI independent fixture + (review-side) the judge's own from-scratch prune-independent
   oracle agreement on n6/f8 instances + the F8 fixtures (mandatory-eligibility prune paths are
   exercised and checker-verified there). One sentence each.

2. **On prune coverage in the executed grid — the factual part first.** The route-level prunes
   *do* fire, measurably: at n=10 the measured perm-node maxima are 24,082,284 < U₁ = 26,812,160
   (D=1) and 48,164,568 < 2·U₁ = 53,624,320 (D=2) — ≥10% of nodes cut, and the per-cell *means*
   (7.64M / 15.29M) sit far below the maxima. At n ≤ 8 the *maxima attain* U₁/U₂ exactly —
   "some instance per cell is fully unpruned at the route layer" — which is itself a finding:
   the executed grid mixes prune-free and prune-active cells. What is missing (conceded): no
   committed family cross-checks the *money/fatigue* prunes against a prune-independent oracle
   (the 4-POI fixture is all-positive fatigue, budget-loose). **Revision (bounded):** a small
   tense-budget/fatigue family (few instances, n ≤ 8, both pruning bindings live) with exact-vs-
   naive-oracle agreement asserted in the test suite — the judge's probe 6 shows such an oracle
   is a bounded build; it lands as a committed sibling rather than a review artifact.

3. The §4.4 sentence (pruning soundness stands by the Q1.2 nonnegativity hypotheses argued in
   text, not by experiment) — accepted verbatim as a clause pending item 2.
---

## Judge 2 (algorithms / software / data / reproducibility)

### Q1 (D1) — 518 of 1,806 committed rows unreachable by `--row` — **CONCESSION (reproduced; fix demonstrated in /tmp)**

Reproduced verbatim: `--row pilot_hoankiem_n40_d2_p2,alns,0` exits 1, listing 10 matches across
4 CSVs and pointing at a `--csv` flag that does not exist. The 518-row arithmetic (all 360 e3 +
65 e5 + 5 e7 + 28 e4 + 60 e2 n40-collision rows) and "39 of the 40 M1-moved rows unreachable"
match my own scan. The four committed `REV2_ROW_AUDIT.md` transcripts are all from the
collision-free key universe (n20_* pilot rows exist only in e2; `small_n10_d1_p2_s9` only in e1)
— stated now in the response document.

**Fix demonstrated this session** (`/tmp/j2/rowtool.py` — a wrapper over the committed
`rederive_row`, adding `--csv` / `--lam M,D` / `--dmin` / `--variant` selectors; ambiguous or
unresolved keys exit 2 with the remaining-selectors list, never `found[0]`). All four demanded
transcripts, executed live (checker pinned, exit 0, non-timing columns ≤1e-9):

```
(a) --row n40_d1_p2,alns,1 --lam 0.0,0.5        (moved e3 row, λ_H=0)   csv e3_fairness.csv, pin λ_D=0.5 λ_H=0, exit 0
(b) --row n40_d2_p2,alns,17 --variant no-day-destroy  (moved e5 row)    csv e5_operator.csv, pin λ_D=1 λ_H=1, exit 0
(c) --row n20_d1_p2,alns,1 --dmin 0.6           (e4 pilot row)          csv e4_diversity.csv, pin dmin=0.6, exit 0
(d) --row n40_d2_p2,alns,0 --variant lambda_H0_5x_iters  (E7 5x row)    csv e7_compute_control.csv, pin λ_H=0, exit 0
```

The revision merges this into `experiments/reverify_full_grid.py` proper (same behavior, same
exit codes), with per-CSV full keys (e3: λ_H/λ_D; e4: dmin+k; e5/e7: variant) and the suite
regression test below.

### Q2 (D2) — latent `found[0]` mis-selection — **CONCESSION, fixed in the same pass**

The /tmp tool errors (exit 2) unless the key pins exactly one row within the chosen CSV — no
first-match resolution anywhere. Regression test (revision): loop-audit all six λ-rows of one
e3 key individually + an underspecified key fails closed. ("An audit utility that can pass while
auditing the wrong row is worse than no utility" — accepted as the design axiom; it is exactly
what exit-2-on-ambiguity implements.)

### Q3 (D3) — certified-infeasible rows false-fail the row audit — **CONCESSION, fix demonstrated**

Reproduced: `--row f8_contradiction_n6_d1_p2_s99,exact,1` printed a spurious `L1: '' vs None`
diff. Cause as diagnosed: committed empty cell `''` vs rerun `None`, not normalized. Fixed in the
/tmp tool (both treated as empty); the same row now audits with `expect_complete=true` pin,
checker PASS, "all non-timing columns reproduce", exit 0:

```
$ python3 /tmp/j2/rowtool.py f8_contradiction_n6_d1_p2_s99,exact,1
csv: e_f8.csv  pin: {... expect_complete: true, exit: 0}  → checker PASS, 1e-9 equality, exit 0
```

(same outcome on the other three contradiction rows, run this session). **Other empty-cell
classes (my scan of all eight CSVs)**: `complete/assignments/perm_nodes = ''` on every non-exact
row (e1 600, e2 384, e3 360, e4 24, e1_day2 90); `exact_L1/gap_L1 = ''` on exact rows of e1
(200) and e1_day2 (30); `pilot = ''` on 8 small-e4 rows; `mandatory_all_visited/L1 = ''` on the
4 f8 contradiction rows. Only the f8 rows mix CSV-`''` with rerun-`None` (all other classes are
uniformly `''` on both sides, which is why the four committed transcripts were never tripped);
the normalization covers all of them regardless, and a committed fixture test on the f8 `--row`
path prevents regression.

### Q4 (D4) — manifest reproducibility scoping — **QUALIFICATION (one sentence each, as specified)**

Accepted: SPEC §8 gains "manifests (`manifest_*.json`) are run records: `ran_at_utc` and
`wall_s` are declared non-reproducible; the `checker_pins` list is empty in aggregate-phase
manifests by construction (aggregate runs no audits)". A comment in `run_all.py`'s manifest
writer says the same. The four-field enumeration stands as-is otherwise.

### Q5 — adoption-equality evidence → mechanical artifact — **CONCESSION (report generated this session; lands committed in revision)**

Generated now (`/tmp/j2/adoption_report.json`; will live at
`experiments/out/rev2_logs/adoption_report.json`): per moved cell, `rr_*.json` rerun value vs
adopted committed CSV cell, tolerance 1e-12 → **315/315 equal, zero mismatches**; baseline CSV
git blobs at `0ce925b` cited inline:
`e1_exact ba61116…`, `e2_pilot b177489…`, `e3_fairness 83db04e…`, `e4_diversity 391d75d…`,
`e5_operator 4eae486…`. The REV2_DETERMINISM §3 sentence will point at the artifact instead of
carrying the numeric claim inline.

### Q6 — determinism framing boundary — **REBUTTAL (sites named; classification stability proven) + one disclosure**

Exact comparison sites where a ULP perturbs branching order (all in the search-machinery, none
in the incumbent/audit layer):
- `spip/heuristics.py::best_insertion` — `cands.sort(key=lambda x: (-x[1], x[4], x[5]))` ranks by
  the raw efficiency ratio (float); near-tied ratios reorder.
- `spip/heuristics.py::regret_insertion` — same ratio in the regret aggregation (Δ of top ratios).
- `spip/alns.py::repair_greedy` best-candidate comparisons (`(hit[1], hit[0]) > (best[0], best[3])`)
  and the `hit[0] > 1e-12` fill guard.
Quantized already: incumbent updates (`Eval.better_than`, EPS 1e-9), the SA comparisons
(`cand_aug > cur_aug + 1e-9`, `best_aug + 1e-9`), exact incumbent keys (`round(·,9)`), checker
audit (relative 1e-9/1e-6). Quantizing the *insertion ranking* was considered and rejected for
this revision: it changes which variant is produced (another arbitrary-but-stable tie-break, not
a stability property), each magic constant needs its own justification, and the load-bearing
invariants (incumbent identity, checker verdicts, significance classifications) are already
quantized. §6's sentence is scoped to "byte-reproducible given fixed code", never
perturbation-stability — with the rereview B1 wording stating the 40-row drift explicitly.

**No significance classification is ULP-fragile.** Recomputed this session from the frozen
baseline e2 CSV vs the adopted CSV: all 12 cells' z values move by at most max |Δz| = 0.046
(n40_d2_p2, 22.51→22.47; e.g. n40_d1_p2 6.47→6.45; n60_d2_p4 5.61→5.63), tie counts identical
(9/3/30/0), every cell's significant/weak/noise/tie label unchanged. (Transcript in the
concession matrix below. Verdict-cycle erratum to this sentence: the first printing said
"≤ 0.04"; the recomputed envelope is 0.046.)
---

## Judge 3 (methodology / statistics / Q1-journal editor)

### Q1 — novelty of the worst-day specializations vs. "standard ALNS + λ_H" — **QUALIFICATION (framing revision accepted) — and a new finding from fresh probes**

First, the correction I owe the record: the operator's neutrality held **only on `n40_d2_p2`**.
Judge 3's Q3(a) demanded multi-cell replication; I ran it this session in `/tmp/j2`
(production untouched; 5 seeds per arm; λ_H=1; arms exactly the committed `E5_ARMS`):

| cell (λ_D=1 unless marked) | full ALNS | no day-destroy | no worst-day machinery (λ_D=0) | greedy |
|---|---|---|---|---|
| n40_d2_p2 (committed E5) | 0.8347 (coin flip) | 0.8434 | 0.8755 | 0.4030 |
| n60_d2_p2 (fresh, 5 seeds) | 0.5021 ± 0.129 | **0.6506 ± 0.163** | 0.6175 ± 0.012 | 0.4118 |
| n40_d2_p4 (fresh, 5 seeds) | 0.6649 ± 0.145 | **0.4768 ± 0.015** | 0.6706 ± 0.006 | 0.5653 |

Reading: on n60_d2_p2 the ablated arm beats the full arm on **all 5 paired seeds** (the operator
is harmful there at λ_D=1); on n40_d2_p4 removing the operator *while keeping λ_D=1* collapses
the arm **below greedy** (−15.7%), while removing term+operator together restores +18.6%. So the
support for "the operator is a coin flip" does not replicate, and the true empirical structure is
an **interaction**: the λ_D term and the day-destroy operator are individually harmful as
standalone changes on these cells, jointly they stay above greedy, and the dominant effect
remains generic destroy-repair (the combined arm never approaches greedy-weakness; on p4 the
best arm is again machinery-free at +18.6%, while at n60 λ_D=1-no-operator is best at +58%).

**On the headline.** Accepted as a qualification with revision text: Contribution 2 and the
abstract will state up front that the model-specific destroy specialization was *evaluated and
found cell-dependent* — inert-to-negative on the measured cells as a standalone, load-bearing
only in interaction on the budget-tight party-4 cell — and that the algorithmic advantage
measured is generic ALNS destroy-repair plus the λ_H objective term's search-signal effect
(Q3, as downgraded in Round 1). The title's "fairness-aware" describes the objective
construction (λ_D/λ_H terms in every acceptance decision), which the λ_H sweep evidence does
support functionally; if the panel still reads it as overclaim after the Contribution-2/abstract
rewrite, I accept the longer-form title reframing the judge sketched. What I will not claim
anywhere: a cell where the worst-day operator *alone* is the measured driver — none exists.
The fresh numbers above land as a committed CSV arm (E5-multi-cell extension) in the revision,
not as /tmp-only claims.

### Q2 — pooled n=100 CI vs. envelope edge — **PARTIAL CONCESSION (stratified reporting lands; edge seed budget extended in revision)**

(a) Conceded with the judge's decomposition independently recomputed by me from
`e1_exact.csv`: interior draws n∈{6,7,8} are 90/90 ties on all methods; the edge (n=10, seeds
1–10) is ALNS 9/10 → Wilson [59.6%, 98.2%], greedy/local 8/10 → [49.0%, 94.3%] — exactly the
judge's numbers. The pooled n=100 CI is a grid-level statement dominated by 90 guaranteed-tie
draws; that is a legitimate "whole verification grid" statistic but not the announcement of
edge evidence. `tab:wlt`/§7-Q1 in revision report the stratified pair (pooled + edge-only)
with one clarifying sentence — the pooled row stays as the grid summary, the edge row is the
load-bearing one for the gap claims.

(b) Why the edge has 10 seeds: the recommended-envelope doc budgeted n=10 cells by wall time
(the n=10 exact cells cost a mean 8.67 s / 17.55 s with occasional 120 s-cap approaches; the
n≤8 cells cost ≤ 0.08 s). Stated in the paper in revision. Given measured walls, the extension
is cheap: +20 edge seeds ≈ +10–15 min of compute — revision extends n=10 to seeds 1–30 (120
draws total), regenerates WLT with the 30-seed edge, and re-derives the affected sentences.

(c) The worst loss (5.90%) is one n=10 seed, and that draw (s9) is also the only d1/d2-divergent
ALNS pair (disclosed in M15 material). Planned budget: (b)'s extension, plus the existing worst-
loss reporting retained (no significance theater on a single draw).

### Q3 — single-cell mechanism/fairness narrative — **CONCESSION IN PART, with the replication data above**

(a) Done as /tmp probes this session (table in Q1): the simple "operator neutrality" does **not**
replicate outside n40_d2_p2; the interaction findings above replace it. (b) Accepted: §7-Q2's
"generic destroy-repair" attribution is qualified as cell-dependent — on the n60/p4 probes the
arms differ materially; the revision states the interaction explicitly and commits the
multi-cell E5/E6-style arms as a real CSV (rather than probes), with §7-Q2/§8 wording to match.
The Q3 `n40_d1_p2`-side (λ_H sweep) evidence stands multi-cell by construction (two cells in the
committed sweep; the p4 noise cells are separately disclosed in M16).

### Q4 — 0.3113 vs 0.3108 — **QUALIFICATION (deliberate matched-subset choice; phrase added)**

(a) Confirmed deliberate: 0.3113 is the 5-seed (0–4) 2000-iteration mean — the **matched**
baseline for the 5× compute control (seeds 0–4, 10,000 iterations → 0.3829) — while Table 3's
0.3108 is the 30-seed mean of the same cell. Both values are post-M1 committed-CSV numbers
(verifiable: λ_H=0, λ_D=0.5, n40_d2_p2 rows of `e3_fairness.csv`; the E7 rows of
`e7_compute_control.csv`). Closure robust either way: (0.3829−0.3113)/(0.4406−0.3113) = 55.4%
paired base; 55.6% on the 30-seed base. (b) Accepted: the §7-Q3 phrase becomes "from its matched
5-seed mean 0.3113 (30-seed mean 0.3108; Table 3)".

### Q5 — canonical-class qualifier must cover the day-2 family — **QUALIFICATION ACCEPTED (verified independently this session)**

(a) I re-ran the slack certificate against the day-2 family via the committed probe's own
functions driven at `experiments/small_instances_day2/*.json` (`/tmp/j2` driver, this session):
**120 (day, member) triples over 30 instances: 0 failures; worst slack−UB margin +4.128 h**
(`small2_n10_d2_p2_s109`, day 2, h1) — matching the judge's +4.13 h to the digit. The
genuinely-multi-day anchor is F7-clean. Revision: the committed probe gains a family glob (both
grids) and both transcripts are committed. (b) `tab:day2`'s caption gains the canonical-class
qualifier/pointer ("gaps are canonical-class gaps (§4.4) — and here the slack certificate
*passes* on all 30 instances"), replacing "exact optimum" with the qualified phrase.
(c) 10 seeds/cell with one ALNS run per instance is thin *against the day-2 family's own edge*;
the asymmetry vs the main grid (worst edge loss 5.90% vs 0.03% here) will be stated explicitly,
and the counts put in the caption text. (I note the day-2 instances are much cheaper than main-
grid n10 — worst exact wall ~24 s but most < 1 s — still, revision scope: keep 10 seeds unless
the panel requires more; the family's job is degeneracy-closure, which the 30/30 both-days
evidence carries.)

### C6 (unnumbered) — thin diversity base — acknowledged

Conceded as stated scope, no fix beyond what's committed: the step-function claim is a
*structural* theorem about g_j(D) for a fixed prefix (monotone feasibility as D crosses scaled
min-distances — no cardinality claim), while the empirical "distance-sparse" reading is n=1 and
labeled as such. The caption and §7-Q4 already disclose 1 small + 5 pilot per D_min.
---

## Probe appendix (raw)

Multi-cell ablation probe (`/tmp/j2/multicell_probe.py`; 5 seeds per arm, λ_H=1, direct
`spip.alns.alns_solve` calls — exactly the committed `phase_e5` arm constructions):

```
n60_d2_p2 full(λ_D=1):            mean 0.5021 sd 0.1289  seeds 0.4476 0.4406 0.4386 0.4510 0.7326
n60_d2_p2 no-day-destroy(λ_D=1):  mean 0.6506 sd 0.1626  seeds 0.4630 0.4833 0.7834 0.7733 0.7502  (ablation wins 5/5 paired)
n60_d2_p2 combined(λ_D=0, no op): mean 0.6175 sd 0.0117  seeds 0.6100 0.6087 0.6375 0.6168 0.6144
n40_d2_p4 full(λ_D=1):            mean 0.6649 sd 0.1452  seeds 0.4877 0.7652 0.7808 0.5255 0.7652
n40_d2_p4 no-day-destroy(λ_D=1):  mean 0.4768 sd 0.0151  seeds 0.4877 0.4626 0.4877 0.4581 0.4877  (= −15.7% vs greedy 0.5653)
n40_d2_p4 combined(λ_D=0, no op): mean 0.6706 sd 0.0056  seeds 0.6608 0.6719 0.6725 0.6741 0.6739  (= +18.6%)
```

Edge-only WLT decomposition recomputed from `e1_exact.csv`: interior 90/90 ties (all methods);
edge n=10: ALNS 9/10 [59.6%, 98.2%], greedy/local 8/10 [49.0%, 94.3%].

Day-2 slack certificate (`/tmp/j2` driver over the committed probe's `probe()`): 120 triples,
0 failures, worst margin +4.127502 h (small2_n10_d2_p2_s109, day 2, h1).

Adoption-equality mechanical report (`/tmp/j2/adoption_report.json`): 315/315 moved cells equal
(tol 1e-12), baseline git blobs at `0ce925b` cited (e1 ba61116, e2 b177489, e3 83db04e, e4
391d75d, e5 4eae486).

Row-audit fix demonstrations: five transcripts in the Judge-2 Q1/Q3 blocks (all exit 0).

z-classification stability baseline→adopted (all 12 cells, labels unchanged; max |Δz| = 0.046;
tie counts identical): printed in full in my session transcript.

## Concession / rebuttal matrix

| # | Item | Status | Cure (revision) | Demonstrated now |
|---|---|---|---|---|
| J1-Q1 | F7 prefix-prune unsound w/o nonnegativity; checker certifies contradiction | CONCESSION / REVISION REQUIRED | SPEC §1 pins φ,ψ,cost_per_km ≥ 0 (+ existing fee, h_b); loader enforces; guard test over 269 files; negfat witness as fixture; prune-hypothesis table in SPEC §6 | witness re-derived (/tmp/j1): evaluator feasible, exact infeasible+complete, checker exit 0 both ways, wrong optimum on non-mandatory twin |
| J1-Q2 | `certified_infeasible` = self-declared marker | QUALIFICATION + small CONCESSION | SPEC §7 states document-vs-run trust model verbatim; static mandatory∩incompatibility witness makes the 4 contradiction rows independently certifiable; `diversity_satisfied/status` marked advisory | forgery re-derived (exit 0 under pin) |
| J1-Q3 | K plan count unverifiable | CONCESSION | `--expect-k` pin + `len(plans)==metadata.k` required when `diversity_satisfied`; flagged shortfall allowed | truncation probe re-derived (exit 0) |
| J1-Q4 | delayed-schedule travel_minutes undefined | REBUTTAL + QUALIFICATION | SPEC §5 pins: L2 travel = canonical traversal minutes; checker accumulates the same (identical on all schedules); §4.4 caveat states the convention; canonical-only emission sentence | +5-min shift probe re-derived (OBJ fail, elapsed +5); post-arrival wait passes |
| J1-Q5 | accounting certifies workload not optimality | QUALIFICATION + bounded CONCESSION | §7-Q1 reworded (which artifact certifies what); prune-firing family with naive-oracle cross-check committed | route-level prune firing quantified from CSV (n=10 maxima 10% below U bounds; n≤8 maxima attain U exactly) |
| J2-Q1 | 518/1,806 rows unreachable by `--row`; dangling `--csv` pointer | CONCESSION | `--csv`+`--lam`+`--dmin`+`--variant` selectors; error on unresolved key | fixed tool in /tmp; 4 demanded transcripts all exit 0 |
| J2-Q2 | found[0] latent mis-selection | CONCESSION | fail-closed on ambiguity; per-CSV full-key loop test | /tmp tool exits 2 on ambiguity |
| J2-Q3 | '' vs None false-fail on contradiction rows | CONCESSION | empty-cell normalization; f8 `--row` fixture test; full empty-cell scan committed in this answer | contradiction rows audit exit 0 under /tmp fix |
| J2-Q4 | manifest reproducibility unscoped | QUALIFICATION | SPEC §8 + code comment sentences | — (text) |
| J2-Q5 | adoption 315/315 was prose | CONCESSION | mechanical report committed (`adoption_report.json`) | report generated this session, 0 mismatches |
| J2-Q6 | determinism framing / ULP fragility | REBUTTAL | exact comparison sites listed; quantization rationale stated; classification stability verified (12/12 labels unchanged, max |\u0394z| = 0.046) | computed both CSV generations |
| J3-Q1 | worst-day specialization inert ⇒ headline | QUALIFICATION (framing revision) + new interaction evidence | Contribution-2/abstract rewrite reports evaluated cell-dependence; multi-cell arms committed as CSV (not /tmp); no operator-alone-driver claim anywhere | n60/p4 5-seed arms run this session (operator harmful on n60; λ_D-without-operator collapses below greedy on p4) |
| J3-Q2 | pooled CI dominated by 90 trivial draws; edge 10 seeds | PARTIAL CONCESSION | stratified pooled+edge CIs in tab:wlt/text; edge extended to 30 seeds (bounded +10–15 min); wall rationale stated | edge-only CIs recomputed exactly ([59.6,98.2]/[49.0,94.3]) |
| J3-Q3 | single-cell mechanism | CONCESSION IN PART | multi-cell ablation CSV committed; §7-Q2 mechanism qualified as cell-dependent interaction | replication probes above |
| J3-Q4 | 0.3113 vs 0.3108 | QUALIFICATION | "(matched 5-seed mean 0.3113; 30-seed 0.3108)" phrase | both re-derived from committed CSVs (55.4%/55.6% closures) |
| J3-Q5 | slack probe must cover day-2 family | QUALIFICATION ACCEPTED | probe gains family glob; both transcripts committed; tab:day2 caption qualifier + seed-asymmetry sentence | extended probe re-run: 0 failures, +4.128 h worst margin |

**Stands as-is (rebuttals, all machine-backed):** everything the judges' round-2 probes verified
(their §"strengths" lists are accepted as the record). Against the new round: J1-Q4's pipeline
consistency (traversal==elapsed on canonical, proven above), J1-Q5's "prune firing is
demonstrable in-grid" (n=10 maxima below bounds), J2-Q6's classification stability, J3-Q4(a)'s
deliberate matched-subset choice, and the day-2 family's F7-cleanliness (fails nowhere).

**Revision work list (applied in one series, bounded):** (i) nonnegativity pins + loader
enforcement + guard test + negfat fixture (J1-Q1); (ii) SPEC §7 trust-model paragraph + static
infeasibility witness (J1-Q2) + `--expect-k`/`diversity_satisfied` arithmetic (J1-Q3/J2); (iii)
SPEC §5 travel-minutes pin + checker alignment (J1-Q4); (iv) §7-Q1 certification-scope sentence
+ prune-oracle family (J1-Q5); (v) row-audit addressing/ambiguity/empty-cell fixes + regression
tests + all-demanded transcripts committed (J2-Q1–Q3); (vi) manifest scoping sentence (J2-Q4) +
adoption report artifact (J2-Q5); (vii) Contribution-2/abstract neutrality framing + multi-cell
E5-extension CSV (J3-Q1, J3-Q3); (viii) stratified WLT + 30-seed edge (J3-Q2); (ix) Q3 matched-
subset phrase (J3-Q4); (x) day-2 slack probe + caption qualifier (J3-Q5).

*No production file was modified while answering; the tree is clean at `21d2809` apart from the
review documents. All /tmp witnesses rerunnable from the quoted commands.*
