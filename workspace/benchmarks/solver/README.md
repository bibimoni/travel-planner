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

## Ticket 01 verification and baseline (2026-12-23)

Measured at solver/checker commit `b89bcc7` on the final code (later commits are
documentation/ticket only), on Apple M5 Pro (arm64, 24 GiB), macOS 26.4.1. Every run
was alone under `heavy.sh`; the machine was kept awake with `caffeinate`, and
`pmset -g log` showed no `Sleep` between 06:34:46 and 06:42:34 +0700. Raw CSVs are in
`workspace/benchmarks/results/` (gitignored, as the backend benchmark results are).

### a. Rust exact vs ALNS on the small instances (6, 8, 10 places)

```bash
B=workspace/benchmarks/solver/target/release/harmotrek-solver-bench
for seed in 1 2 3 4 5; do
  $B --instances workspace/benchmarks/instances/small --method alns --seed $seed --repeats 1 --time-limit 3600 \
    --out workspace/benchmarks/results/solver-small-alns-s${seed}.csv
done
$B --instances workspace/benchmarks/instances/small --method exact --seed 1 --repeats 1 --time-limit 60 \
  --out workspace/benchmarks/results/solver-small-exact.csv
```

The exact solver completed on all 6 instances (`complete=true`, longest 107 ms, L1:
n6 1.509834478, n8 1.832355539, n10 1.969555981 for both 1 and 2 days). All 30 ALNS
runs (6 instances × seeds 1-5) were feasible and matched the exact L1 in every case:
**maximum gap 0.00%**, inside the 5% limit.

### b. Rust vs Python on the pilot instances

Same 12 pilot JSONs (byte-identical in `python-ref/data/instances`), seeds 1-3,
10 s time limit for each solver:

```bash
# Rust
for seed in 1 2 3; do
  $B --instances workspace/benchmarks/instances/pilot --method alns --seed $seed --repeats 1 --time-limit 10 \
    --out workspace/benchmarks/results/solver-pilot-rust-s${seed}.csv
done
# Python reference (run from the scratchpad checkout; not committed)
for seed in 1 2 3; do
  for inst in data/instances/pilot_hoankiem_n{20,40,60}_d{1,2}_p{2,4}.json; do
    python3 -m spip.solve --instance "$inst" --method alns --seed $seed --time-limit 10 --out /tmp/...json
  done
done
```

36 paired runs per language (12 instances × 3 seeds), all `feasible` / `ok`:

| places | Rust mean L1 | Python mean L1 | Rust ≥ Python | mean (Python − Rust)/Python | Rust mean / max wall | Python mean / max wall | Python runs near 10 s |
|---|---|---|---|---|---|---|---|
| 20 | 0.921300902 | 0.921324705 | 11/12 | −0.016% | 0.29 / 0.41 s | 1.64 / 2.54 s | 0/12 |
| 40 | 0.773019961 | 0.777053100 | 6/12 | +0.684% | 2.08 / 3.48 s | 8.01 / 10.32 s | 6/12 |
| 60 | 0.632444815 | 0.640153371 | 3/12 | +1.631% | 4.69 / 9.03 s | 10.21 / 10.31 s | 11/12 |

Over all 36 pairs the mean difference was +0.77% in Rust's favour (13/36 wins for
Rust); extremes were Rust better by 10.9% (`n60_d1_p4` seed 3) and worse by 7.0%
(`n40_d2_p4` seed 3). Note: the Python wall-clock limit stopped 6/12 n40 and 11/12 n60
Python runs at ~10 s, while all Rust runs finished by their iteration cap before 10 s;
the RNG and seed derivation also differ. The Python reference still has the reward
bug and its worst-removal helper uses the trip start base and omits the return leg (the
ticket's note that Python uses the day's hotel was not accurate for this checkout), so
the two distributions are close but not bit-paired.

### c. Production-limit baseline: 20, 40, 60 places at 10 s, seeds 1-5

```bash
for seed in 1 2 3 4 5; do
  $B --instances workspace/benchmarks/instances/pilot --method alns --seed $seed --repeats 1 --time-limit 10 \
    --out workspace/benchmarks/results/solver-baseline-alns-s${seed}.csv
done
```

20 runs per size (4 instances × seeds 1-5), all `feasible`:

| places | runs | mean L1 | mean L2 | mean wall | max wall | ended by themselves < 10 s |
|---|---|---|---|---|---|---|
| 20 | 20 | 0.921240464 | 923.828936 | 0.294 s | 0.419 s | 20/20 |
| 40 | 20 | 0.773647827 | 1043.338399 | 2.005 s | 3.466 s | 20/20 |
| 60 | 20 | 0.634385927 | 1140.918722 | 4.743 s | 8.992 s | 20/20 |

At 20, 40 and 60 places the **iteration cap** decided every baseline run, not the 10 s
clock: the default cap is `min(2000, max(1500, 40*n*d))` ALNS iterations, and all 60
runs finished before 10 s (0/60 reached the time limit). The 60-place `d2_p4` runs came
closest (up to 8.99 s), so a slower machine or a higher iteration cap would start
hitting the time limit there.
