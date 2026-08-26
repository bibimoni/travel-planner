# Method Evidence — claim-by-claim verdicts for `paper/main.tex`

Companion A2 deliverable, 2026-08-26. Maps every externally-load-bearing claim in
§Introduction, §Related work, and §Model/§Method of `paper/main.tex` to its citation key and to
the verification depth recorded in `research/RESEARCH_NOTES.md` (FT = full text read,
AB = abstract/metadata, MD = metadata only, carried = standard context-only reference,
abs-verified = arXiv abstract states the result verbatim).

Verdicts: **SAFE** (citable as written) / **SAFE-WITH-WORDING** (keep, with the stated fix) /
**UNSAFE** (remove or re-scope). Result: **28 SAFE, 5 SAFE-WITH-WORDING, 0 UNSAFE.**

## 1. Introduction

| # | Claim (as written) | Cite key(s) | Depth | Verdict | Fix / note |
|---|---|---|---|---|---|
| I1 | "Group recommender systems formalize this with aggregation rules (average, least-misery, disagreement-aware)" | anagnostopoulos2017tour, ameryahia2019grouptravel, masthoff2004group | FT / FT / FT | SAFE | [39] FT: sum, least-misery, avg-minus-weighted-std-dev. [37] FT: average preference, least misery, pairwise disagreement, disagreement variance. Masthoff FT (author preprint, per `MULTI_PERSON_RESEARCH.md`): human subjects used average / least-misery strategies. All verbatim-verified. |
| I2 | "...but typically reason about sets or rankings rather than time-feasible routes." | (same three) | FT | SAFE-WITH-WORDING | Anagnostopoulos et al. *do* recommend **tours** (ordered POI trips) — just untimed, single-agent-route ones. Say: "...rather than time-windowed day-structured routes" or "...typically reason about sets, rankings, or untimed tours". |
| I3 | "Routing models, from OP through TOPTW and the TTDP surveys ..., handle time windows, prizes, and day structures rigorously, but aggregate the party into a single agent." | vansteenwegen2011op, gunawan2017sails, gavalas2014ttdp | AB / FT / FT | SAFE | Textbook-level; "aggregate the party into a single agent" is a true defining property of OP/TOP-family models per S1/S2 definitions. |

## 2. Related work

### Tour routing

| # | Claim | Cite key(s) | Depth | Verdict | Fix / note |
|---|---|---|---|---|---|
| R1 | "The orienteering problem maximizes collected prize on one length-budgeted route" | vansteenwegen2011op | AB | SAFE | Claim-map #1; definition-level, safe at abstract depth. |
| R2 | "TOPTW is the multi-day single-depot generalization with service time windows" | gunawan2017sails | FT | SAFE | Claim-map #2 (S2 FT gives the TOPTW definition). |
| R3 | "the TTDP literature surveys the same structure under touristic data" | gavalas2014ttdp | FT | SAFE | S9 read in full (ECOMPASS TR-010, abstract verbatim-identical to journal). |
| R4 | "Exact methods are reported to stop at roughly 30–100 vertices on OP-family problems while metaheuristics dominate at larger scale" | vansteenwegen2011op, gavalas2014ttdp | AB / FT | SAFE | The hedge "are reported to" is load-bearing and correct: the strongest reading (FT) is the Gavalas survey; S1 backs it at abstract depth. Keep the hedge verbatim; do not sharpen to "methods stop at". |
| R5 | "Gunawan et al. report state-of-the-art TOPTW results with an iterated local search (SAILS) over 304 Solomon/Cordeau-derived instances, including a score²/Δtime greedy seeding pattern" | gunawan2017sails | FT | SAFE | Claim-map #6 verified verbatim incl. 304 instances and the score²/Δtime pattern. "report" hedge does the work. Optional precision: SAILS is an ILS/SA **hybrid** ("iterated local search with simulated-annealing acceptance"). MILP-model attribution correctly *not* made here (it lives in the Vansteenwegen lineage, S1). |
| R6 | "incremental move evaluation for variable-profit TTDP appears in [marzal2024variable]" | marzal2024variable | FT | SAFE | Uses the paper's own term "incremental" (RESEARCH_NOTES §3 #6 correction applied; not "O(1)"). |
| R7 | "once service times combine with mandatory and incompatible nodes, even *finding a feasible solution* is NP-complete (TOP-ST-MIN, abstract-verified claim)" | guastalla2025topstmin | abs-verified | SAFE | Scoped exactly to the full three-feature problem, matching the source's arXiv abstract (claim-map #11). The inline "(abstract-verified claim)" depth tag is exemplary — keep. |

