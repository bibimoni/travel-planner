# Supervisor Review — Round 2 (Q1-aspirational readiness)

**Artifact under review:** commit `86bab62` ("Round-1 errata: specified-endpoint s–t Hamiltonian path reduction") on top of the Round-1 revision (`3a19b97`) and code fixes (`a74de76`). Reviewed: `reviews/supervisor_round1.md`, `reviews/student_response_round1.md`, `paper/main.tex` + `paper/generated/*.tex`, `SPEC_CORE.md`, `spip/` (schema/evaluate/exact/localsearch/alns/checker), `experiments/run_all.py` + `experiments/out/*.csv`, manifests, `data/PROVENANCE.md`, `experiments/out/{REV1_LOCAL,TRANSIENT_REPAIR}.md`.
**Mode:** strict Q1 gate. Bounded verification only: full unit suite, aggregate phase, CSV recomputation of every displayed number, a paper rebuild, and a hand-built in-engine test of the new hardness reduction. No long phase reruns.
**Grade: 8/10**
**Gate: PASS_TO_DEFENSE**

## Verdict in one paragraph

All eight Round-1 items are fixed with auditable evidence, and — decisive for this round — the *second* hardness-proof flaw (the impossible double-zero-spoke co-location) was caught by the students themselves in the errata commit and replaced with a clean, correct reduction, which I verified analytically *and* empirically in the implemented engine. The only leftovers are minor documentation nits in the response file (13-test/page-count staleness, one mislabeled example) and one missing citation, none of which touch the evidence chain.

## Resolved checklist (all 8 Round-1 fixes, verified)

1. **MAJOR-1 hardness proof — RESOLVED, triple-verified.**
   (a) *Analytically:* the new Prop. `prop:nphard` reduces from specified-endpoint Hamiltonian s–t path on the 1–2 metric completion: bases at s,t via `start_base`/`end_base_fixed`, POIs = V∖{s,t}, prize 1, duration 1, B = 2n−3 = (n−1) travel + (n−2) service. A prize-(n−2) route has exactly n−1 legs, each ≥ 1 in the 1–2 metric (bases distinct from POI sites), so Σℓ ≤ n−1 ⇔ all legs ∈ E ⇔ POI order completes (s,t) to an s–t Hamiltonian path. The edge case n=2 (zero POIs, direct b_s→b_t leg) is covered by the now-explicit empty-day-relocation rule. The parenthetical correctly explains why the closed-depot co-location variant is unfixable under visit-once. `|H|=1` is the *party* size (H = members, line 169), so two base sites are consistent — the apparent notation clash dissolves.
   (b) *Model support:* F4 charges travel+service+waiting to the day horizon; F2/`end_base_fixed` pins distinct endpoints. Both real.
   (c) *Empirically (bounded, in-engine):* I built the reduction instance for n=4 (POIs {v1,v2}, B=5, bucket factor 1, matrix override in minutes) under `spip.exact.exact_solve`: path s–v1–v2–t present ⇒ both POIs collected at exactly B (L1=1.0); middle edge removed ⇒ max 1 POI (L1=0.5); endpoint-star variant with no middle edge ⇒ max 1. The engine behaves exactly as the proof's iff predicts, on positive and negative instances. (A first negative result was traced to a bug in *my* harness's edge keys, not the engine; corrected and re-verified.)

2. **MAJOR-2 exactness scoping — RESOLVED.** §4.4 "Scope of exactness" states canonical-schedule exactness, the ψ=0/departure-independent condition, the known conservative error direction, and no tolerance bound claimed. Prop. `prop:canonical` carries the F7 caveat honestly; abstract reads "exact over the canonical-schedule space"; §8 has a dedicated limitation. This scoping (not overclaiming) is the defensible fix and it is consistently propagated.

3. **MAJOR-3 lexicographic local search — RESOLVED, data-verified.** `local_search_solve` accepts only `Eval.better_than` (L1 first, −L2; EPS-toleranced). I recomputed from raw CSVs: **0/212** local finals below greedy seed (200 E1 + 12 E2); strict L1 beats on **4/12** E2 cells (matches the response; 3 further L1-tie/L2-beats); worst case +48% on n60_d2_p2 (0.4118→0.6091). `REV1_LOCAL.md` before/after table present; n=10 E1 losers are the same seeds {3,9} for greedy and local, gap unchanged (0.68%/0.68% d1, 0.00% d2). Regression test `TestLocalLexicographic` present and passing.

