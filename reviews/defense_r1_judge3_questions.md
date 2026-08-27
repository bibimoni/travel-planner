# Defense Round 1 — Judge 3 (Q1-journal editor / methodology & statistics)

**Artifact under review:** commit `0ce925b` (camera-ready nits on top of Round-1 revision `3a19b97` + errata `86bab62`).
**Independently inspected:** `paper/main.tex` (15 pp, verified) + `paper/generated/*.tex`, `paper/references.bib`, `experiments/out/*.csv` (e1 800, e2 384, e3 360, e4 28, e5 60 rows), `experiments/run_all.py` / `gen_small.py`, `experiments/small_instances/` (200 files), `data/instances/` (pilot grid), `data/PROVENANCE.md`, `SPEC_CORE.md`, `tests/test_smoke_lead.py` (14/14 pass), `reviews/{supervisor_round1,supervisor_round2,student_response_round1}.md`, `experiments/out/{RUN_NOTES,REV1_LOCAL,TRANSIENT_REPAIR}.md`.
**Role:** strict Q1-aspirational methodology/statistics/evidence reviewer. Numbers below were recomputed directly from the raw CSVs, not taken from prose.
**Status:** QUESTIONS ISSUED — no accept/reject decision; the student must answer before I render a verdict.

---

## Summary

The engineering and provenance scaffold is genuinely strong: a real ODbL OSM snapshot with a per-field truth table, a no-shared-codepath independent checker (1512/1512 row pass), a complete-enumeration exact solver with live pruning, byte-reproducible seeded ALNS, a lexicographic-feasibility stance, and honest negative-result reporting on two of the headline specializations. The Round-1 defect list (invalid hardness proof, non-airtight exactness, lexicographic violation by local search, degenerate Wilcoxon, unperformed ablation, prose-only D=2 claim, matrix-cost deviation, empty-day ambiguity) is closed with evidence I re-derived.

My independent concerns are *different* from the supervisor's and cluster around **evidence sufficiency and statistics for the empirical claims, a degeneracy in the verification set, two un-exercised constraint classes, and causal/interpretive prose that outruns the displayed evidence.** Several of the paper's strongest empirical claims rest on (i) an effective sample size smaller than the one reported, (ii) point estimates of means with no displayed dispersion, (iii) an exact-verification "anchor" that never exercises the multi-day machinery it is meant to certify, and (iv) a negative ablation that undercuts the mechanism the Q2 narrative names.

---

## Strengths

1. **Reproducibility discipline.** One-command-per-phase pipeline, raw CSVs + manifests + run logs preserved, `--phase aggregate` regenerates the exact committed `q*.tex`, checker pass column on every row, 14/14 unit tests (incl. an independently brute-forced 4-POI fixture and a byte-determinism test). This is Q1-grade.
2. **Data honesty.** Real OSM identities/coordinates, labeled-synthetic preferences/windows/fees/capacities/fatigue, ODbL attribution, a coverage-caveats section (`opening_hours` 9/61, `wheelchair` 1/61, "unknown treated as accessible" disclosed as a policy choice). `data/PROVENANCE.md` is exemplary.
3. **Honest negative results on the novel machinery.** The worst-day objective term (λ_D) is reported as null-to-negative on the budget-bound 2-day cells, and the worst-day destroy operator is reported neutral (E5). Keeping both in the model while flagging the calibration as open work is the right scientific posture.
4. **Canonical-schedule exactness scoping.** After the Round-1 fix, the abstract, §4.4, and §8 are consistent that the enumerator is exact over canonical schedules, with the ψ=0 / departure-independent condition and the conservative error direction stated; no tolerance bound is falsely claimed.
5. **Hardness proof.** The specified-endpoint s–t Hamiltonian-path reduction on the 1–2 metric completion (B = 2n−3, distinct bases via `end_base_fixed`) is correct on re-derivation; the parenthetical correctly explains why the closed-depot co-location variant is unfixable under visit-once.

---

## Concerns (exact, with evidence)

