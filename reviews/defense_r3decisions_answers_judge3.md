# Defense answers — Judge 3 (Data & Provenance), R3 decision package

**Commit defended:** `3811fd7` ("pre-defense: 3 judges on R3 decision package…"; decision-records head `2eacae7`). **Prepared by:** defender subagent, Judge-3 lane.
**Labels:** **REBUTTAL** — the record stands, proven/cited here. **QUALIFICATION** — the record stands with a narrowed scope, stated exactly. **CONCESSION / REVISION REQUIRED** — the record as written cannot be saved by explanation; the fix is specified *verbatim* for the student and deliberately **not applied** (production and the decision records are frozen during the defense round).
**Evidence discipline:** production was not modified; every repo claim below was re-read at `3811fd7`, and every derived number was recomputed by script (commands quoted inline, all rerunnable; the two arithmetic probe listings are reproduced verbatim). External fetches this defense session, status disclosed: (1) `web.archive.org` CDX for the FAO chapter files — HTTP 200 (one earlier attempt timed out, retry succeeded); (2) CDX + replay headers for the Grab captures — HTTP 200 / HTTP 302 chain, detailed at Q6; (3) Wayback availability API for `tngo.vn` — HTTP 200; (4) live `https://www.grab.com/vn/car/` — HTTP 200, 185,309 bytes (judge measured 185,310 — one-byte session difference, same body strings). I did **not** attempt to re-read the record's FAO capture `20260905185520` content (same Wayback rate-limit risk the judge hit); Q1's remedy makes that read unnecessary.

Correctness note on the records themselves: the judge's "no record misquote of the repo found" holds under my re-checks of every repo file:line cited in this file — **plus one new exception**: the item-4 record's *external* provenance line about the 2024-10 Wayback Grab capture is falsified by probe (302 shell + non-content-bearing capture). New defect, reported at Q6; it strengthens, not weakens, the Q6 freeze demand.

---

## Q1 — FAO evidence permanence (item 2-rev2) — **CONCESSION / REVISION REQUIRED**

**Verified current state (the concession is owed).** No in-repo copy of any FAO quote exists:

```
$ ls data/external/                    # → No such file or directory (rc=2)
$ grep -in "fao\|92-5-105212" data/PROVENANCE.md   # → no hits (rc=1)
$ grep -n "fao2004\|schofield\|mifflin\|ainsworth" paper/references.bib  # → no hits (rc=1)
```

So today the W_h derivation's reproduction path is exactly what the judge says: live `fao.org` script-blocked, one Wayback capture, currently rate-limited. The record's verbatim quotes (§2.1) are unverifiable without network luck. Conceded cleanly.

**What my session probes add (rerunnable).** The chapter files have *multiple* content captures, and one digest is stable across ≥4 successive crawls — so the fix is anchored, once done:

```
$ curl -s "http://web.archive.org/cdx/search/cdx?url=fao.org/4/Y5686E/y5686e07.htm&output=json&limit=10&collapse=digest"
→ 200-captures at 20240623233126, 20240718040058, 20240718042618, 20240920032736, 20241118020622, …
$ curl -s "http://web.archive.org/cdx/search/cdx?url=fao.org/4/Y5686E/y5686e08.htm&output=json&limit=6&filter=statuscode:200"
→ captures 20240718042618, 20240810035051, 20240910054639, 20250205072739, 20250429235003;
  digest QL27OUVTP5KNDCNYN3B74O7UKZLHZKGF identical on the last four.
```

**Amendment (verbatim spec for the student).**

(i) New file `data/external/fao2004_human_energy_requirements_excerpt.md`, committed in the same commit as the recast, containing verbatim from the record's fetched chapters — with *per-file* capture URL + capture timestamp + CDX statuscode + digest (the record pins `20260905185520id_/…/y5686e00.htm` only for the front matter; chapter-file timestamps were never pinned — second provenance gap, folded in here):