4. **MAJOR-4 degenerate Wilcoxon — RESOLVED, data-verified.** `tab:wlt` reports tie-aware W/L/T with Wilson 95% CIs, no p-value anywhere; "p-values stabilize" is gone; §8 explains why no test is meaningful at >95% ties. I recomputed from `e1_exact.csv`: greedy 196/200 [95.0%,99.2%], local 196/200, ALNS 199/200 [97.2%,99.9%], worst loss 5.90% — all match the fragment exactly. This is honest descriptive statistics, not significance theater.

5. **MAJOR-5 operator ablation — RESOLVED, data-verified.** `phase_e5` genuinely removes `destroy_day` (`("random","worst","related")` vs full) at λ_H=λ_D=1 on the D=2 cell, 30 seeds, per-run checker subprocess. `e5_operator.csv`: 60 rows, 60/60 checker pass. Means recomputed: full 0.8317/0.1501/0.3348 vs no-day-destroy 0.8306/0.1511/0.3356 (L1, μ, ν) — identical to the claims; ΔL1=0.0011 against seed σ≈0.13–0.16 ⇒ "neutral operator, effect carried by the objective terms" is supported. §4.3's "we ablate both" is now true (term panel + operator panel).

6. **MAJOR-6 D=2 fairness display — RESOLVED, data-verified.** Table `tab:fairness` carries both cells' λ_H sweeps as labeled panels plus the objective-term (λ_D 0.5→0) and operator panels, with the errata commit's corrected operator-panel header (`variant & L1 & μ & ν & checker`). Every displayed number recomputed against `e3_fairness.csv` (360 rows, all checker-pass): D=2 ν 0.2785→0.4385 (**+57.4%**), ΣωV 0.3106→0.4405 (**+41.8%**); λ_D panel 0.4150→0.4359 / 0.4238→0.4385 / μ 0.2043→0.2074. `fig_fairness` is genuinely two-panel (ν and utilitarian, both cells) — verified by direct inspection of the PNG. §7 Q3 prose matches the artifacts, including the honest λ_H=4 flattening disclosure.

7. **MAJOR-7 matrix-override cost — RESOLVED, code-verified.** `schema.py::dist_km` returns `override · speed/60` on overridden arcs and `arc_cost` derives from it; checker `dist`/`arc_cost` do the same, both per SPEC §2. The regression test deliberately sets a matrix (30 min → 30 km at 60 km/h ⇒ 60/leg at 2.0/km) that haversine (~0.11 km) cannot mimic, asserting exact money in the evaluator **and** checker acceptance. A stale haversine-cost path could not pass this test.

8. **MINOR-1 empty-day relocation — RESOLVED.** SPEC F1 now explicitly permits the direct base-to-base relocation leg on an otherwise empty day (charged to the horizon, lodging at the new base); `main.tex` F1 matches; `test_empty_day_relocation_validates` exercises `end_base_fixed=null` with a two-base instance under evaluator, checker, and exact solver. The lodging-charging assertion (50+60 for both nights) pins the semantics.

## Bounded re-verification (this round)

