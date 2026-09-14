# Thesis Baseline — AI-assisted Personalized Group Travel Planning

**Topic:** *Building an AI-assisted Personalized Group Travel Planning Platform for Travellers*  
**Research date:** 2026-09-02  
**Evaluation companion:** [`research/EVALUATION_VALIDATION.md`](EVALUATION_VALIDATION.md)
**Per-work evidence dossier:** [`research/RELATED_WORK_EVIDENCE.md`](RELATED_WORK_EVIDENCE.md) — headline benchmark numbers for A1–A3/M2–M12, differentiation claims D1–D6, and the benchmark map B1–C6.  
**Scope:** academic baseline, mathematical model, Agentic AI, related work, and business progress.

## Evidence method

This note extends `paper/main.tex`, `THESIS_PROPOSAL.md`, and the verified dossiers already in
`research/`. It prioritizes original papers, official proceedings, official product pages,
company filings, and official statistics. Claims based only on abstracts or metadata are marked.

- **FT** — full text or official page read.
- **AB** — official abstract read; body not relied on.
- **MD** — bibliographic/product record only.
- **Synthesis** — a conclusion or design choice for this thesis, not a source claim.

## 1. Executive baseline

1. **Mathematical core.** The project is best positioned as a **party-aware extension of the
   Team Orienteering Problem with Time Windows (TOPTW) / Tourist Trip Design Problem (TTDP)**:
   one shared multi-day route, but member-specific utility, accessibility, fatigue, and fairness.
2. **Theoretical base.** It combines selective routing, constraint satisfaction, recommender
   personalization, and group-decision aggregation. No one aggregation rule is universally
   correct; normalized utilitarian value plus a worst-member term is a defensible, testable choice.
3. **Agentic role.** The LLM should **translate conversation into a validated solver instance,
   call the solver, call the independent checker, and explain returned evidence**. It should not
   generate or “repair” the final itinerary outside the solver.
4. **Closest AI work.** TravelPlanner shows that language agents struggle with interacting travel
   constraints (GPT-4: 0.6% final success in that benchmark) [A1]. Personal Travel Solver already
   combines LLMs and numerical solvers for explicit constraints and implicit preferences [A2].
   Google also publicly describes an LLM-plus-optimization production approach [A3]. Therefore,
   “LLM calls a solver” is not itself novel; **shared-group semantics, fairness, independent
   certification, and controlled evaluation** are the defensible contribution.
5. **Business reading.** Conversational travel planning is becoming a standard interface across
   Booking.com, Expedia, Google, and AI platforms. Public evidence of itinerary feasibility or
   group fairness is scarce. The credible product position is therefore a **feasibility and
   fairness engine**, not another general travel chatbot.

## 2. Where the project sits academically

### 2.1 Problem-family map

| Family | Core idea | Relation to this thesis |
|---|---|---|
| Orienteering Problem (OP) [M1] | Select a prize-maximizing subset on one budgeted route | Single-day, single-user restriction |
| OP with Time Windows (OPTW) | OP plus service/opening windows and waiting | One-day temporal restriction |
| Team OP (TOP) | Several budgeted routes, each node visited at most once | Routes can represent trip days |
| TOP with Time Windows (TOPTW) [M2] | TOP plus visit windows and service time | Closest classical mathematical base |
| Tourist Trip Design Problem (TTDP) [M3] | TOP/TOPTW structures applied to tourist POIs | Closest application family |
| Personalized tour optimization [M4] | Person-specific POI interest and visit duration | Supports individual preference parameters |
| Group tour recommendation [M5, M6] | Aggregate per-member values using sum, least misery, or disagreement | Supports group utility and fairness, but not the full timed route |
| Worst-day itinerary design [M7] | Max-min value across trip days | Supports the day-fairness term, under its fixed-length study scope |
| Shared-party SPIP core | One timed route for all members; member-specific utility and feasibility | The thesis model |

**Key distinction.** Classical OP/TOP/TOPTW/TTDP normally has one prize value per place. Group
recommendation normally has per-person values but lacks a fully constrained, day-structured
shared route. The thesis joins these two lines.

