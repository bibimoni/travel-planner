# Student Response — Supervisor Round 1

Responds to `reviews/supervisor_round1.md` (gate REVISE, 5/10). Every fix is committed; wine-dark
review discipline: claim-by-claim below, then the five technical questions. All experiments not
explicitly re-run are marked "raw preserved"; only the affected `local` rows of E1/E2 and the new
E5 ablation grid were (re)computed, per instruction.

---

## Answers to the five technical questions

**Q1 — Hardness reduction (MAJOR-1).** The criticism is correct, and to be fully transparent:
the closed-depot co-location fix in the first revision round was *also* wrong — with visit-once,
no single place can be both the first and last stop of a route, so at most one depot spoke can
ever be zero; two zero spokes are unattainable for `n > 2`. The final proof (committed in this
corrective commit) uses **specified endpoints instead of a closed depot**, which needs no spokes
trick at all: reduce from the specified-endpoint Hamiltonian `s`–`t` path problem (NP-complete);
unweighted `G = (V, E)`, designated `s ≠ t`, `|V| = n`; the **1–2 metric completion** (length 1
for edges of `E`, 2 otherwise — a metric on the complete graph); start base `b_s` at `s` and a
fixed end base `b_t` at `t` (open day; the core's `end_base_fixed` permits distinct endpoints);
POIs only for `V ∖ {s, t}` (`n − 2` of them), prize 1, visit duration 1, all windows open; day
budget `B = 2n − 3` = `(n − 1)` travel `+ (n − 2)` service. A day route gathers all `n − 2`
prizes iff its `n − 1` legs (`b_s`→first, `n − 3` inter-POI, last→`b_t`) are all original edges,
iff the visit order plus `(s, t)` is an `s`–`t` Hamiltonian path. Polynomially bounded numbers ⇒
strong NP-hardness. Both flaws (return-leg `T_max = n−1`, then impossible double-zero co-location)
are now on record, and the statement in `main.tex` (Prop. \ref{prop:nphard}) carries the `b_s ≠
b_t` construction plus a parenthetical explaining why the closed-depot variant fails under
visit-once.

*Errata appended at revision close:* the generated operator-ablation panel in
`paper/generated/q3_fairness.tex` was column-misaligned (its rows carried `L1, μ, ν, pass` under
the sweep header `ν, ΣωV, L1, wall`); an explicit panel header `variant & L1 & μ & ν & checker`
is now emitted by the aggregator (and the per-row `(μ)/(ν)` suffixes were dropped so values are
not double-labeled). Values themselves were and are correct (0.8317/0.1501/0.3348 and
0.8306/0.1511/0.3356).

**Q2 — Canonical vs delayed schedules (MAJOR-2).** (a) We do **not** exhibit a pilot
counterexample, and we do not assert one cannot exist: departure-dependent speeds with
`ψ = 0.04` make "canonical = global" false in principle (delaying past a slow bucket can reduce
travel minutes Σt, hence both travel fatigue (F7) and `travel_minutes` inside L2). (b) Therefore no
tolerance bound is claimed. The paper now states, in §4.4 ("Scope of exactness") and
§8 (limitations), that the enumerator certifies the lexicographic optimum **over canonical
schedules**; that canonical = global whenever `ψ^walk = 0` or travel durations are
departure-independent; and that every reported solver emits canonical schedules, so all
comparisons (including every optimality gap) are within one schedule semantics, with the error
direction conservative (never certifying an infeasible plan, never *understating* a gap's upper
side against the canonical class). The abstract now reads "exact over the canonical-schedule
space." The widened (delayed-schedule) enumerator is listed as future work.

**Q3 — Local search (MAJOR-3).** (a) Yes: pre-repair, the scalar-acceptance local search could
finish below its greedy seed — pilot cells showed exactly that (e.g. `n60_d2_p2`: greedy L1 0.4118
vs old local 0.3043). (b) Fixed: `local_search_solve` now accepts only `Eval.better_than`
(lexicographic (L1, −L2)) improving moves. Post-fix, over all 212 local rows (200 E1 + 12 E2),
**zero** finals fall below the greedy seed (asserted programmatically; see
`experiments/out/REV1_LOCAL.md` for the full before/after table, e.g. `n40_d2_p2`: from greedy seed
L1 0.4030 to local L1 0.4614 (the old scalar-acceptance local reads 0.4740; the corrected
lexicographic local reads 0.4614 --- both above the seed), and `n60_d2_p2` 0.3043 → 0.6091). The reported n=10 E1 gap is unchanged at 0.68% mean (greedy
and local share the same four losing seeds); the E2 narrative strengthened: local ≥ greedy
everywhere, beats it on 4/12 cells. A regression test (`tests/test_smoke_lead.py`,
lex-improvement property on fixtures) is added.

**Q4 — Wilcoxon (MAJOR-4).** (a) Confirmed: fewer than 5 nonzero paired diffs (the heuristics tie
the exact optimum on ≥196/200 runs because the exact optimum is a ceiling by construction), so
the signed-rank implementation correctly returned `(None,None,None)` and the artifact carried no
legitimate p-value. (b) Replaced by an explicitly tie-aware descriptive treatment, no significance
theater: per-method tie counts with Wilson 95% intervals and worst relative loss
(`paper/generated/q1_exact.tex`, new Table `tab:wlt`): greedy 196/200 ties ([95.0%, 99.2%]),
local 196/200, ALNS 199/200 ties ([97.2%, 99.9%]), worst loss 5.90% (one n=10 seed). The former
"p-values stabilize" sentence in §8 is deleted; the limitations now state that with >95% ties no
signed-rank/sign test is meaningful and none is reported.

**Q5 — Operator vs term ablation; D=2 display (MAJOR-5/6).** (a) New experiment E5
(`experiments/run_all.py --phase e5`): on the D=2 representative (`pilot_hoankiem_n40_d2_p2`),
30 seeds, fixed objective `λ_H=1, λ_D=1`, ALNS with the full operator set vs. with `destroy_day`
removed, every plan checker-audited: full — L1 0.8317, μ 0.1501, ν 0.3348; without day-destroy —
L1 0.8306, μ 0.1511, ν 0.3356 (60/60 checker pass). Marginal operator effect is within seed noise
(± 0.13–0.15 std on L1): the fairness signal in this pilot is carried by the objective terms, not
the operator; the paper now reports exactly that (§7 Q3 + table panel; §4.3 no longer implies the
operator is required for the effect). (b) Done: Table `tab:fairness` now shows **both** cells'
λ_H sweeps as two labeled panels plus the worst-day and operator ablation panels, and
`fig_fairness` is now a two-panel figure (ν and ΣωV, both cells) — the +57%/+42% two-day claims
are visible in the displayed rows (ν 0.2785 → 0.4385; ΣωV 0.3106 → 0.4405).

## Other consolidated fixes

- **MAJOR-1** — corrected as above.
- **MAJOR-2** — qualification as above (§4.4, §8, abstract).
- **MAJOR-3** — code fix + row repair + regression test, as above.
- **MAJOR-4** — W/L/T + Wilson CI; dead test removed; no p-values anywhere.
- **MAJOR-5** — E5 ablation exists (CSV `experiments/out/e5_operator.csv`).
- **MAJOR-6** — two-panel table + two-panel figure.
- **MAJOR-7 (matrix cost)** — `spip/schema.py::dist_km` and the independent
  `spip/checker.py::dist` now both use the SPEC §2 matrix semantics (override minutes × speed/60 =
  distance) so time and cost are consistent on overridden arcs; regression test added
  (`test_matrix_override_cost_consistency` in `tests/test_smoke_lead.py`), plus SPEC §6 note.
  Pilot unaffected (matrix is null everywhere).
- **MINOR-1 (empty-day relocation)** — SPEC_CORE F1 now explicitly allows the direct
  base-to-base relocation leg on an otherwise empty day (charged to the day horizon, lodging at
  the new base); `main.tex` F1 says the same; new test `test_empty_day_relocation` builds a
  two-base one-POI instance, solves it with `end_base_fixed=null`, and asserts the empty-day
  relocation validates under both evaluator and checker.

## Re-verification (commands; all from repo root)

- `python3 -m unittest discover -s tests -t .` and with `-W error::ResourceWarning`: **14 tests, OK**.
- `python3 experiments/run_all.py --phase aggregate`: fragments regenerated.
- CSV assertions: e1=800, e2=384, e3=360, e4=28, e5=60 rows; checker failures 0 everywhere;
  e4 diversity_satisfied 28/28; exact runs all `complete=True` (per-plan certificates); local <
  greedy cells: 0/212.
- `cd paper && latexmk -C main.tex && latexmk -pdf main.tex`: clean build, **0 overfull boxes,
  0 undefined references, 0 undefined citations, 15 pages**.
- Raw results preserved: **no** e1/e2/e3/e4 phase was re-run in full; only `local` rows (212 of
  1184) were recomputed under the corrected acceptance, and E5 (60 rows) is new.
- Review artifacts: `reviews/supervisor_round1.md` + this response are committed in the repo.

## Remaining soft spots (stated, not hidden)

- Canonical-schedule vs delayed-schedule exactness gap: scoped and disclosed, not closed (future work).
- Worst-day term's measured null-to-negative effect on 2-day budget-bound cells: kept in model,
  disclosed; day-richer calibration open.
- The worst-day destroy operator is neutral on the pilot: kept (harmless there), disclosed.
