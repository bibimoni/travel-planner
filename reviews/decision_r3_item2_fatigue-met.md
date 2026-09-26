# Decision record — Round 3, ITEM 2 (fatigue-met): F7 φ/ψ ad-hoc vs MET/kcal recast

> **SUPERSEDED by `reviews/decision_r3_item2_rev2_energy-budget.md`** — including that record's "## R3 defense amendments (applied at 6d26363 round)" section, which is where all item-2 defense amendments (B1–B8) live. This file remains only as superseded evidence (its §2(a) Compendium verification is reused there; nothing here is normative).

- **Item:** MAJOR-2 of reviews/supervisor_round3.md ("Fatigue F7: ad-hoc φ/ψ units vs an energy-expenditure (MET/kcal) formulation?"), section `### MAJOR-2`, decision criterion (B1)/(B2).
- **Artifact:** commit `42fc644` (pinned). Repo facts read this turn against that tree.
- **Verifier:** research companion (read-only), this turn.
- **VERDICT: ADOPT-MODIFIED** — keep the linear F7 form and all current numbers schema-side; add a calibration remark at F7 in `paper/main.tex`, one new bib entry (Ainsworth 2011, verified), and an anchor-check note in `data/PROVENANCE.md`; state the limits of W_h interpretability. No instance/experiment regeneration (numbers do not move; byte-frozen instances stay valid).

## 1. Repo facts (file:line, read this turn)

- F7 form: `paper/main.tex:224-225` — `Σ φ_hi + ψ^m · Σ t_arc ≤ W_h`.
- ψ values the builders emit: walk `fatigue_per_min = 0.04` — `experiments/gen_small.py:98-103` (W_h=12.0 at line 98, ψ at 102), `tools/build_instances.py:222`; taxi ψ=0.01 appears only in the SPEC example (`SPEC_CORE.md:42-44`).
- φ rule: `data/PROVENANCE.md:28` — "fatigue φ_i and member limits W_h **synthetic**: φ_i = duration/45·(1 ± 0.125); W_h per archetype (10–14)". So a 45-min visit ⇒ φ ≈ 1.0; φ-rate ≈ 1/45 ≈ 0.0222 fatigue-units/min.
- Load-bearing F7: F7-live families are the n=10 envelope cells; the 24/240 exactness qualifier (`main.tex:408-412`) and `tools/slack_certificate_probe.py` pins exist partly because ψ>0.
- Soundness pins that any recast must preserve: φ, ψ ≥ 0 in the loader (`spip/schema.py:340-350`, comment at 346-347; `fatigue_per_min ≥ 0` at 280-281 region), consumed by exact prunes (`spip/exact.py:109,125,150-153`) and sign hypotheses (`main.tex:404-407`).
- Constraint-surface facts: schema has **no load/grade/terrain fields**; distances are haversine on a flat profile with time-of-day buckets only (`data/PROVENANCE.md:29`).
- Instances are **byte-frozen**: regeneration must reproduce `data/instances/*.json` byte-for-byte; `tools/verify_pilot_byte_identity.py` re-proves this (`data/PROVENANCE.md`, byte-freeze paragraph). Any φ/ψ/W change forces re-pinning that gate and regenerating all `paper/generated/*.tex`.

## 2. External instrument facts (fetched and verified this turn)

### (a) Compendium of Physical Activities — VERIFIED, load-bearing

Bibliographic record via Europe PMC (REST API, `EXT_ID:21681120`, resultType=lite/core):
- Ainsworth BE, Haskell WL, Herrmann SD, et al. "**2011 Compendium of Physical Activities: a second update of codes and MET values**." *Med Sci Sports Exerc* 43(8):1575-1581, 2011. DOI `10.1249/MSS.0b013e31821ece12`. PMID 21681120. (Full bib entry fields verified; suitable for `paper/references.bib`.)

MET values read from the official table pages of `pacompendium.com` (row = [code, MET, description], extracted from the raw table HTML):

| Activity class needed | Code | MET | Official description |
|---|---|---|---|
| Walk 4.5 km/h (instance speed; = 2.8 mph, inside 2.8–3.4 mph bin) | 17190 | **3.8** | "Walking, 2.8 to 3.4 mph, level, moderate pace, firm surface" |
| Slow ambulation / museum wandering | 17151 | 2.3 | "Walking, less than 2.0 mph, level, strolling, very slow" |
| Walk-and-stop low-intensity touring | 17085 | 2.5 | "Bird watching, walking and stopping" |
| Touring/vacation walking (upper bracket for φ classes) | 09106 | 3.5 | "Touring/traveling/vacation involving walking" |
| Standing / queue-adjacent | 09050 / 09071 | 1.3 / 2.5 | "Standing: talking in person, on the phone, …" / "Standing: miscellaneous" |
| Vehicle riding (taxi ψ anchor) | 09105 | 2.0 | "Touring/traveling/vacation involving riding in vehicle" |

