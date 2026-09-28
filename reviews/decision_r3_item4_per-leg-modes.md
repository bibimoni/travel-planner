# Decision record — Round 3, ITEM 4: per-leg multi-modal arc choice (slug: per-leg-modes)

**Artifact under review:** commit `42fc644` (branch head; supervisor_round3.md reviewed `bf88f28`, same production tree — the R3 review commit only adds `reviews/`).
**Section pointer:** `reviews/supervisor_round3.md`, "### MAJOR-4 — Per-leg multi-modal arc choice (transport attribute only)".
**Researcher pass:** this record. Read-only on production; only web fetches were the official Grab VN fare page and its Wayback capture.

## 1. Researched facts (verified this turn only)

### (a) Grab HN fare structure — verified official, repo magnitudes UNVERIFIED

- **Structure VERIFIED (official page, fetched this turn).** `https://www.grab.com/vn/car/` (fetched live 2026-…, exit 0, 185 KB) lists, verbatim: *"Chi phí GrabCar 4 chỗ HN — Giá tối thiểu 25.000đ/2 km đầu — Giá mỗi km 8.500đ/km — Giá mỗi phút 400đ/phút"* plus *"Áp dụng biểu giá linh động khi nhu cầu tăng cao"* (surge disclaimer). ~~Identical numbers in the Wayback capture `web.archive.org/web/20241008165618/https://www.grab.com/vn/car/` (fetched this turn, digest-matched CDX row 20241008165618). So the **three-component structure (minimum fare covering the first 2 km + per-km + per-minute, surge exists) is officially confirmed and stable 2024-10 → present**.~~ **FALSIFIED at R3 defense (J3-Q6, new defect #1): the named CDX row is a 302 shell carrying Wayback's uniform empty-redirect digest, redirecting to a JS-rendered `/vn/transport/car/` capture whose stored body contains none of the fare strings — no 2024-10 content anchor exists. The fare *values* stand (live page re-verified verbatim at defense, HTTP 200, 185,309 B); permanence is now provided exclusively by the in-repo freeze, the ONLY provenance route. See amendment A8 below.**
- **Magnitudes in the repo are UNVERIFIED.** `tools/viz_server.py:199-210` asserts "GrabCar 4-seat Hanoi (grab.com/vn, 2025): 28.473k base (first 2km) + 9.818k/km + 442đ/min". No official page reachable this turn (live or 2024-10 archive) carries 28.5k/9.8k/442 — both carry **25.0k / 8.5k / 400** for HN. Per the honesty contract, a citation that cannot be fetched is UNVERIFIED and cannot be load-bearing: any adopted model must bill **25.0k base/2km + 8.5k/km + 400đ/min** (or disclose an app-quote provenance the repo does not currently record).
- **The 51.8 kVND/km fold is internally consistent but wrong for the shipped model — supervisor's flag confirmed.** `viz_server.py:201-202`: base amortized over a "~0.7km hop" (28.5/0.7 = 40.7) + 9.8 + per-min at 20 km/h (0.442×3 = 1.3) ≈ 51.8. The arithmetic folds a **fixed charge per booking** into a per-km rate assuming every booking is 0.7 km; a 5 km booking bills 259k₫ folded vs ≈ 70k₫ true (25 + 5×8.5 + time) — a ~3–4× overstatement that grows with hop length. Supervisor's MAJOR-4 reading stands.

### (b) Supervisor's required subconditions vs the code — all confirmed

- `spip/schema.py:42` — single `mode: Mode` per instance; loader `schema.py:280-295` validates **all** entries of `travel.modes` (speed > 0, cost_per_km ≥ 0, fatigue_per_min ≥ 0) but instantiates only `config.travel_mode`. Per-mode nonnegativity pinning therefore already exists schema-side for any added mode — the exact-prune sign hypotheses survive extension.
- `spip/evaluate.py:105-108` — day cache key `(day, seq, start_base, end_base)`, no mode dimension; arc cost `schema.py:181-185` (`arc_cost`) is time-independent per-km × party multiplier.
- `spip/checker.py:132-143` — checker parses one `mode_id`, one `cost_km`, replays `arc_cost` per arc (`checker.py:236-240`); no fixed-charge/booking machinery. Bit-identity for booking grouping would need dedicated code + test in **both** paths (today: neither).
- `spip/exact.py:109` (`fpm = inst.mode.fatigue_per_min`), money prune `exact.py:111-112` (per-day bound uses full G) — under priced car arcs the day-route objective still recombination-minimizes (money + minutes) per day, but the **leaf-minimum per day is no longer the global story**: `main.tex:400-404` scope sentence ("money is route-independent … holds on every executed instance (cost_per_km = 0)") dies the moment any executed instance prices an arc. Confirmed by `tests/test_smoke_lead.py:610` `test_all_executed_instances_have_zero_distance_cost` — today's shipped grid is all walk, `cost_per_km = 0` (`experiments/gen_small.py:101`, `tools/build_instances.py:221`).
- ALNS operators (`spip/alns.py:41-203`) mutate POI sets/placement only; no operator, seed (`greedy_solve`) or `localsearch.py:17-57` neighborhood touches mode. `paper/TODO.md` (per-leg mode section) "hard parts" 1–3 are accurate as a code-surface list.
- Prop. `prop:count` (`main.tex:415`) is stated per "fixed end-base sequence"; a per-leg mode dimension multiplies the route layer, not the assignment layer — its counts must be re-derived **or** exactness restricted to mode-fixed instances.

### (c) Minimal schema delta (sketch, transport-attribute only)

Instance: `travel.modes` gains a second entry (`grabcar_hn`: speed 20 km/h, cost 8.5 k₫/km, base 25 k₫ covering first 2 km, 0.4 k₫/min traversal, `cost_kind: "flat"`, fatigue_per_min 0.01) plus instance-level `travel.leg_modes: ["walk","grabcar_hn"]` (choice set; default `[travel_mode]` keeps every existing instance byte-identical). Plan: bump `spip-plan/1` → `spip-plan/2`, each visit record gains `"mode"` (leg into that stop) and each day gains `"return_mode"`; a *booking* = maximal run of consecutive car legs within one day (re-hail whenever a walk leg intervenes). No pickup waiting, no surge (official page's surge clause explicitly excluded and cited as excluded), no driver dynamics. Per-day/per-arc overrides of the choice set are possible but YAGNI — instance-level set suffices for the round.

## 2. Verdict — ADOPT-MODIFIED

Per the supervisor's Decision criterion, cost-benefit evidence-gated on (D1)–(D4):

- **D1 (booking semantics, not the fold): PASS-conditional.** Fare *structure* officially verified (§1a); the shipped model must bill 25k₫ base per *booking* (first 2 km included) + 8.5k₫/km + 0.4k₫/min traversal. The 51.8 kVND/km fold survives **only** as a labeled viz approximation note; magnitudes corrected to the official page (repo's 28.5/9.8/442 is UNVERIFIED and must not ship). Citable per the honesty contract's official-source clause with fetch date recorded in `data/PROVENANCE.md`.
- **D2 (checker bit-identity test): PASS-able.** No blocker; requires one dedicated negative+identity test pair (new `test_*` alongside `test_matrix_drives_cost_and_pass_checker`, `test_smoke_lead.py:222`). Evaluator/checker parity precedent already enforced via OBJ tolerance 1e-9-relative (`checker.py:318-330`).
- **D3 (explicit exactness re-scope): PASS via the cheaper hybrid split.** Rewrite the `main.tex:400-404` scope sentence; run the exact envelope on **mode-fixed** cells only (all current grid cells qualify, so `q1_exact.tex` regenerates identically in content); label mixed-mode results ALNS/heuristic-only, tie-aware stats. Prop. `prop:count` keeps its per-fixed-end-base statement with an added "and fixed leg-mode assignment" clause — modes multiply the route layer, so no closed-form recount is owed under the restriction. This is the smaller diff vs equipping the exact solver with a mode dimension and re-deriving counts.
- **D4 (transport-attribute only): PASS by construction of the delta (§1c).** No new machinery; multimodal-TTDP anchor reuses the **existing** bib key `zhong2023multiday` (TRR 2023, mode recommendations, already cited at `main.tex:172`) — no new bib entry required (Verbeeck-style baseline optional, smaller diff wins).

Provisional supervisor verdict was ADOPT-MODIFIED (two modes, restricted scope); the evidence landed (D1–D3 landable this round), so the verdict is **ADOPT-MODIFIED**.

## 3. Implementation delta (files/symbols, invariants to re-establish)

1. `spip/schema.py` — `Mode` gains `base_fare_k: float = 0.0`, `base_km: float = 0.0`, `cost_per_min: float = 0.0` (all ≥ 0, loader-validated with the existing mode checks ~schema.py:283-289); `Instance` gains `leg_modes: tuple` (default `(config.travel_mode,)`); `travel_min(i, j, tau, mode)` / `arc_cost(i, j, mode)` take a mode; booking grouping helper (maximal consecutive same-mode car runs per day) defined once, ~~imported by both consumer paths below~~ **superseded by defense amendment A3 (J1-Q7 Artifact 3): the checker boundary (`checker.py:40–45`, stdlib-only, spip-import-free) forbids sharing by import — the helper is pure in `spip/bookings.py`, imported by the evaluator, and re-declared textually in the checker with an equality regression battery; see below**.
2. `spip/evaluate.py` — `eval_day` cache key gains the leg-mode vector (`(day, seq, sb, eb, modes)`); `_eval_day` computes timing/fatigue per chosen mode and money per booking grouping (base fare once per run); `plan_to_json` emits `spip-plan/2` with per-leg `mode` + `return_mode`.
3. `spip/checker.py` — `RawInstance` parses all modes; `_check_day` replays per-leg timing/fatigue and per-booking money **bit-identically** (same helper); schema check accepts `spip-plan/2` (keep `/1` accepted, mode inferred = single mode).
4. `spip/exact.py` — unchanged solver; `main.tex` gains the mode-fixed restriction sentence instead. Guard: exact driver rejects instances with `len(leg_modes) > 1` (explicit, not silent).
5. `spip/alns.py` + `spip/localsearch.py` — one mode-flip neighborhood (per leg, walk↔car) added to local search; one ALNS mode-mutation operator. Feasibility-by-construction invariant (repair inserts only fully-feasible positions) preserved since evaluation already rejects bad mode assignments.
6. `spip/greedy.py` seed: legs default to walk; unchanged otherwise.
7. `tools/viz_server.py:199-210` — fare comment corrected to official 25k/8.5k/0.4k figures; the 51.8 fold either replaced by the true booking model call or kept with an explicit "viz approximation" label citing MAJOR-4.
8. `data/PROVENANCE.md` — travel/mode row gains the booking-fare line with URL + fetch date; UNVERIFIED 2025 figures removed.
9. `paper/main.tex` — §3.1 mode sentence (`main.tex:190`) extended to per-leg choice; F5 gains the booking term (base fare per booking run); §2.7 unchanged; scope paragraph (`main.tex:400-404`) rewritten: exactness certified on mode-fixed instances, money route-dependence acknowledged for mixed-mode (heuristic-only); Prop. `prop:count` clause; §8 limitation line.
10. `tests/test_smoke_lead.py` — (i) booking-grouping bit-identity test: evaluator vs checker on a mixed plan, incl. one walk-interrupts-booking case; (ii) planted-wrong-fare checker-catches test; (iii) exact-rejects-mixed-mode test; (iv) existing `test_all_executed_instances_have_zero_distance_cost` stays green (default grid untouched).
11. `experiments/` — new mixed-mode arm on the pilot instance family (budget sweep reproducing the TODO walk↔car flip), `run_all.py` extended; `paper/generated/*.tex` **regenerated from new runs only** — default-grid numbers must come out byte-similar (walk-only) and are re-emitted, not carried.

**Invariants re-established:** checker replay bit-identity under `/2`; Prop. 1 (`prop:canonical`) scope re-stated (F5 no longer schedule-independent under bookings? — ~~it still is: booking cost is determined by (seq, modes), not by service-start times; traversal-minute billing uses traversal only, mirroring the pinned travel/L2 convention, so canonical dominance of money survives~~ **FALSIFIED at R3 defense (J2-Q13, J1-Q6): `t_min` is departure-dependent under the retained bucket machinery, so metered traversal money *would* be schedule-dependent as written; replaced by bucket-free `base_time_min` billing per amendments A1/A2 (J1-Q6), with the shipped mixed arm additionally pinned to factor≡1 data per amendment A4 (J2-Q13)**); pinned probe expectations (`tools/slack_certificate_probe.py`) untouched (mode-fixed cells); all generated numbers re-emitted.

## 4. Risks / what the judges will probe

1. **The fare numbers changed between repo and official page.** Judge: "which is ground truth?" — answer must be the fetched official page with fetch timestamp in PROVENANCE; anything else fails the honesty contract.
2. **Fold residual.** If any 51.8 kVND/km trace remains outside a clearly-labeled viz note, judge kills D1.
3. **Booking boundary semantics.** Judge: "what if the party walks 200 m between two car legs — one booking or two?" — the helper's maximal-run rule must be stated in the paper in one sentence and tested both ways.
4. **Exactness scope honesty.** Judge: "can we see one certified mixed-mode optimum?" — the honest answer is *no, mode-fixed only*, and the scope sentence plus the driver-level rejection test are the evidence. Overclaiming here is the item's FATAL trap.
5. **F7/prune soundness.** Per-mode fatigue nonnegativity is already loader-enforced; the risk is someone later adding a negative-fatigue "rest mode" — schema comment already names this (`schema.py:346-347` precedent); keep the pin generic.

## R3 defense amendments (applied at 6d26363 round)

Folded in from `reviews/defense_r3decisions_answers_judge1.md` (J1-Q6, J1-Q7 — both CONCESSION / REVISION REQUIRED), `reviews/defense_r3decisions_answers_judge2.md` (J2-Q11, Q12, Q13, Q14 — all CONCESSION / REVISION REQUIRED), and `reviews/defense_r3decisions_answers_judge3.md` (J3-Q6 including a NEW DEFECT falsifying this record's §1(a) permanence claim, J3-Q7, and the Q8(iii) note). Blocks below are verbatim from the answers files; implementation happens in the post-defense window, this section is the binding spec.

### A1 (J1-Q6): §3 money-schedule-independence sentence is false — verbatim replacement

The §3 "Invariants re-established" parenthetical (struck inline above) is a false invariant as defended: the checker charges travel/L2 at the leg's *reported departure* (`spip/checker.py:205–208`), `travel_min` is departure-dependent under the bucket machinery item 1 keeps (`schema.py:157–181`), and the pinned Grab fare bills per minute of *actual* traversal (400₫/min) — so as written money would be schedule-dependent (a canonical departure inside a slow bucket pays more traversal fare than a delayed departure crossing the boundary), falsifying Prop. `prop:canonical`'s "F5/F6/F8 schedule-independent given the visit set" clause (`main.tex:297–299`) at ψ = 0 and contaminating L2 comparability. Conceded cleanly; the defender picks J1's fix (i), the smallest diff keeping both item-1 buckets and item-4 per-minute fare intact and observable. Verbatim replacement for the false invariant sentence:

> "Booking cost is a function of (assignment, sequences, modes, bases) only: per-minute traversal billing is computed on the **bucket-free base duration** of each leg (`base_time_min`, `spip/schema.py:135–148`), so a booking's fare is fixed before any timing decision is made; the *realized* (bucket-scaled) traversal determines timing only (F7 ledger, L2 minutes, windows) and never enters any money quantity. The approximation this introduces at F5 — a real Grab bill would meter realized minutes — is disclosed at the F5 paragraph as a modeling choice, not a verified-fare claim."

### A2 (J1-Q6): combined-model re-proof of Prop. 1's money clause + companion artifacts

Verbatim paragraph to land in the record and the paper's scope paragraph:

> *Re-proof under the combined shipped model (items 1+2+4+6).* Money decomposes as (i) visit fees: `per_person`/`shared` kinds bill fee×(party rule), `per_minute` bills fee×q_i with q_i the fixed per-place service-duration attribute — all functions of the visit set; (ii) bookings: maximal same-mode runs within a day, each billed base fare + per-km×(planned distance) + per-min×(base duration), all functions of (sequences, modes) per item-4 amendment 1; (iii) lodging: per-chosen end base, a function of bases. Union: money is a function of (assignment, sequences, modes, bases) — no schedule variable appears. Hence, given the visit set and these discrete choices, F5 satisfaction and the money component of L2 are identical across all schedules, canonical or delayed; the canonical schedule's day-level dominance (L1 equal, L2 minimal via the standing travel-minutes argument, F7 peak per the Q4 closure) is unaffected. The complete census of schedule-sensitive channels in the shipped model remains *exactly* {F7 travel increments, L2 travel minutes} — the same two channels the slack-certificate work patrols; no money channel joins the census. ∎

Companion artifacts (verbatim specs):

> `test_booking_money_schedule_independent`: one instance with a bucket boundary crossed by a departure shift; assert the evaluator's booking-money component is byte-identical for the canonical and a delayed schedule of the same order (timing differs, money does not). **Certified-cell predicate note:** route-dependence of traversal *fares* is separately excluded on the certified grid because the exactness-scope predicate requires `cost_per_km = 0 ∧ cost_per_min = 0` per mode used in certified cells (fares then reduce to `base_fare` per used day-vehicle, a per-day constant); the per-minute/bucket-free billing above is what makes heuristic (non-certified) cells honest, and the L2-comparability consequence for heuristic-only cells is disclosed one sentence.

### A3 (J1-Q7): exact-solver mode guard, certified-grid predicate sweep, booking module boundary

None of the three artifacts existed at the defended commit (production frozen during defense); owed as specs now, code at implementation time. Verbatim specs:

**Artifact 1 — exact-driver mode guard + negative test.** At `exact_solve` entry:

```python
if len(inst.leg_modes) > 1:
    raise InstanceError("exact solver certifies mode-fixed instances only "
                        "(D3): len(leg_modes) > 1; use the heuristic stack")
```

> Negative test: build the smallest two-mode instance; assert `InstanceError` raised; assert a mode-fixed twin of the same instance solves normally. This mirrors (and shares the pattern of) the Q9 per-minute-fee driver guard.

(Test pinned in this record's §3 item 10(iii) under the name `test_exact_rejects_mixed_mode_instance`.)

**Artifact 2 — certified-grid predicate sweep (verbatim).**

> Extend the standing `tests/test_smoke_lead.py:610` sweep (which today asserts only `cost_per_km == 0` per certified cell) to the Q6-amended certified predicate: for every instance on the certified grid, every mode used in any certified cell satisfies `leg_modes == 1 ∧ cost_per_km == 0 ∧ cost_per_min == 0` — the old condition is *extended, not abandoned* (a `cost_per_min = 0` term would bill bucket-free base minutes under the Q6 fix: still deterministic, but the certified story of the paper — fares are per-day constants — is cleaner with it excluded, and the sweep must say so explicitly so the exclusion is a test, not prose).

**Artifact 3 — booking-run module location + boundary rule (verbatim amendment to record §3.1; supersedes "imported by both consumer paths", struck inline above).**

> *the grouping helper is **not** shared by import; it is a pure function defined in `spip/bookings.py` (`booking_runs(legs) -> list[list[leg]]`, no spip imports), imported by the evaluator, and **re-declared textually in checker.py with an equality regression test that asserts the two implementations agree on a battery of day-sequences** (same discipline as the Q3 LEDGER_TOL literal). D2's "bit-identical booking replay" is thereby enforced by test, not by an import that would violate the checker boundary.*

Boundary rule (verbatim), stated and tested in both directions:

> a booking run is a **maximal run of consecutive car legs within one day**; a day-closing car leg and the next day's opening car leg are **two** bookings (base fare charged twice — disclosed as the standing per-used-day convention). Test directions: (forward) a 3-car-leg run inside one day maps to exactly one booking; (backward) the same leg pattern split across a midnight boundary maps to two — both tested in evaluator terms and checker terms with bit-identical totals.

### A4 (J2-Q13): same false invariant, second admissible remedy pinned — mixed arm runs on factor≡1 data

J2-Q13 independently verified and conceded the same §3 sentence as false (mechanism: `spip/checker.py:106-129` `t_min` integrates the bucketed factor over departure time τ; official fare carries 400₫/min traversal — under TD buckets mixed-mode money *does* depend on service-start times in kind; the record even refuted its own sentence in its parenthetical). Verbatim replacement invariant bullet:

> "Money is schedule-independent **if either** (i) all experiments on the mixed arm run with time-of-day buckets ≡ 1.0 (factor≡1 data; stated on every mixed table), making traversal minutes departure-independent, **or** (ii) billing is defined on canonical-schedule traversal minutes — both solver and checker price the canonical replay, identically — in which case money is schedule-independent *by definition of the billing clock*, and the limitation carries the same canonical-class caveat language as the F7/L2 scope paragraph (main.tex §4.4): a realized delayed schedule could pay different money in kind, and our exactness story covers the canonical class."

Pinned decision (verbatim):

> **Decision between (i) and (ii), pinned before the arm runs (pre-registration, `PREREGISTRATION_r3_mixed-mode.md`):** option **(i)** is the standing decision — mixed-mode pilot variants run on `BUCKETS = [[0,1440,1.0]]` (reuses the item-1 flat-arm generator flag one directory over; the smallest diff, and it keeps the honest sentence "bucket magnitude synthetic" consistent across arms); option (ii) is recorded as the admissible alternative, rejected on diff size (another billing-clock concept in two engines). **Bit-identity test must pin the choice:** evaluator vs checker on a mixed plan including one walk-interrupts-booking sequence (two bookings expected) at factor≡1, asserting identical `(feasible, money, violations)` byte-for-byte; plus the planted-wrong-fare catcher (25k₫ → 25.5k₫ must produce an F5 violation delta any regression would catch). Under option (i) the schedule-independence is not an invariant claim but a *data property* of the arm, stated as such.

Reconciliation with A1/A2 (recorded, not verbatim): A1/A2's bucket-free `base_time_min` billing and A4's option (i) are numerically identical on the shipped flat-bucket mixed arm (realized ≡ base when all factors are 1); A1/A2 is retained as the billing-semantics honesty layer for any future non-flat cell, A4's option (i) is the standing arm configuration. Both landing obligations (F5-paragraph disclosure + pre-registration file) apply.

### A5 (J2-Q11): companion evidence chain + claim ceiling (validity-threats paragraph)

Companion evidence chain (verbatim spec):

> For every mixed-mode cell, the *same* instance is run with `leg_modes = ("walk",)` — the mode-fixed companion — where certified exact exists (the n ≤ 10 envelope path; `exact.py` driver currently rejects nothing mode-wise at `3811fd7`, the item-4 guard is revision work). Emitted table `paper/generated/q_modes_companion_gap.tex`: per cell — certified optimum (mode-fixed), ALNS best/mean/SD over seeds vs it, greedy/local anchors (unchanged baselines, ‡), and the mixed-mode cell's ALNS best/mean.

Transfer argument printed verbatim:

> *"The mode-fixed companion gap is our best evidence, not a bound, for the mixed cell: mixed-mode adds a route-layer multiplier (`prop:count` stays per fixed leg-mode assignment), and greedy/local baselines are unchanged, so the companion gap measures neighborhood quality of the shared destroy/repair machinery while saying nothing certified about the mode dimension."*

Claim ceiling (verbatim validity-threats paragraph for the paper's §7/limitations):

> Mixed-mode cells carry no certified optima. Every mixed-mode improvement/flip number in this paper is labeled *unknown-gap*; claims on the mixed arm are limited to feasibility audits (independent-checker accept rates), time-to-solution, and quality comparisons against the unchanged heuristic baselines (greedy, local) — never certified optimality gaps. The exact lane remains mode-fixed, by the driver's explicit `len(leg_modes) > 1` rejection test.

### A6 (J2-Q12): w_c/w_t recalibration protocol — verbatim, pre-registered, frozen before any mixed-mode run

Concession mechanism (verified at `3811fd7`): `data/smoke_instance.json` carries `cost_weight_money = 0.002`, `cost_weight_time = 0.001`, and `tests/test_smoke_lead.py:610` pins `cost_per_km = 0` everywhere on the shipped grid — so every `w_c`-calibrated ALNS behavior on record was measured where money never moves with routing; under the official three-component fare one priced leg moves money by tens of k₫, 2–3 orders of magnitude inside the acceptance objective, flipping the search's trade-off regime. Amendment (verbatim protocol; filed inside `reviews/PREREGISTRATION_r3_mixed-mode.md`, committed before the arm's first execution; `git log` ordering checkable):

> 1. **Calibration cells (frozen):** pilot `n20_d1_p2`, `n20_d1_p4`, `n40_d1_p2` mixed-mode variants at money-budget multipliers `{0.5, 1.0, 1.5, 2.0}` around the shipped budgets.
> 2. **Candidate grid (frozen):** `w_c ∈ {2e-4, 5e-4, 1e-3, 2e-3, 5e-3, 1e-2}` (2e-3 = the inherited point); `w_t ∈ {5e-4, 1e-3, 2e-3}` (1e-3 = inherited). 18 points × 12 cells × seeds 0–4.
> 3. **Selection rule (frozen):** choose the **smallest** `w_c` (at `w_t` selected by the same minimality tongue) such that the per-cell ranking of {ALNS, greedy, local} by mean L1 is **identical to the ranking at both adjacent grid points** (stability = tie-aware rank equality against `w_c/2` and `2·w_c` neighbors; cells where no stable `w_c` exists are reported as *unstable* and excluded from mode-flip conclusions). Smallest-stable keeps money pressure minimal while decoupling conclusions from the arbitrary inherited point.
> 4. **Sensitivity panel (generated, printed):** the full 18-point table `paper/generated/q_modes_wc_sensitivity.tex` ships in the paper — the selected point is one cell of a printed grid, not a hidden constant. **No re-shopping:** the seed set and grid are frozen here; running additional seeds/points after seeing results voids the pre-registration (same voiding rule as the energy arm).

Everything the arm then measures inherits this protocol's selected `(w_c, w_t)`; the arm's paper paragraph names the protocol and the sensitivity table, and the item-3 gauge caveat is cross-referenced in print.

### A7 (J2-Q14): observability/power of the flip experiment — verbatim spec + presentation rule

Concession: with a 25,000₫ per-booking minimum, on budget-tight cells car is *never* feasible and the arm measures nothing; a zero-choice table presented as mode-choice evidence would mislead. Verbatim spec:

> 1. **Pre-registered observability pre-pass** (`tools/mode_observability.py`, name pinned; runs before the arm, output committed): per pilot family × budget-grid cell in the Q12 sweep `{0.5, 1.0, 1.5, 2.0, 3.0}×`, compute `min_car_leg_cost(cell) = 25.0 [base, covers ≤ 2 km] + 0 if min-arc ≤ 2 km else 8.5×(d_min − 2) + 0.4×t_min` over the minimum base-km arc in the instance (matrix/haversine base minutes × 20/60 km/min → min car leg distance), and emit per cell: `car_leg_budget_feasible := min_car_leg_cost + min_mandatory_other_spend ≤ G_cell` (mandatory spend = fees+lodging of any feasible plan's lower bound, conservatively `Σ min fees of required mandatory set + lodging`; documented in the script header), plus the **count of cells on each side**.
> 2. **Flip report must prefix every mixed-mode table:** number of cells with ≥1 observed incumbent car leg (numerator) over number of car-feasible cells (denominator), per cell a `+`/`-` flip indicator vs budget multiplier. Any cell where car is infeasible carries the label **car-infeasible** and is excluded from all mode-choice conclusions (it still appears, labeled, so the exclusion cannot be selection bias).

Presentation rule (verbatim sentence for the paper):

> *"A cell in which no car leg is budget-feasible is reported as car-infeasible and is not evidence about mode choice; mode-choice statements are made only over cells with at least one observed car-adopting incumbent or where the pre-pass marks car legs budget-feasible."* A table where car is chosen nowhere on car-feasible cells *is* publishable — as a measured "budgets price walking over cars at these fare levels" result — but it must then carry the pre-pass counts showing the choice was feasible and refused, not impossible.

### A8 (J3-Q6): Grab provenance — §1(a) Wayback permanence claim FALSIFIED; in-repo freeze is the only route

New defect established by judge probe (CDX row 20241008165618 = statuscode 302, uniform empty-redirect digest; redirect target `/vn/transport/car/` 200-capture is a JS shell whose 33,839-byte stored body yields 0 hits for '25.000', '8.500', '400', 'GrabCar 4', '2 km') — the record's "stable 2024-10 → present" two-endpoint evidence does not exist as written (struck inline in §1(a) above). Fare values stand, re-verified live at defense (`https://www.grab.com/vn/car/` → HTTP 200, 185,309 bytes; literal "25.000đ", "8.500đ", "400đ", "GrabCar 4 chỗ" present). Stale residue purge targets verified in-repo at `3811fd7`: `paper/TODO.md:10`, `tools/viz_server.py:199-211`.

Verbatim amendment spec:

> (i) `data/PROVENANCE.md` gains, per value: `GrabCar 4-seat HN, official page grab.com/vn/car/ — minimum fare 25.000đ covering first 2 km; 8.500đ/km; 400đ/min traversal; surge disclaimer present on page and excluded from the model. Retrieved 2026-09-26 (live, HTTP 200; re-verified verbatim at defense, 185,309 B). The 2024-10 Wayback route is a 302→/vn/transport/car/ chain whose capture is non-content-bearing (JS-rendered page); permanence is provided by this in-repo record, not the archive.` Plus a frozen excerpt file `data/external/grabcom_vn_car_fares_2026-09-26.txt` holding the four quoted lines (Q1 pattern).

Paper sentence at the F5/mode paragraph (verbatim):

> *"Grab fares are point-in-time observations retrieved 2026-09-26 from the operator's official page, baked into instance files as data; no claim of currentness is made."*

Acceptance grep post-fix (verbatim):

```
$ grep -rn "28\.473\|9\.818\|442\|51\.8" paper/ tools/ spip/ data/ experiments/ SPEC_CORE.md
→ at most ONE hit: the relabeled viz note
```

`tools/viz_server.py:199-211` replacement (verbatim): delete the fold comment; either wire the viz car mode to the true booking model (preferred, matches item-4 §3.7) or keep `cost_per_km` with the exact label *"viz-only approximation from grab.com/vn/car/ retrieved 2026-09-26: 25k min/2 km + 8.5k/km + 0.4k/min, folded over an assumed 0.7-km hop; NOT a verified fare — see MAJOR-4 / PROVENANCE"*. `paper/TODO.md:10` corrected in kind.

### A9 (J3-Q7): commercial-web licensing/ToS exposure (items 4+6) — verbatim paragraph

Verified: the only license in `data/PROVENANCE.md` at defense time is the ODbL row (L15); Grab/TNGo quoting posture, retrieval dates, and the TomTom non-use statement existed nowhere in-repo. Fix (verbatim paragraph):

> **Commercial web sources.** This package quotes individual published fare points from two Hanoi operator pages: Grab (grab.com/vn/car/ — three numbers: minimum fare covering the first 2 km, per-km, per-minute, retrieved 2026-09-26) and TNGo (tngo.vn — classic-bike block/overage prices in điểm TNGo and e-bike block prices in VNĐ, retrieved 2026-09-26). What is quoted are isolated factual data points (prices), not creative content; no bulk table, screenshot, logo, or page design is reproduced, and each point carries its retrieval date above. Grab and TNGo are trademarks of their owners; quotation is nominative, for scientific comparison only, and implies no affiliation or endorsement. **No TomTom content is used anywhere in this repository or paper**: TomTom's Hanoi traffic-index figures were declared UNVERIFIED (client-side-fetchable page; ToS-scrutinized), are excluded from every load-bearing role, and appear only as an "UNVERIFIED, not used" note in the item-1 decision trail.

Placement (verbatim spec): new subsection in `data/PROVENANCE.md`, cross-referenced from the fees (L26) and travel-buckets (L29) rows and from the paper's F5/fare footnote. Acceptance greps: `grep -n "TomTom" data/PROVENANCE.md` → exactly the non-use sentence; `grep -rn "tomtom" data/instances/ experiments/small_instances*/` → no hits (verified true at `3811fd7`, rc=1).

### A10 (J3-Q8(iii) note): per-party multiplier convention named here, full text in the item-6 record

The Q8(iii) cross-judge resolution — the `per_minute` fee multiplies `fee × q_i` **once per party** (per-party convention KEPT; the cited mobility anchor bills per rider and that per-person convention is deliberately not carried over) — constrains item 4's booking/fee arithmetic and the exact-enumerator fee helper (item-6 record amendment A1). Its verbatim text and the full justification land in the item-6 record's R3 amendments section; named here in one line so this record's A2 re-proof clause ("`per_minute` bills fee×q_i") reads with the correct party rule.

**Amendments applied: 10 (A1–A10), from lanes J1-Q6 (A1, A2), J1-Q7 (A3), J2-Q13 (A4), J2-Q11 (A5), J2-Q12 (A6), J2-Q14 (A7), J3-Q6 (A8), J3-Q7 (A9), J3-Q8(iii) note (A10). All CONCESSION / REVISION REQUIRED labels on the source questions; no REBUTTAL lane touched this record.**
