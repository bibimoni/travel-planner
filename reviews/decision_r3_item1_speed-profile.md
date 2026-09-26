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
3. Limitations/§4.4: add the one-sentence qualification the supervisor demands — the 24/240 slack-certificate hole is **bucket-induced** (ψ>0 ∧ departure-dependence); under factor≡1 the canonical-class certificate is exact; see the new sensitivity arm. **Wording superseded by defense amendment A3 below (J1-Q4): the verbatim hole-conditions replacement sentence there is what lands in the `main.tex:392–397` region (it covers both F7 semantics readings).**

**Sensitivity arm (A2) — code/experiments:**
4. `experiments/gen_small.py`: add an opt-in flat-bucket variant (e.g., `flat_buckets=True` → `BUCKETS_FLAT = [[0,1440,1.0]]`, id prefix `smallf_`) so the existing `small_`/`small2_` grid stays **byte-frozen** (pilot byte-identity gate `tools/verify_pilot_byte_identity.py` must keep passing).
5. `experiments/run_all.py`: new phase (e.g., `e5` "flat-bucket sensitivity") running the same solvers over the flat family, emitting `paper/generated/q_flat_*.tex` (auto-generated header convention at `run_all.py:613+`); W/L/T, μ/ν fairness means, K-diversity stats mirrored against the bucketed grid. Acceptance the supervisor set: the W/L/T and fairness signatures persist (same direction/ordering) under factor≡1.
6. Exact solver expectations on the flat family: the ψ>0-via-buckets hole must **close** — ~~re-run the slack probe on flat instances; expected 0 failing triples~~ **SUPERSEDED by defense amendment A1/A2 below (J1-Q4): the flat-arm acceptance is closed by Prop. `prop:canonical`'s departure-independence clause, and the slack probe is dropped from the flat arm** (on flat buckets the correct UB ≡ 0 and the record's own slack-0 engineered corner would manufacture false flags). Pinned lists stay for the bucketed grid, re-derived per amendment A4 (J1-Q2).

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

## R3 defense amendments (applied at 6d26363 round)

Folded in from `reviews/defense_r3decisions_answers_judge1.md` (J1-Q4, J1-Q2 — both CONCESSION / REVISION REQUIRED). Blocks below are verbatim from the answers file; implementation happens in the post-defense window, this section is the binding spec.

### A1 (J1-Q4): flat-arm acceptance re-routed from the probe to Prop. `prop:canonical`

Supersedes §3 item 6's "re-run the slack probe on flat instances; expected 0 failing triples". Verbatim replacement:

> The flat-arm acceptance criterion is: canonical-class exactness on the flat family follows *from Prop. `prop:canonical`'s departure-independence clause* (`main.tex:289–292` — F7 dominance extends verbatim "whenever travel durations are departure-independent"). Under the shipped running-peak semantics the closure proof is one line: **with all bucket factors ≡ 1, every leg duration is a timing-independent constant, so every increment of the F7 prefix ledger — and hence the entire ledger sequence and its running peak — is independent of departure times; the canonical and any delayed schedule of the same visit order have identical ledgers, and day-level dominance follows.** (Under the old day-total semantics the same sentence holds by sums.) No probe is part of this argument.

Why the old acceptance was falsified (J1-Q4 verified finding, recorded so the trail shows the reason, not just the replacement): on the flat family the delay-sheddable fraction of every arc is exactly 0, so the *correct* UB is 0 — and this record's own engineered F7-live corner (item 2 rev2 §2.5, load ≈ 1.13/1.33) produces optima whose peak slack is exactly 0, which a UB = 0 probe then "flags" (slack ≤ UB) — a manufactured false flag, not a theorem consequence. Neither the old nor the unmodified probe run implies "0 failing triples" from any theorem.

### A2 (J1-Q4): slack probe scoped — dropped from the flat arm, bucketed-only

Verbatim:

> The slack probe is *dropped from the flat arm* (rationale above: on flat buckets UB ≡ 0 and engineered slack-0 optima would manufacture false flags; the probe measures slack against a delay-recovery bound that is degenerate by construction on that family). It stays in force for the bucketed grid only, with the span-parameterized UB of A4 (`span_max` read from the instance; flat instances yield UB ≡ 0 and the probe is vacuous-consistent if run, but it is not run as an acceptance instrument). This also resolves the apparent tension with Judge 3's Q5 pre-registration point about "0 flat-family failures": that failure-rule survives rephrased as *any flat-family exact/heuristic gap not explained by the proposition's day-level dominance*, no probe required; the student records both statements' reconciliation in the record.

(The reconciliation sentence J3's rule maps to: item 1's flat-arm pre-registration keeps its W/L/T, fairness-sign and diversity-ordering criteria; the "0 failing triples" certificate-closure criterion is the one rephrased to the proposition-level statement above.)

