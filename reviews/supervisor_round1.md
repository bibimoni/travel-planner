# Supervisor Review — Round 1 (Q1-aspirational readiness)

**Artifact:** SPIP methods paper (`paper/main.tex`), implemented core (`spip/`), experiments (`experiments/run_all.py`), data provenance.
**Mode:** Strict Q1-aspirational grading. Read-only review of the specified files.
**Grade: 5/10**
**Gate: REVISE**

The engineering core is strong (real OSM provenance under ODbL, a no-shared-codepath independent checker, exact enumeration with live pruning, byte-reproducible seeds, lexicographic-feasibility stance). But the paper currently over-claims relative to what the code and generated fragments actually support: one hardness proof is invalid, the exactness certificate is not airtight under the implemented F7+time-dependent travel, the local-search baseline can violate the lexicographic priority it advertises, the headline statistical test reports no p-value, the strongest fairness claim is prose-only, and one ablation claim is not the ablation the text describes. These must close before a Q1 defense.

---

## FATAL / MAJOR / MINOR — evidence and required fixes

### MAJOR-1 — Invalid Hamiltonian-path / closed-depot reduction (NP-hardness proof)
**Evidence.** `main.tex` Prop. 4.2 (`prop:nphard`): the reduction sets a *single base closed as depot*, all prizes 1, `T_max = n−1`, and claims "an OP solution of prize n exists iff G has a Hamiltonian path (a route collecting n unit prizes within length n−1 uses only unit original edges)." In SPIP a day is `b_{d−1} → visits → b_d`. With one base as both start and end (closed depot), a prize-n route is `b_0 → v_1 → … → v_n → b_0`: it must traverse the `n−1` unit POI–POI edges *plus* two depot spokes `b_0→v_1` and `v_n→b_0`. The bound `T_max = n−1` therefore cannot be met unless both spokes have length 0 (base co-located with a POI) or the depot is not closed. The reduction as written silently drops the return-leg cost.
**Impact.** The *result* (strong NP-hardness) is true (OPTW ⊇ OP is standard), but the *proof* is invalid; a Q1 referee will reject the proof on sight.
**Required fix.** Re-state the reduction using either (a) distinct start and end bases (path-OP, no return leg) with `T_max = n−1`, or (b) a base co-located with a POI so both spokes are length 0, or (c) cite a path-OP/OPTW hardness source directly instead of re-deriving from Hamiltonian path. Add one sentence noting the closed-depot return leg.

### MAJOR-2 — Canonical-vs-delayed fatigue/travel undermines global exactness
**Evidence.** `main.tex` Prop. 3.1 proof sketch admits: "arrival monotonicity does not imply travel-duration monotonicity (a later departure can skip a slow bucket), so with ψ^m>0 a delayed schedule can carry less travel fatigue — treating F7 on the canonical schedule is a conservative evaluation." `spip/exact.py` (`_enumerate_day`) enumerates only the canonical earliest schedule: it departs at `A_d`, uses `earliest_service`, and accumulates `inst.travel_min` and fatigue on that single schedule. Two consequences the paper does not flag:
1. **F7 feasibility:** a day sequence that is F7-infeasible under the canonical schedule but F7-feasible under a delayed departure (slow bucket skipped → less travel fatigue) is pruned by the enumerator, so the true optimum can be missed.
2. **L2 (tie-break) optimality:** §4.4 claims "per-day cost minimization is a valid lower bound and exact at the leaf." But `L2 = money + travel_minutes`, and `travel_minutes` is departure-dependent under the bucket profile (factors 1.0–1.25); the canonical schedule does *not* minimize travel minutes for a fixed order. A delayed departure can lower `travel_d`, so the per-day "cheapest feasible order" computed on canonical travel is an upper bound, not the minimum.
**Impact.** The exact solver is exact over *canonical* schedules, not over all feasible schedules, whenever `ψ^m>0` and travel is time-dependent (the implemented core: walk `fatigue_per_min=0.04`, buckets non-unit). The "gap = 0.00%" anchor for every heuristic rests on this. The effect is small on the pilot (mild buckets, small ψ) but the *certificate* is unsound as stated.
**Required fix.** In §4.4, state explicitly that the enumerator is exact over canonical schedules and give the condition under which canonical = global (ψ^m = 0, or departure-independent travel, or buckets all unit). Either (a) bound the worst-case L1/L2 residual on the pilot buckets and show it is below the reporting tolerance, or (b) prove that on the experiment instances canonical travel = minimum travel. Until then, qualify all "exact optimum" wording as "exact over canonical schedules."

