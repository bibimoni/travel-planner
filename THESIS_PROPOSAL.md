# Thesis Proposal

**A General Place-Based Mathematical Model for Individual and Group Trip Planning**

**Conventions.** Literature claims carry bracketed numbers resolved in the numbered bibliography
(§11); every numbered source was verified against its primary record, and the verification depth
(full text vs. abstract-only) is recorded in `research/RESEARCH_NOTES.md`. Sources marked *(carried)*
come from prior dossiers and were not re-verified in the latest pass — they are cited for context
only, never as the sole support of a required feature. Design recommendations are tagged **[R]**.
Untagged text is notation or definition. No analogies; every quantity is defined.

---

## 1. Problem statement

Given candidate **places** (points of interest, lodgings, transport nodes, and service facilities
such as consulates), one traveler or a shared party `H`, and a trip length, produce **K ≥ 1
itineraries** that: visit selected places over one or more days and countries; satisfy hard limits
(dates, budget, opening hours, accessibility, capacity, and entry rules); balance the individual
tastes of the travelers; are **pairwise diverse**; and stay executable under **uncertain** travel
and processing times. A one-person day trip within one city is a direct restriction of the same
model, not a different product mode.

The modeling unit is the **place, not the city** [R]: countries matter only through (a) border
legs, (b) entry-state feasibility, and (c) facility locations. This strictly subsumes the Tourist
Trip Design Problem (TTDP), which the literature equates with the Team Orienteering Problem with
Time Windows (TOPTW) once restricted to one base and no cross-border machinery [1][9]. The
differentiating constraint class of this thesis is the **visa-processing detour**: travel to
country A to obtain a visa for country B, with an application→issuance lag and downstream
activities conditioned on the outcome [R]. The core group scope is a **shared itinerary**: all
members follow one route, while preferences, fatigue, accessibility, citizenship, and visa
requirements remain person-specific. Split-and-rejoin routing is a named extension (§3.8), not
silently claimed by the core model [38].

## 2. Required capabilities

1. Place-based trips for one traveler or a shared party; one day/city and multiple days/countries
   are restrictions of the same model (§3, §3.7–§3.8).
2. K ≥ 1 diverse suggestions per request (§3.5-C15, §5.4).
3. Per-traveler taste parameters `θ_h`, normalized group utility, and worst-member fairness
   (§3.2–§3.4) [37][39].
4. Hard limits and soft preferences in separate tiers (§3.4).
5. Visa-processing detours per traveler: precedence with minimum day-lag, facility windows, and
   conditional activation of downstream places (C10–C11).
6. Precedence and waiting generally: early arrival waits; waiting charges the day budget [2][26].
7. Time-dependent travel times; conditional opening/service windows [2][10][12].
8. Total money budget with shared/per-person costs; per-day time budget (C6–C7).
9. Lodging/day boundaries: day = base-to-base route; consecutive days chain (C8).
10. Per-traveler fatigue, accessibility, and party-capacity feasibility (C12, C16).
11. Uncertainty via robust buffers or scenario recourse [4] (§6).
12. A clear scope boundary: shared movement in the core; split/rejoin only as an extension [38].

## 3. General model

### 3.1 Sets

| Symbol | Meaning |
|---|---|
| `H = {1,…,N}` | travelers in the party; `N = |H|`; `N = 1` recovers the individual model [37][39] |
| `P = O ∪ B ∪ T ∪ F` | places: POIs `O`, lodging bases `B`, transport nodes `T`, facilities `F` (embassies/visa centers); typed-node shape has industry precedent [24] |
| `C`, `γ: P → C` | countries; country of a place |
| `D = {1,…,D̄}` | days; day `d` starts at `A_d` with elapsed budget `B_d` |
| `M`; `E^{d,m} ⊆ P×P` | modes; arcs usable on day `d` by mode `m` (scheduled legs included) [12] |
| `Pred ⊆ P×P`, lags `δ_ij` | precedence pairs; lag in minutes or whole days (processing) |
| `Mand ⊆ P` | mandatory places [8] |
| `Exc ⊆ P×P`; `Alt_g ⊆ P` | incompatible pairs; alternative-groups (≤1 per group) [9][14] |
| `W_i^d = {[e_{iw}, l_{iw}]}` | opening/service windows of `i` on day `d` (multiple per day allowed) [2][9][15] |
| `S` | uncertainty scenarios (optional layer, §6) [4] |

### 3.2 Parameters

| Symbol | Meaning | Source |
|---|---|---|
| `θ_h`; `v_{hi}(θ_h) ≥ 0`; `R_h > 0` | traveler `h`'s taste vector, value for place `i`, and positive scale normalizer; define the shared-route coefficient `v_i^G := Σ_h ω_h v_{hi}(θ_h)/R_h`, `ω_h ≥ 0`, `Σ_h ω_h = 1`; every later unindexed `v_i(θ)` means `v_i^G` | individual profiles/aggregation [37][39]; calibration = first-party data [R] |
| `[q_i^min, q_i^max]`, `κ_i(·)` | visit-duration range with nondecreasing profit `κ_i(q)` (variable profit) — or fixed `q_i`; fixed proxy = median dwell time | [10][3] |
| `t_{ij}^m(τ)`, `c_{ij}^m(τ)` | departure-time-dependent travel time and money cost | [12]; data §8 |
| `t̃ = t̄ + σζ`, `‖ζ‖ ≤ ρ` | robust uncertainty set on deadline arcs | [4] |
| `A_d`, `B_d` | day start and elapsed-time budget (horizon `[A_d, A_d+B_d]`) | day-anchored horizon pattern [26] |
| `G` | total party money budget (hard) | spec; tiering [R] |
| `W_{hd}`, `φ_{hi}` | traveler `h`'s day-`d` fatigue budget and fatigue cost at place `i` | [R]; multi-resource caps precedent [9][15] |
| `cap_i^d`, `acc_{hi}` | available party capacity at `(i,d)` and whether place `i` is accessible/eligible for traveler `h`; `∞` means unbounded | [R] |
| `Req(h,c)`, `proc_{hp}` | entry processes required by traveler `h` for country `c`, and processing lag of process `p` | [R]; pattern components [26][6][8] |
| `flat_m`; `h_b^H`, `fee_i^H`, `c_{ij}^{H,m}(τ)` | per-ride (`flat_m=1`) versus per-seat mode flag, and party-effective lodging, admission, and travel costs computed at instance build | shared-cost patterns [24]; construction [R] |

### 3.3 Decision variables