- **Unit suite:** 14/14 OK, also with `-W error::ResourceWarning`.
- **CSVs:** e1=800, e2=384, e3=360, e4=28, e5=60 rows; check_ok 100% everywhere; e4 diversity_satisfied 28/28; exact runs 200/200 `complete=True`.
- **Fragments in sync:** `--phase aggregate` re-run leaves all `q*.tex` byte-identical to the committed ones (only manifest timestamp and PDF figure metadata drift).
- **Q2 prose recomputed from CSV:** ALNS strictly dominates on 11/12 cells (loses none), vs greedy +3.8%…+133.5% on dominating cells, vs local ≤ +104%, tie on the saturated n20_d2 cell — all as printed in §7.
- **Q4 spot-check:** 1.9696→1.7672 = −10.3% ✓.
- **Paper rebuild:** `latexmk -C && latexmk -pdf` clean — final pass has 0 overfull boxes and no unresolved references/citations; **15 pages**, committed `main.pdf` is this build.
- **Checker independence:** `spip/checker.py` imports only `json/math/sys` — no shared code with evaluator/search. Empirically consistent (84/84 cross-check history, 1512/1512 current-row pass, negative-case tests).
- **Provenance:** `data/PROVENANCE.md` records the real Overpass fetch (endpoint, bbox, 2026-08-26T22:59:11Z, HTTP 200, 146,748 B, 458 elements, ODbL attribution) with a per-field real/synthetic truth table; synthetic fields hash-derived and labeled. `TRANSIENT_REPAIR.md` discloses the 3-row checker flake with bit-identical reruns. Data hygiene is Q1-grade.

## Remaining issues

**Fatal/major: none.**

**Minor (non-blocking; fix before camera-ready):**
- **m1 — citation gap in Prop. `prop:nphard`:** "specified-endpoint Hamiltonian s–t path problem (NP-complete, standard)" needs a citation (e.g., Garey–Johnson) or a one-line reduction from HAM PATH (append universal vertices s′,t′). One sentence suffices.
- **m2 — response-file staleness (documentation only):** the student response claims "15 tests" (suite has 14 — 14 also at a74de76/3a19b97/86bab62) and "14 pages" (current build is 15); its Q3(b) example "n40_d2_p2 local L1 0.4030→0.4614" mislabels the pair — 0.4030 is the *greedy seed* L1 (the actual local before→after is 0.4740→0.4614; REV1_LOCAL.md is correct). The CSVs, tests, fragments, and paper are all accurate; only the prose memo drifts. Correct the three numbers inline.
- **m3 — byte-reproducibility scope:** SPEC §8's "every run is byte-reproducible" holds for data (CSVs are run-stable), but figure PDFs and `main.pdf` embed creation timestamps and differ byte-wise across builds. Reword §8 to scope byte-reproducibility to CSV/JSON artifacts ("figures/PDFs reproducible up to embedded timestamps").

**Disclosed soft spots (accepted, honestly labeled, must stay visible at defense):**
- Canonical-vs-delayed exactness gap: scoped, direction known (conservative), widened enumerator listed as future work. Correct handling.
- Worst-day λ_D term is null-to-negative on the budget-bound 2-day cells, and the worst-day destroy operator is neutral on the pilot. Both kept in the model with explicit negative-result reporting — good scientific posture; be ready to defend keeping them (semantics + day-richer regimes).

## Required revisions / questions before defense

1. (**m1**) Add the citation or one-line reduction for specified-endpoint s–t Hamiltonian path NP-completeness. No re-run needed.
2. (**m2**) Correct the three stale numbers in `reviews/student_response_round1.md` (15→14 tests, 14→15 pages, and the 0.4030 mislabel — say "greedy 0.4030 → local 0.4614" or use 0.4740→0.4614 before/after).
3. (**m3**) One-sentence scope fix in SPEC §8 (byte-reproducibility = data artifacts).
4. **Defense prep question (no artifact change):** be able to answer, unprompted — (i) why canonical-schedule exactness cannot be upgraded by simply re-timing a fixed order (F7/travel interplay), (ii) why the 1–2 metric is a metric and why distinct endpoints were necessary (visit-once kills both zero spokes), (iii) what would break first if the pilot moved to 5-day itineraries (worst-day term calibration; E5 operator neutrality may flip).

## Gate

**GATE: PASS_TO_DEFENSE** at **8/10**. The Round-1 defect list (invalid hardness proof, non-airtight exactness, lexicographic violation, missing p-value, unperformed ablation, prose-only D=2 claim, matrix-cost deviation, empty-day ambiguity) is fully closed with evidence I independently recomputed, and the errata round demonstrates the self-correcting discipline Q1 reviewing demands. The three minor items are camera-ready nits, not gate conditions.

— Supervisor, Round 2 (review of commit 86bab62; bounded verification only)
