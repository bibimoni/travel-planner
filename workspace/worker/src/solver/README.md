# spip-rs (vendored)

`solver/` is vendored from the research repository on branch `LLM-research`:

- branch: `LLM-research`
- commit: `b2c1181` (`update report`), the tip of `LLM-research` when this was copied
- paths: `rust/spip-rs/src/{model,eval,search}.rs` → `worker/src/solver/{model,eval,search}.rs`
- not copied: `main.rs` (the companion CLI; the worker owns the entry point) and the
  `indicatif` progress bar in `search.rs` (no terminal under Compose; the ALNS loop
  keeps its `progress` flag but no longer draws a bar).

Semantics and data are specified in that branch's `SPEC_CORE.md` (sections 2–6); the
worker does not restate them.

## License and attribution

The solver code is the thesis author's own work, copied together with the datasets it
solves; the data is OpenStreetMap (ODbL 1.0), and the copies of `data/PROVENANCE.md`
and `NOTICE` under `workspace/seed/places/` carry that attribution.

```text
This repository contains information from OpenStreetMap, © OpenStreetMap
contributors, made available under the Open Database License (ODbL) 1.0
https://opendatacommons.org/licenses/odbl/1-0/. The derived dataset
(data/poi_snapshot.json and data/instances/*.json) is shared under ODbL 1.0.
Source fetch: Overpass API, 2026-08-26 (see data/PROVENANCE.md).
```

## Changes made to the copied files

Worker integration and ticket-local extensions to the copied core:

| file | change |
|---|---|
| `mod.rs` (new) | declares the three copied modules under `crate::solver` |
| `model.rs` | module path (`crate::model` → `crate::solver::model`); `Instance::load` delegates to `Instance::load_json`, so the instance can arrive in a Redis job; adds optional `party.max_leg_minutes` for ticket 02; ticket 05 of planner realism adds `leg_modes`, `day_vehicles` and the fares of a mode |
| `eval.rs` | module path (`crate::model` → `crate::solver::model`); also rejects outbound, inter-stop, return-to-base and relocation legs above `max_leg_minutes`; insertion inherits this feasibility rule; ticket 05 of planner realism chooses the mode of every leg inside `eval_day` |
| `search.rs` | module paths; the `indicatif` progress bar is removed (no terminal under Compose) — `alns_solve` keeps its `progress` flag but no longer draws; two lint cleanups; and ticket 01 fixes: gated `relocate` destroy op, day-base + return leg in worst removal, best reward not overwritten, and required-place retry |
| `main.rs` | not copied: the worker owns the entry point (`src/main.rs`) |
