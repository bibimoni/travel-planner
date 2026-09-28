# Decision record — Round 3, ITEM 6: per-minute / per-hour (time-metered) fees

- **Item:** MAJOR-6 — time-metered fees (`per-minute-fees`)
- **Artifact:** commit `42fc644` (pinned; `git rev-parse HEAD` = `42fc64455fd675f186b3d8fe6ad7e9dd9f723536`, clean tree apart from untracked `report/xie24j.pdf`)
- **Review pointer:** `reviews/supervisor_round3.md`, section "MAJOR-6 — Time-metered fees (per-minute / per-hour): confirm or correct the TODO blast radius", plus rationale question 6.
- **Context docs:** `paper/TODO.md:67-78` ("Fee kind: per-minute / per-hour pricing"), supervisor provisional verdict: **ADOPT (q_i-billed, one builder example)**.

## 1. Blast-radius verification — supervisor-corrected list, confirmed line-by-line

The supervisor corrected TODO's blast radius (code-surface correct, artifact-surface incomplete). All seven surfaces were read at `42fc644` and match the stated line numbers:

| # | Surface | Stated | Verified content at 42fc644 |
|---|---------|--------|------------------------------|
| 1 | `spip/evaluate.py:137` | fee line | `de.fees += p.fee * (inst.n_members if p.fee_kind == "per_person" else 1.0)` — inside the visit loop, depends only on place attributes + visit membership, never on schedule timestamps. ✔ |
| 2 | `spip/checker.py:198-199` | replay | L198 `fee = float(p.get("fee", 0.0))`; L199 `money += fee * (inst.N if p.get("fee_kind", "per_person") == "per_person" else 1.0)` — recomputes from instance data; plan `arrive`/`dep` timestamps are never consulted for money. ✔ |
| 3 | `spip/schema.py:331-333` | allowed list | `fee_kind = str(praw.get("fee_kind", "per_person"))`; `if fee_kind not in ("per_person", "shared"): raise InstanceError`. Same strings reappear at `schema.py:55` (dataclass comment `"per_person" \| "shared"`) and `schema.py:357` (dataclass construction). ✔ |
| 4 | `paper/main.tex:219-221` | F5 formula | `f^{\mathrm{eff}}_i = f_i \cdot N \cdot \mathbb{1}[\rho_i=\text{per-person}] + f_i \cdot \mathbb{1}[\rho_i=\text{shared}]` inside the F5 money item. TODO omitted this surface; supervisor's correction is right. ✔ |
| 5 | `SPEC_CORE.md:155-157` | F5 money | `fee_eff = fee × N` if `per_person` else `fee`. Also the schema example at `SPEC_CORE.md:56-57` prints `"fee_kind": "per_person", // "per_person" (× N) or "shared" (× 1)` — a second SPEC surface TODO missed. ✔ |
| 6 | `data/PROVENANCE.md:26` | fees row | "numeric fees \| **synthetic** category base × jitter (85% of POIs pay); `fee_kind = per_person` iff fee > 0 \| builder". Must say which venue(s) become time-priced and from what source. ✔ |
| 7 | `tools/build_instances.py:143-153` | builder example | `FEE_BASE_K` (L55) per-category base, fee emitted at L143-146, entry `"fee_kind": "per_person" if fee > 0 else "shared"` at L153. ✔ |