### C1 — The Q1 "200 verification runs" are 100 independent observations; the multi-day structure is degenerate in the verification set
I paired the d1 and d2 exact rows of every small instance (100 pairs). For **all 100** pairs the d1 and d2 exact optima are bit-identical in L1, visit count, and μ (`e1_exact.csv`: `diff_L1=0/100, diff_visits=0/100, diff_μ=0/100`). Exact mean visits are 6.66 for both d1 and d2 (range 2–10, n=100 each). **The 2-day optimum never uses day 2.** The small-instance generator gives the d2 variant a larger money budget (520 vs 300) and a free second day, yet the worst-day term μ makes every second-day extension value-destroying, so the optimum collapses to the 1-day plan. Consequences:
- The "exact small-instance verification" that anchors every heuristic optimality gap certifies an **effectively single-day** problem. The multi-day machinery central to the paper (worst-day μ, day chaining, used-days semantics) is *degenerate* across the entire verification set.
- The "200 verification runs" are ~100 independent observations doubled. The Wilson tie-rate CIs in `tab:wlt` (e.g., ALNS 199/200 [97.2%, 99.9%]) are computed over n=200 but rest on ~100 independent instances; the CIs are over-precise. (The 4 losses are instances s3 and s9 of n10, each appearing once in d1 and once in d2 → 2 independent losing instances, not 4.)
- ALNS d1/d2 L1 is identical for 99/100 pairs — so the one divergent ALNS seed is the only genuinely "2-day" heuristic datapoint in the whole E1 grid.

### C2 — No dispersion is displayed for the central Q2/Q3/Q4 mean comparisons; two "domination" cells are within seed noise
`tab:scaling` reports ALNS means over 30 seeds against deterministic greedy/local with **no SD/CI**. Recomputing from `e2_pilot.csv`:
- `n40_d1_p4`: ALNS mean 0.3963, SD 0.0189 → only **0.77 SD above greedy** (0.3818); **9 of 30 (30%)** ALNS seeds produce a plan **no better than the trivial greedy baseline**.
- `n60_d1_p4`: ALNS mean 0.2728, SD 0.0145 → **0.98 SD above greedy**; 3 of 30 (10%) tie or lose to greedy.
- `n20_d1_p4`: ALNS 1.59 SD above greedy (marginal).
So "ALNS dominates both baselines on 11 of 12 cells" is, on at least 2–3 party-4 single-day cells, **not statistically separable** from the deterministic baseline. The displayed evidence cannot show this. (The figures plot only means: `fig_scaling` bars and `fig_fairness` lines have no error bars, though 30-seed dispersion exists in the raw CSVs.)

### C3 — The novel specializations are empirically null, yet Q2 attributes the ALNS advantage to one of them
Q3's objective-term ablation (λ_D 0.5→0 at λ_H=1 on n40-d2-p2) reports that **removing** the worst-day term slightly **improves** all measures (ν 0.4150→0.4359, utilitarian 0.4238→0.4385, μ 0.2043→0.2074). E5 reports the worst-day destroy operator is neutral (L1 0.8317 vs 0.8306; μ difference **0.69%** — see C7). Yet §7 Q2 says: *"The mechanism is visible: with the worst-day term active, single-move local search gets trapped … while destroy-repair restructuring crosses that valley,"* crediting the worst-day term for the large ALNS-over-greedy gap. On `n40_d2_p2` greedy visits **6 POIs** while ALNS visits **15.5** — greedy's myopia (it refuses second-day insertions that lower μ) is the real driver, and that is overcome by generic destroy-repair, *not* by the worst-day operator (which E5 shows is neutral). The Q2 causal attribution is inconsistent with the Q3/E5 ablations.

