# Defense Round 2 — Judge 1 (Theory): Questions to the Candidate

**Artifact under review:** frozen revision at commit `21d2809` (`paper/main.tex`, `SPEC_CORE.md`,
`spip/{schema,evaluate,exact,greedy,localsearch,alns,diversity,checker}.py`, `tests/`,
`tools/{enumeration_accounting,slack_certificate_probe}.py`, `experiments/out/*.csv`,
`paper/generated/*.tex`). **History consulted as history, not proof:**
`reviews/defense_r1_judge{1,2,3}_{questions,verdict}.md`, `defense_r1_answers.md`,
`defense_r1_revision_response.md`, `supervisor_defense_r1_{revision,rereview,regate}.md`.
**Scope:** mathematical soundness only — theorems/proofs, canonical exactness, enumeration
accounting, lexicographic semantics, checker certification, K-diversity guarantees, disposition
of Round-1 theory concessions. Empirics/provenance are other judges' briefs; I only check
theory-load-bearing numbers against the committed CSVs.
**Method:** full code read of the theory-bearing modules; every displayed theorem number
independently re-derived; bounded probes only (full unit suite 24/24, both evidence tools,
CSV recomputations, and fresh synthetic instance probes constructed by me; nothing in the
production tree touched, witnesses in `/tmp/j1/`).

## 1. What survives independent re-derivation (strengths)

The revision is not merely edited; the theory core recomputes. Verified fresh, not from the
Round-1 record:

1. **Proposition `prop:count` (enumeration accounting) — fully verified, both units.**
   (a) Leaf-evaluation count: $L_1(n) = \lfloor e\,n!\rfloor$ recomputed by direct sum at
   $n \in \{6,7,8,10\}$ (1957/13700/109601/9864101 — all equal to $\lfloor e\,n!\rfloor$,
   and the n=1 tail clause $e-2<1$ is now stated and correct); the two-unit separation is the
   right fix for Round-1 Q3. The $D{=}2$ closed form $n\cdot n!\,S_n+1$ re-derived by my own
   algebra ($\sum_m (m{+}1)\,m!\binom{n}{m} = n![(n{+}1)S_n - S_{n-1}] = n\,n!\,S_n + 1$) and by
   brute sum (11743 / 95901 / 876809 / 98641011), with the error term
   $1 - n\,n!\,R_n \in (0,1)$ verified against the tail bound $n!\,R_n < 1/n$.
   (b) The measured-unit bound $U_1(n) = \sum_m \binom{n}{m}\,e(m)$ with
   $e(m) = \sum_{j\ge1} P(m,j)$ recomputed **independently of `tools/enumeration_accounting.py`**:
   5232 / 37072 / 297600 / 26812160 for $n = 6/7/8/10$ — exact match; the committed
   `e1_exact.csv` confirms cell maxima meet $U_1/U_2$ at $n \le 8$ and stay strictly below at
   $n{=}10$ (24082284 < 26812160; 48164568 < 53624320), i.e. Table `tab:exact` obeys its own
   bound column cell-by-cell. The $D{=}2/D{=}1$ perm-node ratio is exactly 2.0 on all 100
   instance pairs (my own CSV pass), and the assignment-layer counters attain $(D{+}1)^n$
   exactly somewhere in every cell (64/729, 128/2187, 256/6561, 1024/59049) — consistent with
   the +1440 window-shift mechanism the paper names.
