# Defense Round 2 — Judge 2 (algorithms / software / data / reproducibility): VERDICT

**Artifact under verdict:** student answers `reviews/defense_r2_answers.md` (commit `37ec023`)
to my six questions (`reviews/defense_r2_judge2_questions.md`), production frozen at `21d2809`
(freeze verified: `git diff 21d2809..37ec023` touches only `reviews/`; tree otherwise clean).
**Independence note:** as in round 1, every load-bearing new claim was re-executed or recomputed
by me this session against the frozen tree and the student's `/tmp/j2` witnesses — all four
demanded row-audit transcripts re-run, all four contradiction-row audits re-run, the ambiguity
failure modes exercised, the 315-cell adoption equality recomputed with my own keying, the
12-cell z-stability recomputed from the `0ce925b` git blob rather than their copied baseline CSV,
the source-code comparison sites grepped verbatim, and the other-lane vacuity claim that bears
on result tables (J1-Q1's 269-file nonnegativity census) recomputed file by file. No production
or review files other than this verdict were touched.

---

## Per-question assessment

### Q1 (D1 — 518/1,806 rows unreachable by `--row`, dangling `--csv`) — ANSWER ADEQUATE; fix verified; revision mandatory

The student reproduced the defect exactly as diagnosed, conceded it, and demonstrated the cure
in `/tmp/j2/rowtool.py` (production untouched, per the defense rules). I did not take the printed
transcripts on faith — I re-ran each demanded row myself:

- `(a)` `pilot_hoankiem_n40_d1_p2,alns,1 --lam 0.0,0.5` (moved e3 row, λ_H=0) → `e3_fairness.csv`,
  pin λ_D=0.5/λ_H=0, checker PASS, all non-timing columns ≤1e-9, **exit 0**.
- `(b)` `pilot_hoankiem_n40_d2_p2,alns,17 --variant no-day-destroy` (moved e5 row) →
  `e5_operator.csv`, pin λ_D=λ_H=1, PASS, **exit 0**.
- `(c)` `pilot_hoankiem_n20_d1_p2,alns,1 --dmin 0.6` (e4 pilot row) → `e4_diversity.csv`, pin
  dmin=0.6, PASS, **exit 0**.
- `(d)` `pilot_hoankiem_n40_d2_p2,alns,0 --variant lambda_H0_5x_iters` (E7 control row) →
  `e7_compute_control.csv`, pin λ_H=0, PASS, **exit 0**.

Their framing of which key universe the four committed `REV2_ROW_AUDIT.md` transcripts sampled
(all collision-free) matches my round-2 analysis. One caveat I probe beyond their demos: the fix
is a **wrapper over the committed `rederive_row`** — the heavy machinery (re-derivation, pins,
diffs) is the production code, so the /tmp demonstration does exercise the real audit path, not a
parallel re-implementation. That is exactly the right demonstration shape. **Required in
revision:** merge the selector logic into `experiments/reverify_full_grid.py` proper (it must be
the shipped tool, not a wrapper), commit the transcripts, regression tests per Q2/Q3 below.
Since the production tool remains broken at the freeze, this is a camera-ready blocker.

### Q2 (D2 — latent `found[0]` mis-selection) — ANSWER ADEQUATE; fail-closed verified; revision mandatory

I exercised the three failure modes directly (un-piped, true exit codes): bare key →
`AMBIGUOUS — remaining selectors needed: [...]` **exit 2**, with the full candidate list
(including the six e3 λ-rows); `--csv e3_fairness.csv` without λ → still ambiguous, **exit 2**;
non-matching selector (`--lam 9.9,0.5`) → `no matching row`, **exit 2**. There is no first-match
resolution anywhere in the new match pipeline — the "an audit utility that can pass while
auditing the wrong row is worse than no utility" axiom is implemented, not just endorsed. The
promised regression test (audit each of the six e3 λ-rows of one key individually; underspecified
key fails closed) is precisely the right one. My own extra probe — the e4-small row
(`small_n10_d2_p2_s1,exact,1 --csv e4_diversity.csv --dmin 0.6`, which also collides with e1) —
audits clean with the `expect_complete` pin, exit 0; the selector set composes correctly on the
key I did not demand. **Required in revision:** same merge; fail-closed semantics named in the
tool's docstring; the loop test committed.

### Q3 (D3 — `''` vs `None` false-fail on certified-infeasible rows) — ANSWER ADEQUATE; fix verified on all four rows; revision mandatory

I re-ran all four `f8_contradiction_*` rows through the /tmp tool (the answer demoed one and
asserted the rest): all four now print checker PASS + "all non-timing columns reproduce at
≤1e-9", **exit 0** (`n6_d1`, `n6_d2`, `n10_d1`, `n10_d2`). The normalization is placed at the
right layer (diff-filter, not value forgery: genuinely-empty committed cell vs rerun `None`
only; a real value mismatch still diffs). Their **empty-cell census matches my independent scan
of all eight CSVs exactly** — `complete/assignments/perm_nodes=''`: e1 600, e2 384, e3 360,
e4 24, e1d2 90; `exact_L1/gap_L1=''`: e1 200, e1d2 30; `pilot=''`: 8 small-e4 rows;
`mandatory_all_visited/L1=''`: the 4 contradiction rows — and their structural explanation for
why the committed transcripts never tripped (all non-f8 classes are `''` on both sides of the
diff) is consistent with the diff machinery I read. One presentation nit, not a defect: the
census omits e_f8's 20 ALNS rows from the `complete=''` tally (they carry `complete=''` too,
harmlessly — rerun side likewise). **Required in revision:** normalization + an f8 `--row`
fixture test (the showcase certified-infeasibility path must be in the suite, not just in
transcripts).

