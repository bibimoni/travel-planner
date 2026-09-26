# Decision record rev2 — Round 3, ITEM 2 (fatigue): F7 rebuilt as an energy-expenditure model

- **Item:** MAJOR-2 of `reviews/supervisor_round3.md`, UPGRADED per the author's new directive: fatigue is to be re-founded as an energy-expenditure model (kcal budgets per archetype, meal/rest stops as energy restoration, F7 keeps its name but is rebuilt to match).
- **Supersedes:** `reviews/decision_r3_item2_fatigue-met.md` (verdict ADOPT-MODIFIED, "calibration remark only"). That record remains in the trail as superseded evidence: its §2(a) Compendium verification is **reused, not refetched**; its §2(c) blocker — "no verified daily-budget instrument" — is **removed by this turn's FAO fetch** (§2.1 below), which is what makes a full recast honest now when it was not then.
- **Artifact pinned:** commit `7ad4bf4`. Repo facts re-read this turn against that tree.
- **Verifier:** research companion (read-only on production), this turn.
- **VERDICT: ADOPT — full energy recast, Option (a)-full** (signed φ at flagged recovery stops + running-**peak** F7 semantics), with two labeled conventions where no instrument exists (meal credit size; within-band PAL/mass assignment). Details §4.

---

## 1. Author directive vs the three decision hooks

| Directive | Reception in this record |
|---|---|
| (1) demographic-specific daily kcal baselines → per-archetype budget W_h | ACHIEVED via FAO/WHO/UNU 2004 (report + Tables 5.2/5.3/5.4/5.7 fetched verbatim, §2.1) + Schofield 1985 and Mifflin 1990 records (§2.2). Per-archetype derivation §3.3. |
| (2) meal/rest stops = energy restoration (negative fatigue) | ACHIEVED in the design: signed φ at flagged recovery stops, Option (a). Soundness re-analysis §5. |
| (3) constraint keeps "fatigue" name/framing | ACHIEVED: the constraint stays F7 with letters φ/ψ/W_h; only the printed semantics changes from day-total to running-peak (§4.1). Repo name/labels stay. |

What the directive cannot get on this turn's evidence (disclosed, not hidden): meal credit magnitudes have **no verified instrument** (the Compendium prices expenditure rates, not food energy content), and **Vietnam-specific body-mass/energy norms are UNVERIFIED** except a WHO GHO BMI anchor (§2.3). Both become printed conventions/sanity notes, never load-bearing citations.

## 2. Evidence, with fetch provenance

### 2.1 FAO/WHO/UNU 2004 "Human energy requirements" — VERIFIED (load-bearing)

Live `fao.org` is behind a Cloudflare challenge to scripted clients; the document was read from the **Wayback Machine copy of the official page** (`web.archive.org/web/20260905185520id_/https://www.fao.org/4/Y5686E/y5686e00.htm` and chapter files `y5686e07.htm`, `y5686e08.htm`), retrieved this turn. This is archived *official FAO content*; the access route is disclosed, per the honesty contract.

Report record (front matter, quoted verbatim): **"Human energy requirements. Report of a Joint FAO/WHO/UNU Expert Consultation, Rome, 17–24 October 2001."** FAO Food and Nutrition Technical Report Series **1**, Rome, 2004. **ISBN 92-5-105212-3**, ISSN 1813-3932.

Quotable values, read verbatim from the fetched chapters:

