# Decision record — R3 ITEM 5 (slug: multi-base): multi-base relocation — solver-layer operator vs business-layer solver-chaining

- Artifact SHA: `42fc644` (pinned commit for this round).
- Source finding: `reviews/supervisor_round3.md` §"MAJOR-5 — Multi-base relocation: solver-layer operator vs business-layer solver-chaining?" (lines 58–67), supervisor question 5 (line 85).
- Decision criterion applied: (E1) solver-layer ADOPT-MODIFIED is the default required outcome for any in-envelope claim; (E2) business-layer is REJECTED for any certificated or lexicographic claim, with the compositionality refutation committed as a test; any shipped composition is labeled "uncertified composition."

## 1. Researched facts (verified this turn, repo-internal; no external baseline needed — the criterion is analytical+repo)

(a) Who pins end bases — supervisor's correction CONFIRMED:

- `spip/exact.py:179-184`: the exact solver enumerates base sequences when the instance does not pin them:
  ```python
  if inst.end_base_fixed is not None:
      fixed = inst.place_index[inst.end_base_fixed]
      base_combos = [(fixed,) * D]
  else:
      bases = [b.idx for b in inst.bases]
      base_combos = list(itertools.product(bases, repeat=D))
  ```
  So exactness already includes the `|B|^D` multiplier; the paper already says so (`paper/main.tex:377` "enumerate end-base sequences ($|B|^D$; pinned when the…"; `main.tex:415,421` Prop. `prop:count` "per base sequence (times $|B|^D$ when bases are free)").
- Round-2 test `tests/test_smoke_lead.py:273-309` (`test_empty_day_relocation_validates`) builds a two-base instance with `"end_base_fixed": None`, evaluates a plan ending day 1 at `b1` and day 2 (empty relocation leg) at `b2`, and runs the exact solver on this open-base instance with `status == "ok"` — the enumeration path is exercised in CI.
- The heuristics DO pin bases, and that is the true gap:
  - `spip/heuristics.py:25-32` `empty_plan()`: end_bases = fixed base, or `[start_idx]*D` when unfixed; never revisited afterwards.
  - `spip/alns.py:234` seeds `end_bases` once from `greedy_solve`; every destroy/repair operator (`alns.py:41-203`) returns only routes; the main loop carries a single immutable `end_bases` through acceptance and returns it unchanged (`alns.py:283-294`).
  - `spip/localsearch.py:17,42`: `_neighbors` yields `(nr, end_bases)` — the second component is passed through verbatim; no neighborhood touches it.
- Model already has relocation *days*: `paper/main.tex:209-212` (F1: zero-visit day = one leg `b_{d-1} → b_d`, charged to the day horizon); lodging is charged per the actually-chosen end base in both evaluator (`spip/evaluate.py:120` `lodging=inst.lodging_cost[inst.places[end_base].pid]`) and checker (`spip/checker.py:235` `money += day_arc_cost + inst.lodging.get(end_pid, 0.0)`).
- Checker F2 chaining is already relocation-generic: `spip/checker.py:355-364` replays per-day `start_base`/`end_base` from the plan JSON (`a["end_base"] == b["start_base"]`) and applies the fixed-base check only when the instance pins one (`checker.py:97, 363-364`). No checker code change is needed for relocation plans.
- `paper/TODO.md:41-43` is presently WRONG as written: "the solvers hold `end_bases` fixed" — true of heuristics, false of the exact solver (`exact.py:179-184`). Must be corrected either way.
- Builders pin one base: `tools/build_instances.py:229` and `experiments/gen_small.py:109` both set `"end_base_fixed"`.
- Schema hooks exist: `spip/schema.py:97` (`end_base_fixed: str | None`), loader validation `schema.py:382-386`, per-base lodging `schema.py:96` + nonneg/missing-entry checks `schema.py:376-380`.
- ALNS template citation for the operator pattern already exists in-repo: `paper/references.bib:41` (`ropke2006alns`); no new external baseline is load-bearing for this item. (No web fetch required by the criterion; none performed.)

