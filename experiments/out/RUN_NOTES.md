# RUN NOTES — pilot-grid experiments (E2 / E3 / E4)

Author: COMPANION C2 (data+experiments runner). Date: 2026-08-27 (+07).
All phases completed in full; no cells or seeds were trimmed.

## Environment

- python: 3.14.7 (from `python3 -V`)
- platform: `Darwin distiled 25.4.0 Darwin Kernel Version 25.4.0: Thu Mar 19 19:33:50 PDT 2026; root:xnu-12377.101.15~1/RELEASE_ARM64_T6050 arm64` (`uname -a`); manifest platform string `macOS-26.4.1-arm64-arm-64bit-Mach-O`
- deterministic seeds per `experiments/run_all.py` header; `quick=False` for all runs

## Exact commands run

Sanity (both passed):
```
python3 -c "import json,glob; [json.load(open(f)) for f in glob.glob('data/instances/*.json')]"
python3 -m spip.solve --instance data/instances/pilot_hoankiem_n20_d1_p2.json --method greedy --seed 1 --out /tmp/c2_smoke.json
python3 -m spip.check data/instances/pilot_hoankiem_n20_d1_p2.json /tmp/c2_smoke.json   # exit 0
```
Phases (nohup, `-u` for unbuffered progress logging):
```
nohup python3 -u experiments/run_all.py --phase e2 > experiments/out/e2_run.log 2>&1 &
nohup python3 -u experiments/run_all.py --phase e3 > experiments/out/e3_run.log 2>&1 &
nohup python3 -u experiments/run_all.py --phase e4 > experiments/out/e4_run.log 2>&1 &
```
(The first E2 launch without `-u` was killed at ~2.5 min before any instance finished — stdout was block-buffered so progress was invisible; no data lost since the CSV is written only at phase end. The `-u` relaunch is the run recorded below.)

## Per-phase wall clock (from manifest_*.json wall_s) and row counts

| phase | wall_s | wall (min) | CSV | rows | expected cells | checker failures |
|-------|--------|-----------|-----|------|----------------|------------------|
| e2 | 2904.8 | 48.4 | experiments/out/e2_pilot.csv | 384 | 12 instances x 32 runs (greedy1+local1+alns30) = 384 | 0 |
| e3 | 1286.9 | 21.4 | experiments/out/e3_fairness.csv | 360 | 2 reps x 6 grid x 30 seeds = 360 | 0 |
| e4 |   96.5 |  1.6 | experiments/out/e4_diversity.csv | 28 | small: 4 dmin x 2 methods = 8; pilot: 4 dmin x 5 seeds = 20 | 0 |

Verification snippets:
```
python3 -c "import csv; rows=[r for r in csv.DictReader(open('experiments/out/e2_pilot.csv'))]; \
  print(len(rows),'rows,',sum(r['check_ok']!='True' for r in rows),'checker failures')"
# -> 384 rows, 0 checker failures (same pattern for e3_fairness.csv: 360/0; e4_diversity.csv: 28/0)
```
Additional checks: e2 `feasible==True` for all 384 rows, status all `ok`. e4 `diversity_satisfied==True` for all
28 rows — **no unsatisfied diversity floors** (grep for `False` finds none).

Artifacts produced (all under experiments/out/, owned by C2):
`e2_run.log`, `e2_pilot.csv`, `manifest_e2.json`, `e3_run.log`, `e3_fairness.csv`, `manifest_e3.json`,
`e4_run.log`, `e4_diversity.csv`, `manifest_e4.json`, `_tmp_instance.json`, `_tmp_solution.json` (scratch),
`RUN_NOTES.md`. `--phase aggregate` NOT run; `paper/generated/` untouched.

## Anomalies

1. **[SUPERSEDED — see addendum] E3 lambda_H sweep has a sticky-config interaction (data labeled correctly, ablation identity shifted).**
   `phase_e3` mutates `base_inst["config"]` in place across the grid, so each grid point deep-copies the
   *previous* point's config. The intended "worst-day off" grid point `(lambda_member=None, lambda_day=0.0)`
   therefore inherits `lambda_member=4.0` from the preceding sweep point instead of the pilot base
   `lambda_member=1.0`. The CSV rows record the true config used (`lambda_member=4.0, lambda_day=0.0`), so the
   data is self-consistent — but the on/off ablation of `lambda_day` is measured at `lambda_member=4.0`, not at
   the base `1.0`. Reported as-is, NOT patched (driver is read-only for C2).
2. **E2 `n20_d2_p2`: ALNS identical to greedy on all 30 seeds** (L1 = 0.8924, std 0.00000; this is also the one
   instance where local search exactly ties greedy). Either the greedy solution is already locally optimal for
   the ALNS neighborhood/acceptance, or the search cannot escape it at this size. Not a failure: checker passes,
   feasible, but worth a sentence in the paper.
3. E4 small-instance exact walls are ~1.4-2.8 s (`time_limit=90` never binding); nothing anomalous, recorded for
   completeness.

## Five scientifically notable numbers

1. **ALNS >> greedy on all 12 pilot instances; improvement grows then shrinks with size.** Mean L1 (maximize;
   mean over 30 ALNS seeds): n=20 0.8819 vs greedy 0.7761 (**+13.6%**); n=40 0.6746 vs 0.4613 (**+46.2%**);
   n=60 0.4542 vs 0.3582 (**+26.8%**). ALNS >= greedy on 12/12 instances.
