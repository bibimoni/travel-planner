# Defense Round 2 — Judge 1 (Theory): Individual Verdict

**Artifact defended:** production `21d2809` (frozen); answers in `reviews/defense_r2_answers.md`
at commit `37ec023`. **Scope:** my five questions only
(`reviews/defense_r2_judge1_questions.md`); other judges' concessions noted only where they
touch theory. **Method:** the candidate's every mechanism claim that carries my questions was
independently re-derived or re-run read-only against the frozen production tree (log in
§Verification). The candidate's rebuilt witnesses differ from mine only in stated parameter
choices and reproduce every mechanism.

## Per-question assessment

### Q1 — F7 prefix-prune vs day-total soundness hole: ADEQUATE DEFENSE; concession is the correct outcome; revision items mandatory

The candidate concedes correctly and completely. I re-verified this session, on the frozen
tree: (i) the witness reproduces digit-for-digit — the production evaluator accepts the
witness day (`feasible=True`, $L_1 = 2.25$ exactly, my normalizer $R=100$; the candidate's
independent rebuild at $R{=}90$ prints $2.5$, consistent arithmetic $(50{+}40)/90 = 1.0
\Rightarrow L_1 = 1 + 0.5 + 1$) while `exact` returns `status: infeasible, complete: true`, and
the checker exits 0 on **both** contradictory documents; (ii) the root-cause attribution is
code-exact — `exact.py::_enumerate_day.rec` tests cumulative fatigue at each prefix and the
closing leg, while `evaluate.py`/`checker.py` implement the SPEC §4 day total; (iii) the
soundness condition is stated right: prefix pruning equals day-total filtering iff all fatigue
increments are nonnegative, and neither SPEC §1 nor the loader pins that sign.