(b) Compositionality counterexample — CONSTRUCTED as a test spec below (§3.A); both failure axes are real:

- Shared F5 budget: days couple through money (`paper/main.tex:383-385` "days couple only through the money budget"; enforced trip-global in evaluator and checker).
- Non-decomposable μ: `main.tex:240-246` — μ is a min over the used days of the *whole trip* (used = holding ≥1 value-bearing visit); `spip/exact.py:273-275` (`used = [u for u in per_day_u if u > 0]`, `mu = min(used) if used else 0.0`); ν likewise trip-total. Neither distributes over per-segment optima.
- F1/F8 are trip-global: visit-once, mandatory coverage, incompatibility are checked on the concatenated plan (`spip/checker.py` F1/F8 replay; evaluator `spip/evaluate.py:223-264`).

(c) Minimal solver-layer delta enumerated in §3.B — notably, checker and evaluator need ZERO code changes; the delta is one new ALNS destroy operator + one localsearch neighborhood + gating.

## 2. Verdict: **ADOPT-MODIFIED (solver-layer)**; business-layer **REJECTED for all certificated/lexicographic claims** and NOT SHIPPED this round.

Subcondition evaluation:

- **E1 (solver-layer ADOPT-MODIFIED is the required outcome for in-envelope claims) — PASS.** The exact side already enumerates `|B|^D` (`exact.py:179-184`; test `tests/test_smoke_lead.py:273` exercises it); the checker and evaluator are already per-chosen-base generic (`checker.py:235,355-364`; `evaluate.py:120`). The missing piece is exactly the heuristic-layer relocation neighborhood, which is a *small* delta (§3.B) — composed of a gated destroy op and a 6-line localsearch neighborhood — not an architecture change. This paper's moat is its certificate machinery; chaining without a certificate would attack that identity, so the criterion's default applies.
- **E2 (business-layer REJECTED for certificated/lexicographic claims, with committed counterexample test) — PASS (as a rejection).** The refutation is analytic and is committed as two executable tests (§3.A): a money-budget infeasibility kill and a G=∞ μ-non-decomposability kill — the second arm removes the "smarter budget pre-allocation" defense, since chaining fails even with unlimited money. Any future composition mode may only exist labeled "uncertified composition, checker-passing but certificate-free"; we ship no such module this round (smaller diff: the business layer is never built; only its refutation is).
- Scope guard honored: solver-layer relocation touches `end_bases[d]` at day boundaries only; F2 semantics, lodging-per-base, and checker replay are unchanged (replay identity re-asserted by test, not by code edit).

Why the smaller diff wins between the two admissible options ("ship uncertified composition mode" vs "refute + do not build"): both satisfy E2, but building a chaining driver adds production surface (sub-instance construction, window re-indexing, budget hand-off rules) with zero certified value; the test-embedded chaining used in §3.A constructs the segment sub-instances inline in the test file, so the counterexample exists without any business-layer production code.

## 3. Implementation delta (adopted side)

### 3.A Committed tests (the supervisor's "counterexample-as-test" demand)

LANDED as class `TestMultiBaseComposition` inside `tests/test_smoke_lead.py` (not a separate file). All numbers machine-checkable under the existing schema/evaluator; segment sub-instances are constructed inline in the test (no production business layer).

Test 1 — `test_chained_optimal_infeasible_but_joint_feasible` (money/F5 arm):
- Joint instance: D=2, one base `b` (start, `end_base_fixed: "b"`, lodging 0), N=1 member, `money_budget G=100`, `cost_per_km=0`, generous windows/horizons, λ_D, λ_H arbitrary (e.g. 0.5, 1.0 as in existing fixtures).
  - `p1`: window day 1, fee 60 (`per_person`), duration 60, value 100.
  - `q`: window day 2, fee 50, duration 60, value 1, `mandatory: true`.
