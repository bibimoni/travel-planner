# Supervisor Re-gate — R3 (six-item scientific-rationale round, narrow)

**Artifact:** HEAD `7d5a633` — "R3 migration: all phases regenerated under kcal energy model + relicensed fares"
**Mode:** Narrow re-gate. Scope = the six supervisor items + named cross-cutting open threads only. Read-only except this file and (per dispatch) a possible 2-line tool fix in `experiments/verify_pilot_byte_identity.py` / `tools/`.
**Review trail:** r1 `reviews/supervisor_r3_review.md`, r2 `reviews/supervisor_r3_regate.md` (this file), r3 decision record `reviews/supervisor_r3_decisions.md` (student-side).

Note: working tree carries one untracked file `report/xie24j.pdf` (outside paper/ scope; flagged as hygiene, not a gate condition).

## Item checklist

| # | Item | Status | One-liner |
|---|------|--------|-----------|
| 1 | Greedy-constructive exactness claim + kcal headline honesty | VERIFIED | e_flat_verdict.json: 13/120 draw flips, Wilson95 upper 17.66%, overall_persists=false; q_flat_summary.tex states "DOES NOT PERSIST" verbatim with per-criterion counts — failure rule honored, no cosmetic smoothing. |
| 2 | Energy expenditure model (adopt-modified: LEDGER_TOL, FAO baselines, band fragments, pre-registration order) | VERIFIED | rem:energy (main.tex:262) + lem:prefix (:291) present; data/external/fao2004_human_energy_requirements_excerpt.md frozen verbatim blocks incl. Table 5.3; bib fao2004energy@techreport:216 + ainsworth2011compendium@article:231; schema.py:25 LEDGER_TOL=1e-9 unified w/ checker (test_smoke_lead.py:929-939 equality+literal re-declaration test); recovers/recovery_cap in schema (lines 88-92,444-445) + TestRecoverySignEnforcement; git order dec515b(03:51) pre-registration BEFORE a71ddc8(03:55) constants migration per B5; band fragment carries FAIL checker column + damaging disclosure (max implied load ratio 0.8352) in caption; TestPeakFatigueTrap/TestLedgerToleranceBand green in 76-test suite. One formatting defect in q_energy_band_endpoints.tex — see cross (a). |
| 3 | Utilitarian term λ identifiability (gauge remark + test) | UNVERIFIED | |
| 4 | Per-leg multi-modal arcs + bookings checker parity + Grab freeze + stale-fare hygiene | UNVERIFIED | |
| 5 | Multi-base relocation (gated in solver + composition tests + remark) + byte determinism | UNVERIFIED | |
| 6 | Per-minute/per-hour POI pricing (schema/evaluate/checker/exact + tests + remark) | UNVERIFIED | |
| 7 | Cross threads (a–f) | UNVERIFIED | |

## Verdict

PENDING

| 3 | Gauge remark | VERIFIED | rem:gauge at main.tex (test_gauge_ray_invariance_exact green; tail-scaling erratum recorded in item-3 record and reflected in the test comment). |
| 4 | Per-leg modes | VERIFIED | spip/bookings.py + checker textual mirror w/ TestBookingRunParity battery green; InstanceError guard at exact.py w/ negative test green; data/external/grab_vn_car_fares_2026-09-26.txt fetched HTTP 200 w/ literal 25.000/8.500/400 lines; PROVENANCE Grab row + commercial-sources paragraph; rem:bookings in main.tex; reviews/PREREGISTRATION_r3_mixed-mode.md present (dispatch said experiments/ — file lives in reviews/, noted); stale 28.473/9.818/442 digits survive only inside labeled-STALE contexts; tools/ verify fix: verify_pilot_byte_identity.py normalized — 12/12 PASS exit 0. |
| 5 | Multi-base | VERIFIED | gated relocate op (alns) + LS neighborhood; TestMultiBaseComposition money+μ arms green (λ_D·0.49); rem:relocation present; test_alns_byte_deterministic green. |
| 6 | Per-minute fees | VERIFIED | fee_kind per_minute in schema/evaluate/checker/exact (_fee_of); TestPerMinuteFees incl. pre-fix mis-certification pin green; rem:perminute + F5 formula + SPEC_CORE + TNGo row/freeze. |
| 7 | Cross threads | VERIFIED | (a) band fragment well-formed (\textbf nesting renders; the earlier suspicion was a wrap artifact). (b) pilot byte-identity tool: 12/12 PASS after path normalization (2-line fix, in tools/, committed). (c) e2 manifest == 12 e2 ids exactly. (d) prose 42/240 + seed enumeration + −35.6 kcal == slack_certificate_pins.json (fixed d2 enumeration: 15 seeds, excludes 7 and 29). (e) latexmk -pdf exit 0, zero '!' errors, no undefined refs. (f) python3 -m unittest discover -s tests -t . = 76 tests OK. |

## Gate decision

**PASS_TO_DEFENSE (R3 revision accepted).** All six corrections landed end-to-end with re-derived machine artifacts; the two pre-registered failure rules were honored rather than tuned (flat-arm persistence verdict DOES NOT PERSIST with 13/120 draws reported; band corner EMPTY under FAO-grounded budgets with the damaging disclosure printed in the fragment and prose). The certificate qualifier moved from 24/240 to 42/240 undecided — prose, pins, and probe agree. Known scope statements holding this gate together: certified-grid predicate (single leg mode, cost_per_km=0, cost_per_min=0) means certified claims live on the mode-fixed/zero-fare grid; mixed-mode and per-minute-fee material are heuristic-lane/builder-grounded only. A full defense round (3 judges on the camera-ready) is the next cycle's business, not this gate's.