### Q4 (D4 — manifest reproducibility unscoped) — ANSWER ADEQUATE (text revision; nothing to execute)

The promised sentences (SPEC §8 manifest scoping incl. the empty `checker_pins`-in-aggregate
note, plus the `run_all.py` comment) are exactly the bounded cure I specified; the four-field
enumeration remains intact otherwise. Nothing executable to verify this round. Mandatory at
camera-ready.

### Q5 (adoption-equality was prose) — ANSWER ADEQUATE; report generated and independently recomputed

`/tmp/j2/adoption_report.json` claims 315/315 moved cells equal (tol 1e-12) and cites the five
baseline git blob hashes. Both halves verified by me from first principles:
- **Blob provenance:** `git ls-tree 0ce925b` returns `ba61116…` (e1), `b177489…` (e2),
  `83db04e…` (e3), `391d75d…` (e4), `4eae486…` (e5) — all five match the report.
- **Equality:** my own script (independent keying per phase — e3 keyed with λ_H/λ_D, e5 with
  variant) compared every changed cell's rr-rerun value against the adopted committed CSV cell at
  relative tolerance 1e-12: **315 checked, 0 mismatches**. (For the record: a first pass of mine
  reported 23 mismatches on e5 — that was *my* key-conformation bug, matching on a `method`
  column e5 does not carry; the corrected run shows the artifact was right. Disclosed here so
  the record shows the check was real, not transcribed.)
The numeric claim is now artifact-backed; it must be **committed** (at
`experiments/out/rev2_logs/adoption_report.json`) with the REV2_DETERMINISM §3 sentence repointed
to it. Mandatory at camera-ready.

### Q6 (determinism framing / ULP fragility) — REBUTTAL ACCEPTED; one transcript nit to fix

- **Named sites verified verbatim:** `spip/heuristics.py:96` `cands.sort(key=lambda x: (-x[1],
  x[4], x[5]))` and `regret_insertion`'s ratio aggregation; `spip/alns.py:146/162-163`
  `(hit[1], hit[0]) > (best[0], best[3])` and the `hit[0] > 1e-12` fill guard. The quantized
  layer is as claimed: `evaluate.py` EPS `1e-9` with incumbent keys at `round(·, 9)`;
  `alns.py:288/294` SA acceptance at `+1e-9`; checker tolerance relative 1e-9/1e-6. The
  engineering rationale — keep the *search-order* ties arbitrary-but-fast, quantize the
  *identity/verdict* layer — is the correct division; quantizing insertion ranking would trade
  one arbitrary tie-break for another while adding magic constants, and it would not buy a
  stability property (any tie-break is still a knife-edge under adversarial perturbation).