1. Front matter block: title, "FAO Food and Nutrition Technical Report Series 1, Rome, 2004", ISBN 92-5-105212-3, ISSN 1813-3932 (capture `20260905185520`, `y5686e00.htm`).
2. Ch. 5.1 definition bridge + worked example ("PAL = TEE/BMR", the 1.75 × 7.10 MJ example) (chapter file/its capture, pinned at implementation time).
3. Table 5.3 PAL classes, verbatim rows incl. the >2.40 footnote.
4. Table 5.2 BMR equations, the five rows the record uses (M 18–30, M 30–60, M ≥60, F 18–30, F 30–60), MJ forms as printed + the kcal conversions labeled derived.
5. Table 5.4 rows (men 18–29.9): 60 kg @ PAL 1.75 → 11.7 MJ ≈ 2 800 kcal/d; 70 kg @ 1.75 → 12.8 MJ ≈ 3 050; 70 kg @ 1.45 → 10.6 MJ ≈ 2 550; the printed 1.70 m worked example.
6. Table 5.7 rows (women 18–29.9): 55 kg @ 1.75 → 9.5 MJ ≈ 2 300; 60 kg @ 1.75 → 10.1 MJ ≈ 2 400.

Each quote carries: source page, capture URL with timestamp, retrieval date of the record turn (`2026-09-26`, per commit `2eacae7` timestamp `2026-09-26T19:13:02+07:00`), plus second retrieval date if the student re-fetches. Header sentence: "Frozen verbatim excerpts; this file, not the network, is the reproduction terminus."

(ii) `paper/references.bib` — canonical publication carries the cite; Wayback is an access-route note only:

```bibtex
@techreport{fao2004energy,
  author = {{Food and Agriculture Organization of the United Nations} and
            {World Health Organization} and {United Nations University}},
  title  = {Human energy requirements: Report of a Joint {FAO/WHO/UNU} Expert
            Consultation, Rome, 17--24 October 2001},
  series = {FAO Food and Nutrition Technical Report Series 1},
  address = {Rome}, year = {2004},
  note  = {ISBN 92-5-105212-3, ISSN 1813-3932. Quoted rows frozen in-repo at
           \texttt{data/external/fao2004\_human\_energy\_requirements\_excerpt.md};
           official site \texttt{fao.org/4/Y5686E/} read via Wayback capture
           (access route only). Retrieved 2026-09-26},
}
```

(Companion keys `schofield1985bmr` — PMID 4044297, `mifflin1990equation` — DOI 10.1093/ajcn/51.2.241, `ainsworth2011compendium` — PMID 21681120, per record §2.2/§2.4; only `fao2004energy` carries the freeze note.)

**Acceptance (machine-checkable):** a fresh clone with no network resolves every number the F7 convention prints: `grep -n "2 800\|1.40–1.69\|15.057" data/external/fao2004_*.md` hits.

---

## Q2 — per-constant truth table (item 2-rev2) — **CONCESSION / REVISION REQUIRED**

**Verified.** `data/PROVENANCE.md:28` currently reads "fatigue φ_i and member limits W_h | **synthetic** … W_h per archetype (10–14)" — truthful for the frozen production artifacts but containing none of the recast constants (record-only for now: `grep -rn "recovery_cap" spip/ data/ tools/ experiments/` → no hits, rc=1). And the judge's central charge is accurate: record §3.4 calls the ≤1/3 rule "the only defensible bound derivable from the fetched material", yet nothing quoted in §2.1 (Table 5.2/5.3/5.4/5.7 rows, ch. 5.1 definitions) states or implies any meal-size fraction. *I re-derived this negative by reading §2.1's quote list in full: six quote blocks, zero meal-content content.* "Derivable" must die; it is an invented convention.

**Amendment (verbatim).** The classification below must appear **identically** in `data/PROVENANCE.md:28` (rewritten row) and in the paper's F7 remark:

