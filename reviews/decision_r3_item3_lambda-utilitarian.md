# Decision Record R3 — ITEM 3 (`lambda-utilitarian`): the missing λ on the utilitarian term of L1

**Artifact under review:** commit `42fc644` ("supervisor R3 rationale review…"), full SHA `42fc64455fd675f186b3d8fe6ad7e9dd9f723536`.
**Review pointer:** `reviews/supervisor_round3.md`, section "### MAJOR-3 — The missing λ on the utilitarian term in Eq. (2): identifiability, not oversight" (Evidence / Required fix / Decision criterion) and question 3 of "Six rationale questions".
**Item class:** analytical. No code, no experiments, no regenerated numbers. Verdict below; exact remark text in §4.

---

## 1. Researched facts (verified this turn, this commit)

All claims below are from files I actually opened at `42fc644`; line numbers re-derived by grep/sed, not copied from the review.

**In-repo facts (machine-verifiable):**

- `paper/main.tex:245-250` — Eq. (2) (`\label{eq:l1}`): `L_1(\pi) = \sum_h \omega_h V_h + \lambda_D\, \mu + \lambda_H\, \nu \ (\max)`, `L_2(\pi) = \text{money} + \text{travel minutes} \ (\min)`, "compared lexicographically". **No coefficient on the utilitarian block.**
- `paper/main.tex:251-254` — scalarization: `score(π) = L_1 − w_c·money − w_t·minutes`, "small calibrated w_c, w_t; final rankings are lexicographic in (L_1, −L_2)". The reduction sentence cites `\cite{anagnostopoulos2017tour,masthoff2004group}` at :253-254.
- `paper/main.tex:200` — pinning: "h has weight ω_h ≥ 0 (Σ_h ω_h = 1), normalizer R_h > 0, …". Constraint on ω is model-level, not a solver default.
- `paper/main.tex:239-240` — ω_h additionally enters **inside** μ via the group value `v_i^G = Σ_h ω_h v_{hi}/R_h`, `U_d = Σ_{i on day d} v_i^G`. So ω is not a pure block-scale knob (supports §3, assessment of option (b)).
- `paper/main.tex:15` — `\newtheorem{remark}{Remark}` already declared; existing usage `\begin{remark}[Lexicographic feasibility]\label{rem:lex}` at :229-235. The remark environment needed for the fix exists; no preamble change.
- `spip/evaluate.py:268-270` — `L1 = (sum(inst.weights[h] * V[h] for h in inst.members) + inst.config.lambda_day * mu + inst.config.lambda_member * nu)`. (The review's pointer `evaluate.py:262-264` lands on the `V[h]`/μ computation of the same code block; the two-λ formula itself is at 268-270. Content confirmed, ±6-line drift only.)
- `spip/schema.py:75-76` — `Config` carries exactly `lambda_day`, `lambda_member`; `spip/schema.py:248-249` — loader defaults both to `0.0`. No third coefficient field exists in the schema.
- `spip/exact.py:281` — the exact solver recomputes L1 with the same two λ's; `spip/checker.py:76-77, 287-288, 441-444` — the independent checker reads/pins `lambda_day`, `lambda_member` only.
- `grep -rniE 'lambda_?(u|util|group)' spip/ paper/ experiments/ tools/ report/` → exit 1, zero matches. **Provably no utilitarian-block coefficient anywhere in the pipeline.**
- Downstream consumers that presuppose the current gauge: `experiments/gen_small.py:91` (`lambda_day: 0.5, lambda_member: 1.0` baked into built instances), `experiments/reverify_full_grid.py:197-216` (E3 grid disambiguates rows by `lambda_member/lambda_day`), `paper/main.tex:598` (Q3: "what does λ_H buy the least-satisfied member at what utilitarian [cost]"), `main.tex:663-671` (λ_D ablations), `main.tex:524` (TRUST driver pins λ_D, λ_H per run). ALNS acceptance uses `score` (`main.tex:339`, δ₀ = 0.05·|score(x)|) — the scalarization caveat is operative in the heuristic path only.

**External citation:** none added. The supervisor ruled the item analytic ("No citation strictly required") and named `masthoff2004group` as the optional anchor; it is already in `paper/references.bib:137-142` (Masthoff 2004, *Group Modeling…*, UMUAI 14:37–85, DOI 10.1023/B:USER.0000010138.79319.fd, bib note "verification depth: FT (author preprint)") and already cited at `main.tex:254`, two lines below the insertion point. Marler & Arora (weighted-sum scaling survey) was **considered and not used**: the result is a self-contained one-line invariance, the in-repo anchor already sits on the spot, and a new bib entry would need verification work that buys zero decision weight (smaller diff, same rigor). Nothing UNVERIFIED is load-bearing in this record; the load-bearing content is the derived argument in §3.

## 2. The supervisor's decision criterion, decomposed

MAJOR-3's criterion: **REJECT the addition of λ_U** (it re-introduces a non-identifiable parameter) **and ADOPT the invariance remark**, accepting only if the remark carries —
- **C1:** the c > 0 invariance proof for the lexicographic comparator;
- **C2:** the gauge reading of λ_D, λ_H as exchange rates against weighted group utility;
- **C3:** (from "Required fix" (iii)) the scalarization caveat: w_c, w_t presuppose the gauge;
- **C4:** the rejection must not rest on the author's option (b) alone — "ω_h would become non-identifiable against a global λ" is technically false under the Σω_h = 1 pinning.

## 3. Analysis (derived/theory class — established here, checkable in place)

**Scale invariance (C1).** Let L1 carry candidate coefficients (λ_U, λ_D, λ_H) and pick any c > 0. Then c·L1(π) ≥ c·L1(π′) ⟺ L1(π) ≥ L1(π′) (multiplication by a positive scalar is an order automorphism of ℝ); equality likewise, so ties are preserved. The lexicographic ranking compares (L1, −L2) with L2 untouched by the L1-scaling, hence the full comparator, its argmax set, and every exact/checker-verified optimum are invariant. Consequently any two coefficient triples on the same ray, (λ_U, λ_D, λ_H) and (cλ_U, cλ_D, cλ_H), induce identical optimization behavior: **coefficients are identifiable only up to joint positive scale**, i.e. exactly one positive scalar degree of freedom exists, and (1, λ_D, λ_H) is a projective gauge fixing of it. Data (instance outcomes) cannot separate (1, λ_D, λ_H) from (c, cλ_D, cλ_H) — the supervisor's "one-liner that combines both truths" is confirmed. ∎

**Assessment of the supervisor's refutation of option (b) (C4).** Confirmed correct. Absorption of a block coefficient into the weights requires the map ω′_h = λ_U·ω_h; but `main.tex:200` pins Σω_h = 1, so Σω′_h = λ_U = 1 is forced — the absorption either violates the constraint or renormalizes back to ω unchanged. Hence ω_h **cannot** soak up a global λ: they parameterize the within-block member mix, not the block scale, and "ω would become non-identifiable" is false as stated. Strengthening observation (mine, from `main.tex:239-240`): ω_h also sits inside μ through v_i^G, so ω was never a candidate scale carrier even before the pinning — the free direction is *only* the joint scale of the three-term objective, and the convention correctly parks λ_U ≡ 1 on the interpretable base block.

**Scalarization caveat (C3).** score = L1 − w_c·money − w_t·minutes (`main.tex:251-252`) is *not* invariant under L1 → c·L1 at fixed (w_c, w_t): shrinking c relatively enlarges the money/time penalties and can reorder the heuristic search path. Score-level invariance holds iff w_c, w_t co-scale (w_i → c·w_i). Hence the calibrated (w_c, w_t) values presuppose the λ_U = 1 gauge. Scope of damage: heuristics only — final rankings are lexicographic (`main.tex:252-253`) and the exact/checker path (`exact.py:281`, `checker.py:76-77`) never touches `score`.

**Criterion evaluation:** C1 pass (proof above). C2 pass (gauge reading supplied, consistent with the paper's existing Q3 framing, `main.tex:598`). C3 pass (caveat derived and staged in the remark). C4 pass (rejection rests on invariance; option (b) explicitly corrected, not cited as the reason). No condition requires code, instances, experiments, or regenerated `paper/generated/*.tex` — the model is unchanged, so no number moves.

## 4. Verdict

**REJECT** the proposed model change (adding a coefficient λ_U to the utilitarian block) — it would re-introduce a provably non-identifiable parameter, the anti-Q1 move, against `evaluate.py:268-270` / `schema.py:75-76` / `checker.py:76-77` where no such parameter exists or is wanted. **Companion required fix (remark) ADOPTED per the criterion**, text below.

**Answer to the supervisor's rationale question 3 (one paragraph, as demanded):** λ is absent because the three-term objective carries exactly one unidentifiable positive-scale degree of freedom, and the convention fixes it on the utilitarian block; the weights ω_h are pinned by Σω_h = 1 (and additionally shape μ via v_i^G), so they are not at risk of absorption and option (b) is not the reason; the search scalarization's calibrated (w_c, w_t) presuppose this gauge, and the remark scopes the invariance claim accordingly. **Placement:** the remark goes immediately after the scalarization sentence at `paper/main.tex:254` (end of the paragraph containing Eq. (2), before "Empty days …" at :255) — inside the referee's line of sight at Eq. (2), with w_c, w_t already in scope.

**Exact justification text to insert after `paper/main.tex:254`** (remark environment already declared at `main.tex:15`; English, matching `paper/`; no `\cite` needed — `masthoff2004group` is cited at :254; label `rem:gauge` verified unused):

```latex
\begin{remark}[Gauge freedom of the objective coefficients]\label{rem:gauge}
No coefficient multiplies $\sum_h \omega_h V_h$ in Eq.~\eqref{eq:l1}, by gauge choice rather
than omission. For any $c > 0$, $c\,L_1(\pi) \ge c\,L_1(\pi')$ iff $L_1(\pi) \ge L_1(\pi')$,
so positive rescaling of $L_1$ preserves its order and its ties, leaves $L_2$ untouched, and
hence leaves the lexicographic ranking --- and every exact/checker-verified optimum ---
unchanged: the coefficient triple is identifiable only up to joint positive scale, and we fix
the gauge $\lambda_U \equiv 1$ on the interpretable base block. The pinned normalization
$\sum_h \omega_h = 1$ holds $\omega$ outside this freedom --- a block coefficient cannot be
absorbed into weights constrained to sum to one --- so $\omega_h$ parameterizes the
within-block member mix, not the block scale. Under this gauge, $\lambda_D$
(resp.\ $\lambda_H$) reads as the exchange rate of one unit of worst-day (resp.\ worst-member)
utility against weighted group utility, the reading the Q3 sweeps use. The invariance is
scoped to the lexicographic objective: the search scalarization $\mathrm{score}$ above
presupposes the gauge, since score-level invariance would additionally require $w_c, w_t$ to
co-scale.
\end{remark}
```

**Defense amendment C1 (J1-Q5, QUALIFICATION) extends this remark:** the invariance sentence "leaves every exact/checker-verified optimum unchanged" is true of the *real-arithmetic* claim and of every grid actually executed, but not a theorem about floats — the shipped exact solver compares rounded keys (`round(·, 9)`, `spip/exact.py:283`). The verbatim scope clause (below) is appended to the remark body at insertion time.

**Implementation delta after insertion (invariants to re-establish):** none functional — text-only change. Validation burden for the main session: (i) `latexmk` still compiles, `rem:gauge` resolves, no new overfulls; (ii) no `spip/` change, so checker replay bit-identity, probe pins (`tools/slack_certificate_probe.py`), Prop. `prop:count`/`prop:canonical` scopes, and all `paper/generated/*.tex` numbers stand **untouched** (no stale numbers: the remark introduces no numbers); (iii) no test changes *(amended by C1 below: exactly one companion test is added, `test_gauge_ray_invariance_exact`)*. This remains otherwise the smallest diff satisfying the criterion: a remark only, versus any variant touching schema/experiments, which would force regeneration for zero behavioral change.

## 5. Risks / what the judges will probe

1. **"If scale is free, your λ_D/λ_H sweeps are on an arbitrary scale."** Pre-empted: the gauge fixes the scale once; E3/Q3 sweep exchange *ratios* (0.5, 1.0, … in `gen_small.py:91`, `reverify_full_grid.py:197-216`) — already the paper's framing at `main.tex:598`. Judges get pointed to `rem:gauge`.
2. **"Do ALNS results depend on the gauge via score?"** Yes, by construction and now disclosed: w_c/w_t calibrated under λ_U ≡ 1; rescaling λ's without recalibrating w_c, w_t changes the search path (not final rankings, which are lexicographic — `main.tex:252-253`). TRUST re-pins λ_D, λ_H per run (`main.tex:524`), so reported rows are internally consistent under the stated gauge.
3. **The (b)-trap.** If any defense prose says "ω would be unidentifiable" it is false (Σω_h = 1 pins ω; plus ω enters μ via v_i^G, `main.tex:239-240`). The remark deliberately phrases the reason as scale invariance only; defender answers must do the same.
4. **"Why not normalize on λ_D or λ_H instead?"** Equivalent gauges; fixing the interpretable utilitarian base is the conventional, least-surprising choice; no content changes either way.
5. **Edge case c ≤ 0 / negative λ.** The invariance needs c > 0; negative scaling reverses order. In practice all emitted instances use λ_D, λ_H ≥ 0 (defaults 0.0, `schema.py:248-249`; built values 0.5/1.0), so the ray argument is on the positive orthant. Non-issue, but the answer should be ready.

## R3 defense amendments (applied at 6d26363 round)

### C1 (J1-Q5 — QUALIFICATION): rounding scope clause for the gauge remark

The claim stands; its scope is stated one decimal of honesty more. Judge-verified facts (re-verified by the defender at `3811fd7`): zero grep hits for any utilitarian λ beyond the pinned `lambda_day`/`lambda_member` pair; the one numerical residue is real — the shipped exact solver compares `key = (round(L1, 9), -round(L2, 9))` (`spip/exact.py:283`), and positive rescaling by c does not commute with rounding: two plans whose L1 difference lands inside the 1e-9 rounding radius could, after rescaling, round differently and flip a near-tie. Every grid executed operates with macroscopic objective gaps (orders of magnitude above 1e-9), so no executed comparison lies within the rounding radius.

**Scope clause to land in the remark (verbatim amendment, appended to the §4 remark body):**

> "The gauge invariance is stated and proved in exact real arithmetic. The shipped exact solver compares rounded keys (`round(·, 9)`, `spip/exact.py:283`); a rescaling that places two distinct plans within the 1e-9 rounding radius could in principle flip a near-tie at machine tolerance. Every grid executed in this paper operates with macroscopic objective gaps, so no executed comparison lies within the rounding radius; the fixture test below pins the behavior at two points of one ray."

**Companion artifact (verbatim spec):** `test_gauge_ray_invariance_exact` — one small instance solved by the exact solver twice, with (λ_day, λ_member) = (0.5, 1.0) and (1.0, 2.0) (same ray, c = 2, w_c/w_t co-scaled per this record's condition); assert identical emitted routes and end_bases, and L1′ = 2·L1 to relative tolerance 1e-9. This is a behavior pin, not a proof of float invariance; the paper claims the former, scoped by the clause above.

**Amendments applied: 1.** The verdict (REJECT the λ_U addition + ADOPT the remark) is unchanged; only the remark body gains the scope sentence and the suite gains the behavior pin.

### Implementation erratum (caught by test authoring, item-3 implementation)
C1's `L1′ = 2·L1` assertion is mathematically impossible under the gauge: λ_U ≡ 1 is **not** scaled along the ray, so only the λ-bearing tail `L1 − ΣωV` scales by c. Shipped test asserts plan identity + `tail′/tail = 2` @1e-9 instead. The remark's claim (lexicographic invariance) is untouched; the erratum is in the *numeric pin's form*. Judge-drafted verbatim specs remain subject to compile-and-run.