### ALNS

| # | Claim | Cite key(s) | Depth | Verdict | Fix / note |
|---|---|---|---|---|---|
| R8 | "ALNS — Shaw-style related removal, worst and random removal, regret-k repair, adaptive operator weights, simulated-annealing acceptance — was validated by Røpke and Pisinger on the pickup-and-delivery problem with time windows" | ropke2006alns | FT | SAFE | Claim-map #7, FT (31-page preprint). Component list matches the source. |
| R9 | "the destroy/repair pattern originating with Shaw" | shaw1998cplns | carried | SAFE | Context-only origin attribution; standard and non-load-bearing per RESEARCH_NOTES §4. |
| R10 | "Its constraints (time windows, capacity, and precedence pairs) closely match our implemented core minus group semantics" | ropke2006alns | FT | SAFE-WITH-WORDING | Our implemented core has **no precedence pairs** (visa chains are an excluded extension). Say: "Its constraint classes (time windows, capacity, precedence pairs) cover most of our implemented core minus group semantics" — or enumerate ours: "(time windows, capacity)". The RESEARCH_NOTES limitation "PDPTW ≠ TTDP; mapping is ours" is adequately signaled by "closely". |

### Group recommendation

| # | Claim | Cite key(s) | Depth | Verdict | Fix / note |
|---|---|---|---|---|---|
| R11 | "Per-member POI values v_hi summed into member satisfaction V_h, average vs. least-misery aggregation, and disagreement/variance penalties are established in group tour recommendation and package customization" | anagnostopoulos2017tour, ameryahia2019grouptravel | FT / FT | SAFE | Verified verbatim in `MULTI_PERSON_RESEARCH.md` §2. |
| R12 | "the necessity of normalizing individual value scales before aggregation is documented behaviorally by Masthoff" | masthoff2004group | FT | SAFE | MPR: "The study also shows why individual scores should be normalized before aggregation." |
| R13 | "person-specific POI interest inside an orienteering model appears in PersTour" | lim2015perstour | FT | SAFE | Open proceedings, full text read. |
| R14 | "True split-and-rejoin routing ... requires traveler-indexed route variables and multiplies the dominant binary family by the party size; Nagata et al. do exactly this" | nagata2006grouptours | FT | SAFE | [38] FT author manuscript: per-member route/time state, joins/waits/forks verified. The binary-count multiplication is our own accounting, consistent with MPR §4.5. Future-work scoping is explicit — good. |

### Worst-day fairness

| # | Claim | Cite key(s) | Depth | Verdict | Fix / note |
|---|---|---|---|---|---|
| R15 | "Pure sum maximization front-loads early days; a max-min worst-day objective roughly doubled worst-day value at about zero sum loss in a 200-city production study of 5-day fixed-length itineraries" | friggstad2018orienteering | FT | SAFE | Claim-map #4 verified verbatim; sentence is correctly scoped to that one study ("a 200-city production study"). Dossier limitation stands (single-company data, behavioral utility proxy, k=5 fixed length) — the paper never generalizes beyond it. |
| R16 | "Our μ term adapts that design to a used-days semantics (empty days do not count as zero-utility days)" | friggstad2018orienteering (adaptation) | FT | SAFE | The used-days caveat is handled correctly: the source maximizes the minimum over **fixed-length** itineraries; our μ ranges over used days only, stated as an *adaptation*, not a source claim. DO NOT attribute the used-days semantics to Friggstad et al. |

### Diversity of alternatives