### 2.2 Theoretical foundations

| Foundation | Thesis use | Evidence boundary |
|---|---|---|
| **Combinatorial optimization** | Select and order POIs under time, money, window, and resource constraints | OP/TOPTW/TTDP lineage [M1–M3] |
| **Constraint satisfaction** | Treat feasibility as a hard tier; propagate/replay schedules and reject violations | Arc-consistency lineage [T1]; exact checker design is this thesis's synthesis |
| **Group decision theory** | Combine normalized member utilities and protect the least-satisfied member | Group-tour work [M5, M6]; no universal aggregation rule [T2] |
| **Fair optimization** | Worst-member `ν` and worst-used-day `μ` expose who or which day loses | Member fairness is group-recsys-derived; worst-day term is adapted from [M7] |
| **Personalization** | Explicit `v_hi(θ_h)` and `R_h`, not an opaque learned score | PersTour/personalized-trip work [M4] |
| **Agentic tool use** | LLM produces typed calls; application executes solver/checker | LLM+P, LLM-Modulo, function-calling docs [A4–A8] |
| **Human-in-the-loop refinement** | User critiques update explicit parameters and trigger re-solving | Mixed-initiative and critiquing sources already verified in `RESEARCH_NOTES.md` |

### 2.3 A defensible novelty statement

> This thesis studies an AI-assisted, place-based travel planner for a party that follows one
> shared multi-day route while retaining member-specific preferences and hard requirements. It
> combines a fairness-aware TOPTW/TTDP-style optimization model with an LLM tool interface, an
> independent feasibility checker, and exact small-instance verification.

Use **“in the reviewed OP/TOPTW/TTDP and group-recommendation literature”**, not “the first ever.”
Recent work continues to enrich TOP profits, clusters, exact methods, and learning-augmented
optimization [M8–M11], while Personal Travel Solver already establishes an LLM-solver travel
system [A2]. The novelty must be the tested combination, not the generic hybrid pattern.

## 3. Mathematical baseline and recommended model boundary

### 3.1 Keep the current core

The implemented core in `paper/main.tex` is already stronger than a minimal baseline:

- one shared route for party `H` across `D` days;
- time windows, waiting, day horizons, and departure-dependent travel;
- total money with per-person versus shared charges;
- party capacity, per-member accessibility, and fatigue;
- mandatory and incompatible places;
- normalized per-member utility, worst-member fairness, and worst-used-day fairness;
- `K` alternatives with a minimum Jaccard distance;
- exact small-instance enumeration, heuristics/ALNS, and an independent F1–F9 checker.

Do **not** enlarge the optimization model merely to make the Agentic-AI layer look mathematical.
The agent is an interface and orchestration layer; the solver model remains the source of route
semantics.

### 3.2 Minimal problem statement

Given an instance `I` containing a party, candidate places, day horizons, travel data, costs,
windows, member preferences, and hard requirements, return `K` itineraries such that:

1. every itinerary satisfies F1–F8;
2. every pair satisfies the F9 diversity floor;
3. feasible plans maximize
   `L1 = Σ_h ω_h V_h + λ_D μ + λ_H ν`;
4. ties minimize `L2 = money + travel minutes`;
5. every result is independently re-checked before presentation.

This is a **lexicographic constrained optimization problem**, not a prompt-generation problem.

### 3.3 Small refinements worth making later

1. **Separate declared from inferred input.** Each hard field should record whether it was stated
   by the user, selected from a UI, or inferred by the LLM. Inference must never silently create a
   hard constraint.
2. **Define agent correctness separately.** Add an interface-level contract:
   `conversation → schema-valid instance → solver output → checker pass → grounded explanation`.
   This should not be mixed into F1–F9.
3. **Make member negotiation explicit.** When preferences conflict, expose the chosen aggregation
   (`ω_h`, `λ_H`) and per-member `V_h`; do not let the LLM silently choose weights.
4. **Keep conflict explanation as future work.** The repository currently implements `solve` and
   `check`, but no minimal-conflict tool. Add one only when evaluating infeasible user requests.
