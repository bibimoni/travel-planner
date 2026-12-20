# Solver benchmark

Rust-only latency harness for the worker solver. It calls the same `solve::solve` entry
point used by the worker and records wall time, in-process solve time, status, and the
objective of the first plan.

## Methods

- `greedy`: regret-2 construction.
- `local`: best-improvement local search.
- `alns`: fairness-aware adaptive large neighborhood search (fixed default
  iterations when no time limit is reached).
- `exact`: complete enumeration for the small-instance envelope.

`exact` is measured on the small instances only; the pilot grid uses `greedy`, `local`,
and `alns`.

## Run

```bash
cargo build --release --manifest-path workspace/benchmarks/solver/Cargo.toml
B=workspace/benchmarks/solver/target/release/harmotrek-solver-bench
$B --instances workspace/benchmarks/instances/pilot --method greedy --repeats 3 --time-limit 3600 --out workspace/benchmarks/results/solver-pilot-greedy.csv
$B --instances workspace/benchmarks/instances/pilot --method local  --repeats 3 --time-limit 3600 --out workspace/benchmarks/results/solver-pilot-local.csv
$B --instances workspace/benchmarks/instances/pilot --method alns   --repeats 3 --time-limit 3600 --out workspace/benchmarks/results/solver-pilot-alns.csv
$B --instances workspace/benchmarks/instances/small --method exact   --repeats 10 --time-limit 60   --out workspace/benchmarks/results/solver-small-exact.csv
```

The CSV columns are `method,instance,n_pois,days,party,seed,repeat,wall_ms,inprocess_ms,status,complete,plans,l1,l2`.
Wall time is measured around the full `solve::solve` call; in-process time comes from the
worker metadata. Run one process per instance/method/repeat from a quiet machine.

## Larger stress set

`workspace/benchmarks/instances/large80` contains four synthetic $n=80$ stress instances
(1/2 days × 2/4 members). `build_large80.py` derives them from the four $n=60$ pilot files by
adding 20 synthetic POIs copied from alternating pilot POIs with deterministic coordinate
offsets; the added POIs are not original OSM data. Run the same three heuristic methods:

```bash
B=workspace/benchmarks/solver/target/release/harmotrek-solver-bench
$B --instances workspace/benchmarks/instances/large80 --method greedy --repeats 3 --time-limit 3600 --out workspace/benchmarks/results/solver-large80-greedy.csv
$B --instances workspace/benchmarks/instances/large80 --method local  --repeats 3 --time-limit 3600 --out workspace/benchmarks/results/solver-large80-local.csv
$B --instances workspace/benchmarks/instances/large80 --method alns   --repeats 3 --time-limit 3600 --out workspace/benchmarks/results/solver-large80-alns.csv
```
