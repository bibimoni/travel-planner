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

The CSV columns are `method,instance,n_pois,days,party,seed,repeat,wall_ms,inprocess_ms,status,complete,plans,l1,l2,iterations,attempts,plan_l1s,min_distance,travel_minutes,places,leg_modes` (iterations in the last attempt, total solver attempts/restarts, the L1 of every plan separated by `;`, the smallest F9 distance between two plans, and the travel minutes of the first plan the places of every plan, and the way of travelling of every leg).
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

## Hourly factors: how much do they matter? (ticket 04, 2026-12-24)

The factors of motorbike and car in `config/api/config.yaml` are our assumption, so the pilots were solved with the
factors as configured (`base`), without any rush hour (`low`) and with twice the extra time (`high`). Road = straight
line x 1.66 (the median detour on the research branch's data), 25 km/h without traffic: both assumed too. Walking is
flat now; the pilots keep their old profile (`walk-old`), `walk-flat` is the same trip without it.

```bash
python3 workspace/benchmarks/instances/hourly_sensitivity.py build /tmp/hourly
# for each variant folder and seeds 1 and 2; walk-old is workspace/benchmarks/instances/pilot itself
$B --instances /tmp/hourly/car-low --method alns --seed 1 --time-limit 3600 --restarts-without-improvement 1 --out /tmp/hourly-csv/car-low-s1.csv
python3 workspace/benchmarks/instances/hourly_sensitivity.py compare /tmp/hourly-csv
```

The 2-day pilots were measured again with the empty-day fix (see "Ticket 01" below); the 1-day rows are from
commit `0d58a45`. No run was cut by the clock. `-s*` is the better of the two seeds. The rows that
compare seed 1 with seed 2 change nothing but the seed: they are the noise to hold the others against.

| from | to | same places | mean share of places changed (max) | mean L1 change (worst) | mean travel minutes |
|---|---|---|---|---|---|
| `walk-old-s1` | `walk-old-s2` | 4/12 | 25.9% (54.5%) | +0.46% (-1.62%) | 122.8 → 119.1 |
| `walk-old-s*` | `walk-flat-s*` | 3/12 | 25.3% (55.6%) | +1.76% (-2.08%) | 119.7 → 109.5 |
| `motorbike-base-s1` | `motorbike-base-s2` | 3/12 | 28.0% (57.1%) | -0.59% (-3.61%) | 44.2 → 44.4 |
| `motorbike-base-s*` | `motorbike-low-s*` | 2/12 | 26.3% (46.2%) | +0.51% (-1.09%) | 44.5 → 40.0 |
| `motorbike-base-s*` | `motorbike-high-s*` | 3/12 | 24.5% (68.8%) | -0.22% (-4.22%) | 44.5 → 51.3 |
| `car-base-s1` | `car-base-s2` | 3/12 | 21.6% (53.3%) | +0.58% (-0.96%) | 49.6 → 53.5 |
| `car-base-s*` | `car-low-s*` | 4/12 | 21.9% (45.0%) | +0.14% (-1.62%) | 52.3 → 39.2 |
| `car-base-s*` | `car-high-s*` | 3/12 | 23.4% (53.3%) | -0.67% (-2.82%) | 52.3 → 68.7 |

- Which places are chosen changes about as much as between two seeds (22-28% either way), and other factors move mean
  L1 by less than 1% (walking without its old profile: +1.8%).
- What changes is the time on the road, so the arrival times a member reads: car -25% / +31%, motorbike -10% / +15%.
- The pilots lie within Hoàn Kiếm, where a leg takes a few minutes. Longer legs will feel the factors more; not measured.

**Old plans are unchanged.** The solver before this work (`ccae40f`) and after it gave the same rows on all 12 pilots
for k=1 seeds 1 and 2 and k=3 seed 1 (same options as above): 36 of 36 equal in every column but the wall time,
including the places in visiting order. The CSV has two new last columns for this, `travel_minutes` and `places`.

## Walking and car mixed, against walking only (ticket 05, rerun 2026-12-24)

Heuristic results (`alns`), no optimality claim. The 12 pilots as they are (`near`) and with every distance five times
as long (`far`, made up to get trips nobody walks), once on foot only and once with walking or a car per leg. Car prices
are GrabCar's for Hà Nội with the high end of the hourly factors, as in `config/api/config.yaml`. In the mixed variants a
walk may take at most 30 minutes, as in production; the walking-only ones have no such cap.

```bash
python3 workspace/benchmarks/instances/mixed_modes.py build /tmp/mixed
# for near-walk, near-mixed, far-walk, far-mixed and seeds 1 and 2, one run at a time
$B --instances /tmp/mixed/near-mixed --method alns --seed 1 --time-limit 10 --out /tmp/mixed-csv/near-mixed-s1.csv
python3 workspace/benchmarks/instances/mixed_modes.py compare /tmp/mixed-csv
```

Apple M5 Pro, 24 GiB, 10 s limit. 24 = 12 pilots x 2 seeds. Measured again 18:11-18:23 +0700 under `heavy.sh`, no
sleep in `pmset -g log`; the first measurement ran on a partly sleeping laptop and is in the git history of this file.
The worker has the empty-day fix (see "Ticket 01" below).

| pilots | plans found, walking → mixed | mean L1 (better / same / worse) | mean visits | mean travel minutes | legs by car | mean solve time |
|---|---|---|---|---|---|---|
| near | 24/24 → 24/24 | 0.759 → 0.865 (15 / 2 / 7) | 11.2 → 13.1 | 170.7 → 129.0 | 133/348 | 6.7 → 8.4 s |
| far | 24/24 → 24/24 | 0.403 → 0.607 (17 / 2 / 5) | 6.2 → 10.0 | 359.6 → 277.1 | 146/274 | 3.6 → 7.2 s |

The first version let the 30-minute cap empty whole days when the budget paid no ride. Such a day now starts a second
search inside the same 10 s, in which a walk may be longer where the budget does not pay the ride
(`long_walk_time_limit_s`). The pilots that needed it, or still have an empty day:

| pilot (seed 1 / seed 2) | walking only | mixed | empty days, mixed |
|---|---|---|---|
| near n20_d2_p2 | 0.892 / 0.892 | 0.892 / 0.892 | 1 / 1, as when walking |
| near n20_d2_p4 | 0.921 / 0.921 | 0.920 / 0.920 | 0 |
| far n20_d2_p2 | 0.789 / 0.789 | 0.789 / 0.789 | 0 |
| far n20_d2_p4 | 0.513 / 0.513 | 0.647 / 0.647 | 0 |
| far n40_d2_p2 | 0.792 / 0.783 | 0.792 / 0.768 | 0 |
| far n40_d2_p4 | 0.461 / 0.429 | 0.663 / 0.655 | 0 / 1 |
| far n60_d2_p2 | 0.578 / 0.618 | 0.665 / 0.610 | 0 |
| far n20_d1_p2 | 0.404 / 0.404 | 0.216 / 0.216 | 0 |

`far` `n40_d2_p4` seed 2 keeps an empty day and is still higher than walking only. `far` `n20_d1_p2` stays below walking
only: its one day has stops, so the cap holds there. The mixed search is also slower per iteration: on the 40 and 60
place pilots its last attempt often gets tens to a few hundred iterations where walking only gets hundreds to thousands.

Instances with one mode were untouched by the mixed search: the pilots (`alns`, k=1 seeds 1 and 2, k=3 seed 1) gave the
same 36 rows with `bfe20ce`, `7702baf` and the fix, in every column but the times (measured before the empty-day fix).

## Area grouping (ticket 09, 2026-12-24): tried, not kept

Idea: group places by road time and finish one area before the next (cluster-based TOPTW heuristics, Gavalas et al.).

**Tried.** Areas by complete linkage over the instance's road matrix, the slower direction counting: every pair in an
area at most T minutes apart, T = 10 and 15 (the only two tried). An ALNS destroy move took all optional stops of one
area out for the repair to rebuild; on equal L1, fewer area changes won, before L2 (restarts still compared L1, L2).
L1 and the checker were unchanged, and with the feature off the plans equalled those without the code (20 runs).

**Measured.** The 12 pilots with the walking roads of the router, plus 8 Đà Nẵng instances made from
`seed/roads/roads.json` (its 12 places, the synthetic fields of the 20-place pilots, hotel placed at the Chăm museum;
walking and motorbike, 1 and 2 days, 2 and 4 people). Seeds 1-5, 10 s, one run at a time, off / T=10 / T=15 in rotating
order, on a worker with the empty-day fix. Apple M5 Pro, 17:43-18:08 +0700 under `heavy.sh`, no sleep in `pmset -g log`.
Area changes are consecutive stops of a day in different areas, counted for all sides with the areas of T=10 and of
T=15. Iterations are those of the last attempt. W/T/L is L1 against "off", run by run. The spread is the range over
the five seeds of the group's mean L1 with the feature off.

| group | side | mean L1 (spread) | travel min | changes, T=10 / T=15 | iterations | W / T / L |
|---|---|---|---|---|---|---|
| 20 places | off | 0.9315 (0.0197) | 110.3 | 3.70 / 3.60 | 1550 | |
| | T=10 | 0.9310 | 111.3 | 3.75 / 3.60 | 1550 | 3 / 14 / 3 |
| | T=15 | 0.9277 | 109.3 | 3.55 / 3.55 | 1550 | 5 / 12 / 3 |
| 40 places | off | 0.8156 (0.0281) | 135.2 | 7.35 / 4.65 | 1468 | |
| | T=10 | 0.8164 | 143.4 | 7.65 / 5.00 | 1594 | 8 / 3 / 9 |
| | T=15 | 0.8220 | 143.1 | 7.50 / 5.30 | 1356 | 13 / 0 / 7 |
| 60 places | off | 0.6347 (0.0071) | 158.9 | 8.95 / 7.90 | 1024 | |
| | T=10 | 0.6366 | 153.1 | 8.25 / 7.15 | 790 | 11 / 1 / 8 |
| | T=15 | 0.6346 | 154.6 | 8.40 / 7.40 | 664 | 10 / 0 / 10 |
| Đà Nẵng, walking | off | 0.6396 (0.0047) | 145.2 | 3.75 / 2.50 | 1500 | |
| | T=10 | 0.6408 | 147.3 | 3.65 / 2.55 | 1500 | 2 / 17 / 1 |
| | T=15 | 0.6405 | 145.8 | 3.75 / 2.50 | 1500 | 2 / 17 / 1 |
| Đà Nẵng, motorbike | off | 0.7548 (0.0000) | 76.5 | 3.00 / 2.50 | 1500 | |
| | T=10 | 0.7548 | 76.9 | 2.75 / 2.25 | 1500 | 0 / 20 / 0 |
| | T=15 | 0.7548 | 76.9 | 2.75 / 2.25 | 1500 | 0 / 20 / 0 |

**Decision: not kept.** The rule, fixed before measuring: keep it only if mean L1 is higher at 40 and at 60 places by
more than the spread between seeds, and lower nowhere by more than that spread. The largest gains are +0.0064 at 40
(spread 0.0281) and +0.0019 at 60 (spread 0.0071): noise. It did not clearly lower area changes either. Code and config
are removed. The Đà Nẵng catalog has only 12 places and its bridges are part of the road times, so a case where two
banks are close in a straight line but far by road hardly occurs; a larger catalog there was not tested.

## Real roads against straight lines (ticket 03, 2026-12-24)

The 12 pilots as in the ticket 01 baseline (walking, straight line at 4.5 km/h) and with the walking roads of the
router the road job uses (map `vietnam-20261224`; median road 1.25 straight lines, speed about 5.1 km/h). Both sides
were run, one after the other, with the hourly profile of the pilots. The 2-day pilots were measured again with the
empty-day fix (see "Ticket 01" below), 23:10-23:54 +0700; the 1-day rows are from the first run. k=1, 10 s, seeds 1-5, compared seed by seed.
Heuristic results, no optimality claim. Apple M5 Pro, under `heavy.sh`, no sleep in `pmset -g log`.

```bash
# <router> is the `router` service of the `roads` profile, its port 8002 published
python3 workspace/benchmarks/instances/real_roads.py build <router> /tmp/roads
# for seeds 1-5: the pilot folder as straight-s<seed>.csv and /tmp/roads as road-s<seed>.csv
$B --instances workspace/benchmarks/instances/pilot --method alns --seed 1 --time-limit 10 --out /tmp/roads-csv/straight-s1.csv
$B --instances /tmp/roads --method alns --seed 1 --time-limit 10 --out /tmp/roads-csv/road-s1.csv
python3 workspace/benchmarks/instances/real_roads.py compare /tmp/roads-csv
```

| places | runs | plans found | mean L1 | mean share of places changed | mean visits | mean travel minutes |
|---|---|---|---|---|---|---|
| 20 | 20 | 20 → 20 | 0.933 → 0.931 | 12.2% | 7.3 → 7.3 | 100.7 → 110.3 |
| 40 | 20 | 20 → 20 | 0.837 → 0.816 | 24.5% | 13.4 → 13.0 | 122.0 → 135.2 |
| 60 | 20 | 20 → 20 | 0.652 → 0.635 | 34.7% | 15.4 → 15.1 | 140.3 → 158.9 |

- Plans on real roads are a little worse by score, and they are the honest ones: walking takes 10-13% longer than
  straight lines promised. L1 falls by 0.1% (20 places), 2.5% (40) and 2.7% (60), with up to 0.4 visits less. The loss
  at 40 places was 0.7% before the empty-day fix: on the 2-day trips the fix raised the straight-line mean from 0.917
  to 0.939 and did not raise the road one (0.917 before, 0.911 now).
- At 40 places the places chosen change more than between two seeds on straight lines (25% against 18%, seed 1
  against 2; 23% between two seeds on roads), so the roads now do change the choice there; before the fix they did not.
  At 60 places it is noise (35% against 33%). At 20 places two seeds give the same places on straight lines, so the
  12% there is the roads.
- The pilots lie within Hoàn Kiếm. Longer trips, the other two ways of travelling and other cities are not measured.

## Ticket 02 note (2026-12-23)

The solver evaluator and independent checker now run the F7 energy ledger as a running peak
in visiting order, with `recovers` meal stops (signed fatigue bounded by `recovery_cap`).
Every benchmark instance in `workspace/benchmarks/instances/` and `small_reference/` has
only non-negative visit fatigue and no `recovers` stop, so its running peak equals the old
day total; the ticket 01 baseline of that time stayed valid and no new one was recorded.
The worker tests pin the same seed-1 small plan (`k_one_keeps_the_same_plan...`).

## Ticket 02 finish rerun (2026-12-23, HEAD `179791c`)

After the finish changes (energy ledger helper in `eval.rs`, unused member parameter
removed from `visit_fatigue`, `search.rs` pattern cleanup; `checker.rs` only validates
party maps) the reference sets and k=1 pilots seeds 1-5 were rerun on the same machine
under `heavy.sh` + `script` pty (pmset showed no Sleep during 20:31-21:01; no `caffeinate`).
The commands were the README commands above with `--out /tmp/realism-bench/<file>.csv`;
the new CSVs are not committed. Results:

- Reference sets (exact and ALNS on `small_instances` and `small_instances_day2`): all
  540 rows have the same status, plans, L1 and L2 as the committed CSVs (0 diffs). Exact
  vs ALNS is still 267 ties out of 270 pairs, worst gap 0.0648% (`small_n10_d2_p2_s25`),
  none above 5%.
- k=1 pilot seeds 1-5: seeds 1, 2 and 4 match the committed baseline rows on status,
  plans, L1 and L2. Two rows differ on L1/L2 because the 10 s wall clock cut the final
  attempt at different iteration counts (timing noise, not a logic change):
  - seed 3, `pilot_hoankiem_n40_d2_p2`: L1 1.017679466 vs baseline 1.015864235; L2
    1272.768549476 vs 1261.277269627 (112 vs 91 iterations in the final attempt, 3
    attempts, wall 10007.996 ms).
  - seed 5, `pilot_hoankiem_n60_d1_p4`: L1 0.353014284 vs baseline 0.350047252; L2
    672.778958261 vs 548.136017808 (1087 vs 2263 iterations, 6 vs 5 attempts, wall
    10005.362 ms).
  Status (`feasible`) and plan count (1) match in both cases.

## Ticket 14: plans compared by places (2026-12-24, commit `adda831`)

All k=3 runs (pilots and 5/7 days, seeds 1-5) were measured again with the commands of ticket 01,
01:14-01:26 +0700 under `heavy.sh`; `pmset -g log` shows no Sleep in that window. Of the k=3 tables
below, only the 1-day rows are still from that run.

- The only shortfall is `pilot_hoankiem_n20_d2_p2`: one plan in all 5 seeds, in under 2 s. Two nights
  cost 600 of the 646.8 budget; the 7 free places are all in the plan, and the cheapest of the
  other 13 costs 49.02, so no feasible plan can visit any of them.
- k=1 on the four 20-place pilots and the 6 small trips (seeds 1-5, no clock cut): same L1, L2,
  iterations and attempts as `bff82db` in all 50 runs. The other k=1 baselines were not rerun.

## Ticket 01 verification and baseline (2026-12-23, measured again 2026-12-24)

Measured with worker `1dbaa92f` (the fix that starts an empty day when filling it is worth more than one place):
the ALNS side of the small sets and of the 6-instance grid, the 2-day pilots (k=1, k=3) and the 5 and 7 days (k=1,
k=3), on Apple M5 Pro (arm64, 24 GiB), 2026-12-24, 18:36-18:39 (small sets), 23:10-23:21 and 23:48-23:54 +0700 (timed
runs), each run alone under `heavy.sh`, no sleep in `pmset -g log` in those windows.

The 1-day pilot rows are older (`528f570` for k=1, `adda831` for k=3): with one day there is no empty day beside a
used one, so the fix cannot change them. Checked on the 20-place 1-day pilots, k=1 and k=3, seeds 1-5: the same rows
with and without the fix, and the same as the committed ones. The exact runs were not repeated (the fix only names a
constant in `exact.rs`), nor the Python runs.

The Python pilot CSV was re-imported at 10:08 +0700 on 2026-12-23 from Python JSON outputs written 10:03-10:06 by the
`python3 -m spip.solve` commands (no `Sleep`/`Wake` in that window); L1/L2 are identical to the earlier import, wall
time and time-limited iteration counts differ.

Reproduce the instances and tables:

```bash
python3 workspace/benchmarks/instances/build_small_reference.py workspace/benchmarks/results/small_reference
python3 workspace/benchmarks/instances/build_long_pilot.py workspace/benchmarks/results/long_pilot
# The Python JSON files come from the python3 -m spip.solve loop under "Measurement commands".
PYOUT=/tmp/spip-python-pilots
python3 workspace/benchmarks/solver/import_python_results.py "$PYOUT" workspace/benchmarks/results/python-pilot-alns.csv
python3 workspace/benchmarks/solver/summarize.py workspace/benchmarks/results
```

Measurement commands (seeds 1-5 for Rust baselines, seeds 1-3 for Python pilots; exact
time-limit 60 s, ALNS reference time-limit 3600 s, production limit 10 s):

```bash
B=workspace/benchmarks/solver/target/release/harmotrek-solver-bench
# reference small sets (ALNS seed from filename)
$B --instances workspace/benchmarks/results/small_reference/small_instances --method exact --seed 1 --repeats 1 --time-limit 60 --out workspace/benchmarks/results/solver-ref-small-exact.csv
$B --instances workspace/benchmarks/results/small_reference/small_instances --method alns --seed-from-name --repeats 1 --time-limit 3600 --out workspace/benchmarks/results/solver-ref-small-alns.csv
$B --instances workspace/benchmarks/results/small_reference/small_instances_day2 --method exact --seed 1 --repeats 1 --time-limit 60 --out workspace/benchmarks/results/solver-ref-small2-exact.csv
$B --instances workspace/benchmarks/results/small_reference/small_instances_day2 --method alns --seed-from-name --repeats 1 --time-limit 3600 --out workspace/benchmarks/results/solver-ref-small2-alns.csv
# pilot and long k=1 and k=3 baselines
for seed in 1 2 3 4 5; do
  $B --instances workspace/benchmarks/instances/pilot --method alns --seed $seed --repeats 1 --time-limit 10 --out workspace/benchmarks/results/solver-baseline-alns-s${seed}.csv
  $B --instances workspace/benchmarks/results/long_pilot --method alns --seed $seed --repeats 1 --time-limit 10 --out workspace/benchmarks/results/solver-long-alns-s${seed}.csv
  $B --instances workspace/benchmarks/instances/pilot --method alns --seed $seed --repeats 1 --time-limit 10 --alternatives 3 --min-diversity 0.05 --out workspace/benchmarks/results/solver-k3-alns-s${seed}.csv
  $B --instances workspace/benchmarks/results/long_pilot --method alns --seed $seed --repeats 1 --time-limit 10 --alternatives 3 --min-diversity 0.05 --out workspace/benchmarks/results/solver-long-k3-alns-s${seed}.csv
done
# original 6-instance small grid (exact vs ALNS seeds 1-5)
$B --instances workspace/benchmarks/instances/small --method exact --seed 1 --repeats 1 --time-limit 60 --out workspace/benchmarks/results/solver-small-exact.csv
for seed in 1 2 3 4 5; do
  $B --instances workspace/benchmarks/instances/small --method alns --seed $seed --repeats 1 --time-limit 10 --out workspace/benchmarks/results/solver-small-alns-s${seed}.csv
done
# Python pilots: seeds 1-3, 10 s each, then import_python_results.py to python-pilot-alns.csv
# PY points at an extracted checkout of the research branch LLM-research (not in this repo)
PY=<path-to-extracted-python-ref-checkout>
PYOUT=/tmp/spip-python-pilots
mkdir -p "$PYOUT"
for seed in 1 2 3; do
  for inst in $PY/data/instances/pilot_hoankiem_n20_d1_p2.json $PY/data/instances/pilot_hoankiem_n20_d1_p4.json \
              $PY/data/instances/pilot_hoankiem_n20_d2_p2.json $PY/data/instances/pilot_hoankiem_n20_d2_p4.json \
              $PY/data/instances/pilot_hoankiem_n40_d1_p2.json $PY/data/instances/pilot_hoankiem_n40_d1_p4.json \
              $PY/data/instances/pilot_hoankiem_n40_d2_p2.json $PY/data/instances/pilot_hoankiem_n40_d2_p4.json \
              $PY/data/instances/pilot_hoankiem_n60_d1_p2.json $PY/data/instances/pilot_hoankiem_n60_d1_p4.json \
              $PY/data/instances/pilot_hoankiem_n60_d2_p2.json $PY/data/instances/pilot_hoankiem_n60_d2_p4.json; do
    name=$(basename "$inst" .json)
    (cd $PY && python3 -m spip.solve --instance "$inst" --method alns --seed $seed --time-limit 10 --out "$PYOUT/${name}-s${seed}.json")
  done
done
python3 workspace/benchmarks/solver/import_python_results.py "$PYOUT" workspace/benchmarks/results/python-pilot-alns.csv
```

The tables below are generated by `summarize.py` from those CSVs (not typed by hand):

### Exact vs ALNS on the small reference sets

| set | n | draws | ties | worst gap | mean gap | >5% |
|---|---|---|---|---|---|---|
| `small_instances` | 6 | 60 | 60 | 0.0000% | 0.0000% | 0 |
| `small_instances` | 7 | 60 | 60 | 0.0000% | 0.0000% | 0 |
| `small_instances` | 8 | 60 | 60 | 0.0000% | 0.0000% | 0 |
| `small_instances` | 10 | 60 | 57 | 0.0604% | 0.0017% | 0 |
| `small_instances_day2` | 6 | 10 | 10 | 0.0000% | 0.0000% | 0 |
| `small_instances_day2` | 8 | 10 | 10 | 0.0000% | 0.0000% | 0 |
| `small_instances_day2` | 10 | 10 | 10 | 0.0000% | 0.0000% | 0 |

Cases above 5%: none.

### Original 6-instance small grid (exact vs ALNS seeds 1-5)

| instances | pairs | ties | worst gap | mean gap |
|---|---|---|---|---|
| 6 | 30 | 30 | 0.0000% | 0.0000% |

### Production baseline (k=1, 10 s, seeds 1-5)

| instances | places | days | runs | mean L1 | mean L2 | mean wall | max wall | mean attempts | final attempt at cap | final attempt cut by clock |
|---|---|---|---|---|---|---|---|---|---|---|
| 2 | 20 | 1 | 10 | 0.959311812 | 861.476293 | 1.831 s | 3.395 s | 7.7 | 10 | 0 |
| 2 | 20 | 2 | 10 | 0.906284826 | 1037.852598 | 2.869 s | 5.087 s | 7.4 | 10 | 0 |
| 2 | 40 | 1 | 10 | 0.734014022 | 745.777071 | 8.777 s | 10.015 s | 8.0 | 4 | 6 |
| 2 | 40 | 2 | 10 | 0.939350512 | 1451.820820 | 10.138 s | 10.353 s | 3.1 | 0 | 10 |
| 2 | 60 | 1 | 10 | 0.509675055 | 661.324843 | 10.034 s | 10.082 s | 3.9 | 1 | 9 |
| 2 | 60 | 2 | 10 | 0.794901978 | 1549.414554 | 10.101 s | 10.124 s | 2.0 | 0 | 10 |

### Extended baseline: 5 and 7 days at 60 places (k=1, 10 s)

| instances | places | days | runs | mean L1 | mean L2 | mean wall | max wall | mean attempts | final attempt at cap | final attempt cut by clock |
|---|---|---|---|---|---|---|---|---|---|---|
| 2 | 60 | 5 | 10 | 1.003485553 | 3228.172444 | 10.080 s | 10.096 s | 2.0 | 0 | 10 |
| 2 | 60 | 7 | 10 | 1.000264903 | 3820.408553 | 10.081 s | 10.101 s | 2.0 | 0 | 10 |

### Production baseline with k=3 diverse plans (10 s)

| places | days | runs | 3 plans | 2 plans | 1 plan | mean wall | max wall | mean attempts | iterations range | plan 2 L1 below plan 1 (mean/max) | plan 3 L1 below plan 1 (mean/max) | least distance |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 20 | 1 | 10 | 10 | 0 | 0 | 2.682 s | 3.718 s | 11.6 | 1500-1500 | 1.0% / 1.9% | 4.6% / 11.0% | 0.222 |
| 20 | 2 | 10 | 5 | 0 | 5 | 3.497 s | 6.070 s | 8.8 | 1600-1600 | 0.5% / 0.6% | 1.3% / 3.6% | 0.222 |
| 40 | 1 | 10 | 10 | 0 | 0 | 8.633 s | 9.818 s | 7.6 | 78-1600 | 1.1% / 2.1% | 1.8% / 3.5% | 0.133 |
| 40 | 2 | 10 | 10 | 0 | 0 | 9.598 s | 9.838 s | 3.5 | 570-1660 | 2.5% / 6.4% | 3.5% / 7.5% | 0.125 |
| 60 | 1 | 10 | 10 | 0 | 0 | 9.796 s | 10.017 s | 4.3 | 28-2120 | 4.0% / 10.9% | 5.9% / 12.7% | 0.133 |
| 60 | 2 | 10 | 10 | 0 | 0 | 10.054 s | 10.097 s | 3.0 | 354-1243 | 1.2% / 4.8% | 2.3% / 5.0% | 0.154 |

### Extended baseline with k=3 diverse plans (10 s)

| places | days | runs | 3 plans | 2 plans | 1 plan | mean wall | max wall | mean attempts | iterations range | plan 2 L1 below plan 1 (mean/max) | plan 3 L1 below plan 1 (mean/max) | least distance |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 60 | 5 | 10 | 10 | 0 | 0 | 10.045 s | 10.063 s | 3.0 | 257-696 | 1.0% / 3.0% | 2.1% / 4.2% | 0.107 |
| 60 | 7 | 10 | 10 | 0 | 0 | 10.037 s | 10.051 s | 3.0 | 249-449 | 1.2% / 3.7% | 2.4% / 4.9% | 0.115 |

The 2-day rows and both 5/7-day rows are from the measurement below; the 1-day rows are from the
earlier runs. The numbers before are in the git history of this file.

### Rust vs Python on the pilot instances

| places | pairs | Rust mean L1 | Python mean L1 | Rust better / tied / worse | mean (Py-Rust)/Py | Rust wall mean/max | Python wall mean/max | Rust iters | Python iters |
|---|---|---|---|---|---|---|---|---|---|
| 20 | 12 | 0.928377645 | 0.921324705 | 6 / 6 / 0 | -0.766% | 2.285/5.087 s | 1.613/2.360 s | 1550 | 1550 |
| 40 | 12 | 0.835350887 | 0.777053100 | 12 / 0 / 0 | -7.502% | 9.249/10.353 s | 8.350/10.256 s | 1267 | 1113 |
| 60 | 12 | 0.653803415 | 0.640153371 | 7 / 1 / 4 | -2.132% | 10.061/10.122 s | 10.224/10.447 s | 889 | 622 |

All pairs: 36, Rust mean L1 0.805843982, Python mean L1 0.779510392, Rust better / tied / worse 25 / 7 / 4, mean (Py-Rust)/Py -3.378%.

`mean (Py-Rust)/Py` compares group means; positive means Rust is worse (L1 is maximised).

Notes on the limits: with the restart rule (`restarts_without_improvement: 5`) the last attempt of every 20-place k=1
run finished at the iteration cap and the rule stopped further restarts (mean 7.7 attempts at 1 day, 7.4 at 2). At 40
places day 1 has 4/10 runs at the cap and day 2 none; at 60 places day 1 has 1/10 and day 2 and 5/7 days none: the
others are cut by the 10 s clock (mean 2-4 attempts at 2 days and more). The iterations column counts only the last
attempt, which gets what is left of the 10 s, so on clock-cut runs it swings widely (84 to 3152 on the 2-day 40 and
60 place pilots, and 28 to 2799 before the fix) and does not measure the search done. The longest run took 10.35 s at
40 places and 2 days, against 10.07 s before the fix (likely its second greedy build; not checked).

With k=3 every group returns 3 plans in all runs, except 20 places at 2 days: 5/10, because
`pilot_hoankiem_n20_d2_p2` has one plan only (see "Ticket 14" above). At 20 places every last attempt reaches the cap;
at 40 places and 1 day 3/10 do; every other 40, 60, 5 and 7 day run ends on the time limit. Since the fix, plan 2 and 3
lose less L1 against plan 1 at 2 days (40 places: 2.5% and 3.5%, before 4.4% and 6.9%), and on 5 and 7 days the least
distance between two plans fell from about 0.2 to about 0.11 (the floor is 0.05).

The per-POI-day formula `clamp(40*n*d, min_iterations, max_iterations)` stays below the 5000 cap for n=20 at 1-6 days,
n=40 at 1-3 days and n=60 at 1-2 days; it hits the cap from 7 days at n=20, 4 days at n=40 and 3 days at n=60.
`small_instances` + `small_instances_day2` have 270 exact and 270 ALNS runs (240 + 30), not 300: exact complete on all
270, ALNS ties 267, worst gap 0.0604% (`small_n10_d2_p2_s25`), no case above 5%. The original 6-instance
`instances/small` grid gives 30/30 ties for ALNS seeds 1-5, max gap 0.0000%. In the Rust vs Python table,
better/tied/worse uses 1e-9 absolute L1 tolerance; for all 36 pairs Rust is better 25, tied 7, worse 4 (group-mean L1
0.805843982 vs 0.779510392).
