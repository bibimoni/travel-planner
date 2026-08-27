# Defense Round 1 — Judge 3 (methodology / statistics) — Verdict

**Artifact evaluated:** commit `0ce925b` (production frozen). **Answers evaluated:** `reviews/defense_r1_answers.md` (commit `31b53f6`, review-only).
**Role:** same Q1-aspirational methodology/statistics/evidence reviewer who issued `reviews/defense_r1_judge3_questions.md` (concerns C1–C7, questions Q1–Q6).
**Verification:** every load-bearing number below was recomputed from the committed CSVs or reproduced against the committed code; probe claims the student ran in `/tmp` are evaluated on consistency with the committed data, not re-run.

---

## Overall

The student's answers are **exemplary in honesty and self-correction**: 17 concessions in the concession matrix, two brand-new defects found *while probing my questions* (a checker crash on the F8 path I flagged as unexercised, and a hash-order nondeterminism that falsifies the byte-reproducibility claim), and a concrete, small revision plan for each. The scientific core — the place-based model, the canonical-schedule exactness scoping, the specified-endpoint hardness reduction, the honest negative results on the worst-day machinery — survives intact, and the student's own recomputations (which I re-derived) confirm my concerns precisely where they were right and rebut them precisely where I over-read.

The verdict turns on a single distinction the defense protocol forces: **the committed artifact at `0ce925b` still contains the overclaims and the latent defects; the fixes are specified and demonstrated but deliberately not applied.** A strict Q1 gate asks whether the artifact *as committed* meets the bar. It does not — but the gap to acceptance is short, and every blocker has a demonstrated cure.

---

## Per-question assessment

### Q1 — Verification scope & true sample size (C1) — **ANSWERED; concession correct**
The student concedes both parts and I verified them:
- **True independent n = 100.** I re-derived the d1/d2 pairing independently (100 pairs, exact L1/visits/μ bit-identical in all 100; ALNS d1=d2 in 99/100). The student's recomputed Wilson score CIs at n=100 are **exactly correct** (I re-derived with the proper formula): ALNS 99/100 → [94.55%, 99.82%]; greedy/local 98/100 → [93.00%, 99.45%]. The committed `tab:wlt` n=200 CIs ([97.2%, 99.9%] / [95.0%, 99.2%]) are indeed over-precise by ~√2, exactly as I flagged. The ordering (ALNS above baselines) survives at the honest n.
- **Day 2 degenerate.** Confirmed: 0/100 exact optima use day 2. The student's diagnosis (μ makes second-day extensions value-destroying) matches mine.
**Verdict on Q1:** the committed table overstates precision and the §7-Q1 anchor misrepresents its scope (single-day, not multi-day). Cure = restate CIs at n=100 + scope sentence + day-2-binding generator family (revision). **Blocker until applied** (the overclaim stands in the committed text).

### Q2 — Dispersion for Q2 (C2) — **ANSWERED; my concern partly overstated, partly confirmed**
The student supplied the full recomputed table. I verified the strongest counter-claim independently: **0 of 360 ALNS seeds strictly lose to greedy anywhere in the grid** (42 ties, worst per-seed loss 0.000000). My original wording ("30% of ALNS seeds fail to beat greedy") was loose — on the two noise cells the seeds *tie* greedy (saturated budget), they do not lose. The student's restatement ("no seed ever strictly loses to greedy; 8/12 significant, 2 within noise, 1 disclosed tie") is the correct, defensible framing. My core point — that the committed `tab:scaling`/`fig_scaling` show no dispersion and two cells are within seed noise (z ≈ 0.76, 0.96) — stands and is conceded.
**Verdict on Q2:** committed display omits dispersion and the "11 of 12" wording is over-strong. Cure = SD columns + error bars + restated claim (revision). **Blocker until applied** (display overclaim stands).

### Q3 — Worst-day mechanism contradiction (C3) — **ANSWERED; concession is the correct cure**
The student executed the missing combined ablation (λ_D=0 **and** operator removed) in `/tmp`: mean L1 0.8753 on n40-d2-p2 vs greedy 0.4030 = **+117%**, i.e. the multi-day gap **persists with zero worst-day machinery**. This is consistent with the committed data (E3 λ_D-off panel mean 0.8744 ≈ full ALNS 0.9410). The student retracts the §7-Q2 "mechanism = worst-day term" sentence and attributes the gap to generic destroy-repair — exactly the resolution my question demanded.
**Verdict on Q3:** the committed text makes a causal attribution contradicted by the student's own ablations. Cure = retraction + replacement sentence (revision). **Blocker until applied** (contradictory sentence stands).

