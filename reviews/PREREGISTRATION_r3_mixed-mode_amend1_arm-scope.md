# Amendment 1 — arm-scope pre-pass extension (committed BEFORE the arm runs)

Frozen parents: `PREREGISTRATION_r3_mixed-mode.md` (A6) + `decision_r3_item4_per-leg-modes.md` (A4/A5/A7).

The A7 observability pre-pass ran on the three A6 calibration families (15 cells, committed
`experiments/out/mode_observability.json`). The full arm (item-11 contract: "pilot instance
family, budget sweep reproducing the walk↔car flip") needs the same pre-pass over the ARM's
cell set **before it runs** — this amendment pins that set:

- **Arm families (pinned):** all ten Hoàn Kiếm pilots `pilot_hoankiem_{n20,n40}×{d1,d2}×{p2,p4}`
  and `pilot_hoankiem_n60_d1_{p2,p4}` (the shipped pilot family at n ≤ 60; n1000/p8 pilots are
  out of ALNS routine budget and stay out, as in E2).
- **Budget multipliers (pinned):** {0.5, 1.0, 1.5, 2.0} (the A6 calibration multipliers).
- **Search regime (frozen by A6):** w_c = 2e-4, w_t = 5e-4; bucket-free per A4;
  GrabCar HN fares per A8 freeze.
- **Comparator:** the same cells walk-only (mode-fixed) at identical weights — delta columns
  are descriptive (unknown-gap evidence per the A5 claim ceiling).
- **Methods/seeds (pinned):** greedy, local (deterministic, once per cell), ALNS seeds 0–4.
- **Pre-pass:** `tools/mode_observability.py` gains an `arm_cells` block over these 40 cells,
  committed alongside this file, before any arm solve is launched.
- **Changes after first arm solve:** extending families/multipliers/seeds post-run voids this
  amendment for mode-choice conclusions (same rule as the parent pre-registrations).