| constant | value(s) | class |
|---|---|---|
| BMR equations & coefficients | Table 5.2 rows | **cited** (FAO 2004 Table 5.2, frozen per Q1) |
| PAL bands | 1.40–1.69 / 1.70–1.99 / 2.00–2.40 | **cited** (Table 5.3) |
| Palette picks per archetype | 1.55 / 1.75 / 1.80 / 1.90 | **within-band researcher pick** (band cited; point disclosed, not grounded) |
| Body masses | {55, 60, 70} kg | **within-cited-table researcher pick** (rows cited; pick disclosed; WHO-GHO BMI 21.9 sanity note only, never derivational) |
| W_h decomposition | W_h = (PAL−1)·BMR | **derived** from the report's own definitions (PAL = TEE/BMR; resting ≈ 1×BMR; labeled derived, not a printed row) |
| Small-grid budget | W = 750 kcal | **within-band researcher pick, fit to preserve the 1.33 experimental corner** — fit-to-outcome; disclosed and covered by the Q3 sensitivity arm |
| Meal credit | r_meal = 550 kcal | **instrument-free convention** (no instrument exists; see Q4 negative assertion) |
| Meal cap | r_meal ≤ ⅓ daily row requirement | **instrument-free convention** — invented round fraction |
| `recovery_cap` C_max | default = r_meal | **instrument-free convention**; loader-level abuse guard, not physiology |

Replacement sentence for record §3.4 (replaces "the only defensible bound derivable from the fetched material"):

> "…rule `r_meal ≤ (1/3) × daily requirement` … — an invented convention: a round one-third fraction of the table-row daily requirement, chosen for interpretability; nothing in the fetched material supports any specific meal-size bound."

No constant in the recast ships as "grounded" unless it sits in the first two rows of this table.

---

## Q3 — fit-to-outcome budgets (item 2-rev2) — **CONCESSION / REVISION REQUIRED**

**The charge is verbatim-true, re-verified arithmetically.** The record says, in §2.5: budget equivalence "at the same 1.33 load = 991/1.33 ≈ **743 kcal** … today's difficulty corner *is* the physiology of a low-capacity member … survives by construction if (i) small-grid budgets are pinned at ≈700–800 kcal"; in §3.3: "W=750 kcal (PAL ≈1.47 ♂ / ≈1.55 ♀…) — **reproduces the current 1.33 corner load**". My recomputation (script below, output reproduced):

```
BMR M60: 1595.62   BMR M70: 1746.19   BMR F60: 1375.68   BMR F55(30-60): 1291.62
W = {sightseer 710.4, allrounder 1031.8, foodie 1276.5, culture 1571.6}
multipliers vs old W: 71.0 / 93.8 / 106.4 / 112.3
corner load (10×52.5min×1.3 + 110min×2.8): 990.5 kcal; 990.5/1.3333 = 742.875
PAL for W=750: 1.4700 (M60♂) / 1.5452 (F60)
```

So: a cited-band constant whose point in the band is reverse-engineered to preserve a synthetic experiment corner. That is precisely the old sin in grounded clothing; explanation cannot un-fit it. Conceded.

**Amendment — BOTH (a) and (b); (a) is mandatory, (b) is the disclosure that retroactively honest-fies the already-fit 750 kcal.**

**(a) Pre-registration, committed before any regeneration run.** New file `experiments/PREREGISTRATION_r3_energy.md`, committed strictly *before* the first commit that touches `experiments/gen_small.py` / `tools/build_instances.py` constants (ordering is `git log`-checkable). Frozen contents:
1. The Q2 table verbatim (constants as-chosen, classes attached).
2. The **predicted F7-live cell set** on the regenerated small grid, enumerated from generator constants only (worst-member grounded load ≥ 1.0 under M=60, amble 1.3 kcal/min, ψ 2.8 at the §2.5 load model), *not* from any solver output.
3. Acceptance rule: all regenerated pins/tables/narrative are whatever the rerun emits; **any constant change after the first solver result is observed voids this artifact and requires a replacement pre-registration commit**; no cherry-picking of cells.
4. Failure rule: if the observed F7-live set differs from item 2's prediction, the paper reports the migrated corner (record §2.5's own sentence already mandates this).