### Q4 — "+42% fairness recovers value" (C4) — **ANSWERED; concession is the correct cure**
The student ran a 5×-iteration control on the λ_H=0 cell: utilitarian mean rises 0.3112 → 0.3829 from compute alone (23 of 42 points close), confirming the search-dynamics confound. The residual gap to λ_H=4 (0.4405) is consistent with a weaker "ν gradient improves search trajectories" reading. The student withdraws the "recover genuinely missed value" claim.
**Verdict on Q4:** the committed text asserts a causal claim (value recovery) the data does not support at the reported compute budget. Cure = downgrade (revision). **Blocker until applied** (overclaim stands).

### Q5 — F8 unexercised (C5) — **ANSWERED; concession correct, AND the student found the bug I predicted**
I verified the new defect the student disclosed: `spip/checker.py` line 269 `inc = {}` (dict) then line 272 `inc.add(...)` → `AttributeError` on any instance with a non-empty `incompatible_with`, even if the pair is never visited. This is a genuine first-contact crash on the exact constraint class I flagged as unexercised — the textbook risk of untested code on an advertised contribution. It fails loud (exit 1, empty stdout), never silently, so committed rows are unaffected, but the path is broken. The student also probed the evaluator/enumerator on a mandatory+incompatible instance (0.06 s, within envelope) and confirmed feasibility-NP-hardness blow-up is unprobed (stated as inference).
**Verdict on Q5:** the contribution list advertises F8; the committed checker crashes on it; no instance or test exercises it. Cure = scope the contribution to "implemented and checked, not empirically exercised" + `inc = set()` + F8 fixtures (revision). **Blocker until applied** (advertised-but-crashing path).

### Q6 — Provenance + unreproduced cross-check (C6) — **ANSWERED; (a) data clean, (b) retracted**
- **(a)** I verified the committed `e3_fairness.csv` records the ablation as `(λ_H=1.0, λ_D=0.0)`, the current `phase_e3` takes a fresh config copy (commit `6da5e46`), and `RUN_NOTES.md` already carries a "Lead reconciliation addendum" marking anomaly 1 **RESOLVED** with "Do not cite first-run E3 numbers anywhere" (line 112). So my concern that the headline Q3 ablation was confounded by λ_H=4 is **unfounded against the data** — the CSV is correct. The residual issue is purely that the anomaly *body* still reads "Reported as-is, NOT patched" without an inline superseded marker; a reader who stops at the paragraph is misled. The student's "[SUPERSEDED]" prepend is the right minimal fix.
- **(b)** I confirmed the 9.8M-eval n=10 brute-force script is not in the repo (only the 4-POI single-member fixture exists). The student retracts the "to five decimals" sentence. Correct.
**Verdict on Q6:** (a) doc-only nit (the data is clean); (b) the committed text makes a non-reproducible cross-check claim. Cure = marker prepend + sentence retraction (revision). **(b) is a blocker until applied; (a) is a nonblocker.**

### C7 — Minor claim–evidence patches — **ANSWERED; all conceded**
Verified: μ ablation is 0.69% not "sub-0.5%" (I confirmed 0.1501→0.1511); "coincide to the third decimal" is borderline (1.7672 vs 1.7664 differ at digit 3); Q4 satisfaction rests on 1+5 seeds; 6/28 bib entries uncited. All text/bib edits, conceded.
**Verdict:** nonblockers, text-only.

---

## Cross-judge note (affects this verdict's evidence-integrity view)

Although Judge 2 owns the software/reproducibility file, two of that file's findings bear directly on methodology/evidence integrity and I verified them:
- **D1 hash-order nondeterminism** (`set(seen.keys())` iteration → float summation order varies by `PYTHONHASHSEED`). I confirmed the site (`spip/evaluate.py` `visited = set(...)`) and the student's demonstration that fresh processes alternate L1 (`1.5098344775926549` ↔ `…553`). This means the committed CSV objective columns are **hash-seed-variant-dependent**, and SPEC §6(b)/§8's "byte-reproducible" claim is **literally false as committed**; the committed `TestDeterminism` passes only because `smoke_instance`'s sums are order-insensitive. One-line fix (`sorted(visited)`) demonstrated. This bears on my statistics domain because it means the reported means/SDs ride a specific hash-seed variant — the order noise is sub-1e-9 and does not change any displayed conclusion, but the *discipline claim* is false.
- **Checker trust-boundary forgeries** (empty plans + `status:infeasible` on a feasible instance → exit 0; triplicated plans with metadata floor edited to 0.0 → exit 0). The checker is a headline methodology contribution ("every experiment passes through it"); a checker that accepts forgeries undercuts the audit guarantee the paper leans on.

Both are real, both have demonstrated one-line/one-paragraph cures, both are unapplied in `0ce925b`.

---

## Blockers (must-fix before acceptance) vs nonblockers