2. **Canonical-dominance Proposition (`prop:canonical`) — correct as amended.** I re-checked the
   three channels: F3/F4 are arrival-upper-bound constraints and arrival maps are monotone
   (FIFO by construction under speed integration; the loader's factor-positivity and bucket-tiling
   guards are real in `schema.py::check_fifo`/`instance_from_dict`); F5/F6/F8 are
   schedule-independent at fixed sequence+bases (money arcs are time-independent by
   `arc_cost`'s construction); the F7/L2-travel-minutes residual channel is correctly located
   (duration non-monotonicity, one-sided error). The Q1-erratum fix landed and re-verifies:
   under rev-2 integration on the small-grid bucket table, an 8-base-minute arc gives
   $t(505) = 9.0$, $t(510) = 8.0$, arrivals 514 < 518 — my own recompute, not the answers file.
3. **NP-hardness Proposition (`prop:nphard`) — sound, parenthetical repaired.** The specified-endpoint
   1–2-metric reduction checks out line by line ($B = 2n - 3 = (n{-}1)$ legs + $(n{-}2)$ services;
   $\sum \ell \le n-1 \iff$ every leg $\in E$; numbers polynomial, so "strongly" is honest);
   the one-line s–t-HP NP-completeness argument (two universal vertices) is valid and closes the
   Round-2 m1 nit. The repaired closed-depot parenthetical (Hamiltonian-cycle source once both
   spokes are zeroed; two distinct co-located dummies legal under visit-once; dummy $q_i > 0$
   budget tax named without an un-arithmetized figure) is logically correct.
4. **Exact-solver soundness structure (Round-1 Q5) — confirmed in code.** Cache key
   `(day, S, sb, eb)`; the per-day money prune uses full `G` (`exact.py` `_enumerate_day`,
   before the node increment); all affordability decided at the leaf; **no dominance pruning
   anywhere** (incumbent update is a pure rounded-lexicographic max); diversity floor consulted
   only at complete leaves (`banned_skips`), so its non-anti-monotonicity is not an issue. The
   money-route-independence hypothesis is disclosed (§4.4) and `TestCostPerKmZero` pins the
   executed grid to `cost_per_km = 0`.
5. **Canonical-exactness non-vacuity disclosure — independently re-run and matching.**
   `tools/slack_certificate_probe.py` at `21d2809` (5m13s): exactly 16 failing
   (instance, day, member) triples on exactly the 8 named instances
   `small_n10_{d1,d2}_p2_s{6,7,8,9}`, worst slack−UB margin **−0.396591** h
   (`small_n10_d1_p2_s6`, day 1, h1) — the paper's "−0.397" is correct, the named-instance
   scope in §4.4/§7-Q1 and the caption qualifier in `tab:exact` are exactly as strong as the
   evidence. This is the right scientific posture.
6. **Exact enumerator independently cross-validated by an oracle I wrote for this review**
   (naive assignment × permutation enumeration over a from-scratch JSON/travel/window/fatigue
   replay, no spip imports): **bit-identical** L1/L2 on `small_n6_d1_p2_s13`,
   `small_n6_d2_p2_s13`, a fresh non-grid draw `gen_small(6,2,2,77)`, and the F8 instance
   `f8_n6_d2_p2_s1`; infeasibility agreement on `f8_contradiction_n6_d2_p2_s99`. Combined with
   the committed 4-POI hand-computed fixture, the enumerator's canonical-class claim is
   machine-supported on two disjoint code paths.
7. **Checker certification semantics — real, and the exit-code boundaries probe as specified.**
   My fresh probes (not the test suite): genuine exact plan exits 0; `OBJ` tolerance is the
   documented relative $10^{-9}\max(1,|\cdot|)$ on both sides of the boundary
   (money$+5\cdot10^{-10}$ passes, $+2\cdot10^{-5}$ flags OBJ); `plans: []` claims exit **2**
   unless `status=infeasible` **and** `complete=true`, in which case exit 0. The
   `--expect-*` pin/TRUST machinery in `checker.py::_pin` matches SPEC §7 verbatim, and the
   driver passes pins on every row (`run_all.py::_pinned_check` + per-row manifests).
8. **Lexicographic semantics — consistent across all four sites.** `Eval.lex_key`/`better_than`
   (1e-9 tolerance), exact incumbent key `(round(L1,9), -round(L2,9))`, local-search acceptance
   via `better_than` only (with the `TestLocalLexicographic` regression, green), and the
   checker recomputing L1/L2 under pinned (λ_D, λ_H) before the OBJ audit. The Round-1 MAJOR-3
   fix is genuine code, and `q2_scaling.tex`'s per-cell z/tie/loss diagnostics regenerate the
   §7-Q2 prose (8 significant cells → range +14.0% (n60_d1_p2) … +133.5% (n40_d2_p2);
   named weak/noise cells at +3.8%…+11.7%; the n20_d2_p2 tie cell carries the corrected
   "identical L1, L2 differs by 0.15 travel-minutes" wording).
9. **K-diversity section — guarantees now sharp and honest.** The three-point statement
   (pairwise floor-feasibility by construction; per-slot conditional optimality on the emitted
   prefix under exact; π¹ unconstrained-optimal; explicit no-global-gap) matches the code
   (`solve.py` retry loop, `banned_assignments`, `pairwise_ok` on finals; floor only at leaves
   in `exact.py`). The prefix-lock witness is the repaired $C = \{1,3,5\}$ ($\Delta(A,B) =
   \Delta(A,C) = 0.5$, $\Delta(B,C) = 0.8$ — I recomputed all three distances) and the errata
   record (defense_r1_answers.md ##Errata) carries all three corrections including the
   self-corrected $\Delta$ arithmetic. The upper-bound sign claim (measured slot-cost
   $\hat c_j \ge c_j^{*}$) is correct by the concrete-completion argument. The $e4$ digits
   recompute: π³ exact $1.9695559813874621 \to 1.7672034619452393$ at $D_{\min}=0.2$
   ($c_3 = 0.20235$ ✓), $1.766442039930383$ at 0.6 (+0.00076 ✓); ALNS-vs-exact π³ agreement
   $7.6\cdot10^{-4} \le 10^{-3}$ as claimed; the step-function/plateau characterization is the
   correct qualitative statement.
10. **New Round-2 evidence families are real in the CSVs.** F8: `e_f8.csv` 44 rows, all
    `check_ok` (incl. 4 contradiction rows with `complete=True` infeasible certifications);
    exact `mandatory_all_visited` on 20/20 feasible rows; ALNS-vs-exact mean gap 0.383% /
    worst 2.87% (paper: 0.4%/2.9% ✓); envelope-edge exact walls ≤ 0.51 s (paper: ≤ 0.6 s,
    conservative). Day-2-binding: `e1_day2.csv` 120 rows all pass; exact optima use day 2 on
    30/30 (and both days on 30/30 — day1/day2 visit histograms confirm); ALNS per-cell mean
    gaps 0.000/0.003/0.000% with worst 0.025% (paper: 0.00%/0.03% ✓). WLT table recomputed
    from `e1_exact.csv`: 98/100, 98/100, 99/100 ties at worst loss 5.90%, and the Wilson
    CIs [93.00, 99.45] / [94.55, 99.82] re-derived by my own Wilson computation.
11. **Round-1 blocking items B1–B6 and rereview B1–B3/N1–N6 are all verifiably landed** —
    not merely claimed: the named-instance qualifier with tool pointer (M8/R9), both-counter
    Table-1 restatement (B3/M10), §4.5 three-point guarantee + repaired witness + upper-bound
    qualifier (B4/M12/N1), money hypothesis (B5/M11), answers-record errata (B6/M19 incl. the
    `…357` 17-digit-vs-shortest-round-trip clarification), the §6 sentence stating both
    determinism facts (rereview B1), and the Q2 +14.0%–+133.5% range consistency fix (rereview
    B3). The `TestHashOrderDeterminism` suite member passes under live hash randomization
    (suite: 24/24, 75 s, `-W error::ResourceWarning`).

## 2. Concerns found in this fresh pass

All Round-1 theory concessions are genuinely resolved or precisely scoped (§1.11). But a fresh
read of the *certificate claims as universal statements about `spip-instance/1` documents*
uncovered one new defect-class and three certification-semantics gaps, each probe-backed below.
None of them affect any executed/experiment artifact — every generated instance satisfies the
hypotheses the defects need. They affect exactly the load-bearing claim of the paper: that the
exact solver + independent checker certify outcomes for the *declared schema language*.

---

## 3. Questions to the candidate

### Q1 — Exact enumeration is not sound w.r.t. the SPEC's day-total F7 on schema-legal instances: a checker-certified contradiction of a checker-certified infeasible plan

SPEC §4 F7 is a **day-total** inequality: $\sum_i \phi_{hi} + \psi^m \sum_{\text{arcs}} t \le W_h$.
The evaluator implements exactly that (`evaluate.py`: per-day sum of visit fatigues plus
$\psi^m \times$ travel minutes). The exact enumerator instead prunes at **every prefix**
(`exact.py::_enumerate_day`: cumulative visit+travel fatigue checked at each extension and at
the closing leg). These coincide iff every fatigue contribution is nonnegative — and nothing
pins that: SPEC §1 explicitly declares `fee >= 0`, `h_b >= 0` (rev-2 pin), `v_hi >= 0`, but the
`"fatigue"` field carries **no sign constraint**, and `schema.py` loads negative values
silently. A negative-fatigue place is not even exotic-domain-wise (a rest stop / spa lowers the
day's physiological load).

**Witness (constructed fresh, all numbers reproducible):** instance `negfat_trap`, $D{=}1$,
$N{=}1$, $G = 500$, lodging 10, day horizon $[480, 1260]$, flat buckets $[[0,1440,1.0]]$,
`fatigue_per_min = 0` (so the Round-1 delay mechanism is *absent* — pure schedule-independent
fatigue), $W_{h1} = 10$, and

- `q1`: window day 1 $[480,720]$, duration 30, value 50, **fatigue +12**, mandatory: true;
- `q2`: window day 1 $[900,1100]$, duration 30, value 40, **fatigue −5**, mandatory: true.

Day-total F7 for the only window-feasible order $(q1, q2)$: $12 - 5 + 0 = 7 \le 10$ — feasible
under SPEC, and the **production evaluator agrees** (`Evaluator.evaluate([(q1,q2)],[b])` →
`feasible=True`, $L_1 = 2.25$ exactly, $L_2 = 10.44478\ldots$). Yet running
`python3 -m spip.solve --instance negfat_trap.json --method exact` returns `plans: []`,
`status: "infeasible"`, **`metadata.complete: true`** — the enumerator prefix-prunes
$(q1,q2)$ after the 12-fatigue first stop, the late-window $q2$ prevents the reversed order,
and mandatory coverage then fails everywhere. The §4.4/Prop.1 sentence that F7-on-canonical
evaluation is "conservative (…never certifies an infeasible one)" covers only the
*bucket-skipping delay* channel; this witness sits entirely outside that stated scope.

**The auditor contradicts the anchor under certification, both directions, same instance:**
- the exact infeasible output passes `python3 -m spip.check negfat_trap.json out.json
  --expect-complete` → exit 0, `"certified_infeasible": true`;
- the hand-written output containing the true optimum plan passes `spip.check` → exit 0,
  zero violations.

So on one schema-legal instance the checker certifies "no feasible plan exists" and also
certifies a feasible plan. In the non-mandatory twin (same places, `mandatory: false`), exact
silently returns the sub-optimal `q2`-only plan (its own evaluator scores 1.0 there vs. 2.25
for $(q1,q2)$) — a wrong certified optimum without any infeasibility claim.

**Demands (any consistent route is acceptable):**
1. Decide the intended F7 semantics and make all three implementations provably agree:
   either (a) F7 is the day total (SPEC as written) — then the enumerator's prefix prune is a
   sound optimization **only under** $\phi_{hi} \ge 0$, $\psi^m \ge 0$, which must be pinned in
   SPEC §1 and enforced at load; or (b) F7 is a running-prefix constraint — then the evaluator
   *and* checker are the buggy side and must be tightened (with a note that all reported
   experiments are unaffected, since executed fatigue fields are $\ge 0$ — verify that claim
   in a committed test in the style of `TestCostPerKmZero`).
2. Same hygiene for the other pruning soundness hypotheses the enumeration silently assumes:
   the `_assign_rec` partial-fee prune is unsound if a *later* fee is negative, and the
   `_enumerate_day` full-$G$ prune is unsound if future arcs can carry negative cost
   (`cost_per_km < 0` is neither SPEC-pinned nor loader-rejected). Provide the complete list
   of sign/domain hypotheses the prunes rely on, and for each: pinned-in-SPEC /
   enforced-at-load / vacuous-on-executed-grid (with the guard).
3. Add the witness (or equivalent) as a regression test so the certificate claims in SPEC §7
   cannot again outrun the enumerator's actual search space.

### Q2 — What exactly does `certified_infeasible` certify? The completeness marker is solver-self-declared and the checker cannot verify it — forged it passes, pinned or not

Per SPEC §7, the exit-0 infeasibility verdict rests on `metadata.complete == true`, "the exact
enumerator's completeness marker". Probed this round on the **feasible** smoke instance: the
forgery `{"plans": [], "metadata": {"status": "infeasible", "complete": true}}` exits **0**
with `certified_infeasible: true`, and `--expect-complete` does not change that (the pin only
*requires* the marker; it does not audit it). So:

1. State the trust model precisely: the infeasibility "certificate" is a self-declared boolean
   that (a) no heuristic may emit (enforced — exit-2 gate, good), but (b) the checker accepts
   from any document carrying it, without re-enumeration. The F8 paragraph (§7) says the four
   contradiction instances are "certified infeasible by the enumerator and accepted as such by
   the checker under the completeness pin *only* because the output carries `complete: true` —
   the exit-2 gate at work." Given Q1's witness (a genuinely false `complete: true`
   infeasibility verdict, checker-accepted under the pin), what is the residual meaning of
   "certified infeasible" that the paper may claim, and where is that meaning written down?
2. For the contradiction family specifically, infeasibility is statically witnessable (a
   mandatory pair inside one incompatibility edge): a 10-line static check makes those four
   rows *independently* certifiable instead of marker-trusted. Will you add it (and say so),
   or will you reword §7/SPEC §7 from "certificate" to "marker + solver trust"? Either is
   acceptable; the current text sits between the two.
3. Confirm the intended behavior under `--expect-complete` when metadata *disagrees* with the
   pin direction (pin present, marker false → TRUST violation today; correct); and state whether
   `diversity_satisfied`/`status` fields are part of any certificate at all (they are advisory
   today — see Q3).

### Q3 — Plan count $K$ is outside the certificate: an output claiming $K=3$ while emitting 2 plans passes the checker

The request side is pinned for $\lambda_D$, $\lambda_H$, $D_{\min}$, and completeness — but not
for $K$, and `diversity_satisfied` is never read by the checker. Probe: take the exact
`--k 3 --dmin 0.4` smoke output (`metadata.k = 3`, three floor-satisfying plans), drop plan 3,
re-check → **exit 0**: every emitted plan is feasible, pairwise F9 holds among the two survivors,
nothing compares `metadata.k` with `len(plans)`, and nothing audits `diversity_satisfied`.
SPEC §6 promises the sequential generator "never silently" under-delivers; the silence-breaker
is precisely the advisory field the verifier ignores.

1. Either add the `--expect-k`/minimum-plans pin to the checker + driver + SPEC §7 (the honest
   fix, matching the existing pin pattern), or scope the certification claim in SPEC §7 and
   §4.6 to "every emitted plan is F1–F9-feasible and objective-consistent; the *number* of
   plans delivered against the request is unverified metadata" — one or the other, explicitly.
2. Relatedly: with multiple diverse slots, is the F9 certificate intended to be *pairwise among
   emitted* only (implemented) or also "as many plans as requested" (not implemented)? The Q4
   table's `sat.` column reports the latter; say which the checker stands behind.

### Q4 — `travel_minutes` semantics for non-canonical (delayed) schedules is undefined, and the two code paths that define it de facto disagree

- The evaluator's `travel_minutes` sums **traversal** minima ($t_{ij}^m(\tau)$ at the canonical
  departure times).
- The checker's `travel_minutes` accumulates **elapsed** plan time (`arrive − prev_dep` per
  visit leg, straight from the reported timestamps).
