# Defense Round 2 — Judge 2 (algorithms / software / data / reproducibility): QUESTIONS

**Artifact under review:** revised frozen commit `21d2809` (review payload = `8d20bd0`; HEAD adds
only `reviews/supervisor_defense_r1_regate.md`). **Independence:** I did not rely on the rereview
or regate verdicts as proof; every load-bearing claim below was re-executed or recomputed by me
this session against the committed tree, and several claims were probed adversarially in `/tmp`
(scratch only; `git status` clean at end apart from this file).

## Probes executed this session (all bounded; repo untouched)

- **Suite:** `python3 -W error::ResourceWarning -m unittest discover -s tests -t .` → **24/24 OK**
  (77 s). `TestHashOrderDeterminism` alone (3 fresh subprocesses × 2 instances × 2 methods,
  hash randomization live) → **OK** (75 s), consistent with `rev2_logs/determinism_postfix_test.log`.
- **Independent determinism probe:** `pilot_hoankiem_n20_d1_p4, alns, seed 10` solved twice with
  `PYTHONHASHSEED=1` vs `98765` → identical reprs for L1/L2/money/μ/ν, and L1
  `0.7572745150096452` equals the committed CSV value digit-for-digit.
- **Per-row audit tool:** `--row pilot_hoankiem_n20_d1_p4,alns,10` → exit 0, checker PASS;
  `--row pilot_hoankiem_n60_d2_p4,alns,8` (the one M1-moved row outside the E3/E5 families) →
  exit 0, PASS. (See D1 for the rows where it does not.)
- **Checker adversarial probes** (on a real persisted instance/solution pair copied to /tmp):
  baseline pinned audit exit 0; triplicated-plan + metadata-floor-forgery passes unpinned
  (exit 0 — disclosed advisory mode) but under `--expect-min-diversity 0.75` → `TRUST`+`F9`,
  infeasible; wrong-λ pin → `TRUST` violation exit 1; empty plans + `status:infeasible` without
  `complete` → exit 2; with `complete:true` → exit 0 (`certified_infeasible`);
  `--expect-complete` against an uncertified claim → exit 1; reported-L1 tampered by 1e-4 →
  `OBJ` violation exit 1. Relative OBJ tolerance confirmed in code (`1e-9 * max(1,|recomputed|)`).
- **F8 negative space:** synthetic output on `f8_n10_d1_p2_s1` visiting incompatible pair
  (q1,q8) and skipping mandatory q4 → both `F8` findings fire, exit 1, no crash (the round-1
  `set.add` defect site is now `inc = set()` and is exercised by `TestF8Fixtures`).
- **Provenance/data:** all 12 pilot instances pin `places[0].meta.osm_id == 335641430` with
  `start_base == "base_335641430"`; regenerating all 12 with `tools/build_instances.py`
  (default args) reproduces every instance **byte-identical**; snapshot header now stores all
  367 named hotels sorted (no truncation); top-level ODbL `NOTICE` present.