| # | Claim | Cite key(s) | Depth | Verdict | Fix / note |
|---|---|---|---|---|---|
| R17 | "MIP solution pools generate multiple solutions under a Danna-style 'acceptable diversity' intent but promise no minimum pairwise distance" | danna2007multiple | AB + intro | SAFE | Claim-map #16: abstract promises "acceptable level of diversity", no hard minimum-distance guarantee. Depth-appropriate. |
| R18 | "certified k-best requires sequential re-solves with no-good cuts" | (none) | textbook | SAFE | Unsourced but standard; the dossier's AIMMS/Pyomo pool-not-K-best caveat (T3/T4) supports the negative direction. Low risk; optionally soften to "is typically done by". |
| R19 | "Jaccard distance over (place,day) pairs with floor D_min [jaccard1901]" | jaccard1901 | MD (record verified 2026-08-26) | SAFE-WITH-WORDING | Bibliographic record **exists and matches**: P. Jaccard, *Étude comparative de la distribution florale dans une portion des Alpes et **du Jura***, Bulletin de la Société Vaudoise des Sciences Naturelles 37 (fasc. 142): 547–579, 1901 — digitized at e-periodica, doi 10.5169/seals-266450 (also ScienceOpen/Wikimedia records concur). **Fix `references.bib`: the title currently reads "des Jura" — must be "du Jura".** Optionally add the digitization DOI. |

### Time-dependent travel and uncertainty

| # | Claim | Cite key(s) | Depth | Verdict | Fix / note |
|---|---|---|---|---|---|
| R20 | "Departure-dependent travel times are surveyed in [gendreau2015tdr]" | gendreau2015tdr | AB | SAFE | Claim-map #13; used at taxonomy level only, which is all AB depth supports — matches. |
| R21 | "we implement a FIFO speed-profile model (v(t) piecewise constant by time-of-day bucket) which is FIFO by construction" | (self) | internal | SAFE | Mathematically true: v(u) > 0 ⇒ arrival map τ ↦ τ + t(τ) strictly increasing (verified against Eq. (1) of the paper). |
| R22 | "Robust/stochastic variants of the OP [evers2012stochastic] and multi-day personalized trip optimization with mode recommendation [zhong2023multiday] are motivating context, not implemented here" | evers2012stochastic, zhong2023multiday | FT / AB | SAFE | Explicitly non-load-bearing; both records verified (S4 FT; S13 AB, corrected authorship/year propagated). |

## 3. Model and method

| # | Claim | Cite key(s) | Depth | Verdict | Fix / note |
|---|---|---|---|---|---|
| M1 | Objective: "With λ_H = 0 this reduces to normalized utilitarian aggregation" | anagnostopoulos2017tour, masthoff2004group | FT / FT | SAFE | Sum-of-normalized-utilities is exactly [39]'s total-satisfaction form with Masthoff's normalization. |
| M2 | Jaccard pair-set semantics: "pure order permutations within a day score Δ = 0: alternatives must differ semantically" | jaccard1901 (index only) | MD | SAFE | Internal design claim; follows from the set-based definition. |
| M3 | Greedy: "the prize-per-detour pattern of OP/TOPTW insertion heuristics (cf. the score²/Δtime seeding in [gunawan2017sails])" | gunawan2017sails | FT | SAFE | "cf. ... seeding" is an analogy, not an equality claim — correct register. |
| M4 | "the architecture follows the validated template of Røpke and Pisinger" | ropke2006alns | FT | SAFE | Claim-map #7 "validated architecture"; adoption of the template is our design choice, clearly framed. |
| M5 | Extensions paragraph: visa chains (own), robust buffers [evers2012stochastic], split/rejoin [nagata2006grouptours] — "defined formally but deliberately excluded" | evers2012stochastic, nagata2006grouptours | FT / FT | SAFE | Scope discipline matches the sources' verified content. |
| M6 | Complexity bullet: "Feasibility: strongly NP-hard (Prop. 3)" | guastalla2025topstmin (2nd clause) | abs-verified | SAFE-WITH-WORDING | Conflates optimization with feasibility: in the bare core, feasibility is trivial (empty days are feasible). Say: "Optimization is strongly NP-hard (Prop. 3); feasibility becomes NP-complete to decide once mandatory + incompatible nodes meet service times [guastalla2025topstmin] — a structure our core contains." |
| M7 | OSM data statement: "OSM data is © OpenStreetMap contributors under ODbL 1.0 (attribution + share-alike); derived files carry the attribution" | openstreetmap | FT | SAFE | RESEARCH_NOTES §6.1 FT (copyright page + ODbL text verified 2026-08-27). |
| M8 | "opening hours and wheelchair tags are known to be sparse [openstreetmap]; the global tag coverage is documented in the proposal's data register" | openstreetmap | FT | SAFE | §6.3 (4.77M opening_hours objects, freshness crowdsourced) and §6.9 (3.96M wheelchair objects ≈ 0.03%) numerically documented. |
| M9 | Tooling citations for aggregation/plots only | harris2020numpy, hunter2007matplotlib | standard | SAFE | Canonical records (Nature 585:357–362; CiSE 9(3):90–95); usage claim (no solver role) is internal and true. |