5. **Retain the shared-route boundary.** Split/rejoin requires traveler-indexed routes and clocks;
   it is a separate problem, not a small core feature [M12].

## 4. Related-work comparison

Legend: ✓ = directly present; ~ = partial or different semantics; — = absent in the cited work.
Absence is scoped to these checked works, not the whole literature.

| Work | Timed multi-day route | Per-member preferences | Member hard constraints | Group fairness | LLM + solver | Independent certificate |
|---|---:|---:|---:|---:|---:|---:|
| TOPTW / TTDP [M2, M3] | ✓ | — | — | — | — | — |
| PersTour [M4] | ~ | ✓ | — | — | — | — |
| Tour Recommendation for Groups [M5] | — | ✓ | — | ✓ | — | — |
| GroupTravel [M6] | ~ | ✓ | — | ✓ | — | — |
| Group tours with joining/forking [M12] | ✓ | ✓ | ✓ | ~ | — | — |
| Worst-day itinerary work [M7] | ✓ | — | — | day only | — | — |
| TravelPlanner benchmark [A1] | ✓ | ~ | checklist | — | agent benchmark | programmatic evaluator |
| Personal Travel Solver [A2] | ✓ | ✓ | explicit constraints | — | ✓ | solver validation, not this repo's checker |
| Google hybrid trip planning [A3] | ✓ | single-user | logistical | — | ✓ | algorithmic feasibility; no published independent checker |
| **This project** | ✓ | ✓ | ✓ | member + day | ✓, proposed | ✓ |

### Research gaps supported by the comparison

- **G1 — shared-party optimization:** timed, shared routing plus per-member utility and hard
  feasibility remains uncommon in the checked routing and group-recommendation lines.
- **G2 — two-axis fairness:** jointly protecting the worst member and worst used day is absent
  from the checked comparison.
- **G3 — certification:** AI travel work evaluates constraints or uses optimization, but the
  reviewed systems do not publish this project's combination of independent checking and exact
  small-instance verification.
- **G4 — agent evaluation:** it remains necessary to separate errors in preference elicitation
  from errors in optimization. Most end-to-end results combine them.
- **G5 — data:** open POI identity and geometry exist, but preferences, reliable capacity, fees,
  and live availability remain sparse or commercially gated.

## 5. Agentic AI: the minimum architecture that holds

### 5.1 Architecture

```text
User conversation
      │
      ▼
LLM: clarify and translate preferences/constraints
      │  structured, schema-validated instance JSON
      ▼
spip.solve(instance, method, K, D_min)
      │
      ▼
spip.check(instance, output) ── fail ──► reject; never show as feasible
      │ pass
      ▼
LLM: explain solver-reported plan, trade-offs, and per-member values
      │
      └── user critique → update explicit instance fields → solve again
```

**Authority rule:** the LLM may write an instance request and natural-language explanation. Only
the solver emits plans, and only the checker certifies them.

This is a constrained **workflow**, not a needlessly autonomous multi-agent system. Anthropic's
official engineering guidance recommends starting with simple, composable patterns and clearly
distinguishes predefined workflows from autonomous agents [A6]. Native function/tool calling and
JSON-schema outputs are sufficient [A7, A8]; MCP is unnecessary for a single-process prototype.

### 5.2 Why use a solver tool

- TravelPlanner's official ICML page reports 1,225 intents, nearly four million accessible data
  records, and only 0.6% success for GPT-4 [A1, AB].
- Google states that LLMs are less reliable at quantitative logistics and describes grounding an
  LLM proposal with current opening hours/travel times, then optimizing daily schedules and the
  overall itinerary [A3, FT].
- Personal Travel Solver combines LLMs and numerical solvers to link explicit constraint
  validation with implicit preference modeling [A2, AB].
- LLM-Modulo argues for external sound validators [A5]; LLM+P uses the LLM as translator and a
  classical planner as the solving authority [A4].

These sources support the architecture. They do **not** prove that this project's implementation
will improve user experience; that must be measured.