- Chained run (business-layer emulation inside the test): segment 1 = day-1 sub-instance (POIs {p1}, full budget 100) → `exact_solve` optimum visits p1 (spends 60); segment 2 = day-2 sub-instance (POIs {q} mandatory, remaining budget 40) → `exact_solve` returns infeasible. Assert chained composition is infeasible.
- Joint run: `exact_solve(joint)` returns the feasible optimum {skip p1, visit q} (visiting p1 + q costs 110 > 100; p1 alone violates F8). Assert joint status `ok` and its plan passes the checker (`spip/check.py` CLI pattern as in `tests/test_smoke_lead.py:TestCLI`).
- Asserts the certificate asymmetry: `stats["complete"]` is True on the joint solve while the chained path cannot even return a plan.

Test 2 — `test_chained_optimal_lex_worse_than_joint_under_unlimited_budget` (μ arm, G=∞):
- Joint instance: D=4, one base, N=1, `money_budget` huge, zero fees, λ_D > 0 (e.g. λ_D = 1), λ_H = 0, R normalizer 10.
  - `a`: day 1, value 5. `b`: day 2, value 5. `c`: day 3, value 5. `z`: day 4, value 0.1 (keeps day 4 "used", `evaluate`/`exact` used-day rule `u > 0`). `x`: windows on days {2,3,4}, value 5 (the boundary-straddling POI).
- Business-layer emulation with the natural earliest-window-day partition rule (documented in the test docstring as *a* rule the business layer would need — the point is no such rule is safe): x → segment 1 (days 1–2; window clipped to day 2 in the sub-instance); segments solved by `exact_solve`.
  - Chained result: day utilities (5, 10, 5, 0.1) → μ = 0.1. Σv identical to any all-visiting plan.
  - Joint `exact_solve`: optimum places x on day 4 → day utilities (5, 5, 5, 5.1) → μ = 5.0.
  - Assert strict lexicographic gap: L1_joint − L1_chained = ~~λ_D·(5.0 − 0.1)~~ **λ_D·(5.0 − 0.1)/10 = λ_D·0.49 — the evaluator forms μ over v_i^G = Σω_h v_hi/R_h with R_h = 10; arithmetic corrected at R3 defense (J1-Q8, amendment A2 below; the amended test asserts evaluator-derived numbers only, never hand-recomputed)** > 0 with equal Σω_h V_h and ~~equal/lower L2 (fees 0, symmetric travel)~~ **L2 equal by construction: the test forces travel-matrix equalization over the contested POIs and asserts L2 equality as an explicit precondition line before comparing L1 (amendment A2 — "asserted-into-existence" premise conceded and fixed)** — i.e. chained-optimal ≠ joint-optimal with unlimited budget, isolating non-decomposable μ as the cause.
- Both tests also assert the chained concatenation, *where feasible*, is re-evaluated by the joint `Evaluator` and scored by the same numbers (no hand-derived expectations).

Plus relocation replay-identity tests (adopted-side proof obligations):
- NEW `test_alns_relocate_operator_changes_bases_and_passes_checker`: 2-base instance with `end_base_fixed: None` and cheap-lodging/lopsided geometry such that the optimum relocates; run `alns_solve` with the relocate op enabled; assert final `end_bases` differ from the all-`start_base` seed; emit the plan JSON and assert `spip/check.py` exit 0 and (using the planted-objective-mismatch pattern of `tests/test_smoke_lead.py:100`) that the checker's recomputed money/objective equals the solver's report bit-for-bit.
- NEW `test_localsearch_base_swap_improves_lodging`: a 2-base instance where base 2 has lower lodging; assert `local_search_solve` reaches the cheaper end base.
- Regression invariants: existing pins `test_alns_byte_deterministic` (`tests/test_smoke_lead.py:344`) and all TRUST-pin tests must pass UNCHANGED — guaranteed by gating (below) since single-base instances take the identical RNG stream.

