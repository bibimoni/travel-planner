# EVALUATION & VALIDATION of the Agentic-AI layer and product/UX claims — primary-source evidence map (draft)

**Scope.** Evidence for the *evaluation and validation* of (1) the Agentic-AI layer (E0/E1/E2,
RQ3, RQ4) and (2) the product/UX and business claims (proposal §7, §9 UX study, baseline §6–§7).
Companion to — and extending, not duplicating — `research/THESIS_BASELINE.md` §5–6,
`THESIS_PROPOSAL.md` §7/§9, and `research/RESEARCH_NOTES.md`; the solver-side evaluation map is
`research/_KIMI_EVAL_DRAFT.md` (kept separate: that file covers benchmark instances, statistical
practice, and checker precedent; no overlap with the sources used here). Baseline items
[A1]–[A9], [B1]–[B11] and proposal [32]–[36] are cross-referenced, not re-verified.

**Method (this file).** Every external source was live-checked against its primary record on
**2026-09-02**: arXiv abstract pages, official GitHub repositories/READMEs, official benchmark
pages (gorilla.cs.berkeley.edu, taubench.com), ACL Anthology, Crossref, nngroup.com, hbr.org.
Depths (this note): **FT** = official page/repo/record read in full this session; **AB** =
official abstract read verbatim; **MD** = Crossref/bibliographic record verified (body
paywalled); **Synthesis** = this thesis's computation or design choice, never a source claim.
Paywalled journal/book bodies were not read — no result-level claim below rests on an unread
body; MD entries support identity/record-level claims only.

---

## 1. LLM/agent evaluation (E0/E1/E2, RQ3, baseline §5 architecture)

### 1.1 Programmatic checkers vs LLM-as-a-judge; documented judge pitfalls

| Documented pitfall | Original primary source | Verified content | Depth |
|---|---|---|---|
| Position bias | Zheng et al. 2023 [E1]; Wang et al., ACL 2024 [E2] | [E1] abstract names "position, verbosity, and self-enhancement biases, as well as limited reasoning ability"; [E2] abstract: rankings "hacked by simply altering their order of appearance" — Vicuna-13B "could beat ChatGPT on 66 over 80 tested queries with ChatGPT as an evaluator"; proposes multiple-evidence and balanced-position calibration | AB |
| Verbosity bias | Zheng et al. [E1]; Dubois et al., COLM 2024 [E3] | [E1] names verbosity bias; [E3] abstract: "preference for longer outputs remain[s] in existing automated evaluation metrics" — a regression debias was needed even in a production auto-evaluator | AB |
| Self-preference | Panickssery, Bowman, Feng 2024 [E4] | abstract: LLM evaluators "score their own outputs higher than others' while human annotators consider them of equal quality"; linear correlation between self-recognition capability and self-preference strength | AB |
| Where judging is legitimate | Liu et al., G-Eval [E5]; Zheng et al. [E1] | LLM judges proposed for open-ended/NLG tasks where reference-based metrics correlate poorly with humans; [E1] frames judging as a substitute for missing human-preference measurement; strong judges reached ≈80% human agreement on open-ended chat | AB |

The programmatic alternative is the field's own choice when outcomes are machine-checkable:

- τ-bench: "We employ an efficient and faithful evaluation process that compares the database
  state at the end of a conversation with the annotated goal state" [E6, AB].
- τ²-bench: task generator "programmatically creates diverse, verifiable tasks from atomic
  components" [E7, AB].
- BFCL scores function calls by AST structural match plus executable verification, not judge
  opinion [E10, FT].
- TravelPlanner already uses a programmatic constraint evaluator (baseline [A1]).

**Synthesis — decision rule for this thesis.** Everything with machine-checkable semantics —
instance-schema validity, F1–F9 micro/macro pass rate, per-field recovery accuracy, tool-call
(function, arguments) matching — is counted by the deterministic checker, exactly as baseline
§6.2 plans. LLM judges are admissible only for open-ended artifacts (explanation quality), and
then only with the documented mitigations: position-swap averaging [E1, E2], length
reporting/control [E3], anonymized model identity [E4], human spot-checks [E1]. Agent-as-a-Judge
[E8] shows even agentic evaluation must ground verdicts in artifacts and requirements — an
argument *for* the checker, not against it.

### 1.2 pass^k and the τ-bench lineage (repeated-run consistency)