### A3 (J1-Q4): hole-conditions sentence — verbatim replacement for the `main.tex:392–397` region

> "The departure-independence hole above has, historically, two readings under the two F7 semantics this paper ships: under the former day-total ledger a delayed schedule could shed bucketed travel minutes anywhere in the day and thereby lower the aggregate; under the current running-peak ledger a delayed schedule can shed only the travel minutes inside the peak-attaining prefix (item 2 rev2 defense amendment, J1-Q2 bound), so the hole is *narrower* but identical in mechanism — travel fatigue that depends on departure times. In both readings the hole closes exactly when travel durations are departure-independent (Prop. `prop:canonical`); the certified grid's 24/240 count is reported under the shipped peak semantics."

### A4 (J1-Q2): slack-certificate probe re-derived under peak semantics (bucketed grid only)

The pre-recast probe formulas (`ub = fpm·0.25·travel` at `tools/slack_certificate_probe.py:61`; day-total `fat`/`slack` at :66–68) are day-total mathematics and certify nothing under the shipped running-peak semantics; "re-pin the list" from stale formulas was conceded as not a re-derivation. Verbatim replacement spec (lands in record §5/§7.6 of the item-2 rev2 record and in the probe rewrite; mirrored here because this record's §3.6/§4 story cites the probe):

Definitions: for day d and member h with limit W_h, let Π_h = running peak of the canonical schedule's F7 ledger (per the mandated increment order of item-2-rev2 amendment B1), so **peak slack is s_h = W_h − Π_h**. The probe's one-sided question stays the same in kind — *can a delayed schedule shed enough travel fatigue to beat the canonical peak?* — but the recoverable budget is now per-prefix: a delay can only shed bucketed travel minutes that occur *at or after* the position of the peak-attaining prefix; post-peak recovery is never credited, which makes the bound valid for signed φ automatically.

Upper bound (re-derived):

> **UB_h = ψ_h · (span_max − 1) · max over peak-attaining prefixes P of (Σ canonical arc minutes of legs *inside* P)**, where `span_max` is the instance's observed maximal bucket factor (`span_max = 1.25` on the shipped grid; parameterized, not hard-coded — the 0.25 constant at :61 is exactly `span_max − 1` specialized, and the rewrite takes it from the instance, so vacuity on flat buckets falls out: `span_max = 1.0 ⇒ UB ≡ 0`).

Validity argument (verbatim): a departing-later schedule gains, per leg ℓ, at most `ψ_h·(span_max − 1)·t_ℓ` of sheddable fatigue. The canonical peak Π_h is attained at the end of some prefix P; any leg after P enters the ledger only after the peak and cannot reduce it; any meal/recovery stop after P likewise cannot lower Π_h (recovery reduces the *current* ledger at its own position, not the recorded maximum). Hence every delayed schedule sharing the canonical visit order has peak ≥ Π_h − UB_h; taking the max over peak-attaining prefixes covers ties. **Certificate conclusion (re-verdict-corrected per `defense_r3decisions_reverdict_judge1.md` blocker — the original sentence "s_h > UB_h ⇒ no delayed schedule has strictly smaller peak" was unsound: peak reduction is bounded by UB_h regardless of s_h):** delaying can reduce the running peak by at most UB_h, on the legs inside the peak-attaining prefix alone, and signed-φ recovery after the peak is never credited. The certificate is therefore **margin-robustness**: any F7 verdict margin — an excluded rival's violation depth, or the optimum's slack against W_h — that exceeds UB_h cannot be closed by departure-time choice; a cell is **decided** when s_h > UB_h (the canonical margin outruns the maximum achievable peak reduction) and **undecided** otherwise (standing one-sided convention retained; the probe never asserts inexactness).

Pin discipline (verbatim): the probe gains a `--write-pins` mode; the committed pinned-undecided list must be byte-identical to a `--write-pins` output, and a regression test reruns the probe and asserts equality with the committed pins (hand-edited pins ⇒ test failure). Post-rewrite expectations: on the shipped bucketed grid the re-derived UB is *tighter* on days whose peak prefix excludes late-day legs, so the pinned undecided set is a subset-or-equal of the day-total one computed instance-by-instance; on the `smallf_*` flat family UB ≡ 0 and the probe is vacuous-consistent (0 failing triples is then implied by arithmetic, not asserted — and the flat arm additionally does not need the probe at all, per A2). The `small2_*` family pins gain the explicit assertion `d2_fails == []` under the new formulas, one line per family pin.

**Amendments applied: 4 (A1–A4), both from J1 lanes Q4 and Q2 as scoped. J3-Q5's flat-arm pre-registration spec (`experiments/PREREGISTRATION_r3_flat-arm.md`) stands as answered in `defense_r3decisions_answers_judge3.md` and is consistent with A1/A2; not re-folded here (out of this amendment round's scope).**