- **Classification stability recomputed by me from the `0ce925b` blob** (not their copied
  baseline): all 12 cells' labels unchanged (significant/weak/noise/exact-tie), tie counts
  identical (9/3/30/0 on the four non-significant cells — matching the answer), strict-loss
  counts identical at 0. **Nit:** the answer states z moves "≤ 0.04"; my recomputation gives max
  |Δz| = **0.046** (n40_d2_p2, 22.51→22.47). Both quoted examples (6.47→6.45; 5.61→5.63) match
  mine to the digit, so this is a rounding-of-the-envelope slip, not a hidden move — every
  classification has margin measured in whole SDs. Transcripts in a defense must be exact (the
  same standard I applied to the `…357` slip last round): fix the bound to the recomputed
  0.046/≤0.05 in revision.
- **Framing:** §6's byte-reproducibility sentence is scoped "given fixed code" and the B1 wording
  already states the 40-row drift on the same page; the artifact claims reproducibility, never
  perturbation-stability, and nothing in the paper contradicts that after the revision text.

---

## What the answers change, and what they cannot change

- **No committed result number moves in my lane.** Every J2 defect lived in the audit tooling
  and disclosure envelope; the cures are a merged/fixed utility, three sentences, a committed
  report artifact, and tests. The 1,632-row evidence pack I verified line-by-line in the question
  round stands untouched, and the row-audit fix *raises* the pack's auditability (the previously
  unreachable 518 rows — including 39 of the 40 moved rows — become first-class). The decisive
  round-1 fact holds again: concessions in plumbing, never in results.
- **The demonstrations are real and rerunnable.** I re-executed every /tmp witness in my lane
  (row audits ×8 demanded+asserted, failure modes ×3, adoption report, z-stability) plus two
  points of the other-lane multicell probe (p4 no-day-destroy seed 0 → 0.4877; n60 full seed 4 →
  0.7326 — both match to 4 decimals, so the CPU-heavy J3-lane table is machine-backed), and the
  J1-Q1 vacuity census (269 files; minima φ=0.0, ψ=0.04, cost_per_km=0.0, fee=0.0, lodging=10.0
  — matching the answer exactly), because that census is the load-bearing premise for "the F7
  hole touches no executed row" and hence for my lane's "no number moves" finding.
- **Interaction with other lanes (informational).** The J3-lane multi-cell ablation finding
  (worst-day operator cell-dependent; coin-flip does not replicate off `n40_d2_p2`) changes a
  narrative, not a committed number, and was surfaced proactively with fresh machine evidence —
  that is the defense working as intended; my lane's verdict neither depends on nor rescues it.
  My blockers are additive to the other judges' revision lists, as before.

## Blockers to camera-ready (Judge 2 lane; all mandatory, all bounded and demonstrated)

1. Merge the full-key, fail-closed addressing into `experiments/reverify_full_grid.py` (shipped
   tool, not wrapper); commit the four demanded transcripts (a)–(d) and the four
   contradiction-row transcripts; regression tests: per-λ loop on one e3 key, underspecified-key
   fails closed, f8 `--row` fixture.
2. Empty-cell (`''`/`None`) normalization in the shipped diff path + the f8 fixture test.
3. SPEC §8 manifest sentence + `run_all.py` comment (D4).
4. Commit `adoption_report.json` under `experiments/out/rev2_logs/` and repoint the
   REV2_DETERMINISM §3 sentence from prose to artifact.
5. Nit: correct the z-stability envelope "≤ 0.04" to the recomputed max |Δz| = 0.046.

## Verdict reasoning

Each of my six questions was met with a reproduction of the defect, a cure I could and did
re-execute, and a bounded committed-revision item; the two pure-rebuttal answers (Q6 framing,
and the classification-stability computation inside it) survived independent recomputation with
only a cosmetic envelope slip (nit #5). Nothing required re-running a single experiment row to
rescue a table, and nothing in the answers misstates the evidence — on the questions of tooling
soundness where the student was plainly wrong (D1's dangling flag, D3's false-failing showcase
rows), they conceded without hedging and demonstrated the fix. Had the row-audit defects been
argued away ("transcripts suffice", "--row is illustrative") this would be REJECT: per-row
auditability was a round-1 blocker precisely because the artifact's credibility rests on its
1,632-row evidence grid being pushed-button checkable. Instead, the pushed button now covers
every row class, fails closed, and — pending the five bounded revision items above — is
regression-guarded. I judge the paper+artifact scientifically viable conditioned on those items
landing verifiably in revision.

VERDICT: ACCEPT
