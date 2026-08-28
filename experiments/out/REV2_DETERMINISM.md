# REV2 — Determinism re-verification after the D1 hash-order fix (M1, E1, E4)

Date: 2026-08-28. Baseline: committed CSVs at the defense-frozen revision base
(`0ce925b`; identical through `2e5a6c5`). Reruns: post-M1 code with request-side checker pins
(M3). Script: `experiments/reverify_full_grid.py` (per-phase reports in this directory).

## 0. Root cause and fix

`spip/evaluate.py` accumulated `V_h` by iterating `visited = set(seen.keys())` — a set of string
place-ids whose iteration order is hash-randomized per process, permuting a float summation at
ULP level and hence last-ULP output bits (D1; defense J2-Q1). Fix: `for pid in sorted(visited):`.
The fix can shift any ULP-sensitive downstream computation; this document is the bounded proof of
what actually moved.

## 1. Hardened determinism test (E1) — pre/post transcripts

`tests/test_smoke_lead.py::TestHashOrderDeterminism`: 2 instances × 2 methods (exact on
`small_n6_d1_p2_s1`, `small_n10_d1_p2_s3`; alns on `pilot_hoankiem_n20_d1_p4` seed 10 and smoke
seed 42), each run in 3 fresh subprocesses with `PYTHONHASHSEED` unset, byte-compared after
stripping only the four declared timing fields.

- PRE-fix (at `0ce925b` + tests): **FAIL** — 3 distinct outputs across 3 fresh processes on the
  exact `small_n6_d1_p2_s1` row (`rev2_logs/determinism_prefix_test.log`, exit 1).
- POST-fix (M1 applied): **PASS** (`rev2_logs/determinism_postfix_test.log`, exit 0).

## 2. Full-grid 1e-9 re-verification (E4)

Methodology: rerun every committed `(instance, method, seed)` (e3 keyed with its per-row
`lambda_member/lambda_day`; e5 with its variant) in-process through the production phase
functions, pinned checker audit per row, then diff every non-timing column against the frozen
baseline CSV: float columns at ≤1e-9 (scalar and JSON-list columns elementwise), categorical
columns exact, `wall_s` excluded (declared timing field). Baseline float columns carry
15-significant-digit truncation from the round-1 repair; the 1e-9 tolerance subsumes that.

| phase | baseline rows | compared keys | missing | added | rows with moved cells | moved cells | checker pins / pass |
|---|---|---|---|---|---|---|---|
| e1 (`e1_exact.csv`) | 800 | 800 | 0 | 0 | **0** | 0 (max |Δ| = 0.0) | 800 / 800 |
| e2 (`e2_pilot.csv`) | 384 | 384 | 0 | 0 | **4** | 37 | 384 / 384 |
| e3 (`e3_fairness.csv`) | 360 | 360 | 0 | 0 | **31** | 255 | 360 / 360 |
| e4 (`e4_diversity.csv`) | 28 | 28 | 0 | 0 | **0** | 0 (max |Δ| = 0.0) | 28 / 28 |
| e5 (`e5_operator.csv`) | 60 | 60 (baseline keys) | 0 | +5 (new E6 arm) | **5** | 23 | 65 / 65 |
| **total** | **1,632** | **1,632** | **0** | — | **40** | **315** | **1,637 / 1,637 pass** |

(new-arm rows for e5/e7/e1d2/f8 phases are new content, not part of the frozen-baseline diff;
they are audited at write time: 65/65, 5/5, 120/120, 44/44.)

## 3. Enumerated moved cells + mechanism

Expectation was zero moved cells. **Not met**: 40 of 1,632 rows moved. Enumeration (all are ALNS
rows; no exact/greedy/local row, and no CSV value changed on e1/e4):

Mechanism: the re-sorted `V_h` accumulation changes float sums by O(1 ULP). Final incumbent
selection compares lexicographic keys rounded at 1e-9 and the checker audits at 1e-6, so no
feasibility verdict, incumbent identity, or audited value can move from ULP summation noise —
**but ALNS trajectory choices are not quantized**: the efficiency-ranked insertion ordering
compares score differences exactly, so a 1e-16 shift can flip the order of two near-tied
insertion candidates, and the trajectory then diverges deterministically. Affected final plans
differ by visited-POI sets on the margin, hence L1/L2/money moves of O(0.01–0.24).