| Benchmark (date) | Primary record | What it contributes | Depth |
|---|---|---|---|
| τ-bench (2024-06-17) | arXiv:2406.12045 [E6]; official repo + README leaderboard; taubench.com [E11] | defines **pass^k** (success over k repeated trials); user simulator + domain tools/policies; abstract: "even state-of-the-art function calling agents (like gpt-4o) succeed on <50% of the tasks, and are quite inconsistent (pass^8 <25% in retail)" | AB + FT repo |
| τ²-bench (2025-06-09) | arXiv:2506.07982 [E7] | dual-control Dec-POMDP (user also acts with tools); reliable user simulator constrained by tools/observable state; error taxonomy separating reasoning vs communication/coordination; "significant performance drops when agents shift from no-user to dual-control" | AB |
| τ³-bench (July 2026, v1.0.1) | sierra-research/tau2-bench repo [E9] | banking_knowledge (RAG) domain, voice full-duplex modality, 75+ task fixes; grading update: "results produced with tau2-bench < 1.0.1 are not comparable with >= 1.0.1" | FT |
| SABER (2025-11-26) | arXiv:2512.07850 [E12] | failure analysis on τ-bench/SWE-bench: decomposes trajectories into mutating vs non-mutating steps; deviations in mutating actions flip success to failure | AB |
| τ-Voice (2026-03-14) | arXiv:2603.13686 [E13] | "extends τ²-bench" to full-duplex voice agents | AB |
| τ-Knowledge (2026-03-04) | arXiv:2603.04370 [E14] | "an extension of τ-Bench" for agents over unstructured knowledge corpora | AB |
| τ^τ hyper-tau-bench | official repo [E15] | outer developer loop (LLM builds the agent; scored by the τ³ inner loop on held-out tasks) | FT |

**Implications (Synthesis).** Report pass^1 *and* pass^k (k≥5; fixed seeds; stated model version
and temperature) for E1 and E2; the pass^k gap is itself a headline reliability result, exactly
as τ-bench showed for tool agents. The τ³ re-grade note warns that benchmark/harness fixes shift
all scores at once — pin harness versions in reported results.

### 1.3 Tool/function-calling evaluation — BFCL family, official record

| Version (official date) | Official record | Evaluation method (official wording) | Depth |
|---|---|---|---|
| BFCL V1 (2023; blog page dated 2024-08-19) | Gorilla paper arXiv:2305.15334 [E16]; blog [E10] | AST-based match for simple/multiple/parallel(-multiple) calls, function relevance detection, execution verification; dataset grew from 100 to 2,000 points across 40 sub-domains; non-Python categories (Java/JS/SQL/REST) | AB / FT |
| BFCL V2 (page 2024-08-19) | blog [E17] | community-contributed **live** functions (counters static-set staleness) | AB |
| BFCL V3 (2024-09-19) | blog [E18] | multi-turn & multi-step agentic evaluation on top of V1 curated + V2 live data | FT |
| BFCL V4 (2025-07-17) | blog [E19]; leaderboard page [E20] | "BFCL V4 Agentic includes web search …, memory (part-2), and format sensitivity (part-3)" — function invocation under different languages/formats | FT |

**Thesis mapping (Synthesis).** E2's tool-call metrics = BFCL-style AST match of `solve`/`check`
calls and instance JSON against golden fields; execution validity = solver/checker outcome.
BFCL V4's explicit format-sensitivity axis is the official precedent for one prompt-format
ablation rather than assuming the harness is neutral.

### 1.4 Harness ≠ model: scores are (model, harness) pairs

- τ-bench official README leaderboard: the *same* model gpt-4o scores pass^1 **0.420** with the
  tool-calling strategy vs **0.365** (Act) vs **0.325** (ReAct) on Airline — a ~10-point spread
  from scaffolding alone [E6, FT].
- τ³ v1.0.1 grading update: cross-version results are officially "not comparable" [E9, FT].
- BFCL V4 measures format sensitivity as its own evaluation axis [E19, FT].
- SABER: which steps mutate the environment predicts failure better than aggregate step
  counts [E12, AB].
- The Leaderboard Illusion documents leaderboard-side distortion: "undisclosed private testing
  practices benefit a handful of providers … and retract scores if desired" [E21, AB].

**Synthesis.** For E0/E1/E2, publish prompts, harness code, seeds, and model versions; attribute
all differences to the (model, harness) pair; keep E0 (no LLM) as the harness-free reference arm.