### C4 — The +42% utilitarian "fairness recovers value" claim is a search-dynamics confound
On n40-d2-p2 the utilitarian sum rises **+42%** as λ_H goes 0→4 (0.3106→0.4405), interpreted as *"the accessibility-restricted member is underserved enough by pure L1-sum maximization that fairness-guided moves recover genuinely missed value."* An equally-plausible alternative: at λ_H=0 the objective landscape is flatter (only utilitarian + 0.5μ), so ALNS under-optimizes (mean 0.3761, SD 0.0335 — the **highest** ν-spread of any cell), and the steeper ν gradient at higher λ_H merely gives the search better signal to escape that poor basin. The paper asserts a fairness-utility *synergy* without the controlled comparison (λ_H=0 with more iterations/restarts, or a longer time budget) that would separate "fairness recovers value" from "λ_H=0 ALNS is under-optimized."

### C5 — F8 (mandatory + incompatibility) is implemented and motivating, but never exercised by any instance or test
`SPEC_CORE.md` defines F8; the §2 related-work uses mandatory+incompatible+service-time NP-completeness (TOP-ST-MIN) to motivate constraint tiering and exact verification; the contribution list advertises "mandatory and incompatible places." Yet **no instance — small or pilot — sets `mandatory=true` or `incompatible_with`** (0/200 small, 0/10 pilot; `grep -l '"mandatory": true'` returns none), and no test exercises F8. So the constraint class that the paper invokes as the thing that "changes the game fundamentally" is absent from all data; F8 is untested code.

### C6 — Provenance inconsistency on the central Q3 ablation, and an un-reproduced n=10 cross-check
- **(a) Stale RUN_NOTES vs CSV/code.** `experiments/out/RUN_NOTES.md` anomaly 1 states that the λ_D-off ablation was run at λ_H=4.0 (a sticky-config inheritance), reported "as-is, NOT patched." But `e3_fairness.csv` records that ablation as `lambda_member=1.0, lambda_day=0.0`, and the current `phase_e3` code takes a fresh `orig_inst["config"]` copy per grid point (no inheritance). So the committed disclosure contradicts the committed data and code. A reader relying on RUN_NOTES would conclude the headline Q3 ablation is confounded by λ_H=4.
- **(b) Un-reproduced n=10 brute force.** §7 Q1 claims the enumerator's n=10,D=1 optimum "equals a fully independent brute force (9.8M-eval replay sharing no code) to five decimals." The only committed brute-force artifact is a **4-POI single-member** fixture (`test_exact_matches_bruteforce_and_n1_semantics`, L1=2.1667). The 9.8M-eval n=10 script is not in the repo; the claim is not reproducible from the artifacts.

### C7 — Minor claim–evidence mismatches
- Q3 operator ablation: the prose says "sub-0.5% differences in μ and ν," but the μ difference is **0.69%** (0.1501→0.1511); only L1 (0.13%) and ν (0.24%) are sub-0.5%.
- Q4 small cell: "the exact and ALNS third alternatives coincide to the third decimal" — at D_min∈{0.2,0.4} exact π3=1.7672 vs ALNS π3=1.7664 (differ by 8×10⁻⁴, i.e., they differ at the 3rd decimal digit 1.767 vs 1.766); defensible only as "within 10⁻³," not "coincide to the third decimal."
- Q4 satisfaction "100% everywhere" rests on 1 seed (small cell, 1/1) + 5 seeds (pilot, 5/5) per D_min — a very thin base for a general claim.
- Bibliography: 6 of 28 entries are never cited (`chao1996top, souffriau2013mctop, ttp2017, verbeeck2017tdop, ortools2024cpsat, ford2021patent`); 0 undefined citations. Unused bib entries are a referee flag.

---

## Questions the student must answer

**Q1 (verification scope & sample size).** For every one of the 100 small instances the d2 exact optimum is bit-identical to the d1 optimum (same L1, same visit count, same μ) — i.e., **day 2 is never used in any exact optimum** (mean visits 6.66 in both). (a) State the true number of *independent* observations underlying `tab:wlt` and recompute the Wilson 95% CIs at that n; confirm whether the reported n=200 CIs are over-precise. (b) Does any small instance's exact optimum use day 2 at all? If not, justify labeling Q1 an "exact small-instance verification" of the *multi-day, worst-day* model when the verification set is effectively single-day, and state explicitly that the optimality-gap anchor does not cover the multi-day regime where the heuristics actually do multi-day work (Q2).

