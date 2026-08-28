# Defense Round 2 — Judge 3 (Q1-journal editor / methodology & statistics) — Questions

**Artifact under review:** commit `21d2809` (frozen; identical artifact to `8d20bd0` — the only
diff is the added `reviews/supervisor_defense_r1_regate.md`). **Independently inspected:**
`paper/main.tex` (18 pp, verified), `paper/generated/{q1_exact,q2_scaling,q3_fairness,
q4_diversity}.tex`, `paper/references.bib`, `experiments/out/*.csv` (e1_exact 800, e2_pilot 384,
e3_fairness 360, e4_diversity 28, e5_operator 65, e7_compute_control 5, e1_day2 120, e_f8 44
rows), `experiments/run_all.py` / `gen_f8.py`, `tools/{slack_certificate_probe,
enumeration_accounting,verify_pilot_byte_identity}.py`, `data/PROVENANCE.md`, `SPEC_CORE.md`,
`tests/test_smoke_lead.py`, `experiments/out/{REV2_DETERMINISM,REV2_ROW_AUDIT,RUN_NOTES,
TRANSIENT_REPAIR}.md`, `experiments/out/rev2_logs/*`, `reviews/defense_r1_*` (prior cycle +
response), `reviews/supervisor_defense_r1_{revision,rereview,regate}.md`.
**Role:** FRESH strict Q1-aspirational methodology/statistics/evidence reviewer. I did not see
Round 1 in real time; I read the prior verdicts only to map what was retracted. Every load-bearing
number below was recomputed directly from the committed CSVs or reproduced against the committed
code/tests this session — not transcribed from prose or from the supervisor's rereview.
**Status:** QUESTIONS_ISSUED — no accept/reject decision; the student must answer before I render a verdict.

---

## Summary

The revision is substantively strong and unusually honest. The Round-1 overclaim set
(sample-size precision, missing dispersion, a causal mechanism attribution contradicted by the
authors' own ablations, a "+42% recovers value" search-dynamics confound, an unexercised F8 path
that crashed on first contact, a non-reproducible 9.8M brute-force claim, a hash-order
nondeterminism that falsified byte-reproducibility, and checker trust-boundary forgeries) is
retracted and cured, with the cures *applied* to the frozen artifact (not merely promised). I
re-derived every headline statistic and every table cell I sampled and found them exact. The
determinism story is told honestly — including the 40-row post-fix drift the authors did *not*
conceal. This is a credible "revise and resubmit" landing.

My fresh concerns are *not* about retracted overclaims; they cluster where the honest negative
results meet the paper's framing, where a corrected statistic still pools trivial and
non-trivial observations, and where a single representative cell carries the entire mechanism
and fairness narrative. None of these is a re-introduced defect; they are the residual tension
between what the evidence shows and how the paper titles, summarizes, and stratifies it.

---

## Strengths (independently recomputed this session)

1. **Determinism and the 40-row drift are told straight.** `spip/evaluate.py:253` is
   `for pid in sorted(visited)` (M1). I ran the suite: **24/24 green under `-W error::ResourceWarning`,
   75.1 s.** `REV2_DETERMINISM.md` states "Expectation was zero moved cells. Not met: 40 of 1,632
   rows moved," enumerates every moved row with the ULP→insertion-order-flip→trajectory-divergence
   mechanism, and documents adoption (rerun-vs-adopted equality 315/315). The §6 prose (B1 fix)
   now states *both* facts: the 1,632-row 1e-9 reproduction *and* the 40-row drift. A fresh reader
   who opens the cited doc is not misled. This is the discipline a Q1 gate asks for.

2. **The two causal overclaims are explicitly retracted in §7.** §7-Q2 now attributes the
   multi-day ALNS gap to "generic destroy-repair restructuring crossing the μ-valley … neither the
   worst-day *term* … nor the worst-day *operator* … is the driver," citing the combined arm
   (mean L1 0.8755, +117%). §7-Q3 now says "That magnitude is largely search dynamics, not
   recovered value … the stronger 'recover genuinely missed value' reading of round 1 is
   withdrawn." I re-derived the combined arm (E6: mean 0.8755, SD 0.0043, +117.2% over greedy
   0.4030) and the compute control (E7: 5 seeds, λ_H=0 utilitarian 0.3108→0.3829 at 5× iters,
   closure 55.6%) — both exact. The 9.8M brute-force sentence is gone; §7-Q1 rests on the 4-POI
   fixture, the U₁/U₂ accounting, and the checker.