- **Definition bridge (ch. 5.1):** "PAL = TEE/BMR", and worked example: "a male with a PAL of 1.75 and a mean BMR of 7.10 MJ/day (1 697 kcal/day) would have a mean energy requirement of 1.75 × 7.10 = 12.42 MJ/day (2 970 kcal/day)."
- **Table 5.3 — PAL classes (quoted verbatim):** "Sedentary or light activity lifestyle 1.40–1.69; Active or moderately active lifestyle 1.70–1.99; Vigorous or vigorously active lifestyle 2.00–2.40 (*PAL values > 2.40 are difficult to maintain over a long period of time*)".
- **Table 5.2 — BMR equations (the Schofield set, adopted by the consultation):** males 18–30: `0.063·kg + 2.896 MJ/d` (= `15.057·kg + 692.2 kcal/d`); males 30–60: `0.048·kg + 3.653`; males ≥60: `0.049·kg + 2.459`; females 18–30: `0.062·kg + 2.036 MJ/d` (= `14.818·kg + 486.6 kcal/d`); females 30–60: `0.034·kg + 3.538 MJ/d`. Variables: **body weight × sex × age-band** — exactly the "per age/condition" lever.
- **Table 5.4 (men 18–29.9 y), printed requirement rows:** 60 kg @ PAL 1.75 → **11.7 MJ ≈ 2 800 kcal/day** (47 kcal/kg/d); the table's own printed worked example: mean height 1.70 m, PAL 1.75 → about 11.7 MJ (2 800 kcal)/day. 70 kg @ PAL 1.75 → 12.8 MJ ≈ 3 050 kcal/day; @ PAL 1.45 → 10.6 MJ ≈ 2 550 kcal/day.
- **Table 5.7 (women 18–29.9 y):** 55 kg @ PAL 1.75 → 9.5 MJ ≈ 2 300 kcal/day; 60 kg @ PAL 1.75 → 10.1 MJ ≈ 2 400 kcal/day.

**Deriving W_h (the convention that must be printed at F7):** over a 24 h day, TEE = PAL × BMR and the resting component alone ≈ 1.0 × BMR, so the **net-above-rest spendable margin** a day affords is ≈ (PAL − 1) × BMR. A touring day is placed in the Table 5.3 bands (active 1.70–1.99; vigorous floor 2.00, cap respected per the table footnote). This decomposition is *my derivation from the report's own definitions* — labeled derived, not a printed table row.

### 2.2 BMR equations with demographic parameters — records VERIFIED

Both via Europe PMC REST API this turn:

- Schofield WN. "Predicting basal metabolic rate, new standards and review of previous work." *Hum Nutr Clin Nutr* 1985;39 Suppl 1:5-41. PMID 4044297. (No DOI in the record — cite with PMID.) Inputs: **weight, sex, age band**. This is the equation set FAO/WHO/UNU 2004 adopted (its Table 5.2).
- Mifflin MD, St Jeor ST, Hill LA, Scott BJ, Daugherty SA, Koh YO. "A new predictive equation for resting energy expenditure in healthy individuals." *Am J Clin Nutr* 1990;51(2):241-247. DOI 10.1093/ajcn/51.2.241, PMID 2305711. Inputs: **weight, height, sex, age** (the finer-grained alternative; variables as printed in the title/record). Use decision: **Schofield primary** (WHO-adopted, feeds the same Table 5.2 numbers the requirement tables are built from), **Mifflin-St Jeor as the cited sensitivity alternative** — one remark sentence, no extra tables.

### 2.3 Vietnam/S.-E.-Asia norms — one VERIFIED anchor, rest UNVERIFIED

- **VERIFIED (WHO GHO API, fetched this turn):** indicator `NCD_BMI_MEANC` — mean BMI, adults 18+, crude estimate, **Vietnam 2016: men 21.9 / women 21.9 / both 21.9 kg/m²** (NCD-RisC-modeled estimates hosted on the official WHO API `ghoapi.azureedge.net`). Role: *sanity note only* — the Vietnamese adult population sits mid-normal-band (18.5–24.9), consistent with adopting the FAO requirement tables' 55–70 kg rows rather than a high-BMI population's rows. Not used as a number inside any budget.
- **UNVERIFIED (could not fetch; do not cite as load):** (i) the National Nutrition Survey 2019–2020 (National Institute of Nutrition/MoH) stature/body-mass figures — `nin.vn`/`viendinhduong.vn` article pages not reachable/retrievable this turn; (ii) WHO STEPS Vietnam 2009/2015/2021 fact sheets — `cdn.who.int` is Cloudflare-challenged to scripts and WHO IRIS carries no Vietnam STEPS record (searched this turn). **Consequence:** member body mass is a **design parameter** (55/60/70 kg, spanning FAO table rows), explicitly disclosed as such in the paper — not a measurement claim about Vietnam.

### 2.4 Reused from the superseded record (VERIFIED there, not refetched)

