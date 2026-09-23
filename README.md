# Shared-Party Itinerary Planner (SPIP) — methods paper companion

Reproducible companion to the methods paper in `paper/`: a solver-independent
place-based model for shared-party itinerary design, a fairness-aware ALNS,
an exact small-instance enumerator, an independent feasibility checker, a real
OpenStreetMap pilot snapshot, and the full experiment pipeline.

**Normative semantics:** [`SPEC_CORE.md`](SPEC_CORE.md) is the single source of
truth for the implemented core (constraints F1–F9, objective, plan/instance
formats). The full proposal model lives in `THESIS_PROPOSAL.md`; visa chains,
robust deadline buffers, and split/rejoin routing are formal extensions that
are **not** implemented (see the paper's scope statements).

## Layout

| path | content | owner |
|---|---|---|
| `spip/` | solver package: schema, evaluator, greedy / local search / ALNS / exact enumerator, sequential-K diversity, checker, CLI | lead |
| `tests/` | independent test oracle + fixtures + unittest suite | companion B |
| `data/` | Overpass fetch script, raw + curated OSM snapshots (ODbL), provenance; `data/datasets/vn500/` = curated national ~500-POI dataset (30 destinations, quota-weighted), hotel pool kept raw | companion C |
| `tools/viz/` + `tools/viz_server.py` | interactive plan visualizer (map, timeline, budget overrides, K-variants, rust solver bridge) | viz |
| `tools/build_instances.py` | deterministic pilot-instance builder (labeled synthetic augmentation) | companion C |
| `experiments/` | small-instance generator, experiment driver, raw CSV/JSON, figures, run manifests | lead + companions |
| `paper/` | `main.tex`, `references.bib`, generated result fragments | lead |
| `research/` | source dossiers with verification depths + `METHOD_EVIDENCE.md` claim map | companion A |

## Quick start

Requirements: Python 3.14+, NumPy + Matplotlib (plots only), no commercial
solver, no OR-Tools. All solver code is stdlib-only.

```bash
# fetch the real OSM pilot snapshot (network; writes data/raw + data/poi_snapshot.json)
python3 data/fetch_overpass.py

# build the deterministic pilot instance grid (sizes 20/40/60 x days 1/2 x party 2/4)
python3 tools/build_instances.py --snapshot data/poi_snapshot.json \
    --out-dir data/instances --seed 20260827 --sizes 20,40,60 --days 1,2 --parties 2,4

# solve one instance and audit the output with the independent checker
python3 -m spip.solve --instance data/instances/<file>.json --method alns --seed 1 --out /tmp/out.json
python3 -m spip.check  data/instances/<file>.json /tmp/out.json    # exit 0 = all hard constraints hold

# exact small-instance verification + K diverse alternatives
python3 -m spip.solve --instance experiments/small_instances/small_n8_d2_p2_s1.json --method exact --seed 1 --out /tmp/ex.json
python3 -m spip.solve --instance experiments/small_instances/small_n8_d2_p2_s1.json --method alns --seed 1 --k 3 --dmin 0.4 --out /tmp/k3.json

# the whole experiment pipeline (writes experiments/out/*.csv, figs, paper/generated/*.tex)
python3 experiments/run_all.py --phase e1   # exact agreement (30 seeds per cell)
python3 experiments/run_all.py --phase e2   # pilot-grid comparison
python3 experiments/run_all.py --phase e3   # fairness ablation (lambda_H sweep)
python3 experiments/run_all.py --phase e4   # diversity-vs-utility frontier
python3 experiments/run_all.py --phase e5   # destroy-operator ablation (+ combined mechanism arm)
python3 experiments/run_all.py --phase e5x  # multi-cell operator/term interaction probe
python3 experiments/run_all.py --phase e7   # lambda_H=0 compute control (5x iterations)
python3 experiments/run_all.py --phase e1d2 # day-2-binding verification family (S2)
python3 experiments/run_all.py --phase f8   # mandatory/incompatible family (F8 exercised, S5)
python3 experiments/run_all.py --phase aggregate

# determinism re-verification (full grid, 1e-9 diff vs baseline) and per-row re-audit
python3 experiments/reverify_full_grid.py --full-phase e2 --baseline <dir> --report <out.json>
python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n20_d1_p4,alns,10

# tests (stdlib unittest, no pytest needed)
python3 -m unittest discover -s tests -t . -v

# paper
cd paper && latexmk -pdf main.tex
```

## Methods (implemented)

- `greedy` — regret-2 insertion, efficiency-ranked (ΔL1 per unit marginal cost).
- `local` — best-improvement hill climbing over relocate/swap/2-opt/insert/remove.
- `alns` — fairness-aware ALNS: random/worst/Shaw-related/worst-day destroy ×
  greedy/regret-2/3 repair, segment-wise adaptive weights (reaction 0.1),
  simulated-annealing acceptance, worst-day destroy targets the max-min day term.
- `exact` — complete enumeration with live pruning; exact lexicographic optimum
  for small instances (recommended envelope: ≤10 POIs, ≤2 days); marks timeouts
  as incomplete, never certifies a non-optimal plan.
- `--k K --dmin DMIN` — sequential K alternatives under an explicit Jaccard floor
  over (place, day) assignment pairs; unsatisfiable floors are reported, never hidden.

## Data integrity

Real POI identities/names/coordinates/categories come from the recorded
Overpass/OSM fetch (ODbL 1.0, © OpenStreetMap contributors). Preference values,
time windows, fees, capacities, fatigue values, and travel-time bucket factors
are **synthetic**, deterministically generated from SHA256(osm_id|member|field|seed)
by `tools/build_instances.py`, and labeled synthetic in every instance's
provenance block. No fabricated "real" records exist anywhere. See
`data/PROVENANCE.md` for the exact query, endpoint, timestamps, and per-field
truth table.

## Honesty notes

- Hard constraints are lexicographically prior; no penalty certifies an
  infeasible plan. Every experiment output is audited by the independent
  checker before inclusion (column `check_ok`).
- Exact results carry `complete=True`; a time-capped run carries no optimality
  certificate and says so.
- Where a diversity floor cannot be satisfied within the restart budget, the
  output sets `diversity_satisfied: false` and returns fewer plans.