3. **The corrected statistics recompute exactly.** `tab:wlt` n=100 Wilson CIs: I re-derived
   ALNS 99/100 → [94.55%, 99.82%]; greedy/local 98/100 → [93.00%, 99.45%] — exact, with the
   d1/d2 pairing (100 draws, exact L1/visits/μ identical 100/100, ALNS L1 identical 99/100). Q2
   dispersion: 8/12 significant (z≥2, sample SD), excluded cells `n40_d1_p4` z=0.76, `n60_d1_p4`
   z=0.96, `n20_d1_p4` z=1.57, `n20_d2_p2` tie — all match; **0/360 ALNS seeds strictly lose to
   greedy, worst per-seed diff 0.0** (B3 range +14.0%–+133.5% over the significant 8 confirmed).
   E5 paired: Δ mean −0.0087, SD 0.1729, min −0.359, max +0.354, ablated wins 14/30, 4 ties, firing
   12.85%–18.90% — exact.

4. **Two new verification families, both recomputed.** Day-2-binding (`e1_day2`): 30/30 exact
   optima use day 2 (10/10 per cell); ALNS gap mean 0.00%, worst 0.03% on `n6` — matches `tab:day2`.
   F8 (`e_f8`): 40 feasible + 4 contradiction, 44/44 pinned pass, mandatory coverage 40/40, ALNS-vs-exact
   mean 0.38%/worst 2.87%, n10_d2 ≤ 0.51 s — matches §7. The four contradiction rows exit under the
   `complete:true` pin (exit-2 gate), exactly as stated.

5. **Canonical-class exactness is scoped, not smoothed over.** The slack certificate names the 8
   unproven instances (`small_n10_{d1,d2}_p2_s{6,7,8,9}`, worst margin −0.3966 h); I confirmed the
   committed log asserts against exactly that list. §8's blanket statement ("none of the reported
   gaps are claimed against that wider class") covers all reported gaps. The bibliography is
   clean (22/22 cited, 0 undefined, 0 unused — I script-checked); latex is 0 Overfull, 0
   Underfull, 18 pages, byte-identical PDF after rebuild. B1/B2/B3 and N1–N6 land at the exact
   flagged lines (I read each).

6. **Bonus I verified independently:** the day-2-binding family is *fully canonical-certified*. I
   ran the slack check on all 30 day-2 instances: **0 F7-live failures, worst margin +4.13 h**
   (slack > UB everywhere). So the genuinely multi-day anchor is also F7-clean — a stronger result
   than the main grid, which the paper does not currently document (see C5).

---

## Concerns (exact, with evidence)

### C1 — The "Fairness-Aware ALNS" headline outruns the evidence that the specializations add value
The title, abstract, and Contribution 2 headline a "fairness-aware ALNS … with … worst-day destroy
operators." But the two model-specific specializations are *measured null* on the only cell where
either is ablated (`n40_d2_p2`): the worst-day objective term (λ_D) is negative (Q3: removing it
*improves* ν +5.0%, utilitarian +3.5%, μ +1.5%); the worst-day destroy operator is a per-seed coin
flip (E5: mean Δ −0.0087, SD 0.1729, 14/30 ablated wins, 4 ties). The combined arm E6 (λ_D=0 *and*
no day-destroy, λ_H=1) retains the full +117% gap over greedy — i.e. **ALNS with zero worst-day
machinery beats greedy by the same margin as full ALNS.** §7-Q2 accordingly attributes the gap to
"generic destroy-repair." So the evidence supports "standard ALNS beats a myopic greedy baseline
on multi-day cells," and the one piece of "fairness-aware" machinery that works at all is the λ_H
*objective term* acting as a search signal (Q3, downgraded) — not the algorithmic operators that
distinguish the contribution from Røpke-Pisinger. The paper reports all of this honestly in §7; the
tension is that the title/abstract/Contribution 2 framing still reads as a positive algorithmic
contribution rather than "a standard ALNS baseline plus a λ_H term, with the novel operators
evaluated and found inert."