**(b) Band-endpoint sensitivity arm.** `experiments/run_all.py` gains a phase sweeping W_h at both Table-5.3 band endpoints per archetype (values recomputed by me, derived-class): sightseer 1.40/1.69 → **516.6 / 891.2**; all-rounder 1.70/1.99 → **963.0 / 1361.9**; foodie → **1116.9 / 1579.7**; culture-lover → **1222.3 / 1728.7**; small-grid flat M=60♂ → **638.2 / 1101.0**. It emits `paper/generated/q_energy_band_*.tex` with, per cell: F7-live indicator and W/L/T under each endpoint. My derived prediction, which the arm must confirm or falsify and which the paper must print either way (derived, not measured): at the sedentary-band top (W = 1101.0) the all-10-POI corner load is 990.5/1101.0 = **0.90 — slack**; i.e., **the F7-live corner is budget-sensitive within the cited band at its upper endpoint**. That sentence is the credibility-keeping disclosure.

**Machine-regenerated pins (unconditional demand).** `tools/slack_certificate_probe.py:39-42` already states the standing rule — "This list IS the assertion the paper's named-instance qualifier now cites; extend it only by regenerating this probe and updating the paper text in the same commit" (quoted from the file at `3811fd7`). Hardened spec: the probe gains a `--write-pins` mode; the committed pin update must be a `--write-pins` output (git diff of pin lists machine-emitted), and a regression test reruns the probe and asserts equality with committed pins. Hand-edited pins = test failure.

---

## Q4 — Vietnam-norm hygiene (item 2-rev2) — **CONCESSION / REVISION REQUIRED** (row missing; negative assertion verified true today)

**Missing row conceded.** `grep -n "WHO\|GHO\|BMI" data/PROVENANCE.md` → no hits at `3811fd7`. The GHO anchor the record leans on (§2.3) is recorded nowhere in-repo.

**Amendment (verbatim row for `data/PROVENANCE.md`).**

> | WHO anchor (sanity note only) | adult mean BMI, Vietnam 2016, crude, NCD-RisC-modeled: male 21.9 [95% CI 21.4–22.5]; both-sexes 21.9 | **cited, non-load-bearing** — WHO GHO API, indicator `NCD_BMI_MEANC`, filter `SpatialDimension eq 'VNM' and TimeDimension eq 2016`, endpoint `https://ghoapi.azureedge.net/api/NCD_BMI_MEANC`, retrieved 2026-09-26; role: sanity note for adopting the 55–70 kg FAO rows; never used as a number inside any budget |

**Negative assertion — verified this session, rerunnable, currently TRUE:**

```
$ grep -rnE "STEPS|Nutrition Survey|nin\.vn|viendinhduong" paper/ data/ spip/ experiments/ tools/ SPEC_CORE.md
(no output; exit 1)   # @3811fd7
```

Standing rule for the recast commits: "National Nutrition Survey 2019–20" and "WHO STEPS Vietnam" may appear in exactly one place — a single "UNVERIFIED, not cited (unfetchable this round)" note inside `data/PROVENANCE.md` — and nowhere in `paper/`, `spip/`, `data/instances/`, or `experiments/`. The grep above becomes the acceptance check.

---

## Q5 — pre-registration of the factor≡1 arm (item 1) — **CONCESSION / REVISION REQUIRED**

