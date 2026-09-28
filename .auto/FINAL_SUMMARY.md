# Final Summary — autoresearch paper/report alignment loop

**Converged at iteration 44.** Primary metric `issues` at 0 across 80+ checks; 12+
consecutive proof-of-stability passes post-convergence; harness liveness proven (#28).

## What shipped (branch LLM-research → origin)

### On the paper (paper/)
- Research claims migrated to machine-generated fragments (`paper/generated/q*_stats.tex`,
  fragments re-emitted from CSVs by the aggregate phase on every build; hand-typed numbers
  replaced or deleted with a one-line audit trail).
- Deployment mapping (sec:deployment) ties the model to the app's FR-01..FR-09 needs with an
  allowed-out-of-model list; capability boundaries (planned vs implemented) verified in both
  directions against implementation.
- All citation claims verified against primary sources and frozen (`data/external/arxiv_*.txt`,
  `grab_vn_car_fares_2026-09-26.txt`, WTO barometer verification log, phan2 freeze set).
- The full R3 experimental chain landed honestly: A5/A6/A7 mixed-mode chain (calibration →
  companion gap → arm with pre-pass), multibase family with |B|^D node ratios, slack-pin
  enumerations synced to machines (42/240), raw CSV/JSON artifacts for every figure.

### On the report (report/)
- thiet-ke-bo-sung brought to the shipped model per R3 (energy running-peak, booking fares,
  per-minute fees); bibliography placeholders (~9) filled from verified canonical sources;
  claims re-derived or frozen with provenance; [cite:] placeholders purged.
- Report build integrity inside the check loop (main.log errors kill the metric).

### On the machinery (audit)
- `.auto/audit.py`: ~85 checks covering staleness, drift across artifacts, seed enumeration
  sync, frag freshness (re-aggregate + git diff), bib hygiene both ways, citation freezes,
  claim-text consistency, cross-document FR codes, reference validity, path reality checks,
  and the content-stray hold for EquipCare. Liveness tested by deliberate plant (#28).

## Deliberately left open (needs human, not a loop)
- `reviews/human_editorial_hold_equipcare.md` — phan3/phan6 discuss the wrong product
  (equipment-maintenance). Owner must choose travel rewrite / rename / leave; audit flags
  any attempt to close the hold without resolution.

## Stop condition
Converged. Further iterations supply noise, not signal.