These coincide exactly on canonical schedules — so every emitted artifact is fine, and the OBJ
audit is consistent in the pipeline. But SPEC §3/§5 say the checker "additionally accepts
delayed schedules", and my probes show the de-facto contract for delayed plans is: **F-feasible,
but the reported block must be in the elapsed convention**, e.g. the exact $\pi^1$ smoke plan
with the whole day 1 shifted +5 min (flat buckets ⇒ physically identical travel) passes F3/F4/F7
yet **fails OBJ** ($+5$ credited to travel minutes, 40.844→45.844), while pushing only
`start`/`depart` at the last visit (waiting *after* arrival) passes cleanly. SPEC §5 never
defines which quantity is the objective on a non-canonical plan. Two consequences the text
currently glosses: (i) the Prop.-1/§4.4 caveat phrase "a delayed schedule can … carry fewer
travel minutes" is true under traversal accounting and also under elapsed-by-bucket-skipping,
but *waiting-at-origin* minutes are charged as travel only under elapsed accounting — the
magnitude/sign of the canonical-gap channel depends on the convention whenever the delay
contains genuine waiting; (ii) a future delay-emitting solver (the S1 refinement you list as
future work) must know which L2 it is being audited against.

1. Pin the definition in SPEC §5 (one line: travel minutes = sum over legs of
   $\text{arrive} - \text{dep}_{\text{prev}}$, i.e. elapsed — or traversal), make evaluator and
   checker provably identical on canonical schedules (they are — say so), and state which
   convention the §4.4 caveat assumes.