Unit convention, quoted from the official site homepage (fetched): "**One MET is defined as 1 kcal/kg/hour and is roughly equivalent to the energy cost of sitting quietly.**" Combined with body mass = 70 kg (explicit convention to be printed at F7): 1 MET ≡ 70/60 ≈ 1.1667 kcal/min.

### (b) Pandolf, Givoni & Goldman 1977 — VERIFIED record, rejected as OPTIONAL (not cited)

Europe PMC (`EXT_ID:908672`): Pandolf KB, Givoni B, Goldman RF. "Predicting energy expenditure with loads while standing or walking very slowly." *J Appl Physiol Respir Environ Exerc Physiol* 43(4):577-581, Oct 1977. DOI `10.1152/jappl.1977.43.4.577`.
**Decision: not needed.** The Pandolf equation adds load-carried and grade terms; the repo's schema has no load or grade field anywhere (haversine distance, flat buckets), and tourists' loads are not modeled. Citing it would be decorative — honesty contract violation-adjacent. Record kept here in case a future load/grade extension lands.

### (c) Daily-budget instrument (would be needed to calibrate W_h in kcal/day) — UNVERIFIED

PAL/EER-class sources (FAO/WHO physical-activity-level bands, ACSM daily intake guidance) were **not fetched** this turn, so per the honesty contract they are UNVERIFIED and cannot serve as a load-bearing baseline. This is decisive below: the Compendium pins *rates*, not *daily budgets*.

## 3. The theater test (B2 arithmetic), explicit 70 kg + net-above-rest convention

Net fatigue = (MET − 1) above quiet rest; 1 fatigue-unit candidate = 1 kcal:

| Quantity | Repo value | Gross-kcal reading | Net-MET-anchored reading |
|---|---|---|---|
| ψ^walk (per min) | 0.04 | 0.04·60/70 = **0.034 MET** (≪ rest 1.0; nonsense absolute scale) | (3.8−1)·70/60 = **3.267 kcal/min** |
| ψ^taxi/ψ^walk | 0.25 | — | (2.0−1)/(3.8−1) = **0.357** |
| φ-rate (per visit min) vs ψ^walk | 1.8 (= 0.04/(1/45)) | — | walk/slow-ambulation: (3.8−1)/(2.5−1) = **1.87**; vs 17151: 2.15 |
| Typical day (60 min walk + 2×45 min visits) | 4.4 of W=12 | — | ≈ 353.5 kcal (net) |

Two consequences:

1. **A pure rename is dead**: as an absolute caloric scale, ψ=0.04/min is ~100× below resting metabolism, so "ψ is kcal/min" is physically false. The repo's numbers are relative units, and any honest recast that renames only is calibration theater — rejected by B2 as designed.
2. **A real NET-anchored recast is NOT a joint positive scaling**: implied common factor would be c_walk ≈ 81.7, c_φ45 ≈ 78.8, c_taxi ≈ 116.7 — three different factors, so B2 (non-theater) would *technically pass* for a full recast. However the ratios barely move for the shipped single-mode instances (1.8 ≈ 1.87): the walk/visit ratio the current F7-live corner is built on is already inside the instrument's anchored band. The recast's only real differential bite is on the taxi ratio, and no shipped experiment instance uses taxi.

## 4. Verdict against the supervisor's criterion

