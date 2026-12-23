# Solver benchmark

Rust-only latency harness for the worker solver. It calls the same `solve::solve` entry
point used by the worker and records wall time, in-process solve time, status, and the
objective of the first plan.

## Methods

- `greedy`: regret-2 construction.
- `local`: best-improvement local search.
- `alns`: fairness-aware adaptive large neighborhood search; iterations come from the worker config (`min_iterations`, `max_iterations`, `iterations_per_poi_day`).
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
# Optional measurement overrides: --min-iterations N --max-iterations N
# --iterations-per-poi-day N --seed-from-name --alternatives N --min-diversity F
```

The CSV columns are `method,instance,n_pois,days,party,seed,repeat,wall_ms,inprocess_ms,status,complete,plans,l1,l2,iterations,attempts` (iterations in the last attempt and total solver attempts/restarts).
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

## Ticket 01 verification and baseline (2026-12-23, fix-01)

Measured at solver commit `868922f` on Apple M5 Pro (arm64, 24 GiB), macOS 26.4.1.
Every run was alone under `heavy.sh` with `caffeinate`; `pmset -g log` showed no `Sleep`
or `Wake` between 07:40:29 and 07:51:06 +0700. Raw CSVs are in
`workspace/benchmarks/results/` (gitignored, as the backend benchmark results are).

### a. Exact vs ALNS on the small reference sets

The two reference sets are reproduced byte-for-byte from the committed generator:

```bash
python3 workspace/benchmarks/instances/build_small_reference.py workspace/benchmarks/results/small_reference
B=workspace/benchmarks/solver/target/release/harmotrek-solver-bench
$B --instances workspace/benchmarks/results/small_reference/small_instances     --method exact --seed 1 --repeats 1 --time-limit 60 --out .../solver-ref-small-exact.csv
$B --instances workspace/benchmarks/results/small_reference/small_instances     --method alns  --seed-from-name --repeats 1 --time-limit 3600 --out .../solver-ref-small-alns.csv
$B --instances workspace/benchmarks/results/small_reference/small_instances_day2 --method exact --seed 1 --repeats 1 --time-limit 60 --out .../solver-ref-small2-exact.csv
$B --instances workspace/benchmarks/results/small_reference/small_instances_day2 --method alns  --seed-from-name --repeats 1 --time-limit 3600 --out .../solver-ref-small2-alns.csv
```

All 300 exact runs completed (`complete=true`); all 300 ALNS runs were feasible. Gap is
`(exact_L1 - alns_L1)/|exact_L1| * 100` (positive means ALNS is worse; tie within 1e-6%):

| set | n | draws | ties | worst gap | mean gap | >5% |
|---|---|---|---|---|---|---|
| `small_instances` | 6 | 60 | 60 | 0.0000% | 0.0000% | 0 |
| `small_instances` | 7 | 60 | 60 | 0.0000% | 0.0000% | 0 |
| `small_instances` | 8 | 60 | 60 | 0.0000% | 0.0000% | 0 |
| `small_instances` | 10 | 60 | 56 | 8.2671% | 0.1461% | 1 |
| `small_instances_day2` | 6 | 10 | 9 | 0.0251% | 0.0025% | 0 |
| `small_instances_day2` | 8 | 10 | 10 | 0.0000% | 0.0000% | 0 |
| `small_instances_day2` | 10 | 10 | 10 | 0.0000% | 0.0000% | 0 |

Every case above 5%: `small_n10_d2_p2_s25` (day 2 binds; exact L1 2.249568160,
ALNS 2.063593964, gap 8.2671%). The original 6-instance `instances/small` set (5 ALNS
seeds, 30 runs) still matched exact in all 30 runs (max gap 0.0000%).

### b. Rust vs Python on the pilot instances

12 pilots, seeds 1-3, 10 s limit each; Rust final baseline files `solver-baseline-alns-s{1..3}.csv`,
Python `python3 -m spip.solve --method alns --seed S --time-limit 10` (36 pairs). L1 is
maximised, so higher is better:

| places | Rust mean L1 | Python mean L1 | Rust better / worse | mean (Python−Rust)/Python | Rust mean/max wall | Python mean/max wall | Rust iters mean | Python iters mean |
|---|---|---|---|---|---|---|---|---|
| 20 | 0.921300902 | 0.921324705 | 11 / 1 | +0.003% (Rust slightly worse in mean; one large loss) | 0.290 / 0.408 s | 1.612 / 2.288 s | 1550 | 1550 |
| 40 | 0.782468754 | 0.777053100 | 7 / 5 | −0.697% (Rust better) | 2.855 / 5.951 s | 8.026 / 10.341 s | 2400 | 1154 |
| 60 | 0.643597506 | 0.640153371 | 5 / 7 | −0.538% (Rust better) | 6.498 / 10.155 s | 10.199 / 10.330 s | 3196 | 727 |

Overall pair mean: Rust 0.782456 vs Python 0.779510 (Rust better by ratio of means;
16/36 pairs won). The earlier cap-2000 run (seeds 1-3) had Rust worse by ~0.8% overall;
after the iteration-cap investigation below, Rust is better on the 40/60-place means.
Sign convention: positive `(Python−Rust)/Python` means Rust is worse.

### c. Production baseline: 20, 40, 60 places at 10 s, seeds 1-5

`--time-limit 10` with default config (`max_iterations: 5000`, `iterations_per_poi_day: 40`,
`min_iterations: 1500`); 60 runs, all feasible:

| places | runs | mean L1 | mean L2 | mean wall | max wall | ended by themselves | time-limited |
|---|---|---|---|---|---|---|---|
| 20 | 20 | 0.921240464 | 923.828936 | 0.295 s | 0.434 s | 20/20 | 0/20 |
| 40 | 20 | 0.781838821 | 1082.397777 | 2.770 s | 5.951 s | 20/20 | 0/20 |
| 60 | 20 | 0.643102446 | 1073.495109 | 6.524 s | 10.197 s | 15/20 | 5/20 |

Which limit decides: at **20 and 40 places the iteration cap decides every run** (all
finish far under 10 s); at **60 places 15/20 finish by the iteration cap and 5/20 hit
the 10 s clock** — all five time-limited runs are `n60_d2_p2` (2411-3474 iterations of
the 4800 cap); `n60_d2_p4` completes its 4800 iterations in 8.0-8.5 s.

### d. Iteration-cap investigation (fix-01 point 2)

- Iteration counts at 10 s: Python's 10 s limit often stops well below the 2000 cap
  (mean 727 iterations at n60; 1154 at n40), while Rust's cap-2000 run used only
  1.4-9.0 s (mean 4.7 s n60) and always reached 2000 iterations.
- Same-iterations check (Rust forced 2000 iterations with a long limit, 10 seeds on n60:
  mean L1 0.637104 vs Python e2 30 seeds at 2000 iterations 0.641460; Rust worse by
  ~0.68%, within about 1.8 standard errors), and same-time 10 s check showed the
  cap-2000 deficit was mostly unused budget plus cooling schedule, not an algorithmic
  defect.
- Tested caps 2000/3000/4000/5000 at 10 s on pilots: n20 unchanged; n40 improved from
  2000→3200 (cap ≥3200); n60 improved with 2400/4800 iterations; cap 5000 (allowing the
  formula's 4800 maximum) gave mean L1 0.643102 at n60 vs 0.634386 at cap 2000.
  Raising the cap further has no effect up to n=60 (the per-POI-day formula caps at
  4800), and a huge cap only stretches cooling past the 10 s clock (tested: 100000 cap
  degraded n60). Chosen `max_iterations: 5000`.
- Production alternatives check: `--alternatives 3 --min-diversity 0.05`, seeds 1-3
  (36 runs, all feasible): mean wall 2.11 s (max 3.28 s), 169-1600 iterations (the
  shared per-alternative time slice decides, not the iteration cap); 30/36 returned
  3 plans, n20 shortfall 6/12 returned 1 plan (diversity floor shortfall, reported
  honestly by `diversity_satisfied=false`).