- **e2** (4 rows of 384): `pilot_hoankiem_n40_d1_p2/alns/seed 25`,
  `pilot_hoankiem_n40_d2_p2/alns/seed 19`, `.../seed 24`, `pilot_hoankiem_n60_d2_p4/alns/seed 8`.
  Worst moved cell: money 1366.08→1157.6 (n60_d2_p4 s8); L1 moves ≤ 0.0066 (mean), see
  `rr_e2.json`.
- **e3** (31 rows of 360; all on the two n40 representative cells, all variants rows of the
  λ_H sweep at λ 0/0.5/1/2/4 — see `rr_e3.json` for the per-cell list): worst |ΔL1| = 0.0506.
- **e5** (5 rows of 60 baseline keys): full seeds 0,1; no-day-destroy seeds 17,20,22
  (`rr_e5.json`).

Adoption: the committed CSVs were replaced by the canonical post-fix reruns
(`run_all.py --phase e2|e3|e5`); canonical outputs equal the reverify reruns on all moved cells
— mechanically verified cell-by-cell at 1e-12 in the committed report
`experiments/out/rev2_logs/adoption_report.json` (315/315 equal; the same report cites the git
blob hashes of the five pre-baseline CSVs at `0ce925b`). Every downstream table/figure was then
regenerated from the adopted CSVs (`--phase aggregate`), and every affected prose number was
re-derived (paper §7-Q2 means/SDs/z-classifications — all classifications unchanged; §7-Q3 sweep
values +3.8%/+41.8%, ν SD ±0.014→±0.001, utilitarian SD 0.0301 vs 0.0022, compute-control
closure 55%; E5 paired statement mean −0.0087, SD 0.1729, 14/30 ablated wins, 4 ties, firing
share 12.8–18.9%; E6 combined arm mean 0.8755).

No exact row, no greedy row, and no local row moved anywhere (628 of 1,632 rows are
non-ALNS and all reproduce at ≤1e-9; within ALNS, 964 of 1,004 rows reproduce at ≤1e-9 — the
moved share is 4.0% of ALNS rows).

## 4. E5 diff statement vs pre-revision means (M5)

Full-vs-ablated pooled means at 4 decimals: full 0.8317→0.8347, ablated 0.8306→0.8434 — NOT
4-decimal identical (the 5 moved rows above). The paired conclusion is unchanged: per-seed coin
flip with mean ≈ 0 (−0.0087), SD 0.1729, min −0.359, max +0.354, ablated wins 14/30 with 4 ties;
the operator demonstrably fires (worst-day destroy 12.8–18.9% of iterations per run from the
persisted `used_destroy`).

### Camera-ready addendum (defense round 2)

- The n=10 envelope edge was extended to the same 30-seed budget as the interior (J3-Q2):
  `e1_exact.csv` grew its n=10 block from 20 to 60 instances (800 → 960 rows); pre-existing rows
  are byte-preserved modulo the frozen timing field (the phase re-ran under the same post-M1 code).
  The 1,632-row language above refers to the revision-2 baseline grid; the final grid is larger
  and entirely pin-audited (manifest_e1.json).
- Row audits now accept full selectors (`--csv/--lam/--dmin/--variant`, fail-closed) and empty
  cells normalize correctly; extended transcripts (including a moved e3/e5 row and a certified-
  infeasible f8 row): `experiments/out/REV2_ROW_AUDIT.md`.
- Manifest timing fields `ran_at_utc`/`wall_s` are declared non-reproducible (SPEC §8).

## 5. Byte-reproducibility statement (M14)

Post-fix, all data artifacts are byte-reproducible across reruns after excluding exactly the four
declared timing fields (CSV `wall_s`; JSON `metadata.timestamp_utc`, `metadata.wall_time_s`,
`metadata.per_plan_stats[].wall_time_s`) — shown by the determinism test above for the solution
JSON, by this document's rerun-vs-adopted equality (1e-9) for the CSV grid, and by the two
independent reruns of e2/e3 producing identical moved values (§3). Per-row spot audit:
`REV2_ROW_AUDIT.md` (4/4, exit 0).
