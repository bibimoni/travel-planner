# Pre-registration — R3 energy-budget recast (item 2 rev2, amendments B5 / J3-Q3 / J2-Q3)

**Status: FROZEN BEFORE ANY REGENERATION RUN.** This file is committed strictly before the
first commit that touches `experiments/gen_small.py` / `tools/build_instances.py` constants
(ordering machine-checkable via `git log`).

**Path note (disclosed):** the defense amendments (`defense_r3decisions_answers_judge3.md` Q3,
`defense_r3decisions_answers_judge2.md` Q3; folded as record amendment B5) name this artifact
`experiments/PREREGISTRATION_r3_energy.md`. The orchestrator's lane assignment placed it at this
path (`reviews/`, freeze+provenance lane) to keep the pre-registration text decoupled from the
code lanes. **Binding requirement, unchanged:** the file must exist, committed, under
`experiments/PREREGISTRATION_r3_energy.md` (copied or moved — byte-identical) in or before the
first constants-touching commit; the `git log` ordering check applies to that landing.

Sources of the frozen content (verbatim): record `reviews/decision_r3_item2_rev2_energy-budget.md`
§3.3/§2.5 + amendments B5/B7; `reviews/defense_r3decisions_answers_judge3.md` Q2/Q3;
`reviews/defense_r3decisions_answers_judge2.md` Q3.

---

## 1. Constants truth table (B7/Q2 verbatim)

| constant | value(s) | class |
|---|---|---|
| BMR equations & coefficients | Table 5.2 rows | **cited** (FAO 2004 Table 5.2, frozen per B6) |
| PAL bands | 1.40–1.69 / 1.70–1.99 / 2.00–2.40 | **cited** (Table 5.3) |
| Palette picks per archetype | 1.55 / 1.75 / 1.80 / 1.90 | **within-band researcher pick** (band cited; point disclosed, not grounded) |
| Body masses | {55, 60, 70} kg | **within-cited-table researcher pick** (rows cited; pick disclosed; WHO-GHO BMI 21.9 sanity note only, never derivational) |
| W_h decomposition | W_h = (PAL−1)·BMR | **derived** from the report's own definitions (PAL = TEE/BMR; resting ≈ 1×BMR; labeled derived, not a printed row) |
| Small-grid budget | W = 750 kcal | **within-band researcher pick, fit to preserve the 1.33 experimental corner** — fit-to-outcome; disclosed and covered by the B5 sensitivity arm |
| Meal credit | r_meal = 550 kcal | **instrument-free convention** (no instrument exists; see the J3-lane negative assertion: no meal-energy instrument is fetchable this round) |
| Meal cap | r_meal ≤ ⅓ daily row requirement | **instrument-free convention** — invented round fraction |
| `recovery_cap` C_max | default = r_meal | **instrument-free convention**; loader-level abuse guard, not physiology |

No constant in the recast ships as "grounded" unless it sits in the first two rows of this table.

## 2. Frozen budget table (archetypes) and generator constants

Derived at the record's conversion (MJ → kcal at 4.187 where the MJ row is used; the two kcal
equation rows as printed). Recomputed at pre-registration time; identical to the J3-lane values.

| archetype | profile (age/sex/mass — design params) | BMR (kcal/d) | PAL_day | W_h = (PAL−1)·BMR | superseded W |
|---|---|---|---|---|---|
| sightseer (lowest capacity) | F, 30–60, 55 kg | 1291.6 | 1.55 (light band) | **710.4** | 10.0 |
| all-rounder | F, 18–30, 60 kg | 1375.7 | 1.75 (active; the report's own ch.5.1 example level) | **1031.8** | 11.0 |
| foodie-stroller | M, 18–30, 60 kg | 1595.6 | 1.80 (active) | **1276.5** | 12.0 |
| culture-lover (highest) | M, 18–30, 70 kg | 1746.2 | 1.90 (active top) | **1571.6** | 14.0 |

Net expenditure rates (1 MET = 1 kcal/kg/h, net-above-rest convention (MET−1), M = 60):
ψ^walk = 2.8 kcal/min (3.8 MET walk), ψ^riding = 1.0 kcal/min (2.0 MET), amble φ-rate
1.3 kcal/min (2.3 MET code 17151) — Compendium anchors per the superseded record's §2(a),
reused not refetched.

**Small grid (gen_small, frozen):** flat M = 60 kg for both members, ψ = 2.8 kcal/min,
φ = duration × 1.3 kcal/min (duration ∈ {45, 60}), **W = 750 kcal** (implied PAL ≈ 1.47 ♂ /
≈ 1.55 ♀, both inside the cited sedentary-light band 1.40–1.69).

**Fit-to-outcome disclosure (verbatim-true, mandated print):** the within-band picks
(PAL 1.47/1.55/1.75/1.80/1.90; small-grid W = 750 kcal) are **fit-to-outcome** —
reverse-engineered to preserve the 1.33 experimental corner (corner load 990.5 kcal;
990.5/1.3333 = 742.9 ≈ 750). A cited-band constant whose point in the band is
reverse-engineered to preserve a synthetic experiment corner is the old sin in grounded
clothing; explanation cannot un-fit it. Remedy = this pre-registration **plus** the §5
band-endpoint sensitivity arm.

## 3. Predicted F7-live cell set (from generator constants only — no solver output)

Frozen day-shape load model (the record's §2.5 model, generalized with its own constants;
M = 60, amble 1.3, ψ 2.8): a reception day holding **v** visits carries
`day_load(v) = v · (52.5 × 1.3) + (v+1) · (10 × 2.8)` kcal net = `68.25·v + 28·(v+1)`,
where 52.5 min is the mean of the generator's {45, 60} duration draw and 10 min/leg is the
record's corner realization (all-10-POI corner: 10 × 52.5 × 1.3 + 110 min × 2.8
= 682.5 + 308 = **990.5 kcal** — the model reproduces the record's corner number exactly;
consistency check, not a measurement). Liveness criterion: worst-member worst-day load
≥ W = 750.0 (ratio ≥ 1.0). Class expectations (d = 2 rows assume even split v = ⌈n/2⌉):