| Symbol | Type | Meaning |
|---|---|---|
| `y_i` | `{0,1}` | place `i` visited at all (≤ once per trip) |
| `z_id` | `{0,1}` | place `i` assigned to day `d`; `Σ_d z_id = y_i` |
| `x_{ij}^{dm}` | `{0,1}` | arc `(i,j)` used on day `d` by mode `m` |
| `s_id`, `dep_id = s_id + q_id` | int | service start / departure time at `i` on day `d` [2] |
| `a_id`; aux. `w_id = s_id − a_id ≥ 0` | int | arrival time at `i` on day `d` before waiting (C4's propagation target); `w_id` is pre-service waiting (used by C14) |
| `q_id ∈ [q_i^min, q_i^max]` | int | chosen visit duration (variable-profit case) [10] |
| `u_{bd}` | `{0,1}` | base `b` hosts the night ending day `d`, declared ∀(b,d) ∈ B×{1,…,D̄}; `u_{b,0}` — the night preceding day 1, referenced by C8's day-1 coupling — is **fixed instance data**, the start-base indicator with `Σ_b u_{b,0} = 1` supplied as input |
| `dep_{b,d}` | int | absolute departure time of `b`'s day-indexed copy `b^d` (C2), declared ∀(b,d) ∈ B×D: the opening-arc departure when `u_{b,d−1} = 1`; for an overnight leg indexed on its arrival day `d+1` (C8), `dep_{b_d,d+1}` is the previous-evening absolute departure used by C4's cross-day form and C6's delay bound — so overnight legs never reference an undeclared variable [R] |
| `r_i = Σ_d d·z_id` | int | day index of the visit to `i` |
| `U_d`, `μ`, `n_d` | continuous; `n_d ∈ {0,1}` | group utility on day `d`; worst-day utility over used days; `n_d = 1` ⇔ day `d` holds a utility-bearing visit (`v_i^G > 0`; §3.4) |
| `V_h`, `ν` | continuous, nonnegative | normalized total utility of traveler `h`, `V_h = Σ_{i,d} v_{hi}(θ_h)z_{id}/R_h`; worst-member utility with `ν ≤ V_h` ∀h |
| `η_c^d` | `{0,1}` | shared-party presence in country `c` on day `d`: implied by any visit `z_id = 1` or overnight base `u_bd = 1` with `γ(i), γ(b) = c` (named for C11 readability) |

### 3.4 Objectives — lexicographic tiers [R; why not one sum: §4 row 5]

- **L0 (hard):** C1–C14 and C16 all hold; C15 governs the cross-plan alternatives layer. Hard limits are never silently traded.
- **L1 (primary):** `max Σ_d U_d + λ_D·μ + λ_H·ν`, with nonnegative dimensionless `λ_D,λ_H`, `U_d = Σ_i v_i^G z_id`, `V_h = Σ_{i,d} v_{hi}(θ_h)z_id/R_h`, and `ν ≤ V_h` ∀h (or use duration-dependent `κ_{hi}(q_id)` inside the same aggregation [10]),
  `μ ≤ U_d ∀d`. Since C2 permits an empty day (`U_d = 0`), `μ` ranges over used days only [R]:
  `μ ≤ U_d + M·(1 − n_d)` and **`μ ≤ M·Σ_d n_d`**, with the **linking constraint `z_id ≤ n_d` ∀i ∈ P∖B with `v_i(θ) > 0`, ∀d**
  — exempting utility-free nodes, deliberately (fees charge C7/L2 regardless of `n_d`, so a fee-only,
  utility-free day — e.g. a paid visa-application stop — stays exempt and cannot bind μ to zero): bases were already exact
  (`v_b(θ) = 0` ∀b ∈ B, so a bases-only day has `U_d = 0` with or without `n_d`), and granting the
  same exemption to `v_i = 0` transfer and facility nodes keeps a processing-only
  consulate day (C10/C11 generate these) from forcing `n_d = 1` at `U_d = 0`, which would collapse
  μ to zero for the whole trip and void the max-min term. A value-bearing day forces `n_d = 1`,
  and at optimum an exempt day takes `n_d = 0` (with λ > 0 any idle `n_d = 1` is a pure objective
  loss), so value-free days never bind μ. The `μ ≤ M·Σ_d n_d` clause closes the empty-trip hole:
  with no day used (`n_d = 0` ∀d — feasible via C2's direct base arcs) it forces `μ = 0`, so an
  all-empty trip earns no max-min credit; once any used day exists it is redundant, since `M`
  bounds one day's total value. `M` need only upper-bound one
  day's utility (e.g. `Σ_i v_i(θ)`), not the whole objective. Equivalently, require
  `Σ_i z_id ≥ 1 ∀d` when the trip length is fixed at exactly D̄ touring days. The max-min term
  is load-bearing: pure sum-maximization front-loads early days; maximizing the worst day
  roughly doubled worst-day value at ~zero sum loss in a 200-city production study on 5-day
  itineraries whose evaluation uses fixed-length trips with every day toured [3] — the evidence
  transfers to this used-days semantics. The additional `ν` term is the least-satisfied-member
  floor: the sum term rewards total normalized group value while `ν` prevents one traveler from
  being ignored. Average, least-misery, and disagreement-aware aggregation are established group
  recommendation choices [37][39]; `λ_H = 0` recovers pure normalized utilitarian aggregation [R].
- **L2 (secondary):** `min` money spent, travel time, fatigue overage — normalized before
  weighting (ideal/nadir scaling pattern [30]).
- **L3 (optional):** replace L1 by expected realized value over scenarios `S` (§6) [4].

### 3.5 Constraints

| # | Name | Form | Source |
|---|---|---|---|
| C1 | **Visit uniqueness** | `Σ_d z_id = y_i ≤ 1` ∀i ∈ P∖B; multi-stage facilities are instance-split [R]: one node per process stage (apply-node, collect-node), linked by a C10 precedence pair with lag `proc_{hp}` for a traveler-specific process — C1 holds per stage-node, so a two-stage consulate process is expressible without relaxing visit-once | [2] |
| C2 | **Route conservation** | per day `d`: `Σ_{j≠i,m} x_{ij}^{dm} = Σ_{j≠i,m} x_{ji}^{dm} = z_id` ∀i ∈ P∖B (no self-loops; base arcs use the same mode set `M`); one arc exits `b_{d−1}`, one enters `b_d` (empty day = direct base arc; a stay-put empty day with `b_{d−1} = b_d` would need the self-loop `x_bb` that `j ≠ i` forbids, so it routes through a day-indexed base copy `b^d` — the C1 instance-split pattern again); bases are day endpoints only [R]: C8's arc↔lodging coupling counts every arc incident on a base, so a mid-route base stop would force it to host both adjacent nights — daytime pass-through therefore runs through non-base nodes only, and daytime base services (midday rest, bag drop) use a co-located surrogate node of P∖B (instance-split, the C1 pattern) | [2][1] |
| C3 | **Subtour elimination, time-based** | C4 with `q_id + t_{ij}^m(τ) > 0` makes time strictly increase along an arc ⇒ any subtour containing such an arc is infeasible, which covers every profit-bearing node (`q_i ≥ q_i^min > 0`); degenerate zero-time cycles among co-located `q = 0` transfer nodes (`v = 0`) survive but collect no profit and charge fees via `y_i` regardless, so they cannot improve the objective — MTZ `u_j ≥ u_i + 1 − n(1−x_{ij})` is the drop-in alternative when elimination must be total [R] | [2][9]; choice [R] = time-based |
| C4 | **Temporal propagation + waiting** | `s_jd ≥ dep_id + Σ_m t_{ij}^m(dep_id)·x_{ij}^{dm} − M(1−Σ_m x_{ij}^{dm})` — i.e. arrival `a_jd ≥ dep_id + Σ_m t…x − M(1−Σx)` with `s_id ≥ a_id`; `s_id ≥ e_{iw}` when assigned, so early arrival waits. **Cross-day form** (one absolute timeline): an overnight scheduled arc `(i,j)` indexed on its arrival day `d+1` (C8) propagates identically across midnight, `s_{j,d+1} ≥ dep_{i,d+1} + Σ_m t_{ij}^m(dep_{i,d+1})·x_{ij}^{d+1,m} − M(1−Σ_m x_{ij}^{d+1,m})`, where `dep_{i,d+1}` is the previous-evening absolute departure time (e.g. a 23:00 departure from `b_d`) and `j`'s windows are day-`d+1` windows (C5) — day boundaries are budget checkpoints, not clock resets. The `t_{ij}^m(dep)·x` term is nonlinear as typed here; solver-facing it takes §3.6's FIFO piecewise-linear / CP-SAT channeling form | [2][3] |
| C5 | **Conditional opening windows** | `z_id = 1 ⇒ ∃w ∈ W_i^d: e_{iw} ≤ s_id ∧ s_id + q_id ≤ l_{iw}` | [2][9][15] |
| C6 | **Day horizon incl. waiting** | arrival at `b_d` ≤ `A_d + B_d`; elapsed time — waiting included — charged (scheduled overnight legs excepted: the leg's own elapsed charges day `d+1`'s budget, while the pre-departure wait after the last day-`d` service stays on day `d` — see C8), operationalized by **`dep_{b_d,d+1} − A_d ≤ B_d`** for an overnight leg indexed on its arrival day `d+1` (C8) — without this bound the evening wait at `b_d` would charge neither day's budget. **Day-start anchor [R]:** on the one absolute timeline, no day-`d` event precedes the day start: `s_id ≥ A_d − M(1 − z_id)` ∀i ∈ P∖B, and the start base's opening departure `dep_{b,d} ≥ A_d − M(1 − u_{b,d−1})`; an overnight leg indexed on `d+1` but departing in day `d`'s interval anchors on its departure day instead, `dep_{b_d,d+1} ≥ A_d` (with the bound above this brackets the evening departure inside day `d`'s budget window); and the evening departure cannot precede the traveler's actual arrival at the departure base, **`dep_{b_d,d+1} ≥ a_{b_d,d}`** — the symmetric link to the regular-day anchor: without it an emitted plan could declare a departure before the traveler physically reaches `b_d`, and C4's cross-day lower bound would then certify day-`d+1` mornings against an unattainable earliest arrival | [26] (elapsed-time budget), [2] |
| C7 | **Money budget (hard)** | `Σ_i fee_i^H y_i + Σ_{i,j,d,m,k} ĉ_{ij}^{H,mk} b_k^{ijdm} + Σ_{b,d} h_b^H u_{bd} ≤ G`. Party-effective inputs distinguish per-person from shared charges [R]: `fee_i^H = Σ_h fee_{hi}^{seat}` (allowing child/student prices); `ĉ_{ij}^{H,mk} = ĉ_{ij}^{mk}` when `flat_m=1` (taxi/private vehicle) and `Σ_h ĉ_{hij}^{mk}` otherwise; `h_b^H` is the cheapest room plan with capacity `N`. The same departure-bucket binaries linearize time and cost (§3.6) | spec; shared-cost shape [24]; fee budget precedent [9] |
| C8 | **Day/accommodation continuity** | day `d` is a path `b_{d−1} → … → b_d`; `Σ_b u_{bd} = 1` ∀d ∈ {1,…,D̄} — the trip's final night included; `d = 0` is excluded because `u_{b,0}` is input data (§3.3), not a decision. The start base of day `d+1` is `b_d`, enforced by the explicit arc↔lodging coupling `Σ_{i∈P,m} x_{ib}^{dm} = u_{bd}` ∧ `Σ_{j∈P,m} x_{bj}^{dm} = u_{b,d−1}` ∀b ∈ B — this is C2's one-exit/one-entry, not an assertion. Since the coupling counts every arc incident on `b`, bases appear at day endpoints only (C2). Inter-region transfers are ordinary arcs, possibly overnight and scheduled; they remain exempt from C6's arrival bound on the departure day. An overnight leg is indexed on its **arrival day** `d+1` [R]: it fills the single opening arc out of `b_d` that the coupling allows on day `d+1`, arrives either at a non-base node (touring continues to `b_{d+1}`) or — on a pure transfer day — directly at `b_{d+1}` as the day's direct base arc (empty-day pattern); the leg's elapsed charges day `d+1`'s budget while the pre-departure wait at `b_d` charges day `d` (C6), and propagation across midnight is C4's cross-day form on one absolute trip timeline | [2][3]; lodging-as-decision [24] |
| C9 | **Mandatory/optional** | `y_i = 1` ∀i ∈ Mand; optional places are objective-selected | [8] |
| C10 | **Precedence / min-lag** | `(i,j,δ) ∈ Pred ⇒ r_j ≥ r_i + δ_days − M(2 − y_i − y_j)` — selection-conditional; without the guard an unselected pair (`r_i = r_j = 0`) would make every lagged pair mandatory, contradicting C9. Facility stage pairs (C1's split nodes) additionally couple `y_j = y_i` in both directions — apply ⇔ collect; one-directional `y_j ≥ y_i` alone would admit collect-without-apply (`ρ_apply = 0`, `ρ_issue = proc_{hp}` a fiction) — objective-dominated since facility nodes carry `v = 0` and C11 binds `y_apply`, but unsound and rejected here — so their lag binds unconditionally. Same-day clause (lag's intra-day part `δ^min_ij`), day-indexed and guarded, enforced **through the actual selected route**: `z_id = z_jd = 1 ⇒ s_jd ≥ dep_id + δ^min_ij`. No direct-travel bound is invoked: C4 makes time strictly increase along every selected arc (`q + t > 0`), so the timing clause both orders `i` before `j` on the day-`d` path (a `j`-then-`i` route would force `s_jd < dep_id`, contradiction) and charges exactly the arcs the route selects — scheduled/time-dependent networks therefore need no triangle-inequality assumption (§6), and unselected pairs (`z = 0`) never fire | [6][26]; pickup-before-delivery pairing [7]; joint selection+precedence+depot-loop skeleton [29] |
| C11 | **Entry-state feasibility (per-traveler visa layer)** | Shared presence in `c` on day `d` (`η_c^d = 1`, coupled by `η_c^d ≥ z_id` when `γ(i)=c` and `η_c^d ≥ u_bd` when `γ(b)=c`; optionally by transit-entry arcs) implies **every member is admissible**: for each `h∈H` and `p∈Req(h,c)`, `η_c^d = 1 ⇒ ρ_{hp}^{issue} ≤ d`, where `ρ_{hp}^{issue}=ρ_{hp}^{apply}+proc_{hp}` and `ρ_{hp}^{apply}=r_{apply(h,p)}`. Each member/process uses C1's stage-split apply/collect nodes, C10 couples both stages and enforces the lag, and `y_{apply(h,p)} ≥ η_c^d` prevents an unselected process from satisfying the implication vacuously. Members with the same process may alias a shared appointment node when the data source permits it; an already-held visa removes `p` from `Req(h,c)`. Optional variant: traveler `h` must be absent from the processing country during `[ρ_{hp}^{apply},ρ_{hp}^{issue})` | [R]; components [8][6][26]; group replication closes the plural-citizenship gap identified in `research/MULTI_PERSON_RESEARCH.md` |
| C12 | **Per-traveler resource/fatigue** | `Σ_i φ_{hi} z_id + Σ_{i,j,m} ψ_h^m t_{ij}^m(dep_id)x_{ij}^{dm} ≤ W_{hd}` ∀h,d (hard) or a per-member overage penalty (soft); `ψ_h^m` maps travel time to fatigue for member `h`. Pace cap = max legs/day. `φ_{hi}` may absorb dwell and pre-service waiting, or be parameterized per unit when those must be charged explicitly [R] | [R]; multi-resource precedent [9][15] |
| C13 | **Incompatibility / alternatives-of-kind** | `y_i + y_j ≤ 1` ∀(i,j) ∈ Exc; `Σ_{i∈Alt_g} y_i ≤ 1` ∀g | [9][14] |
| C14 | **Robustness of deadline chains** | on a flight/border/appointment chain `Q` (arcs and their nodes, all on day `d`): `Σ_{(i,j)∈Q} Σ_m (t̄_{ij}^m + ρσ_{ij}^m) x_{ij}^{dm} + Σ_{i∈Q} (q_id + w_id) ≤ B_d`, where `w_id = s_id − a_id ≥ 0` is pre-service waiting against the buffered arrival `a_id` — early arrival at a closed border/appointment window charges the deadline, and service at every chained node counts; `Q` is restricted to a single day `d` [R]: a chain straddling an overnight leg is split at the base into per-day residual chains, each checked against its own `B_d`. Flight/appointment deadlines are absolute times, so the **normative feasibility check is the per-node absolute deadline `a_id + w_id + q_id ≤ L_i`** ∀ deadline nodes `i ∈ Q` — nothing violating an `L_i` is feasible. The elapsed-budget sum above runs against the day budget `B_d` and is named as **conservative heuristic screening only** [R], valid under its stated assumption that the chain begins at day start `A_d` with its deadline at the day-end bound `A_d + B_d`; a chain interior to the day (pre-chain elapsed time uncharged in the sum) can pass the screening form while the realized plan misses a deadline `L_i < A_d + B_d`, so the `B_d` form never substitutes for the per-node check. The counterpart as written is a **box-uncertainty** form — every chained leg charged its full `ρσ` buffer simultaneously, the conservative extreme of [4]'s robust lineage; if the §6 `ρ` calibration shows over-buffering, the budget-of-uncertainty variant (a Γ-cap on the number of simultaneously buffered legs, nominal at Γ = 0) is the cheaper interpolation [R] | [4] |
| C15 | **K-diversity (alternatives layer)** | plans `a,b`: `Δ(a,b) ≥ D_min` with `Δ` the Jaccard distance over day-assignment sets `{(i,d) : z_id = 1}`; equal day-sets reordered within a day score `Δ = 0` — order-only variants are not diverse by design (semantic diversity comes from the θ-sweep, §5.4(c)) | [11]; §5.4 for the practical route |
| C16 | **Party capacity / accessibility** | shared-route feasibility requires `N·z_id ≤ cap_i^d` and `z_id ≤ acc_{hi}` ∀h,i,d; when capacity is window-specific, C5's selected-window binary `ξ_{iwd}` obeys `N·ξ_{iwd} ≤ cap_i^{dw}`. For capacity-limited transport, `N·x_{ij}^{dm} ≤ cap_{ij}^{dm}`; lodging `h_b^H` is defined only for room plans housing `N`. Assignments with capacity below `N` are removed at instance build. Thus one available ticket/seat/room cannot certify a larger party [R] | [R]; party-capacity gap and transfer patterns synthesized in `research/MULTI_PERSON_RESEARCH.md` |

### 3.6 Linearization and solver-facing notes [R]

- **Waiting** `s = max(a, e)` linearizes as `s ≥ a`, `s ≥ e` (the horizon pushes times down).
- **Time-dependent `t(dep)` and `c(dep)`:** FIFO piecewise-linear buckets (30–60 min urban; exact for scheduled
  legs). Exact form: per arc, bucket binaries `b_k^{ijdm} ∈ {0,1}` with `Σ_k b_k^{ijdm} = x_{ij}^{dm}` ∀m;
  `dep_id` channeled into bucket `k`'s departure interval when `b_k = 1`, and the C4 term becomes
  linear, `a_jd ≥ dep_id + Σ_{k,m} t̂_{ij}^{mk}·b_k^{ijdm} − M(1 − Σ_m x_{ij}^{dm})`, where `t̂^{mk}`
  is the FIFO-PWL travel time of bucket `k` (interpolation knots sited on the true function as a
  FIFO-consistent under-approximation, `t̂ ≤ t`; the relaxation then bounds travel time from below,
  which keeps its lower bounds valid). **The same binaries serve C7's money term**: per arc-day-mode the
  cost is `Σ_k ĉ_{ij}^{mk}·b_k^{ijdm}`, with `ĉ^{mk}` the bucket-`k` cost — one bucketization linearizes
  both time-dependent quantities, and a bucket-constant cost is the degenerate case (`ĉ^{mk}` equal ∀k).
  CP-SAT needs none of this: integer-second domains plus channeling, `t(dep)`/`c(dep)` as table lookups
  [20][25].
- **Products of binaries** (`x·z`): standard big-M / auxiliary binaries.
- **`r_i = Σ d·z_id`, `μ ≤ U_d + M(1−n_d)`, `z_id ≤ n_d`, `ν ≤ V_h`, and C16:** already linear.
- **Variable profit `κ(q)`:** piecewise-linear (SOS2) [10].
- **Jaccard in C15:** for plan pair `(a,b)`, intersection detectors `w_{id}^{ab} = z_{id}^a ∧
  z_{id}^b` need the full AND linearization `w_{id}^{ab} ≤ z_{id}^a`, `w_{id}^{ab} ≤ z_{id}^b`,
  `w_{id}^{ab} ≥ z_{id}^a + z_{id}^b − 1` — with only the last, `w` floats free and is not an
  intersection count. The floor is then all-linear: `Σ_{i,d} w_{id}^{ab} ≤ (1 − D_min)·|∪_{ab}|`
  with `|∪_{ab}| = Σ_{i,d} (z_{id}^a + z_{id}^b) − Σ_{i,d} w_{id}^{ab}` (`Δ = 1 − |∩|/|∪| ≥ D_min
  ⇔ |∩| ≤ (1−D_min)·|∪|`; the mirrored inequality `Σw ≥ (1 − D_max)·|∪|` is the ceiling variant).
  Quadratic in K, so diversity is delegated to solver pools with max-distance modes (§5.4) [11][23].
- **C5 disjunction:** one binary `ξ_{iwd}` per window (shared with C16 capacity), or CP optional intervals [20].
- **Integer-only coefficients** (CP-SAT): times in seconds, money in cents [20].

### 3.7 Reductions — why "general," and how that gets tested

Set `N=1` to recover the individual model exactly. Disable multi-day (`D̄=1`), cross-border
(C11 and the day-lag part of C10), variable profit, and diversity to obtain textbook **OPTW**.
Several days and one base obtain **TOPTW** [1][2]; restricting every place to one metro/country
is the same-city case, not a separate model. Add multi-resource caps to obtain **MC-TOP-MTW** [15]
and pickup-before-delivery pairs to obtain a **PDPTW fragment** [7]. Each reduced form has public
benchmarks with known optima or best-knowns (304 Solomon/Cordeau-derived TOPTW instances [2];
OP/TOP sets in the KU Leuven MIM catalogue [18], carried).

**End-of-trip convention [R]:** the trip is open — C8 never forces `b_{D̄}` back to the start base
(return-home is an optional instance clause pinning the last base); in the reductions every base
collapses to the single depot, so each route closes there and TOPTW's depot-loop form is matched
exactly. A same-day home-return instance supplies a zero-cost home/end base; otherwise C8 correctly
prices the final night. **Reduction test [R]:** the full model with features off must reproduce the
published results, and `N=1` must reproduce the pre-group formulation exactly.

### 3.8 Shared-party scope and split/rejoin boundary [R]

The core group mode keeps one `z`, `x`, clock, and base sequence for the whole party. Person-specific
quantities enter through `v_{hi}`, `W_{hd}`, `acc_{hi}`, C11, and C16; therefore the routing binary
count does not multiply by `N`. This is sufficient for a family or group of friends that moves
together, including a one-day visit within one city [37][39].

True split/rejoin routing needs `z_{hid}`, `x_{hij}^{dm}`, person-specific times and bases, plus
rendezvous equalities such as `s_{hid}=s_{h'id}` at selected meeting nodes. Primary group-tour work
uses separate schedules per member to express joining, waiting, and forking [38]. Those variables
multiply the dominant arc family by `N`; they are documented as future work, not part of C1–C16.

## 4. Diagnosis of the initial ("screenshot") formulation

Initial draft: binaries `y_id`, day arcs `x_ijd`, one start-time variable; objective
`w1·enjoyment − w2·travel − w3·fatigue`.

| # | Defect | Consequence | Repair |
|---|---|---|---|
| 1 | Start time not linked to arcs | times decouple from order; physically impossible schedules pass | C4 propagation [2][3] |
| 2 | No base/anchor nodes | days unchained; no overnight continuity | bases `b_d`, C8 [2][3][24] |
| 3 | Day budget on travel+visit only | waiting overruns the day | elapsed horizon C6 [26] |
| 4 | Static `t_ij` | transit/flights are departure-time-dependent | `t_{ij}^m(τ)` [12] |
| 5 | One weighted sum across units | incomparable units; untunable; no hard budget | tiers L0–L2, max-min [3][30] |
| 6 | Constant per-place enjoyment | no taste, no diminishing returns | `v_i(θ)` [3][10]; duration-dependent `κ(q)` [10] |
| 7 | No mandatory/precedence | visa trips inexpressible | C9–C11 [8][6][26][7] |
| 8 | No uncertainty | first delay breaks the plan | C14, §6 [4] |
| 9 | Single solution | spec wants alternatives | §5.4 [11][20][22][23] |
| 10 | Raw complete graph | borders/schedules have structure | typed places + scheduled arcs [24] |
| 11 | City-level indexing | product is place-level | all indices over `P` [R] |

## 5. Solution methods

The mathematical model is solver-independent. The thesis will compare exact and heuristic
approaches before fixing an implementation method; the hybrid below is a testable candidate, not
part of the problem definition [R].

### 5.1 Comparison

| Method | Guarantees | Fit to the model | Scale reality | Verdict [R] |
|---|---|---|---|---|
| LP relaxation / approximation | provable bounds | lacks TW/precedence machinery | mostly theoretical here — C4–C6/C10's big-M propagation weakens the relaxation, so the bound is loose where the model is hardest | bound provider |
| MILP (arc-flow + big-M) | exact on small `P`; pools ⇒ alternatives [11] | expresses C1–C16 directly | exact methods stop ≈30–100 vertices [1][9] | small cores; certifier; pool source |
| CP / CP-SAT | exact w/ proof if closed; native intervals, disjunctions; integer-only [20]; production stack = heuristics + CP polish [21][25] | best native fit for C4–C6, C10 | strong at per-day scale | per-day exact & repair engine |
| Exact DP (bidirectional bounded, decremental state-space relaxation; precedence-aware relaxation) | exact at OPTW scale [5], precedence+TW jointly [6] | matches day path + precedence core | memory-bound, pseudo-polynomial | optional small-core exact pass |
| ILS / SA-hybrid (SAILS), GRASP-ELS, ACS for the time-dependent OP [17], memetic GA+local search for multi-day trip design [13] | none | absorb rich constraints; SAILS state of the art on 304 TOPTW instances, 50 new best-knowns [2]; ILS fastest, GRASP-ELS best quality [9]; incremental move evaluation [10] | seconds at 288-vertex scale [2] | strong baseline |
| **ALNS**: Shaw/worst/random destroy + regret-k repair + adaptive weights + SA acceptance | none; validated on PDPTW ⊇ precedence [7]; parameters transferred to 11 VRP variants [7] | destroy/repair = itinerary repair; O(1)-style incremental move costs [7] | sub-second iterations [7] | **flagship search** |

### 5.2 Candidate architecture to evaluate — hybrid exact + ALNS/LNS [R]

1. **Macro (assignment):** small MILP/CP-SAT: places → days, base choice `b_d`; C1, C7–C9,
   day-level C10/C11/C16. Travel aggregated by regional centroids keeps it small.
2. **Meso (base/leg sequencing):** bases and inter-region legs on day-expanded nodes; small
   DP/label-setting in the spirit of [5][6]; border legs carry scheduled windows [12].
3. **Micro (per-day routing):** ALNS (Shaw-related removal of spatial-temporal clusters,
   worst-removal, day-route removal; regret-k repair with noise; SA acceptance; adaptive operator
   weights [7]) seeded by `score²/Δtime` greedy insertion [2]. **CP-SAT re-optimizes the destroyed
   subproblem** (destroy heuristically, repair exactly — canonical CP-LNS coupling [19]) and
   certifies small days [20][21]; days with ≤ ~30 candidates may go straight to CP-SAT/DP [9][5]
   (threshold asserted from [9]'s exact-scale data, not derived; the meso DP layer likewise
   carries no complexity/size estimate — both flagged for calibration in §9).
4. **Objective layering:** macro solves L0+L1 with the day-fairness `μ` and member-fairness `ν`
   terms; the day max-min layer issues per-day targets `T` to micro via binary search — the
   algorithmic pattern of [3]. Computing a shared-route move score costs `O(N)` across members but
   does not add route binaries; only the out-of-scope split/rejoin variant multiplies `x` by `N`.

### 5.3 Degradation strategy — always returns an answer [R]

- **Timeout with incumbent** → incumbent + optimality gap (CP-SAT FEASIBLE [20]).
- **Timeout without incumbent** → greedy insertion + ILS fallback, always fast [2][9].
- **INFEASIBLE** → minimal conflicting constraint set with ranked one-click relaxations
  (QUICKXPLAIN-style minimal-preferred conflicts/relaxations [33] — ranking requires a user
  preference ordering over constraints, supplied here by the fixed relaxation order below); never silently relax. Order: soft penalties → drop optional
  places → drop mandatory at fixed penalty with user alert — the abandon-with-fixed-cost valve
  [26]; even finding a feasible solution is NP-complete once service times combine with
  mandatory & incompatible nodes (TOP-ST-MIN), so this path must exist [14].
- **UNKNOWN / drift** → degrade fidelity (static times, single window per place), never
  constraint soundness.

### 5.4 Alternatives (K-diversity), practical route

(a) Solver pools in one run — one-tree/solution-pool [11], CP-SAT `enumerate_all_solutions` [20],
Gurobi pool via Pyomo [23] — filtered to `Δ ≥ D_min`, since pools promise "acceptable diversity",
not a minimum distance [11][22]. (b) Sequential re-solves with no-good cuts for certified k-best
when demanded [22][23]. (c) Sweep the negotiated party profile or selected `θ_h` axes (pace,
categories, frugality) so alternatives are semantically different, not perturbations [R]. Pooled
alternatives are not ranked K-best —
label them "alternatives" [22].

## 6. Uncertainty

Two sourced patterns, chosen per leg type [4]:
- **Robust buffers (planning time):** deadline chains (flight→border→appointment) take C14 with
  per-leg-type `ρ`; in the source case study the nominal tour completed with probability 0.568
  while `ρ = 0.5` maximized expected profit — buffers on deadline legs are not optional.
- **Scenario recourse (execution time):** two-stage plan-then-abort/skip with lost-profit recourse,
  solved by sample-average approximation with statistical gap estimates; optimize *expected
  realized* value, not planned value. Visa outcome (approve/deny) is a scenario: country-`c`
  places activate only in the approve scenario [R: conditional activation], and the trip suffix is
  re-optimized on realization — mid-trip re-optimization also has industry precedent [24].
- **Failure modes to avoid [4]:** uncorrected two-stage models over-pack (any reachable node pays
  off) — the recourse term is the correction; the triangle inequality can fail under random
  weights — never exploit it inside scenario code.

## 7. Input / output / UX flow

Each stage pattern is individually source-backed (verification depths in RESEARCH_NOTES): mixed-initiative
shared control [32]; critique-based refinement [34] ("cheaper", "slower pace" are unit critiques — the
survey's scope is recommenders generally, not travel); explanation interfaces improving acceptance [35]
(metadata-verified only); minimal conflicts and preferred relaxations for infeasible specs [33]; user-centric
quality/usability/trust measurement [36] (the framework paper — the branded ResQue questionnaire is its 2012
follow-up, not cited here). Five stages: **Specify** (hard limits: dates, budget, party members,
per-member citizenship/accessibility/fatigue requirements, required processes; taste: ~5 sliders
per member or a negotiated party profile) → **Review candidates** (1–3 structurally different
itineraries on synchronized map + timeline, including per-member satisfaction `V_h`) → **Compare &
choose** ("why this differs" captions) → **Refine** (critique chips update the relevant `θ_h` or
the negotiated profile; pin-and-replan adds
fixed-place constraints) → **Commit** (trip record; monitoring and reactive replan with diffs, no
silent swaps). Infeasible specs return a conflict report with ranked relaxations, not a weakened
plan. Explanation surfaces — why this plan / why this visit / why not X — trace to model
quantities (governing constraint + slack at each node/leg).

## 8. Data categories and representative sources

Re-verified **2026-08-27** by nine per-category single-source passes against primary pages (one per table row; licenses, ToS
restrictions, and URLs checked on the owning source — FT unless noted MD = gated/blocked, verified at docs-landing level only,
never overclaimed). Per-source URLs, depths, and caveats: RESEARCH_NOTES §6.

| Category | Representative primary sources | Hard caveat |
|---|---|---|
| Places/POIs | OpenStreetMap (ODbL 1.0: attribution + share-alike), Overture Places (per-record licensing since the 2025-09 release: CDLA-Permissive-2.0 / Apache-2.0 / CC0-1.0 by source; monthly releases), Wikidata (CC0), GeoNames (CC-BY 4.0 per dump readme; daily dumps) | conflation (Overture self-documents duplicates/junk; ODbL contamination when joining to OSM); uneven coverage; GeoNames is a gazetteer, not a venue layer |
| Routing/transit | GTFS/GTFS-RT via Mobility Database (CC0 catalog metadata; **each feed carries its own license**; ~6.5k feeds, status field must be filtered), NeTEx (CEN/TS 16614 format; feeds via EU National Access Points), OSRM (BSD-2; public demo is non-commercial/1-rps — self-host), OpenTripPlanner (LGPLv3+) | informal transit: no systematic open coverage (rare research exceptions, e.g. Nairobi matatu GTFS); cross-border stitching is the implementer's problem |
| Opening hours | OSM `opening_hours` (machine-evaluable spec; ~4.8M tagged objects 2026-08; ODbL; mature open parsers) | only open global hours layer found; Google Places content not cacheable (GMP ToS §3.2.3(b) — exceptions: place_id indefinitely, lat/lng 30 days) |
| Prices/FX | ECB FX reference (free reuse incl. commercial with source attribution, per ECB usage policy; ~16:00 CET working days; "information purposes only"), World Bank indicators (CC-BY 4.0; annual-lag freshness) | no comprehensive open per-POI price layer: Wikidata P2555/`fee`, OSM `charge`, Open Prices exist but are sparse/free-text/off-scope |
| Lodging | Booking Demand API (Managed-affiliate contract), Expedia Rapid (partner application + site review); Airbnb: partner API exists but host-side, NDA/security-review gated, ToS bans retaining content copies — no consumer API | no open path to live rates/availability → prototype: nightly budget anchor |
| Weather | Open-Meteo (CC-BY 4.0, attribution mandatory; free tier non-commercial + rate-limited), ECMWF open data (CC-BY 4.0; real-time feed, ~2–3-day rolling archive at 0.25°, no open seasonal/S2S yet) | commercial use of Open-Meteo needs a paid plan; ECMWF open subset is real-time-only, lower-res than native IFS |
| Safety/advisories | US State Dept (RSS advisory feed verified live; catalog JSON gated from our network), UK FCDO (GOV.UK Content API, OGL v3 attribution), Smartraveller (CC-BY content but commercial reuse of downloads needs consent — legal review), GDACS (free + attribution; "supplement, not authority" disclaimers) | scales not comparable (US 4-level; FCDO categorical; GDACS disaster-impact, not traveller safety) — display side by side |
| **Visa/borders** | IATA Timatic, sherpa° (both commercially gated; ToS/schemas not public — MD); open fallback: passport-index matrix `imorte/passport-index-data` (MIT repo over scraped upstream — provenance needs care); OSM `office=diplomatic` (~17k missions incl. visa-service subtags; ODbL) | **consular jurisdictions not published as structured data** (legal/procedural text only — EU Visa Code Art. 6); processing times now published as human-facing pages/tools (UK, CA — FT; US per-city wait table — MD), no stable official APIs → hand-curated pilot-corridor table re-checked against those pages |
| Accessibility | OSM `wheelchair` (~3.96M objects = 0.03% of OSM 2026-08; values yes/limited/no/designated), Wheelmap (ODbL data on OSM; **no anonymous public API** — key-gated/contact) | sparse; "unknown" ≠ "inaccessible" (OSM has no default value) |
| Taste | none exists — first-party: per-member `θ_h`, negotiated group profile, accept/reject log | normalize individual scales before aggregation [37][39]; keep user data clear of third-party ToS |

Every record carries `{source, id, license, retrieved_at, ttl}`; constraint-affecting facts show
`data_as_of`. Pilot: one metro + one cross-border pair, all-open stack.

## 9. Implementation and experimental evaluation

**Stack [R]:** Python + OR-Tools (CP-SAT + routing library) [20][21]; JSON instance format; CLI;
no GUI.

**Ladder [R]:** v0 single-day OPTW core + independent checker → v1 shared-party utility,
capacity, and accessibility (`N=1` equivalence retained) → v2 multi-day bases/legs + K alternatives
→ v3 per-member cross-border precedence/min-lag + scenario layer.

**Benchmarks.**
- **Reduction tests** (§3.7): features off ⇒ reproduce published OP/TOP/TOPTW optima/best-knowns
  (Solomon/Cordeau sets [2]; MIM catalogue [18], carried); `N=1` must exactly match the pre-group
  model. The cheapest strong correctness argument.
- **Group tests:** compare utilitarian (`λ_H=0`) and worst-member fairness on synthetic preference
  profiles; report each member's loss versus their solo optimum and the variance of `V_h`, following
  the evaluation questions used for group tours [39].
- **Max-min sanity:** replicate the qualitative worst-day gain of [3] on generated graphs.
- **Synthetic generator [R]:** clustered places; k-country borders (grid/Voronoi); day windows;
  0–2 visa chains with processing lags; tightness sweep; ≥30 seeds per cell; generator + seeds
  published.
- **Held-out families:** visible/hidden split — provisional vs. hidden scores measurably diverge
  in contest practice [27] (weak source; used as a norm, not evidence).

**Metrics [R]:** feasibility rate; optimality gap vs. CP-SAT bound; utility-vs-time curves;
diversity-vs-utility-loss frontier (ideal/nadir normalization, hypervolume [30]); scenario
robustness (mean/worst realized value); Wilcoxon signed-rank vs. strongest baseline.

**Ablations [R]:** destroy-operator set; adaptive weights on/off (LNS vs. ALNS); repair =
greedy vs. CP-SAT; max-min term on/off (predicts degenerate late days [3]; read against the §3.4 used-days definition
  that exempts `v_i = 0` processing/transfer days — otherwise the on-prediction confounds
  with the zero-μ artifact the exemption removes); `ρ` sweep; pool vs.
no-good-cut diversity; meso DP layer on/off (macro-only fallback); group utility = normalized sum
vs. worst-member term; shared/per-seat pricing; capacity pruning on/off.

**UX evaluation [R].** One small study, consistent with the CLI-first scope: a thin map+timeline review
prototype (the only UI built) driven by the solver, run as a **within-subject comparison** (n ≈ 12–16,
order counterbalanced) against a ranked-list baseline of the same K itineraries. Tasks: (a) pick and
refine to a feasible itinerary under a scripted hard limit; (b) resolve one infeasible spec via the
conflict report. Metrics: **task success**; **constraint violations** of user-edited plans, counted by
the independent checker rather than self-report; time-to-decision; and a short usability/trust item set
in the user-centric framework of [36] (instrument adapted, not claimed as validated ResQue). Secondary
hypothesis from [35]: explanation captions raise acceptance of the recommended plan. Wilcoxon
signed-rank as for the solver metrics. What this does not test: taste-vector calibration (§10) — the
study validates the interaction layer only.

**Independent checker [R]:** a few hundred lines, no optimization; replays any emitted itinerary
asserting C1–C16 in the repaired forms above (the §3.4 used-days and member-fairness forms — `μ ≤ U_d + M(1−n_d)`,
`z_id ≤ n_d`, and `μ ≤ M·Σ_d n_d`, which must yield `μ = 0` on the all-empty trip; both-directions C10 stage coupling, C10 same-day route-timing
clause — asserted from replayed times, no direct-arc assumption, C6 day-start anchor — no day-`d` event
before `A_d`, overnight-leg departures anchored on their departure day and ordered after the day-`d` arrival at the departure base (`dep_{b_d,d+1} ≥ a_{b_d,d}`), C14's normative per-node absolute-deadline check `a_id + w_id + q_id ≤ L_i`, with the `B_d` box form asserted only as conservative screening), plus `ν ≤ V_h` for every member, per-member C11 visa chains, C16 capacity/accessibility, and shared-versus-per-seat C7 costs, so a niche gap cannot silently ship. Every solver output in every experiment
passes through it; bugs surface as checker failures, scores cross-checked against published
best-knowns [18].

## 10. Limitations and ethics

- **UX:** the §7 design now rests on individually verified sources [32]–[36]; two are metadata-depth
  ([35][36], ACM full texts blocked), so no instrument- or result-level claim rests on them (the
  ResQue questionnaire name/instrument belongs to the 2012 follow-up of [36] and is not cited). The
  §9 within-subject study is planned but not run — all UX benefits in this proposal are hypotheses,
  not established results.
- **Evidence limits:** seven of 25 sources were verifiable only at abstract level (paywalled
  bodies); no required feature depends on their unverified internals (RESEARCH_NOTES §2, §4).
- **Model limits:** calibrating `v_{hi}(θ_h)`, `R_h`, and `W_{hd}` is an open data problem;
  literature offers only popularity/median-dwell proxies [3]. Group-aggregation studies establish
  several defensible rules rather than one universally correct rule [37][39], so normalized sum
  versus worst-member fairness is an evaluated design choice. Taste stays explicit parameters,
  not a learned model (scope cut [R]).
- **Group scope:** the core emits one shared route. Separate member routes, temporary subgrouping,
  and split/rejoin synchronization are future work [38]. Live ticket/room capacity is often gated
  or stale; C16 therefore surfaces `data_as_of` and treats unknown capacity as unknown, never as
  guaranteed availability.
- **Visa layer:** processing times and consular jurisdictions are unstructured; the pilot uses a
  hand-curated table verified per corridor. Wrong visa advice is the worst product failure: surface
  sources and freshness, defer to Timatic/embassy at decision time, never fabricate confidence.
- **Ethics/compliance [R]:** honor licenses and ToS (notably the Google Places no-cache ban on substantive content — only place_id and 30-day lat/lng are exempt, §8); user
  taste data stays first-party and inspectable; present government advisories side by side rather
  than merged; accessibility defaults to "unknown"; the popularity-based utility proxy [3] risks
  reinforcing already-famous places — counter with the diversity layer (§5.4) and category caps
  (C13).

## 11. Bibliography

**Academic — verified against primary record (depth in RESEARCH_NOTES §1):**
1. Vansteenwegen, P., Souffriau, W., Van Oudheusden, D. (2011). The orienteering problem: A survey. *European Journal of Operational Research* 209(1):1–10. doi:10.1016/j.ejor.2010.03.045.
2. Gunawan, A., Lau, H.C., Vansteenwegen, P., Lu, K. (2017). Well-tuned algorithms for the Team Orienteering Problem with Time Windows. *Journal of the Operational Research Society* 68(8):861–876. doi:10.1057/s41274-017-0244-1.
3. Friggstad, Z., Gollapudi, S., Kollias, K., Sarlos, T., Swamy, C., Tomkins, A. (2018). Orienteering Algorithms for Generating Travel Itineraries. *WSDM 2018*, 180–188. doi:10.1145/3159652.3159697.
4. Evers, L., Glorie, K., van der Ster, S., Barros, A., Monsuur, H. (2012). The Orienteering Problem under Uncertainty: Stochastic Programming and Robust Optimization compared. Econometric Institute Report EI 2012-21, Erasmus University Rotterdam. https://repub.eur.nl/pub/37193/EI2012-21.pdf.
5. Righini, G., Salani, M. (2009). Decremental state space relaxation strategies and initialization heuristics for solving the Orienteering Problem with Time Windows with dynamic programming. *Computers & Operations Research* 36(4):1191–1203. doi:10.1016/j.cor.2008.01.003. (+ Tech. Rep. 91-2006, DTI, Univ. Milano, hdl.handle.net/2434/6449.)
6. Mingozzi, A., Bianco, L., Ricciardelli, S. (1997). Dynamic Programming Strategies for the Traveling Salesman Problem with Time Window and Precedence Constraints. *Operations Research* 45(3):365–377. doi:10.1287/opre.45.3.365.
7. Røpke, S., Pisinger, D. (2006). An Adaptive Large Neighborhood Search Heuristic for the Pickup and Delivery Problem with Time Windows. *Transportation Science* 40:455–472. doi:10.1287/trsc.1050.0135.
8. Li, Z., Hu, X. (2011). The orienteering problem with compulsory nodes and time window. *ICSSSM'11*, Tianjin, 1–4. doi:10.1109/ICSSSM.2011.5959526.
9. Gavalas, D., Konstantopoulos, C., Mastakas, K., Pantziou, G. (2014). A survey on algorithmic approaches for solving tourist trip design problems. *Journal of Heuristics* 20(3):291–328. doi:10.1007/s10732-014-9242-5 (OA preprint: ECOMPASS TR-010).
10. Marzal, E., Sebastia, L. (2024). Solving the tourist trip design problem with time windows and variable profit using incremental local search. *Applied Soft Computing* 155:111399. doi:10.1016/j.asoc.2024.111399 (open access).
11. Danna, E., Fenelon, M., Gu, Z., Wunderling, R. (2007). Generating Multiple Solutions for Mixed Integer Programming Problems. *IPCO 2007*, LNCS 4513, 280–294. doi:10.1007/978-3-540-72792-7_22.
12. Gendreau, M., Ghiani, G., Guerriero, E. (2015). Time-dependent routing problems: A review. *Computers & Operations Research* 64:189–197. doi:10.1016/j.cor.2015.06.001.
13. Zhong, J., Wang, X., Li, L. (2023). Optimization for the Multiday Urban Personalized Trip Design Problem With Time Windows and Transportation Mode Recommendations. *Transportation Research Record* 2677(5):1349–1366. doi:10.1177/03611981221143116.
14. Guastalla, A., Aringhieri, R., Hosteins, P. (2025). The team orienteering problem with service times and mandatory & incompatible nodes (TOP-ST-MIN). *Computers & Operations Research* 183:107170. doi:10.1016/j.cor.2025.107170. Preprint: arXiv:2410.12368 (math.OC, 2024-10-16). *(bibliographic record verified via Crossref; arXiv abstract fetched this round — it states the NP-complete-feasibility result verbatim, upgrading the claim to abstract-verified; journal full text not fetched — the result covers the full problem: service times + mandatory + incompatible)*

**Academic — carried from prior dossier (context only; [17] spot-checked against the Crossref record this round):**
15. Souffriau, W., Vansteenwegen, P., Vanden Berghe, G., Van Oudheusden, D. (2013). The Multiconstraint Team Orienteering Problem with Multiple Time Windows. *Transportation Science* 47(1):53–63. doi:10.1287/trsc.1110.0377. *(carried)*
16. Chao, I.-M., Golden, B., Wasil, E. (1996). The team orienteering problem. *EJOR* 88(3):464–474. doi:10.1016/0377-2217(94)00289-4. *(carried)*
17. Verbeeck, C., Vansteenwegen, P., Aghezzaf, E.-H. (2017). The time-dependent orienteering problem with time windows: a fast ant colony system. *Annals of Operations Research* 254(1–2):481–505. doi:10.1007/s10479-017-2409-3. *(bibliographic record spot-checked via Crossref this round; full text not fetched — context only)*
18. KU Leuven MIM group. *The Orienteering Problem: Test Instances.* https://www.mech.kuleuven.be/en/mim/op *(carried)*
19. Shaw, P. (1998). Using Constraint Programming and Local Search Methods to Solve Vehicle Routing Problems. *CP-98*. *(carried)*

**Technical / industry — verified:**
20. Google OR-Tools. *Using the CP-SAT Solver* (docs, updated 2024-08-28). https://developers.google.com/optimization/cp/cp_solver.
21. Cuvelier, T., Didier, F., Furnon, V., Gay, S., Mohajeri, S., Perron, L. (2023). OR-Tools' Vehicle Routing Solver: a Generic Constraint-Programming Solver with Heuristic Search for Routing Problems. *ROADEF 2023*, HAL hal-04015496.
22. AIMMS How-To Art. 177. *Use Alternative MIP Solutions with CPLEX Solution Pool.* https://how-to.aimms.com/Articles/177/177-alternative-mip-solutions-with-cplex.html (citing P. Rubin, *K-best Solutions*, 2012).
23. Pyomo. *Alternative Solutions Library* docs, v6.8.2. https://pyomo.readthedocs.io/en/6.8.2/explanation/analysis/alternative_solutions.html.
24. Ford Global Technologies LLC (Liu, Y. et al.). *Multi-day, multi-person, and multi-modal trip planning system.* US Patent 10,895,461 B2, granted 2021-01-19. https://patents.google.com/patent/US10895461/en.
25. Airbus. *discrete_optimization* docs: `CpSatVRPTWSolver` (path-based formulation with time and load dimensions). https://airbus.github.io/discrete-optimization/master/api/discrete_optimization.vrptw.solvers.html.

**Competitive-programming / contest — verified:**
26. Dutot, P.-F., Laugier, A. (2007). *Technicians and Interventions Scheduling for Telecommunications* — ROADEF/EURO Challenge 2007 subject. https://roadef.org/challenge/2007/files/sujet.en.pdf.
27. Topcoder (2021). *CVRPTW Mini Marathon*, Marathon Match rd 18988. Standings: https://competitiveprogramming.info/topcoder/marathon/round/18988. (Weak: 8 participants; statement link dead.)
28. AtCoder. *AtCoder Contest Scheduling* (intro-heuristics A). https://atcoder.jp/contests/intro-heuristics/tasks/intro_heuristics_a.
29. AtCoder Heuristic First-step Vol.1 / AHC006. Problem A: *Food Delivery*. https://atcoder.jp/contests/ahf1-S2wpmcNX/tasks_print.
30. GECCO Traveling Thief Competitions 2017 & 2019. 2017 page: https://cs.adelaide.edu.au/~optlog/TTP2017Comp/ — an earlier pass recorded this host as decommissioned (unreachable); re-checked 2026-08-27: live (HTTP 200) and serving the expected TTP 2017 competition content, so the outage was transient. Archived fallback retained: https://web.archive.org/web/20260611172550/https://cs.adelaide.edu.au/~optlog/TTP2017Comp/ (snapshot capture 2026-06-11 postdates the earlier outage annotation); 2019 page: https://www.egr.msu.edu/coinlab/blankjul/gecco19-thief/.
31. AtCoder Heuristic Contest 027. Problem A: *Recurring Cleaning Route*. https://atcoder.jp/contests/ahc027/tasks/ahc027_a.

**UX — individually verified this round (depths and notes per RESEARCH_NOTES §1, §2):**
32. Horvitz, E. (1999). Principles of mixed-initiative user interfaces. *CHI '99*, 159–166. doi:10.1145/302979.303030. (FT.)
33. Junker, U. (2004). QUICKXPLAIN: Preferred explanations and relaxations for over-constrained problems. *AAAI-04*, 167–172. https://cdn.aaai.org/AAAI/2004/AAAI04-027.pdf (FT, open PDF; no DOI exists for AAAI-04 papers.)
34. Chen, L., Pu, P. (2012). Critiquing-based recommenders: survey and emerging trends. *User Modeling and User-Adapted Interaction* 22(1–2):125–150. doi:10.1007/s11257-011-9108-6. (AB: publisher abstract via SpringerLink; recommender systems in general, not travel-specific.)
35. Herlocker, J.L., Konstan, J.A., Riedl, J. (2000). Explaining collaborative filtering recommendations. *CSCW '00*, 241–250. doi:10.1145/358916.358995. (MD: Crossref record verified; ACM full text blocked 403 — claim kept at the level the canonical record supports.)
36. Pu, P., Chen, L., Hu, R. (2011). A user-centric evaluation framework for recommender systems. *RecSys '11*, 157–164. doi:10.1145/2043932.2043962. (MD: Crossref + dblp verified; ACM full text blocked 403. The "ResQue" name and finalized questionnaire are the UMUAI 2012 follow-up, not this paper.)

**Group itinerary / recommendation — verified against full primary manuscripts this round:**
37. Amer-Yahia, S., Elbassuoni, S., Omidvar-Tehrani, B., Borromeo, R.M., Farokhnejad, M. (2019). GroupTravel: Customizing Travel Packages for Groups. *EDBT 2019*, 133–144. doi:10.5441/002/edbt.2019.13. (FT: individual profiles; average, least-misery, and disagreement-aware group consensus; same-city travel packages.)
38. Nagata, M., Murata, Y., Shibata, N., Yasumoto, K., Ito, M. (2006). A Method to Plan Group Tours with Joining and Forking. *SEAL 2006*, LNCS 4247, 881–888. doi:10.1007/11903697_111. (FT author manuscript: separate member routes, preferences, time restrictions, waiting, joining, and forking.)
39. Anagnostopoulos, A., Atassi, R., Becchetti, L., Fazzone, A., Silvestri, F. (2017). Tour Recommendation for Groups. *Data Mining and Knowledge Discovery* 31(5):1157–1188. doi:10.1007/s10618-016-0477-7. (FT preprint: per-member POI values; sum, least-misery, and variance-penalized fairness objectives.)
