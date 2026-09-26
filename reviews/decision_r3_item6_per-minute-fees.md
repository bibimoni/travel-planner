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

Additional consumer check (item iv of the supervisor's correction — "plan/report consumers if `fee_eff` semantics appear anywhere in generated text"): `grep -l fee paper/generated/*.tex` → **no matches**; `grep fee_eff tools/viz_server.py report/` → no matches. No generated-text or viz/report consumer exists. The seven surfaces above are complete.

## 2. Researched facts (verified this turn)

**F1 — Prop. `prop:canonical`'s money clause survives `fee × q_i` billing.** `paper/main.tex:287-291` states canonical dominance for F1–F6, F8; the proof sketch (`main.tex:295-301`, read in full) argues "F5/F6/F8 are schedule-independent given the visit set." The exactness scope statement (`main.tex:398-404`) assumes "money is route-independent (leaf recombination combines per-day cost minima)". Under `fee_kind = "per_minute"` with `fee_eff = fee × q_i × (N if per_person else 1)`, every factor (`fee`, `q_i = duration`, multiplier) is a fixed per-place attribute; combined with F1 visit-once, total fees are a pure function of the *visited set* — day assignment, sequence, and schedule cannot change them. Both the canonical-dominance clause and the route-independence scope sentence stand verbatim.

**F2 — dwell-time billing (arrive→depart incl. waiting) is the trap.** Billed on `dep_j − arrive_j`, F5 becomes schedule-dependent: waiting before a window opens (the canonical replay's `arrive < start` branch, `evaluate.py:165-173`) would add money. That voids the "F5 schedule-independent given the visit set" clause (breaking Prop. 1's cover of money) and the route-independence sentence at `main.tex:398-404` — exactly the MAJOR-4 exactness entanglement the supervisor warns against. Dwell billing is therefore out of scope for this item.

**F3 — the "waiting not billed" checker test is the right invariant, and it is well-posed.** Because both evaluator (`evaluate.py:137`) and checker (`checker.py:198-199`) price money from instance attributes only, a per-minute visit that arrives early and waits for its window must bill exactly `fee × q_i` — waiting never enters. The test should assert both (i) evaluator+checker agreement on a per-minute venue with a forced window wait, and (ii) money equals `fee × q_i × multiplier` exactly (a dwell-billing regression would inflate it). Existing precedent: `tests/test_smoke_lead.py:103` plants `objective.money += 1.0` to prove the checker recomputes money exactly, and `:134-140` pins a 76.0 hand-derived money fixture against the exact solver. The new test belongs in the same file/style.

**F4 — real-world grounding (VERIFIED, official source fetched this turn).** TNGo public bike share (operates in Hanoi — the dataset's city), official pricing section on `https://tngo.vn` (fetched HTTP 200; operator: vantaiso.com.vn). Quoted from the page: "Vé lượt 10.000 điểm TNGo/lượt — Thời lượng: 60 phút — Cước phí quá thời lượng: 3.000 điểm/15 phút" (classic bike, 60-min block then per-15-min overage); e-bike: "Vé 15 phút 10.000 VNĐ/vé", "Vé 30 phút 20.000 VNĐ/vé", "Vé 60 phút 35.000 VNĐ/vé", "Vé 3 giờ 60.000 VNĐ/vé". This grounds *both* halves of the claim: (a) time-metered venue pricing exists at official-source citable standard (per-15-min and per-block products), and (b) the `q_i`-billed approximation is honest — TNGo's fixed "Vé 30/60 phút" tickets bill the *booked* time block up front (pay for the block whether or not you return early), which is exactly `fee × q_i` semantics; the actual-usage overage ("cước phí quá thời lượng" on return time) is the dwell-time component we deliberately keep out of scope. Karaoke/boat-rental (TODO.md:70-71) remain illustrative — no official fetchable price page was verified for them.

**F5 — TODO phrasing check.** `paper/TODO.md:71-73` proposes `fee_eff = fee × duration_minutes (× N if per_person)` — already the q_i form; the supervisor's correction adds artifact surfaces, not a formula change.

## 3. Verdict: **ADOPT** (q_i-billed, `fee_kind: "per_minute"`, one grounded builder example)

Decision-criterion subconditions:

- **ADOPT condition — billing on `q_i`: PASSED.** The shipped form is `fee_eff = fee × q_i × (N if per_person else 1)` (TODO.md:71-73; TNGo fixed-block tickets corroborate the semantics, F4). The required one-sentence Prop.-1 preservation statement goes into F5 (implementation delta below).
- **ADOPT-MODIFIED condition — per-hour rounding: NOT TAKEN (smaller diff).** A `per_hour` = `ceil(q_i/60)` variant is admissible under the criterion but adds a second schema string, a ceil rule that must be stated in three prose surfaces, and a bit-identical ceil test in checker. `per_minute` alone covers the grounded example (TNGo's smallest billable block is 15 minutes = integer per-block minutes; the builder can price a venue as `fee_per_block × blocks` in per-minute units with no rounding rule at all). Two options both satisfy the criterion; per the smaller-diff rule we ship `per_minute` only and record `per_hour` as a one-line future extension. If it is ever added, the verdict for that delta is ADOPT-MODIFIED with a stated ceil rule tested bit-identically in checker.
- **REJECT condition — dwell-time billing: REJECTED by design** (F2). Any arrive→depart billing silently breaks Prop. 1's money argument and the exactness scope sentence; it belongs to item-4 dynamics territory (waiting/pickup dynamics), explicitly out of scope here. This rejection must be visible in the paper text (delta §4, item P2).

## 4. Implementation delta (files / symbols / invariants)

Code + artifact surfaces (one commit, or two: model+tests, then prose):

1. `spip/schema.py:331-333` — extend allowed tuple to `("per_person", "shared", "per_minute")`; update the `Place.fee_kind` comment at `schema.py:55`. Keep the existing `fee >= 0` pin (`schema.py:339-340` region) — the nonnegativity sign hypothesis is load-bearing for exact prunes and must not change form.
2. `spip/evaluate.py:137` — replace with multiplier logic: `mult = q_i if fee_kind == "per_minute" else 1` (q_i = `p.duration`, already a validated positive int for POIs), then `de.fees += p.fee * mult * (inst.n_members if p.fee_kind != "shared" else 1.0)`. Note the orthogonality subtlety: per_minute is a *billing basis*, per_person/shared is a *party multiplier* — decide and document whether "per_minute" implies per-person (TNGo tickets are per-person). Smallest consistent choice: `per_minute` bills per visit × N is wrong for venues — model it as per-minute-per-party? **Resolution for the implementer:** keep TODO's orthogonality: three kinds `per_person`, `shared`, `per_minute`, where `per_minute` = `fee × q_i × N` only if a fourth kind `per_minute_per_person` is ever wanted; otherwise define `per_minute` = `fee × q_i` per party (matches "rent the boat for an hour" party semantics). Pick per-party: matches the TNGo-block intuition at venue level and needs no fourth kind. State this in SPEC + paper.
   Update: to stay bit-identical with the checker, the convention chosen must be written once and mirrored — see invariant I1.
3. `spip/checker.py:198-199` — identical replay of the same rule from raw JSON (`p.get("duration")` for q_i, `p.get("fee_kind")`).
4. `tools/build_instances.py:143-153` — one grounded example venue: convert (or add) one leisure POI to a time-priced rental with `fee_kind: "per_minute"`, price derived from the TNGo official block rate (F4), e.g. 10.000 điểm/60-min block ≈ per-minute rate on the instance's money scale; record the conversion comment inline. Only if a *default pilot instance* adopts it do `paper/generated/*.tex` regenerate; if the example lands only in a test fixture / non-pilot builder path, existing generated numbers are untouched (supervisor's "cheapest outcome" — take it, but only if the paper's F5 write-up doesn't claim pilot instances exercise the new kind).
5. `tests/test_smoke_lead.py` — new test class or method pair:
   - build a minimal instance with a per-minute venue inside a window that forces waiting (arrive < start);
   - assert evaluator money == `fee × q_i` (× party rule chosen in 2) and checker exit 0 with the same recomputed money;
   - assert a planted mismatch (`objective.money += 1`, per the L103 pattern) is caught — guarding I1/I2.
6. No solver changes: `spip/exact.py` and heuristic stack are untouched — money stays a sum over the visit set; the pinned slack-certificate probe, prune-soundness test (`tests/test_smoke_lead.py:636-663` sign-hypothesis family), and route-independence evidence test (`:607`) all keep their expectations (verify by rerun).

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
