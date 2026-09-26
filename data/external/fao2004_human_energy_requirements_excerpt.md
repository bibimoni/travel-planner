# FAO/WHO/UNU 2004 — Human energy requirements: frozen verbatim excerpts

**Frozen verbatim excerpts; this file, not the network, is the reproduction terminus.**

Frozen at the R3 defense-restoration round per `reviews/defense_r3decisions_answers_judge3.md`
Q1 amendment (folded into `reviews/decision_r3_item2_rev2_energy-budget.md` amendment B6).
Acceptance (machine-checkable, fresh clone, no network): every number the F7 convention prints
resolves here — `grep -n "2 800\|1.40–1.69\|15.057" data/external/fao2004_*.md` hits.

## Access route (disclosed, per the honesty contract)

- Canonical document: FAO/WHO/UNU Expert Consultation report, official site
  `https://www.fao.org/4/Y5686E/` (chapter files `y5686e00.htm` front matter, `y5686e07.htm`,
  `y5686e08.htm` chapters).
- **Live `fao.org` is behind a Cloudflare challenge to scripted clients** and was not directly
  fetchable at the record turn; the document was read from the **Wayback Machine copies of the
  official pages**. This is archived *official FAO content*; the Wayback URL is an access route
  only — the canonical citation lives in `paper/references.bib` key `fao2004energy`.