### MAJOR-3 — Local scalar search lowers L1 despite the lexicographic claim
**Evidence.** `spip/localsearch.py` `local_search_solve` accepts moves on `ev.score` (scalar `L1 − w_c·money − w_t·minutes`), not on the lexicographic key: `if ev.score > cur.score + 1e-9 and (best is None or ev.score > best[0].score): best = (ev, nr)`. Because `score` trades L1 against cost, a move that *decreases* L1 but decreases money+minutes more has `Δscore > 0` and is accepted — so the returned plan can have **lower L1 than the greedy seed**. This contradicts the paper's lexicographic stance (Remark `rem:lex` and §5: "L1 first, L2 second"). `Eval.better_than` (lexicographic) exists but is unused by local search. The reported "local gap 0.68%" on n=10 cells therefore mixes genuine suboptimality with self-inflicted L1 degradation.
**Impact.** The local-search baseline is not lexicographically correct; its gap-vs-exact is inflated and the "lexicographic priority" claim is violated by a first-class method.
**Required fix.** Accept moves on `Eval.better_than` (lexicographic), or at minimum require `ev.L1 ≥ cur.L1 − EPS` before any scalar tie-break. Report whether any seed's final L1 falls below the greedy seed's L1 on the n=10 cells; if so, re-run the table.

### MAJOR-4 — Wilcoxon returns None (headline statistical test reports no p-value)
**Evidence.** `paper/generated/q1_exact.tex`: `%% exact-vs-greedy: n=200, W=None, z=None, p=None; exact-vs-local: n=200, W=None, z=None, p=None`. `experiments/run_all.py::wilcoxon_signed_rank` returns `(None,None,None)` when the count of nonzero diffs `< 5`. Almost all 200 paired diffs are zero (heuristics match exact exactly on n≤8 and on most n=10 seeds), so fewer than 5 nonzero diffs survive the `abs(d)>1e-12` filter and the test degenerates. The §7 limitations text says "p-values stabilize," but the artifact carries no p-value at all.
**Impact.** The statistical-significance claim is unsupported by the generated evidence; a referee will see `p=None` and reject the claim.
**Required fix.** Replace the degenerate signed-rank with a tie-aware test: a sign test / McNemar on win–loss–tie counts, or a permutation test on the nonzero diffs only. Report the honest p-value on the current data, or state explicitly that the test is under-powered (too few non-ties) and delete the "p-values stabilize" sentence.

### MAJOR-5 — Unperformed destroy-operator ablation
**Evidence.** `main.tex` §4.3: "Fairness-awareness enters through (a) the objective terms μ, ν … and (b) the worst-day destroy operator. We ablate both (Section 7)." But Q3 (`q3_fairness.tex` and `phase_e3`) only sweeps `λ_H` (the ν weight) and sets `λ_D=0` (the μ *objective* weight). It never removes `destroy_day` from `DESTROY_OPS`. With `λ_D=0` the worst-day *destroy operator* still runs; its marginal contribution is not isolated. The text claims an operator ablation that the experiments do not perform.
**Impact.** Claim–evidence mismatch on a contribution-level claim (the worst-day operator is a headline specialization).
**Required fix.** Either run ALNS with `destroy_ops=["random","worst","related"]` (day removed) at `λ_D=1.0` and report ν/μ/L1, separating operator effect from term effect; or delete the claim that the operator itself is ablated and say Q3 ablates the objective terms only.

### MAJOR-6 — D=2 fairness claims omitted from table and figure
**Evidence.** `q3_fairness.tex` Table 3 rows are the `λ_H` sweep on the **D=1** cell only (`pilot-hoankiem-n40-d1-p2`); the D=2 cell appears solely in the worst-day-ablation footnote (`pilot-hoankiem-n40-d2-p2`, `λ_D=0`). Figure `fig_fairness` is captioned "on {first}" = the D=1 cell. Yet the §7 Q3 prose asserts the strongest fairness result on D=2: "ν rises +57% from λ_H=0 to λ_H=4, and the utilitarian sum itself rises +42%." These numbers are in prose only — neither the table nor the figure displays the D=2 `λ_H` sweep.
**Impact.** The headline fairness claim (stronger, monotone effect on the two-day cell) is not auditable from the displayed artifacts.
**Required fix.** Add the D=2 `λ_H` sweep (λ_H ∈ {0,0.5,1,2,4}) as rows in Table 3 (second panel or a `\midrule` block) and add a second curve/panel to Figure `fig_fairness`, so the +57%/+42% claims are backed by displayed data, not prose.