### C2 — The n=100 tie-rate CI pools 90 trivial draws with 10 envelope-edge draws; the edge has 10 seeds, not 30
The 100 "independent draws" decompose as **30 each for n∈{6,7,8} (all 100% ties — inside the
envelope where every heuristic matches exact) + 10 for n=10** (seeds 1–10 only, where *every*
loss occurs). I recomputed the *envelope-edge-only* (n=10) Wilson CIs: ALNS 9/10 → [59.6%, 98.2%];
greedy/local 8/10 → [49.0%, 94.3%] — far wider than the pooled [94.55%, 99.82%] / [93.00%, 99.45%].
The pooled interval is dominated by 90 guaranteed-tie draws; the scientifically meaningful
agreement — at the envelope edge where the gaps are nonzero — is 9/10 (ALNS), 8/10 (greedy/local).
Compounding this, the hardest cell (`n=10`, 8.67–17.55 s per exact solve) has the *fewest* seeds
(10 vs 30 for n≤8), so the edge CI is widest exactly where it matters most. The paper reports the
worst loss (5.90%) and the day-2 degeneracy, but the single pooled n=100 CI presents the
verification as tighter than the edge-only evidence supports.

### C3 — The entire mechanism and fairness narrative rests on one representative cell
Q3 (λ_H sweep) is on `n40_d1_p2` + `n40_d2_p2`; E5 (operator ablation), E6 (combined arm), and E7
(compute control) are all on `n40_d2_p2` alone. The "generic destroy-repair crossing the μ-valley"
mechanism and the "ν gradient steepens the acceptance landscape / search signal" reading are each
drawn from n=1–2 cells. The other 10 pilot cells — including the n60 cells (ALNS +58.9%/+18.9% over
greedy) and the p4 cells (where ALNS is within seed noise on `n40_d1_p4`/`n60_d1_p4`) — carry no
ablation. The generalizability of the central qualitative conclusions is therefore untested across
size and party dimension.

### C4 — A prose/table number mismatch on the e7 control base
§7-Q3: "re-running the λ_H=0 cell at 5× iterations … lifts its mean utilitarian sum from **0.3113**
to 0.3829." Table 3 (`q3_fairness.tex`) reports the same λ_H=0 (`n40_d2_p2`) utilitarian mean as
**0.3108**. I recomputed: 0.3113 is the *5-seed* (seeds 0–4, 2000-iter) mean — the correct matched
baseline for the controlled 5×-compute comparison — while 0.3108 is the *30-seed* mean the table
displays. Both are correct for their sample; the prose does not flag that 0.3113 is a 5-seed subset,
so a reader cross-referencing the table sees the same cell quoted as two different numbers. (The
closure is robust either way: 55.4% vs 55.6%.) This is the exact class of prose-vs-own-evidence
gap the supervisor gated B1/B3 for; it is small but real.

### C5 — The canonical-class qualifier is asymmetric: it names the main grid but not the day-2 family
`tools/slack_certificate_probe.py` globs only `experiments/small_instances/small_n*_d*_p2_s*.json`
(the 200 main-grid instances, seeds 1–10). It does *not* cover the 30 day-2-binding instances
(seeds 101–110) that §7-Q1 says "close the scope gap." I ran the same slack check on the day-2
family: it passes (0 F7-live failures, worst margin +4.13 h) — so the multi-day anchor is in fact
canonical-certified, which is a genuine strength (see Strength 6). But (a) a reader cannot verify
this from the committed tool, and (b) `tab:day2`'s caption says "exact optimum"/"heuristic gaps"
without the canonical-class qualifier that `tab:exact`'s caption carries explicitly ("the n=10
rows' gaps are canonical-class gaps"). §8's blanket covers it, but the named, reproducible
qualifier is present for the (degenerate, single-day) main grid and absent for the (genuinely
multi-day) family where it would carry more weight.