### 5.3 Do not build yet

- multi-agent orchestration;
- autonomous browsing or booking;
- an MCP server around two local commands;
- a learned preference model;
- free-form LLM itinerary generation in the production path;
- split/rejoin routing;
- live OTA integrations before a partner contract exists.

## 6. Evaluation plan

### 6.1 Optimization baselines

Keep the repo's existing comparison:

- greedy construction;
- local search;
- fairness-aware ALNS;
- exact enumeration on small instances;
- ablations for worst-member/day terms, adaptive operators, and diversity floors.

Report feasibility, `L1`, `L2`, runtime, gap to completed exact runs, per-member satisfaction, and
diversity-versus-utility loss.

### 6.2 Agentic-AI experiment

| Arm | Input/interface | Planner | Purpose |
|---|---|---|---|
| **E0 Direct** | structured form/API → instance JSON | same SPIP solver | non-LLM baseline |
| **E1 LLM-only** | conversation → LLM emits itinerary | LLM | measure unsupported generation and constraint failures |
| **E2 LLM+solver** | conversation → instance JSON → solve/check tools | SPIP solver | proposed architecture |

Use the same catalog, constraints, model version, and test requests across arms.

**Primary metrics**

1. instance-schema validity and tool-call retry count;
2. recovery accuracy for dates, budget, hard constraints, and each member's preferences;
3. F1–F9 micro pass rate and all-constraints macro pass rate, counted by `spip.check`;
4. objective quality (`L1`, `L2`) for feasible plans;
5. repeated-run consistency (`pass^k` is an established agent metric [A9]);
6. end-to-end latency and model/API cost;
7. user task success, time to choose/refine, and checker-counted violations after editing.

**Important interpretation:** E0 and E2 should have identical optimization quality when they
produce the same instance, because they call the same solver. Any difference then measures
elicitation, not route optimization. This cleanly separates the AI contribution from the math
contribution.

### 6.3 Candidate research questions

- **RQ1:** How does a shared-party TOPTW-style model affect feasibility, total utility, and the
  least-satisfied member compared with a single aggregated-user model?
- **RQ2:** What utility/runtime trade-off does fairness-aware ALNS achieve relative to greedy,
  local search, and exact small-instance solutions?
- **RQ3:** Does an LLM+solver workflow improve constraint satisfaction over LLM-only planning
  while preserving solver quality?
- **RQ4:** Does conversation improve recovery and refinement of multi-member preferences relative
  to a structured form, and at what latency/cost?

RQ1–RQ3 are sufficient for the thesis. RQ4 needs a user study or a carefully disclosed simulated
user protocol; do not claim it from solver experiments alone.

## 7. Business and product progress

### 7.1 Evidence timeline

| Date | Product/company | Verified progress | Status/source |
|---|---|---|---|
| 2023-06 | Booking.com AI Trip Planner | Conversational planner linked to accommodation options; initially US Genius members | beta launch [B1, FT] |
| 2023-09 | Mindtrip | Company-announced USD 7M seed for a generative-AI travel platform | funded/announced [B2, FT] |
| 2024-05 | Expedia Romie | Group-chat planning, search, itinerary building, and disruption help announced through EG Labs | alpha/announced [B3, FT] |
| 2025-06 | Google AI trip ideas | Public description of an LLM plus optimization feasibility layer | launched method disclosure [A3, FT] |
| 2025-10 | ChatGPT apps | Booking.com and Expedia named as pilot partners; Expedia announced its in-ChatGPT app | launched pilot [B4, B5, AB] |
| 2025-11 | Google AI Mode travel Canvas and booking | Canvas and restaurant booking rolled out in limited scopes; flight/hotel booking announced with partners | beta/launched/announced by feature [B6, FT] |
| 2026-08 | Google hotel booking in AI Mode | US-English hotel booking rollout with named OTA/hotel partners | rolling launch [B7, FT] |
| 2026 Q2 | Airbnb AI operations | Company reported its AI assistant in 50+ languages and nearly 45% of initiated support issues resolved without a human | measured support adoption, not itinerary quality [B8, FT] |

