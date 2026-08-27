# Defense Round 1 — Judge 2 (algorithms / software / reproducibility): VERDICT

**Artifact under verdict:** student answers `reviews/defense_r1_answers.md` (commit `31b53f6`)
to my five questions (`reviews/defense_r1_judge2_questions.md`), production frozen at `0ce925b`.
**Independence note:** every load-bearing new claim in the answers was re-executed or recomputed
by me this round before assessment (fresh-process determinism probes, a scratch-copy one-line fix
at `/tmp/spipfix_check`, an independent E5 operator-usage probe, CSV cross-checks, provenance
identity checks). No production or review files other than this verdict were touched.

---

## Per-question assessment

### Q1 (hash-order nondeterminism, D1) — ANSWER ADEQUATE; fix verified; revision mandatory

The student confirmed the root cause exactly as diagnosed (`set` of string place-ids iterated in
the `V_h` accumulation under "objective components" in `spip/evaluate.py`) and reported a second
manifestation on the pilot alns row. My own 6-fresh-process probe on that same row corroborates
the defect class: I observed `L1` flipping `…452 ↔ …453` (the student's observed flip was in
`V.h4`; which sum trips depends on the seed draw — same root cause). **One-line fix independently
verified:** I copied the repo, applied `for pid in sorted(visited):`, and reproduced their
transcript — `exact small_n6_d1_p2_s1`, `alns pilot_n20_d1_p4 s10`, `alns smoke s42` each
byte-identical across fresh processes after stripping timing fields, and all three L1s equal the
committed CSV values exactly (`1.5098344775926549`, `0.7572745150096452`, `2.216666666666667`),
so their "no CSV shift on these rows" claim holds. The hardened-test transcript (pre-fix FAIL on
3/4 cases, post-fix PASS on 4/4) is consistent with everything I observed, including why the
committed `TestDeterminism` never trips.

**Required in revision (camera-ready blockers, all bounded):** commit the one-line fix + the
hardened multi-instance/multi-method determinism test; re-verify the grid at 1e-9 (expected: no
table changes — incumbent keys round to 1e-9, checker audits at 1e-6).

### Q2 (byte-reproducibility overclaim + transient audit artifacts, D2) — ANSWER ADEQUATE; revision mandatory

The field enumeration (CSV `wall_s`; JSON `timestamp_utc`, `metadata.wall_time_s`,
`per_plan_stats[].wall_time_s`) is exactly what my byte-diff found, and the admission that the
paper's "two timestamp fields" understates it is correct. Their corrected re-audit criterion
(≤1e-9 float equality + checker exit 0 rather than bit-identity) is the right standard given D1.
Their per-row re-audit transcripts are accurate: all quoted values for
`pilot_hoankiem_n20_d2_p2` alns seeds 18/29 (L1 `0.8924242951632493`, L2 `669.0040718047987`,
money `600.0`, travel `69.00407180479877`, μ `0.3614912386821771`) match the committed CSV
digit-for-digit, and both rows carry `check_ok=True`. (Both seeds are also identical to each
other in every objective column — consistent with the disclosed n20_d2_p2 saturation anomaly.)
One **transcript slip to correct**: the answer says "ν differs last-ULP (`…357` vs CSV `…583`)";
the committed CSV value for both seeds is `0.35018743713998357` (suffix `…357`). Their `…357`
*fresh* value is the committed one; the `…583` suffix does not occur. Cosmetic, but transcripts
in a defense must be exact — fix on revision. Concession stands: until the `--row` utility and
persisted per-row solution JSONs are committed, re-audit is a procedure, not a pushed button.

**Required in revision:** SPEC §8 and paper §6 enumerations of the four non-reproducible fields;
committed `--row` re-audit utility (or persisted audited JSONs); the transcript nit above.

### Q3 (checker trust boundary, D3) — ANSWER ADEQUATE; revision mandatory

Both forgeries re-executed by the student with the same outcomes I produced (triplicated plans
with metadata floor edited to 0.0 → exit 0; empty plans + `status: infeasible` on the feasible
smoke instance → exit 0). Their proposed design is the correct one: request-side pins
(`--expect-lambda-*`, `--expect-min-diversity`, `--expect-complete`) sourced from the experiment
manifest with metadata demoted to advisory; `complete`-gated infeasibility verdicts (exit 2 when
uncertified); two forgery regression tests; relative OBJ tolerance. Their trust-boundary framing
("the committed rows' λ match the driver, so this is parameter provenance, not data corruption")
is accurate — I verified the E3 CSV's recorded λ grid equals the driver's declared grid on all
360 rows.

**Required in revision:** the pin flags + SPEC §7 certification-semantics wording + the two
forgery tests + `complete`-gating. All are small, local checker/CLI changes.

### Q4 (E5 ablation evidence, D4) — (a) REBUTTAL ACCEPTED with caveats; (b),(c) concessions accepted; revision mandatory