| cell class | v (day fill) | predicted day load (kcal) | load / 750 | predicted |
|---|---|---|---|---|
| small_n6_d1_p2_* | 6 | 605.5 | 0.807 | slack |
| small_n6_d2_p2_* | 3 | 316.8 | 0.422 | slack |
| small_n7_d1_p2_* | 7 | 701.8 | 0.936 | slack |
| small_n7_d2_p2_* | 4 | 413.0 | 0.551 | slack |
| small_n8_d1_p2_* | 8 | 798.0 | 1.064 | **LIVE (borderline)** |
| small_n8_d2_p2_* | 4 | 413.0 | 0.551 | slack |
| small_n10_d1_p2_* | 10 | 990.5 | 1.321 | **LIVE (the corner)** |
| small_n10_d2_p2_* | 5 (even) / 10 (concentrated) | 509.3 / 990.5 | 0.679 / 1.321 | **LIVE iff the incumbent concentrates ≥ 8 POIs on one day** (load(8) = 798 ≥ 750); slack if it splits evenly |
| small2_n{6,8,10}_d2_p2_* (day-2-binding) | 3 / 4 / 5 even | 316.8 / 413.0 / 509.3 | 0.422 / 0.551 / 0.679 | slack at even split; single-day concentration above the same ≥ 8 threshold flips a day live — day-2-only windows push toward concentration, so per-seed deviation is expected and handled by the failure rule |

**Predicted F7-live set:** the **n = 10 envelope families** (`small_n10_d1_p2_s1..30`;
`small_n10_d2_p2_s1..30` on seeds whose incumbent concentrates ≥ 8 POIs on one day) and the
**borderline `small_n8_d1_p2_*` family** (model 1.064 — the nearest class to threshold; seeds
may resolve either side of it, and either resolution is a reportable outcome, not license to
retune). This mirrors today's committed corner: the slack-certificate pinned set is entirely
n = 10 (`tools/slack_certificate_probe.py` EXPECTED_FAIL_INSTANCES, all `small_n10_*`), and the
tightest pinned cell is `small_n10_d1_p2_s13`. Liveness is measured post-regeneration by the
machine definition (J2-Q2): F7-binding at the incumbent ⇔ `min over (d,h) [W_h − peak_{d,h}] ≤ 1e-9`.

## 4. Acceptance rule (verbatim, binding)

All regenerated pins/tables/narrative are whatever the rerun emits; **any constant change
after the first solver result is observed voids this artifact and requires a replacement
pre-registration commit**; no cherry-picking of cells.

## 5. Band-endpoint sensitivity arm (frozen spec) and failure rule

Sweep W_h at both Table-5.3 band endpoints per archetype (J3-lane recomputed values, trusted
by J2; recomputed again at pre-registration, identical):

| archetype / family | band endpoints | W at lower | W at upper |
|---|---|---|---|
| sightseer | 1.40 / 1.69 | **516.6** | **891.2** |
| all-rounder | 1.70 / 1.99 | **963.0** | **1361.9** |
| foodie-stroller | 1.70 / 1.99 | **1116.9** | **1579.7** |
| culture-lover | 1.70 / 1.99 | **1222.3** | **1728.7** |
| small-grid flat M=60♂ | 1.40 / 1.69 | **638.2** | **1101.0** |

Auto-generated into `paper/generated/q_energy_band_*.tex` with per-cell F7-live indicator and
W/L/T. **Pre-registered decision rule (what must be invariant for the claim to stand):**
(i) the F7-live cell set is *non-empty* at the corner assignment under the archetype picks;
(ii) the W/L/T ordering of {greedy, local, ALNS} is unchanged at each endpoint; (iii) the
fairness-direction (sign of arm-vs-arm μ/ν differences material at 2·SE on the main grid) is
unchanged. Any endpoint violating any clause is printed as a qualification, not tuned away.

**Failure rule (verbatim):** if the observed F7-live set differs from item 2's prediction
(§3 above), the paper reports the migrated corner (the record's §2.5 sentence already mandates
this) — no constant re-tuning outside the cited band.

**The damaging disclosure, printed in the paper by mandate of the defense answers (verbatim):**
at the sedentary-band top endpoint, W = 1101.0 kcal vs the corner load 990.5/1101.0 =
**0.90 — slack** (recomputed `0.8996`). I.e., **the 1.33 F7-live corner's existence is
band-dependent: it exists at the record's within-band picks and ceases to exist at the band's
upper endpoint under unchanged day-shape.** The paper prints this sentence next to the budget
table; the per-arm generated table carries the endpoint verdicts so the disclosure cannot decay.