**Business conclusion:** chat-based planning and inventory access are becoming table stakes.
Published evidence does not show that these products optimize fairness among group members or
provide an independent feasibility certificate. Phrase this as an observation about reviewed
public materials, not proof of absence inside proprietary systems.

### 7.2 Market context without inflated market sizing

UN Tourism reported approximately **USD 1.9 trillion in international tourism receipts in 2025**
and forecast **3–4% growth in international arrivals for 2026**, subject to economic and
geopolitical conditions [B9, FT]. Its release also reports 2025 regional arrival totals and a 4%
year-on-year global increase. These figures establish a large, active travel sector; they do not
measure demand for group-planning software.

### 7.3 Product position

| Competing class | Public strength | Defensible project position |
|---|---|---|
| OTA chat planners | inventory, search, booking funnel | auditable feasibility and party fairness |
| Google hybrid planning | grounded LLM intent plus optimization | member-specific constraints, fairness, diverse alternatives, independent checker |
| AI-native startups | polished conversational planning | reproducible formal model and evaluation |
| General agent frameworks | flexible orchestration | travel-specific solver and checker as the tools |

### 7.4 Business-model hypotheses

- **B2B feasibility layer:** license the solver/checker to OTAs, destination organizations, or
  travel media. Plausible, but public demand evidence is not yet established.
- **Affiliate booking:** possible only with approved inventory partners. Booking.com's Demand API
  is partner-gated and Expedia Rapid requires application and launch review [B10, B11, FT].
- **Consumer subscription/freemium:** unproven; the reviewed large-platform planning features are
  generally free at the point of use.
- **Research/open-core:** publish the model, checker, and benchmark; offer hosted planning or
  integration later. This fits the present evidence better than building booking infrastructure.

### 7.5 Business risks

1. **Incumbent distribution:** Google, Booking.com, Expedia, and ChatGPT already control planning
   and booking entry points.
2. **Data access:** live rates, room inventory, and some visa data require commercial agreements;
   open POI hours and accessibility remain sparse.
3. **Staleness:** solver feasibility is only as current as the supplied hours, travel times, and
   capacity data. Show `data_as_of`; never imply live availability.
4. **LLM inconsistency:** schema validity does not guarantee semantic correctness. Measure
   extraction fidelity and repeated-run consistency.
5. **Privacy and fairness:** member preferences and accessibility needs are sensitive. Keep them
   inspectable, editable, and separate from third-party tracking.
6. **Novelty erosion:** LLM+solver travel planning now exists [A2, A3]. The thesis must evaluate
   its party-aware model and certification, not market itself as the first hybrid planner.

## 8. Recommended thesis scope

### Must deliver

1. the shared-party mathematical model and explicit reductions to classical OP/TOPTW cases;
2. solver baselines plus exact small-instance verification;
3. independent F1–F9 checking for every result;
4. one LLM workflow that calls `solve` and `check` through typed schemas;
5. E0/E1/E2 evaluation separating elicitation, feasibility, and optimization quality;
6. a concise product comparison grounded in official public evidence.

### Defer

- split/rejoin routes;
- visa-chain and robust-scenario implementation unless required by the final thesis scope;
- autonomous agents, multi-agent debate, MCP infrastructure;
- live booking and payment;
- learned taste models;
- claims of global novelty or consumer willingness to pay.

This scope is enough to answer the supervisor's requirement: **Agentic AI calls the mathematical
solver**, while the mathematical model and checker remain the trusted planning core.

## 9. Primary source register

### Mathematical, personalization, and group work

