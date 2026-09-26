# R3 consolidated implementation plan (post-defense)

**Package:** decision records + amendments at `f4294a0`. **Source of truth for implementers:** each item's record `…/reviews/decision_r3_item*_…md` — its "R3 defense amendments" section overrides earlier text wherever struck.
**Global ordering rules (from answers):** (i) loader sign-pins and tolerance unification land FIRST (pins green before any regeneration); (ii) pre-registration files commit BEFORE any experiment run they govern; (iii) one migration commit per experiment family regeneration, byte-stability evidence attached; (iv) no `latexmk` from subagents — main session builds at the end.

## Item 3 — gauge remark (REJECT-change / adopt remark) — smallest
- Paper: insert `rem:gauge` verbatim block after Eq. (2) (`main.tex:~254`), incl. C1 rounding scope clause (`exact.py:283` rounded keys caveat).
- Test: `test_gauge_ray_invariance_exact` (λ ray (0.5,1.0) vs (1.0,2.0) ⇒ identical routes/bases, L1′=2·L1 @1e-9).
- Discharges: J1-Q5.

## Item 2 — energy-budget recast (ADOPT, running-peak form) — core soundness work
- Schema (`spip/schema.py`): ψ≥0-only pin kept; stop φ signed allowed ONLY with `recovers: true` and φ∈[−`recovery_cap`,0] (rewrite :340-350); FAO freeze consumption: `data/external/fao2004_*` verbatim quote blocks + `fao2004energy` bibtex + PROVENANCE rows (GHO Vietnam BMI row; negative-assertion grep for STEPS/Survey).
- Ledger semantics: running-peak F7 in mandated leg-then-stop order — `evaluate.py` (replace day-total :184-194), `checker.py` (flip stop/leg order :160-215), `exact.py` (split merged :152); tolerance: `LEDGER_TOL=1e-9` in schema referenced by evaluate/exact, literal re-declared in checker + equality suite test; F5 money fold-in same rule.
- Budgets/archetypes: kcal budgets 710.4/1031.8/1276.5/1571.6 per archetype table; W=750 re-pin with fit-to-outcome disclosure; per-constant truth table (measured vs convention) into PROVENANCE.
- Tests: `peakfat_trap.json` fixture + per-engine assertions (peak==110.0; checker bit-identical; exact infeasible); `negfat_trap.json` continuity; boundary `{W−5e-7, W, W+5e-7}` three-engine test; `test_booking_money_schedule_independent` (shared with item 4); slack-probe re-derivation (item 1 A4 math) with `--write-pins` + equality regression; `small2_ d2_fails==[]` assertion.
- Pre-registration: `PREREGISTRATION_r3_energy-budget.md` (frozen contents per B5) + PAL band-endpoint sweep spec BEFORE regeneration.
- Discharges: J1-Q1,Q2,Q3,Q10; J2-Q1..Q7 (incl. Q6 witness fixed); J3-Q1..Q4.

## Item 1 — speed profile (ADOPT-MODIFIED) — theorem reroute + sensitivity arm
- Bib: `ichoua2003vehicle` (DOI 10.1016/S0377-2217(02)00147-9).
- Experiments: flat family `smallf_*` (`BUCKETS_FLAT=[[0,1440,1.0]]`), new `run_all.py` phase emitting `q_flat_*.tex`; W/L/T + μ/ν + diversity mirrors.
- Paper: claim re-scope sentences (amendment A3 hole-conditions text at :392-397 region); flat-arm acceptance = `prop:canonical` departure-independence clause (NOT probe); slack probe bucketed-only, span-parameterized UB.
- Pre-registration: `PREREGISTRATION_r3_flat-arm.md` (J3-Q5 content, reconciled per A2: proposition-level closure on flat family).
- Discharges: J1-Q4; J2-Q8..Q10; J3-Q5.

## Item 6 — per-minute fees (ADOPT) — contained
- Code: `fee_kind:"per_minute"`, billed `fee × q_i` per-party (J3-Q8(iii)); `spip/evaluate.py:137` fee line; `spip/checker.py:198-199` replay; `spip/schema.py:331-333` fee_kind list; **exact.py:105-106/:222/:224 via `_fee_of` helper** (J1-Q9); three-way bit-identical money test.
- Text: `main.tex` F5 :219-221 formula; SPEC_CORE F5 :155-157; PROVENANCE :26 row; TNGo e-bike grounding 583.3 VNĐ/min (wayback 20241009093915 + freeze file `data/external/tngo_vn_tariff_2026-09-26.txt`).
- Builder example; waiting-not-billed checker test.
- Discharges: J1-Q9; J3-Q7/Q8; J2-Q15/Q16 (partial).

## Item 5 — multi-base (ADOPT-MODIFIED solver-layer; business-layer rejected-with-refutation)
- Code: ALNS relocate destroy op gated to `len(bases)>1 and end_base_fixed is None` (RNG contamination guard — single-base trajectories byte-identical); ~6-line localsearch `end_bases[d]` neighborhood; `paper/TODO.md` correction (verbatim A3 sentence; exact already enumerates `|B|^D` `exact.py:179-184`).
- Tests: Test-1 money-arm + Test-2 μ-arm compositionality refutations (corrected arithmetic λ_D·0.49, L2-equality matrix premise asserted) — committed tests proving business-layer chaining is not certificate-preserving.
- Discharges: J1-Q8.

## Item 4 — per-leg modes (ADOPT-MODIFIED) — largest, lands LAST
- Schema: `Mode` +{`base_fare`, `base_km`, `cost_per_min`}; instance `leg_modes` choice set default `[travel_mode]` (existing instances byte-identical); plan format `spip-plan/1`→`/2` per-leg mode.
- Money: bookings via `spip/bookings.py::booking_runs` (pure helper; re-declared in stdlib-only checker + equality battery); bill `cost_per_min` on bucket-free `base_time_min`; Grab repriced to 25.000/8.500/400 frozen in PROVENANCE (retrieval 2026-09-26); viz stale-fold relabel.
- Lanes: exact guard `len(leg_modes)>1 ⇒ InstanceError` + negative test; certified-grid predicate sweep extends `:610`; mixed arms heuristic-only with claim-ceiling paragraph; `tools/mode_observability.py` pre-pass; w_c/w_t pre-registered recalibration protocol BEFORE mixed experiments.
- Discharges: J1-Q6,Q7; J2-Q11..Q14; J3-Q6,Q7; J2-Q15/Q16 (shared with item 6).

## Regeneration & validation (after all items)
- Fix `data/instances_index.csv` desync: per-family manifest `data/instances_index_e2_hoankiem.csv` + `test_e2_family_manifest` (12 ids).
- Regenerate all `paper/generated/*.tex` per J2-Q15 ledger (one migration commit per family + byte-stability evidence); envelope re-run per Q16.
- Main session: `latexmk` build must pass; checker accepts fresh plans; full test suite green; supervisor R3 re-gate review.