### 3.B Solver-layer code delta (heuristics only; exact/checker/evaluator need no edit)

1. `spip/alns.py`:
   - Add `destroy_relocate(s, routes, end_bases, rng)`: pick a random day boundary `d ∈ {0..D-1}` and a random base `b' ≠ end_bases[d]` among `inst.bases`; return `(routes, ∅, new_end_bases)` — routes untouched (empty-day relocation legs are already F1-model legs, so no POI repair is required; the existing repair ops may still refill).
   - Loop change in `alns_solve` (`alns.py:283-294` region): track `cur_bases`/`best_bases` alongside routes; relocated candidates are scored by `s.evaluate_partial(routes, cand_bases)`; incumbent updates carry their base vector. Return the best base vector.
   - GATING (bit-identity invariant): at entry, `if len(inst.bases) > 1 and inst.end_base_fixed is None: destroy_ops += ["relocate"]` — restricted to the default op list so single-base or pinned-base instances consume the identical RNG stream and every pinned experiment number is preserved byte-for-byte.
2. `spip/localsearch.py::_neighbors` (~6 lines): for each day boundary `d`, for each base `b' ≠ end_bases[d]` (skipped when `len(inst.bases)==1` or `end_base_fixed` set): `yield routes, end_bases[:d]+[b']+end_bases[d+1:]`. Yields nothing extra on pinned instances → existing trajectories (e.g. `test_local_never_below_greedy_on_L1`) unchanged.
3. `spip/heuristics.py::empty_plan`: unchanged (start-base seed is fine; the neighborhood does the moving).
4. `spip/evaluate.py`, `spip/checker.py`, `spip/exact.py`: NO code change. Replay identity is asserted by the new tests, not assumed.
5. `spip/schema.py`: no change (`end_base_fixed: None` + 2 bases already loads; round-2 test proves it).

### 3.C Paper / TODO / experiments delta

1. `paper/TODO.md:39-48`: correct the false account — heuristics pin `end_bases`; the exact solver enumerates `|B|^D` (`exact.py:179-184`); the relocate operator now exists. (Was: "the solvers hold `end_bases` fixed".)
2. `paper/main.tex`:
   - §6 heuristics paragraphs: add the relocate neighborhood (day-boundary base swap through full re-evaluation, lexicographic/SA acceptance unchanged) to the ALNS operator inventory and the localsearch neighborhood list; one sentence noting the op list is gated to multi-base unpinned instances.
   - Exactness scope paragraph (`main.tex:390-404` region): add one sentence stating that exactness already includes base-sequence enumeration (`|B|^D`, `exact.py`), and that the *heuristic* certificates (gap tables) are now reported on multi-base cells too — Prop. `prop:count` needs NO rewording (already "times $|B|^D$ when bases are free", `main.tex:421`); only verify the measured-unit table caption reflects the new cells.
   - Where business-layer composition is discussed (limits/future-work §8, cf. `main.tex:755`): print the E2 refutation — one short paragraph: segment-chaining ~~preserves no optimality certificate~~ **preserves no optimality certificate *within the refuted class* (one-shot chaining with a segment-static POI partition and any fixed budget pre-allocation — re-scoped at R3 defense, amendment A1 below; the Pareto-frontier escape hatch is acknowledged in the same sentence)** because (i) F5 is trip-global (chained optimum can be infeasible while a joint plan exists), (ii) μ/ν are trip-global minima that do not distribute over segments (fails even at G=∞ — Test 2), (iii) F1/F8 span segments; any composed itinerary is "uncertified composition, checker-passing but certificate-free", citing the committed tests.