- **Recomputations from committed CSVs** (my code, not theirs): Q2 — significant-8 range
  +14.05%..+133.52% (tie cell correctly excluded by the driver's explicit exact-tie branch),
  weak/noise 3.81–11.72%, worst per-seed ALNS−greedy = 0.0 across all 360 runs, tie cell L1
  identical on all 30 ALNS seeds and both baselines, travel 69.0041 vs 69.1541 min; Q3 —
  +3.8% (ν, λ_H 0→2 d1), Vweighted 0.2514→0.2544, d2 ν +57.3%, Vweighted +41.8%, ν SD
  0.0137→0.0010 (λ_H 1→4), control 0.3113→0.3829 = 55.4% of the λ_H=4 gap (0.4406, SD 0.0022),
  utilitarian SD 0.0301 vs 0.0022; E5 — paired mean −0.0087, SD 0.1729, min −0.359, max +0.354,
  14/30 ablated wins, 4 ties, pooled 0.8347 vs 0.8434, μ 0.1509→0.1547, ν 0.3361→0.3403,
  day-destroy firing share 12.8–18.9% of iterations, E6 combined arm 0.8755 (+117% over greedy
  0.402963); Q4 — exact π³ step 1.9696→1.7672 (0.2/0.4)→1.7664 (0.6); F8 family — mean gap
  0.38%, worst 2.87%, 40/40 pass, 4 contradiction rows certified with `complete=True`;
  day-2 family — 30/30 exact optima genuinely two-day, worst ALNS gap 0.03%; WLT table —
  98/98/99 ties of 100, worst loss 5.90%, ALNS d1/d2 L1 identical on 99/100 draws; wall claims —
  ALNS cell means 1.2–20.7 s, worst seed 36.5 s, baselines ≤ 0.1466 s.
- **Slack certificate:** `tools/slack_certificate_probe.py` (full run) reproduces exactly the
  documented 8-instance list (`small_n10_{d1,d2}_p2_s{6..9}`, 16 triples), worst margin −0.3966 h,
  and passes its internal assertion.
- **Grid evidence files:** `rr_e1/e2/e3/e4/e5.json` match REV2_DETERMINISM's table exactly
  (compared keys 800/384/360/28/60; changed rows 0/4/31/5; changed cells 0/37/255/23 = 315;
  pins all-pass 800/384/360/28/65). Moved-row provenance verified against git: rr_e2 baseline
  cell (n40_d1_p2 s25 L1 `0.6364584893289202`) equals the `0ce925b` blob, and the adopted
  committed CSV carries the rerun value (`0.6430180134265902`) exactly; baseline-vs-adopted
  blob hashes differ as documented. CSV baseline 15–16-digit truncation exists as disclosed
  (n20_d2_p2 ν stored `0.3501874371399835` = 1 ULP below the 17-digit print; inside tolerance,
  documented in erratum iii).
- **Aggregate phase:** regenerated `paper/generated/*.tex` **byte-identical** to committed
  (git clean for `paper/`); figure PDFs differ only in the embedded `CreationDate` metadata
  string (same byte length, same content stream — SPEC §8 pre-discloses this); the aggregate
  manifest timestamp/wall_s also drift (see D4). I restored both with `git checkout`.

## Strengths

1. **The M1 fix is real, minimal, and machine-guarded.** `spip/evaluate.py:253` iterates
   `sorted(visited)`; the hardened `TestHashOrderDeterminism` runs fresh subprocesses with hash
   randomization live (the class of test that catches D1), and my own cross-`PYTHONHASHSEED`
   probe reproduces committed digits exactly. This is the correct root-cause fix, not a symptom
   patch.
2. **The 40-row drift is disclosed at full strength, not laundered.** REV2_DETERMINISM states
   "Expectation was zero moved cells. Not met: 40 of 1,632", enumerates every moved row in
   `rr_*.json`, re-derives every downstream number, and paper §6 now states both facts (1,632-row
   1e-9 reproduction under fixed code *and* the 40-row drift vs the frozen baseline). I verified
   the enumeration table cell-for-cell against the committed JSONs and spot-verified provenance
   against the `0ce925b` git blob — the baseline values quoted in `rr_e2.json` genuinely come
   from the frozen CSVs.
3. **The checker trust boundary now means what SPEC §7 says.** Every forgery class from round 1
   behaves as designed under pins (TRUST on mismatch, complete-gated infeasibility with exit 2,
   relative OBJ tolerance), the driver pins every audit from the manifest (`_PINS` recorded per
   row in the manifests; 384/384 e2, 360/360 e3 exit 0), and both F8 paths fire without crashing.
4. **Every prose number I recomputed matched** — including the unpleasant ones (E5 coin-flip
   −0.0087/14-of-30; the withdrawn "recovered value" reading; the 55% compute-control closure;
   the disclosed tie cell with its 0.15 travel-minute L2 asterisk). The revision's number
   discipline is materially better than its tooling.
5. **Provenance hygiene landed:** base osm_id pinned by id not list position, instances
   byte-regenerable, all 367 hotel records stored with a header that now tells the truth, ODbL
   NOTICE at top level, SPEC §8's four-field timing declaration is accurate for CSV/JSON and
   honestly scoped for figures.

## Exact defects found

**D1 — The per-row re-audit utility cannot address 518 of 1,806 committed rows (28.7%),
including 39 of the 40 rows that moved under M1.** `reverify_full_grid.py::find_committed_row`
keys rows by `(instance, method, seed)` — but e3 stores six λ-sweep rows per such key, e4 four
`min_diversity` rows per key, and e5/e7 rows carry no `method` column at all (matched under the
default `"alns"`). Any key present in more than one CSV raises
`SystemExit("ambiguous row across CSVs: ... — disambiguate with --csv")`, **but no `--csv` option
exists** in `main()` (grep: the string appears only in the error message). Concretely, all 360 e3
rows, all 65 e5 rows, all 5 e7 rows, all 28 e4 rows, and 60 e2 rows are unreachable; reproduced:
`--row pilot_hoankiem_n40_d2_p2,alns,0` → SystemExit listing 10 matches across 4 CSVs, exit 1.
Of the 40 M1-moved rows, only `pilot_hoankiem_n60_d2_p4,alns,8` is addressable. The four
transcripts in `REV2_ROW_AUDIT.md` demo only collision-free rows. Paper §6's sentence "Any single
row re-derives and re-audits via the committed utility `reverify_full_grid.py --row
INST,METHOD,SEED`" is **false as committed** for those 518 rows — and they are precisely the rows
a skeptical reader most needs to re-audit (the entire E3/E5 families and all but one moved row).

**D2 — Latent silent mis-selection in `find_committed_row`.** When all matches sit in one CSV,
the tool silently takes `found[0]` and builds `ctx` (λ, dmin, k, variant) from it; six e3 λ-rows
or four e4 dmin-rows per key would audit whichever sorts first, and tampering in the other rows
would be invisible to `--row`. Today D1's SystemExit masks this (every multi-row key also
collides cross-CSV), but the moment `--csv` (or any narrower selector) is added without full-key
disambiguation, D2 becomes a live audit-soundness hole: an audit tool must error on unresolved
ambiguity, never pick.

