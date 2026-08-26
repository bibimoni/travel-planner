# Paper claims review (Companion A2) — 5 riskiest sentences in `paper/main.tex`

Ranking by reviewer-attack risk, not stylistic preference. Full claim table with
depths: `research/METHOD_EVIDENCE.md`.

## 1. Proposition 1 (§Method, `prop:canonical`) — the bare "iff" is falsifiable

> "Under FIFO ..., for any fixed day sequence and end bases, the canonical schedule is feasible
> iff any schedule for the same sequence and bases is feasible."

F7 charges `ψ^m · Σ_arcs t`, and travel durations under bucketed speed profiles are not monotone
in departure time (departing after a slow bucket shortens `Σ t`). Counterexample: one 60 km arc,
speed 60 km/h, bucket factor 0.5 for minutes 0–60: departing at 0 takes 90 min, departing at 60
takes 60 min — canonical arrives earlier but accrues *more* travel fatigue. So a delayed schedule
can be F7-feasible where the canonical one is not.

**Concrete edit:** restrict the proposition to "satisfies F1–F6 and F8 iff some schedule does",
and add: "F7 is checked on the emitted canonical schedule; the dominance extends to F7 whenever
ψ^m = 0 or durations are departure-independent."

## 2. Complexity bullet (§Complexity) — "Feasibility: strongly NP-hard" conflates decision and optimization

In the bare core, deciding feasibility is trivial (empty days are feasible). What is strongly
NP-hard is optimization (Prop. 3); feasibility becomes NP-complete only with the
mandatory+incompatible+service-time structure (guastalla2025topstmin) — which the core *does*
contain, so say exactly that.

**Concrete edit:** "Optimization: strongly NP-hard (Prop.~\ref{prop:nphard}); deciding feasibility
becomes NP-complete once mandatory and incompatible nodes meet service times
\cite{guastalla2025topstmin} — a structure our implemented core contains."

## 3. Proposition 3 (§Method, `prop:nphard`) — circular reduction wording

> "...OPTW on metric graphs contains Hamiltonian path (set all prizes 1 and budget the shortest
> spanning path bound)."

"The shortest spanning path bound" is the unknown itself. **Concrete edit:** "...contains
Hamiltonian path: for an unweighted graph G on n vertices, take its shortest-path metric
completion, set all prizes to 1 and T_max = n − 1; prize n is collectible iff G has a Hamiltonian
path."

## 4. §Related work, ALNS paragraph — our core has no precedence pairs

> "Its constraints (time windows, capacity, and precedence pairs) closely match our implemented
> core minus group semantics ..."

Precedence pairs (Røpke–Pisinger's third listed constraint) are exactly what we excluded (visa
chains are a formal extension). **Concrete edit:** "Its constraint classes (time windows,
capacity, precedence pairs) cover most of our implemented core minus group semantics ..."

## 5. §Introduction, first paragraph — Anagnostopoulos et al. *do* recommend tours

> "Group recommender systems ... typically reason about sets or rankings rather than
> time-feasible routes \cite{anagnostopoulos2017tour,...}."

A referee holding *Tour Recommendation for Groups* will object: that paper's object is an ordered
POI tour. **Concrete edit:** "...typically reason about sets, rankings, or untimed tours rather
than time-windowed, day-structured routes."

## Also fix (one line each, `references.bib` / Prop. 2)

- `jaccard1901` title typo: "...des Alpes et **des** Jura" → "...des Alpes et **du** Jura"
  (record verified: BSVSN 37 fasc. 142, 547–579, 1901; digitization doi 10.5169/seals-266450).
- Prop. 2 (`prop:count`): add the qualifier that the count is per fixed end-base sequence;
  free bases add a `|B|^D` factor. The D=1 "≈ e·n!" claim itself is correct (exactly ⌊e·n!⌋).
- §Limitations: "verification depths ... (reported per claim in Section~\ref{sec:related} ...)" —
  §Related work carries only one inline depth tag; either point only at
  `research/METHOD_EVIDENCE.md` or drop "per claim".

## Explicitly fine (do not touch)

- "are reported to stop at roughly 30–100 vertices" — hedge carries the AB/FT split correctly.
- "Gunawan et al. report state-of-the-art ..." — "report" hedge + FT depth; SAILS never claimed
  as baseline or comparator.
- TOP-ST-MIN sentence — correctly scoped to all three features, depth tagged inline.
- Friggstad doubling sentence — scoped to the source study; used-days μ delta framed as ours.
- OSM/ODbL statement — matches RESEARCH_NOTES §6.1 FT exactly.