3. Experiments: add a small multi-base family — extend `experiments/gen_small.py` (or add `gen_multibase.py`, matching the existing generator style) emitting end_base-free 2-base instances; add the family to `experiments/run_all.py`; regenerate the affected `paper/generated/*.tex` tables (heuristic gap/quality tables gain the multi-base cells). Exact envelope cells that enumerate `|B|^D` must be re-run with an honest wall-time/node report; if any n=10 × multi-base cell exceeds the time budget, mark it `complete: False` per the existing incomplete-run convention (`exact.py` stats, `main.tex` "timeouts mark the run incomplete").
4. SPEC_CORE.md: one-line update to the §6 heuristics inventory (relocate op) mirroring the paper.
5. Invariants to re-establish after landing: (i) checker replay identity on multi-base plans (assert-then-trust is forbidden — the tests above pin it); (ii) Prop. `prop:count` scope — it already covers free bases, so only the measured table is re-run, not the proposition; Prop. `prop:canonical` is stated per fixed day sequence and end bases (`main.tex:283-288`) and is untouched; (iii) zero regenerated numbers on single-base pinned cells, verified by the unchanged passing of pinned tests and byte-diff review of `paper/generated/*.tex`; (iv) honesty contract — multi-base cells that time out are reported as canonical-class/incomplete, never as certified optima.

## 4. Risks / what the judges will probe

1. **RNG-stream contamination of pinned numbers.** Judge question: "did the new operator shift every pinned trajectory?" Defense: gating at `alns_solve` entry + the base-swap neighborhood yielding nothing when `len(inst.bases)==1`; proof = `test_alns_byte_deterministic` and the generated-table byte diff.
2. **"|B|^D blows your exact envelope."** True in the abstract; mitigated by reporting multi-base cells with the same honest complete/incomplete convention as timeouts — `stats["complete"]` already exists (`exact.py:189-190`). Judges may ask for one measured |B|=2, D=3 wall time; have the regenerated table show it.
3. **"Why is the counterexample fair? A smarter business layer would pre-allocate budget / keep a window-straddling POI pool."** Test 2 (G=∞, equal Σv chain) kills the budget-bookkeeping defense; for the POI-pool defense note that ANY static partition of a multi-window POI is a heuristic disclosed outside the certificate, and the concatenation still carries no (L1,−L2) guarantee — the composition lemma required for a certificate does not exist for trip-global minima.
4. **Replay identity skepticism**: "did you actually re-run the checker on relocate plans?" Answer: the replay-identity test asserts exit-0 + objective equality on an emitted multi-base plan JSON; checker code confirmed generic at `checker.py:235,355-364`.
5. **Empty-day leg semantics**: relocating with an empty day is already F1-blessed (`main.tex:209-212`), but relocating on a *used* day changes the closing leg inside day horizon F4 — judges may ask whether the operator can hide a horizon violation; answer: every candidate goes through full `evaluate_partial`/`evaluate` before acceptance (existing invariant, `alns.py` acceptance block), no new feasibility path is introduced.

## Evidence summary (one paragraph)

The supervisor's premise correction is verified in code: the exact solver already enumerates end-base sequences (`spip/exact.py:179-184`, exercised by `tests/test_smoke_lead.py:273`), while greedy/ALNS/localsearch pin `end_bases` absolutely (`heuristics.py:25-32`, `alns.py:234,283-294`, `localsearch.py:17,42`), and evaluator+checker are already per-chosen-base generic (`evaluate.py:120`; `checker.py:235,355-364`). Both failure axes of business-layer chaining are instantiated as executable test specs: a money-budget arm where the chained optimum is infeasible while the joint optimum exists (G=100 vs fees 60+50), and a stronger μ-non-decomposability arm where, at G=∞, a boundary-straddling POI makes the chained plan lexicographically worse by exactly ~~λ_D·(5.0−0.1)~~ **λ_D·(5.0−0.1)/10 = λ_D·0.49 (R_h = 10 normalization; corrected at R3 defense, amendment A2)**. Criterion E1 passes (solver-layer delta is small and the certificate story survives: Prop. `prop:count` already carries the |B|^D factor; canonical-dominance and checker replay are untouched), E2 mandates rejecting business-layer chaining for any certified claim. Verdict: **ADOPT-MODIFIED**, with the entire business-layer option reduced to a documented, test-committed refutation and no production chaining module.