**D3 — Certified-infeasible rows false-fail the row audit.** `--row
f8_contradiction_n6_d1_p2_s99,exact,1` (checker PASS, `expect_complete=true`, exit 0 at the
checker) reports `NON-TIMING COLUMN DIFFS: L1: committed=  rerun=None |diff|=None` and exits 1.
Cause: `cell_diffs` compares `str('')` vs `str(None)`; `_num_diff('', 'None')` returns None, so a
semantically-empty cell pair is recorded as a verbatim diff. All four contradiction rows — the
artifact's flagship evidence for the new complete-gated infeasibility semantics (M3) — report
NON-reproducing. `full_phase` is unaffected (CSV-vs-CSV compares `''==''`); only the `--row`
path (committed-CSV-string vs raw rerun dict) is.

**D4 (minor) — Manifest reproducibility is unscoped.** Re-running `--phase aggregate` rewrites
`experiments/out/manifest_aggregate.json` (`ran_at_utc`, `wall_s`) and dirties `git status`;
SPEC §8's four-field enumeration covers CSV `wall_s` and solution-JSON fields, and figures are
explicitly scoped, but manifests are not mentioned anywhere in §8, §6, or REV2_DETERMINISM. Also
the committed `manifest_aggregate.json` carries `"checker_pins": []` (aggregate runs no audits) —
fine, but a reader diffing manifests will wonder; one sentence closes both.

## Questions

