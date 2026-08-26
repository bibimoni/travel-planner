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