**Q2 (dispersion for Q2).** Add SD or a 95% CI (or a paired per-seed ALNS-vs-baseline comparison) to `tab:scaling` and `fig_scaling`. (a) On which of the 12 cells is the ALNS-over-greedy advantage significant vs within seed noise, given that on `n40_d1_p4` the ALNS mean is 0.77 SD above greedy and 30% of ALNS seeds fail to beat greedy, and on `n60_d1_p4` 10% tie/lose? (b) Restate the "dominates on 11 of 12 cells" claim with the cells that are within noise carved out, and report the worst-case per-seed loss of ALNS to greedy across the grid.

**Q3 (reconciling the worst-day mechanism across Q2/Q3/E5).** The worst-day objective term (λ_D) and the worst-day destroy operator are both empirically neutral-to-negative (Q3 objective ablation: removing λ_D improves all measures; E5: operator neutral), yet §7 Q2 attributes the large ALNS-over-greedy gap to "the worst-day term active" trapping local search. On `n40_d2_p2` greedy visits 6 POIs vs ALNS 15.5. (a) Is the ALNS advantage on the multi-day cells driven by the worst-day machinery or by generic destroy-repair overcoming a myopic constructive baseline? Provide the missing ablation: ALNS with **both** λ_D=0 **and** the worst-day operator removed, at λ_H=1, on the multi-day cells, and report whether the +104–133% gaps persist. (b) If the gap persists without any worst-day machinery, retract the Q2 "mechanism = worst-day term" sentence.

**Q4 (the +42% "fairness recovers value" claim).** (a) Control for the search-dynamics alternative: re-run the n40-d2-p2 λ_H=0 cell with substantially more iterations/restarts (or a longer wall budget) and report whether the utilitarian sum still lags the λ_H>0 runs. (b) If the λ_H=0 utilitarian mean rises toward the λ_H>4 mean under more compute, downgrade the causal claim "fairness-guided moves recover genuinely missed value" to the weaker, defensible statement that the ν gradient improves ALNS search trajectories. (c) Report the per-seed dispersion of the utilitarian sum at λ_H=0 (it is the highest in the grid, SD 0.0296) and explain how much of the +42% is a mean shift vs a reduction in under-optimization variance.

**Q5 (F8 unexercised; hardness-of-feasibility motivation).** F8 (mandatory + incompatibility) is defined, implemented, and invoked to motivate constraint tiering and exact verification, but no instance (small or pilot) contains a mandatory or incompatible place and no test exercises F8. (a) Supply experiments with mandatory and incompatible nodes so the NP-complete-feasibility regime and F8 are actually tested, **or** explicitly scope the F8 contribution as "implemented, not empirically exercised" and adjust the contribution list and the hardness-of-feasibility motivation so it does not lean on a constraint class absent from all data. (b) State what the exact enumerator's behavior is on a mandatory+incompatible+service-time instance (does the live pruning still terminate within the recommended envelope, and does feasibility NP-completeness surface as enumeration blow-up)?

**Q6 (provenance + unreproduced cross-check).** (a) Reconcile `RUN_NOTES.md` anomaly 1 (λ_D ablation "run at λ_H=4.0, reported as-is, NOT patched") with `e3_fairness.csv` (λ_H=1.0, λ_D=0.0) and the current `phase_e3` code (fresh config copy): which configuration was *actually executed*, is the §7/Table 3 "λ_D off at λ_H=1" ablation the one that ran, and is RUN_NOTES stale or was the CSV regenerated without updating the disclosure? Update the disclosure to match the data. (b) Either commit the 9.8M-eval independent brute-force script/artifact for the n=10,D=1 instance so the "to five decimals" cross-check is reproducible, or retract that sentence and rest the cross-validation claim on the 4-POI fixture that is actually in the repo.

---

STATUS: QUESTIONS_ISSUED
