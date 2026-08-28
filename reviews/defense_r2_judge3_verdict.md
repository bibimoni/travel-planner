# Defense Round 2 — Judge 3 (methodology / statistics / Q1-editor) — Verdict

**Artifact evaluated:** commit `21d2809` (frozen). **Answers evaluated:** `reviews/defense_r2_answers.md` (commit `37ec023`, review-only — production tree untouched; `git diff 21d2809..37ec023` touches only `reviews/`).
**Role:** same fresh Q1-aspirational methodology/statistics/evidence reviewer who issued `reviews/defense_r2_judge3_questions.md` (concerns C1–C6, questions Q1–Q5).
**Verification:** every load-bearing number below was recomputed from the committed CSVs or reproduced against the committed code/tests this session; the student's new `/tmp` multi-cell probes were reproduced independently from the committed `E5_ARMS` construction. I did not trust transcribed figures.

---

## Overall

The Round-1 blocker set (sample-size overclaim, missing dispersion, mechanism attribution contradicted by the authors' own ablations, "+42% recovers value" search-dynamics confound, an F8 checker path that crashed on first contact, a non-reproducible 9.8M brute-force claim, a hash-order nondeterminism that falsified byte-reproducibility, and checker trust-boundary forgeries) is **applied** to the frozen artifact at `21d2809`, not merely promised. I verified each applied cure and every committed headline statistic; all are exact. My Round-2 concerns were residual presentation, statistical-stratification, and framing tensions — none an active false claim or a crashing path — and the student answered each with either a reproducible rebuttal, a conceded qualification, or new multi-cell evidence I independently reproduced.

The decision turns on the same distinction my Round-1 predecessor drew — "concession is not the same as correction" — applied to a *different* situation. In Round 1 the committed artifact actively made false claims and broke an advertised path; that merited REJECT until the cures landed. Here, the committed artifact's claims are supported by its committed evidence and its advertised machinery works as described (verified). The conceded items are **completeness/qualification improvements** (stratified reporting, framing refinement, probe coverage, caption qualifiers, one explanatory phrase), not disqualifying defects. By the supervisor's own blocker criterion from the rereview — "any remaining number/sentence that contradicts the artifact's own CSVs/evidence docs is gate-blocking" — none of my Round-2 findings qualifies: I checked each against the committed CSVs and found no contradiction, only under-explained or under-stratified correct numbers.

One item (Q4) is the closest analogue to the B3 class the supervisor gated; I explain below why it is a presentation-completeness fix, not a contradiction-blocker.

---

## Per-question assessment

### Q1 — Novelty vs. measured-inert specializations — **QUALIFICATION ACCEPTED; new evidence reproduced**

The student did more than concede the framing: they ran fresh multi-cell ablation probes (Q1/Q3 share this evidence) and **corrected the record** — noting the committed E5 "coin flip" finding held *only* on `n40_d2_p2`. I reproduced the probes independently from the committed `E5_ARMS` construction (`experiments/run_all.py:342`, 5 seeds/arm, λ_H=1, 2000 iters, direct `spip.alns.alns_solve`):

| cell | full (λ_D=1) | no-day-destroy (λ_D=1) | no-worst-day-machinery (λ_D=0) | greedy | my repro vs student |
|---|---|---|---|---|---|
| n60_d2_p2 | 0.5021 ± 0.129 | **0.6506 ± 0.163** (wins 5/5 paired) | 0.6175 ± 0.012 | 0.4118 | exact to 4 dp, per-seed identical |
| n40_d2_p4 | 0.6649 ± 0.145 | **0.4768 ± 0.015** (−15.7% vs greedy) | 0.6706 ± 0.006 (+18.6%) | 0.5653 | exact to 4 dp, per-seed identical |

This is genuine new evidence, not a re-derivation of the committed single-cell result: on `n60_d2_p2` the ablated arm beats the full arm on **all 5 paired seeds** (operator harmful); on `n40_d2_p4` removing the operator at fixed λ_D=1 collapses the arm **below greedy**, while the combined arm restores +18.6%. The committed §7-Q3 "coin flip per seed with mean ≈ 0 on the tested cell (n40_d2_p2)" is **accurate for that cell** (scoped, not a false claim), but the student is right that the simple neutrality story does not generalize — the true structure is a **cell-dependent interaction**.

On the headline: the student accepts a Contribution-2/abstract reframe stating the model-specific destroy specialization was "evaluated and found cell-dependent … inert-to-negative as a standalone," with the algorithmic advantage being generic ALNS destroy-repair plus the λ_H objective term's search-signal effect. They will commit the multi-cell arms as a real CSV (not /tmp-only) and qualify §7-Q2/§8. **Accepted as a qualification.** The committed "fairness-aware ALNS" framing is defensible in the objective-construction sense (the λ_H term demonstrably affects outcomes — Q3 sweep), and the worst-day operator is implemented and fires (12.85–18.90%); the gap is that the framing reads as a positive algorithmic contribution when the operator is inert-to-harmful. This is a framing/qualification issue, not a false claim, and the student's reframing + committed multi-cell CSV cures it.

### Q2 — Pooled n=100 CI vs. envelope edge — **PARTIAL CONCESSION; decomposition reproduced exactly**

I reproduced the student's (and my own Q2) decomposition from `e1_exact.csv`: interior n∈{6,7,8} = 90 draws, **90/90 ties all methods**; edge n=10 = 10 draws, ALNS 9/10 → Wilson [59.58%, 98.21%], greedy/local 8/10 → [49.02%, 94.33%] — exactly the student's reported [59.6, 98.2] / [49.0, 94.3]. The pooled n=100 CI (ALNS [94.55%, 99.82%], g/l [93.00%, 99.45%]) is a **legitimate grid-level statistic** (I verified it is computed correctly), but the student concedes it is "dominated by 90 guaranteed-tie draws" and will report the stratified pair (pooled + edge-only) with one clarifying sentence — the edge row being the load-bearing one for the gap claims.

The edge seed budget (10 vs 30 for n≤8) is thin, and the student concedes the wall-time rationale is unstated and will extend n=10 to seeds 1–30 (+10–15 min compute, 120 draws total) and regenerate WLT. The worst loss (5.90%, one n=10 seed) is already reported in the committed artifact. **Accepted.** The committed pooled CI is not a false claim; it is an incomplete stratification the student will complete. The edge extension is a genuine (bounded) data improvement.

### Q3 — Single-cell mechanism/fairness narrative — **CONCESSION IN PART; multi-cell probes reproduced**

This is the same evidence as Q1. The student concedes §7-Q2's "generic destroy-repair" attribution is qualified as cell-dependent, and the multi-cell probes (reproduced above) replace the single-cell story with an interaction narrative. The committed §7-Q2 mechanism sentence is drawn from `n40_d2_p2` (combined arm retains +117%, verified) and is scoped by the in-text "on n40_d2_p2" qualifier — so it is not a false generalization, but it is narrower than the new evidence warrants. The student will commit the multi-cell CSV and qualify §7-Q2/§8 wording. The Q3 λ_H-sweep evidence is multi-cell by construction (two cells in the committed sweep; p4 noise cells separately disclosed in M16). **Accepted as a qualification.** Notably, the new evidence strengthens (not weakens) my original concern: the worst-day operator is not merely inert, it is *harmful* on `n60_d2_p2` and its removal collapses the arm below greedy on `n40_d2_p4` — so the student's reframing is well-grounded.

### Q4 — 0.3113 vs 0.3108 prose/table mismatch — **QUALIFICATION; deliberate choice confirmed; one-phrase fix**

I re-derived both numbers from the committed CSVs: 0.3113 is the **5-seed (0–4) 2000-iter mean** of `e3_fairness.csv` λ_H=0 `n40_d2_p2` (0.311275), the matched base for the E7 5×-compute control (seeds 0–4, 10000 iters → 0.382913); 0.3108 is the **30-seed mean** (0.310759) Table 3 displays. Both are post-M1 committed-CSV values (not stale). Closure is robust either way: 55.38% (paired base) / 55.56% (30-seed base) — matching the student's 55.4%/55.6%. This is a **deliberate matched-subset choice**, not an error.

Is this a blocker? The supervisor's rereview gated B1 (a committed sentence *contradicting* the cited doc: "found no cells moved" vs "40 moved") as a blocker. Q4 is a different class: 0.3113 and 0.3108 are **both correct for their respective samples** and **both present in the committed CSVs** — there is no contradiction, only an unexplained difference a reader cross-referencing Table 3 would notice. The student accepts adding the phrase "from its matched 5-seed mean 0.3113 (30-seed mean 0.3108; Table 3)." **This is a presentation-completeness fix (B3-class range/scope clarification), not a contradiction-blocker (B1-class).** It should land, but it does not disqualify the committed artifact.

### Q5 — Canonical-class qualifier for the day-2 family — **QUALIFICATION ACCEPTED; strength confirmed**

I independently re-ran the slack certificate over all 30 day-2-family instances (via the committed probe's own `probe()` functions): **120 (day, member) triples, 0 failures, worst slack−UB margin +4.127502 h** (`small2_n10_d2_p2_s109`, day 2, h1) — matching the student's +4.128 h to the digit, and confirming my own Round-2 finding (+4.13 h). **The genuinely-multi-day anchor is F7-clean** — a real strength the committed artifact does not currently document (the committed `tools/slack_certificate_probe.py` globs only `experiments/small_instances/`, not `small_instances_day2/`; I verified).

The student concedes: (a) extend the committed probe to cover both grids and commit both transcripts; (b) add the canonical-class qualifier to `tab:day2`'s caption (which currently says "exact optimum"/"heuristic gaps" without the qualifier `tab:exact` carries); (c) state the seed asymmetry (10 seeds/cell, one ALNS run/instance, worst 0.03% vs main-grid edge 5.90%). **Accepted.** Importantly, the committed §7-Q1 claim that the day-2 family "closes the scope gap" is **TRUE** (verified: 30/30 optima use day 2, F7-clean) — the gap is that the committed probe cannot reproduce the F7-cleanliness and the caption does not carry the qualifier. This is a reproducibility/presentation gap for a *true* claim, not a false claim. The student's fix makes a strength reproducible.

### C6 — Thin diversity base — acknowledged (no fix beyond committed)

The student acknowledges the step-function plateau is a *structural* theorem about g_j(D) (monotone feasibility as D crosses scaled min-distances — no cardinality claim), while the empirical "distance-sparse in [0.2,0.6]" reading is n=1 and labeled as such. The caption and §7-Q4 already disclose 1 small + 5 pilot per D_min. **Accepted as stated scope.** I re-verified the committed diversity math (exact vs ALNS slot-3 diff 0.00076 < 10⁻³; c3 = 0.20235 flat; −10.3%; pilot 5-seed means match) — sound.

---

## Blockers assessment

**Blockers (must-fix before acceptance): none.**

I applied the supervisor's rereview blocker criterion — "any remaining number/sentence that contradicts the artifact's own CSVs/evidence docs is gate-blocking" — to each Round-2 finding and found no contradiction:

- Q1/Q3: the committed §7-Q3 "coin flip on the tested cell (n40_d2_p2)" is **scoped and accurate**; the new multi-cell evidence broadens understanding but does not contradict the scoped committed claim. The "fairness-aware" framing is defensible in the objective-construction sense (λ_H affects outcomes, verified). Framing refinement, not a false claim.
- Q2: the pooled n=100 CI is **computed correctly** (verified); the committed text discloses the day-2 degeneracy and worst loss. Incomplete stratification, not a contradiction.
- Q4: 0.3113 (prose) and 0.3108 (table) are **both correct and both in the committed CSVs** for different samples; a deliberate matched-subset choice (confirmed). Under-explained, not contradictory. Closest to a blocker (B3-class) but does not meet the "contradicts own CSVs" bar.
- Q5: the committed "closes the scope gap" claim is **TRUE** (verified F7-clean); the gap is that the committed probe cannot reproduce it and the caption lacks the qualifier. Reproducibility/completeness for a true claim, not a contradiction.

**Nonblockers (conceded; accept-eligible once applied in a final pass):** all five Q1–Q5 cures, each small and demonstrated, plus the C6 scope acknowledgment (no fix needed).

---

## What I independently verified (not taken on trust)

| Student claim | My re-derivation/reproduction | Result |
|---|---|---|
| Multi-cell n60_d2_p2: full 0.5021, no-day-destroy 0.6506 (5/5 wins), combined 0.6175 | Reproduced from committed `E5_ARMS`, 5 seeds, direct `alns_solve` | **Exact (4 dp + per-seed)** |
| Multi-cell n40_d2_p4: full 0.6649, no-day-destroy 0.4768 (−15.7%), combined 0.6706 (+18.6%) | Reproduced from committed `E5_ARMS`, 5 seeds | **Exact (4 dp + per-seed)** |
| Edge WLT: interior 90/90 ties; edge ALNS 9/10 [59.6,98.2], g/l 8/10 [49.0,94.3] | Recomputed from `e1_exact.csv` | **Exact** |
| Q4: 0.3113 (5-seed) / 0.3108 (30-seed), closures 55.4%/55.6% | Recomputed from `e3_fairness.csv` + `e7_compute_control.csv` | **Exact** (55.38%/55.56%) |
| Q5: day-2 slack 120 triples, 0 fails, +4.128 h worst | Re-ran committed `probe()` over `small_instances_day2/` | **Exact** (0 fails, +4.127502 h) |
| z-classification stability baseline→adopted (Δ ≤ 0.04, labels unchanged) | Recomputed all 12 cells from committed e2 CSV | **Confirmed** (Δ ≤ 0.04, labels stable) |
| Production frozen at 21d2809 (only reviews/ at 37ec023) | `git diff --name-only 21d2809..37ec023` | **Confirmed** (no code/tests/data/CSVs) |

I did not re-run the full 1632-row reverify or the ~2.3h full-grid walls; those are plausibility-checked against the committed `rr_*.json` and `REV2_DETERMINISM.md` (whose 40-row drift + 315/315 adoption equality I read). The test suite (24/24, 75.1 s) I ran fresh in my questions phase; it carries forward unchanged (no production code touched between phases).

---

## Verdict reasoning

A Q1-aspirational artifact is acceptable when its committed claims are supported by its committed evidence and its advertised machinery works as described. At `21d2809`:

- **The science is sound and the committed numbers are correct.** Every headline statistic I recomputed (WLT CIs at n=100 and edge-only, Q2 z-classifications + dispersion + worst-loss, Q3 sweep + ablations, E5/E6/E7 arms, Q4 π values, exact table walls/nodes/U_D bounds/2.0000× ratio, day-2 family, F8 family, slack certificate) is exact. The two causal Round-1 overclaims (worst-day mechanism, "+42% recovers value") are explicitly retracted in the committed §7-Q2/Q3; the 9.8M brute-force claim is gone; the F8 checker crash is fixed (`inc = set()`, fixtures committed); byte-reproducibility is restored (`sorted(visited)`, determinism test green).
- **The advertised machinery works as described.** F8 is now exercised (44/44 pass, mandatory coverage, contradiction rows exit under the completeness pin); the checker's trust boundary is pinned (request-side λ/D_min/complete/k pins, exit-2 gate); the exact solver completes within the stated envelope with the canonical-class qualifier honestly naming the 8 unproven instances; ALNS is bit-reproducible post-M1. The worst-day operator is implemented and fires (12.85–18.90%) — it is neutral-to-harmful in effect, which the committed §7-Q3 discloses for the tested cell.
- **The residual Round-2 items are qualifications, not defects.** Q1/Q3 (framing + cell-dependent interaction), Q2 (stratified edge CI + 30-seed extension), Q4 (matched-subset phrase), Q5 (probe glob + caption qualifier) are completeness/qualification improvements with demonstrated, bounded cures. None contradicts the committed CSVs. The student produced new multi-cell evidence that I reproduced exactly, and corrected the record (the "coin flip" story is cell-specific) — the kind of self-correction the defense protocol rewards.
- **The "concession ≠ correction" principle does not mandate REJECT here.** That principle was applied in Round 1 to a committed artifact that *actively made false claims and broke an advertised path*. Here the committed artifact's claims are supported and its machinery works; the conceded items are improvements to an already-acceptable artifact. Applying the principle to completeness improvements would be a category error.

The closest candidate for a blocker is Q4 (B3-class prose/table mismatch). I judged it a nonblocker because both numbers are verified correct and present in the committed CSVs for different samples (a deliberate matched-subset choice, confirmed), so it is an under-explained correct pair, not a sentence that contradicts the artifact's own evidence — the specific class the supervisor's rereview gated. The one-phrase fix should land in the final pass, but the committed artifact is not disqualified by it.

---

## Revision items that should land in a final pass (none gate-blocking; all conceded, bounded, demonstrated)

1. **Q1/Q3:** Contribution-2/abstract neutrality reframe; multi-cell E5-extension CSV committed (not /tmp); §7-Q2 qualified as cell-dependent interaction. (New evidence reproduced; cures the framing gap.)
2. **Q2:** Stratified pooled + edge-only WLT CIs in `tab:wlt`/§7-Q1; edge extended to 30 seeds; wall-time rationale stated.
3. **Q4:** §7-Q3 phrase "from its matched 5-seed mean 0.3113 (30-seed mean 0.3108; Table 3)."
4. **Q5:** Extend `tools/slack_certificate_probe.py` to `small_instances_day2/`; commit both transcripts; add canonical-class qualifier + seed-asymmetry sentence to `tab:day2` caption.

A revised artifact applying these would clear the residual presentation gaps. The committed artifact at `21d2809` is already accept-eligible on the Q1 standard: claims supported by evidence, machinery working as described.

---

VERDICT: ACCEPT
