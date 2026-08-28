# Defense Round 2 → Camera-Ready — Response and Evidence Map

**Base:** defense-frozen `21d2809` (unanimous ACCEPT at `6131b7c`). **This series:** all
mandatory/final-pass items of the three verdicts, applied to production. Every new row is
audited by the pinned checker; every displayed number recomputes from a committed CSV; tests run
with `-W error::ResourceWarning` (34/34 green). Nothing pre-existing was weakened: all prior
committed CSVs preserved at 1e-9 (e1's 800 rows: 0 moved cells; verified by the shipped
comparator), e2/e3/e5/e7/e4 season rows byte-untouched.

## Judge 1 — B1..B5

### B1 (F7 prefix-prune soundness / sign pins) — LANDED
- SPEC §1 now pins `fee ≥ 0`, `h_b ≥ 0`, `φ ≥ 0` (per member), `cost_per_km ≥ 0`,
  `fatigue_per_min ≥ 0`, `speed_kmh > 0`, `money_budget ≥ 0`, with a pointer sentence that these
  are the enumerator's prune-soundness domain.
- Loader enforces every one (`spip/schema.py`, `InstanceError`): negative φ / ψ / cost_per_km /
  fee / lodging / G and non-positive speeds are rejected at load. The round-2 witness
  `tests/fixtures/negfat_trap.json` is committed precisely as a loader-REJECTION regression
  fixture (J1's N1 fix: no exact-run of a negative-φ instance is possible anymore).
- SPEC §6 exact bullet carries the complete prune-hypothesis table (which prunes need signs,
  which need only monotonicity/static membership, floor prunes nothing internally).
- Guard test `TestNonnegativeInputs` scans all executed instance trees (≥269 files) for the
  pinned signs.
- Evidence: suite; witness; §6 text.

### B2 (certified-infeasible trust model + static witness) — LANDED
- SPEC §7 states the document-not-computation trust model verbatim; `metadata.complete` is
  solver-provenance, schema-checked (only the exact method sets it — `spip/solve.py`), never
  re-derived; heuristics cannot claim infeasibility (exit 2, as before).
- The checker now carries a self-verifiable static proof: a mandatory place pair sharing an
  incompatibility edge yields `statically_proven_infeasible: true` + evidence string, and both
  static-proof outputs and marker-certified outputs are accepted (exit 0) — the four
  `f8_contradiction_*` rows are now independently certified through this channel
  (proof ≈10 lines), not merely marker-trusted.
- Evidence: live exits quoted in this file's verification section; tests in TestKCountTrust /
  TestF8Fixtures; `--row` contradiction-row transcripts (REV2_ROW_AUDIT.md) all exit 0.

### B3 (plan-count K trust) — LANDED
- Checker: `--expect-k N` pin (TRUST on metadata/request mismatch; over-delivery SCHEMA
  violation; under-delivery passes only flagged `diversity_satisfied: false` — never silently);
  advisory arithmetic (`diversity_satisfied: true` ⇒ `len(plans) == metadata.k`).
- Driver: `_pinned_check(..., k=N)` on every row of every phase; manifests carry `expect_k`.
- Paper §4.6 states the two certification scopes (F9 pairwise among emitted; sat. column reports
  request-coverage). Tests: truncation caught advisory-only and pinned; flagged shortfall passes;
  full k=3 delivery passes under all pins.
### B4 (travel_minutes convention) — LANDED
- SPEC §5 pins `travel_minutes` = traversal minutes Σ t(dep) per arc; the checker accumulates
  exactly the `leg` it computes for F3 (elapsed == traversal identically on canonical schedules —
  invariant argued in the verdict and unchanged for all emitted artifacts); F7 travel charge
  follows the same convention. §7-Q1's canonical-gap caveat refers to this convention.
- Regression: all existing row audits (canonical outputs) reproduce unchanged at 1e-9
  (transcripts); delayed-schedule probes behave as documented.
### B5 (workload vs pruning-scope sentence + oracle family) — LANDED
- Paper §7-Q1 now states per-artifact certification scopes (node accounting ⇒
  termination/workload; optimality retention ⇒ fixtures + oracle + checker).
- `tests/fixtures/tense_n6_d2_s{41,43}.json` (tightened money/fatigue; money prunes demonstrably
  fire: 243/729 and 313/729 assignment evaluations) asserted equal (L1 and L2, 1e-9/1e-6) to a
  prune-free naive oracle in `TestTensePruneOracle`.

## Judge 2 — items 1–5

### 1 (row-audit addressing) — LANDED
`experiments/reverify_full_grid.py --row` ships the full selectors `--csv` / `--lam M,D` /
`--dmin` / `--variant`; resolution is fail-closed (exit 2 on zero matches or ambiguity, with a
candidate dump bearing each row's full key). Docstring states the axiom. The previously
unreachable 518 rows are all first-class addressable.
- Committed transcripts (`experiments/out/REV2_ROW_AUDIT.md`, camera-ready section): the four
  demanded rows — (a) moved e3 λ_H=0 row `n40_d1_p2,alns,1 --lam 0.0,0.5`; (b) moved e5
  no-day-destroy row `n40_d2_p2,alns,17 --variant no-day-destroy`; (c) e4 pilot row
  `n20_d1_p2,alns,1 --dmin 0.6`; (d) E7 control row `n40_d2_p2,alns,0 --csv e7…` — plus the 4
  f8_contradiction rows and the judge's own e4-small extra (small_n10_d2_p2_s1, exact, dmin 0.6) —
  all pinned, all exit 0, all non-timing cells ≤1e-9; plus the fail-closed ambiguity transcripts.
- Regression: `TestRowAuditAddressing` (six λ-rows of one e3 key audited individually;
  underspecified key fails closed; certified-infeasible row audits clean).
### 2 (empty-cell normalization) — LANDED
`cell_diffs` normalizes committed `''` vs rerun `None` (same "no value" semantic); the
false-failing contradiction rows now audit clean (transcripts committed). Empty-cell census over
all nine committed CSVs is recorded in `reviews/defense_r2_answers.md` (Judge-2 Q3 block); only
the f8 infeasible-row class mixed the two forms.
### 3 (manifest reproducibility scoping) — LANDED
SPEC §8 declares manifest `ran_at_utc`/`wall_s` non-reproducible and the empty
`checker_pins`-in-aggregate by construction; `run_all.py`'s manifest writer carries the same
comment. The four-field CSV/JSON enumeration stands (nothing else added).
### 4 (adoption report artifact) — LANDED
`experiments/out/rev2_logs/adoption_report.json` committed: 315/315 moved cells equal
(vs 1e-12), zero mismatches, per-phase rows, plus the five baseline git blob hashes at `0ce925b`
(ba611168/b177489a/83db04ee/391d75dd/4eae486c). `REV2_DETERMINISM.md` §3 repointed from prose to
the artifact.
### 5 (z-envelope nit) — LANDED
Answers-record corrected: max |Δz| = 0.046 (n40_d2_p2, 22.51→22.47) — `reviews/defense_r2_answers.md`
Judge-2 Q6 block and concession matrix both carry the 0.046 figure, with the first-print slip
(≤0.04) labeled as an erratum in place.

## Judge 3 — items 1–4

### 1 (headline reframe + committed multi-cell CSV) — LANDED
- `experiments/out/e5_multicell.csv` (30 rows; cells n60_d2_p2 + n40_d2_p4; arms full /
  no-day-destroy / combined; 5 seeds each; **30/30 pinned checker pass**; manifests
  `manifest_e5x.json`). It reproduces the defense's /tmp probe values to the digit
  (n60: 0.5021/0.6506/0.6175; p4: 0.6649/0.4768/0.6706, per-seed identical).
- Paper framing: Contribution 2 and the abstract now state the measured verdict up front
  (cell-dependent specialization: per-seed neutral on the ablated cell; negative standalone on
  the probe cells; persistent driver = generic destroy-repair + the fairness objective's
  search-signal effect); §7-Q2 gains the interaction paragraph with the committed numbers
  (operator-removal at λ_D=1 raises n60_d2_p2 to 0.6506 on all 5 paired seeds; collapses the p4
  arm below greedy at −15.7% without λ_D removal); §8 states the cell-dependence caveat.
- The title's "fairness-aware" is retained as the objective-construction statement (λ_H/λ_D
  terms inside acceptance), grounded by the λ_H sweep evidence; the framing change is in the
  abstract/contribution text and §7, which is where the measurement claim lives.
### 2 (stratified CI + 30-seed edge) — LANDED
- `phase_e1` edge budget is now 30 seeds (wall rationale stated in §7-Q1: exact means
  13.9 s/27.0 s per n10 instance; extension cost ≈ +20 draws ≈ 22.7 min phase wall). Grid: 240
  small instances / 120 independent draws; `e1_exact.csv` 960 rows, all pinned (800 pre-existing
  rows preserved at 1e-9, 0 moved cells — comparator-verified).
- `tab:wlt` is stratified: pooled rows plus an envelope-edge block; the caption says the pooled
  interval is dominated by the 90 all-tie interior draws and the edge stratum carries the gap
  claims. New numbers (draws, from committed e1): interior 90/90 all three methods; edge
  ALNS 27/30 [74.4%, 96.5%], greedy/local 20/30 [48.8%, 80.8%]; pooled ALNS 117/120 [92.9%,
  99.1%], greedy/local 110/120 [85.3%, 95.4%]; worst loss 10.26% (greedy/local), 6.50% (ALNS).
  §7-Q1's gap sentence is the 30-seed version (mean ALNS gap 0.42%/0.22%, worst 6.50%).
- ALSO: extending the edge found 8 new F7-live seeds — the slack-certificate failing list grew
  to 24 instances (48 triples, worst margin −0.690 h; the probe's pinned assertion set was
  updated in the same commit as every dependent text). Diff-visible in §4.4/§7-Q1.
### 3 (matched-subset phrase) — LANDED
§7-Q3 reads "from its matched 5-seed mean 0.3113 (the 30-seed mean 0.3108 of the same cell is
the one Table 3 displays)".
### 4 (slack probe day-2 extension + caption) — LANDED
`tools/slack_certificate_probe.py` covers both grids; committed transcript
`experiments/out/rev2_logs/slack_probe_rev3.log`: main grid 720 triples/240 instances (24
instances named, assertion-pinned), day-2 family **120 triples/30 instances, 0 failures, worst
+4.127502 h** — the multi-day anchor is canonical-clean, and `tab:day2`'s caption says so, with
the seed-asymmetry sentence (10 instances/cell, 1 ALNS run each, vs. the 30-seed main edge).

## Verification at the final commit

- Suite: **34/34 green** under `-W error::ResourceWarning` (110 s).
- All committed CSV rows checker-pinned 100%: e1 960/960 (manifest_e1.json), e2 384/384,
  e3 360/360, e4 28/28, e5 65/65, e7 5/5, e1_day2 120/120, e_f8 44/44, e5_multicell 30/30.
- Aggregate regenerated; `latexmk` clean: **0 overfull, 0 undefined refs/citations, 20 pages**
  (page count grew from the multirow WLT table and the multi-cell panel).
- Byte-identity: `tools/verify_pilot_byte_identity.py` — 12/12 PASS, base pin 335641430.
- Provenance/licensing items from revision 2 untouched (instances byte-frozen; NOTICE unchanged).
- New-run walls: phase e1 (extended edge) 1362.4 s; phase e5x 463.3 s; slack probe (both grids)
  ≈ 26 min; everything else seconds-minutes.

## Non-goals (explicitly not done)
No existing evidence was rerun without cause: e2/e3/e4/e5/e7/e1d2/f8 CSVs are byte-untouched
(post-M1 adopted state); the determinism/provenance records stand as committed, with the
camera-ready addenda in REV2_DETERMINISM.md.
