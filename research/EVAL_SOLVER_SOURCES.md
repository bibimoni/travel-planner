# EVALUATION & VALIDATION — primary-source evidence map (draft)

**Scope.** Evidence base for the *evaluation and validation* chapter of the SPIP thesis
(fairness-aware ALNS over a shared-party itinerary optimization core; independent F1–F9 checker;
exact small-instance verifier). Covers: benchmark-instance standards for OP/TOP/TOPTW,
solver-evaluation protocol norms, statistical practice, witness-checking precedent (DRAT),
ablation design, validity threats specific to this thesis, and a prioritized minimal change list
for `experiments/`.

**Status.** Draft for integration into the paper/proposal evidence apparatus. Companion to —
and extending, not duplicating — `research/RESEARCH_NOTES.md` (claim-map + corrections),
`research/THESIS_BASELINE.md` (search-date 2026-09-02), and `research/METHOD_EVIDENCE.md`
(claim verdicts for `paper/main.tex`).

**Method (this file).** Every external source below was re-verified in this round against its
live primary record: Crossref `api.crossref.org/works/<doi>` metadata (identity = title,
authors, container, volume/issue, pages, year), or the official page fetched over HTTP(S).
Verification date for every entry: **2026-09-02**. Where verification changed a reference
relative to what is circulating in the repo's other documents (wrong DOI suffixes, the
"MIM catalogue" name), the fix is listed in §4.2 as a correction.

**Depth levels** (same convention as `RESEARCH_NOTES.md`):
- **FT** — the official page text or open full text was fetched and read (2026-09-02).
- **AB** — official bibliographic record verified *and* abstract text available and read.
- **MD** — bibliographic metadata verified (Crossref record matches); body/abstract not read
  this round. MD entries may support identity-level and record-level claims only; any
  content-level use is marked as needing a full-text pass.

**Synthesis vs. source facts.** Entries grouped under "Source facts" restate what the record
supports at its depth. Statements under "**Synthesis**" are this thesis's conclusions or design
decisions — never attribute them to the sources.

**HOLE (access).** Springer/Elsevier/IEEE/ACM full texts were not fetched this round (paywalls);
Crossref abstracts where present are marked. Two official registries (JSTOR stable page for Holm
1979; `dblp.org`) returned bot-challenge pages on 2026-09-02 — recorded at MD accordingly.

---

## 0. Existing evaluation-related evidence (do-not-duplicate register)

Already verified in this repo — reuse by reference, do not re-cite from scratch:

| Existing key | What it already covers (verified depth in RESEARCH_NOTES / METHOD_EVIDENCE) |
|---|---|
| S1 (AB) | OP definition/family survey (Vansteenwegen et al. 2011, 10.1016/j.ejor.2010.03.045) |
| S2 (FT) | TOPTW definition; SAILS state of the art on 304 Solomon/Cordeau-derived instances; DOE parameter tuning (Gunawan et al. 2017, 10.1057/s41274-017-0244-1) |
| S5 (AB) | DSSR dynamic programming for OPTW (Righini & Salani 2009, 10.1016/j.cor.2008.01.003); performance superlatives are author framing |
| S6 (FT) | ALNS validated architecture + operator/adaptivity experiments on PDPTW (Ropke & Pisinger 2006, 10.1287/trsc.1050.0135) |
| S9 (FT via TR-010) | TTDP survey: exact methods stop ~30–100 vertices; metaheuristics dominate; benchmarks Solomon/Cordeau-like (Gavalas et al. 2014, 10.1007/s10732-014-9242-5) |
| Claim-map #11/#27 | Feasibility NP-completeness (abs-verified, 10.1016/j.cor.2025.107170); MC-TOP-MTW (carried → **upgraded to AB in §1a below**) |
| METHOD_EVIDENCE §6 | Forbidden-claim list incl. "no CP-SAT runtime claims", "no benchmark-superiority claims", "no IRACE claim" — binding for §3 below |
| T3/T4 (FT) | Solution pools ≠ certified K-best — bounds what e4 can claim about alternatives |
| U1–U5 | UX-layer evaluation framework (out of scope for this file) |

**Not covered anywhere yet** (this file's contribution): external benchmark-set provenance and
the live MIM/TOPTW catalogue; runtime-budget and reporting norms (performance/data profiles,
best-of vs mean); nonparametric comparison protocol (Wilcoxon/Friedman/Holm/effect size);
witness-checking precedent (DRAT; certifying algorithms) for the independent-checker argument;
ablation-design doctrine; validity-threat analysis; pipeline change list.


## 1. Optimization-solver evaluation methodology

### 1a. Benchmark instance standards (OP / TOP / TOPTW)

**Source facts.**

- **[BM1] KU Leuven, Division MIM — "The Orienteering Problem: Test Instances".**
  Official page: <https://www.mech.kuleuven.be/en/cib/op> — **FT** (fetched 2026-09-02; page
  title reads "The Orienteering Problem: Test Instances — Division MIM").
  *Claim supported:* this is the maintained catalogue of OP/TOP/TOPTW test sets: OP sets from
  Tsiligirides (Sets 1–3) and Chao (Sets 64/66); TOP sets from Chao (Sets 4–7); TOPTW sets from
  Righini & Salani (c-r-rc-100-50, c-r-rc-100-100, pr01-10 — **with published optimal
  solutions**), Montemanni & Gambardella (c-r-rc-200-100, pr11-20), and Vansteenwegen et al.
  2009 (c-r-rc-100-100, pr01-10); format descriptions are hosted on-page; the page states the
  TOPTW sets are based on Solomon's 1987 VRPTW data set and on a multi-depot vehicle-routing
  instance family.
  *Limitation:* the page is an index, not a versioned dataset release — no hashes, no release
  dates; any reduction test must snapshot instance files (and best-known tables) with a fetch
  date and archive them in-repo. **This page is the repo's "KU Leuven MIM catalogue," cited
  "carried, not re-fetched" in `RESEARCH_NOTES` claim-map #28 — now re-fetched (FT); rename the
  citation to "KU Leuven Division MIM OP/TOP/TOPTW test-instance catalogue (mech.kuleuven.be/en/cib/op)"** (see §4.2).
- **[BM2] Solomon (1987)**, *Algorithms for the Vehicle Routing and Scheduling Problems with
  Time Window Constraints*, Operations Research 35(2):254–265.
  DOI [10.1287/opre.35.2.254](https://doi.org/10.1287/opre.35.2.254) — **AB** (Crossref record
  incl. abstract, 2026-09-02).
  *Claim supported:* origin of the VRPTW benchmark sets that the TOPTW c-r-rc families derive
  from (derivation itself is FT-documented at [BM1]).
  *Limitation:* instance-level structure (counts, class names R/C/RC, geographic distribution)
  was not re-read from the full text this round; any statement about the sets must come from
  [BM1] (FT) or a full-text pass.