- The verbatim quote blocks below were **transcribed from the decision-record quote trail**
  (`reviews/decision_r3_item2_rev2_energy-budget.md` §2.1, fetched from the pinned captures at
  the record turn, 2026-09-26, commit `2eacae7` timestamp 2026-09-26T19:13:02+07:00), as restated
  in `reviews/defense_r3decisions_answers_judge3.md` Q1. This freeze did **not** re-read capture
  *content* (Wayback rate-limit discipline, per the Judge-3 lane's explicit choice); it re-queried
  **CDX metadata only** at freeze time (2026-09-26, UTC) to pin chapter-file timestamps and
  digests — the record turn had pinned only the front-matter capture, a gap folded into the
  freeze spec.
- Retrieval dates: record turn 2026-09-26 (all blocks); freeze-implementation CDX re-query
  2026-09-26 (UTC).

## CDX metadata (re-queried at freeze time, 2026-09-26)

- `fao.org/4/Y5686E/y5686e00.htm` (front matter): record-read capture **`20260905185520`**
  (replay `http://web.archive.org/web/20260905185520id_/https://www.fao.org/4/Y5686E/y5686e00.htm`).
  CDX lists multiple further 200-captures; **digests vary per capture** (page chrome drift),
  e.g. 20240718042618 → `RU3R6XNY42JEJWIKEOFYJ53C5XBQ6BBB`. No cross-capture stable digest is
  claimed for this file; its 200-status captures exist (CDX statuscode `200`).
- `fao.org/4/Y5686E/y5686e07.htm` (chapter): 200-captures at 20240623233126, 20240718040058,
  20240718042618, 20240920032736, 20241118020622, 20241127112131, 20241208033842, … ; **digests
  vary per capture** (e.g. 20240623233126 → `GHVY6YS5RG5LZ4DKWV7KCCWKARP26GSV`). No stable
  digest claimed.
- `fao.org/4/Y5686E/y5686e08.htm` (chapter): 200-captures at 20240718042618
  (digest `X4KDZ47A5EWCTPDZJIJ2Q3JKQF6YCPGK`), then 20240810035051, 20240910054639,
  20250205072739, 20250429235003, 20250515221750, 20250711021301 — **digest
  `QL27OUVTP5KNDCNYN3B74O7UKZLHZKGF` identical on all six captures from 20240810035051 onward**
  (record turn observed "the last four"; the freeze-time CDX re-query shows six, consistent).
- Chapter-content attribution: the record trail fetched `y5686e07.htm` and `y5686e08.htm`
  together and does **not** pin which table sits in which chapter file; blocks 2–6 below are
  therefore annotated with both chapter files. This is the second provenance gap recorded at
  J3-Q1, disclosed rather than filled by guesswork.

## Block 1 — front matter (report record)

- **Source page:** `https://www.fao.org/4/Y5686E/y5686e00.htm`
- **Capture read:** `web.archive.org/web/20260905185520id_/…/y5686e00.htm` (timestamp 20260905185520)
- **CDX:** statuscode 200 captures exist (listing above); capture digest not pinned in the trail.
- **Retrieved:** 2026-09-26 (record turn).

> "Human energy requirements. Report of a Joint FAO/WHO/UNU Expert Consultation, Rome,
> 17–24 October 2001."
> FAO Food and Nutrition Technical Report Series **1**, Rome, 2004.
> **ISBN 92-5-105212-3**, ISSN 1813-3932.

## Block 2 — ch. 5.1 definition bridge + worked example

- **Source page:** `https://www.fao.org/4/Y5686E/y5686e07.htm` or `…/y5686e08.htm`
  (chapter attribution not pinned in the trail; both files' CDX metadata above).
- **Retrieved:** 2026-09-26 (record turn).

> Definition: "PAL = TEE/BMR".
> Worked example: "a male with a PAL of 1.75 and a mean BMR of 7.10 MJ/day (1 697 kcal/day)
> would have a mean energy requirement of 1.75 × 7.10 = 12.42 MJ/day (2 970 kcal/day)."

## Block 3 — Table 5.3, PAL classes (verbatim, incl. footnote)

- **Source page:** `y5686e07.htm` / `y5686e08.htm` (attribution note of block 2 applies).
- **Retrieved:** 2026-09-26 (record turn).

> "Sedentary or light activity lifestyle 1.40–1.69; Active or moderately active lifestyle
> 1.70–1.99; Vigorous or vigorously active lifestyle 2.00–2.40 (*PAL values > 2.40 are
> difficult to maintain over a long period of time*)."

## Block 4 — Table 5.2, BMR equations (the Schofield set, adopted by the consultation)

- **Source page:** `y5686e07.htm` / `y5686e08.htm` (attribution note of block 2 applies).
- **Retrieved:** 2026-09-26 (record turn).

MJ forms as printed (all five rows). The kcal equivalents shown for the two working rows
are the ones quoted by the record as printed; the record's budget derivation converts
MJ → kcal at **4.187, labeled derived** (e.g. F 30–60, 55 kg: (0.034·55 + 3.538) MJ = 5.408 MJ
≈ 1 291.6 kcal/d).

| group | BMR (MJ/day), printed | BMR (kcal/day), as printed for the working rows |
|---|---|---|
| males 18–30 | 0.063·kg + 2.896 | 15.057·kg + 692.2 |
| males 30–60 | 0.048·kg + 3.653 | — (MJ row only) |
| males ≥60 | 0.049·kg + 2.459 | — (MJ row only) |
| females 18–30 | 0.062·kg + 2.036 | 14.818·kg + 486.6 |
| females 30–60 | 0.034·kg + 3.538 | — (MJ row only; derivation converts at 4.187, derived) |

Inputs: body weight × sex × age band. Equation set: Schofield 1985 (PMID 4044297), adopted by
the consultation; printed here as FAO Table 5.2 rows.

## Block 5 — Table 5.4 rows (men 18–29.9 y)

- **Source page:** `y5686e07.htm` / `y5686e08.htm` (attribution note of block 2 applies).
- **Retrieved:** 2026-09-26 (record turn).

> 60 kg @ PAL 1.75 → **11.7 MJ ≈ 2 800 kcal/day** (47 kcal/kg/d).
> 70 kg @ PAL 1.75 → 12.8 MJ ≈ 3 050 kcal/day.
> 70 kg @ PAL 1.45 → 10.6 MJ ≈ 2 550 kcal/day.
> The table's own printed worked example: mean height 1.70 m, PAL 1.75 → about 11.7 MJ
> (2 800 kcal)/day.

## Block 6 — Table 5.7 rows (women 18–29.9 y)

- **Source page:** `y5686e07.htm` / `y5686e08.htm` (attribution note of block 2 applies).
- **Retrieved:** 2026-09-26 (record turn).

> 55 kg @ PAL 1.75 → 9.5 MJ ≈ 2 300 kcal/day.
> 60 kg @ PAL 1.75 → 10.1 MJ ≈ 2 400 kcal/day.

---

*Any number of the F7 energy convention that is not in this file is not cited to FAO/WHO/UNU
2004. kcal conversions and the margin decomposition W_h = (PAL − 1)·BMR are derived from the
report's own definitions, labeled derived both here and in `data/PROVENANCE.md`.*