2. **The internal `local` search is dominated by plain greedy on 10 of 12 instances** (mean L1 by size
   0.5674 / 0.4288 / 0.3027 vs greedy 0.7761 / 0.4613 / 0.3582; local beats greedy only on n40_d1_p2 and
   n40_d2_p2, ties on n20_d2_p2). A supposedly-improving post-processor is net-negative here — worth
   investigating or at least disclosing.
3. **Utility cost of diversity is small and lands entirely on the last alternatives.** Small exact cell
   (k=3 plans): sum-L1 5.9087 at dmin=0.0 -> 5.7056 at dmin=0.6 (**-3.4%**), with plan-1 and plan-2 L1 unchanged
   (1.9696) and plan-3 taking the whole hit (1.9696 -> 1.7664, **-10.3%**). Pilot n20_d1_p2 (ALNS, 5 seeds):
   sum-L1 2.9934 -> 2.8567 (**-4.6%**), plan-1 L1 untouched (1.0061 at every dmin).
4. **ALNS matches the exact bound on the small diversity cell.** sum-L1 exact vs ALNS: dmin=0.0: 5.9087 vs
   5.9087 (identical); dmin=0.2/0.4: 5.7063 vs 5.7056 (gap 0.0007, ~0.01%); dmin=0.6: 5.7056 vs 5.7056
   (**identical**). On this cell the heuristic is effectively optimal while ~1.5-2x faster wall-per-cell.
5. **Worst-day term on/off barely changes behavior on the D=1 rep instances.** At lambda_member=4.0 (see anomaly
   1), turning lambda_day 0.5 -> 0.0 leaves pilot_hoankiem_n40_d1_p4 solutions *bit-identical in cost
   structure* (L2 = 529.2 both; L1 differs by exactly 0.5*mu = 0.0722: 0.7175 -> 0.6453) — i.e. the search
   visits the same incumbent with the term off; n40_d1_p2 shifts only slightly (L2 580.6 -> 561.4). The
   lambda_member sweep itself (0 -> 4 at lambda_day=0.5) raises worst-member fairness nu only modestly
   (p2: 0.2380 -> 0.2364 peak 0.2472 at lm=2; p4: 0.1452 -> 0.1252, non-monotone) while L1 nearly triples on p2
   (0.3771 -> 1.3095) — i.e., L1 inflation is mostly the added fairness *term in the objective*, not better
   underlying plans.

Total wall across the three phases: 4288.2 s (~71.5 min). E2 projected ~70 min from ALNS probes (n20 ~2 s,
n40_d2 ~15 s, n60_d2 ~31 s per seed) and completed well inside the ~75-min threshold, so the n20/n40-only
fallback was not needed.

4. **Concurrent activity noticed:** `experiments/run_all.py` mtime = 07:24 (i.e., between my E3 and E4
   launches) and `manifest_aggregate.json` appeared at 07:23 — another actor (presumably the lead) modified the
   driver and ran aggregate while C2 was working. C2 never edited `run_all.py`; E2/E3 ran against the version
   inspected at ~06:02, E4 (07:28) against the modified one — E4's log format and 28-row structure match the
   inspected version's code, so the modification appears not to affect the E4 path. A 0-byte `e3_run2.log`
   (07:24) likewise is not from C2.

---

## Lead reconciliation addendum (2026-08-27, after C2's notes)

- **Anomaly 1 (E3 grid confound) RESOLVED.** The sticky-config bug C2 correctly identified was
  fixed in `experiments/run_all.py` (commit "E3 grid confound fixed"): the grid is now explicit
  `(lambda_member, lambda_day)` pairs `[(0,.5),(.5,.5),(1,.5),(2,.5),(4,.5),(1,.0)]`, deep-copied
  from the on-disk instance every iteration. The **final** `experiments/out/e3_fairness.csv`
  (360 rows, all checker-clean) is the corrected-grid rerun (`e3_run3.log`, 3632 s). C2's E3 wall
  time and row counts above describe the superseded first run; C2's analysis prose remains valid
  for interpreting the corrected table. Do not cite first-run E3 numbers anywhere.
- **Anomaly 5 wording**: the D=1 lambda_D observation is vacuous by construction (used-days mu on a
  single used day is that day's utility); the meaningful D=2 measurement is in the corrected CSV
  and shows no positive measured effect on these budget-bound pilot cells (see paper Sec. 7, Q3).
  The framing "barely changes behavior" is superseded.
- The E2 anomaly 2 (n20_d2_p2 constructive saturation) stands and is disclosed in the paper (Q2).
- Paper tables/figures consume only: e1_exact.csv (800 rows), e2_pilot.csv (384), the corrected
  e3_fairness.csv (360), e4_diversity.csv (28). All checker-clean.
- **Camera-ready (2026-08-28, defense round 2 accepted)**: e1's n=10 envelope edge extended to 30
  seeds (J3-Q2): `e1_exact.csv` 800 → 960 rows; the 800 pre-existing rows are preserved at ≤1e-9
  (0 moved cells; last-ULP prints frozen); `experiments/out/e5_multicell.csv` (30 rows) added as the
  cell-generality arm check; slack probe now covers the day-2 family.
- **Revision-2 (2026-08-28)**: after the D1 hash-order fix landed, every committed row was
  re-derived under the fixed code. e1 (800) and e4 (28) reproduce at <=1e-9 with zero moved
  cells; e2 (384) and e3 (360) had 4 and 31 ALNS rows move from ULP-level tie flips in the
  efficiency-ranked insertion order (trajectory divergence; feasibility/checker verdicts
  unaffected) and were re-committed from the canonical post-fix rerun. Full enumeration and
  mechanism: experiments/out/REV2_DETERMINISM.md. C2's per-phase walls/row-count tables remain
  historically accurate for the original first-pass runs.