Additional consumer check (item iv of the supervisor's correction — "plan/report consumers if `fee_eff` semantics appear anywhere in generated text"): `grep -l fee paper/generated/*.tex` → **no matches**; `grep fee_eff tools/viz_server.py report/` → no matches. No generated-text or viz/report consumer exists. ~~The seven surfaces above are complete.~~ **INCOMPLETE — extended at R3 defense (J1-Q9, NEW DEFECT): the exact enumerator hard-codes two-more fee sites (`spip/exact.py:105–106` and the assignment-level site `:222` with prune `:224`) that replay the same two-kind arithmetic; added as surface #8 by amendment A1 below.**

## 2. Researched facts (verified this turn)

**F1 — Prop. `prop:canonical`'s money clause survives `fee × q_i` billing.** `paper/main.tex:287-291` states canonical dominance for F1–F6, F8; the proof sketch (`main.tex:295-301`, read in full) argues "F5/F6/F8 are schedule-independent given the visit set." The exactness scope statement (`main.tex:398-404`) assumes "money is route-independent (leaf recombination combines per-day cost minima)". Under `fee_kind = "per_minute"` with `fee_eff = fee × q_i × (N if per_person else 1)`, every factor (`fee`, `q_i = duration`, multiplier) is a fixed per-place attribute; combined with F1 visit-once, total fees are a pure function of the *visited set* — day assignment, sequence, and schedule cannot change them. Both the canonical-dominance clause and the route-independence scope sentence stand verbatim.

**F2 — dwell-time billing (arrive→depart incl. waiting) is the trap.** Billed on `dep_j − arrive_j`, F5 becomes schedule-dependent: waiting before a window opens (the canonical replay's `arrive < start` branch, `evaluate.py:165-173`) would add money. That voids the "F5 schedule-independent given the visit set" clause (breaking Prop. 1's cover of money) and the route-independence sentence at `main.tex:398-404` — exactly the MAJOR-4 exactness entanglement the supervisor warns against. Dwell billing is therefore out of scope for this item.

**F3 — the "waiting not billed" checker test is the right invariant, and it is well-posed.** Because both evaluator (`evaluate.py:137`) and checker (`checker.py:198-199`) price money from instance attributes only, a per-minute visit that arrives early and waits for its window must bill exactly `fee × q_i` — waiting never enters. The test should assert both (i) evaluator+checker agreement on a per-minute venue with a forced window wait, and (ii) money equals `fee × q_i × multiplier` exactly (a dwell-billing regression would inflate it). Existing precedent: `tests/test_smoke_lead.py:103` plants `objective.money += 1.0` to prove the checker recomputes money exactly, and `:134-140` pins a 76.0 hand-derived money fixture against the exact solver. The new test belongs in the same file/style.

**F4 — real-world grounding (VERIFIED, official source fetched this turn).** TNGo public bike share (operates in Hanoi — the dataset's city), official pricing section on `https://tngo.vn` (fetched HTTP 200; operator: vantaiso.com.vn). Quoted from the page: "Vé lượt 10.000 điểm TNGo/lượt — Thời lượng: 60 phút — Cước phí quá thời lượng: 3.000 điểm/15 phút" (classic bike, 60-min block then per-15-min overage); e-bike: "Vé 15 phút 10.000 VNĐ/vé", "Vé 30 phút 20.000 VNĐ/vé", "Vé 60 phút 35.000 VNĐ/vé", "Vé 3 giờ 60.000 VNĐ/vé". This grounds *both* halves of the claim: (a) ~~time-metered venue pricing exists at official-source citable standard~~ **time-metered pricing is official practice in Hanoi *mobility services* (per-15-min and per-block products) — the venue-level `per_minute` fee is the analogous construction, NOT claimed evidenced by venue tariffs; claim narrowed at R3 defense (J3-Q8(i), amendment A2 below)** (per-15-min and per-block products), and (b) the `q_i`-billed approximation is honest — TNGo's fixed "Vé 30/60 phút" tickets bill the *booked* time block up front (pay for the block whether or not you return early), which is exactly `fee × q_i` semantics; the actual-usage overage ("cước phí quá thời lượng" on return time) is the dwell-time component we deliberately keep out of scope. Karaoke/boat-rental (TODO.md:70-71) remain illustrative — no official fetchable price page was verified for them.

**F5 — TODO phrasing check.** `paper/TODO.md:71-73` proposes `fee_eff = fee × duration_minutes (× N if per_person)` — already the q_i form; the supervisor's correction adds artifact surfaces, not a formula change.

## 3. Verdict: **ADOPT** (q_i-billed, `fee_kind: "per_minute"`, one grounded builder example)

Decision-criterion subconditions:

- **ADOPT condition — billing on `q_i`: PASSED.** The shipped form is `fee_eff = fee × q_i × (N if per_person else 1)` (TODO.md:71-73; TNGo fixed-block tickets corroborate the semantics, F4). The required one-sentence Prop.-1 preservation statement goes into F5 (implementation delta below).
- **ADOPT-MODIFIED condition — per-hour rounding: NOT TAKEN (smaller diff).** A `per_hour` = `ceil(q_i/60)` variant is admissible under the criterion but adds a second schema string, a ceil rule that must be stated in three prose surfaces, and a bit-identical ceil test in checker. `per_minute` alone covers the grounded example (TNGo's smallest billable block is 15 minutes = integer per-block minutes; the builder can price a venue as `fee_per_block × blocks` in per-minute units with no rounding rule at all). Two options both satisfy the criterion; per the smaller-diff rule we ship `per_minute` only and record `per_hour` as a one-line future extension. If it is ever added, the verdict for that delta is ADOPT-MODIFIED with a stated ceil rule tested bit-identically in checker.
- **REJECT condition — dwell-time billing: REJECTED by design** (F2). Any arrive→depart billing silently breaks Prop. 1's money argument and the exactness scope sentence; it belongs to item-4 dynamics territory (waiting/pickup dynamics), explicitly out of scope here. This rejection must be visible in the paper text (delta §4, item P2).

## 4. Implementation delta (files / symbols / invariants)

Code + artifact surfaces (one commit, or two: model+tests, then prose):

1. `spip/schema.py:331-333` — extend allowed tuple to `("per_person", "shared", "per_minute")`; update the `Place.fee_kind` comment at `schema.py:55`. Keep the existing `fee >= 0` pin (`schema.py:339-340` region) — the nonnegativity sign hypothesis is load-bearing for exact prunes and must not change form.
2. `spip/evaluate.py:137` — replace with multiplier logic: `mult = q_i if fee_kind == "per_minute" else 1` (q_i = `p.duration`, already a validated positive int for POIs), then `de.fees += p.fee * mult * (inst.n_members if p.fee_kind != "shared" else 1.0)`. Note the orthogonality subtlety: per_minute is a *billing basis*, per_person/shared is a *party multiplier* — decide and document whether "per_minute" implies per-person (TNGo tickets are per-person). Smallest consistent choice: `per_minute` bills per visit × N is wrong for venues — model it as per-minute-per-party? **Resolution for the implementer:** keep TODO's orthogonality: three kinds `per_person`, `shared`, `per_minute`, where `per_minute` = `fee × q_i × N` only if a fourth kind `per_minute_per_person` is ever wanted; otherwise define `per_minute` = `fee × q_i` per party (matches "rent the boat for an hour" party semantics). Pick per-party: ~~matches the TNGo-block intuition at venue level~~ **justification replaced at R3 defense (J3-Q8(iii), amendment A3): the per-party convention is KEPT on smaller-diff grounds, but the anchor mismatch is stated in print — the cited mobility anchor bills *per rider* ("Vé lượt"), and that per-person convention is deliberately not carried over** and needs no fourth kind. State this in SPEC + paper.
   Update: to stay bit-identical with the checker, the convention chosen must be written once and mirrored — see invariant I1.
3. `spip/checker.py:198-199` — identical replay of the same rule from raw JSON (`p.get("duration")` for q_i, `p.get("fee_kind")`).
4. `tools/build_instances.py:143-153` — one grounded example venue: convert (or add) one leisure POI to a time-priced rental with `fee_kind: "per_minute"`, price derived from the TNGo official block rate (F4), ~~e.g. 10.000 điểm/60-min block ≈ per-minute rate on the instance's money scale~~ **— CORRECTED at R3 defense (J3-Q8(ii), amendment A2): the điểm→VNĐ conversion is forbidden (no official cash rate fetchable); the example is re-grounded on the VNĐ-denominated e-bike blocks: 35,000 VNĐ/60 min = 583.3 VNĐ·min⁻¹ per rider ⇒ fee = 0.58 per minute on the `FEE_BASE_K` kVND scale**; record the conversion comment inline. Only if a *default pilot instance* adopts it do `paper/generated/*.tex` regenerate; if the example lands only in a test fixture / non-pilot builder path, existing generated numbers are untouched (supervisor's "cheapest outcome" — take it, but only if the paper's F5 write-up doesn't claim pilot instances exercise the new kind).
5. `tests/test_smoke_lead.py` — new test class or method pair:
   - build a minimal instance with a per-minute venue inside a window that forces waiting (arrive < start);
   - assert evaluator money == `fee × q_i` (× party rule chosen in 2) and checker exit 0 with the same recomputed money;
   - assert a planted mismatch (`objective.money += 1`, per the L103 pattern) is caught — guarding I1/I2.
6. ~~No solver changes: `spip/exact.py` and heuristic stack are untouched~~ **PARTLY FALSIFIED at R3 defense (J1-Q9): `spip/exact.py` hard-codes the two-kind fee arithmetic at `:105–106` and `:222/:224` and MUST gain the `_fee_of` helper (option (i)), per amendment A1 below — under-billing there prunes *less*, so no test screams and a mis-certified optimum is possible once a `per_minute` venue enters exact scope. The heuristic stack stays untouched** — money stays a sum over the visit set; the pinned slack-certificate probe, prune-soundness test (`tests/test_smoke_lead.py:636-663` sign-hypothesis family), and route-independence evidence test (`:607`) all keep their expectations (verify by rerun).

Prose surfaces (same or follow-up commit, before handoff):

- **P1** `paper/main.tex:219-221` (F5): extend `f^{\mathrm{eff}}_i` with a third indicator `\mathbb{1}[\rho_i=\text{per-minute}]` multiplied by `q_i`, and append the one-sentence preservation claim the criterion requires: *"The per-minute kind bills the fixed service duration `q_i`, not realized dwell; fees therefore remain a function of the visited set alone, so the schedule-independence clause of Proposition `prop:canonical` and the money route-independence scope of §4.4 are unaffected."*
- **P2** Same F5 item (or first use): the referee-visible scoping sentence rejecting dwell billing: *"Billing realized dwell (arrival-to-departure, waiting included) would make F5 schedule-dependent and is excluded from the core model; it belongs to the waiting-dynamics extension territory."*
- **P3** `main.tex:185` attribute list (`q_i duration, f_i fee, ρ_i ∈ {...}`) — add `per-minute` to the ρ_i enumeration; check `main.tex:199` multiplier sentence.
- **P4** `SPEC_CORE.md:155-157` (F5) and `:56-57` (JSON example comment) — add the per_minute rule and the chosen party convention; SPEC_CORE §1 sign pins stay as-is.
- **P5** `data/PROVENANCE.md:26` — fees row gains: which venue/category is time-priced, priced from the TNGo official page (cite as official source per honesty contract), rest unchanged synthetic.
- **P6** `paper/references.bib` / provenance citation — TNGo official site entry (manual/misc with URL + accessed date), only if the written venue grounding is cited in main.tex; otherwise PROVENANCE-only per repo convention (viz_server.py's Grab fares precedent is code-comment-only — mirror whichever convention the student uses for item 4).

**Invariants to re-establish after implementation:**
- I1: checker replay bit-identity — committed plans re-verify exit 0; the planted-mismatch test (incl. per-minute venue) fails loud.
- I2: waiting-not-billed — per-minute visit with forced window wait bills exactly `fee × q_i`; a schedule with different waiting bills identically.
- I3: Prop. 1 money clause scope — no change needed to `main.tex:287-301` or `:398-404`; the P1 sentence makes the invariance explicit rather than resting on the existing "schedule-independent given the visit set" clause covering a longer ρ_i list.
- I4: pinned probe expectations unchanged — `tools/slack_certificate_probe.py` pinned list, regression suite green under the extended schema (schema extension is purely additive; old instances with two kinds decode identically).
- I5: no stale generated numbers — `paper/generated/*.tex` regenerated iff any pilot/default instance adopts `per_minute`; otherwise untouched and the paper claims the extension as write-up + tests only (honesty contract: do not claim measured exercise of the new kind).

## 5. Risks / what the judges will probe

- **"Is per-minute×party or per-minute×N?"** — judges will pin the orthogonality convention; it must be stated once (P4/P3) and implemented bit-identically (I1). Ambiguity here is the cheapest judge kill.
- **"TNGo bills overage on actual use — isn't your q_i model wrong?"** — answer is F4(b): the fixed-block product bills the booked block (q_i semantics); actual-use overage is the dwell component we explicitly exclude (P2 sentence). Have the quote ready.
- **"Why not per-hour too?"** — recorded as future extension (§3, smaller-diff justification); no rounding semantics shipped means no ceil-rule discrepancy to probe.
- **"Does the new kind weaken the exactness claims?"** — I3/P1: money remains visit-set-determined; route-independence sentence needs no re-issue. A judge diffing §4.4 against round 3 should find only the additive clarification sentence.
- **"Did any number move?"** — I5: if the example stays out of pilot instances, `paper/generated/*.tex` are byte-identical; handoff must state which.
- **Cross-item leak:** a judge may join this to MAJOR-4 (per-leg Grab fares carry per-minute moving-time charges — 442₫/min in the viz fold). Boundary: item-6 covers *POI venue fees*; per-minute *travel* charges are item-4 dynamics and billed on traversal time there, not here.

## R3 defense amendments (applied at 6d26363 round)

Folded in from `reviews/defense_r3decisions_answers_judge1.md` (J1-Q9 — CONCESSION / REVISION REQUIRED), `reviews/defense_r3decisions_answers_judge3.md` (J3-Q8, all three sub-points conceded + (iv) permanence), and `reviews/defense_r3decisions_answers_judge2.md` (J2-Q15 including a NEW DEFECT in `data/instances_index.csv`, J2-Q16 — both CONCESSION / REVISION REQUIRED). Blocks below are verbatim from the answers files; implementation happens in the post-defense window, this section is the binding spec.

### A1 (J1-Q9): surface #8 — two hard-coded fee sites in the exact enumerator (`exact.py:105–106`, `:222/:224`)

Verified at defense: `spip/exact.py:105–106` computes `fees = sum(fee * (n_members if fee_kind == "per_person" else 1.0) for i in S)` and the assignment-level site at `:222` (with prune at `:224`) repeats the same two-kind arithmetic — so the record's "No solver changes: `spip/exact.py`" was false as a repo reading (struck inline at §4.6): the moment a `per_minute` venue enters an exact-scope instance, the enumerator's internal money under-bills (q_i ≥ 1 minute), the budget comparison passes plans the shared evaluator bills higher, and the returned certified optimum can be one the checker rejects — and the prunes stay safe because under-billing prunes *less*, so no test screams. Conceded.

Fix choice (verbatim): **option (i), the 3-line class change** — *"(option (ii), a driver-level rejection guard, is the recorded fallback and shares the test pattern with the Q7 mode guard; rejected as primary because per-minute venues on the *small* grid are exactly where an exact certificate of the new fee kind is worth having)."* Verbatim replacement for both `exact.py` sites:

```python
def _fee_of(p, n_members):
    if p.fee_kind == "per_person":
        return p.fee * n_members
    if p.fee_kind == "per_minute":
        return p.fee * p.service_min * n_members   # q_i billed per party member rule
    return p.fee                                    # "shared"
```

Party-multiplier clause (verbatim from J1-Q9): *"(i.e., `per_minute` bills fee × q_i with the same party multiplier rule the evaluator uses — `evaluate.py:137` — applied at :105–107 and at :222/:224 identically). The party-vs-per-person multiplier must match the item-6 record's chosen per-party semantics (`fee × q_i` once per party, per Judge 3's Q8(iii) correction — if that per-party ruling stands, the `per_minute` branch drops the `× n_members`; the student lands whichever multiplier the cross-judge reconciliation fixes, and this function is the single place both exact sites call, so the reconciliation is a one-line diff either way)."* **Cross-judge resolution recorded:** the per-party ruling stands (amendment A3 / Q8(iii) resolution), so the shipped `per_minute` branch is `p.fee * p.service_min` — a one-line diff inside this single helper.

Test pins (verbatim spec):

> (a) Extend the modeled-fee test family: one small instance with a `per_minute` venue (fee f, service q_i, N members); assert the exact solver's internal money, the evaluator's F5 money, and the checker's replayed money are three-way bit-identical, including on a case where the per-minute billing is exactly what pushes money over G (the budget-boundary case the current code would mis-certify). (b) The standing honesty note lands in the record verbatim: *"'exact-untouched' claims must be repo-verified before being asserted in decision records — the item-6 record asserted one that was falsified by a two-line read of `exact.py:105–106`."*

### A2 (J3-Q8(i),(ii),(iv)): claim narrowed; điểm conversion FORBIDDEN; e-bike re-grounding; permanence anchor

Claim narrowing — verbatim paper F5 remark sentence replacing any venues-level overclaim (struck inline at §2 F4(a)):

> "Time-metered pricing is official practice in Hanoi mobility services: the TNGo public-bike tariff (retrieved 2026-09-26) sells fixed-duration blocks (15/30/60 min; 3 h) plus per-15-minute overage. Our `per_minute` venue fee is the analogous construction for attractions; it is not claimed to be evidenced by venue tariffs."

Conversion rule — **do not convert điểm at all** (the fetched material carries no official điểm↔VNĐ cash rate; the record's "10.000 điểm/60-min block ≈ per-minute rate" builder sketch was a silent currency misstatement, struck inline at §4.4). The builder example is re-grounded on the VNĐ-denominated e-bike blocks (arithmetic recomputed at defense: 10,000/15 = 666.7; 20,000/30 = 666.7; 35,000/60 = 583.3; 60,000/180 = 333.3 VNĐ·min⁻¹ per rider). Builder comment (verbatim to land):

> `TNGo e-bike official block: 35,000 VNĐ / 60 min = 583.3 VNĐ/min per rider (tngo.vn, 2026-09-26); on the instance money scale (kVND, FEE_BASE_K units) ⇒ fee = 0.58 per minute. The classic-bike "điểm TNGo" tariff (10,000 điểm/60 min) is NOT used for pricing: no official điểm↔VNĐ cash rate was fetchable.`

Permanence anchor (verbatim spec; probed at defense — `archive.org/wayback/available?url=tngo.vn&timestamp=20241008` → capture `20241009093915`, HTTP 200):

> record this capture in PROVENANCE as the structural anchor AND freeze the four quoted tariff lines ("Vé lượt 10.000 điểm TNGo/lượt — Thời lượng 60 phút — Cước phí quá thời lượng 3.000 điểm/15 phút"; the three e-bike blocks) into `data/external/tngo_vn_tariff_2026-09-26.txt` — whether the SPA-era capture body carries the fragments verbatim is to be confirmed at implementation time; if it does not, the freeze file governs exactly as in Q1/Q6 (that is the freeze's purpose, not a workaround).

### A3 (J3-Q8(iii)): per-party multiplier convention KEPT — named resolution

The Q8(iii) cross-judge resolution, named in one line: **`per_minute` bills `fee × q_i` once *per party*; the per-person (`× N`) alternative is recorded as admissible and rejected on smaller-diff grounds** — this is the multiplier A1's `_fee_of` ships with (its `per_minute` branch carries no `× n_members`). Verbatim justification to state in the same remark (the record's "matches the TNGo-block intuition" sentence was replaced inline at §4.2 because the anchor contradicts it — the fetched anchor sells per-rider tickets):

> "`per_minute` bills `fee × q_i` once per party (a venue rents the unit to the party as a whole, as with a boat or karaoke room); the cited mobility anchor bills per rider, and that per-person convention is deliberately *not* carried over, because the modeled object is a venue booking, not a transit ticket."

> (Re-scoping the exemplar to per-person (`× N`) is the admissible alternative; rejected on smaller-diff grounds, recorded, not hidden.)

### A4 (J2-Q15): regeneration-burden enumeration — verbatim ledger, ordering rule, byte-stability evidence

The full ledger spec (every moving artifact → generating command → evidence; executed as the ordered migration commits recorded in the update (the separate ledger file was never written; the commit log is the ledger), executed in one ordered migration commit):

| artifact | generating command | moves because |
|---|---|---|
| `data/instances/*.json` (pilot; byte change) | `tools/build_instances.py` (recast constants + `recovers` flags) | item 2 (and item 6 iff a default pilot adopts `per_minute`) |
| `tools/verify_pilot_byte_identity.py` pin | re-pin mode of the gate, same commit | pilot bytes changed |
| `experiments/small_instances*/` + gen flat `smallf_*` | `experiments/gen_small.py` (ψ→2.8, φ→dur×1.3, W→750; `flat_buckets` flag) | items 1, 2 |
| `paper/generated/data_overview.tex` | `run_all.py aggregate` | instance stats move |
| `paper/generated/q1_exact.tex` | `run_all.py e1` | **Q16 envelope re-run** |
| `paper/generated/q2_scaling.tex` | `run_all.py e2` | new budgets/ψ; **see new defect below** |
| `paper/generated/q3_fairness.tex`, `q4_diversity.tex` | `run_all.py e3/e4` | feasibility lattice moved |
| `tools/slack_certificate_probe.py` pins (48 triples / 24 instances / −0.6899 h at small_n10_d1_p2_s13 — pinned in its docstring :10-19 and EXPECTED list :36-44 at `3811fd7`) | `--write-pins` mode (new) + regression test asserting committed pins == probe output | corner magnitudes move (rev2 §6) |
| prose numbers: `main.tex:393` (`ψ^walk = 0.04`), named-instance qualifier `main.tex:408-412` | rewritten **from** regenerated tables, same commit (never hand-carried) | unit/magnitude retirement |
| new arms: `paper/generated/q_flat_*.tex` (item 1), `q_energy_band_*.tex` (Q3 arm), `q_modes_*.tex` incl. companion-gap and w_c-sensitivity (item 4), multi-base cells in heuristic tables (item 5) | `run_all.py` phases e6/band/modes/multibase | new evidence |
| ledger content lives in the migration commit chain + `experiments/out/` artifacts (no separate file) | hand-written index of the above | comparability |

Ordering collision rule (verbatim; item 6's row directly named):

> item 6's re-pin of pilot bytes collides with item 2's ij iff any default pilot instance adopts `per_minute`; if both touch the same instance bytes, **one migration commit** regenerates both and its message names both items; two separate consecutive re-pin commits without an explicit "intermediate state is not a paper artifact" note are forbidden (else the trail has an untraceable intermediate state, per the judge).

Byte-stability evidence demanded with the regenerated numbers (all committed, verbatim):

> (i) rerun-twice log: after the migration commit, `run_all.py e1 e2` executed twice fresh, `diff -r` of the two output trees must be empty after stripping the declared timing fields (CSV `wall_s`; solution-JSON `metadata.timestamp_utc`, `metadata.wall_time_s`, `per_plan_stats[].wall_time_s` — the R1-Q2b exclusion list); the diff command and its empty output are committed as `experiments/out/regen_r3_bytestability.log`. (ii) `tools/verify_pilot_byte_identity.py` exit-0 transcript. (iii) `tools/slack_certificate_probe.py` assertion exit-0 transcript (both families: bucketed re-pin, flat 0-failure expectation). (iv) `git diff --stat paper/generated/` of the migration commit, showing exactly the intended tables moved (and, for content-identical regenerations — e.g., `q1_exact.tex` mode-fixed cells — the diff showing only the moved cells). (v) The Q1 degeneracy test transcript (which pins that legacy-family outputs are bit-identical modulo the reported peak field).

### A5 (J2-Q15, NEW DEFECT): `data/instances_index.csv` family desync blocks e2 reproduction at HEAD — verbatim finding + fix spec

Verbatim finding:

> `data/instances_index.csv` at `3811fd7` lists exactly four `pilot_hcmc_n1000_*` instances (verified: full file, 4 rows), while the committed `experiments/out/e2_pilot.csv` (384 rows) is over the twelve disjoint `pilot_hoankiem_n{20,40,60}_d{1,2}_p{2,4}` instances (verified by id-unique grep). `experiments/run_all.py:179-190` `_pilot_instances()` *prefers the index CSV whenever it exists* and filters to existing files — and all four hcmc JSONs exist on disk (`ls data/instances/`). **Consequence: rerunning phase e2 at HEAD targets the hcmc n=1000 family and cannot reproduce the committed e2 CSVs at all** — the committed e2 tables were produced against an index state that no longer exists (index last rewritten in commit `d906d9d`'s any-city pipeline rework). This is a reproducibility break *orthogonal to all six items*, discovered while auditing the regeneration burden; it must be repaired before any e2 regeneration, or the migration commit would compare regenerated hcmc numbers against committed hoankiem numbers and corrupt the trail.

Fix spec (verbatim; part of the migration commit):

> `data/instances_index.csv` is replaced by per-family manifests — `data/instances_index_e2_hoankiem.csv` enumerating the exact 12 reproduced ids — and `_pilot_instances()` gains a required family argument with no silent whole-index fallback; a regression test (`tests/test_smoke_lead.py::test_e2_family_manifest`) asserts the e2 driver resolves exactly the 12 committed ids. The e2 regeneration then runs against the manifest, and the hcmc family legitimately keeps its own index row set for its own (currently uncommitted) future experiments.

### A6 (J2-Q16): exact envelope under kcal magnitudes — verbatim re-run spec + honest complete/incomplete marking

Concession: the recast claims only that the n=10 corner load is preserved at 1.33; prune tightness at every other grid point moves with the φ/ψ composition, so no number in `q1_exact.tex`'s perm-node columns may be presumed stable. Verbatim amendment:

> (i) `run_all.py e1` re-run over the regenerated small grid; every per-cell mean perm-node count, assignments count, wall_s mean/max re-emitted into `paper/generated/q1_exact.tex` with the existing rounding convention (cell means rounded; ±1 rounding artifacts previously explained at R1-Q3 stay explained). (ii) Complete/incomplete marking per the existing convention (time-limit/`max_perm_nodes` exceeded ⇒ cell labeled incomplete, never averaged into complete-cell claims); **if any previously-complete cell flips to incomplete, §4.4's envelope sentence is re-scoped in the same commit** (verbatim rule: the envelope claim names only cells whose regenerated complete-flag is true). (iii) The ±exactly-2.0000 D=1/D=2 node-ratio regularity (R1-Q3 part-2) is re-tested: the day-shift symmetry argument survives the recast iff the regenerated small generator keeps windows/`day_start_abs`/buckets at exact +1440 shifts and budget constant per day — a one-line assertion in the regeneration gate (`assert` per-instance ratio ∈ {2.0000} where d1/d2 both complete). (iv) Item 5's multi-base cells: the record's own risk item (one measured `|B|=2, D≥3` wall time) is a demand on the same regeneration: the multi-base pilot variants include at least one `|B|=2, D≥3` cell whose measured `|B|^D` enumeration wall time is printed in the heuristic tables (labeled complete/incomplete by the same convention), no presumed bound.

(This amendment lands in this record because this record's §4.6 carried the falsified exact-untouched claim and the e1/e2 re-emission gates the honesty of its I5 check; the same re-run obligations bind items 1/2/5 through their own records' amendments and the shared migration commit of A4.)

**Amendments applied: 6 (A1–A6), from lanes J1-Q9 (A1), J3-Q8(i)/(ii)/(iv) (A2), J3-Q8(iii) (A3), J2-Q15 ledger (A4), J2-Q15 new defect (A5), J2-Q16 (A6). All CONCESSION / REVISION REQUIRED labels on the source questions; no REBUTTAL lane touched this record.**

### Post-re-verdict errata (from defense_r3decisions_reverdict_judge1.md, non-blocking)
- `_fee_of` sketch: schema field is `Place.duration` (schema.py:53), not `p.service_min` — rename at implementation; semantics (fee × q_i per party) unchanged.
- Q10 row 7 lands HERE (B4's pointer): negative `per_minute` fee must raise at load — behavior already standing via the kind-agnostic fee≥0 pin (schema.py:339-340); add the explicit test row. Also add the loader-pin coverage meta-row (every sign pin has a test).