### 1.5 Contamination of travel benchmarks published years earlier

- TravelPlanner (baseline [A1], ICML 2024) is fully public: repo created **2024-01-01**, still
  updated (2026-05-24), with `evaluation/` and `finetuning_data/` directories in the repo
  [E22, FT repo record]. Any frontier model trained after early 2024 could have absorbed its
  tasks and annotations; the 0.6% GPT-4 headline predates that exposure.
- Contamination is documented, not hypothetical: Sainz et al. argue each benchmark needs its own
  contamination measurement because it "causes an overestimation of the performance" of a
  contaminated model [E23, AB]; Balloccu et al. document contamination/malpractice for
  closed-source models on established benchmarks [E24, MD]; Jacovi et al. propose
  encryption/licensing/training-exclusion protections for public test data [E25, AB];
  Golchin & Surdeanu's guided-instruction method detects instance-level contamination [E26, AB].
- Benchmark builders treat policy memorization as a live threat: hyper-τ rebuilt its
  airline/retail domains "with new brands, values, and policies, so that memorization of the
  public τ³-bench policies does not transfer" [E15, FT]; τ³ itself shipped 75+ task fixes [E9, FT].

**Synthesis.** Do not headline 2026 frontier-model runs on TravelPlanner-style public sets
without a contamination screen; rely on the proposal's synthetic generator + published seeds
(plus a private canary split per [E25]); state model training cutoffs; treat public-set scores
as potentially inflated upper bounds.

---

## 2. UX evaluation (supports proposal §9 UX study and §7 flow)

### 2.1 Validated instruments — primary records

| Instrument | Primary record | Fit for this thesis | Depth |
|---|---|---|---|
| SUS (10 items, 0–100) | Brooke 1996, chapter in *Usability Evaluation in Industry* [E27] — CRC ebook DOI 10.1201/9781498710411-35, pp. 207–212 (the 1996 print original is commonly cited as pp. 189–194) | overall usability of the review UI; interpret against norms (≈68 average) [E31] | MD |
| NASA-TLX | Hart & Staveland 1988 [E28]; Hart 2006 retrospective [E29] | only if workload is hypothesized (e.g., refinement friction); official NASA page unreachable from this network — see register limitation | MD |
| ResQue (user-centric recommender constructs) | Pu/Chen/Hu RecSys 2011 = baseline [36] (MD there); UMUAI 2012 follow-up survey [E30] | perceived output quality / satisfaction / adequacy constructs; the proposal already commits to "instrument adapted, not claimed as validated ResQue" — keep that wording | MD |
| Trust in automation (12 items) | Jian, Bisantz, Drury 2000 [E32] | trust in checker-certified plans — the thesis's differentiating claim | MD |

**Synthesis.** With n≈12–16, at most two instruments plus behavioral metrics (task success,
checker-counted violations, time-to-decision — proposal §9) to bound response burden. All four
records are still MD; a full-text pass of items/scoring is an open item (§5).

### 2.2 Within-subject design norms, counterbalancing, carryover

- Lazar, Feng, Hochheiser (2017), *Research Methods in Human-Computer Interaction*, 2nd ed.,
  "Experimental design" chapter [E33]: the HCI-methods reference for within- vs between-subjects,
  counterbalancing, and order/carryover effects. MD.
- Greenwald 1976 [E34]: the classic statement of the within-subject trade-off (statistical
  sensitivity vs order/carryover confounds). MD.
- Kohavi et al. 2009 [E44]: online A/B as the scale complement — only with traffic (see §3).

**Synthesis for the planned study:** within-subject (as proposed), order counterbalanced (ABBA
or Latin square); the *same* K itineraries in both arms (isolates presentation, not content);
task type fixed per position; second task uses a different trip spec (washout); report per-arm
order as a confound check.

### 2.3 Sample size: what n≈10–20 can and cannot support

Primary guidance: Nielsen & Landauer 1993 problem-discovery model [E35]; NN/g "Why You Only
Need to Test With 5 Users" (2000-03-19) [E36]; Faulkner 2003 empirical test of the five-user
assumption [E37] — **verified record is *Behavior Research Methods, Instruments & Computers*
35(3):379–383** (frequently miscited as *Behaviour & Information Technology*; fix the thesis
bibliography); Sauro & Lewis 2005 binomial CIs for small-sample completion rates [E38]; Sauro &
Lewis 2016, 2nd ed. [E31]; Cohen 1988 power conventions [E39].