2. Explain why the current asymmetry cannot arise in any emitted artifact of §7 (it cannot —
   canonical emission only — but the sentence is missing).

### Q5 — Prove the enumeration accounting is a *lower-bound-valid* accounting, or reword: under pruning, is "measured ≤ bound" all Table 1 can ever show?

`prop:count`(b) defines the measured unit (cache-cold prefix expansions) and its no-prune worst
case $U_1(n)$; `tab:exact` lists a bound column and every cell obeys it (verified). But the
paper's sentences "Node counts track the no-prune worst case of their own unit" (§7-Q1) skate
over what the accounting *certifies* about pruning soundness: the exact 2.0000 ratio and the
$U_1$-maxima at $n \le 8$ certify that the grid's instances are (near-)unconstrained, i.e. the
prunes almost never fire — which is precisely the regime where the Q1 prefix-prune discrepancy
can never be *seen* by Table 1 either. So:

1. State explicitly whether any table in §7 would detect a sound-but-over-aggressive prune
   (one discarding feasible-but-suboptimal branches) on the small grid; if none, the
   "cross-validated by node accounting" claim (§7-Q1 "three committed artifacts") covers
   *termination/workload*, not *optimality retention* — say which, one sentence.
2. Given Q1's witness class lives at $\phi < 0$, and given this Q5's observation that the
   executed grid is pruning-degenerate, is there *any* instance family in the repo on which the
   fatigue/money prunes demonstrably fire and are cross-checked against a prune-independent
   oracle? (There is not: the suite's brute-force fixture is 4 POIs with all-positive fatigue.)
   If the answer is "no", the honest §4.4 sentence is that pruning soundness holds by
   nonnegativity hypotheses (Q1.2) argued in the text, not by experiment — one clause.

---

## 4. Probe log (all bounded; production tree untouched; witnesses in /tmp/j1)

| # | Probe | Result |
|---|---|---|
| 1 | Full unit suite `-W error::ResourceWarning` | 24/24 OK in 75 s |
| 2 | `tools/enumeration_accounting.py` | passes; U₁ = 5232/37072/297600/26812160; leaf closed forms match; ratio 2.0000 all 100 pairs |
| 3 | My own re-derivation of U₁/L₁(⌊e·n!⌋)/L₂(n·n!Sₙ+1) for n∈{6,7,8,10} | exact agreement (incl. 9864101 / 98641011) |
| 4 | `e1_exact.csv` CSV pass: d2/d1 perm-node ratio; assignment maxima; cell maxima vs U bounds | ratio exactly 2.0 ×100 pairs; maxima hit (D+1)ⁿ (64/729…1024/59049); perm maxima ≤ U bounds everywhere |
| 5 | `tools/slack_certificate_probe.py` (5m13s) | 16 failing triples on exactly the 8 named instances; worst margin −0.396591 h; assertion exit 0 |
| 6 | Independent from-scratch oracle (own haversine/bucket-integration/window replay, no spip code) vs `spip.exact` | bit-identical L1/L2 on small_n6_d{1,2}_p2_s13, fresh seed 77, f8_n6_d2_p2_s1; infeasibility agreement on f8_contradiction_n6_d2_p2_s99 |
| 7 | Checker boundary probes on smoke exact output (+forgeries) | good plan exit 0; OBJ rel-tol boundary behaves (5e-10 pass / 2e-5 flag); `plans:[]` without `complete:true` → exit 2; with it → exit 0 |
| 8 | K-count probe: `--k 3` output truncated to 2 plans | exit 0 (Q3) |
| 9 | Forged `complete:true` infeasibility claim on the feasible smoke instance, incl. `--expect-complete` | exit 0, `certified_infeasible: true` (Q2) |
| 10 | Delayed-schedule probes (smoke, flat buckets): whole-day +5 min; post-arrival wait +5 min; infeasible +45 min | F3/F4 accept +5 but OBJ fails (elapsed accounting, +5 travel-min); wait-after-arrival passes; +45 correctly rejected F3/F4 (Q4) |
| 11 | Q1 witness pair (`negfat_trap`, mandatory twin + non-mandatory twin) | exact certifies `status:infeasible, complete:true` while production `Evaluator` accepts the (q1,q2) day at total fatigue 7 ≤ W=10 (L1=2.25 exact); checker exit 0 on **both** contradictory outputs; non-mandatory twin: exact returns L1=1.0 vs true 2.25 |
| 12 | CSV re-derivations: e3 ν 0.2788→0.4386 (+57.3%), ν SD 0.0144 (λ=1) → 0.0010 (λ=4), utilitarian 0.3108→0.4406 (+41.8%); e4 π³ digits (0.20235 / +0.00076); e2 zero ALNS strict losses, min |ΔL1| = 0.0; e1 WLT 98/98/99 ties, worst 5.90%; exact L1 d1≡d2 on 100/100 draws; Wilson CIs recomputed [93.00,99.45]/[94.55,99.82] | all match paper/table digits |
| 13 | F8/day-2 families: `e_f8.csv` 44/44 check_ok, mandatory coverage 20/20, ALNS gap mean 0.383%/worst 2.87%, walls ≤0.51 s; `e1_day2.csv` 120/120, day-2 used 30/30, both days 30/30, worst ALNS gap 0.025% | match §7 F8 paragraph and `tab:day2` |

## 5. Summary

The Round-1 theory concessions are truly resolved — the enumeration proposition, the
canonical-exactness scoping with named non-vacuous instances, the hardness proof and its
parenthetical, the lexicographic baseline, and the three-point sequential-K statement all
survive independent re-derivation, and the new F8/day-2 evidence is real in the CSVs. The open
issues are all at the **certificate boundary**: a new schedule-independent F7 soundness hole
(Q1, with a checker-certified contradiction witness), and three places where the document says
"certificate" for what is, on inspection of code paths, a solver-supplied marker or an
unvalidated advisory field (Q2–Q5). None touch the executed grid; all touch how far the
formal guarantees may be stated to reach.

STATUS: QUESTIONS_ISSUED