- **[BM3] Vansteenwegen, Souffriau, Vanden Berghe, Van Oudheusden (2009)**, *Iterated local
  search for the team orienteering problem with time windows*, Computers & Operations Research
  36(12):3281–3290. DOI [10.1016/j.cor.2009.03.008](https://doi.org/10.1016/j.cor.2009.03.008)
  — **MD** (Crossref record verified 2026-09-02; also listed on [BM1] as the source of the
  c-r-rc-100-100 and pr01-10 TOPTW sets).
  *Claim supported:* identity-level — the canonical TOPTW instance-set paper of record.
  *Limitation:* MD only; the exact window-generation and budget-scaling rule used to derive the
  TOPTW variants from Solomon/Cordeau data must be confirmed in the full text *before* any
  reduction test claims to reproduce those sets faithfully.
- **[BM4] Tsiligirides (1984)**, *Heuristic Methods Applied to Orienteering*, Journal of the
  Operational Research Society 35(9):797–809.
  DOI [10.1057/jors.1984.162](https://doi.org/10.1057/jors.1984.162) — **MD** (Crossref record
  verified 2026-09-02; Sets 1–3 hosted at [BM1]).
  *Claim supported:* origin of the oldest standard OP test sets.
  *Limitation:* MD only; set sizes/content not re-read.
- **[BM5] Chao, Golden, Wasil (1996a)**, *The team orienteering problem*, European Journal of
  Operational Research 88:464–474. DOI [10.1016/0377-2217(94)00289-4](https://doi.org/10.1016/0377-2217(94)00289-4)
  — **MD** (Crossref record verified 2026-09-02; Sets 4–7 hosted at [BM1]).
  **(1996b)**, *A fast and effective heuristic for the orienteering problem*, EJOR 88:475–489.
  DOI [10.1016/0377-2217(95)00035-6](https://doi.org/10.1016/0377-2217(95)00035-6) — **MD**.
  *Claim supported:* origin of the TOP test sets.
  *Limitation:* records only; instance parameterization not re-read.
- **[BM6] Cordeau, Gendreau, Laporte (1997)**, *A tabu search heuristic for periodic and
  multi-depot vehicle routing problems*, Networks 30(2):105–119.
  DOI [10.1002/(SICI)1097-0037(199709)30:2<105::AID-NET5>3.0.CO;2-G](https://doi.org/10.1002/(SICI)1097-0037(199709)30:2%3C105::AID-NET5%3E3.0.CO;2-G)
  — **MD** (Crossref record verified 2026-09-02 via title search; the parenthesized DOI failed a
  direct Crossref GET in naive encoding and had to be confirmed via query — worth remembering
  when automating DOI checks).
  *Claim supported:* the multi-depot VR source family from which the TOPTW pr01–pr20 instances
  derive (the derivation is stated on [BM1]).
  *Limitation:* MD only.
- **[BM7] Souffriau, Vansteenwegen, Vanden Berghe, Van Oudheusden (2013)**, *The Multiconstraint
  Team Orienteering Problem with Multiple Time Windows*, Transportation Science 47(1):53–63.
  DOI [10.1287/trsc.1110.0377](https://doi.org/10.1287/trsc.1110.0377) — **AB** (Crossref record
  incl. abstract, 2026-09-02) — **upgrade**: `RESEARCH_NOTES` claim-map #27 was "carried, not
  re-verified"; it is now abstract-verified (identity + abstract).
  *Claim supported:* at AB depth, the existence/definition of MC-TOP-MTW as the closest published
  superset of the per-day multiconstraint layer.
  *Limitation:* equation-level claims still require a full-text pass.
- **[BM8] Gunawan, Lau, Vansteenwegen (2016)**, *Orienteering problem: a survey of recent
  variants, solution approaches and applications*, EJOR 255:315–332.
  DOI [10.1016/j.ejor.2016.04.059](https://doi.org/10.1016/j.ejor.2016.04.059) — **MD**
  (Crossref record verified 2026-09-02; it is the survey [BM1] points to).
  *Claim supported:* context-level benchmark-statement support beyond S1/S2 if needed.
  *Limitation:* MD only; prefer S1/S2/S9 (already FT/AB in-repo) for any load-bearing use.

**Synthesis (this thesis).**
1. The proposal's planned **reduction tests** (THESIS_PROPOSAL §9: features-off ⇒ reproduce
   published OP/TOP/TOPTW optima/best-knowns on Solomon/Cordeau-derived sets) have an identified,
   live, official source of instances **and some published optima**: [BM1], with set provenance
   [BM2]–[BM6]. The natural first tranche is the Righini–Salani TOPTW sets **because [BM1]
   publishes optimal solutions for them** — an optimality regression test needs ground truth,
   and best-knowns from heuristic papers (e.g., S2's table) are weaker ground truth than
   published optima.
2. Exact parity with published numbers additionally requires instance-semantics alignment
   (budget convention, waiting rule, depot handling, service times); [BM3] is the reference that
   fixes those semantics and is currently at MD — **a full-text pass on [BM3] is a prerequisite
   for any external reduction-test claim.** Without it, reduction failures cannot be attributed
   to model vs. instance-misreading.
3. Benchmark scope honesty: Gavalas et al. (S9, FT) already records that these benchmark sets
   are "single-city-like"; a reduction test therefore validates *solver mechanics*, not
   external validity of the travel use case (see §2).
4. A good-faith minimal reduction test ≠ competitiveness: METHOD_EVIDENCE §6 forbids any
   benchmark-superiority framing; the aim is correctness sandwiching — with the group/fairness features off, the model and solvers must reduce to (and reproduce the published optima of) the classical case — not "beats published heuristics."


### 1b. Evaluation protocol norms (seed counts, best-of vs mean, budgets, profiles)

**Source facts.**

- **[PR1] Dolan & Moré (2002)**, *Benchmarking optimization software with performance profiles*,
  Mathematical Programming 91(2):201–213.
  DOI [10.1007/s101070100263](https://doi.org/10.1007/s101070100263) — **MD** (Crossref record
  verified 2026-09-02).
  *Claim supported:* identity of the primary source that introduces performance profiles —
  for each solver, the (cumulative) probability that its performance ratio against the best
  solver on each problem stays within a factor τ — as the standard way to summarize solver
  comparisons across a benchmark set. (Construction details are well-established standard;
  formula-level restatement should be checked against the full text before page-quoting.)
  *Limitation:* MD; details of the small-sample/CDF conventions not re-read.
- **[PR2] Moré & Wild (2009)**, *Benchmarking derivative-free optimization algorithms*, SIAM
  Journal on Optimization 20(1):172–191.
  DOI [10.1137/080724083](https://doi.org/10.1137/080724083) — **AB** (Crossref record incl.
  abstract, 2026-09-02).
  *Claim supported:* introduces **data profiles** (fraction of problems solved to tolerance τ
  within a budget measured in simplex-gradient "function-evaluation groups" normalized by
  problem dimension) — i.e., the normative argument that evaluation must be **budget-explicit**
  and **tolerance-explicit**, not "final objective value at whatever budget."
  *Limitation:* budget unit (evaluation groups) targets derivative-free optimization; the unit
  does not transfer directly to iteration-capped metaheuristics — the *principle* (explicit
  budget × explicit tolerance curves) is what transfers.
- **[PR3] Barr, Golden, Kelly, Resende, Stewart (1995)**, *Designing and reporting on
  computational experiments with heuristic methods*, Journal of Heuristics 1(1):9–32.
  DOI [10.1007/BF02430363](https://doi.org/10.1007/BF02430363) — **MD** (Crossref verified
  2026-09-02).
  *Claim supported:* canonical reporting checklist for heuristic experiments (experimental
  design, testbed selection, stats, and full reporting of seeds/parameters/hardware).
  *Limitation:* MD; checklist items must be re-confirmed from the full text before being quoted
  as "required items".
- **[PR4] Hooker (1994)**, *Needed: An Empirical Science of Algorithms*, Operations Research
  42(2):201–212. DOI [10.1287/opre.42.2.201](https://doi.org/10.1287/opre.42.2.201) — **AB**
  (Crossref record incl. abstract, 2026-09-02).
- **[PR5] Hooker (1995)**, *Testing heuristics: We have it all wrong*, Journal of Heuristics
  1(1):33–42. DOI [10.1007/BF02430364](https://doi.org/10.1007/BF02430364) — **MD**.
  *Claim supported:* [PR4]/[PR5] are the standard plea for algorithms evaluated as *empirical
  objects* with controlled comparisons instead of anecdotes; the [PR5] title verbatim supports
  "evaluate the (algorithmic) hypothesis, not just the result."
  *Limitation:* 1994/95-era references predate modern null-hypothesis practice in CS
  benchmarking; use for the *normative* argument, not for specific test statistics.
- **[PR6] Johnson (2002)**, *A theoretician's guide to the experimental analysis of algorithms*,
  in *Data Structures, Near Neighbor Searches, and Methodology: 5th/6th DIMACS Implementation
  Challenges*, DIMACS 59:215–250.
  DOI [10.1090/dimacs/059/11](https://doi.org/10.1090/dimacs/059/11) — **MD** (Crossref verified
  2026-09-02). **NB:** the adjacent chapter `_10` is **Moret**,
  *Towards a discipline of experimental algorithmics* (10.1090/dimacs/059/10, MD 2026-09-02) —
  a *different* paper in the same volume; do not conflate the two when citing.
  *Claim supported:* the standard reference for reproducible-experiment pitfalls (instance
  distribution, implementation variance, measurement).
  *Limitation:* MD only.
- **[PR7] McGeoch (1996)**, *Feature Article — Toward an Experimental Method for Algorithm
  Simulation*, INFORMS Journal on Computing 8(1):1–15.
  DOI [10.1287/ijoc.8.1.1](https://doi.org/10.1287/ijoc.8.1.1) — **AB** (Crossref record incl.
  abstract, 2026-09-02).
- **[PR8] Beiranvand, Hare, Lucet (2017)**, *Best practices for comparing optimization
  algorithms*, Optimization and Engineering 18(4):815–848.
  DOI [10.1007/s11081-017-9366-1](https://doi.org/10.1007/s11081-017-9366-1) — **MD** (Crossref
  verified 2026-09-02).
  *Claim supported:* a consolidated 2017 state-of-practice guide specifically on
  *which test set, which budget, which number of runs, which statistics* when comparing
  (possibly stochastic) optimization algorithms — the closest thing to a checklist the thesis's
  protocol can be audited against.
  *Limitation:* MD this round; concrete per-item guidance (e.g., recommended run counts, exact
  stopping rule families, preference ordering among performance measures) must be extracted in a
  full-text pass before being enforced as "required".
- **[PR9] SAT Competition 2024 — official track rules.**
  <https://satcompetition.github.io/2024/tracks.html> — **FT** (fetched 2026-09-02).
  *Claim supported:* the Main track uses **PAR-2 scoring** ("sum of the runtime plus twice the
  timeout for unsolved instances") with an explicit wall-clock resource statement (128 GB RAM) —
  i.e., the community norm that *timeout policy, resource limits, and penalized scoring are
  stated up front and fixed*, not per-table.
  *Limitation:* applies to complete SAT solving, where unsolved instances have a binary meaning;
  for heuristic L1 comparisons the analogue is a fixed time/iteration budget plus a declared
  incomplete-marker rule — which this repo owns in `status`/`complete` fields.

**Synthesis (this thesis).**
1. **Budget normalization is a norm, not a nicety.** [PR2]/[PR9] make budget-explicit reporting
   the evaluated quantity; `run_all.py` currently varies budget implicitly
   (`max_iter = min(2000, max(1500, 40·n·D))` from `spip/alns.py`), identical for all arms at
   fixed (n, D) — *comparable within a cell* but not budget-stated, and e7's 5×-iteration control
   exists precisely because iteration-count and wall-time confound. A defensible evaluation
   declares one budget axis (iterations) AND states achieved wall time, exactly as now,
   **but must also record the budget in every output row** (`max_iter` already in stats; it must
   be promoted to a CSV column so a reader can audit comparability).
2. **Per-instance mean-over-seeds vs best-of-seeds must both exist and be labeled.** The norms
   ([PR3], [PR8]) treat unlabeled best-of reporting as a classic failure mode (searches lucky
   seeds). The repo's current defaults — e2 mean over 30 seeds (good), e1 one seed per instance
   (acceptable *if* framed as instance-level sampling with the independent unit = generator draw,
   which the aggregate table already does) — should be extended so that *any* best-of-seed number
   that appears anywhere (e.g., paper tables, e4 single-seed rows) is explicit.
3. **Aggregates without profile/curves lose information.** [PR1] (performance profiles on gap or
   ratio-to-best) is directly implementable on e1/e2 gap columns; [PR2] tolerance×budget profiles
   apply to the exact verifier's wall-time behavior on the envelope edge (n=10). Both are
   compute-from-existing-CSV work, not new experiments.
4. **Timeout/incomplete discipline is already this thesis's own norm** (`complete=True`,
   "never certifies a non-optimal plan") and matches [PR9]'s spirit; state it up front in the
   paper as the protocol rule rather than an aside.


### 1c. Statistical practice (tests and effect sizes)

**Source facts.**

- **[ST1] Wilcoxon (1945)**, *Individual Comparisons by Ranking Methods*, Biometrics Bulletin
  1(6):80–83. DOI [10.2307/3001968](https://doi.org/10.2307/3001968) — **MD** (Crossref record
  verified 2026-09-02).
  *Claim supported:* origin of the signed-rank test the proposal's §9 metrics promise.
  *Limitation:* MD; handling of zero differences (ties) and the exact vs. normal-approximation
  regimes are NOT established by this record — take them from [ST5]/[ST6] instead.
- **[ST2] Friedman (1937)**, *The Use of Ranks to Avoid the Assumption of Normality Implicit in
  the Analysis of Variance*, Journal of the American Statistical Association 32(200):675–701.
  DOI [10.1080/01621459.1937.10503522](https://doi.org/10.1080/01621459.1937.10503522) — **MD**
  (Crossref verified 2026-09-02).
  *Claim supported:* origin of the all-algorithms-at-once rank test over multiple instances/sets.
- **[ST3] Holm (1979)**, *A Simple Sequentially Rejective Multiple Test Procedure*, Scandinavian
  Journal of Statistics 6(2):65–70. Official record:
  [JSTOR stable 4615733](https://www.jstor.org/stable/4615733) — **MD** (no DOI found in
  Crossref this round; JSTOR page bot-gated to automated fetch on 2026-09-02).
  *Claim supported:* identity of the standard step-down multiplicity correction used after
  Friedman/Nemenyi-style omnibus tests.
  *Limitation:* MD; quote nothing from the body without a manual fetch.
- **[ST4] Vargha & Delaney (2000)**, *A Critique and Improvement of the CL Common Language
  Effect Size Statistics of McGraw and Wong*, Journal of Educational and Behavioral Statistics
  25(2):101–132. DOI [10.3102/10769986025002101](https://doi.org/10.3102/10769986025002101)
  — **AB** (Crossref record incl. abstract, 2026-09-02; printed title verified verbatim).
  *Claim supported:* the A12 statistic (P(X>Y) + ½·P(X=Y)) as a distribution-free signed effect
  size, including its tie treatment — i.e., exactly the statistic usable per-seed on the
  e2/e3/e5/e7 arms.
  *Limitation:* the (classification of) interpretation thresholds (small/medium/large) live in
  the paper body; do not quote the cutoffs without a full-text pass.
- **[ST5] Demšar (2006)**, *Statistical Comparisons of Classifiers over Multiple Data Sets*,
  JMLR 7:1–30. Official record + open PDF: <https://www.jmlr.org/papers/v7/demsar06a.html>
  — **AB+** (landing page + abstract fetched 2026-09-02; page itself lists the recommended
  nonparametric battery, incl. the Friedman omnibus with post-hoc corrections).
  *Claim supported:* the canonical "two algorithms → paired Wilcoxon; k algorithms × n data
  sets → Friedman + post-hoc (Holm-family)" decision rule for comparing solvers over many
  instances; JMLR is open access, so a full-text pass is unblocked whenever equation-level
  claims (e.g., Nemenyi critical-difference) are needed.
  *Limitation:* the source's "data sets" are the analogue of the thesis's "instances" (or
  "generator draws" per the e1 aggregate convention) — the unit-of-analysis mapping is ours.
- **[ST6] García & Herrera (2008)**, *An Extension on "Statistical Comparisons of Classifiers
  over Multiple Data Sets" for all Pairwise Comparisons*, JMLR 9:2677–2694.
  Official record + open PDF: <https://www.jmlr.org/papers/v9/garcia08a.html> — **AB+** (landing
  + abstract fetched 2026-09-02).
  *Claim supported:* all-pairs comparison with Holm-type corrections as the defensible route for
  arm-vs-arm claims (e5 arms, e3 λH levels).
- **[ST7] Derrac, García, Molina, Herrera (2011)**, *A practical tutorial on the use of
  nonparametric statistical tests as a methodology for comparing evolutionary and swarm
  intelligence algorithms*, Swarm and Evolutionary Computation 1(1):3–18.
  DOI [10.1016/j.swevo.2011.02.002](https://doi.org/10.1016/j.swevo.2011.02.002) — **MD**.
  *Claim supported:* metaheuristics-specific application of the [ST1]/[ST2]/[ST3] battery, incl.
  concrete worked protocols for stochastic algorithm comparison.
  *Limitation:* MD; the worked numeric examples not re-read.
- **[ST8] Arcuri & Briand (2014)**, *A Hitchhiker's Guide to Statistical Tests for Assessing
  Randomized Algorithms in Software Engineering*, Software Testing, Verification & Reliability
  24(3):219–250 (print 2014; Crossref first-issued shows 2012 online-first).
  DOI [10.1002/stvr.1486](https://doi.org/10.1002/stvr.1486) — **MD** (record verified
  2026-09-02; note the Crossref year is the online-first year — cite with the print year 2014).
  *Claim supported:* the SE-randomized-algorithms doctrine: repeat runs, assess stochastic
  algorithms with a significance test **and an effect size together** (never p alone), and
  report number of runs.
  *Limitation:* MD; the paper's concrete run-count recommendations (e.g., specific n) must come
  from a full-text pass before being cited numerically.

**Synthesis (this thesis).**
1. **Current gap.** `run_all.py aggregate` is deliberately anti-"significance theater": it uses
   Wilson CIs on tie rates (defensible) and an ad-hoc z = (mean − greedy)/SD label
   (`z ≥ 2 ⇒ "significant"`) — the latter is NOT an inferential test (greedy is deterministic,
   so there is no pairing; the z is a dimensionless dispersion fact and must be renamed, e.g.
   "dispersion ratio", or replaced). Where true pairing exists — e5 full vs no-day-destroy over
   the SAME 30 seeds on the D=2 cell; e3 λH levels over the same 30 seeds; e7 budget control —
   **[ST1]+[ST4] per seed pair, and [ST2]+[ST6] across λH levels, is implementable in <100
   stdlib lines** and finally discharges the proposal §9 "Wilcoxon signed-rank vs. strongest
   baseline" promise.
2. **Ties reality check.** The paper's choice to avoid a signed-rank test on exact-vs-heuristic
   gaps (aggregate comment: >90% zero diffs) is *correct instinct* — a signed-rank test on
   nearly-all-zero differences is vacuous; [ST4]'s explicit ½·P(X=Y) tie mass is exactly the
   right effect-size vehicle there (A12 ≈ 0.5 = parity; the distance 2·A12−1 is a signed,
   interpretable tie-aware effect size).
3. **Unit of analysis.** Keep the aggregate table's own convention — the independent unit is the
   generator draw / instance, not the seed row; pooled seed-level tests would be
   pseudoreplication for fixed-instance comparisons and illegitimate under [ST5]'s framing.


### 1d. Exact-verification methodology: witness-checking precedent for the independent checker

**Source facts.**

- **[WC1] Goldberg & Novikov (2003)**, *Verification of Proofs of Unsatisfiability for CNF
  Formulas*, DATE 2003, pp. 886–891.
  DOI [10.1109/DATE.2003.1253718](https://doi.org/10.1109/DATE.2003.1253718) — **MD** (Crossref
  verified 2026-09-02 via title search).
  *Claim supported:* the original "solver emits a checkable proof trace; a *separate*, much
  simpler verifier knows the unsat claim" architecture — the ancestor of all clausal-proof
  formats.
  *Limitation:* MD; the RUP details are body content.
- **[WC2] Heule, Hunt, Wetzler (2013a)**, *Trimming while Checking Clausal Proofs*, FMCAD 2013,
  pp. 181–188. DOI [10.1109/FMCAD.2013.6679408](https://doi.org/10.1109/FMCAD.2013.6679408)
  — **MD** (Crossref verified 2026-09-02).
  **[WC3] Heule, Hunt, Wetzler (2013b)**, *Verifying Refutations with Extended Resolution*,
  CADE-24, LNCS 7898:345–359.
  DOI [10.1007/978-3-642-38574-2_24](https://doi.org/10.1007/978-3-642-38574-2_24) — **MD**.
- **[WC4] Wetzler, Heule, Hunt (2014)**, *DRAT-trim: Efficient Checking and Trimming Using
  Expressive Clausal Proofs*, SAT 2014, LNCS 8561:422–429.
  DOI [10.1007/978-3-319-09284-3_31](https://doi.org/10.1007/978-3-319-09284-3_31) — **MD**
  (Crossref verified 2026-09-02).
  *Claim supported:* DRAT-trim is the canonical efficient checker for DRAT proofs — the deployed
  tool every SAT-competition solver's certificate must survive.
  *Limitation:* MD; the theorem-level content (RAT clause soundness) must not be quoted without
  full text.
- **[WC5] SAT Competition 2024 — official UNSAT-certificate rules.**
  <https://satcompetition.github.io/2024/output.html> (with track rules at
  [PR9], `/tracks.html`) — **FT** (fetched 2026-09-02).
  *Claim supported (page text, verbatim-level):*
  (i) Main-track solvers are **required to provide certificates in both SAT and UNSAT cases**;
  (ii) "The proof format of this SAT Competition is the same as in 2014, i.e., DRAT," backwards
  compatible with RUP and DRUP;
  (iii) a binary DRAT variant is supported "because a few runs produced proofs of over 100 GB"
  in 2014;
  (iv) the proof is written to `proof.out` and passed to an external verifier — i.e., the
  checkable-witness contract: solver emits witness; independent checker consumes instance +
  witness; checking is cheaper and separate from solving.
  *Limitation:* rules-of-a-competition, not an academic evaluation norm; used as *practice
  precedent* for the trust model, not as a statistical or optimization-method source.
- **[WC6] McConnell, Mehlhorn, Näher, Schweitzer (2011)**, *Certifying algorithms*, Computer
  Science Review 5(2):119–161.
  DOI [10.1016/j.cosrev.2010.09.009](https://doi.org/10.1016/j.cosrev.2010.09.009) — **MD**
  (Crossref verified 2026-09-02).
  *Claim supported:* the program-level statement that algorithms should produce
  *certificates* checked by a separate, simpler checker — the theoretical frame for why an
  independent checker is the *right* architecture for this thesis, not an incidental feature.
  *Limitation:* MD; the survey's exact characterization of checker property requirements
  (soundness/completeness, witness design) is full-text material.
- **[WC7] Applegate, Bixby, Chvátal, Cook, et al. (2009)**, *Certification of an optimal TSP
  tour through 85,900 cities*, Operations Research Letters 37(1):11–15.
  DOI [10.1016/j.orl.2008.09.006](https://doi.org/10.1016/j.orl.2008.09.006) — **MD** (Crossref
  verified 2026-09-02 via title search; NB the page-guess `10.1016/j.orl.2009.07.002` would have
  cited the wrong paper entirely — see §4.2).
  *Claim supported:* adjacent-optimization-field precedent for *certifying* an optimization
  result's optimality with an independently checkable bound computation, not merely running a
  strong solver once.
  *Limitation:* MD; the LP-relaxation certification mechanics are body content.

**Synthesis (this thesis).**
1. **The repo's architecture matches the established witness pattern.** Independent feasibility
   checking of emitted itineraries (`spip.check`, code-disjoint from search) is the exact
   analogue of the [WC1]–[WC5] pipeline: instance + produced plan in, replayed verdict out, with
   the certified object explicitly narrower than the solver's internal computation. The paper may
   say "in the witness-checking tradition of [WC6]/[WC1–WC5]" — it may NOT claim "verification"
   in the formal-methods sense (the checker is itself unverified code; see §3, item V2).
2. **Certified infeasibility is the strong analogue of UNSAT — and the repo's own rule mirrors
   [WC5](i):** the checker passes `"plans": []` / `status: "infeasible"` only with (a) the exact
   solver's `complete` marker or (b) a static proof it can derive itself (mandatory.pair
   contradiction). This is exactly DRAT-thinking: no certificate, no claim. Keep, and cite as
   deliberate design lineage.
3. **The remaining gap vs. the precedent is proof production.** A DRAT-style witness for the
   exact enumerator per se (a compact trace that would let the checker re-verify an optimality
   claim *without* trusting the enumerator) is not implemented and is not required for a master's
   thesis — but the *limits* of the current certification (`complete` is a trusted marker, not a
   checkable proof: SPEC_CORE §7's own words) should be stated in exactly those terms, with
   [WC5]–[WC6] as the standard the design approaches but does not reach.
4. **Canonical-schedule scope note (needed in the paper):** exactness holds over canonical
   earliest-departure schedules only (SPEC_CORE §6, Proposition-1 scope with the F7 caveat);
   this belongs in the evaluation chapter next to the checker semantics — the verifier verifies
   a declared search space, nothing more; same honesty discipline as [WC5]'s explicit format
   pinning.


### 1e. Ablation design norms

**Source facts.**

- **[AB1] Fawcett & Hoos (2016)**, *Analysing differences between algorithm configurations
  through ablation*, Journal of Heuristics 22(4):431–458.
  DOI [10.1007/s10732-014-9275-9](https://doi.org/10.1007/s10732-014-9275-9) — **MD** (Crossref
  verified 2026-09-02; Crossref first-issued 2015 = online-first; cite with print issue 22(4),
  2016).
  *Claim supported:* the standard methodological reference for *ablation analysis* —
  attributing performance differences to individual configuration components by controlled
  stepwise modification between two configurations (source ↔ target), rather than
  one-at-a-time toggles with no ordering.
  *Limitation:* MD this round; the specific ablation-path construction and its validation
  experiments must be checked in the full text before the procedure is described as "follows
  Fawcett & Hoos" — until then, cite as the design's reference class, not its recipe.
- **[AB2] Pisinger & Ropke (2010)**, *Large Neighborhood Search*, in *Handbook of
  Metaheuristics* (2nd ed.), pp. 399–419.
  DOI [10.1007/978-1-4419-1665-5_13](https://doi.org/10.1007/978-1-4419-1665-5_13) — **MD**
  (Crossref verified 2026-09-02).
  *Claim supported:* reference for LNS/ALNS design axes (destroy/repair families, adaptive
  weighting, SA-style acceptance) — the vocabulary in which the e5/e5x/e7 arms are stated.
  *Limitation:* MD; guidance is chapter-level, not experiment-protocol-level.
- **Already in-repo:** ALNS operator-design and removal/repair experiment precedent at **FT**
  depth in S6 (Ropke & Pisinger 2006), incl. its operator sensitivity analyses
  (RESEARCH_NOTES claim-map #7); DOE-based parameter tuning at **FT** depth in S2 (Gunawan
  2017), plus its *contrast* status in METHOD_EVIDENCE §6 item 2 (our ALNS is hand-set; never
  claim tuning). Ablation vocabulary and normative framing for THIS thesis are set by [AB1];
  the domain precedent for which operators are worth ablating comes from S6/S2.

**Synthesis (this thesis).**
1. **The repo's ablation structure is already close to [AB1]'s spirit:** e5 = single-component
   Δ (destroy_day removed) plus the combined arm `no-worst-day-machinery` (objective term AND
   operator off together) — that combined arm is the correct way to separate a mechanism's
   two instantiations rather than confounding them. Keep it; frame it as a two-stop ablation
   path: full → operator-off → objective-off(+operator-off).
2. **What is missing for an [AB1]-grade story:** ablation of the *adaptive weighting* itself
   (LNS vs ALNS: `--no-adaptive` exists in the CLI) and of the SA acceptance; adaptivity is the
   'A' in ALNS, so a fairness-aware-ALNS paper without an adaptivity-off arm has a defensibility
   hole a reviewer will find. Proposal §9 names it (`adaptive weights on/off (LNS vs. ALNS)`);
   the driver does not run it. Add as a new arm using the existing flag (minimal, see §3 P3).
3. **Repair-side ablation exists only implicitly** (regret-k set is fixed); proposal §9's
   "repair = greedy vs. regret-k" is unimplemented in arms. Lowest-cost design: reuse the e5
   arm machinery with `repair_ops=("greedy",)` and `=("regret2",)`-style parameters.
4. Never phrase ablations as "proving" a mechanism — [AB1] supports *attribution of observed
   differences* along a stated path; the paper should report effect + CI + (per §1c) paired
   test per arm, under one fixed budget.


## 2. Validity threats specific to this thesis (internal vs. external)

### Anchoring source facts

- **[VT1] Haklay (2010)**, *How Good is Volunteered Geographical Information? A Comparative
  Study of OpenStreetMap and Ordnance Survey Datasets*, Environment and Planning B 37(4):682–703.
  DOI [10.1068/b35097](https://doi.org/10.1068/b35097) — **AB** (Crossref incl. abstract,
  2026-09-02).
  *Claim supported:* OSM positional accuracy has been empirically benchmarked against national
  mapping-agency data with favorable quality under a "many-contributors" effect — supports
  treating *coordinates/geometry* as reasonably trustworthy.
  *Limitation:* the study is positional-accuracy-centric and dated (2010, UK); it says nothing
  about attribute completeness (hours, fees, accessibility) — the exact fields the pilot must
  synthesize (see PROVENANCE truth table: raw `opening_hours`/`wheelchair` are present but
  sparse, and *not used*).
- **[VT2] Girres & Touya (2010)**, *Quality Assessment of the French OpenStreetMap Dataset*,
  Transactions in GIS 14(4):435–459.
  DOI [10.1111/j.1467-9671.2010.01203.x](https://doi.org/10.1111/j.1467-9671.2010.01203.x)
  — **AB** (Crossref incl. abstract, 2026-09-02).
  *Claim supported:* semantic attribute completeness/heterogeneity across regions is the known
  weak axis of OSM-type VGI — directly bounds how far "real OSM data" can carry external
  validity.
  *Limitation:* France, 2010; regional bias likely better now in tourist cores; treat as the
  documented risk pattern, not a measurement of Hoàn Kiếm.
- **[VT3] Mo & Walrand (2000)**, *Fair end-to-end window-based congestion control*, IEEE/ACM
  Transactions on Networking 8(5):556–567.
  DOI [10.1109/90.879343](https://doi.org/10.1109/90.879343) — **MD** (Crossref verified via
  title search 2026-09-02; **note: the commonly propagated DOI `10.1109/90.841343` failed
  verification — use 10.1109/90.879343**, see §4.2).
  *Claim supported:* origin of generalized proportional/α-fair utility — the formal family any
  fairness-weighting argument can be referenced to when motivating the worst-member/worst-day
  max-min objective.
  *Limitation:* networking context; fairness interface for tourism is an analogy, and α-fairness
  ≠ group-recommender least-misery — in-repo FT anchors for the latter are already in place
  (M5/M6/[39], do not re-verify).
- **[VT4] Castells, Hurley, Vargas (2015)**, *Novelty and Diversity in Recommender Systems*
  (Handbook chapter), 2nd ed., pp. 881–918.
  DOI [10.1007/978-1-4899-7637-6_26](https://doi.org/10.1007/978-1-4899-7637-6_26) — **MD**
  (Crossref verified 2026-09-02; note `..._10` is the Tintarev & Masthoff chapter — different
  chapter, see §4.2).
  *Claim supported:* diversity is a family of construct choices, not a single index —
  legitimizes (and bounds) the thesis's choice of Jaccard distance over (place, day) assignment
  pairs as one declared operationalization among several.
  *Limitation:* MD; chapter taxonomy must be re-read before enumerating specific rival metrics.
- **[VT5] Vargas & Castells (2011)**, *Rank and relevance in novelty and diversity metrics for
  recommender systems* (RecSys 2011), pp. 109–116.
  DOI [10.1145/2043932.2043955](https://doi.org/10.1145/2043932.2043955) — **MD** (Crossref
  verified 2026-09-02).
  *Claim supported:* identity-level anchor for "rank/relevance-aware diversity is the studied
  alternative"; useful when justifying why a set-based floor is *simpler but cruder*.
- **[VT6] Shani & Gunawardana (2011)**, *Evaluating Recommendation Systems* (Handbook chapter),
  pp. 257–297. DOI [10.1007/978-0-387-85820-3_8](https://doi.org/10.1007/978-0-387-85820-3_8)
  — **MD** (Crossref verified 2026-09-02).
  *Claim supported:* identity-level anchor for the general properties of recommender evaluation
  (efficacy dimensions beyond accuracy); context for treating diversity-as-coverage-style
  constructs cautiously.
- **[VT7] Determinism/stochasticity doctrine** — already covered: [PR8] best-practices for
  comparison (MD), [ST8] randomized-algorithm testing (MD), and the repo's own REV2 determinism
  tooling (`reverify_full_grid.py`, 1e-9 row diffs) document the seeded-determinism side.

### Threat analysis (synthesis; repo facts, not source claims)

**Internal validity.**

1. **Synthetic semantic layer over real geometry (labeling is done; validity cost remains).**
   PROVENANCE truth table: identity/coordinates = real OSM (ODbL); preferences, time windows,
   fees, capacities, fatigue, travel buckets, money budget = deterministic synthetic
   (SHA256(osm_id|member|field|seed)). The integrity rule is exemplary, but *inference* from
   synthetic fields to deployment claims is bounded by construction: nothing in e2–e7 can show
   the model behaves well on *elicited* preferences or real opening-hours data. Mitigation in the
   text: scope claims to "realistic-geometry synthetic workload"; cite [VT2] for why a
   synthetic layer is currently unavoidable for hours/fees/accessibility; [VT1] for why the
   geometry half is defensible.
2. **Seeded determinism ≠ robustness.** Deterministic SHA256-derived fields and fixed seeds are
   a reproducibility device (and are properly re-verified by `reverify_full_grid.py`), but
   answer a different question than "is the pipeline insensitive to the synthetic field draw."
   A second full grid generated with a *different instance seed family* (the builder's
   `--seed` arg exists: Quick-start uses 20260827) and reported as a robustness replicate is
   the cheap reply. (This is distinct from ALNS run-seeds, already swept.)
3. **Fairness weight calibration.** λ_H/λ_D are swept (e3) but the choice of
   normalized-utilitarian-plus-max-min form is structural; [VT3]-lineage α-fairness shows the
   family is standard, nowhere that this instance of it is calibrated to human fairness
   judgments — a stated limitation (already in proposal §10), do not upgrade the claim.
4. **Unit-of-analysis conflation risk (fixed in aggregate, watch it in arms):** e5/e5x/e7 use
   5–30 seeds on *one* cell; inference is about that cell. The e1 aggregate convention
   (independent unit = generator draw) is correct for instance claims (§1c.3) — carry the same
   discipline into the ablation chapter for those single-cell arms: report "on cell X",
   never "in general".

**External validity.**

5. **Single-metro pilot.** One bbox (Hoàn Kiếm, Hanoi; 0.02° square; 61 named POIs + 367
   hotels). No second-city replicate exists in the repo. Defensible framing: pilot = internal
   demo of the pipeline on real geometry; all generality claims must ride on the reduction tests
   (§1a) + synthetic generator, not the pilot. A second Overpass fetch is a one-script change
   (bbox + QUERY reuse) — LOW effort, HIGH credit (removes the "one neighborhood" objection).
6. **Canonical-schedule scope of exactness.** SPEC_CORE §6 scope note (canonical
   earliest-departure schedules; F7 caveat with ψ>0 under departure-dependent durations; L2
   tie mis-ranking possible) + METHOD_EVIDENCE §4 Proposition-1 fix. Consequence: the exact-vs-
   heuristic agreement tables certify *canonical-class* optima — already the paper's wording —
   and this must stay linked to the checker/e1 tables wherever they appear (currently true in
   the generated captions; keep verbatim).
7. **Small-instance envelope.** e1/e1d2 cover n ≤ 10, D ≤ 2; S9/S1 (FT/AB) record exact methods
   stall at ~30–100 vertices classically, so the envelope is proportionate but *thin* — gap-to-
   optimum claims live only inside it; outside it, ALNS-vs-classical claims are impossible by
   construction (and METHOD_EVIDENCE §6 forbids state-of-the-art claims).
8. **Jaccard-over-(place,day) diversity choice.** Set-based, order-insensitive, uniform weight;
   [VT4]–[VT6] place it as one defensible operationalization. Construct-validity threat: two
   plans differing only in intra-day order score Δ=0 even if qualitatively different for a
   traveler; conversely day-swaps of the same set score Δ=1. Mitigation: the e4 frontier
   already reports utility-vs-floor trade-offs (so the reader sees the cost of the declared
   construct); a one-paragraph threat discussion citing [VT4] + the SPEC_CORE F9 definition
   suffices; no new experiments required.
9. **Checker is "independent" in the engineering sense only.** Code-disjoint replay within one
   repo, one ecosystem, one author pool; the infeasibility certificate trusts an enumerator-set
   marker (schema-checked, not re-derived — SPEC_CORE §7). Versus the [WC5] norm (external
   verifier, published checker), the residual risk is systematic evaluator/checker bug-sharing
   via SPEC_CORE §2/§4 semantics. Mitigation paths: §3 items 10–11 (an explicit certification-semantics box; a
   negative-fixture meta-test of the checker); at minimum, say this explicitly in threats (the thesis earns points by
   owning the gap with [WC6] as the yardstick).


## 3. What must change in `experiments/` to meet a defensible thesis evaluation bar

Current state (verified by reading `experiments/run_all.py`, `spip/alns.py`, `SPEC_CORE.md`,
`data/PROVENANCE.md`, 2026-09-02): per-row pinned checker audits; 30-seed budgets on the main
arms (e1/e2/e3/e5); tie-aware reporting with Wilson CIs *and an explicit anti-significance-theater
stance*; deterministic re-verification tooling (`reverify_full_grid.py`, 1e-9); iteration-adaptive
budget `min(2000, max(1500, 40·n·D))`; **no** external benchmark phase, **no** rank tests,
**no** performance/data profiles, iteration budget not recorded as a column, e4/e5x/e7 at 1–5
seeds, one-cell ablations, single metro.

Ground rules for any change: keep every forbidden claim in METHOD_EVIDENCE §6 out of reach
(no state-of-the-art claims; no CP-SAT timing claims; no "tuned" claims); all new rows pass the
pinned checker; every change is computable from existing machinery or tiny add-ons.

### P0 — cheapest strong correctness argument (proposal §9 already promises it; not implemented)

1. **Benchmark reduction phase (new `phase_e0` in `experiments/run_all.py`).** Fetch the
   Righini–Salani TOPTW sets with **published optima** from [BM1] (c-r-rc-100-50/100-100,
   pr01-10); snapshot instance files + best-known table + fetch date in-repo; implement a
   TOPTW→spip-instance translator with **N=1, features off** (single party member, λ_H=λ_D=0,
   no capacity/fatigue/categories; Solomon-derived windows); assert exact parity on the small
   end and bounded-gap heuristics on the large end. This converts the thesis's strongest
   correctness argument from *proposed* to *done*, anchors external realism (S9: benchmarks are
   single-city-like) and requires [BM3] full-text pass first for window/budget semantics.
   Cost: days. Without it, §2.5 (multi-metro) stays the *only* realism witness.
2. **Record the budget in every row.** Add `max_iter` (and, for exact, `time_limit`) as CSV
   columns in `run_one`/`alns_arm_row`; state the budget line in every caption ([PR2]/[PR9]
   norm: budget-explicit). One-line diff per phase; aggregation already reads from CSVs.
3. **Retire the ad-hoc "significant" z label** in the e2 aggregate block. Rename to
   "dispersion ratio vs. deterministic baseline" (it is not a test) OR replace by proper
   two-sample tests per §1c. The label as-is is the single most attackable stats artifact in
   the pipeline ([ST8] norm: test + effect size, or neither).

### P1 — statistical defensibility of the arms that already run

4. **Paired Wilcoxon + Vargha–Delaney A12 in `aggregate`** for e5 (full vs no-day-destroy, same
   30 seeds) and e3 (adjacent λ_H levels, same 30 seeds). Deterministic baselines (greedy/local)
   keep CI-only reporting — already the repo's correct instinct. stdlib-only (<100 lines),
   stdlib CIs; the tie-degeneracy caveat is handled by A12's explicit tie mass ([ST4]).
   Discharges proposal §9's Wilcoxon promise where a true pairing exists.
5. **Friedman omnibus (then Holm-corrected pairwise follow-ups) across the λ_H sweep** when
   more than two levels are compared at once ([ST2]/[ST5]/[ST6]) — footnote-level implementable
   next to (4).
6. **Performance-profile figure** ([PR1]) on the e1 gap columns across methods (ρ_s(τ) with τ =
   gap multiplier) — pure CSV→matplotlib work; adds the cross-instance summary the field expects
   instead of mean-only tables. Keep mean rows too (they are not wrong, just incomplete).

### P2 — coverage of known single-point weaknesses

7. **Seed-count asymmetries to minimum viable levels.** e4 small-part: 1 run per (method, dmin)
   — raise pilot part to 30 seeds (match e2) and small part to ≥10; e5x arms: 5 → 30 seeds on
   at least the n=60 cell; e7: 5 → ≥15 seeds (compute control at 10k iterations is the most
   plausible reviewer complaint; 15+ paired seeds + A12 is the reply). All are parameter
   changes in phase constants with pinned audits inherited.
8. **Adaptivity-off (−A) ablation arm.** `spip/solve.py` exposes `--no-adaptive`;
   `alns_solve(adaptive=False)` exists. Add an `lns-no-adaptive` arm to E5_ARMS on the D=2 cell
   (30 seeds) — closes the "A in ALNS never ablated" hole at near-zero code cost (§1e.2).
9. **Second-metro replicate.** Reuse `data/fetch_overpass.py` with one new bbox (a second
   city district), rebuild the pilot grid with the same builder/seed discipline, re-run e2/e3
   on it. Turns §2.5's single-metro threat into an answered question. No new analysis code —
   the phases are instance-path-driven.

### P3 — verification-depth hardening (own the gap or close it)

10. **Certification-semantics box in the evaluation chapter** (text-only change): state exactly
    what `spip.check` certifies (F1–F9 replay under pinned requests; infeasibility only via
    complete-marker or static proof), and name the residual trust in the enumerator's marker —
    with [WC5]/[WC6] as the stated standard the design approaches. Zero code; removes the one
    overclaim a verification-literate examiner could press.
11. **Optional: independent cross-check of the checker on one artifact.** E.g., a second,
    separately authored replay of one emitted plan (or a mutation corpus of deliberate F1–F9
    violations with known-verdict pins) run against `spip.check` as a meta-test suite — the
    DRAT lesson ([WC4]: the checker is small enough to be trusted *because* it is small and
    separate) applied one level up. `tests/` already hosts negative fixtures
    (tense/prune-oracle tests); enumerate one per F-constraint class if missing.
12. **Do not chase DRAT-grade proof production** for the enumerator inside the thesis: out of
    scope, high cost, and the honesty note in (10) already meets the bar for a master's thesis.

### Sequencing rationale (why this order)

P0 items are correctness-definitional (the reduction test is the only external ground truth in
reach); P1 items defend what is already measured (statistics of existing tables — the lowest
remaining defensibility gap per effort); P2 items widen the empirical base where reviewers will
measure it (seeds, the missing A-ablation, second metro); P3 items convert the verification story
from implicit to stated. Everything above is config/CSV/aggregate-level work except P0.1 (the
translator + snapshot) — roughly ordered from "claim-level risk" to "polish".


---

## 4. Verification ledger

### 4.1 Coverage matrix (this file)

| Question (caller spec) | Sources | Deepest level this round | Residual gap |
|---|---|---|---|
| (1a) OP/TOP/TOPTW instance standards | BM1–BM8 + in-repo S1/S2/S5/S9 | FT (BM1 catalogue page); AB (Solomon); MD (origin papers) | BM3 full text (= the set-derivation semantics) is the gating pass before any reduction test goes live |
| (1b) Protocol norms: seeds/mean-vs-best/budgets/profiles | PR1–PR9 | AB (PR2, PR4, PR7); FT (PR9); MD (PR1, PR3, PR5, PR6, PR8) | PR1/PR8 full-text pass for formula-level quoting |
| (1c) Wilcoxon / Friedman / Holm / A12 | ST1–ST8 | AB+ (ST5, ST6 — open JMLR); AB (ST4); MD (ST1–ST3, ST7, ST8) | Holm 1979 body never fetched (MD); thresholds of A12 not quotable |
| (1d) Witness-checking precedent (DRAT etc.) | WC1–WC7 | FT (WC5 official rules); MD (WC1–WC4, WC6, WC7) | theorem-level DRAT soundness must not be quoted (MD) |
| (1e) Ablation design | AB1–AB2 + in-repo S6/S2 (FT) | FT for domain precedent (S6/S2); MD for the ablation-procedure reference (AB1) | AB1 full-text pass before "follows Fawcett & Hoos" phrasing |
| (2) Validity threats: VGI/OSM, fairness form, diversity construct | VT1–VT6 (+ repo PROVENANCE/SPEC_CORE, FT) | AB (VT1, VT2); MD (VT3–VT6) | all threat mitigations are text-level except §3 items 7–9 |

### 4.2 Corrections vs. circulating references (delta, must propagate)

1. **[resolved] "KU Leuven MIM catalogue"** — the carried citation (RESEARCH_NOTES claim-map
   #28, THESIS_PROPOSAL §9 benchmark bullet "[18]") is the live page
   `https://www.mech.kuleuven.be/en/cib/op`, titled *The Orienteering Problem: Test Instances —
   Division MIM* (MIM = the KU Leuven Mech.Eng. division hosting it). Now FT-verified
   (2026-09-02). It hosts OP/TOP/TOPTW sets incl. TOPTW sets **with published optima** and the
   derivation note (Solomon 1987 + multi-depot VR data). Cite by this name/URL; drop "catalogue"
   wording.
2. **[upgraded] Souffriau et al. 2013 (MC-TOP-MTW)** — from "carried, not re-verified"
   (claim-map #27) to **AB**: Crossref record (10.1287/trsc.1110.0377) matches: Transp. Sci.
   47(1):53–63, abstract present.
3. **[fixed] Mo & Walrand (2000) DOI.** Commonly propagated `10.1109/90.841343` does NOT
   resolve to this paper in Crossref (lookup failed, 2026-09-02). Verified record:
   **10.1109/90.879343**, IEEE/ACM Trans. Networking 8(5):556–567. If any draft cites
   ...841343, fix.
4. **[fixed] Applegate et al. (2009) Concorde-certification DOI.** Page-guess
   `10.1016/j.orl.2009.07.002` resolves to an unrelated Kannan–Rademacher paper; the
   certification paper is **10.1016/j.orl.2008.09.006**, ORL 37(1):11–15.
5. **[fixed] Castells/Hurley/Vargas handbook chapter.** `10.1007/978-1-4899-7637-6_10` is
   Tintarev & Masthoff's *Explaining Recommendations*; the novelty/diversity chapter is
   **10.1007/978-1-4899-7637-6_26** (2nd ed.; 3rd ed.: 10.1007/978-1-0716-2197-4_16).
6. **[fixed] Johnson (2002) DIMACS chapter.** `10.1090/dimacs/059/10` is **Moret**, *Towards a
   discipline of experimental algorithmics*; Johnson's guide is **10.1090/dimacs/059/11**
   (pp. 215–250). Both valid; do not swap.
7. **[caveats] Year conventions.** Arcuri & Briand: cite as 2014 (print, STVR 24(3)); Crossref
   shows 2012 online-first. Fawcett & Hoos: cite 2016 print (J. Heuristics 22(4)); Crossref
   online 2015. Crossref year ≠ citation year for these two.
8. **[caveats] Holm (1979)** has no Crossref DOI found this round; official record = JSTOR
   stable <https://www.jstor.org/stable/4615733> (bot-gated to automated fetch on 2026-09-02;
   MD). Note: Scand. J. Stat. has no DOI for that volume in practice — JSTOR URL is canonical.
9. **[caveats] Cordeau et al. 1997 DOI** contains shell/URL-sensitive characters
   (`10.1002/(SICI)1097-0037(199709)30:2<105::AID-NET5>3.0.CO;2-G`); percent-encode when
   scripting (naive Crossref GET fails).

### 4.3 Verification mechanics used this round (reproducible)

- Crossref: `GET https://api.crossref.org/works/<doi>` (identity fields checked); title-search
  fallback: `GET /works?query.bibliographic=...` when the guessed DOI failed (caught #4 and #6
  above — this is why guesses are verified, not trusted).
- Official pages fetched with a browser UA and content-checked for keywords (JSTOR returned a
  client-challenge → MD; dblp likewise bot-gated and therefore not used).
- All fetches: 2026-09-02. No repository file other than this one was modified.

### 4.4 Open items for the next (full-text) pass — ordered

1. BM3 (Vansteenwegen et al. 2009) full text: TOPTW derivation semantics — gates P0.1.
2. AB1 (Fawcett & Hoos) full text: ablation-path procedure — gates §1e phrasing.
3. PR8 (Beiranvand et al. 2017) full text: per-item best-practice checklist audit of the
   pipeline.
4. PR1 (Dolan & Moré) and PR2 (Moré & Wild) full texts: formula-level definitions for the
   profile figures (PR2 is paywalled; PR1 Springer paywalled — library access needed).
5. ST5/ST6 full PDFs (open access, unblocked): exact CD-test definitions before equation-level
   use.
6. WC4 (DRAT-trim) full text only if the paper quotes soundness arguments (not needed for the
   practice-precedent claim).

---

*End of draft. All external identifiers above were verified against live primary records on
2026-09-02; anything depth-labeled MD is identity-level only.*