**Synthesis table (this thesis's computations from the above methods):**

| Claim at n≈12–16 | Support | Limit |
|---|---|---|
| Qualitative problem discovery | 1−(1−p)^n, p≈0.30: ≈83% at n=5, ≈99% at n=12 [E35] | discovery ≠ frequency/severity ranking |
| Large-effect paired differences only | paired t, two-tailed α=.05, power .80: d=0.8 → ≈13 pairs; d=0.7 → ≈17; d=0.5 → ≈32 (out of reach) [E39] | Wilcoxon (proposal's test) needs similar n; small effects undetectable |
| Task-success proportion | adjusted-Wald 95% CI at n=12 with observed 75% ≈ ±23pp [E38] | no arm-level subgroup claims |
| SUS mean | t-based CI ≈ ±10 pts at n=14 (SD≈18, commonly reported) [E31] | only ~10-point differences detectable |

**Consequence:** design for large effects, pre-register, report CIs alongside the Wilcoxon
statistic, and label all UX results "indicative, small-N" — consistent with proposal §10's
"hypotheses, not established results."

### 2.4 Precedents: map+timeline vs ranked-list baseline

| Precedent | Record | What it compared | Depth |
|---|---|---|---|
| Church, Neumann, Cherubini, Oliver, WWW 2010, "The 'Map Trap'?" | DOI 10.1145/1772690.1772718 [E40] | "an evaluation of map versus text-based interfaces for location-based mobile search services" (title-verified) — nearest direct map-vs-list precedent; mobile local search, **not** itinerary planning | MD |
| Wu, Qiao, Li 2016 | DOI 10.1108/prog-11-2015-0074 [E41] | location-based mobile map search behavior | MD |
| Google AI Mode travel Canvas | baseline [B6] | product launch record — no controlled study | (baseline) |

**Honest gap.** No primary study comparing a synchronized map+timeline itinerary view against a
ranked-list baseline of *identical itineraries* was located (Crossref / arXiv / DDG searches,
2026-09-02). The proposal's within-subject comparison is therefore a small novel study, not a
replication: define the ranked-list baseline exactly (same itineraries, same metadata),
pre-register hypotheses, and cite Church et al. only as the nearest non-itinerary evidence.

Optional protocol addition: a Wizard-of-Oz variant if live-LLM variance would confound the
E1/E2 conversational comparison [E42, MD].

---

## 3. Business validation for a feasibility-and-fairness platform claim

### 3.1 Methods and their primary references

| Validation method | Primary reference(s) | What it can validate here | Limit |
|---|---|---|---|
| Expert / heuristic review | Nielsen & Molich 1990 [E43]; Nielsen 1994 [E45] | defect discovery before any user study; cheap | the evaluator effect — expert agreement is itself variable [E46] — so use 3–5 independent evaluators |
| Cognitive walkthrough | Lewis, Polson, Wharton, Rieman 1990 [E47] | first-use learnability of the five-stage flow (proposal §7) | theory-driven, not empirical |
| Small controlled study | §2 instruments + proposal §9 | the interaction-layer claim only (as proposal §10 already scopes) | n, population, task set |
| Pilot deployment | product pilots already verified in baseline §7.1 [B1–B8] | realism of data staleness, live conflict reports | needs an org partner; company-reported metrics are not independent quality results (baseline §7.1 caveat) |
| Conjoint / willingness-to-pay | Green & Srinivasan 1978 [E48]; Louviere, Hensher, Swait 2000 [E49]; tourism application: Huybers 2003 [E50] | feature/price trade-offs pre-launch | requires a recruited panel; none exists |
| A/B testing | Kohavi, Longbotham, Sommerfield, Henne 2009 [E44]; Kohavi et al., KDD 2013 [E51]; Kohavi & Thomke, HBR 2017 [E52] | causal product claims at traffic scale | prototype has no traffic; controlled-experiment guidance presumes large samples |

### 3.2 Honest limits without live inventory partnerships

- Live rates/availability are partner-gated (Booking Demand API, Expedia Rapid — baseline
  [B10][B11]); the platform can only display `data_as_of` and never imply live availability
  (baseline §7.5 already commits to this).
- Therefore the defensible **validation ladder** for a feasibility-and-fairness engine is:
  (1) technical certification — checker pass on synthetic + published instances (already
  planned); (2) 3–5-expert heuristic review + cognitive walkthrough; (3) the small
  within-subject study (§2); (4) open release of model, checker, and benchmark for community
  scrutiny. Market validation (WTP, A/B, scaled pilots) requires partners/traffic that do not
  exist yet — no such claim should appear in the thesis.
- Position phrasing (consistent with baseline §7.3): "feasibility and fairness engine with
  auditable evidence," validated by technical + expert + small-N user evidence — not by market
  claims.

---

## 4. Primary source register (all accessed 2026-09-02)

### LLM/agent evaluation

| ID | Source | DOI / exact official URL | Source date | Depth | Limitation |
|---|---|---|---|---|---|
| E1 | Zheng, L., Chiang, W.-L., Sheng, Y., et al., *Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena*, NeurIPS 2023 Datasets & Benchmarks Track | https://arxiv.org/abs/2306.05685 | 2023-06-09 (v4 2023-12-24) | **FT (upgraded 2026-09-14)** | GPT-4 judge–human agreement 85% (S2) vs human–human 81%; math-grading failure 14/20 default → 6/20 CoT → 3/20 reference-guided (Table 4); position consistency GPT-4 65.0% default (Table 2), swap-order mitigation; verbosity "repetitive list" failure Claude/GPT-3.5 91.3%, GPT-4 8.7% (Table 3); GPT-4 self-favoring ~10% higher win rate |
| E2 | Wang, P., Li, L., Chen, L., et al., *Large Language Models are not Fair Evaluators*, ACL 2024 (Long) | DOI 10.18653/v1/2024.acl-long.511; https://aclanthology.org/2024.acl-long.511/; arXiv:2305.17926 | 2023-05-29 (v2 2023-08-30) | AB | calibration-framework details in body |
| E3 | Dubois, Y., Galambosi, B., Liang, P., Hashimoto, T.B., *Length-Controlled AlpacaEval: A Simple Way to Debias Automatic Evaluators*, COLM 2024 | https://arxiv.org/abs/2404.04475 | 2024 | AB | regression-debias procedure in body |
| E4 | Panickssery, A., Bowman, S.R., Feng, S., *LLM Evaluators Recognize and Favor Their Own Generations* | https://arxiv.org/abs/2404.13076 | 2024-04-15 | AB | venue not verified — cite as arXiv |
| E5 | Liu, Y., Iter, D., Xu, Y., et al., *G-Eval: NLG Evaluation using GPT-4 with Better Human Alignment* | https://arxiv.org/abs/2303.16634 | 2023-03-29 (v3 2023-05-23) | AB | summ/dialogue tasks only |
| E6 | Yao, S., Shinn, N., Razavi, P., Narasimhan, K., *τ-bench: A Benchmark for Tool-Agent-User Interaction in Real-World Domains* | https://arxiv.org/abs/2406.12045; official repo https://github.com/sierra-research/tau-bench (README read in full) | 2024-06-17 | AB (paper) + FT (repo) | pass^k protocol details in body; README leaderboard numbers are repo-reported for 2024-era model versions; repo itself warns its tasks are outdated → τ³ |
| E7 | Barres, V., Dong, H., Ray, S., Si, X., Narasimhan, K., *τ²-Bench: Evaluating Conversational Agents in a Dual-Control Environment* | https://arxiv.org/abs/2506.07982 | 2025-06-09 | AB | — |
| E8 | Zhuge, M., Zhao, C., Ashley, D., et al., *Agent-as-a-Judge: Evaluate Agents with Agents* | https://arxiv.org/abs/2410.10934 | 2024-10-14 | AB | demonstrated on code generation; not a travel/planning claim |
| E9 | τ³-bench (formerly τ²-bench repo) — official repository | https://github.com/sierra-research/tau2-bench (README read in full) | v1.0.1 grading update July 2026 | FT | record is the repo release; no separate τ³ paper verified |
| E10 | Berkeley Gorilla team, *Berkeley Function Calling Leaderboard* (V1 blog) | https://gorilla.cs.berkeley.edu/blogs/8_berkeley_function_calling_leaderboard.html | page date 2024-08-19 | FT | blog, not peer-reviewed; V1 leaderboard numbers superseded by later versions |
| E11 | τ-bench official leaderboard site | https://taubench.com (landing page read) | live 2026-09-02 | FT | JS-rendered rankings not extracted this pass |
| E12 | Cuadron, A., Yu, P., Liu, Y., Gupta, A., *SABER: Small Actions, Big Errors — Safeguarding Mutating Steps in LLM Agents* | https://arxiv.org/abs/2512.07850 | 2025-11-26 | AB | cited by τ³ README for its 75+ task fixes |
| E13 | Ray, S., Dhandhania, K., Barres, V., Narasimhan, K., *τ-Voice: Benchmarking Full-Duplex Voice Agents on Real-World Domains* | https://arxiv.org/abs/2603.13686 | 2026-03-14 | AB | voice modality — out of thesis scope |
| E14 | Shi, Q., Zytek, A., Razavi, P., Narasimhan, K., Barres, V., *τ-Knowledge: Evaluating Conversational Agents over Unstructured Knowledge* | https://arxiv.org/abs/2603.04370 | 2026-03-04 | AB | venue not verified — cite as arXiv |
| E15 | τ^τ hyper-tau-bench — official repository | https://github.com/sierra-research/hyper-tau-bench (README read in full) | live 2026-09-02 | FT | engineering benchmark; contamination-relevant statement quoted verbatim in §1.5 |
| E16 | Patil, S., Zhang, T., Wang, X., Gonzalez, J.E., et al., *Gorilla: Large Language Model Connected with Massive APIs* | https://arxiv.org/abs/2305.15334 | 2023-05-24 | AB | the BFCL record lives in the blogs/repo (E10, E17–E20), not this paper |
| E17 | BFCL V2 blog — Live Dataset | https://gorilla.cs.berkeley.edu/blogs/12_bfcl_v2_live.html | page date 2024-08-19 | AB | title/date only this pass |
| E18 | BFCL V3 blog — Multi-Turn & Multi-Step Function Calling | https://gorilla.cs.berkeley.edu/blogs/13_bfcl_v3_multi_turn.html | 2024-09-19 | FT | — |
| E19 | Mao, H., Tsao, R., Zhou, J., Patil, S.G., Gonzalez, J.E., *BFCL V4: Web Search* (agentic blog) | https://gorilla.cs.berkeley.edu/blogs/15_bfcl_v4_web_search.html | 2025-07-17 (updated 2025-07-20) | FT | parts 2–3 (memory, format sensitivity) referenced but not published as separate pages checked |
| E20 | Berkeley Function Calling Leaderboard (V4) — official leaderboard page | https://gorilla.cs.berkeley.edu/leaderboard.html | live 2026-09-02 | FT | rankings are JS-rendered; only the page's own description text was read |
| E21 | Singh, S., Nan, Y., Wang, A., et al., *The Leaderboard Illusion* | https://arxiv.org/abs/2504.20879 | 2025-04-29 (v2 2025-05-12) | AB | 68-page body not read; specific quantified distortions not extracted |
| E22 | TravelPlanner — official repository | https://github.com/OSU-NLP-Group/TravelPlanner (repo metadata + tree read) | created 2024-01-01; last push observed 2026-05-24 | FT | repo record only; paper claims = baseline [A1] (AB there) |
| E23 | Sainz, O., et al., *NLP Evaluation in trouble: On the Need to Measure LLM Data Contamination for each Benchmark* | https://arxiv.org/abs/2310.18018 | 2023-10-27 | AB | position paper |
| E24 | Balloccu, S., Schmidtová, P., Lango, M., Dušek, O., *Leak, Cheat, Repeat: Data Contamination and Evaluation Malpractices in Closed-Source LLMs*, EACL 2024 (Long), pp. 67–93 | DOI 10.18653/v1/2024.eacl-long.5; https://aclanthology.org/2024.eacl-long.5/ | 2024 | MD | Crossref record verified; abstract/body not read this pass |
| E25 | Jacovi, A., Caciularu, A., Goldman, O., Goldberg, Y., *Stop Uploading Test Data in Plain Text* | https://arxiv.org/abs/2305.10160 | 2023-05-17 (v2 2023-10-18) | AB | — |
| E26 | Golchin, D., Surdeanu, M., *Time Travel in LLMs: Tracing Data Contamination in Large Language Models* | https://arxiv.org/abs/2308.08493 | 2023-08-16 (v3 2024-02-21) | AB | — |

### UX evaluation

| ID | Source | DOI / exact official URL | Source date | Depth | Limitation |
|---|---|---|---|---|---|
| E27 | Brooke, J., *SUS: A "Quick and Dirty" Usability Scale*, in Jordan et al. (eds.), *Usability Evaluation in Industry* (CRC/Taylor & Francis) | DOI 10.1201/9781498710411-35 (ebook ch., pp. 207–212; print original pp. 189–194) | 1996-06-11 (ebook record) | MD | items/scoring in body not read; cite print pagination consistently |
| E28 | Hart, S.G., Staveland, L.E., *Development of NASA-TLX (Task Load Index)*, in *Human Mental Workload* (Advances in Psychology 52) | DOI 10.1016/S0166-4115(08)62386-9, pp. 139–183 | 1988 | MD | official NASA TLX site (humansystems.arc.nasa.gov/groups/tlx/) unreachable from this network; archived snapshot 2026-03-10 confirms liveness — retry before citing the URL |
| E29 | Hart, S.G., *NASA-Task Load Index (NASA-TLX); 20 Years Later*, Proc. HFES 50(9):904–908 | DOI 10.1177/154193120605000909 | 2006-10 | MD | — |
| E30 | Pu, P., Chen, L., Hu, R., *Evaluating recommender systems from the user's perspective: survey of the state of the art*, UMUAI 22(4–5):317–355 | DOI 10.1007/s11257-011-9115-7 | 2012-03-10 | MD | Springer abstract not exposed; ResQue-item attribution follows baseline U5 — confirm on FT pass |
| E31 | Sauro, J., Lewis, J.R., *Quantifying the User Experience*, 2nd ed., Morgan Kaufmann | chapter record DOI 10.1016/b978-0-12-802308-2.00002-3 | 2016 | MD | norms (≈68 SUS average) and small-n methods at book-record level only |
| E32 | Jian, J.-Y., Bisantz, A.M., Drury, C.G., *Foundations for an Empirically Determined Scale of Trust in Automated Systems*, Int. J. Cognitive Ergonomics 4(1):53–71 | DOI 10.1207/s15327566ijce0401_04 | 2000-03 | MD | 12-item instrument; items not read |
| E33 | Lazar, J., Feng, J.H., Hochheiser, H., *Research Methods in Human-Computer Interaction*, 2nd ed., ch. "Experimental design" (pp. 45–69) | DOI 10.1016/b978-0-12-805390-4.00003-0 | 2017 | MD | textbook norm, not an empirical result |
| E34 | Greenwald, A.G., *Within-subjects designs: To use or not to use?*, Psychological Bulletin 83(2):314–320 | DOI 10.1037/0033-2909.83.2.314 | 1976-03 | MD | — |
| E35 | Nielsen, J., Landauer, T.K., *A mathematical model of the finding of usability problems*, CHI '93, pp. 206–213 | DOI 10.1145/169059.169166 | 1993 | MD | model parameters (p) in body |
| E36 | Nielsen Norman Group, *Why You Only Need to Test With 5 Users* | https://www.nngroup.com/articles/why-you-only-need-to-test-with-5-users/ | 2000-03-19 | FT | practitioner article, grounded in [E35]; not peer-reviewed |
| E37 | Faulkner, L., *Beyond the five-user assumption: Benefits of increased sample sizes in usability testing*, Behavior Research Methods, Instruments, & Computers 35(3):379–383 | DOI 10.3758/BF03195514 | 2003-08 | MD | commonly miscited as *Behaviour & Information Technology* 22(2) — fix; numeric results need FT before quoting |
| E38 | Sauro, J., Lewis, J.R., *Estimating completion rates from small samples using binomial confidence intervals*, Proc. HFES 49(24):2100–2103 | DOI 10.1177/154193120504902407 | 2005-09 | MD | — |
| E39 | Cohen, J., *Statistical Power Analysis for the Behavioral Sciences*, 2nd ed., Lawrence Erlbaum (Routledge edition) | DOI 10.4324/9780203771587 | 1988 | MD | — |
| E40 | Church, K., Neumann, J., Cherubini, M., Oliver, N., *The "Map Trap"?: an evaluation of map versus text-based interfaces for location-based mobile search services*, WWW '10, pp. 261–270 | DOI 10.1145/1772690.1772718 | 2010-04-26 | MD | ACM full text blocked (403); title verified via record; findings not read |
| E41 | Wu, Q., Qiao, C., Li, Z., *A study on location-based mobile map search behavior*, Program 50(3):246–269 | DOI 10.1108/prog-11-2015-0074 | 2016-07-04 | MD | — |
| E42 | Dahlbäck, N., Jönsson, A., Ahrenberg, L., *Wizard of Oz studies — why and how*, Knowledge-Based Systems 6(4):258–266 | DOI 10.1016/0950-7051(93)90017-N | 1993-12 | MD | — |

### Business validation

| ID | Source | DOI / exact official URL | Source date | Depth | Limitation |
|---|---|---|---|---|---|
| E43 | Nielsen, J., Molich, R., *Heuristic evaluation of user interfaces*, CHI '90, pp. 249–256 | DOI 10.1145/97243.97281 | 1990 | MD | — |
| E44 | Kohavi, R., Longbotham, R., Sommerfield, D., Henne, R., *Controlled experiments on the web: survey and practical guide*, Data Mining and Knowledge Discovery 18(1):140–181 | DOI 10.1007/s10618-008-0114-1 | 2009 (online 2008-07-30) | MD | — |
| E45 | Nielsen, J., *Enhancing the explanatory power of usability heuristics*, CHI '94 companion, p. 210 | DOI 10.1145/259963.260333 | 1994 | MD | — |
| E46 | Hertzum, M., Jacobsen, N.E., *The Evaluator Effect: A Chilling Fact About Usability Evaluation Methods*, Int. J. Human-Computer Interaction 13(4):421–443 | DOI 10.1207/s15327590ijhc1304_05 | 2001-12 | MD | — |
| E47 | Lewis, C., Polson, P.G., Wharton, C., Rieman, J., *Testing a walkthrough methodology for theory-based design of walk-up-and-use interfaces*, CHI '90, pp. 235–242 | DOI 10.1145/97243.97279 | 1990 | MD | — |
| E48 | Green, P.E., Srinivasan, V., *Conjoint Analysis in Consumer Research: Issues and Outlook*, Journal of Consumer Research 5(2):103–123 | DOI 10.1086/208721 | 1978-09-01 | MD | — |
| E49 | Louviere, J.J., Hensher, D.A., Swait, J.D., *Stated Choice Methods: Analysis and Application*, Cambridge University Press | DOI 10.1017/cbo9780511753831 | 2000-09-28 | MD | — |
| E50 | Huybers, T., *Domestic tourism destination choices — a choice modelling analysis*, International Journal of Tourism Research 5(6):445–459 | DOI 10.1002/jtr.450 | 2003-11 | MD | example of tourism stated-choice only; WTP numbers not read |
| E51 | Kohavi, R., et al., *Online controlled experiments at large scale*, KDD '13 | DOI 10.1145/2487575.2488217 | 2013-08-11 | MD | — |
| E52 | Kohavi, R., Thomke, S., *The Surprising Power of Online Experiments*, Harvard Business Review | https://hbr.org/2017/09/the-surprising-power-of-online-experiments | 2017-09 (Sep–Oct issue) | AB | page live-verified; body paywalled |

---

## 5. Open items requiring full-text or second-network passes

1. **Instrument bodies** (Brooke 1996 items/scoring; Jian et al. item wording; UMUAI 2012 ResQue
   items; Sauro & Lewis 2016 norms) — all MD now; no instrument-level claim until read.
2. **τ-bench / τ² paper bodies** — exact pass^k formula and protocol (currently AB).
3. **Judge-pitfall bodies** (Wang, Panickssery, LC-AlpacaEval) — effect magnitudes; cite when quoted. (Zheng E1 done 2026-09-14: FT with magnitudes, see register.)
   numbers only after FT.
4. **Faulkner 2003 numeric results** (the commonly quoted 75–99% discovery range at n=5) — verify
   in body before quoting.
5. **Church et al. 2010 full text** — ACM 403; obtain author copy before using beyond title-level.
6. **Kohavi 2009 / HBR bodies** — minimum-traffic and organizational guidance.
7. **NASA TLX official page** — unreachable from this network (archived 2026-03-10 snapshot
   exists); retry or cite DOI only.
8. **Bangor, Kortum, Miller 2009** (Journal of Usability Studies 4(3):114–123, SUS adjective
   anchors) — official URL not located this pass (uxpajournal.org search empty; candidate slug
   404); intentionally excluded from claims above.
9. **Venue records** — τ-Voice, τ-Knowledge, Panickssery: cite as arXiv (no venue verified).