Ainsworth et al. 2011 Compendium (PMID 21681120; official pacompendium.com table rows): walk 2.8–3.4 mph level = **3.8 MET** (code 17190 — instance speed 4.5 km/h = 2.8 mph sits inside); slow amble 2.3 (17151); walk-and-stop touring 2.5 (17085); touring/traveling on foot 3.5 (09106); vehicle riding 2.0 (09105). **"One MET = 1 kcal/kg/hour"** (official site convention, quoted there). This pins every *expenditure rate* the builders need.

### 2.5 Worked numbers — repo values converted under the explicit convention

**Convention (to be printed at F7):** fatigue unit = 1 kcal **net above quiet rest** (activity MET − 1) × member mass M_h; 1 MET = 1 kcal/kg/h (§2.4); M_h ∈ {55, 60, 70} kg per archetype (design parameter, §2.3); daily budget W_h = (PAL_day − 1) × BMR_h with BMR from FAO Table 5.2 and PAL_day inside Table 5.3 bands (§2.1). Meal credits and their cap: convention, §3.4.

Rates (kcal/min, net):

| quantity | repo now | grounded (M=60) | grounded range M 55/70 |
|---|---|---|---|
| ψ^walk (`gen_small.py:102`, `build_instances.py:222`) | 0.04/min | **2.80** (= 2.8 × 60/60) | 2.57 / 3.27 |
| ψ^taxi (SPEC example only) | 0.01/min | **1.00** (= 1.0 × 60/60) | 0.92 / 1.17 |
| φ per visit-min (pilot rule `build_instances.py:157`: dur/45·(1±0.125)) | ≈0.0222/min | **1.30** (2.3-MET amble) to **1.50** (2.5 MET) | 1.19–1.38 / 1.52–1.75 |

Per-archetype grounded budgets (derivation §3.3): W_h = 10/11/12/14 → **710 / 1032 / 1277 / 1572 kcal** for sightseer / all-rounder / foodie-stroller / culture-lover. Multipliers vs old values: 71.0 / 93.8 / 106.4 / 112.3 — **not a joint positive scaling**, so the recast passes the supervisor's theater test (B2) with real ratio movement; the archetype *ordering* is preserved (10<11<12<14 ⇔ 710<1032<1277<1572).

**Does the F7-live corner survive grounded magnitudes?** (n=10 small cells; loads at M=60, amble 1.3 kcal/min, ψ 2.8): all-10-POI day ≈ 10 × 52.5 min visits × 1.3 + ≈110 min legs × 2.8 ≈ **683 + 308 ≈ 991 kcal**. Repo tightness today: 16 units of W=12 ⇒ load 1.33. Equivalent grounded budget at the same 1.33 load = 991/1.33 ≈ **743 kcal ≈ (PAL 1.47 − 1) × BMR(60 kg ♂) — inside the cited sedentary-light band 1.40–1.69.** Honest reading: today's difficulty corner *is* the physiology of a **low-capacity member**; under grounded magnitudes it survives by construction if (i) small-grid budgets are pinned at ≈700–800 kcal (within-band, cited), and (ii) pilot parties remain **mixed-capacity** — a 8-visit pilot day (≈804 kcal) loads the sightseer (710) at **1.13** (binds) and the culture-lover (1572) at **0.51** (slack). Worst-member per-member feasibility — the paper's brand discipline — is exactly what keeps F7 live. What does **not** survive: F7 as a binding constraint on uniform high-capacity parties (e.g. 991 vs 1572 = 0.63) — that slack is the *physically honest* outcome and must be reported as a migrated corner (F7-live cells re-measured on the regenerated grid; slack-certificate pins re-pinned), not preserved by constant-tuning outside the cited band.

## 3. Grounded derivation (all arithmetic double-checked this turn)

### 3.1 BMR rows (FAO Table 5.2; kcal = printed equation, MJ→kcal at 4.187 labeled derived)

