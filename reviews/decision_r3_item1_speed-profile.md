# Decision record — ITEM 1 (speed-profile) — MAJOR-1 of Round 3

**Artifact under review:** commit `42fc644` ("supervisor R3 rationale review: six MAJOR items...").
**Supervisor finding:** `reviews/supervisor_round3.md`, §MAJOR-1 — *"Speed profile v(u): grounded rush-hour model or ungrounded synthetic factor?"*
**Decision criterion (supervisor's):** ADOPT-AS-IS requires **both** (A1) a citable source pinning bucket-factor *magnitudes* at the right ballpark **and** (A2) a factor≡1 sensitivity arm demonstrating claim robustness. A1 fails but model class cited → ADOPT-MODIFIED = outcome (b) (machinery kept, claims re-scoped, sensitivity arm mandatory).
**Research date:** this round. All quotes below were fetched/read this turn.

## 1. Researched facts with citations

### (a) Ichoua, Gendreau & Potvin 2003 (EJOR) — VERIFIED for model class and divisor *parameterization*; magnitudes are NOT at our ballpark

Bibliographic record verified via Crossref API for DOI `10.1016/S0377-2217(02)00147-9`:
author/title/venue/volume/pages match — *S. Ichoua, M. Gendreau, J.-Y. Potvin, "Vehicle dispatching with time-dependent travel times", European Journal of Operational Research 144(2): 379–396, 2003* (publisher Elsevier; Crossref `is-referenced-by-count: 567`).

Full text fetched (Wayback capture of the publiauthors' copy at `web.archive.org/web/20260618043056/https://www.iro.umontreal.ca/~potvin/soumia2.pdf` — 35-page PDF, EJOR typeset, `PII: S0377-2217(02)00147-9`). Direct quotes:

- **Model = step speed profile, FIFO-motivated:** "In our model, the travel speed vcT is a step function of the time of the day... Due to the travel speed changes, the travel time function proposed in this model satisfies the FIFO property." — exactly our construction: `v(u) = speed_m / factor(u mod 1440)` (`paper/main.tex:193-194`, `spip/schema.py:151-163`).
- **Speed *divisor* parameterization (same as our `factor`):** §5.1, p. 388: "the first and third periods stand for the morning and evening rush hours... For each scenario, **the travel speeds in the morning and evening rush hours were obtained by dividing the travel speeds in the middle of the day by a factor α. In scenarios 1, 2 and 3, α was set to 1.5, 2 and 4**."
- Crucially: those α are *benchmark-constructed* — "Entries of the travel speed matrix were adjusted to create three different types of scenarios" — i.e., Ichoua et al. ground the **form** (speed-divisor step profile) and the **magnitude range used in TDVRP benchmarks (1.5–4)**, but offer no *measured* calibration; and their envelope is **above** ours (our factors 1.0–1.25 would be their mildest-below-mild cell).

### (b) TomTom Traffic Index, Hanoi entry — UNVERIFIED this round

`https://www.tomtom.com/traffic-index/hanoi-traffic` and `/hanoi-traffic/` served TomTom's Storyblok **404 page** (`"full_slug":"traffic-index/404"`); `https://www.tomtom.com/traffic-index/` and `/traffic-index/ranking/?country=VN` render server-side but contain **no Hanoi numbers** (city data is fetched client-side from an API not retrievable via plain GET this turn). Per the honesty contract and this round's rule — *a citation you could not fetch is UNVERIFIED and cannot be the load-bearing baseline* — **TomTom Hanoi numbers are not usable as the A1 baseline now.** Two further structural caveats make TomTom a weak source for our instance even if fetched: (i) TomTom congestion levels are indexed to **motorized** free-flow speed; our pilot instance is `walk` at 4.5 km/h (`experiments/gen_small.py:96-98`, `data/PROVENANCE.md:29`) — pedestrian speed does not scale with car congestion, so a % congestion number cannot be applied to a walking divisor without an unstated transfer model; (ii) TomTom bucket is annual/city-aggregate, not the minute-resolution bucket table our schema wants. **No official Hanoi pedestrian-speed time-of-day instrument located.**

### (c) Repo-side state (read this turn)

- `data/PROVENANCE.md:29` — travel buckets row marked **"synthetic rush-hour speed-divisor profile (walk 4.5 km/h...)… distances = haversine over real coordinates"**; `tools/build_instances.py:26-30` — `BUCKETS = [[0,510,1.25],[510,570,1.0],[570,960,1.15],[960,1200,1.0],[1200,1440,1.05]]` with the comment "Synthetic rush-hour speed-divisor profile (documented synthetic)"; `experiments/gen_small.py:11-12` — same envelope 1.0–1.25 for the verification grid; `paper/main.tex:392-393` discloses "buckets with factors 1.0–1.25".
- Model class *is* cited: `paper/main.tex:169-172` cites `gendreau2015tdr` (verified present in `paper/references.bib:78-84`, DOI 10.1016/j.cor.2015.06.001) for departure-dependent travel.
- `paper/main.tex:565-573` already labels travel-bucket factors synthetic in the paper itself; no paper text currently *misclaims* grounding — the weakness is the absence of magnitude anchoring, not dishonesty.
- The exactness entanglement the supervisor notes is real: `paper/main.tex:392-395` conditions the canonical-class certificate hole on ψ>0 **and** time-dependent speeds.

## 2. Verdict

**ADOPT-MODIFIED (outcome (b)) — keep v(u), claims re-scoped, factor≡1 sensitivity arm mandatory.**

Subconditions:
- **A1 — FAIL.** No verified source pins magnitudes at our ballpark. Ichoua 2003 is verified and citable *for the construction and the divisor parameterization*, but its rush-hour divisors α ∈ {1.5, 2, 4} are (i) benchmark-synthetic themselves and (ii) 1.5–4×, i.e., **not** the 1.0–1.25 envelope; they come from a motorized-vehicle dispatch benchmark. TomTom Hanoi is UNVERIFIED (unfetchable page) and structurally inapplicable to a walking profile. Under the task rule, UNVERIFIED sources cannot carry A1.
- **A2 — pending (implementation spec in §3).**
- The exception condition does not trigger: the model class stays cited (`gendreau2015tdr`, paper `main.tex:169-172`; strengthen with Ichoua 2003, §3 below).
- REJECT (simplify-to-constant, outcome (c)) was also admissible under the criterion but is a **larger diff** (deletes machinery, re-issues Prop. `prop:canonical` and §4.4, deletes/retires `tools/slack_certificate_probe.py`, full grid regeneration) while (b) loses nothing the certificate claims: since factor≡1 *is* one of the two conditions under which the hole provably vanishes, outcome (b) is the smaller change that preserves the realism knob while discharging the referee attack. Smaller-diff rule → (b).

## 3. Implementation delta (spec for the student)

**New citations / text (paper):**
1. `paper/references.bib`: add `ichoua2003vehicle` — Ichoua S., Gendreau M., Potvin J.-Y., "Vehicle dispatching with time-dependent travel times", EJOR 144(2):379–396, 2003, doi:10.1016/S0377-2217(02)00147-9.
2. `paper/main.tex` §2 TD-travel paragraph (~line 169-172): extend one sentence — the FIFO speed-profile implemented is the Ichoua-style step speed profile (cite), noting benchmark speed divisors in that literature run α = 1.5–4 for *vehicular* rush hours while our walking pilot uses the milder disclosed-synthetic envelope 1.0–1.25. `data/PROVENANCE.md:29` row stays "synthetic" (honesty: class grounded, magnitudes not).
3. Limitations/§4.4: add the one-sentence qualification the supervisor demands — the 24/240 slack-certificate hole is **bucket-induced** (ψ>0 ∧ departure-dependence); under factor≡1 the canonical-class certificate is exact; see the new sensitivity arm.

**Sensitivity arm (A2) — code/experiments:**
4. `experiments/gen_small.py`: add an opt-in flat-bucket variant (e.g., `flat_buckets=True` → `BUCKETS_FLAT = [[0,1440,1.0]]`, id prefix `smallf_`) so the existing `small_`/`small2_` grid stays **byte-frozen** (pilot byte-identity gate `tools/verify_pilot_byte_identity.py` must keep passing).
5. `experiments/run_all.py`: new phase (e.g., `e5` "flat-bucket sensitivity") running the same solvers over the flat family, emitting `paper/generated/q_flat_*.tex` (auto-generated header convention at `run_all.py:613+`); W/L/T, μ/ν fairness means, K-diversity stats mirrored against the bucketed grid. Acceptance the supervisor set: the W/L/T and fairness signatures persist (same direction/ordering) under factor≡1.
6. Exact solver expectations on the flat family: the ψ>0-via-buckets hole must **close** — re-run the slack probe on flat instances; expected 0 failing triples (document in the run log; `tools/slack_certificate_probe.py` gains an input-family flag or a flat-family probe script, pinned lists stay for the bucketed grid).

**Invariants that must be re-established:**
- Checker replay bit-identity untouched (same `travel_min` code path; factor≡1 is data, not code).
- `spip/schema.py:151-155` full-day bucket coverage assertion must hold for `[[0,1440,1.0]]` (it does).
- Prop. `prop:canonical` scope statements (`main.tex:287-301`, scope-of-exactness paragraph ~392-404) gain/keep the factor≡1 branch consistent with the flat-arm evidence.
- All `paper/generated/*.tex` regenerated by `run_all.py aggregate` — no hand-patched numbers (honesty contract).
- No change to `tools/build_instances.py` BUCKETS and no re-derivation of `data/instances/*.json` (byte-frozen pilot).

## 4. Risks / what the judges will probe

- **"Why are your buckets milder than the literature's?"** — answer printed: benchmark α=1.5–4 is for *vehicles* at city scale; our pilot is walking at district scale (Hoàn Kiếm, ~1 km bbox) where congestion effects on foot speed are small; magnitudes stay labeled synthetic; robustness is arm-shown not argued.
- **"Did the flat arm kill any headline claim?"** — the arm must show signature persistence; if a table flips (e.g., W/L/T ordering changes), the paper must report that, not tune buckets. Pre-register this: all regenerate, no cherry-picking.
- **"Why no Hanoi measurement?"** — honest position: no public official minute-resolution pedestrian speed instrument for Hanoi was found (TomTom motorized and unfetchable-verified → excluded per citing rules); flagged as future work, not asserted.
- **Wayback-hosted Ichoua copy** is for verification only; the bib entry cites the canonical DOI/publisher record (verified via Crossref), not the mirror.