**(a)** The student recovered the dropped operator statistics and reports worst-day destroy
firings of 302/284/306/304/353 per 2000-iteration run (14.2–17.6% share). **I independently
re-ran the probe** (E5 config, seeds 0–4): 301/285/306/303/358 firings, shares 15.1/14.2/
15.3/15.2/17.9%. The headline conclusion is confirmed — the operator is exercised on
~1/6 of all iterations, so neutrality is interpretable rather than vacuous. Caveat the answer
does not mention: their counts and mine differ by ±1–4 per seed even though the RNG is seeded —
a knife-edge SA-acceptance sensitivity to the same D1 ULP wobble propagating through
`augmented_score` comparisons. That is mild confirmatory evidence for D1's reach (and for fixing
it), not an error in their probe; the agreed conclusion is unaffected.
**(b)** Their paired numbers are exactly mine (mean +0.0011, SD 0.1793, min −0.357, max +0.360,
13/30 ablated wins, 5 ties), and the amended wording ("coin flip per seed with zero mean on the
tested cell") is the defensible statement.
**(c)** Off-grid (λ_D = 1 vs the paper grid's 0.5, on the ν-inert cell) is conceded; the scoped
amendment plus the promised λ_D = 0.5 arm and a ν-responsive cell (`n40_d2_p4`) in revision
closes it.

**Required in revision:** emit `used_destroy`/`weights_destroy` columns in `e5_operator.csv`;
amended E5 wording with the paired statistics; the two extra ablation arms (paper only needs the
scoped sentence for camera-ready; the arms may wait for the extended version).

### Q5 (hotel truncation, base selection, license, D5) — ANSWER ADEQUATE; revision mandatory

All three factual claims verified: raw holds 387 hotel elements / 367 named while the snapshot
stores 5 with header counter 367; the base is OSM **node 335641430** ("Khách Sạn Đức Thái",
21.0340035, 105.8471444), pinned identically (`base_335641430`) in all 12 pilot instances. Their
sensitivity analysis is correct and matches the hash design: synthetic fields derive from
`SHA256(osm_id|…)` and budgets are calibrated against base-dependent geometry, so a re-fetch that
reorders `hotels[]` can move the base and thereby every pilot budget — pinning the base osm_id in
PROVENANCE and sorting hotel order deterministically are exactly the minimal cures. The
top-level NOTICE concession is right-sized.

**Required in revision:** deterministic/disclosed hotel subset (or persist all 367), header and
PROVENANCE fixed to describe the file's content, base osm_id pinned, per-instance `meta.base`
truncation note, top-level ODbL NOTICE.

---

## What the answers change, and what they cannot change

- **Nothing reported in the tables/figures moves.** Every defect I raised is in the
  reproducibility/checker/provenance envelope, never in a committed result number: the D1 fix
  reproduces CSV values exactly on the probed rows (verified at `/tmp/spipfix_check`); Q2 asks
  for wording + tooling; Q3 tightens what a passing verdict certifies (and my CSV-vs-driver λ
  audit shows no committed row exploited the advisory channel); Q4 restates an honestly null
  ablation without moving its numbers; Q5 is disclosure hygiene. This is the decisive fact for
  the verdict: the evidence chain survives every concession.
- **The answers are disciplined about the defense rules** (production frozen): fixes are
  demonstrated in `/tmp` with transcripts I could and did replicate, and every promised revision
  is bounded and testable. Nothing in the answers overstates what was executed this round — the
  one exception is the `…583` ν-suffix transcript slip noted under Q2, and it does not touch a
  conclusion.
- **Interaction with other judges' items (my lane's view):** my D1/D2 slightly weaken the
  evidence value of claims supervisor rounds accepted ("bit-identical" repair validation,
  byte-reproducibility). Q1's fix + test closes that cleanly. Judge 3's concession #14 (checker
  F8 path crash on a `set.add` typo — `inc = {}` then `inc.add(...)`) is a latent crash in the
  checker on the first instance that carries `incompatible_with`; it is compatible with my D3
  finding (the checker's negative space is under-exercised) and both are cured by the same
  revision: forgery/negative-space fixtures, including F8-bearing instances. My verdict's blockers
  should be read as additive to Judges 1 and 3's revision lists, not substitutive.

## Blockers to camera-ready (Judge 2 lane; all mandatory, all small)

1. `sorted(visited)` (or instance-order) fix in `spip/evaluate.py` + hardened determinism test
   committed and shown passing; one full-grid re-verification at 1e-9 with a diff statement.
2. SPEC §8 / paper §6 enumerate the four non-reproducible timing fields; committed per-row
   `--row` re-audit utility or persisted per-row audited solution JSONs; repair the `…583`
   transcript slip in the answers' Q2(b).
3. Checker request-side pins (`--expect-*`), metadata demoted to advisory, `complete`-gated
   infeasibility verdict (exit 2 when uncertified), relative OBJ tolerance, and the two
   committed forgery regression tests (triplicated-plan floor edit; empty infeasible claim).
4. `used_destroy`/`weights_destroy` persisted into `e5_operator.csv`; E5 prose amended to the
   paired statement with the 13/30 figure; scope sentence "tested cell at λ_H = λ_D = 1".
5. Snapshot hotel-subset rule deterministic and disclosed (header, PROVENANCE, per-instance
   `meta`); base osm_id 335641430 pinned in PROVENANCE; top-level ODbL NOTICE file.

## Verdict reasoning (one paragraph)

The student did not argue; they demonstrated. For each of my five questions the diagnosis was
reproduced independently by me and matched (Q1 exact fix transcript; Q2 CSV digits; Q3 forgeries;
Q4 operator counts within ±4 on 2000 draws; Q5 identities). The concessions are honest, the few
rebuttals are evidence-backed, and — decisive — no concession moves any reported result: the
defects live in determinism hygiene, certificate semantics, and provenance disclosure, all of
which have small, already-prototyped cures that do not require re-running a single experiment row.
A defense exists to find precisely this class of crack in the reproducibility envelope; it was
found, conceded, and bounded. I judge the paper+artifact scientifically viable conditioned on the
five blockers above landing verifiably in revision. Had any answer evaded, misstated evidence, or
required re-running experiments to rescue a table, this would be REJECT; none did.

VERDICT: ACCEPT
