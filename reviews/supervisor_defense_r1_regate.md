# Supervisor — Narrow Re-Gate of Revision (HEAD `8d20bd0`)

**Scope:** verify only the corrections claimed by `reviews/supervisor_defense_r1_rereview.md`
(B1–B3 blockers, N1–N6 nits) landed by commit `8d20bd0` (parent `1dfd4b5`). Method: exact-line
inspection of the diffs + independent recomputation of each corrected number from the committed
CSVs + latexmk rebuild + aggregate byte-stability. No production edits, no commit.
`git status` clean at `8d20bd0` at end of review.

## Blockers

- **B1 — FIXED.** `paper/main.tex` §6: the sentence now states both facts verbatim: (i) the
  full-grid re-verification "reproduces all 1,632 committed CSV rows at 1e-9 under the fixed
  code" (true: rerun-vs-adopted equality, verified in the rereview against `rr_*.json` and the
  adopted CSVs, 315/315 moved cells matching), and (ii) "the post-fix drift against the frozen
  round-1 baseline was 40 ALNS rows — all enumerated, with every downstream table/figure/prose
  number re-derived", citing `experiments/out/REV2_DETERMINISM.md`. Consistent with the cited
  document ("Expectation was zero moved cells. Not met: 40 of 1,632"). No concealed drift.
- **B2 — FIXED.** §4.5 witness now `C = {1,3,5}` at `D_min = 0.75`. Recomputed: Δ(B,C) =
  1 − 1/5 = 0.8 ≥ 0.75 while Δ(A,B) = Δ(A,C) = 1 − 2/4 = 0.5 — the claimed structure
  (diverse pair (B,C) exists; no diverse pair contains the unique optimum A) now holds
  arithmetically and matches the erratum'd version in the answers file.
- **B3 — FIXED.** §7-Q2 now reads "+14.0% to +133.5% in L1 (mean over 30 seeds, over those 8
  cells; the named weak/noise cells span +3.8% to +11.7% and the tie cell is +0.0%)".
  Recomputed from `e2_pilot.csv`: significant-8 range = 14.05%..133.5% ✓; excluded
  weak/noise cells span 3.81%..11.7% ✓; tie cell 0.0% ✓. Range, scope, and augmentation clause
  all internally consistent.

## Nits

- **N1 — FIXED.** §7-Q2 `n20_d2_p2`: now claims only "identical primary objective value L1 (ALNS
  on each of its 30 seeds)", with the L2 tie-break divergence disclosed ("differ by 0.15 travel
  minutes, so schedule identity is not claimed") — matches CSV (69.0041 vs 69.1541 travel min).
- **N2 — FIXED.** `defense_r1_revision_response.md` M7 body: ν SD now "±0.014→±0.001" (matches
  CSV 0.0144/0.0010 and the paper).
- **N3 — FIXED.** Response S6 row: "left in place" → "deleted (dead code; commit 29e4fd3)" —
  matches the tree.
- **N4 — FIXED.** Answers erratum (ii) parenthetical corrected to `1 − 2/4 = 0.5` with an
  honest self-correction note (|B∪C| = |{1,2,3,4}| = 4) — history preserved, arithmetic right.
- **N5 — FIXED.** Response freeze record amended: names `3e2187e` as the pre-freeze HEAD,
  `1dfd4b5` as the revision freeze commit, and the rereview-correction commit as the new freeze,
  with the self-reference problem explicitly avoided.
- **N6 — FIXED.** Answers erratum (iii) gains the digit-level clarification (17-digit print vs
  shortest round-trip, Δ = 1 ULP, both inside 1e-9/1e-6 tolerances) — resolves the
  grep-ability concern.

## Bounded re-checks this session

- Production surface unchanged: `git diff 1dfd4b5..8d20bd0` touches only `paper/main.tex`
  (prose), `paper/main.pdf` (rebuilt), figure PDFs / aggregate manifest (regeneration
  side-effects, declared timing/PDF-metadata fields), and review documents. No code, tests,
  tools, or data changed ⇒ the 24/24-suite and determinism results from the rereview carry
  over unchanged.
- `--phase aggregate`: regenerated `paper/generated/*.tex` **byte-identical** to committed.
- `latexmk -pdf main.tex`: exit 0; **0 Overfull, 0 undefined refs/citations, 18 pages**;
  rebuilt `main.pdf` byte-identical to committed (469,295 bytes, tree clean afterwards).

## Disposition

All three blockers are fixed at the exact flagged lines with recomputation-correct numbers; all
six nits landed (and where the fix itself restated arithmetic, it was re-verified). No new
defects observed in the diff. The revision at `8d20bd0` now carries no known sentence that
contradicts its own evidence, and the Part-6 evidence pack stands as verified in the rereview.

GATE: PASS_TO_FRESH_DEFENSE