**Verified absent.** `ls experiments/` → `__pycache__, commands.txt, f8_instances, gen_f8.py, gen_small.py, out, reverify_full_grid.py, run_all.py, small_instances, small_instances_day2` — no README, no pre-registration file; `grep -n "flat" experiments/gen_small.py` → no flat-bucket variant (only the `cost_kind: "flat"` string); `experiments/run_all.py` phases (usage string L15 + choices L1158-1159) cover `e1,e2,e3,e4,e5,e5x,e7,e1d2,f8` and none is the bucketed-vs-flat arm the item-1 record §3 commits to. The record *says* "Pre-register this: all regenerate, no cherry-picking" (§4, risk 2) but ships no committed, quantified acceptance artifact — so as written the arm is decorative. Conceded.

**Amendment (verbatim spec).** New file `experiments/PREREGISTRATION_r3_flat-arm.md`, committed before `run_all.py` phase **e6 ("flat-bucket sensitivity")** first runs (record §3.4/5 names `flat_buckets=True`, `BUCKETS_FLAT = [[0,1440,1.0]]`, id prefix `smallf_`, outputs `paper/generated/q_flat_*.tex`). Frozen quantified acceptance, measured against the committed bucketed-grid CSVs/`q1_exact/q3_fairness/q4_diversity` tables:

1. **Gap ordering (W/L/T channel).** For every grid cell, the mean-gap rank ordering of {greedy, local, ALNS} in each `q_flat_exact` mirror equals the bucketed-grid ordering; a flip in any cell is reported per-cell, not averaged away.
2. **Fairness signature.** In the `q_flat_fairness` mirror: the sign of every arm-vs-arm difference in mean μ (worst-day) and mean ν (worst-member) that is material on the bucketed grid (|Δ| > 2·SE, SE recomputed from the committed per-seed CSVs) is preserved on the flat grid.
3. **Diversity signature.** `q_flat_diversity` mirror: arm ordering by mean D_min and mean Jaccard preserved.
4. **Certificate closure (item-1 §3.6 prediction).** `tools/slack_certificate_probe.py` over the `smallf_*` family yields **0 failing triples**; any nonzero count changes the paper text (the factor≡1-certificate-exactness sentence dies), never the buckets.
"Persists" = criteria 1–3 all pass. Failure handling: outcomes report as failures; no bucket re-tuning, no scope-shifting of the statistic set — exactly the post-hoc-redefinition block the judge demands.

---

## Q6 — Grab fare versioning (item 4) — **CONCESSION / REVISION REQUIRED**, incl. **NEW DEFECT in the item-4 record**

**New defect, established by probe (this falsifies a record claim).** Record §1(a) asserts: "Identical numbers in the Wayback capture `web.archive.org/web/20241008165618/https://www.grab.com/vn/car/` (fetched this turn, digest-matched CDX row 20241008165618)."

```
$ curl -s "http://web.archive.org/cdx/search/cdx?url=grab.com/vn/car/&output=json&from=20241008&to=20241009"
→ ["org,grab)/vn/car","20241008165618","https://www.grab.com/vn/car/","text/html","302",
   "3I42H3S6NNFQ2MSVX7XZKYAYSCX5QBYJ","900"]        # ← statuscode 302, empty-redirect digest
$ curl -sI "http://web.archive.org/web/20241008165618/https://www.grab.com/vn/car/" | grep -i location
→ location: /web/20241008165618/https://www.grab.com/vn/transport/car/
$ curl -s "…/cdx?url=grab.com/vn/transport/car/&output=json&from=20241008&to=20241009&filter=statuscode:200"
→ 200, digest DZCR6RZACUBTWWBWEX35HPQEH3SOX2NW, 35356 B WARC record
$ curl -s "http://web.archive.org/web/20241008165618id_/https://www.grab.com/vn/transport/car/" -o grab2410.html
# 33,839 bytes; grep for '25.000', '8.500', '400', 'GrabCar 4', '2 km' → 0, 0, 0, 0, 0 hits
```

