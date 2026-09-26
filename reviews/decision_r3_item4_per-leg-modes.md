# Decision record — Round 3, ITEM 4: per-leg multi-modal arc choice (slug: per-leg-modes)

**Artifact under review:** commit `42fc644` (branch head; supervisor_round3.md reviewed `bf88f28`, same production tree — the R3 review commit only adds `reviews/`).
**Section pointer:** `reviews/supervisor_round3.md`, "### MAJOR-4 — Per-leg multi-modal arc choice (transport attribute only)".
**Researcher pass:** this record. Read-only on production; only web fetches were the official Grab VN fare page and its Wayback capture.

## 1. Researched facts (verified this turn only)

### (a) Grab HN fare structure — verified official, repo magnitudes UNVERIFIED

- **Structure VERIFIED (official page, fetched this turn).** `https://www.grab.com/vn/car/` (fetched live 2026-…, exit 0, 185 KB) lists, verbatim: *"Chi phí GrabCar 4 chỗ HN — Giá tối thiểu 25.000đ/2 km đầu — Giá mỗi km 8.500đ/km — Giá mỗi phút 400đ/phút"* plus *"Áp dụng biểu giá linh động khi nhu cầu tăng cao"* (surge disclaimer). Identical numbers in the Wayback capture `web.archive.org/web/20241008165618/https://www.grab.com/vn/car/` (fetched this turn, digest-matched CDX row 20241008165618). So the **three-component structure (minimum fare covering the first 2 km + per-km + per-minute, surge exists) is officially confirmed and stable 2024-10 → present**.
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

1. `spip/schema.py` — `Mode` gains `base_fare_k: float = 0.0`, `base_km: float = 0.0`, `cost_per_min: float = 0.0` (all ≥ 0, loader-validated with the existing mode checks ~schema.py:283-289); `Instance` gains `leg_modes: tuple` (default `(config.travel_mode,)`); `travel_min(i, j, tau, mode)` / `arc_cost(i, j, mode)` take a mode; booking grouping helper (maximal consecutive same-mode car runs per day) defined once, imported by both consumer paths below.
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

**Invariants re-established:** checker replay bit-identity under `/2`; Prop. 1 (`prop:canonical`) scope re-stated (F5 no longer schedule-independent under bookings? — it still is: booking cost is determined by (seq, modes), not by service-start times; traversal-minute billing uses traversal only, mirroring the pinned travel/L2 convention, so canonical dominance of money survives); pinned probe expectations (`tools/slack_certificate_probe.py`) untouched (mode-fixed cells); all generated numbers re-emitted.

## 4. Risks / what the judges will probe

1. **The fare numbers changed between repo and official page.** Judge: "which is ground truth?" — answer must be the fetched official page with fetch timestamp in PROVENANCE; anything else fails the honesty contract.
2. **Fold residual.** If any 51.8 kVND/km trace remains outside a clearly-labeled viz note, judge kills D1.
3. **Booking boundary semantics.** Judge: "what if the party walks 200 m between two car legs — one booking or two?" — the helper's maximal-run rule must be stated in the paper in one sentence and tested both ways.
4. **Exactness scope honesty.** Judge: "can we see one certified mixed-mode optimum?" — the honest answer is *no, mode-fixed only*, and the scope sentence plus the driver-level rejection test are the evidence. Overclaiming here is the item's FATAL trap.
5. **F7/prune soundness.** Per-mode fatigue nonnegativity is already loader-enforced; the risk is someone later adding a negative-fatigue "rest mode" — schema comment already names this (`schema.py:346-347` precedent); keep the pin generic.
