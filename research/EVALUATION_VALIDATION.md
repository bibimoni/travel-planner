# Evaluation & Validation — evidence map for the SPIP thesis

**Companion to:** `research/THESIS_BASELINE.md` (topic baseline) — this note is the evaluation
half. Covers (A) the optimization layer, (B) the Agentic-AI layer, (C) UX and business
validation.
**Research/verification date:** 2026-09-02. Depth convention: **FT** full text/official page read;
**AB** official abstract read; **MD** record verified only. "Synthesis" marks our conclusions, not
source claims.

---

## 1. Optimization-layer evaluation (solver core)

### 1.1 Benchmarks exist; the reduction test is the top missing piece

- The **KU Leuven Division MIM catalogue** (https://www.mech.kuleuven.be/en/cib/op, FT) hosts the
  standard OP/TOP/TOPTW instance families: Tsiligirides and Chao OP/TOP sets, and the
  Righini–Salani TOPTW sets (c-r-rc, pr01–10) **with published optimal solutions** — the exact
  ground truth an optimality regression test needs. Provenance: Solomon 1987 VRPTW (AB) and the
  Cordeau 1997 multi-depot family (MD), per Vansteenwegen et al. 2009 (MD) [S-K1–K7].
- The proposal's reduction test (features off ⇒ reproduce published optima) is **promised in
  THESIS_PROPOSAL §9 but no `experiments/run_all.py` phase implements it** — the single largest
  correctness gap. The Righini–Salani sets (published optima) are the natural first tranche;
  a full-text pass on Vansteenwegen 2009 for window/budget semantics is a prerequisite [S-K7].

### 1.2 Protocol norms the pipeline almost meets

- Budget-explicit, tolerance-explicit evaluation is the norm (data profiles, Moré & Wild 2009
  [S-K9, AB]; SAT Competition PAR-2 with fixed resource limits, official rules FT [S-K11]).
  `run_all.py` adapts iterations implicitly (`40·n·D` rule) but **does not record `max_iter` as
  a CSV column** — must add so comparable-per-cell is auditable [Synthesis-P0].
- Best-of vs mean must be labeled whenever it appears (Barr et al. 1995, Beiranvand et al. 2017
  [S-K8, S-K10]); mean-over-30-seeds on e1–e3/e5 is fine; e4 (1 seed) and e5x/e7 (5 seeds) are
  the weakest cells [Synthesis-P2].
- Performance profiles (Dolan & Moré 2002 [S-K8]) are implementable from existing gap columns —
  pure CSV→figure work, adds the cross-instance summary instead of mean-only tables.

### 1.3 Statistics: the one attackable artifact

- The e2 aggregate labels `z = (mean − greedy)/SD ≥ 2` as "significant". It is **not an
  inferential test** (greedy is deterministic, so there is no pairing) — rename to "dispersion
  ratio" or replace [Synthesis-P0]. Normative basis: test **and** effect size together, never p
  alone (Arcuri & Briand 2014 [S-K16, MD]).
- Where true pairing exists use **paired Wilcoxon signed-rank + Vargha–Delaney A12** (e5 full vs
  no-day-destroy, same 30 seeds; e3 λ_H levels) and **Friedman + Holm correction** across the
  λ_H sweep — all implementable in <100 stdlib lines, discharging the proposal §9 Wilcoxon
  promise [ST: Wilcoxon 1945; Friedman 1937; Holm 1979; Vargha & Delaney 2000, AB; Demšar 2006;
  García & Herrera 2008, AB+].
- Unit of analysis = generator draw/instance, not seed row (pooled seed-level tests would be
  pseudoreplication) — the existing aggregate convention is correct; keep it in ablation arms.

### 1.4 The independent checker has a citable lineage — name it

- Witness-checking tradition: Goldberg & Novikov 2003 → Heule/Hunt/Wetzler 2013 → DRAT-trim 2014;
  SAT Competition 2024 **requires certificates in both SAT and UNSAT cases, DRAT since 2014,
  proof written to proof.out and passed to an external verifier** (official rules, FT [S-K21]);
  McConnell et al. 2011 *Certifying algorithms* [S-K20]; Concorde TSP certification (Applegate
  et al. 2009) [S-K22].
- **Synthesis.** `spip.check` is exactly this pattern (instance + plan in, replayed verdict out;
  certified infeasibility only via the enumerator's `complete` marker or a static proof). The
  paper may say "in the witness-checking tradition" — but must state the residual: the checker
  is itself unverified code from the same repo/author pool, and `complete` is a trusted marker,
  not a checkable proof (SPEC_CORE §7). A one-paragraph certification-semantics box in the
  evaluation chapter closes this [P3].

### 1.5 Validity threats (all mapped to mitigations)

| Threat | Mitigation |
|---|---|
| Synthetic semantic layer over real OSM geometry | Scope claims to "realistic-geometry synthetic workload"; OSM geometry defensible (Haklay 2010), attributes sparse (Girres & Touya 2010) — currently unavoidable |
| Seeded determinism ≠ robustness | Re-run full grid with a different instance-builder seed family; report as robustness replicate |
| Single-metro pilot (Hoàn Kiếm) | Second Overpass bbox reuse — one script change; claim generality via reduction tests, not the pilot |
| Canonical-schedule scope of exactness | Keep "canonical-class optimum" wording linked to e1 tables (already true) |
| Jaccard-over-(place,day) is one of several diversity constructs | State the e4 frontier already prices the chosen construct; cite Castells/Hurley/Vargas 2015 taxonomy; no new experiment |

### 1.6 Ablation gap a reviewer will find

`--no-adaptive` exists in the CLI but **no run ablates the "A" in ALNS**. Add an
`lns-no-adaptive` arm to e5 on the D=2 cell at 30 seeds — near-zero cost (Fawcett & Hoos 2016
ablation doctrine; S6/S2 FT precedents).

### 1.7 Prioritized change list for `experiments/`

- **P0:** TOPTW reduction phase (e0) with published optima; record `max_iter` per row; fix the
  z-label.
- **P1:** paired Wilcoxon + A12 on e5/e3; Friedman+Holm over λ_H; performance-profile figure.
- **P2:** seed fixes (e4 ≥30, e5x/e7 ≥15–30); adaptivity-off arm; second metro.
- **P3:** certification-semantics box; optional checker meta-tests on negative fixtures.

---

## 2. Agentic-layer evaluation (E0/E1/E2, RQ3)

### 2.1 What to measure mechanically vs with judges

- Machine-checkable → programmatic only: schema validity, F1–F9 pass rates, field-recovery
  accuracy, tool-call AST match — exactly the τ-bench "compare final database state to annotated
  goal state" doctrine and BFCL's AST+execution scoring [E6, E10].
- LLM judges only for open-ended explanation quality, and only with mitigations for documented
  pitfalls: **position bias** (reordering alone made Vicuna-13B "beat" ChatGPT on 66/80 queries
  with ChatGPT as evaluator — Wang et al., ACL 2024 [E2, AB]), **verbosity bias** (needed a
  length-controlled regression even in AlpacaEval — Dubois et al., COLM 2024 [E3, AB]),
  **self-preference** (LLMs score their own outputs higher than humans do — Panickssery et al.
  2024 [E4, AB]). Judge lineage: Zheng et al. 2023 [E1], G-Eval [E5], both AB.

### 2.2 Reliability metric: report pass^1 *and* pass^k

- pass^k is the τ-bench contribution (gpt-4o <50% task success, pass^8 <25% in retail —
  arXiv:2406.12045 [E6, AB]); lineage now extends τ² (dual-control, 2506.07982) → **τ³ (repo
  v1.0.1, July 2026, FT — grading change means results are not comparable across versions)** →
  SABER failure decomposition (2512.07850).
- **Harness ≠ model, with official evidence:** same gpt-4o on Airline scores pass^1 0.420
  (tool-calling) vs 0.325 (ReAct) — a ~10-point spread from scaffolding alone (τ-bench README,
  FT). Publish prompts, harness code, seeds, model versions; attribute results to the
  (model, harness) pair; keep E0 as the harness-free reference.

### 2.3 Tool-calling eval: BFCL lineage

V1 (AST+executable, 2,000 points) → V2 (live community functions) → V3 (multi-turn) →
**V4 (2025-07: web search, memory, format sensitivity)** (official gorilla.cs.berkeley.edu
pages, FT/AB). Map E2's tool metrics to AST-matched `solve`/`check` calls + solver-outcome
execution validity; V4's format-sensitivity axis justifies one prompt-format ablation.

### 2.4 Contamination warning for travel benchmarks

TravelPlanner's repo is public since **2024-01-01 with evaluation data and finetuning data in
the tree** (GitHub record, FT [E22]); its 0.6% GPT-4 figure predates exposure. Contamination is
documented practice-level risk (Sainz et al.; Jacovi et al.; Golchin & Surdeanu; hyper-τ rebuilt
domains with new brands/policies precisely to defeat memorization). **Use the repo's own
synthetic generator + seeds + a private canary split; state training cutoffs; treat public-set
scores as inflated upper bounds.**

---

## 3. UX and business validation

### 3.1 What n≈12–16 can support (computed from primary guidance)

| Claim | Support at n≈12–16 | Limit |
|---|---|---|
| Qualitative problem discovery | ≈99% at n=12 for p≈0.30 problems (Nielsen & Landauer 1993 model) | discovery ≠ severity ranking |
| Paired differences | only large effects (d=0.8 → ≈13 pairs; d=0.5 → ≈32, out of reach) | label "indicative, small-N" |
| Task success | 95% CI ≈ ±23 pp | no subgroup claims |
| SUS mean | ≈ ±10 points | coarse comparisons only |

Instruments (all MD — full-text pass needed before instrument claims): SUS (Brooke 1996),
NASA-TLX (Hart & Staveland 1988), ResQue (Pu/Chen/Hu 2011 + UMUAI 2012 follow-up),
trust-in-automation (Jian/Bisantz/Drury 2000). Cap at two instruments + behavioral metrics.
Within-subject, counterbalanced, same K itineraries in both arms [Lazar HCI-methods ch.;
Greenwald 1976].

**Honest precedent gap:** no located primary study compares a map+timeline itinerary view against
a ranked list of identical itineraries; nearest is Church et al., WWW 2010 "Map Trap" (map vs
text in mobile local search, MD). The proposal study is a small novel study, not a replication.
**Noted correction for the thesis bibliography:** Faulkner 2003 is *Behavior Research Methods,
Instruments, & Computers* 35(3):379–383 (commonly miscited).

### 3.2 Business validation ladder (honest, no market claims)

1. technical certification (checker pass on synthetic + published-instance reduction) — planned;
2. expert heuristic review + cognitive walkthrough (Nielsen & Molich 1990; Lewis et al. 1990) —
   cheap, next;
3. the small within-subject UX study — proposal §9;
4. open release of model/checker/benchmark for scrutiny.
Conjoint WTP (Green & Srinivasan 1978; Louviere/Hensher/Swait 2000) and A/B (Kohavi 2009/2013)
require a recruited panel or production traffic — **out of reach without inventory partners; no
such claims in the thesis.**

---

## 4. Source register

Full registers with DOIs, dates, and per-source limitations live in the two lineage drafts this
note consolidates: `research/EVAL_SOLVER_SOURCES.md` (solver-side: BM1–BM8, PR1–PR9, ST1–ST8,
WC1–WC7, AB1–AB2, VT1–VT7) and `research/EVAL_AGENTIC_SOURCES.md` (agentic/UX/business: E1–E52).
Both verified live on 2026-09-02 with the conventions above; the open-item lists there
(§4/§5) name the full-text passes that gate each specific numeric quote.

**Headline citations** (deepest ones, quoted in this note): KU Leuven MIM catalogue (FT);
Dolan & Moré 2002, Moré & Wild 2009 (10.1137/080724083, AB); Wilcoxon/Vargha–Delaney/Demšar/
García–Herrera statistics battery (AB/AB+); DRAT lineage + SAT Competition 2024 output rules
(FT); Zheng 2023 / Wang 2024 / Dubois 2024 / Panickssery 2024 judge pitfalls (AB); τ-bench
2406.12045 + τ³ repo v1.0.1 (AB/FT); BFCL V1–V4 official record (AB/FT); TravelPlanner repo
contamination record (FT); Nielsen–Landauer 1993, SUS, Jian trust scale (MD).

## 5. What this means for the thesis (one paragraph)

The optimization layer is one reduction-test implementation, one statistics cleanup, and a
handful of seed/budget fixes away from a defensible bar. The agentic layer should report
checker-counted feasibility, pass^1/pass^k, tool-call AST accuracy, and contamination-aware
benchmark choice — never an LLM judge for anything machine-checkable. The UX study can support
large-effect, small-N, counterbalanced claims only. Business validation stops at the
expert-review + pilot-ladder edge; no WTP or scale claims.