## R3 defense amendments (applied at 6d26363 round)

Folded in from `reviews/defense_r3decisions_answers_judge1.md` (J1-Q8 — CONCESSION / REVISION REQUIRED; the item-5 lane of that answers file). Blocks below are verbatim from the answers file; implementation happens in the post-defense window, this section is the binding spec.

### A1 (J1-Q8 (a)/(c)): E2 refutation re-scoped to the refuted class + Pareto escape-hatch acknowledged

Verbatim amendment landing in this record and in the E2 paper claim (the §3.C bullet above is marked against it inline):

> "What is refuted is the class: **one-shot business-layer chaining with a segment-static POI partition and any fixed budget pre-allocation** — Test 1 kills every fixed money split (60+50 > G=100 while a joint plan fits), Test 2 kills the budget-free remainder (G = ∞) because the failure runs through trip-global μ, not money. The escape hatch is acknowledged: a certificate-preserving composition must retain each segment's full Pareto frontier over (per-day utility vector, money) and combine frontiers — which is the joint solver with extra bookkeeping; business-layer chaining *with* a certificate collapses into solver-layer." The E2 sentence "preserves no optimality certificate, period" is re-scoped to exactly the refuted class, one sentence, no hedging elsewhere.

### A2 (J1-Q8 (c)): Test-2 arithmetic corrected to λ_D·0.49 (engine-derived) + L2-equality premise constructed

Both corrections are struck/replaced inline in §3.A Test 2 and in the evidence summary above. Verbatim spec:

> (i) The recorded gap is wrong by the test's own normalizer: the evaluator forms μ over v_i^G = Σω_h v_hi/R_h with R_h = 10 stated in the spec, so the chained-vs-joint utility gap is **λ_D·(5.0 − 0.1)/10 = λ_D·0.49**, not λ_D·4.9. This value is engine-derived (the record's numbers re-fed through `spip/evaluate.py`'s normalization), and the amended test must assert evaluator-derived numbers only — never recomputed by hand inside the test. (ii) The "equal/lower L2" premise is asserted-into-existence, not constructed: with fees 0 but a generic distance matrix, chained and joint routes need not have equal travel. Fix: the test must force L2 equality by construction — co-locate the competing POIs on the distance matrix (all off-diagonal arc minutes between the contested places equal, or matrix-zeroed on the relevant entries) — and the test asserts L2 equality as an explicit precondition line before comparing L1, so a future matrix edit turns the test red at the precondition rather than silently comparing unequal-L2 plans. Test-1's money arm needs no change: fees 60+50 vs G=100 with mandatory quotas is already examiner-tight and stands as specified.

### A3 (J1-Q8 (b)): `paper/TODO.md:41–43` false-account correction — verbatim replacement queued

The record already diagnosed the TODO sentence as wrong (§1(a): "`paper/TODO.md:41-43` is presently WRONG as written... Must be corrected either way"; §3.C item 1). J1-Q8 (b) re-verified the code fact this session — `spip/exact.py:179–184` enumerates `itertools.product(bases, repeat=D)` whenever `end_base_fixed` is unset, so the standing sentence "the solvers hold end_bases fixed" is false for the exact solver (true for the heuristic stack only) — and queued the verbatim replacement text for the post-round window:

> *"end bases: the exact solver enumerates |B|^D end-base combinations when `end_base_fixed` is unset (`exact.py:179–184`); the heuristic stack (greedy seed, ALNS/LS operators) holds end bases fixed at the instance's `end_base_fixed` and has no relocation operator."*

**Amendments applied: 3 (A1–A3), all from lane J1-Q8 (CONCESSION / REVISION REQUIRED). No other judge's questions targeted this record this round.**