### C6 — The diversity claims rest on a thin, disclosed base
"100% satisfaction" is over 1 small seed + 5 pilot seeds per D_min (disclosed in the caption and
§7-Q4). The step-function plateau structural claim (§4.5, "c3 = 0.20235 across D∈{0.2,0.4} …
derived structure, not anecdote") is illustrated by a *single* small exact instance
(1.9696→1.7672). I reconfirmed the arithmetic (exact π3 1.767203 vs ALNS 1.766442, diff 0.00076 <
10⁻³; c3 = 0.20235 flat; −10.3% drop) — the math is sound and the step-function property of g_j is
general — but the empirical "distance-sparse in [0.2,0.6]" reading is n=1. The pilot diversity
cost ("7% L1 reduction of the third alternative" at D_min=0.6) is 5 seeds on one cell.

---

## Questions the student must answer

**Q1 (novelty vs. the measured-inert specializations).** E5 shows the worst-day destroy operator
is a per-seed coin flip (mean ≈ 0, 14/30 ablated wins), and E6 shows the combined "no worst-day
machinery" arm (λ_D=0 *and* no day-destroy, λ_H=1) retains the full +117% gap over greedy on
`n40_d2_p2`; §7-Q2 accordingly credits "generic destroy-repair." What empirical evidence
distinguishes the paper's "fairness-aware ALNS" (Contribution 2, with the worst-day destroy
operator as the named algorithmic novelty beyond Røpke-Pisinger) from "a standard ALNS plus a λ_H
objective term" on any cell? If the only fairness mechanism that affects outcomes is the λ_H
*objective term* (acting as a search signal, per Q3), should Contribution 2 and the title be
reframed so the headline matches the evidence (e.g., "a place-based model and an exact-verification
methodology, with an ALNS baseline whose worst-day specializations are evaluated and found
neutral"), or is there a cell/measurement I have not seen where the worst-day operator is the
driver?

**Q2 (the n=100 CI pools trivial and envelope-edge draws; the edge has 10 seeds).** I decomposed
the 100 independent draws: n∈{6,7,8} contribute 30 each (all 100% ties — inside the verification
envelope) and n=10 contributes 10 (seeds 1–10 only), where every loss occurs. The envelope-edge-only
Wilson CIs are ALNS 9/10 → [59.6%, 98.2%] and greedy/local 8/10 → [49.0%, 94.3%], materially wider
than the pooled [94.55%, 99.82%] / [93.00%, 99.45%] the paper reports. (a) Does the paper agree the
pooled n=100 CI is dominated by 90 guaranteed-tie draws, and would it report the envelope-edge
agreement (and its CI) separately so the verification strength is not overstated? (b) Why does the
hardest cell (n=10) carry the *fewest* seeds (10 vs 30 for n≤8)? Is this purely a wall-time
constraint, and if so why not state it? (c) Given the worst loss (5.90%) is a single n=10 seed,
what is the planned seed budget to narrow the edge CI?

**Q3 (single-cell mechanism and fairness conclusions).** The "generic destroy-repair crossing the
μ-valley" mechanism (§7-Q2) and the "ν gradient steepens the acceptance landscape / search-signal"
reading (§7-Q3) are each drawn from one representative cell (`n40_d2_p2`, with the λ_H sweep also
on `n40_d1_p2`). E5/E6/E7 are all on `n40_d2_p2`. (a) Run (or cite) the E5 operator ablation and
the E6 combined arm on at least one n60 cell and one p4 cell, and report whether the operator
neutrality and the "no-worst-day-machinery retains the gap" findings hold outside `n40_d2_p2` —
particularly on the p4 cells where ALNS is within seed noise. (b) If the mechanism narrative does
not replicate, should §7-Q2 qualify the "generic destroy-repair" attribution as cell-specific rather
than general?

**Q4 (the 0.3113 vs 0.3108 prose/table mismatch).** §7-Q3 quotes the e7 control base as 0.3113,
but Table 3 reports the same λ_H=0 (`n40_d2_p2`) utilitarian mean as 0.3108. I recomputed: 0.3113
is the matched 5-seed (0–4) 2000-iter mean and 0.3108 is the 30-seed 2000-iter mean the table
displays — both correct for their sample. (a) Confirm this is a deliberate controlled-comparison
choice (matched 5 seeds) and not a stale pre-M1-fix value. (b) Add a phrase in §7-Q3 (e.g., "from
its 5-seed mean 0.3113") so a reader cross-referencing Table 3 does not see the same cell quoted as
two different numbers — the exact prose-vs-own-evidence consistency the B1/B3 fixes established.

**Q5 (extend the canonical-class qualifier to the day-2 family; caption consistency).** The slack
certificate (`tools/slack_certificate_probe.py`) covers only the 200 main-grid instances; it does
not cover the 30 day-2-binding instances that §7-Q1 says "close the scope gap." I ran the same
check on the day-2 family and it *passes* (0 F7-live failures, worst margin +4.13 h) — so the
multi-day anchor is canonical-certified, a genuine strength the paper currently does not document.
(a) Extend the committed probe (or a sibling) to `experiments/small_instances_day2/` and commit
the transcript, so the day-2 family's canonical-class status is reproducible rather than asserted
by me. (b) `tab:day2`'s caption says "exact optimum"/"heuristic gaps" without the canonical-class
qualifier that `tab:exact`'s caption carries; add the qualifier (or a pointer to §4.4/§8) for
caption consistency. (c) Separately: the day-2 family uses 10 seeds/cell with one ALNS run per
instance — is that seed budget adequate to claim the family "closes the scope gap," and should
the worst-edge gap (0.03%) be read against the main-grid edge worst (5.90%) with that asymmetry
stated?

---

STATUS: QUESTIONS_ISSUED