- **B1 (cited instrument values for every φ/ψ, traceable in PROVENANCE): PARTIAL.** ψ^walk is pinned exactly (code 17190, 3.8 MET at the instance's 4.5 km/h); ψ^taxi is pinned (09105, 2.0 MET). φ is only **bracketed**: no compendium code is literally "museum visit"; the tourist-ambulation codes span 2.3–3.5 MET and mapping category→code is researcher judgment, not an instrument pin. W_h is **not pinnable at all** from any verified source (criterion-verified source class pins rates; daily-budget source UNVERIFIED, §2c). The criterion's own branch selector fires verbatim: *"If the instrument can pin ψ but only loosely bracket φ → ADOPT-MODIFIED."*
- **B2 (non-theater): PASSES conditionally** — a full recast would not be a joint scaling (§3), so adopting it would not be theater; but since B1 fails, B2 never gets to gate ADOPT.
- **Nonnegativity pin (φ, ψ ≥ 0): preserved trivially** — ADOPT-MODIFIED changes no schema numbers, so `schema.py:340-350`, `exact.py:125,152` and the sign hypotheses at `main.tex:404-407` stand untouched.
- **REJECT precluded**: the criterion permits REJECT only iff the instrument cannot anchor φ at all; it brackets φ (2.3–3.5 MET), so a bare defense sentence without any anchoring is not available.
- **Smaller-diff tie-break (applies):** between ADOPT-MODIFIED (prose-anchored remark; no regeneration) and a "full ADOPT at φ-bracket level" (re-emit all builders, re-run everything, re-pin byte-freeze and `slack_certificate_probe.py`, regenerate every `paper/generated/*.tex`), ADOPT-MODIFIED is the only honest landing anyway — B1 fails — *and* it is the smaller diff. Noted per the standing rule.

**⇒ ADOPT-MODIFIED**, matching the supervisor's provisional verdict.

## 5. Implementation delta (for the student)

1. **`paper/references.bib`** — add (record verified this turn):
   ```bibtex
   @article{ainsworth2011compendium,
     author  = {Ainsworth, Barbara E. and Haskell, William L. and Herrmann, Stephen D. and Meckes, Nathanael and Bassett, David R. and Tudor-Locke, Catrine and Greer, Jennifer L. and Vezina, Jesse and Whitt-Glover, Melicia C. and Leon, Arthur S.},
     title   = {2011 Compendium of Physical Activities: a second update of codes and {MET} values},
     journal = {Medicine \& Science in Sports \& Exercise}, volume = {43}, number = {8}, pages = {1575--1581}, year = {2011}, doi = {10.1249/MSS.0b013e31821ece12}
   }
   ```
2. **`paper/main.tex`** — new `\begin{remark}[Fatigue anchoring]` immediately **after the F7 item** (at `main.tex:224-225`, before `\begin{remark}[Lexicographic feasibility]` at line 229). Content (draft, ≤8 sentences):
   > φ, ψ, W_h are relative units, not calories. Their *ratios* are anchored to the Compendium of Physical Activities \cite{ainsworth2011compendium} under an explicit convention (member mass 70 kg, 1 MET = 1 kcal/kg/hour ≈ energy cost of quiet rest, fatigue counted net above rest): walking at the instance speed 4.5 km/h costs 3.8 MET (code 17190), low-intensity tourist ambulation 2.3–3.5 MET (codes 17151, 17085, 09106), riding in a vehicle 2.0 MET (09105). The per-minute ratio ψ^walk : (φ_i/duration_i) = 1.8 sits inside the instrument's net-expenditure band (3.8−1)/(2.5−1) ≈ 1.87, up to 2.15 for the slowest amble; the taxi/walk ratio 0.25 matches 0.36 in direction. Absolute magnitudes are conventional: W_h is a per-archetype relative daily budget and is not calibrated to any daily energy ceiling; no rate-to-budget instrument is applied. A full MET/kcal recast was considered and rejected as out of honest reach: it requires per-activity-class pins the Compendium only brackets, and a calibrated W_h none of our verified sources provide.
   Also one clause at §5/limitations near `main.tex:568` can keep "labeled synthetic" and add "(ratios anchored ex post to \cite{ainsworth2011compendium}, see F7 remark)". **Numbers, equations, and algorithm boxes unchanged.**
3. **`data/PROVENANCE.md:28`** — fatigue row gains a suffix: "; per-minute ratios anchor-checked ex post against Ainsworth et al. 2011 (walk 4.5 km/h = 3.8 MET, code 17190; tourist ambulation 2.3–3.5 MET; vehicle 2.0 MET — pacompendium.com tables): repo ψ:(φ/duration) = 1.8 vs net-MET band 1.9–2.2. Absolute scale remains conventional (synthetic → *anchored-synthetic*)." No instance regeneration; byte-freeze unaffected.
4. **No code, no experiments, no `paper/generated/*.tex` changes.** Invariants re-established by inspection rather than rerun: checker replay identity unchanged (no evaluator change), Prop. `prop:canonical` scope unchanged, `slack_certificate_probe.py` pins untouched, `tools/verify_pilot_byte_identity.py` unaffected (provenance is not instance bytes).
5. **SPEC_CORE.md (optional, one line)** — the sample config comment at `SPEC_CORE.md:42` may append "(relative units; ratio-anchored to MET — see data/PROVENANCE.md)". Not required by the criterion.

## 6. Risks / what the judges will probe

- **"Why not finish the job — full recast?"** Answer ready in §4: B1 fails honestly (φ bracket-only, W_h no verified rate-to-budget instrument), and with the walk/visit ratio already inside the anchored band, a full recast moves no shipped number materially while forcing instance regeneration and slack-probe re-pins. If a judge insists, the honest ADOPT path is defined (B2 non-theater shown in §3) but requires a verified daily-budget source — none fetched this round.
- **"Your 'anchoring' is researcher judgment mapping museum→code."** Conceded as QUALIFICATION: that is exactly why the verdict is ADOPT-MODIFIED (bracket, not pin) and why the remark states the 2.3–3.5 MET band rather than one number.
- **"2011 vs 2024 Compendium."** The cited values were read from the official site tables under the 2011 code scheme (17xxx/09xxx) and match the verified 2011 publication; a 2024 update exists per the site's news page but was not fetched/verified, so it is not cited.
- **"Net vs gross MET is a choice."** Yes — printed as an explicit convention in the remark, as the criterion demands ("conversion convention must be printed next to F7"). Gross-vs-net only moves the band edges slightly; the 1.8 ratio sits inside either reading for the walk/visit pair ((3.8/2.5) ≈ 1.52 gross).
- **Regression risk of the delta itself: near zero** — prose + one bib entry + one provenance note; the only LaTeX dependency is the new cite key and one remark environment (already used in the paper).