**Blockers — the committed artifact `0ce925b` overclaims or breaks an advertised path:**
1. **Q1 sample-size overclaim:** `tab:wlt` CIs computed at n=200 (over-precise by ~√2); §7-Q1 anchor presented as multi-day verification when it is effectively single-day. *(Cure: n=100 CIs + scope sentence — student computed both.)*
2. **Q2 dispersion + "11 of 12" overclaim:** no SD/CI in `tab:scaling`/`fig_scaling`; two cells within seed noise unmarked. *(Cure: SD columns + error bars + 8/12 restatement — student computed the table.)*
3. **Q2 mechanism attribution:** §7-Q2 credits the worst-day term for the ALNS gap, contradicted by the student's own Q3/E5 ablations (+117% persists with zero worst-day machinery). *(Cure: retraction + replacement — student supplied the replacement.)*
4. **Q4 "+42% fairness recovers value":** causal claim confounded by λ_H=0 under-optimization (23/42 points close from compute alone). *(Cure: downgrade to gradient-as-search-signal — student supplied the probe and replacement.)*
5. **Q5 F8 checker crash:** `inc = {}` then `inc.add(...)` — advertised contribution path crashes on first contact. *(Cure: `inc = set()` + fixtures — student found the bug.)*
6. **Q6(b) 9.8M brute-force cross-check:** non-reproducible claim in the committed text. *(Cure: retract; rest on the 4-POI fixture — student retracted.)*
7. **Cross-judge: byte-reproducibility literally false** (D1 hash-order nondeterminism) and **checker forgeries accepted** — both falsify headline methodology/reproducibility claims in the committed artifact. *(Cures demonstrated.)*

**Nonblockers (cured by concession; accept-eligible once applied):**
- F8 "implemented not exercised" scoping (text).
- Q1 day-2-binding generator family (improvement, not required to de-overclaim).
- RUN_NOTES "[SUPERSEDED]" marker (doc-only; data already clean).
- C7 numeric/bib patches (μ 0.69%, "third decimal", satisfaction base, 6 dead bib entries).

---

## Verification summary (what I independently confirmed)

| Claim (student) | My re-derivation | Result |
|---|---|---|
| Wilson CIs n=100: ALNS [94.55%,99.82%], g/l [93.00%,99.45%] | Recomputed with correct formula | **Exact match** |
| n=200 CIs over-precise ~√2 | Recomputed n=200 vs n=100 | **Confirmed** |
| 0/360 ALNS seeds strictly lose to greedy; 42 ties; worst loss 0.000000 | Recomputed from `e2_pilot.csv` | **Exact match** |
| E5 paired ΔL1: mean +0.0011, min −0.357, max +0.360, 13/30 ablated wins, 5 ties | Recomputed from `e5_operator.csv` | **Match** (SD 0.1763 population / 0.1793 sample — student used sample SD) |
| Checker F8 `dict.add` crash | Read `spip/checker.py:269-272` | **Confirmed** (`inc = {}` → `inc.add`) |
| E3 ablation row config = (λ_H=1.0, λ_D=0.0) | Recomputed from `e3_fairness.csv` | **Confirmed** (Counter: 30+30) |
| RUN_NOTES anomaly 1 already marked RESOLVED | Read lines 104-116 | **Confirmed** (addendum + "Do not cite first-run E3") |
| Day 2 never used in exact optima (0/100) | Recomputed in round 1 | **Confirmed** |
| 9.8M brute-force script absent from repo | grep | **Confirmed** (only 4-POI fixture) |

No student recomputation I checked was wrong; one was more precise than my round-1 note (the "no seed strictly loses" reframe corrects my loose wording).

---

## Verdict reasoning

A Q1-aspirational artifact is acceptable when its committed claims are supported by its committed evidence and its advertised machinery works as described. Here:

- **The science is sound.** The model, the canonical-schedule exactness scoping, the specified-endpoint hardness reduction, and the honest negative results are all defensible and the student defended them with new derivations (Prop. 1 induction, Prop. 2 unit reconciliation, the combined worst-day ablation, the 5×-iteration control).
- **The committed artifact overclaims and has latent defects.** Seven blockers stand in `0ce925b`: four empirical overclaims in the committed text (Q1 precision/scope, Q2 dispersion + "11/12", Q2 mechanism, Q4 "+42%"), one non-reproducible cross-check claim (Q6b), one crashing advertised path (Q5 F8), and two cross-judge reproducibility/checker-trust defects (D1, forgeries). Each is a real defect, not a misreading, and the student concedes every one.
- **Every blocker has a demonstrated, small cure.** The student supplied the corrected numbers, the replacement sentences, the one-line code fixes, and the probes — but the defense protocol froze production, so none are applied.

The distinction that decides this: **concession is not the same as correction.** A paper that *will* retract an overclaim is not yet a paper that *has* retracted it; a checker that *will* be fixed is not yet a checker that *passes on F8*. For a strict Q1 gate on the artifact-as-committed, the overclaims and the crashing path are disqualifying until the cures land. The revision list is short, concrete, and the student has already done the analytical work for each — so this is a "revise and resubmit," not a "fundamentally flawed." A revised artifact that applies the seven blocker cures (plus the nonblocker text/bib patches) would be accept-eligible on re-review.

---

## VERDICT: REJECT