- M 18–30, 60 kg: 15.057·60+692.2 = **1596 kcal/d**; 70 kg: **1746 kcal/d** (consistent with the report's own ch.5.1 example 1697 kcal for a slightly heavier reference).
- F 18–30, 60 kg: 14.818·60+486.6 = **1376 kcal/d**.
- F 30–60, 55 kg: (0.034·55+3.538) MJ = 5.408 MJ ≈ **1292 kcal/d** (derived from the printed MJ row).

### 3.2 Margin rule: W_h = (PAL_day − 1) × BMR_h (entertainment-class day, band pins per §2.1)

### 3.3 Per-archetype budget table (the "per region/age/condition" lever)

| archetype | profile (age/sex/mass — design params) | BMR (Table 5.2) | PAL_day (Table 5.3 band) | W_h = (PAL−1)·BMR | old W |
|---|---|---|---|---|---|
| sightseer (lowest capacity) | F, 30–60, 55 kg | 1292 | 1.55 (light band top) | **710 kcal/d** | 10.0 |
| all-rounder | F, 18–30, 60 kg | 1376 | 1.75 (active, report's own example level) | **1032 kcal/d** | 11.0 |
| foodie-stroller | M, 18–30, 60 kg | 1596 | 1.80 (active) | **1277 kcal/d** | 12.0 |
| culture-lover (highest) | M, 18–30, 70 kg | 1746 | 1.90 (active top) | **1572 kcal/d** | 14.0 |

Palestine-of-choice disclosure: assigning PAL within a cited band is a researcher choice; the band is cited, the choice inside it is disclosed. gen_small (flat instance family): flat M=60 both members, ψ=2.8, φ=dur×1.3, W=750 kcal (PAL ≈1.47 ♂ / ≈1.55 ♀, both inside 1.40–1.69) — reproduces the current 1.33 corner load (§2.5).

### 3.4 Meal/rest credits (convention, no instrument — labeled)

Recovery stop φ = −r_meal, r_meal pre-set **550 kcal** per standard lunch rest stop, and rule **r_meal ≤ (1/3) × daily requirement** of the table row population (e.g. 2800/3 ≈ 933 for a 60 kg touring male) — the only defensible bound derivable from the fetched material; the meal *content* itself has no verified instrument (§2.3 logic). Pure rest stops without intake: φ = 0 at the adopted net-above-rest convention (sitting quietly ≈ 1 MET ⇒ net 0) — so "rest" helps only through time and windows, "meal" restores. Code 09050-adjacent standing rows not needed; do not over-cite.

## 4. Verdict and design

### 4.1 Verdict

**ADOPT — full recast.** The superseded record's two B1 failures are cured: φ/ψ rates were already pinnable (§2.4); W_h is now pinnable (§2.1, §3.3). B2 passes with true ratio movement (§2.5: multipliers 58.5 / 70 / 100 on rates, 71–112 on budgets — three different factors ⇒ not a joint scaling). The residual ungrounded pieces (meal credits, within-band PAL/mass picks, no Vietnam mass norm) are demoted to *printed conventions* in the F7 remark — the honesty-contract shape of "ADOPT with disclosed convention parameters".

### 4.2 Option enumeration and recommendation

The architectural fork: F7 today is evaluated as a **day-TOTAL** (evaluate.py:188-190 sums unordered over the sequence; checker.py:229-231 asserts only after the closing leg), while the exact solver prunes per **prefix** (exact.py:149-158 extension, 125-128 closing leg) — agreement between the two exists *only because every increment is ≥0* (schema pin at schema.py:348-350 with the caveat comment at 346-348; the suite's `negfat_trap.json` and `TestLoaderSignEnforcement` are the defense-r2 scar tissue of exactly this agreement). Negative φ breaks that agreement unless semantics change. Three designs:

- **(b) Day-total net with signed φ, recovery credited at day evaluation.** Smallest evaluator diff (one sum, signs free); but ordering no longer matters — "eat before the long walk" buys nothing, which contradicts directive (2)'s physical intent; and the exact prune now needs a new bound: prune iff `prefix_net − maxRemainingRecovery(pool) > W_h`, with `R(pool) = Σ_{j∈pool} max(0,−φ_j)` recomputed per branch — an extra O(|S|) term per node and a genuinely new soundness lemma (LB is admissible because remaining travel ≥ 0 and each remaining stop adds ≥ min(0, φ_j)). Sound but strictly weaker and less useful.
- **(c) Two-ledger:** monotone physical F7 untouched (ψ, φ pins and the 24/240 certificate story frozen), *plus* a second signed energy ledger with its own cited budget. This is the fallback when legacy claims must stay byte-frozen at all cost. Worse here: it doubles referee attack surface, keeps the ad-hoc F7 on the table to be re-attacked, and contradicts the author directive ("the constraint is rebuilt to match the energy design"). Rejected for this round.
- **(a)-full — RECOMMENDED: signed φ + running-PEAK F7 semantics.** F7 is re-stated as: along each day's route order, the per-member ledger F_h(τ) = Σ costs − Σ meal credits (only recovery-flagged stops may carry φ < 0) must satisfy **F_h(τ) ≤ W_h at every prefix τ**, travel legs and closing leg included. This is physically right (energy balance within the day; a meal reduces the subsequent peak ⇒ "eat before the long walk" unlocks real feasibility), keeps the F7 name/letters, and — the decisive soundness fact — **the existing prefix prune stays sound with zero new bounds**: if a prefix already violates F_h(τ) > W_h, no later increment (of any sign) can un-happen that violation, so every completion of a violating prefix is infeasible. The old nonnegativity sign-hypothesis is *replaced* by a causality argument, not by the day-total LB trick.

**(a) beats (b)** on physics (ordering matters) *and* on the prune (no R(pool) bound to prove; the enumeration code shape is unchanged except a two-phase increment check, §5). **(a) beats (c)** on economy (one constraint family) and on matching the directive. The cost (a) pays that (b) avoids: evaluator and checker must switch from day-total to running-peak, and the paper's F7 equation gains the ∀-prefix form — a semantics change that must be regenerated into every artifact (§6). Smallest-diff **sound** option given the directive: **(a)**.

Semantics note that pins the regression story: no banking floor is imposed (ledger may dip below 0 after an early meal; trip-length and visit-once bound the bank by construction). Disclosed as a convention. A floor-at-zero variant would flip the desired effect (meal-before wasted when the ledger is empty) — explicitly rejected in the paper's remark so judges see it was analysed.

### 4.3 Worked regression example (fixture scale — semantics pin, not physiology)

W=400, ψ·travel folded into stop costs: stops s1,s2 (60 each), meal M (−450), 90-min walk (252), stops s3,s4 (60 each).
- Meal before walk: ledger 60, 120, −330, −78, −18, 42 → peak 120 ≤ 400 **FEASIBLE**.
- Meal at end: 60, 120, 372, 432, 492, 42 → peak 492 > 400 **INFEASIBLE**, same day-total 42.
⇒ meal-before unlocks what meal-after does not — the required order-dependence regression, computed this turn.

## 5. Soundness delta — exact list of spip/ changes

All four touchable engines must implement *bit-identical* increment order: per stop j — (i) F_h += ψ_h·leg(prev→j), peak-check; (ii) F_h += φ_hj, peak-check; closing leg F_h += ψ_h·leg(last→end_base), peak-check. Tolerances must unify (evaluate.py:18 `EPS=1e-9` vs checker.py:49 `TOL=1e-6` — pick one shared constant pair, because peak comparison points now multiply; record which). Per-member ψ: ψ_h = (MET_mode−1)·M_h/60 makes the mode rate member-dependent — schema must accept `fatigue_per_min` as float **or per-member dict** (mirroring the existing place-fatigue float|dict loader, schema.py:341-345).

| file:lines | change |
|---|---|
| `spip/schema.py:316-317` | place kind list unchanged ("poi"/"base") — recovery is a **flag**, not a new kind (smallest diff; diversity/F9 unchanged). |
| `spip/schema.py:340-350` | replace the blanket φ ≥ 0 pin: φ_hj ≥ 0 required **unless** the place JSON carries `recovers: true`, in which case −C_max ≤ φ_hj ≤ 0 with C_max an optional config field (`recovery_cap`); missing `recovers` ⇒ old pin applies ⇒ **every committed instance stays loader-valid unchanged** and `tests/fixtures/negfat_trap.json` (q2 = −5.0, no flag) must still raise (regression continuity with defense-r2). Update the caveat comment at 346-348 to the new causality wording. ψ ≥ 0 unchanged (schema.py:280-281: riding nets > 0: 2.0−1 = 1 MET). |
| `spip/evaluate.py:147-181, 184-194` | move F7 out of the terminal day-total block into the canonical replay loop: per leg add ψ_h·leg, per visit add φ_hj, running max per member, final check peak ≤ W_h + tol. ~15 lines. |
| `spip/checker.py:160-215, 224-231` | identical running accumulation along the planned route (it already accumulates per stop; change the single end-check at 229-231 into a per-increment peak check, same order as evaluate). ~10 lines. |
| `spip/exact.py:149-158` | split the combined check `val = fatigue + φ + ψ·leg` (line 152) into leg-then-stop checks (else a meal could mask an after-leg peak violation in one merged step) — the only *required* arithmetic change in the enumerator; the prune rule itself (`> lim ⇒ cut`) is untouched and re-proven sound under prefix-causality (§4.2). 125-128 closing-leg block unchanged. Money prunes (119-120, 208, 225) untouched (fees/lodging stay ≥ 0). |
| `experiments/gen_small.py:54,98,102` | recast constants: ψ 0.04→2.8 (M=60), φ 1.0→dur×1.3, W 12→750 (§3.3). Deterministic-generator role preserved. |
| `tools/build_instances.py:52-53,157,184,222` | archetype table gains (mass, PAL_day, meal flag); FATIGUE_LIMIT replaced by the §3.3 budgets; builder emits ψ per member dict and `recovers: true` where the data supports it. |
| `data/PROVENANCE.md:28` | fatigue row: synthetic → **grounded** with the citation keys and the convention block; add meal-credit convention sentence. |
| instances / experiments | `data/instances/*.json` bytes change ⇒ `tools/verify_pilot_byte_identity.py` is re-pinned in the same migration commit and its re-pin is disclosed in PROVENANCE; `experiments/small_instances*` regenerate deterministically; **all `paper/generated/*.tex` regenerate from new runs** (no hand-patched numbers); `tools/slack_certificate_probe.py` pinned expectations re-pinned after the rerun (its list lives in the F7-live corner and will move). |
| `paper/main.tex` | F7 bullet (223-225) re-stated in ∀-prefix form with the convention block (mass/PAL/net-above-rest, citations `fao2004energy`/`schofield1985bmr`/`mifflin1990equation`/`ainsworth2011compendium`); new remark after F7 (banking semantics + floor-at-zero rejected + meal-credit convention + Vietnam-norm status); sign-hypothesis sentence at 400-407 rewritten (prefix-causality replaces nonnegativity for φ; ψ/fee/lodging pins stand); limitation near 568 updated (grounded-not-synthetic; meal credits conventional; restaurant recovery data on pilot pending §6 note); Prop `prop:canonical` statement unaffected (canonicality is a timing property; meal placement is sequencing) but its surrounding F7 wording updated; enumeration-count claim (Prop `prop:count`) unchanged — signed φ adds no permutations. |
| `paper/references.bib` | four new keys (records all fetched/verified, §2.1-2.4). |
| `SPEC_CORE.md` | F7 (161-162), magnitude pin list (80-81: φ pin gains the recovery exception), §6 prune-soundness clause — same-shape updates. |

## 6. Regeneration obligation (honesty contract)

Every quantitative claim touching fatigue rebases: generated result tables, the F7-live narrative (408-412), slack-certificate pins, byte-freeze re-pin, and §2.5-style derived numbers in the model section. None of these may be hand-edited; all must come from rerun pipelines. The 24/240 qualifier's *mechanism* (ψ>0 × time-dependent buckets) is unchanged, its *magnitudes and instance list* re-derive. Meal-bearing pilot instances require an Overpass amenity extension (restaurant/café in bbox — the snapshot currently has none, verified: query at `data/fetch_overpass.py` is tourism/historic/amenity=theatre only); if the pilot fetch is deferred this round, meals ship proven in the small grid + fixtures and the pilot limitation sentence says so. Do not silently claim pilot meal behavior.

## 7. Test list (new/changed; suite is `tests/test_smoke_lead.py`)

1. **Loader**: negative φ without `recovers` → raise (existing `test_negative_fatigue_witness_loader_rejected` must still pass); `recovers:true` with −cap ≤ φ ≤ 0 → loads; |φ| > cap → raise; all 269+ committed-instance nonnegativity sweep (`TestNonnegativeInputs`) extended to skip flagged recovery stops.
2. **Bit-identity**: random signed-φ instances (seeded) ⇒ `spip.evaluate` and `spip.checker` agree byte-for-byte on (feasible, peak, violations) — evaluates the increment-order convention; must include a case whose disagreement under the old day-total rule is certain (meal-late day-total-net feasible but peak-infeasible).
3. **Exact-vs-prune-free-oracle on signed family**: mirror of `test_exact_matches_prune_free_oracle_and_prunes_fire` (line 764) with a meal-bearing instance where the credit materially changes feasibility; incumbent must equal oracle incumbent and the prune must demonstrably fire.
4. **Meal-before-unlocks regression**: the §4.3 fixture — assert optimum feasible with the meal ordered before the long walk; assert the same plan with the meal last is exact-rejected; assert day-total equality between the two (pins that the effect runs through the peak, not the total).
5. **History-unfixable regression**: a day whose violation occurs before any meal exists in the route ⇒ infeasible regardless of later credits (pins prefix-causality semantics in ALL THREE engines).
6. Regeneration guards: slack probe re-pin green; byte-identity re-pin green; generated-tables freshness (rerun ⇒ stable bytes).

## 8. Judge-probe risks

- **"600 kcal meals from where?"** — CONCESSION-as-design: meal content has no instrument on record (§2.3/§3.4); it is a bounded convention (≤ 1/3 daily requirement from the FAO row the archetype uses), printed at F7. If a judge demands an instrument, the fallback is shipping rest stops only (φ=0) and demoting meal credits to limitations — capability and tests are unaffected.
- **"You changed F7's semantics; retroactive claims?"** — yes, day-total → running-peak; every artifact regenerates (§6); the paper states the change and the peak form survives φ≥0 degenerating exactly to the old total — so no historical claim was false at emission time.
- **"Prune soundness now rests on prose"** — the proof is one line of causality (a violated prefix cannot be un-happened) plus oracle tests 3–5; strictly *less* to assume than the old sign-pin (which the schema had to enforce globally).
- **"Schofield overestimates BMR in some Asian populations"** — true debate in the literature; the paper picks the FAO/WHO-adopted set for coherence with the requirement tables and names Mifflin-St Jeor (verified record) as the sensitivity alternative. Not hidden.
- **"GHO BMI is modeled, 2016, not a mass measurement"** — correct; it appears only as a sanity note, never inside a budget. Vietnam norms otherwise UNVERIFIED and so labeled.
- **"PAL within-band choice is still researcher freedom"** — narrowed, not eliminated: outside the band would be wrong, inside is tuned for the corner to stay live (§2.5); stated verbatim where the budgets are introduced.
- **ADOPT scope discipline**: this recast does not touch time-of-day speed factors (MAJOR-1), fees, modes, or bases — any cross-claim that the energy recast grounds those would be overclaiming.

## 9. Return summary

VERDICT: **ADOPT (full recast)** — recommended option **(a)** in its running-peak form: signed φ restricted to recovery-flagged stops with a schema cap, F7 re-stated ∀-prefix, evaluator/checker refactored to running accumulation, exact enumerator needing only the leg-then-stop split at exact.py:152, prune unchanged and re-proven by prefix causality, per-archetype W_h derived from FAO 2004 Tables 5.2–5.4/5.7 with mass/PAL conventions printed, all artifacts regenerated. Core evidence: FAO/WHO/UNU 2004 report verified via the Wayback copy of the official fao.org document (ISBN 92-5-105212-3; PAL=TEE/BMR; Table 5.3 bands 1.40–1.69/1.70–1.99/2.00–2.40; Table 5.4 men 18–29.9: 60 kg @ PAL 1.75 = 2800 kcal/d; Table 5.2 Schofield BMR equations by sex/age/weight); Schofield 1985 (PMID 4044297) and Mifflin 1990 (PMID 2305711, DOI 10.1093/ajcn/51.2.241) records verified; Compendium anchors reused from the superseded record; WHO GHO Vietnam adult mean BMI 21.9 (2016, both sexes) verified via the official API as sanity note, all other Vietnam-specific norms UNVERIFIED this turn.