## 4. Propositions

### Proposition 1 (canonical dominance) — SAFE-WITH-WORDING

The proof sketch is sound for F1–F6, F8: under v(u) > 0 the arrival map is strictly increasing in
τ, so the service-start vector of the canonical schedule is componentwise minimal, and every
window (F3), horizon (F4), and schedule-independent constraint is easiest to satisfy there.

**Hole:** F7 fatigue includes `ψ^m · Σ_arcs t`. Travel *durations* `t(τ)` are NOT monotone in the
departure time under bucketed speed profiles (a later departure can skip a slow bucket, e.g.
departing after rush hour shortens `Σ t`). Arrival monotonicity (which is all FIFO gives) does not
save this. Hence the bare "feasible iff any schedule is feasible" fails when ψ^m > 0 **and**
durations vary with departure time.

**Fix (statement):** "Under FIFO (Eq. (1)), for any fixed day sequence and end bases, the canonical
schedule satisfies F1–F6 and F8 iff some schedule for the same sequence and bases does. F7 is
evaluated on the emitted canonical schedule; when the travel-fatigue coefficient ψ^m = 0 or travel
durations are departure-independent, the dominance extends to F7 as well."

### Proposition 2 (enumeration count) — CORRECT, two qualifiers to add

The closed form is right: choosing m of n POIs (C(n,m)) and arranging them into D possibly-empty
ordered day lists costs `(m+D−1)!/(D−1)! = C(m+D−1, D−1)·m!` (classic ordered-lists count), so
total full-sequence evaluations = `Σ_{m≤n} C(m+D−1, D−1)·m!·C(n,m)`.

- **D = 1:** `Σ_m m!·C(n,m) = Σ_{k=0}^{n} n!/k! = ⌊e·n!⌋` (n ≥ 1; tail `n!Σ_{k>n} 1/k! ∈ (0,1)`).
  The paper's "≈ e·n!" is correct — in fact exact up to the floor. Checked numerically: n = 3 gives
  16 = ⌊e·6⌋.
- **D = 2:** `Σ_m (m+1)!·C(n,m) ≈ e·n·n!` asymptotically (`= n!·Σ_k (n+1−k)/k! → n!·((n+1)e − e)`).
  Checked numerically for n = 2: direct enumeration = 11 = formula value.
- **Qualifier 1 (needed):** the count is *per fixed end-base sequence*; with `|B|` unpinned bases the
  worst case picks up a `|B|^D` factor. Add "...per base sequence (× |B|^D when bases are free)".
- **Qualifier 2 (consistency):** the assignment layer's `(D+1)^n` leaves count *unordered* day
  assignments; the route layer multiplies by `Π_d |S_d|!` — the displayed total characterizes the
  product faithfully; no change needed beyond noting this.

### Proposition 3 (strong NP-hardness) — sound chain, fix the reduction wording

The restriction "D = 1, |H| = 1, all windows open, no capacity/fatigue/mandatory structure,
G = ∞, single base closed as depot" does land exactly on OPTW (and hence OP), cited correctly to
vansteenwegen2011op (AB — definition-level, safe).

