# Checker-invocation transient repair log (full disclosure)

During the first E2 grid run (384 rows), the per-row subprocess call
`python3 -m spip.check <inst> <tmp>` returned nonzero with empty stdout on 3 rows
(alns: pilot_hoankiem_n20_d1_p4 seed 10; pilot_hoankiem_n20_d2_p2 seeds 18, 29).
Re-running the identical (instance, method, seed) triples reproduced solver
outputs with **bit-identical L1** (e.g. 0.7572745150096452) — the solver runs
are deterministic across processes — and the checker then returned exit 0 with
`"feasible": true`, no violations. Diagnosis: transient subprocess-level flake
(spawn/io), not a data or solver defect: the checked-in CSV rows were repaired
only after float-identical reproduction and only in the two audit columns
(`check_ok`, `check_violations`). All 384 rows now carry checker-verified
verdicts. Date: 2026-08-26.

## Addendum (R3 migration era)

The incident and repair above belong to the **pre-migration** E2 CSV superseded at
commit `7d5a633` (R3 energy/fare migration). The named (instance, seed) L1 values quoted
above are pre-migration numbers and no longer match the current artifact, which was
regenerated in full; the regeneration log (`phase_e2`, all 12 pilot instances) contains
no transient flake, so no second repair was needed or applied. This file is retained as
the disclosure record of the *first* incident; the prose in the paper names this scope.