Meaning: the CDX row the record names is a **302 shell** (the digest it "matched" is Wayback's uniform redirect digest, shared by the FAO 301s in my Q1 listing too), and the content capture it redirects to is a **JS shell whose stored body contains none of the fare strings**. The record's "stable 2024-10 → present" two-endpoint evidence does not exist as written. The fare *values* themselves stand — re-verified live this session (`curl -sSL -A "Mozilla/5.0…" https://www.grab.com/vn/car/` → HTTP 200, 185,309 bytes; body contains literal "25.000đ", "8.500đ", "400đ", "GrabCar 4 chỗ") — but the permanence anchor is false. This makes the in-repo freeze not optional but the *only* working provenance route.

**Stale residue verified in-repo (the purge targets):**

```
$ grep -rn "28.473\|9.818\|442\|51\.8" paper/ tools/ spip/ data/ experiments/ SPEC_CORE.md
paper/TODO.md:10:        folded from grab.com/vn 2025 fares: 28.5k₫ base/2 km + 9.8k₫/km + 442₫/min)
tools/viz_server.py:199-211: "2025" block — 28.473k/9.818k/442đ fold to 51.8 kVND/km
```

**Amendment (verbatim spec).** (i) `data/PROVENANCE.md` gains, per value: `GrabCar 4-seat HN, official page grab.com/vn/car/ — minimum fare 25.000đ covering first 2 km; 8.500đ/km; 400đ/min traversal; surge disclaimer present on page and excluded from the model. Retrieved 2026-09-26 (live, HTTP 200; re-verified verbatim at defense, 185,309 B). The 2024-10 Wayback route is a 302→/vn/transport/car/ chain whose capture is non-content-bearing (JS-rendered page); permanence is provided by this in-repo record, not the archive.` Plus a frozen excerpt file `data/external/grabcom_vn_car_fares_2026-09-26.txt` holding the four quoted lines (Q1 pattern). (ii) Paper sentence at the F5/mode paragraph: *"Grab fares are point-in-time observations retrieved 2026-09-26 from the operator's official page, baked into instance files as data; no claim of currentness is made."* (iii) Acceptance grep post-fix:

```
$ grep -rn "28\.473\|9\.818\|442\|51\.8" paper/ tools/ spip/ data/ experiments/ SPEC_CORE.md
→ at most ONE hit: the relabeled viz note
```

`tools/viz_server.py:199-211` replacement: delete the fold comment; either wire the viz car mode to the true booking model (preferred, matches item-4 §3.7) or keep `cost_per_km` with the exact label *"viz-only approximation from grab.com/vn/car/ retrieved 2026-09-26: 25k min/2 km + 8.5k/km + 0.4k/min, folded over an assumed 0.7-km hop; NOT a verified fare — see MAJOR-4 / PROVENANCE"*. `paper/TODO.md:10` corrected in kind.

---

## Q7 — commercial-web licensing/ToS exposure (items 4+6) — **CONCESSION / REVISION REQUIRED**

**Verified.** The only license anywhere in `data/PROVENANCE.md` is the ODbL row (L15). Grab/TNGo quoting posture, retrieval dates, and the TomTom non-use statement exist nowhere in-repo. Conceded — one paragraph is the fix, verbatim:

> **Commercial web sources.** This package quotes individual published fare points from two Hanoi operator pages: Grab (grab.com/vn/car/ — three numbers: minimum fare covering the first 2 km, per-km, per-minute, retrieved 2026-09-26) and TNGo (tngo.vn — classic-bike block/overage prices in điểm TNGo and e-bike block prices in VNĐ, retrieved 2026-09-26). What is quoted are isolated factual data points (prices), not creative content; no bulk table, screenshot, logo, or page design is reproduced, and each point carries its retrieval date above. Grab and TNGo are trademarks of their owners; quotation is nominative, for scientific comparison only, and implies no affiliation or endorsement. **No TomTom content is used anywhere in this repository or paper**: TomTom's Hanoi traffic-index figures were declared UNVERIFIED (client-side-fetchable page; ToS-scrutinized), are excluded from every load-bearing role, and appear only as an "UNVERIFIED, not used" note in the item-1 decision trail.

Commit placement: new subsection in `data/PROVENANCE.md`, cross-referenced from the fees (L26) and travel-buckets (L29) rows and from the paper's F5/fare footnote. Acceptance greps: `grep -n "TomTom" data/PROVENANCE.md` → exactly the non-use sentence; `grep -rn "tomtom" data/instances/ experiments/small_instances*/` → no hits (verified true now, rc=1 at `3811fd7`).

---

## Q8 — TNGo sufficiency and semantic fidelity (item 6) — **CONCESSION / REVISION REQUIRED** (all three sub-points)

The judge reads the record correctly on all three: **(i)** record F4's evidence is one bike-share tariff, but its own prose overreaches toward "venues price per time block"; **(ii)** the record's builder sketch says "10.000 điểm/60-min block ≈ per-minute rate" — silently treating points as money, i.e., a currency misstatement (the fetched material carries **no official điểm↔VNĐ cash rate**; the record itself quotes the e-bike side in VNĐ, making the mixed units visible); **(iii)** record §4 item 2 resolves `per_minute = fee × q_i` **per party** "(matches the TNGo-block intuition at venue level)" — while its only fetched anchor sells **per-rider** tickets ("Vé lượt" = per trip per person). The convention contradicts the anchor. All three conceded.

**Amendments (verbatim).**

(i) Claim narrowing — paper F5 remark sentence replacing any venues-level overclaim:

> "Time-metered pricing is official practice in Hanoi mobility services: the TNGo public-bike tariff (retrieved 2026-09-26) sells fixed-duration blocks (15/30/60 min; 3 h) plus per-15-minute overage. Our `per_minute` venue fee is the analogous construction for attractions; it is not claimed to be evidenced by venue tariffs."

(ii) Conversion rule — **do not convert điểm at all.** The builder example is re-grounded on the VNĐ-denominated e-bike blocks, with the arithmetic printed inline (recomputed: 10,000/15 = 666.7; 20,000/30 = 666.7; 35,000/60 = 583.3; 60,000/180 = 333.3 VNĐ·min⁻¹ per rider):

> Builder comment (verbatim to land): `TNGo e-bike official block: 35,000 VNĐ / 60 min = 583.3 VNĐ/min per rider (tngo.vn, 2026-09-26); on the instance money scale (kVND, FEE_BASE_K units) ⇒ fee = 0.58 per minute. The classic-bike "điểm TNGo" tariff (10,000 điểm/60 min) is NOT used for pricing: no official điểm↔VNĐ cash rate was fetchable.`

(iii) Party semantics — keep the record's smaller-diff per-party `per_minute` (three schema kinds, no fourth kind) but state the mismatch and the justification in the same remark, verbatim:

> "`per_minute` bills `fee × q_i` once per party (a venue rents the unit to the party as a whole, as with a boat or karaoke room); the cited mobility anchor bills per rider, and that per-person convention is deliberately *not* carried over, because the modeled object is a venue booking, not a transit ticket."

(Re-scoping the exemplar to per-person (`× N`) is the admissible alternative; rejected on smaller-diff grounds, recorded, not hidden.)

(iv) Permanence anchor — probed this session:

```
$ curl -s "http://archive.org/wayback/available?url=tngo.vn&timestamp=20241008"
→ {"status":"200","url":"http://web.archive.org/web/20241009093915/https://tngo.vn/","timestamp":"20241009093915"}
```

Spec: record this capture in PROVENANCE as the structural anchor AND freeze the four quoted tariff lines ("Vé lượt 10.000 điểm TNGo/lượt — Thời lượng 60 phút — Cước phí quá thời lượng 3.000 điểm/15 phút"; the three e-bike blocks) into `data/external/tngo_vn_tariff_2026-09-26.txt` — whether the SPA-era capture body carries the fragments verbatim is to be confirmed at implementation time; if it does not, the freeze file governs exactly as in Q1/Q6 (that is the freeze's purpose, not a workaround).

---

## Summary

| Q | Label | One-line resolution |
|---|---|---|
| Q1 FAO permanence | CONCESSION / REVISION REQUIRED | No FAO byte exists in-repo; spec `data/external/fao2004_…_excerpt.md` (6 quote blocks, per-file capture timestamp+digest+retrieval dates) + canonical ISBN bib entry with Wayback demoted to access note. CDX probed: chapter digests stable across ≥4 crawls. |
| Q2 constant truth table | CONCESSION / REVISION REQUIRED | 9-row classification table specified for PROVENANCE:28 and the F7 remark; §3.4's "derivable" 1/3-cap sentence relabeled invented convention (verbatim replacement). |
| Q3 fit-to-outcome W=750 | CONCESSION / REVISION REQUIRED | Admission is verbatim in the record (≈743 ≈ 1.33-corner reverse-fit; arithmetic re-verified 742.875). Fix = pre-registration file committed before regeneration + band-endpoint arm (516.6–1728.7 kcal; predicted corner unload 0.90 at band top must print) + `--write-pins` machine-only probe re-pins. |
| Q4 Vietnam norms | CONCESSION / REVISION REQUIRED | GHO-row spec (indicator, filter, endpoint, 2026-09-26, male 21.9 [21.4–22.5], sanity-note-only role); STEPS/Nutrition-Survey negative assertion grep-verified TRUE at 3811fd7 and made a standing acceptance check. |
| Q5 factor≡1 pre-registration | CONCESSION / REVISION REQUIRED | No artifact exists (verified: no README/flat variant/e6 phase); spec quantified acceptance on gap ordering, μ/ν sign preservation with 2·SE materiality, D_min/Jaccard ordering, 0 flat-family slack-probe failures. |
| Q6 Grab versioning | CONCESSION / REVISION REQUIRED | Retrieval-date pinning + in-repo fare freeze + paper point-in-time sentence + grep-verifiable purge of 28.473/9.818/442/51.8 (residue confirmed: viz_server.py:199-211, TODO.md:10). **New defect:** record's 2024-10 Wayback claim falsified (302 shell; target capture JS-shell without fare strings) — live-page values re-verified this session. |
| Q7 licensing/ToS | CONCESSION / REVISION REQUIRED | Only ODbL documented (PROVENANCE.md:15); verbatim "Commercial web sources" paragraph specified incl. explicit TomTom non-use. |
| Q8 TNGo fidelity | CONCESSION / REVISION REQUIRED | Narrowed claim sentence; điểm↔VNĐ conversion forbidden (no official rate), exemplar re-grounded on e-bike 35,000 VNĐ/60 min = 583.3 VNĐ/min = 0.58 kVND/min; per-party-vs-per-rider mismatch justified in print; Wayback capture 20241009093915 (HTTP 200) pinned + freeze-file fallback. |

**New defects uncovered against the decision records (beyond the judges' findings):**
1. **Item-4 record §1(a):** the claimed "digest-matched" 2024-10 Wayback fare evidence is a 302 shell redirecting to a JS-rendered capture whose stored body contains none of the quoted fares (probe in Q6). The fare-correction decision itself stands (live page verified by judge and re-verified here); only the stability/provenance sentence is false and must be rewritten per the Q6 amendment.
2. **Item 2-rev2 record §2.1:** chapter-file capture timestamps were never pinned (only the front-matter capture `20260905185520` is); folded into the Q1 freeze spec.

Count by label: REBUTTAL 0 — QUALIFICATION 0 — CONCESSION / REVISION REQUIRED 8 (Q1–Q8).