**Wording problem:** "(set all prizes 1 and budget the shortest spanning path bound)" is circular —
the shortest spanning (Hamiltonian) path is the unknown. **Fix:** "and OP on metric graphs
contains Hamiltonian path: given an unweighted graph G on n vertices, take its shortest-path metric
completion, set all prizes to 1 and T_max = n − 1; an OP solution of prize n exists iff G has a
Hamiltonian path (a route collecting n unit prizes within length n − 1 uses only unit original
edges). All numbers are bounded polynomially in n, hence strong NP-hardness."

Verdict after fix: **SAFE** (standard reduction; numbers polynomially bounded ⇒ "strongly" is
justified). The final sentence (feasibility NP-complete with mandatory + incompatible + service
times, guastalla2025topstmin) is correctly scoped and abs-verified.

### §Complexity ALNS per-iteration bound — SAFE

`destroy O(q)`; `repair O(u·D·k̄·C_e)` with full-replay evaluation cost `C_e` from §5.1;
weight update `O(|O⁻|+|O⁺|)` per segment. This is a valid *conservative* bound: regret-k actually
examines only the best-k positions, and incremental evaluation would lower C_e. No change needed;
optionally note "conservative under full replay".

## 5. Identifier checks (this round)

- **DOI resolvability (doi.org HEAD):** all three newest entries resolve with 302 to the correct
  publisher: `10.1016/j.cor.2025.107170` → linkinghub.elsevier.com (S0305054825001984);
  `10.1016/j.asoc.2024.111399` → linkinghub.elsevier.com (S156849462400173X);
  `10.1177/03611981221143116` → journals.sagepub.com. (Publisher landing pages are JS/bot-gated —
  that is access policy, not a DOI defect.)
- **jaccard1901 record:** verified against e-periodica (bsv-002:1901:37, fasc. 142, pp. 547–579,
  doi 10.5169/seals-266450) and ScienceOpen/Wikimedia catalog records. Title typo in
  `references.bib`: "des Jura" → "**du Jura**".

## 6. Still-forbidden claims (must never enter the paper)

1. "CP-SAT is faster" / any comparative solver-runtime claim — no CP-SAT run exists here; the
   vendor guidance is explicitly unbenchmarked (T1); the Airbus comparative overclaim was already
   excised (T6). CP-SAT appears only as cold-comparison context.
2. "IRACE-tuned" or any automated parameter-tuning claim for our ALNS — our weights/rewards/SA
   schedule are hand-set constants; DOE-based tuning is SAILS' result, cited as theirs.
3. Any benchmark-superiority claim against published solvers, and any form of "our heuristic
   matches SAILS" — we compare only to our own greedy/local-search baselines and to our own exact
   enumerator. "State of the art" may only ever modify SAILS, attributed.
4. "K-best" or "2nd/3rd best" language for MIP-style solution pools (T3: pool ≠ K-best oracle);
   our alternatives are *sequential conditional optima/re-solves*, already labeled as such — keep it.
5. Attributing the TOPTW MILP model to gunawan2017sails (it lives in the Vansteenwegen 2009/2011
   lineage) or using "O(1) move evaluation" for marzal2024variable (their term: "incremental").
6. Generalizing R15's ×2 worst-day result beyond the Friggstad et al. study (single-company data,
   behavioral utility proxy, fixed k = 5) or attributing our used-days μ semantics to them.
7. Any claim resting on paywalled bodies the dossier recorded as absent: S5 benchmark details,
   S7 instance sizes, S8 solver/evaluation detail, S11 diversity-measure definitions, S12 method
   lists, S13 constraint forms.
8. Presenting split/rejoin routing, visa-processing chains, or the robustness layer as implemented
   or tested — they are formal extensions / future work only.
9. License overreach beyond RESEARCH_NOTES §6: e.g. caching Google Places content (banned;
   exceptions are place_id and 30-day lat/lng only), Wheelmap as CC-BY (it is ODbL, no anonymous
   API), Overture as blanket CDLA (per-record since 2025-09).
10. Community/testbed weight claims resting on C2 (8-participant contest, dead statement page —
    hidden-set lesson only).