- **[M1]** Vansteenwegen, Souffriau, Van Oudheusden (2011), *The Orienteering Problem: A Survey*,
  DOI [10.1016/j.ejor.2010.03.045](https://doi.org/10.1016/j.ejor.2010.03.045) — **AB**;
  definition/family baseline.
- **[M2]** Gunawan et al. (2017), *Well-tuned algorithms for the Team Orienteering Problem with
  Time Windows*, DOI [10.1057/s41274-017-0244-1](https://doi.org/10.1057/s41274-017-0244-1) —
  **FT** in the existing dossier.
- **[M3]** Gavalas et al. (2014), TTDP survey, DOI
  [10.1007/s10732-014-9242-5](https://doi.org/10.1007/s10732-014-9242-5) — **FT** via its
  open preprint; application-family support.
- **[M4]** Lim et al. (2015), *PersTour*, official
  [IJCAI proceedings](https://www.ijcai.org/Abstract/15/253) — **FT**; person-specific POI
  interest and duration.
- **[M5]** Anagnostopoulos et al. (2017), *Tour Recommendation for Groups*, DOI
  [10.1007/s10618-016-0477-7](https://doi.org/10.1007/s10618-016-0477-7) — **FT**; per-member
  utility and group objectives.
- **[M6]** Amer-Yahia et al. (2019), *GroupTravel*, DOI
  [10.5441/002/edbt.2019.13](https://doi.org/10.5441/002/edbt.2019.13) — **FT**; average,
  least-misery, and disagreement aggregation.
- **[M7]** Friggstad et al. (2018), *Orienteering Algorithms for Generating Travel Itineraries*,
  DOI [10.1145/3159652.3159697](https://doi.org/10.1145/3159652.3159697) — **FT**; worst-day
  result in one fixed five-day production study.
- **[M8]** Li et al. (2024), TOP with interval-varying profits, DOI
  [10.1016/j.ejor.2024.07.015](https://doi.org/10.1016/j.ejor.2024.07.015) — **MD**.
- **[M9]** Nguyen et al. (2025), *Set Team Orienteering Problem*, DOI
  [10.1016/j.ejor.2024.09.021](https://doi.org/10.1016/j.ejor.2024.09.021) — **AB**.
- **[M10]** Peng et al. (2025), learning-augmented exact OPTW, official
  [NeurIPS paper](https://proceedings.neurips.cc/paper_files/paper/2025/file/04925c3dfec88f98c6c61031aac05ba5-Paper-Conference.pdf)
  — **FT**; learned acceleration of exact dynamic programming.
- **[M11]** Dursunoglu et al. (2025), selective-routing unification, DOI
  [10.1016/j.ejor.2024.02.037](https://doi.org/10.1016/j.ejor.2024.02.037) — **MD**; keep
  novelty claims hedged until a full-text pass.
- **[M12]** Nagata et al. (2006), group tours with joining/forking, DOI
  [10.1007/11903697_111](https://doi.org/10.1007/11903697_111) — **FT** author manuscript;
  split/rejoin boundary.
- **[T1]** Mackworth (1977), constraint consistency, DOI
  [10.1016/0004-3702(77)90007-8](https://doi.org/10.1016/0004-3702(77)90007-8) — **MD**.
- **[T2]** Arrow (1950), social-welfare aggregation, DOI
  [10.1086/256963](https://doi.org/10.1086/256963) — **MD**; used only for the aggregation
  design caveat.

### Agentic AI and AI travel planning

- **[A1]** Xie et al. (2024), *TravelPlanner*, official
  [ICML/PMLR page](https://proceedings.mlr.press/v235/xie24j.html) — **AB**; 1,225 intents,
  nearly four million records, GPT-4 success 0.6% stated in the abstract.
- **[A2]** Shao et al. (2025), *Personal Travel Solver*, official
  [ACL Anthology](https://aclanthology.org/2025.acl-long.1339/) and DOI
  [10.18653/v1/2025.acl-long.1339](https://doi.org/10.18653/v1/2025.acl-long.1339) — **AB**;
  LLM plus numerical solvers for explicit constraints and implicit preferences.
- **[A3]** Google Research (2025-06-06),
  [*Optimizing LLM-based trip planning*](https://research.google/blog/optimizing-llm-based-trip-planning/)
  — **FT**; LLM initial plan, grounded opening hours/travel times, per-day dynamic programming,
  and itinerary-level local search.
- **[A4]** Liu et al. (2023), *LLM+P*,
  [arXiv:2304.11477](https://arxiv.org/abs/2304.11477) — **AB**; LLM translation plus classical
  planner.
- **[A5]** Kambhampati et al. (2024), *LLM-Modulo*, official
  [PMLR page](https://proceedings.mlr.press/v235/kambhampati24a.html) — **AB**; external sound
  validators.
- **[A6]** Anthropic (2024),
  [*Building effective agents*](https://www.anthropic.com/engineering/building-effective-agents)
  — **FT** official engineering guidance; workflow/agent distinction and simple patterns.
- **[A7]** Anthropic,
  [tool-use documentation](https://platform.claude.com/docs/en/agents-and-tools/tool-use/overview)
  — **FT** official docs; model emits a structured call, application executes it.
- **[A8]** Google,
  [Gemini function-calling documentation](https://ai.google.dev/gemini-api/docs/function-calling)
  — **FT** official docs; structured tool invocation.
- **[A9]** Yao et al., `τ-bench`,
  [arXiv:2406.12045](https://arxiv.org/abs/2406.12045) and
  [official repository](https://github.com/sierra-research/tau-bench) — **FT** repository;
  tool-agent consistency and `pass^k` precedent.

### Business and first-party product evidence

- **[B1]** Booking.com (2023-06-27),
  [AI Trip Planner launch](https://news.booking.com/bookingcom-launches-new-ai-trip-planner-to-enhance-travel-planning-experience/)
  — **FT** official release/wire copy; original beta scope.
- **[B2]** Mindtrip (2023-09-08),
  [USD 7M seed announcement](https://www.globenewswire.com/news-release/2023/09/08/2740357/0/en/)
  — **FT** company release; no adoption metrics.
- **[B3]** Expedia Group (2024-05-14),
  [Romie announcement](https://www.expedia.com/newsroom/spring-product-release-2024/) — **FT**
  official release/wire copy; alpha/roadmap claims only.
- **[B4]** OpenAI (2025-10-06),
  [apps in ChatGPT](https://openai.com/index/introducing-apps-in-chatgpt/) — **AB**; pilot
  partners include Booking.com and Expedia.
- **[B5]** Expedia (2025-10-06),
  [Expedia app in ChatGPT](https://www.expedia.com/newsroom/smart-trip-planning-new-expedia-app-in-chatgpt-to-plan-your-trip/)
  — **AB**; no usage figures.
- **[B6]** Google (2025-11-17),
  [AI Mode travel planning and booking](https://blog.google/products-and-platforms/products/search/agentic-plans-booking-travel-canvas-ai-mode/)
  — **FT**; feature-specific beta/launch/announcement statuses.
- **[B7]** Google (2026-08-27),
  [hotel booking in AI Mode](https://blog.google/products-and-platforms/products/search/book-travel-ai-mode/)
  — **FT**; rolling US-English launch.
- **[B8]** Airbnb (Q2 2026),
  [official financial-results post](https://news.airbnb.com/airbnb-q2-2026-financial-results)
  — **FT**; AI support metrics are company-reported and do not measure itinerary quality.
- **[B9]** UN Tourism (2026-01),
  [2025 results and 2026 outlook](https://www.untourism.int/news/international-tourist-arrivals-up-4-in-2025-reflecting-strong-travel-demand-around-the-world)
  — **FT**; preliminary receipts and conditional forecast.
- **[B10]** Booking.com,
  [Demand API documentation](https://developers.booking.com/demand/) — **FT**; managed-partner
  gate.
- **[B11]** Expedia Group,
  [Rapid API setup](https://developers.expediagroup.com/rapid/setup) — **FT**; application and
  launch-review gate.

## 10. Evidence limits

- Several recent optimization papers were metadata- or abstract-verified only. Do not use them
  for detailed algorithm or performance claims without a full-text pass.
- Product pages disclose launches and company-reported metrics, not independent quality results.
- Public absence of fairness/certification claims does not prove proprietary systems lack them.
- Tourism arrivals and receipts do not estimate demand for this product.
- Agentic-AI features are proposed; the current repository contains the solver and checker, not
  the conversational agent or conflict-analysis tool.
