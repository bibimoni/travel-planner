# spip-rs (vendored)

`solver/` is copied verbatim from the research repository on branch `LLM-research`:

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
and `data/NOTICE` under `workspace/seed/hoankiem/` carry that attribution.

```text
This repository contains information from OpenStreetMap, © OpenStreetMap
contributors, made available under the Open Database License (ODbL) 1.0
https://opendatacommons.org/licenses/odbl/1-0/. The derived dataset
(data/poi_snapshot.json and data/instances/*.json) is shared under ODbL 1.0.
Source fetch: Overpass API, 2026-08-26 (see data/PROVENANCE.md).
```

## Changes made to the copied files

Only what the worker needs: `mod.rs` and the crate root are new, `search.rs` drops the
`indicatif` bar, and `model.rs`/`eval.rs` are untouched except for the module paths
(`crate::model` → `crate::solver::model`). Behaviour is unchanged.