### MAJOR-7 — Matrix-override cost mismatch (spec deviation)
**Evidence.** SPEC_CORE §2 defines `dist(i,j) = matrix["i|j"]·speed_kmh/60` when a matrix override exists (matrix stores minutes) — i.e., the override redefines *distance*. `spip/schema.py::base_time_min` honors this for *time* (`val = float(override)` ⇒ base time = override minutes, consistent with §2 since base_time = 60·dist/speed = override). But `arc_cost` uses `self.dist_km(i,j)` (haversine) **regardless of any override**, and `spip/checker.py::arc_cost` does the same. So with a matrix override, time uses the override but cost uses haversine — a deviation from §2's distance definition and hence from §5's `c_ij = cost_per_km·dist`. Search and checker agree (both use haversine cost), so the checker cannot catch it; it is a latent spec-faithfulness bug, unexercised in the pilot (matrix is null) but a live correctness gap for any matrix-based instance.
**Required fix.** Make `arc_cost` (and the checker's) use the §2 distance (matrix-derived when an override is present), or explicitly document in SPEC §5 that cost ignores matrix overrides and align §2 accordingly. Add a checker-vs-evaluator regression test with a non-haversine matrix.

### MINOR-1 — Empty-day / free-base semantics ambiguity
**Evidence.** SPEC F1: "empty days allowed: k_d = 0, start_base == end_base … the day is b_{d−1} → b_d with zero visits." The `start_base == end_base` clause reads as a *definition* (stay-put), but `spip/evaluate.py::_eval_day` and `spip/exact.py` permit an empty day with `start_base != end_base` (a direct base-relocating arc, checked only against F4). With `end_base_fixed=null` and 367 hotel bases, an empty day can silently relocate. The phrasing is ambiguous and the code generalizes beyond the literal spec.
**Required fix.** Clarify SPEC F1: either forbid empty-day relocation (`start_base == end_base` enforced) or explicitly allow it and reword the note; make evaluator, exact, and checker conform to the chosen rule and add a test.

---

## Required fixes (consolidated, ordered)
1. **Hardness proof (MAJOR-1):** correct the closed-depot return-leg flaw (distinct start/end bases, zero-length spokes, or cite path-OP hardness).
2. **Exactness qualification (MAJOR-2):** state enumerator = exact over canonical schedules; bound or prove the L1/L2 residual on pilot buckets; qualify "exact optimum" wording.
3. **Local search (MAJOR-3):** accept on the lexicographic key (`better_than`) or guard `L1 ≥ cur.L1 − EPS`; report any seed with final L1 below the greedy seed.
4. **Wilcoxon (MAJOR-4):** replace with a tie-aware test (sign/McNemar/permutation on nonzero diffs); report honest p or drop "p-values stabilize."
5. **Operator ablation (MAJOR-5):** run `destroy_day`-removed ablation or retract the claim that the operator is ablated.
6. **D=2 fairness (MAJOR-6):** put the D=2 `λ_H` sweep in Table 3 and a second figure panel.
7. **Matrix cost (MAJOR-7):** make `arc_cost` honor §2 distance (matrix-derived) or document the deviation and align SPEC; add a matrix regression test.
8. **Empty-day/free-base (MINOR-1):** disambiguate SPEC F1 and conform evaluator/exact/checker.

---

## Five technical questions the student must answer

1. **Hardness reduction.** With a closed depot, a prize-n route is `b_0 → v_1 → … → v_n → b_0`, i.e. `n−1` unit POI edges *plus* two depot spokes. How is `T_max = n−1` valid without zero-length spokes (base co-located with a POI) or distinct start/end bases (path-OP)? Provide a corrected reduction or cite a path-OP/OPTW hardness source.

2. **Exactness under F7 + time-dependent travel.** (a) Exhibit a pilot instance where a delayed schedule for the same sequence+bases is F7-feasible (or has strictly lower L2) while the canonical one is not, or prove none exists on the pilot. (b) Give the worst-case L1/L2 error the canonical-only enumerator can introduce with buckets 1.0–1.25 and `ψ=0.04`, and show it is below the 1e-9/1e-6 reporting tolerances.

3. **Local-search lexicographic correctness.** (a) On the n=10 cells, does any accepted scalar move drop L1 below the greedy seed's L1? Report min trajectory L1 vs seed L1 per seed. (b) If acceptance switches to `Eval.better_than`, does the reported 0.68% gap change? Give before/after.

4. **Wilcoxon degeneracy.** (a) Confirm `W=None, p=None` arises because fewer than 5 of 200 paired diffs are nonzero (heuristics tie exact on all but a few seeds). (b) With >95% ties, what tie-aware test (sign/McNemar/permutation on nonzero diffs) should replace signed-rank, and what is the honest p-value on the current data?

5. **Operator vs term ablation, and D=2 display.** (a) Run ALNS with `destroy_day` removed from `DESTROY_OPS` at `λ_D=1.0`; report ν, μ, L1 — is the operator's marginal effect separable from the `λ_D` term? (b) Add the D=2 `λ_H` sweep to Table 3 / Figure `fig_fairness` so the "+57% ν / +42% utilitarian" claim is auditable from the artifacts, not prose.

---

## Gate
**REVISE.** The reproducibility scaffold, real-data provenance, and independent-checker discipline are Q1-grade, but seven MAJOR issues (invalid hardness proof, non-airtight exactness, lexicographic violation by local search, missing p-value, unperformed operator ablation, prose-only D=2 fairness claim, matrix-cost spec deviation) must be fixed and re-verified before a defense is defensible. Re-run `experiments/run_all.py aggregate` after fixes 3–6 and regenerate the four `q*.tex` fragments; address 1, 2, 7, 8 in `main.tex`/`SPEC_CORE.md`/`spip/`. Target a Round-2 review at ≥7/10 for a PASS_TO_DEFENSE.