**Q1 (D1, tooling vs paper claim).** Round-1 blocker 2 required a *pushed-button* per-row
re-audit; paper §6 now asserts "any single row" is covered. As committed, `--row` refuses 518
rows (with a pointer to a nonexistent `--csv` flag) and silently cannot express variant/λ/dmin
selection. Fix the addressing (a real `--csv`, or accept the full per-CSV key columns
`lambda_member/lambda_day/min_diversity/k/variant`, or positional phase-qualified keys), and
then **demonstrate exit-0 row audits, with transcripts committed, for at least**: (a) one moved
e3 row at λ_H ≠ 1 (e.g. `n40_d1_p2, alns, seed 1, λ_H=0.0`); (b) one moved e5
`no-day-destroy` row (seed 17, 20, or 22); (c) one e4 row at `min_diversity=0.6`; (d) one new-family row
(e5 `no-worst-day-machinery` combined arm or an e7 compute-control row). State explicitly which key-universe the four REV2_ROW_AUDIT.md
transcripts sampled (they are all collision-free rows).

**Q2 (D2, audit soundness).** Even after Q1's disambiguation: does any multi-row-per-key path
still resolve by `found[0]`? Require the tool to *error* unless the key is fully resolved within
the chosen CSV (e3 needs λ_member+λ_day; e4 needs min_diversity+k; e5/e7 need variant), and add
a regression test that (i) audits each of the six e3 λ-rows of one key individually and (ii)
fails closed on an underspecified key. An audit utility that can pass while auditing the wrong
row is worse than no utility.

**Q3 (D3, false negatives on the M3 showcase).** Fix the `''` vs `None` (and generally
empty-cell) normalization in `cell_diffs`/`_num_diff` so certified-infeasible rows audit clean,
then commit transcripts showing all four `f8_contradiction_*` rows at exit 0. Confirm whether
any other committed row class carries empty non-timing cells (scan all eight CSVs) and add one
fixture to `TestCheckerTrustBoundary`/`TestF8Fixtures` covering the `--row` path on a
certified-infeasible row, so this cannot regress silently.

**Q4 (D4, reproducibility scoping).** Amend SPEC §8 (and/or REV2_DETERMINISM §5) to enumerate
manifest `ran_at_utc`/`wall_s` as declared non-reproducible fields (or exclude manifests from
"data artifacts" explicitly), and state in the manifest-producing code comment that
aggregate-phase manifests carry an empty `checker_pins` list by construction. One sentence each;
the current four-field enumeration is otherwise exactly right — keep it that way.

**Q5 (adoption-equality evidence is prose, not artifact).** REV2_DETERMINISM claims the adopted
canonical CSVs equal the reverify reruns on all 315 moved cells within 1e-12. I spot-verified
this (n40_d1_p2 s25: rr rerun value `0.6430180134265902` == committed cell; baseline side matches
the `0ce925b` blob), but the committed evidence pack contains no mechanical report for the
315/315 claim — it rests on an assertion in the document. Commit the diff report (adopted CSV vs
`rr_*.json` rerun values, per moved cell, with a git blob hash of each pre-M1 baseline CSV cited
inline) or drop the numeric claim to what the committed artifacts prove.

**Q6 (determinism framing boundary).** The drift mechanism is attributed to unquantized score
comparisons in efficiency-ranked insertion ("a 1e-16 shift can flip the order of two near-tied
insertion candidates"). Point to the exact comparison site(s) in `spip/alns.py`, and state
whether quantizing the comparison (e.g. rounding score deltas to 1e-12 before ranking) was tried
and rejected — and why. The honest residual is fine (4.0% of ALNS rows move under ULP-level
perturbation; given fixed code everything reproduces), but §6's byte-reproducibility sentence
should not be readable as claiming perturbation-stability the artifact does not have. Confirm in
one sentence that no table's significance classification (M16's z/cushions) is itself
ULP-fragile on the moved cells.

STATUS: QUESTIONS_ISSUED


---

**Path-rectification note (autoresearch pass, 2026-09-28):** the per-row audit artifacts named
`experiments/out/_tmp_solution.json` refer to a transient scratch file (by design, overwritten
per row; see Q-finding D2). The `rr_e1/e2/e3/e4/e5.json` grid-evidence files live at
`experiments/out/rev2_logs/` (e.g. `experiments/out/rev2_logs/rr_e1.json`).; historical text unaltered.