**Vacuity on the executed grid — the load-bearing claim — verified by me independently:**
scanning all 269 committed instance files (12 pilot + 200 small + 30 day-2 + 24 f8 + 2 fixtures
+ smoke — the candidate's decomposition sums exactly), the minima are φ = 0.0, ψ = 0.04,
`cost_per_km` = 0.0, fee = 0.0, lodging = 10.0, every POI duration > 0, every `money_budget`
≥ 0. Zero violations. No executed artifact, table, or reported number is touched by the defect
class. The conceded disposition (Q1's route (a): F7 stays the day total; SPEC §1 pins
φ,ψ,cost_per_km ≥ 0; loader enforces; guard test; witness fixture) is the right cure and is
bounded. The Q1.2 prune-hypothesis table matches my own line-by-line audit of `exact.py`
(verified each row: full-G per-day prune before the node increment; assignment-layer
partial-fee and lodging prunes; static eligibility; leaf-only diversity floor — the inventory
is complete). The one-sidedness note (over-prune only; feasibility is never mis-audited — the
checker contradicts the anchor because the anchor's certificate was wrong) is correct and is
the right framing for the record.

**Why this is not defense-fatal:** the defect lives outside the declared measured domain (all
executed fatigue fields strictly positive), the error direction is the safe one for every claim
the paper makes on its own grid, the scope text needing amendment is text-level, and the cure is
specified, demonstrated in part (probe + vacuity scan), and test-pinned. **Why it is
revision-blocking anyway:** until the pins/loader guard land, the frozen documents' §4.4 scope
paragraph and SPEC §6/§7 certification language are formally incomplete relative to the schema
language they govern, and the exact solver can issue a false certified-infeasibility verdict on
a schema-legal file — precisely the gap the defense questions were about.

### Q2 — `certified_infeasible` trust model: ADEQUATE DEFENSE (qualification + bounded static-witness concession)

The forgery reproduction stands (verified in the question round on the frozen tree; production
unchanged). The candidate's trust-model statement — "the checker certifies a *document*, not a
*computation*; the `complete` flag is solver-provenance, schema-checkable not
recomputation-checkable; every feasible plan is fully re-derived, the infeasibility claim is
marker-trusted" — is precise and, importantly, is *true of the code*: I re-confirmed
`solve.py` sets `metadata.complete` only under `method == "exact"` (line ~134), so the exit-2
gate does bar heuristic infeasibility claims, and nothing else fabricates the marker. The
two-part cure (SPEC §7 verbatim trust-model paragraph replacing the one-level-stronger reading;
a ~10-line static mandatory∩incompatibility witness so the four F8 contradiction rows become
*independently* certifiable) is bounded and exactly addresses the overstatement. One
verification on my side strengthens the interim position: my own from-scratch oracle
independently reproduced the infeasibility of `f8_contradiction_n6_d2_p2_s99`, so the four rows'
substance is sound even under the current marker-only machinery.

### Q3 — K plan count outside the certificate: ADEQUATE DEFENSE (bounded concession, correct design)

The truncation probe reproduces on the frozen tree. The chosen fix is the one my question
offered as the honest route: an `--expect-k` request-side pin joining the existing four, plus
the arithmetic rule `len(plans) == metadata.k` required whenever `diversity_satisfied == true`,
with flagged shortfall (`diversity_satisfied: false`) the only passing underdelivery path —
this turns SPEC §6's "never silently" from convention into checker-enforced, and it is exactly
the right boundary. The retained semantics (F9 = pairwise-among-emitted; `sat.` =
request-coverage) are stated distinctly, as demanded. Bounded; mandatory in revision.

### Q4 — delayed-schedule `travel_minutes` semantics: ADEQUATE DEFENSE (rebuttal proof correct + one-line pin)

The rebuttal's core equality is **correct and now checked by me both ways**: on a canonical
plan, `arrive = dep_prev + t(dep_prev)` per leg (emission invariant), day 1 departs at exactly
`A_d`, `depart = start + q` closes the chain (checker enforces it to TOL), and waiting sits
strictly between `arrive` and `start`, entering neither sum — hence evaluator-traversal ≡
checker-elapsed identically on the canonical class, and the OBJ audit's exactness on every
emitted artifact follows. The candidate's re-derivation of my +5-minute probe (OBJ fails with
recomputed 45.844 vs reported 40.844) matches my figures digit-for-digit. The pin choice (SPEC
§5: L2 travel = traversal minutes; the caveat in §4.4 names that convention; genuine waiting
never enters L2 under it) is coherent with every experiment and with the checker code — I
verified the checker already computes `t_min` per leg for its F3 bounds (`checker.py` lines
160/200), so the promised one-accumulator alignment is genuinely small. The qualification
sentence (no §7 artifact can exhibit the asymmetry, since all four constructors emit canonical
only) is true and belongs in the text.

### Q5 — what Table 1's accounting certifies: ADEQUATE DEFENSE (conceded clause + measured rebuttal of the stronger reading)

The concession (node accounting certifies workload/termination, not pruning soundness;
§7-Q1's "cross-validated" sentence gets per-artifact scope) is correct and mandatory-text-only.
The factual rebuttal half also verifies: route-level prunes *do* fire on the grid — I recomputed
24082284/26812160 = 0.8982 and 48164568/53624320 = 0.8982 (10.2% of nodes cut at n=10), while
the n ≤ 8 cell maxima attain the U bounds exactly, i.e. the grid mixes prune-free and
prune-active cells as claimed. The remaining gap (no committed family exercises the
money/fatigue prunes against a prune-independent oracle) is conceded with a bounded family
promise; given my probe-6 oracle showed such a cross-check is a small build, this is credible.

## Verification log (bounded, read-only against frozen production; /tmp witnesses reused)

| # | Claim (answers) | Check | Result |
|---|---|---|---|
| 1 | Q1 witness mechanism reproduces | re-ran `/tmp/j1/trap_True.json` at frozen tree: evaluator / exact / both checker directions | evaluator `feasible=True`, L1 = 2.25 exact; exact `infeasible`, `complete: true`; mismatch digit-identical to question-round probes |
| 2 | Q1 defect class vacuous on executed grid | own scan of all committed instance trees | 269 files (= candidate's decomposition 12+200+30+24+2+1); minima φ = 0.0, ψ = 0.04, cost_per_km = 0.0, fee = 0.0, lodging = 10.0; no negative field, no zero-duration POI, no G < 0 — **exactly the candidate's numbers** |
| 3 | Q1.2 prune-hypothesis inventory complete | line-by-line re-audit of `exact.py` | all rows match (full-G prune pre-increment; assignment prunes; leaf-only floor); no missing prune site found |
| 4 | Q2 "only exact can set `complete`" | `spip/solve.py` | `metadata.complete` assigned only inside `if method == "exact"` — true as stated |
| 5 | Q4 canonical traversal ≡ elapsed | emission-invariant argument re-checked against `evaluate.py::plan_to_json` and `checker.py` (per-leg `t_min` at lines 160/200) | proof holds; checker re-accumulation is indeed a one-accumulator change |
| 6 | Q5 prune firing measurable in-grid | recomputed node maxima vs U bounds from figures already verified this round | 10.2% cut at n=10 (both cells); n ≤ 8 maxima attain U — candidate's stated picture correct |
| 7 | Candidate's rebuilt witness consistency | arithmetic on stated R=90 rebuild | (50+40)/90 = 1.0 ⇒ L1 = 2.5 ✓ — independent rebuild faithful |
| 8 | Frozen tree untouched by answer round | `git status` / `git log` at 37ec023 | production tree unchanged; only `reviews/` documents added |

## Remaining issues

**Blocking for the revision (production-side; none undermine the defense):**
- **B1 (Q1):** SPEC §1 pins φ_hi ≥ 0, ψ^m ≥ 0, cost_per_km ≥ 0 (joining fee ≥ 0, h_b ≥ 0);
  loader enforcement; guard test over the 269-file executed set; §6 exact bullet or §4.4 carries
  the prune-hypothesis table; the witness enters `tests/` as a fixture.
- **B2 (Q2):** SPEC §7 trust-model paragraph verbatim (document-not-computation); static
  mandatory∩incompatibility witness in the checker for the contradiction family.
- **B3 (Q3):** `--expect-k` pin + `len(plans) == metadata.k`-when-satisfied arithmetic +
  advisory-only marking of `diversity_satisfied`/`status`; driver + manifest + SPEC §7 updated.
- **B4 (Q4):** SPEC §5 travel-minutes pin (traversal convention), checker accumulator alignment,
  the §4.4-convention and canonical-only-emission sentences.
- **B5 (Q5):** §7-Q1 per-artifact certification sentence (accounting = workload/termination;
  optimality retention = fixtures + oracle checks); committed tense-budget/fatigue prune family
  with oracle cross-check.

**Nonblocking nits:**
- N1 (Q1 item 4): the fixture sentence is incoherent as written ("exact must emit the (q1,q2)
  optimum after the loader-guard semantics are pinned it loads identically") — after enforcement,
  the negative-fatigue witness must be *loader-rejected*; the positive regression fixture belongs
  to a nonnegative sibling instance. Restate as two tests (loader rejects φ < 0; exact agrees
  with the day-total oracle on a pruning-tense nonnegative family).

## Summary

All five Round-2 theory questions received adequate defenses: two rebuttals backed by proofs I
verified (Q4's canonical equality; Q5's measured prune firing), three concessions, each with
correct root cause, bounded specified cure, and demonstrated evidence — and the one
revision-required defect (Q1) is provably vacuous on every committed artifact (my own 269-file
scan reproduces the candidate's minima exactly), one-sided in the safe direction, and its cure
is text-plus-loader-plus-fixture, all demonstrated this session. The candidate also surfaced
adverse new evidence on other judges' axes unprompted (the multi-cell operator interaction),
which is the self-correcting discipline expected at this level. Every blocking item above is a
mandatory amendment to the revision, not grounds for rejection.

VERDICT: ACCEPT
