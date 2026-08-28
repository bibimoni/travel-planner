# Defense Round 1 — Student Answers

**Commit defended:** `0ce925b` (camera-ready). **Prepared by:** replacement student agent.
**Labels:** **REBUTTAL** = the paper/code stands and I prove or cite why; **QUALIFICATION** = the
claim stands only with a narrowed scope or corrected bound, stated here; **CONCESSION / REVISION
REQUIRED** = explanation alone cannot cure it; the fix is specified but deliberately **not applied**
(production paper/code/data are frozen during the defense round).
**Evidence discipline:** every number below was recomputed from the committed CSVs or produced by
bounded probes run in `/tmp` or read-only against the repo; the repo was not modified. Probe
commands are quoted inline so each is independently rerunnable. Probe logs
(`experiments/out/defense_probe_*.log`) are working artifacts of this defense, deliberately not
committed; their full contents are reproduced inline below.

---

## Judge 1 (Theory)

### Q1 — Proposition 1: full induction; F7 failure step; channel census — **REBUTTAL**

**Setup.** Fix a day, a day sequence `S = (i_1, …, i_k)`, and end bases. Primitives: travel
duration `t(τ)` for the leg into the next stop when departing at absolute minute `τ`; arrival map
`A(τ) = τ + t(τ)`, nondecreasing in `τ` by FIFO (positive speeds, Eq. 1 integrated). A *schedule*
is a service-start vector `s = (s_1,…,s_k)` realizable with departures `d_0 ≥ A_d`,
`d_j ≥ s_j + q_j` such that `a_1 = A_0(d_0) ≤ s_1`, each `s_j` lies in some window
`[e,l] ∈ W(i_j)` with `s_j + q_j ≤ l`, and `a_{j+1} = A_j(d_j) ≤ s_{j+1}`. Let `𝒮` be the set of
feasible service-start vectors over **all** window assignments and delay choices.
The canonical vector `s*` uses `d*_0 = A_d` and, at each stop, the earliest fitting window:
`s*_j = min { max(a*_j, e) : [e,l] ∈ W(i_j), max(a*_j,e) + q_j ≤ l }`, `d*_j = s*_j + q_j`.

**Lemma 0 (compression).** If `s ∈ 𝒮`, the schedule with `d_j = s_j + q_j` (depart at service end)
realizes the same `s`. *Proof:* delaying a departure beyond service end weakly increases every
later arrival (`A_j` monotone), and every F3/F4 constraint is an inequality of the form
`a_{j+1} ≤ s_{j+1}` plus window bounds on `s` itself — earlier arrivals can only preserve them. ∎

**Dominance induction.** Claim P(j): the canonical replay succeeds at stop j and `s*_j ≤ s_j`.

- *Base.* `a*_1 = A_0(A_d) ≤ A_0(d_0) = a_1 ≤ s_1` (monotonicity, `A_d ≤ d_0`). The reference
  schedule's window `[e,l]` at stop 1 has `e ≤ s_1` and `s_1 + q_1 ≤ l`, hence
  `max(a*_1, e) ≤ s_1` and `max(a*_1,e) + q_1 ≤ s_1 + q_1 ≤ l`: the *same* window fits the
  canonical arrival, so the earliest-fitting rule succeeds and `s*_1 ≤ max(a*_1, e) ≤ s_1`.
- *Step.* `d*_j = s*_j + q_j ≤ s_j + q_j = d_j` by P(j); `a*_{j+1} = A_j(d*_j) ≤ A_j(d_j) =
  a_{j+1}` by FIFO. The reference window `[e,l]` at stop j+1 satisfies `e ≤ s_{j+1}`,
  `a_{j+1} ≤ s_{j+1}`, `s_{j+1} + q_{j+1} ≤ l`; therefore `max(a*_{j+1}, e) ≤ s_{j+1}` and
  `max(a*_{j+1},e) + q_{j+1} ≤ l`: a usable window exists for the canonical replay (this is the
  point the sketch only gestured at — an earlier arrival only shrinks `max(a,e)` inside `e`'s
  window), and `s*_{j+1} ≤ max(a*_{j+1}, e) ≤ s_{j+1}`. ∎

**Meet-semilattice question.** `𝒮` *is* closed under componentwise minimum: for `s, s' ∈ 𝒮` let
`z = min(s, s')`; replay z compressed. By induction, the z-pacing arrival at stop j is
`≤ z_j` (monotone composition), and `z_j` equals `s_j` or `s'_j`, hence lies in a fitting window
with correct bounds; idling up to `z_j` realizes it, so `z ∈ 𝒮`. Thus `(𝒮, ≤)` is a
meet-semilattice and, by the induction above, `s*` is its global least element. But note the
induction proves dominance **directly**, without needing closure; closure is a true but inessential
side property. *Answer:* both hold; the dominance proof does not rely on the semilattice structure.

**F7 failure step (part 2).** The induction consumes only the monotonicity of the *arrival* map
`A(τ) = τ + t(τ)`. F7 needs control of the *duration* `t(τ)` itself (travel fatigue
`ψ^m · Σ t`). Durations are not monotone: with the small-instance bucket table
`[0,510): 1.25`, `[510,570): 1.0` and an 8-minute base-length arc,
`t(505) = 1.25·5 + 1.0·3 = 9.25 > 8.0 = t(510)` while `505 + 9.25 = 514.25 ≤ 518 = 510 + 8` —
a strictly later departure with strictly smaller duration and no earlier arrival. One line:
**a later departure that skips a slow bucket carries less travel fatigue.** Consequently the error
is one-sided, formally: if the canonical replay is F7-accepted, the canonical schedule is a
*concrete* fully-feasible schedule (F7 evaluated on actual durations), so canonical acceptance
⇒ true feasibility. Canonical rejection of a sequence implies nothing about delayed schedules
(those may pass F7 with smaller `t`), so the canonical class is a *subset* of the full class and
the enumerator's optimum is a **lower bound** on the true feasible optimum — it can miss, never
overstate. This is exactly the "conservative direction" the paper claims; the subset can be strict
only via F7 (verified in Q2 to be operative on 8 of our own 100 instances).

**Channel census (part 3).** Confirmed: F3 and F4 cannot benefit from departure delay (Lemma 0:
all their constraints are arrival-upper-bound inequalities; waiting is free in the sense of *never
helping*). The complete census of schedule-dependence: F1, F2, F6, F8 are schedule-independent
given the assignment; F5 money is schedule-independent (`cost_m` is distance-based:
`fee + cost_per_km·dist + lodging`); F3/F4 are covered by Lemma 0; V, μ, ν, hence L1, are
assignment-determined (see Q2.2). The **only** channels are therefore (i) F7 travel fatigue and
(ii) the travel-minutes component of L2 (a delayed schedule can show fewer bucket-adjusted
minutes and win an L2 tie-break). No third channel exists: money never enters (L2's money part is
schedule-independent), and visit/service fatigue `q_i`/`fatigue_i` are constants of the
assignment.

### Q2 — Realizability of the exactness gap on the verification grid — **CONCESSION (part 1), REBUTTAL (part 2)**

**Part 1: the slack certificate FAILS on 8 of 100 instances.** Probe (rerunnable; script logic:
rerun each committed `exact` row, recompute per-day per-member F7 slack
`M − fat_canonical`, compare against the maximal delay-recoverable travel fatigue
`UB = ψ^m · max_τ[t(τ_c) − t(τ)]` which under bucket factors 1.0–1.25 is at most
`ψ^m · 0.25 · Σ t_canonical`; I spot-verified the worst flagged run independently — recomputed
slack 0.082727 h / UB 0.479318 h, matching the probe to all printed digits):

```
checked 600 (plan,day,member) triples          [200 runs × ~2 members, used days]
certificate FAILS (slack ≤ UB): 16 triples, all on small_n10_{d1,d2}_p2_s{6,7,8,9}, day 1
  s6: slack 0.082727 h  UB 0.479318 h   (both members; d1 and d2 identical values)
  s7: slack 0.586297 h  UB 0.603426 h
  s8: slack 0.542749 h  UB 0.614313 h
  s9: slack 0.309252 h  UB 0.672687 h
min slack−UB margin over the grid: −0.396591 h  (small_n10_d1_p2_s6, day 1, h1)
```

So the post-hoc certificate holds on 92 of 100 instances and fails on exactly the 8 instances
(`n=10`, seeds 6–9, both day variants) where F7 binds at the optimum. I cannot exhibit a concrete
realized gap either: the certificate is a *sufficient* condition via a loose upper bound — the UB
assumes every arc simultaneously captures the full 0.25·base saving, which is attainable only if
all arcs can be postponed into factor-1.0 buckets, so certificate failure does **not** exhibit a
delay-feasible improvement, it leaves the question undecided on those 8 instances. **Concession:**
the exact gaps on those 8 instances are certified only as canonical-class gaps, not true
optimality gaps; the paper's §4.4 already refuses a tolerance bound, but the revision must state
that the canonical restriction is non-vacuous on the reported grid (`n=10`, F7-live region,
`ψ^walk = 0.04`, bucket factors 1.0–1.25, `fatigue_limit = 12.0 h`), hence the n=10 cells'
"optimality gaps" inherit this qualifier. The offered strengthening ("certificate holds on the
grid") is **false on our own grid** and I decline to claim it. Remedy, scheduled as revision:
per-day departure-delay refinement over bucket breakpoints (a handful of candidate departure
times per day), or a grid statement naming the 8 uncertified instances.

**Part 2: L1 is assignment-determined — REBUTTAL; the judge's reading is correct.**
`L1 = Σ_h ω_h V_h + λ_D·μ + λ_H·ν`. Each component is a function of the assignment (which POIs, on
which day) alone: `V_h = (Σ_{i visited} v_{hi})/R_h` — set-determined; `ν = min_h V_h` — set-
determined; `μ = min` over *used* days of day utility `U_d = Σ_{i ∈ S_d} g_i` — determined by the
day-set partition, route- and schedule-free (used-day semantics agreed with the evaluator:
`used = [u for u in per_day_u if u > 0]`, cf. `spip/exact.py:_eval_assignment`). No route or
schedule parameter enters any of the three. Therefore L1 can differ between the two schedule
classes **only** through F7-feasibility of a day's set (an assignment realizable under delay but
not canonically), never directly. ∎

### Q3 — Prop. 2 vs Table 1: unit definition and honest accounting — **REBUTTAL (accounting), CONCESSION (one sentence of prose)**

**Part 1: the unit.** A "perm node" (`exact.py`, `self.stats["perm_nodes"] += 1` in the pool loop
of `_enumerate_day`) is **one candidate extension expansion inside the per-day route prefix tree**,
accumulated over cache-*cold* `(day, S, sb, eb)` solves only (cache hits re-solve nothing and
contribute 0). It is not a leaf count. Write `e(m) = Σ_{j=1..m} m!/(m−j)! = m!·Σ_{i<m} 1/i!` for
the expansions of an unconstrained m-set. Since the day cache solves each distinct `(day, S, sb,
eb)` once, the no-pruning worst case for the measured unit at `|B| = 1` is

```
U₁(n) = Σ_m C(n,m)·e(m)        (D=1),        U₂(n) ≥ 2·U₁(n)     (D=2; see below)
```

Numerically, cell by cell (measured = Table 1 value = rounded per-cell mean over seeds, recomputed
from `e1_exact.csv`):

| n    | U₁(n) (no-prune worst case, measured unit) | Table 1, D=1 (measured) | Prop. 2 leaf bound ⌊e·n!⌋ |
|------|--------------------------------------------|-------------------------|---------------------------|
| 6    | 5,232                                      | 3,571 (mean 3570.9)     | 1,957                     |
| 7    | 37,072                                     | 24,605 (mean 24605.3)   | 13,700                    |
| 8    | 297,600                                    | 185,768 (mean 185767.6) | 109,601                   |
| 10   | 26,812,160                                 | 7,643,722 (mean 7643722.5)| 9,864,101               |

Every measured cell lies **below** the worst case of its own unit, and Prop. 2's identity is a
statement about *leaf-evaluations* (`Σ_m C(n,m)m!` full sequences), a different counter. There is
no contradiction once the units are separated: 3,571 is a node count under pruning, 1,957 a leaf
bound without pruning. Pruning does move counts below the worst case — of the right unit. Also
consistent: measured assignment-layer evaluations reach the unpruned bound exactly
(`(D+1)^n`: max measured 1024 = 2¹⁰ at n10-d1; 59049 = 3¹⁰ at n10-d2; worst-case instances are
fully unpruned at the assignment layer).

**Concession:** the sentence "Exact enumeration grows as predicted (Proposition 2)" is imprecise
prose — growth is qualitatively consistent with Prop. 2 but the table's counter is not Prop. 2's
counter. Amendment to §7 and/or Prop. 2: define both counters and restate Table 1 against `U₁/U₂`.

**Part 2: the 2.0000× regularity, in numbers and from the generator.** `gen_small.py` gives every
POI windows on *every* day at an exact +1440 shift (`off = (d-1)·1440`), `day_start_abs` likewise,
the bucket table is mod-1440 periodic, `day_budget` is constant, and the single base is pinned
(`end_base_fixed = base_h`, day-2 start = day-1 end = same base). Hence the day-2 solve of any set
S is node-for-node the day-1 solve of S replayed at +1440, but the cache key includes the day, so
each set is solved *twice*: `count(D=2) = 2·count(D=1)` exactly. Measured: the per-instance ratio
is **exactly 2.0000 on all 100 instance pairs** (min = max = mean = 2.0000); the table's ±1
deviations (3571→7142, 24605→49211, 185768→371535) are pure mean+rounding artifacts of the cell
means (3570.87→3571 while 7141.73→7142; 24605.3→24605 while 49210.6→49211; 185767.6→185768 while
371535.1→371535), not structure. (The root-level money prune inside `_enumerate_day` fires before
any node increment, so budget-only-infeasible sets cost zero nodes; that is why the d1/d2 budget
difference, 300 vs 520, leaves the node ratio at exactly 2.)

**Part 3, corollary corrections.**
(a) Hygiene for the D=1 identity: for all `n ≥ 1`,
`Σ_{m=0}^n C(n,m)·m! = n!·Σ_{k=0}^n 1/k! = ⌊e·n!⌋`, because the tail satisfies
`0 < n!·Σ_{j>n} 1/j! = 1/(n+1) + 1/((n+1)(n+2)) + … < Σ_{r≥1}(n+1)^{-r} = 1/n ≤ 1`,
and `n!·Σ_{k≤n}1/k!` is an integer. (The m = 0 term counts the empty assignment.)
(b) D=2 closed form: `Σ_{m=0}^n (m+1)!·C(n,m) = n!·[(n+1)·S_n − S_{n−1}] = n·n!·S_n + 1`,
`S_n = Σ_{k≤n} 1/k!` (judge's derivation is exactly right: `Σ_m (m+1)!C(n,m) =
n! Σ_k (n−k+1)/k!`, and `Σ_{k≤n} k/k! = S_{n−1}`). Relative error vs `e·n·n!`: writing
`R_n = e − S_n`, one gets `count = e·n·n! + (1 − n·n!·R_n)` with `0 < n·n!·R_n < 1` for all
`n ≥ 1` (so the count is the integer within `±1` of `e·n·n!`; e.g. n=6: 11743 vs 11742.98);
relative error `< 1/(e·n·n!) ≈ 8.5·10⁻⁵` at n=6 and super-exponentially smaller thereafter.
Both identities and the `U₁/U₂` bounds above will be stated in the revision.

### Q4 — Prop. 3: encodability bookkeeping; the parenthetical overclaim — **REBUTTAL (part 1), CONCESSION (part 2), REBUTTAL (part 3)**

**Part 1, encodability in `spip-instance/1`.**
(i) *Finite polynomial budget.* The reduction as carried out uses only `fee = 0` POIs, zero
lodging (see (ii)), and zero per-km cost (`cost_per_km = 0`, as in every shipped instance), so
money is identically 0 and any `G ≥ 0` works; to make the "G = ∞" reading explicit for the record:
set `G = 2n−3` (or any value `≥ 0`), a  polynomially bounded unary number. All instance numbers —
n−2 POIs, prizes 1, durations 1, day budget `B = 2n−3`, matrix entries ∈ {1, 2} minutes — are
polynomially bounded in n in unary. Strong-NP-hardness bookkeeping is honest.
(ii) *Zero lodging is legal.* SPEC_CORE §schema (line ~72): `"lodging_cost": {"base_hotel": 40.0}
 // h_b per night (party-effective); every base needs one` — presence is required, positivity is
 nowhere required. `h ≡ 0` is therefore a legal value today. **Minor concession:** pin it in SPEC
 ("h_b ≥ 0; zero allowed") so the reduction's legality does not rest on an omission.
(iii) *Matrix encoding.* The 1–2 metric enters through the optional `travel.matrix` override
 (`"{i}|{j}": minutes`, both directions given), which stores **base minutes** at full speed; the
 implied distance is `minutes · speed_kmh/60`. The bucket table is the identity,
 `[[0, 1440, 1.0]]`, so `t(τ) = minutes` (departure-independent, and the canonical-schedule
 caveat is vacuous for these instances). Coordinates are arbitrary distinct points; haversine is
 never consulted on overridden arcs. With `q_i = 1`, one open window `[0, B]` per day, D = 1,
 day budget `B = 2n − 3` minutes, bases at s and t with `end_base_fixed` pinning `b_t`:
 a day plan visits all n−2 POIs iff its n−1 legs are all original edges (cost `Σℓ ≤ n−1` in
 minutes), i.e. iff an s–t Hamiltonian path exists. (SPEC text already pins the override
 semantics, §1 line ~49 and the §6 "Matrix override consistency" bullet.)

**Part 2, the parenthetical — CONCESSION; it is wrong as stated.** The judge is right: visit-once
bars revisiting *one* place, not *two distinct co-located* places; nothing in F1 forbids two
zero-spoke dummies at the depot vertex. (Judge 3's round-1 sign-off called the parenthetical
correct; on re-examination under Judge 1's reading it is not — visit-once does not force the
impossibility claimed.) The correct obstruction, to replace the current sentence: with both depot
spokes zeroed (two co-located zero-prize dummies), the closed-depot condition "leave s, visit all
POIs, return to s within budget" makes the return leg a *genuine graph edge* `(last, s) ∈ E`
(charged 1, not 0), so feasible plans correspond to Hamiltonian **cycles** through s — a
reduction from Hamiltonian cycle, not Hamiltonian path; and dummies are additionally taxed by
`q_i ≥ 1` service time each (schema requires positive duration), shifting the budget from
`2n − 3` to `2n − 1`. Since Hamiltonian cycle is equally NP-complete, a closed-depot proof *is*
available by that route; it is simply a different reduction than the one the parenthetical implied
with "impossible." Amendment text: "(A closed-depot variant must zero both depot spokes via two
distinct co-located zero-prize dummies — visit-once forbids revisiting one place, not two distinct
ones — which turns the budgeted all-visit condition at s into a Hamiltonian-cycle requirement
(the return leg becomes a genuine edge of E), with the dummy service times shifting B by their
durations; that variant follows from Hamiltonian cycle instead. We keep the specified-endpoint
reduction, which needs neither dummies nor a cycle source.)"

**Part 3, decision threshold — REBUTTAL.** Set `N = 1`, `ω_1 = 1`, `λ_D = λ_H = 0`,
`v_{1i} = 1` on the n−2 POIs, so `R_1 = n − 2` and `L_1 = V_1 = k/(n−2)` for k visited POIs.
The decision instance "is `L_1 ≥ 1`?" holds iff all n−2 POIs are visited, which under budget
`B = 2n − 3` holds iff the s–t Hamiltonian path exists. All numbers (`n−2`, `B`, matrix entries
∈ {1,2}, zero fees/lodging) are polynomially — in fact linearly — bounded in unary; no
super-polynomial number enters. ∎

### Q5 — Exact solver: budget-coupled cache and floor pruning — **REBUTTAL with one QUALIFICATION**

**Part 1: which of (a)/(b)/(c) it is — reading from `spip/exact.py`.**
It is **(b)**, by construction: the per-day cache key is `(day, S, sb, eb)` and the in-day money
prune uses the **full** budget, not the residual: `budget_left = inst.config.money_budget` with
the in-code comment "per-day upper bound prune uses full G". Cross-day affordability is checked
only at the leaf: `if money_total > inst.config.money_budget + 1e-9: return`, before the
lexicographic key update. So no cached route depends on money spent elsewhere.

*Soundness of every pruning step (all discards are infeasible-only, never merely
score-dominated):*
- **Per-day money prune** (`fees + travel_cost + lodging > G`): nonnegativity of money
  components (`fee ≥ 0`, `h_b = 300 or 20 ≥ 0`, arc cost `= dist·cost_per_km ≥ 0`) makes any such
  day's money `> G`, hence the plan's total money `> G` for *every* completion. Discard is
  infeasibility, valid for all assignments sharing the quadruple — this is why the residual need
  not be in the key: the prune bound doesn't move with the residual. ∎
- **Window/fatigue/horizon cuts** inside `_enumerate_day`: local day infeasibility; no completion
  re-feasibilizes a day whose own window/horizon/F7 replay already fails. Infeasibility discards. ∎
- **Assignment-layer prunes**: static eligibility/window-day (place can never be served);
  mandatory coverage (must be placed on some day — branch forbidding all placements pruned);
  F8 incompatible/mandatory checks at the leaf; partial-fee prune
  `fees_so_far + … + lodging_total > G`: remaining arities only add nonneg money, so all
  completions are infeasible. Infeasibility discards. ∎
- **No dominance pruning against the incumbent exists at all.** Every assignment leaf is
  evaluated (each shared quadruple solved once), and the incumbent update is the lexicographic
  key `(round(L1,9), −round(L2,9))` with no pruning. Hence nothing feasible-with-better-key is
  ever skipped; the returned key is the exact optimum over the reachable (canonical, floor-
  respecting) class. ∎

**Part 2: per-day scalar and the recombination lemma — one real corner, vacuous on our grid
(QUALIFICATION).** The per-day criterion is `cost_d = money_d + travel_minutes_d`
(`money_d = fees + travel_cost + lodging`), and `L2 = Σ_d cost_d` — the same linear functional at
1:1 exchange; L1 is assignment-determined, so within a fixed assignment the leaf problem is
exactly `min Σ_d cost_d s.t. Σ_d money_d ≤ G`. Recombination: given disjoint day sets and a base
sequence, days interact only through that one coupling constraint. **If** `Σ_d money*_d ≤ G` for
the per-day cost-minimal routes (money of the cost-optimal route), the independent per-day minima
attain the global `Σ_d cost_d` minimum — summands are independent and the constraint is met —
and the max over L1 is untouched (L1 doesn't see the routing). That is the paper's claim and it is
correct. **The corner the sketch papered over:** if `Σ_d money*_d > G`, the solver rejects the
assignment; but a *non-cost-minimal* routing of the same day sets could in principle trade minutes
for money (cost_per_km > 0 makes money route-dependent) and satisfy the budget, so rejection is
sound for dominance *in L2* only when no such alternative routing of the same assignment is
budget-feasible — which the cost-minimizer does not establish in general. **On every executed
instance this corner is vacuous:** all small and pilot instances have `cost_per_km = 0.0`
(verified: `walk` mode in `gen_small.py` and `data/instances/*.json`; lodging 20/300 fixed per
base), so money is a function of the assignment alone, `money*_d = money_d` for every route, and
the leaf check is exact. **Revision:** state the hypothesis ("money route-independent, e.g. zero
distance-cost") in the exactness scope, or add a money-feasibility second pass at rejected leaves
(re-solve days minimizing money only, test `Σ ≤ G`); one-line hypothesis suffices for all results
in this paper.

**Part 3: diversity floor never prunes internally — REBUTTAL.** Confirmed from code: the floor is
consulted in `_eval_assignment` only — the `k == len(pois)` leaf, i.e. complete day assignments —
which builds the full pair-set, computes `jaccard_distance` against every banned set, and
increments `banned_skips` on violation. `_assign_rec` internal nodes never touch the ban list.
Jaccard distance of a *partial* pair-set against a banned set is not anti-monotone in any way that
would license internal pruning (adding pairs can move Δ either direction as numerator and
denominator both shift), so internal floor-pruning would indeed be generically unsound; we don't
do it. Sequential soundness: a skipped leaf is precisely a leaf F9-forbidden *for slot j by
construction of the sequential scheme*, so the emitted slot-j plan is the exact optimum over the
floor-satisfying leaf set; `banned_skips` is reported in stats. (Heuristic slots use the augmented
penalty + final rejection with `diversity_satisfied:false` fallback — never a silent failure; the
exact path is the one claimed as optimal.)

### Q6 — Sequential K-diversity: nesting, prefix lock, plateau — **CONCESSION (part 1 evidence), REBUTTAL on the bound sign, partial CONCESSION + corrected guarantee (part 2), result (part 3)**

**Part 1: the nesting violation is real; per-seed trajectories (pilot cell `n20_d1_p2`,
D_min = 0.6, from `e4_diversity.csv`):**

| seed | L1(π¹)     | L1(π²)      | L1(π³)      | inversion? |
|------|-----------|-------------|-------------|------------|
| 1    | 1.0061479 | 0.9355339   | 0.9495806   | yes        |
| 2    | 1.0061479 | 0.9355339   | 0.9495806   | yes        |
| 3    | 1.0061479 | 0.7892481   | 0.9059111   | yes        |
| 4    | 1.0061479 | 0.9612284   | 0.9471531   | no         |
| 5    | 1.0061479 | 0.9612284   | 0.9175303   | no         |

Slot 1 is identical across seeds and D_min rows (greedy seed is deterministic; the slot-2 floor
then depends only on π¹, so the slot-2 feasible set is identical across seeds). Yet seeds 1–3
return slot-2 plans of 0.9355/0.9355/0.7892 while seeds 4–5 find 0.9612 — certificates that the
slot-2 ALNS solve missed the conditional optimum by **≥ 0.026 (seeds 1–2) and ≥ 0.172 (seed 3,
≈18%)**. Concession confirmed and quantified.
*Sign of the bound (derived, as requested):* let `c_j* = L1*_{j−1} − max{L1(π) : π ∈ F_j(prefix*)}`
be the true slot-conditional cost. Any emitted π̂^j is floor-feasible given the actual prefix, so
`L1(π̂^j) ≤` the conditional max along this prefix, hence `ĉ_j = L1(π̂^{j−1}) − L1(π̂^j) ≥
L1(prefix-implied) − max ≥ c_j*` — the measured cost is an **upper bound** (overestimate) of the
true slot-conditional diversity cost, not a lower envelope. At slot 2 (prefix identical
everywhere) this is clean: Table 4's measured π²-mean **overstates** the true cost of the second
alternative by the slot-2 non-convergence margin (seed means 0.9166 measured vs ≥ 0.9612
attainable: ≥ 0.045). For slot 3 no clean sign exists because the prefix itself differs
(seed 3's worse π² changes the slot-3 floor set); the *telescoped* total
`T̂ = L1(π¹) − L1(π̂^K)` is nonetheless an upper bound on the minimal aggregate loss over tuples
with prefix π¹, since π̂^K is one concrete pairwise-feasible completion. Amendment: Table 4's ALNS
rows get the "measured cost upper-bounds true cost" qualifier.

**Part 2: prefix lock — refuted, 3-line counterexample; corrected guarantee stated.**
Take K = 2, D_min = 0.75, three feasible pair-sets `A = {1,2,3}`, `B = {1,2,4}`, `C = {1,3,4}`:
`Δ(A,B) = Δ(A,C) = 1 − 2/4 = 0.5 < 0.75`, `Δ(B,C) = 1 − 1/5 = 0.8 ≥ 0.75`. The tuple (B,C)
satisfies all pairwise floors, but no tuple contains A; if A is the unique unconstrained optimum,
sequential generation emits π¹ = A and then finds **no** slot-2 plan (→ `diversity_satisfied:
false`), while a diverse pair exists without the optimum. Hence "some K-tuple satisfies the floor
⇒ some K-tuple contains an unconstrained-optimal first element" is **false**. Corrected guarantee
statement (to replace the unquantified aside in §4.5): sequential generation guarantees only
*slotwise-conditional* optimality — `L1(π^j) = max {L1(π) : Δ(π, π^i) ≥ D_min ∀i < j}` over the
prefix actually emitted. Relative to the best K-tuple *overall* there is no bounded gap in
general (the counterexample shows even existence can mismatch). Even relative to the best K-tuple
*containing* an optimal π¹, a residual greedy-ordering gap remains: choosing the best π² can
exclude much better π³ options. What holds: (i) the emitted tuple is pairwise floor-feasible by
construction; (ii) each slot is optimal conditional on the emitted prefix; (iii) π¹ is the
unconstrained optimum. Amendment text along those three lines, deleting any implied global bound.

**Part 3: the plateau — characterization.** (Note: the small Q4 cell is `small_n10_d2_p2_s1`,
D = 2 — the judge's "even for the D=1 cell" aside doesn't apply; the data is what it is.)
For fixed emitted prefix, define `g_j(D) = max {L1(π) : π ∈ F_j(D, prefix)}`; then
`c_j(D) = L1(π^{j−1}) − g_j(D)`, and `g_j` is a **non-increasing step function of D** whose
breakpoints are exactly the distances `Δ(π, prefix-pair-sets)` of the near-optimal feasible
family ordered by decreasing L1: each time D crosses the minimum distance from the current
argmax alternative to the prefix, that alternative exits and `c_j` jumps to the next. On the
small cell (exact): `c_3 = 1.9695560 − 1.7672035 = 0.20235` constant on `D ∈ {0.2, 0.4}`,
jumping by +0.00076 at `D = 0.6` (`π³ = 1.7664420`). Reading it through the characterization:
the third-alternative near-optimal family has exactly one member (L1 1.7672) whose minimum
distance to `{π¹, π²}` exceeds 0.4, and it stands until 0.6 where it too exits and the
1.76644-alternative (min-Δ ≥ 0.6) binds. So the plateau is *derived structure*, not anecdote:
`c_j(D)` is piecewise-constant non-decreasing with breakpoints = order statistics of the
near-optimal family's distances to the prefix; the measured flatness says the instance's
third-alternative family is distance-sparse in `[0.2, 0.6]`. A one-paragraph version of this
(with the step-function definition) goes into §4.5/§7-Q4.

---

## Judge 2 (algorithms / software / reproducibility)

### Q1 — Determinism defect (D1) — **CONCESSION / REVISION REQUIRED; fix demonstrated at /tmp, production untouched per defense rules**

**(a) Root cause confirmed by reproduction.** Four fresh processes of
`python3 -m spip.solve --instance experiments/small_instances/small_n6_d1_p2_s1.json --method exact`
alternated L1 between `1.5098344775926549` and `…553`; pinning `PYTHONHASHSEED=0` stabilized it.
The site is as diagnosed: `spip/evaluate.py` builds `visited = set(seen.keys())` (a **set of string
place-ids**) and accumulates `V_h` by iterating it (the loop under "objective components"); hash
randomization permutes the float summation order. Second manifestation found this round: on the
pilot `n20_d1_p4` alns run the *reported component* `objective.V.h4` itself flips in the last ULP
(`0.3161764705882353` ↔ `…52`) across processes — same root cause, so a column-by-column byte
comparison of two runs can differ even when L1 doesn't.

**(b) The fix and its demonstration (in `/tmp/spipfix`, repo copy).** One-line fix: iterate
`for pid in sorted(visited):` (instance-order would be equally correct). Fresh-process pairs,
byte-identical after stripping the declared timing fields:
- (i) `exact` on `small_n6_d1_p2_s1` ×2: **byte-identical**, L1 `1.5098344775926549` — equal to
  the committed CSV value on this row;
- (ii) `alns` seed 10 on `pilot_hoankiem_n20_d1_p4` ×2: **byte-identical**, L1
  `0.7572745150096452` — equal to the committed (repaired) CSV value;
- (iii) `alns` seed 42 on `data/smoke_instance.json` ×2: **byte-identical**, L1 `2.216666666666667`.
On the demonstrated rows the committed CSV carries exactly the variant the fixed code reproduces;
no CSV shift arises on these rows. Full-grid re-verification at 1e-9 is a revision item (bounded:
one rerun with diff; nothing downstream moves since incumbent keys round to 1e-9 and the checker
audits at 1e-6).

**(c) Hardened determinism test (transcript; committed in revision alongside the fix).**
Test harness `/tmp/test_determinism_hardened.py`: two instances × two methods (exact on
`small_n6_d1_p2_s1` and `small_n10_d1_p2_s3`; alns on `n20_d1_p4` seed 10 and smoke seed 42), each
in **6 fresh subprocesses with `PYTHONHASHSEED` unset**, byte-compare after stripping timing
fields, exit 1 on any mismatch:
```
pre-fix  (repo 0ce925b): identical=False on 3 of 4 cases (2 distinct L1 each on the exact rows;
                          V.h4 flip on the pilot alns row)  -> FAIL, exit 1
post-fix (/tmp copy):    identical=True on all 4 cases      -> PASS, exit 0
```
The committed `TestDeterminism` stays green throughout only because `smoke_instance`'s sums are
order-insensitive (as the judge suspected); the hardened test is the regression guard.

### Q2 — Byte-reproducibility overclaim (D2) and durable audit — **CONCESSION / REVISION REQUIRED**

**(a) One statement made true — by qualification (revision).** The enumerated non-reproducible
fields are: CSV `wall_s`; solution-JSON `metadata.timestamp_utc`, `metadata.wall_time_s`, and
`per_plan_stats[].wall_time_s`. SPEC §8 amendment: "all data artifacts (instances, CSVs, solution
JSON) are byte-reproducible across reruns **after excluding the timing fields** CSV `wall_s`,
`metadata.timestamp_utc`, `metadata.wall_time_s`, `per_plan_stats[].wall_time_s`". Paper §6
amendment: "byte-identical reruns modulo the timestamp and wall-time fields" (the current "two
timestamp fields" understates it — the paper missed the wall-time fields).

**(b) Per-row re-audit, demonstrated now with existing tooling** (no re-run of a phase needed —
each row re-derives in seconds; the utility wrapper is committed in revision):
command pair per row: `python3 -m spip.solve --instance I --method M --seed S --out /tmp/x.json`
then `python3 -m spip.check I /tmp/x.json`, diff every non-timing column against the CSV.
Transcript (executed this round):
- `pilot_hoankiem_n20_d1_p4` alns seed 10: checker exit 0; L1 `0.7572745150096452`, L2
  `1027.1065031829685`, money `974.04`, travel `53.06650318296844` — all match CSV.
- `pilot_hoankiem_n20_d2_p2` alns seed 18 and seed 29: checker exit 0 both; L1
  `0.8924242951632493`, L2 `669.0040718047987`, money `600.0`, travel `69.00407180479877`,
  mu `0.3614912386821771` match; ν differs last-ULP (`…357` vs CSV `…583`) — exactly the D1
  artifact, within the checker's and the table's 1e-6 regime.
- Worst-loss E1 row `small_n10_d1_p2_s9` alns seed 9: checker exit 0, verdict feasible; fresh L1
  `2.094978826582573` = CSV; `per_plan_stats`/`V` components all reproduce.
So the three TRANSIENT_REPAIR rows and the worst-loss row are re-auditable by a third party today;
the revision adds the committed `--row` utility (and/or persists per-row solution JSONs so the
audited artifact for each CSV row is durable rather than the overwritten `_tmp_solution.json`).

**(c) ULP caveat on "bit-identical".** Given D1, a bit-identity criterion cannot distinguish a
healthy row from a ULP-flipped one across hash seeds; the 2026-08-26 repair happened to observe
the variant now committed. Correct criterion: float-equality at ≤ 1e-9 on all objective columns
plus checker exit 0 — sufficient and stable. The repair is outsider-reproducible per row via the
commands in (b) (seconds per row), not only via a 48-minute phase rerun; concede that until the
`--row` utility is committed this is a procedure, not a pushed button.

### Q3 — Checker trust boundary (D3) — **CONCESSION / REVISION REQUIRED (forgeries reproduced)**

I re-executed both forgeries this round (same results as the judge):
- `plans: []` + `metadata.status: "infeasible"` on the feasible smoke instance → **exit 0**,
  `{"feasible": true, "violations": [], "objective": null}`.
- K=3 output with plan 1 triplicated: with `metadata.min_diversity` 0.4 → correctly fails (3×F9,
  exit 1); editing **only** that metadata field to 0.0 → **exit 0**.

**(a) What a pass certifies today (SPEC §7 amendment):** "a passing verdict certifies (i)
feasibility of every emitted plan under F1–F9 as *declared* in the output's own metadata (λ
weights and F9 floor are advisory from the document), and (ii) self-consistency of the reported
objective under those self-declared ablation parameters — it does **not** certify the run the
experiment requested." Revision (code): checker gains request-side pins
`--expect-lambda-day/-member/-min-diversity/-complete` taken from the experiment manifest;
metadata becomes advisory and any metadata/request mismatch is a violation. (The metadata-λ
override exists for the E3 ablation audits — the CSV records the true config per row, which is
why this is a trust-boundary defect, not data corruption: the committed rows' λ match the driver.)

**(b) Regression tests (revision, with the fix):** forgery-1 test (empty plans + infeasible status
on the feasible smoke instance must exit nonzero) and forgery-2 test (triplicated plans +
edited floor must fail F9 even when metadata floor claims 0.0 — the floor then comes from the
request/instance pin).

**(c) Infeasibility claims (revision):** `plans: []` with `status: "infeasible"` is accepted only
if `metadata.complete == true` (an exact-enumeration marker bounding the claim); otherwise exit 2
= "infeasibility claim not certified". Heuristic runs have no completeness proof, so they may not
emit certified infeasibility at all.

**(d) OBJ tolerance, one line:** with L1 up to ≈ 2.3 the absolute 1e-6 equates to relative
≈ 4.3e-7 — loose against float-noise floor (double ε at magnitude ~2 is ~4.4e-16), so it catches
what it must (planted money +1, window shifts), but making it `1e-9 · max(1, |recomputed|)`
relative is strictly better; committed in revision.

### Q4 — E5 ablation evidence (D4) — **REBUTTAL (a: operator was exercised), CONCESSION (b: restate), CONCESSION (c: scope)**

**(a) The operator demonstrably fired.** Probe (5 seeds, full variant, `alns_solve` stats
recovered; the CSV indeed drops them — the driver computes but doesn't persist them):
```
destroy-operator use counts per 2000-iteration run (full variant),
seeds 0-4: worst-day op fired 302, 284, 306, 304, 353 times
  -> worst-day share per seed: 15.1%, 14.2%, 15.3%, 15.2%, 17.6%
  (random ~510-560, worst ~610-700, related ~490-510, day ~284-353 per run)
```
The worst-day destroy operator is selected in ~14–18% of iterations — far above "never
exercised", so the neutrality claim is interpretable: the operator fires often and still moves
nothing on this cell. Per-segment adaptive *weight trajectories* were never recorded (conceded);
the revision emits `used_destroy`/`weights_destroy` per seed into `e5_operator.csv` columns.

**(b) Paired per-seed analysis (from the committed CSV; now restated).** Variants are seed-paired
(same 30 seeds): ΔL1 = full − ablated, n = 30: **mean +0.0011, SD 0.1793, min −0.357, max
+0.360**; the ablated variant wins on **13 of 30 seeds**, 5 ties. The pooled means (0.8317 vs
0.8306) hide two-orders-of-magnitude-larger per-seed swings. **Concession:** the defensible
conclusion is "the worst-day operator's effect is a coin flip per seed with zero mean on the
tested cell" — the paper's sentence is amended accordingly (from "neutral operator" to the paired
statement plus the mean/SD/min/max and the 13/30 figure).

**(c) Off-grid configuration conceded.** E5 ran at λ_H = 1, λ_D = 1 while the main grid and E3
use λ_D = 0.5 (and E5's one cell is also the ν-inert one — see Judge 3 C3/C7). The claim is
scoped by amendment to "on the tested cell (n40_d2_p2) at λ_H = λ_D = 1"; revision adds the
λ_D = 0.5 arm and a ν-responsive D=2, N=4 cell (`n40_d2_p4`). No rerun performed this round (the
defense protocol forbids touching experiments; the arm is listed as revision work).

### Q5 — Data integrity: hotel truncation, base selection, license — **CONCESSION / REVISION REQUIRED**

**(a) Truncation confirmed.** `data/snapshot.py` writes `"named_hotels": len(hotels)` (367, the
full candidates list) in the header but persists only `hotels[:5]` — 5 records; 362 named hotel
records are silently dropped (raw file verified: 387 hotel elements, 367 named). PROVENANCE's
"61 named POIs, 367 named hotel candidates" describes the *fetch*, not the *file*. Revision:
either persist all 367 (the honest default — they are small) or keep a disclosed deterministic
subset rule (`hotels sorted by osm_id, first 5`) AND adjust the header/prose to say what the file
holds; also record the truncation in each instance's provenance (`meta.base`).

**(b) Base selection sensitivity.** `tools/build_instances.py` uses `snapshot["hotels"][0]` —
Overpass response order, arbitrary across refetches. The base currently pinned is OSM **node
335641430** ("Khách Sạn Đức Thái", 21.0340035, 105.8471444), present in every pilot instance
(`base_335641430`); synthetic fees derive from `(osm_id, …)` hashes, so a re-fetch with a
different response order selects a different base ⇒ different base coordinates, different
geometric scale of fee/lodging calibration: **yes, a re-fetch can move every pilot budget**.
Revision: pin in PROVENANCE ("base = OSM node 335641430") and make snapshot hotel order
deterministic (sort by osm_id) so a re-fetch with identical content reproduces the same base.
Conceded as a provenance defect; today's artifacts are internally consistent (all 12 instances,
one base, pinned by identity in their provenance blocks' `source_snapshot`).

**(c) License aggregation.** The repo carries ODbL attribution strings inside the snapshot, the
instances, and PROVENANCE, but no top-level LICENSE/NOTICE file. ODbL 4.3 requires the notice to
travel with any produced/derived work in a reasonably visible manner; scattered per-file strings
are arguably compliant but fragile. Revision: top-level `NOTICE` (or LICENSE-DATA) aggregating:
"Contains information © OpenStreetMap contributors, ODbL 1.0; derived dataset (snapshot +
instances) shared under ODbL 1.0." Conceded; trivially curable in revision.

---

## Judge 3 (methodology / statistics)

### Q1 — Verification scope and true sample size (C1) — **CONCESSION (both parts), with recomputed numbers**

**(a) True independent n = 100.** I re-derived the judge's pairing: grouping d1/d2 variants of
each generator draw (100 pairs over `e1_exact.csv`). Losses: the ALNS loss row
(`small_n10_d1_p2_s9`) and the greedy/local loss rows (`…_d1/d2_s3`, `…_d1/d2_s9`) collapse to
**1 independent losing instance (s9) for ALNS and 2 (s3, s9) for greedy/local**. Wilson 95% CIs
recomputed at n = 100 (score interval, z = 1.96):
```
ALNS          99/100 ties -> [94.55%, 99.82%]   (reported at n=200: [97.22%, 99.91%])
greedy,local  98/100 ties -> [93.00%, 99.45%]   (reported at n=200: [94.97%, 99.22%])
```
The reported CIs are **over-precise** (~√2 too narrow) — concede; the ordering (ALNS above the
baselines on the tie rate) survives at the honest n. `tab:wlt` revision: n = 100 with a footnote
that each generator draw produces one d1 and one degenerate d2 row; per-row n = 200 counts are
kept for transparency but flagged as 100 independent.

**(b) Day 2 is never used in any exact optimum.** Verified from the CSV: all 100 d1/d2 pairs are
bit-identical in exact L1, visits, and μ (0/100 differ; mean visits 6.66 both), and the ALNS
d1/d2 outputs are identical in 99/100 pairs (the single divergent pair is s9 — the only
genuinely "2-day" heuristic datapoint, and it is the loss). The cause is as the judge diagnosed:
μ (used-days min-utility) makes every second-day extension value-destroying at these budgets,
so the optimum collapses to day 1 despite the larger d2 budget (520 vs 300). **Concession:**
Q1 verifies an *effectively single-day* slice of the model; the exact anchor does not cover the
multi-day regime where the heuristics actually do multi-day work (Q2), and the μ-driven
degeneracy of the small generator is a design oversight to own. Paper revision: §7-Q1 states the
anchor's scope ("the gap certificates cover the regime in which no feasible optimum uses day 2;
the multi-day worst-day machinery is exercised only by the pilot grid heuristics"), and the
small-set generator gains a day-2-binding family (e.g. day-2-only windows on value-heavy POIs)
as revision work, so the anchor becomes genuinely multi-day.

### Q2 — Dispersion for the Q2 claims (C2) — **CONCESSION (display), with the full recomputed table**

Recomputed from `e2_pilot.csv` (ALNS over 30 seeds vs deterministic greedy/local):

| cell              | ALNS mean ± SD    | greedy | local  | z vs greedy | seeds ≤ greedy | verdict            |
|-------------------|-------------------|--------|--------|-------------|----------------|--------------------|
| n20_d1_p2         | 1.0006 ± 0.0063   | 0.8255 | 0.8255 | 27.9        | 0/30           | significant        |
| n20_d1_p4         | 0.7180 ± 0.0481   | 0.6427 | 0.6427 | 1.57        | 0/30           | weak (all 30 still win, worst cushion +0.0115) |
| n20_d2_p2         | 0.8924 ± 0.0000   | 0.8924 | 0.8924 | —           | 30/30 (all tie)| disclosed tie cell |
| n20_d2_p4         | 0.9168 ± 0.0060   | 0.7440 | 0.8061 | 29.0        | 0/30           | significant        |
| n40_d1_p2         | 0.6295 ± 0.0208   | 0.4950 | 0.4950 | 6.47        | 0/30           | significant        |
| n40_d1_p4         | 0.3963 ± 0.0193   | 0.3818 | 0.3818 | 0.76        | 9/30 tie       | within seed noise  |
| n40_d2_p2         | 0.9410 ± 0.0239   | 0.4030 | 0.4614 | 22.5        | 0/30           | significant        |
| n40_d2_p4         | 0.7313 ± 0.0227   | 0.5653 | 0.6276 | 7.33        | 0/30           | significant        |
| n60_d1_p2         | 0.3863 ± 0.0110   | 0.3387 | 0.3387 | 4.34        | 0/30           | significant        |
| n60_d1_p4         | 0.2728 ± 0.0147   | 0.2586 | 0.2586 | 0.96        | 3/30 tie       | within seed noise  |
| n60_d2_p2         | 0.6544 ± 0.0246   | 0.4118 | 0.6091 | 9.85        | 0/30           | significant        |
| n60_d2_p4         | 0.5033 ± 0.0142   | 0.4236 | 0.4236 | 5.61        | 0/30           | significant        |

**(a)** Significant separation (z ≥ 2): 8 of 12 cells; weak: n20_d1_p4; within noise:
n40_d1_p4, n60_d1_p4 (party-4 single-day cells: saturated budgets, as the judge diagnosed); tie:
n20_d2_p2. **(b)** Restated claim (revision): "ALNS dominates both baselines significantly on 8
of 12 cells; on the two party-4 single-day cells the advantage is within seed noise (9/30 and
3/30 ALNS seeds exactly tie greedy — **no seed strictly loses to greedy anywhere in the grid**;
worst per-seed ALNS-vs-greedy outcome across all 360 runs is a tie, 0.0000); one cell is an
exact tie disclosed in text." `tab:scaling` gains SD columns and `fig_scaling` error bars in the
revision.

### Q3 — Reconciling the worst-day mechanism (C3) — **REBUTTAL on the effect, CONCESSION on the causal sentence**

**(a) The missing ablation, executed (probe, /tmp, repo untouched):** ALNS with **both** λ_D = 0
**and** the worst-day destroy operator removed (`destroy_ops = (random, worst, related)`), at
λ_H = 1, on `pilot_hoankiem_n40_d2_p2`, 5 seeds:
```
mean L1 0.8753  (SD 0.0046, min 0.8551, max 0.8816)
```
Compare: greedy on the same cell is 0.4030 (e2) and local search 0.4614; even against the
λ_D-off panel's own 30-seed ALNS mean (0.8744, e3) the operator-free variant matches. The
multi-day gaps therefore **persist with zero worst-day machinery**: +117% over greedy on the
missing-ablation arm itself. The mechanism that carries the gap is generic destroy-repair
crossing the μ-valley that myopic insertion cannot — not the worst-day term, not the worst-day
operator. (Also recorded for completeness: λ_H = λ_D = 1 full-variant operator usage, Q4a of
Judge 2: the operator fires but changes nothing; and removing λ_D strictly *improves* ν, μ,
and the utilitarian sum on this budget-bound cell — all three ablations point the same way.)

**(b) CONCESSION:** the §7-Q2 mechanism sentence is retracted and replaced (revision text):
"The mechanism is generic destroy-repair restructuring: with a worst-day term active, single-move
local search gets trapped (a lone low-value stop on the second day lowers the objective through
μ), while large-N moves cross that valley. Neither the worst-day *term* (Q3 ablation: removing
λ_D slightly improves all measures on these budget-bound cells) nor the worst-day *operator*
(E5: per-seed coin flip, zero mean) is the driver — the λ_D = 0, operator-removed combined
ablation retains the full +117% gap over greedy on n40_d2_p2."

### Q4 — The +42% "fairness recovers value" claim (C4) — **CONCESSION (causal claim downgraded), with a new bounded experiment**

**(a) Control executed (probe):** the λ_H = 0 cell (`n40_d2_p2`, λ_D = 0.5) re-run at **5×
iterations (10000 vs 2000)**, seeds 0–4, paired against the committed 2000-iteration rows:
```
utilitarian sum ΣωV per seed (baseline -> 5x):
  s0 0.3173 -> 0.3943   s1 0.3012 -> 0.4244   s2 0.2878 -> 0.3233
  s3 0.3369 -> 0.3966   s4 0.3133 -> 0.3761
  mean 0.3112 -> 0.3829  (+23% from compute alone at λ_H=0)
```
All 5 seeds improve under more compute; the λ_H = 0 cell was materially under-optimized.
The boosted λ_H = 0 mean (0.3829) still sits below the λ_H = 4 mean (0.4405, SD 0.0022 over its
own 30 seeds at 2000 iterations), so a residual fairness-signal effect remains consistent with
the data, but the "recover genuinely missed value" magnitude is largely search dynamics.
**(b) CONCESSION — claim downgraded (revision text):** "on the two-day cell the ν gradient
steepens the acceptance landscape and improves ALNS search trajectories (at equal 2000-iteration
budget, raising λ_H lifts both ν and the utilitarian sum; boosting λ_H = 0 compute 5× closes the
majority — 23 of 42 points — of the utilitarian gap to λ_H = 4 without any fairness term). We do
not claim fairness-guided values recover missed objective mass beyond better search guidance; the
utilitarian-rise reading from Round 1 is withdrawn."
**(c) Dispersion decomposition:** at λ_H = 0 the utilitarian SD is 0.0301 (sample, 30 seeds) —
the grid's largest, vs 0.0022 at λ_H = 4. The +42% mean shift decomposes (on the paired 5-seed
subset) into ≈ 54% closure by compute alone (0.3112 → 0.3829 of the way to 0.4405) and the
remainder toward the fairness-signal mean shift; the reported spread collapse with λ_H
(±0.010 → ±0.001 in ν) is consistent with the steeper-gradient reading rather than value recovery.

### Q5 — F8 unexercised (C5) — **CONCESSION, plus a new defect found while probing**

**(a) Scoping conceded.** No committed instance (0/200 small, 0/12 pilot) sets `mandatory` or
`incompatible_with`, and no test exercises F8 — verified by grep. Revision (paper, no rerun
needed): contribution bullet scoped to "mandatory and incompatible places are *implemented and
checked* (checker F8 audit path, exact-solver assignment-layer pruning), not empirically
exercised; the TOP-ST-MIN hardness-of-feasibility reference motivates the constraint tier as
*supported*, not as verified"; the §2 sentence "change the game fundamentally" is kept as it
describes the general model, with the scoping sentence adjacent. A mandatory+incompatible
instance family is revision work.
**(b) Enumerator behavior — answered by direct probe (in /tmp):** on a 6-POI, D = 1 instance with
two mandatory POIs and one incompatible non-mandatory pair, `exact` terminates in **0.06 s**, well
inside the envelope, returns a feasible plan, and the assignment-layer prunes engage (mandatory
no-skip; incompatible-pair coverage check at the leaf). A variant pinning two *mandatory but
mutually incompatible* POIs returns `status: "infeasible"` immediately (static-eligibility/mandatory
contradiction check), also 0.06 s. So the mandatory/incompatible machinery works in the evaluator
and the enumerator within the recommended envelope; feasibility-NP-hardness would surface only as
enumeration blow-up at the envelope edge, exactly as Prop. 2's count predicts — unprobed, stated
as inference, not data.
**New defect found by this probe:** the *checker's* F8 audit path crashes —
`spip/checker.py` line ~272 builds `inc = {}` (a dict) then calls `inc.add(...)`; any instance
carrying a non-empty `incompatible_with` (even when the pair is never visited) exits the checker
with `AttributeError: 'dict' object has no attribute 'add'` — exit 1, empty stdout. This is a
first-contact bug on an unexercised path, exactly the risk Judge 3 flagged; it fails loud
(check_ok False), never silently. Fix (revision, one line): `inc = set()`; regression test: the
two /tmp probe instances above committed as F8 checker fixtures.

### Q6 — Provenance reconciliation (C6) — **REBUTTAL (a: data is correct, notes are stale), CONCESSION (b: retract)**

**(a) Which configuration actually executed:** the sticky-config run was the **superseded first**
E3 pass (RUN_NOTES anomaly 1, by the runner "C2"). The fix landed in commit `6da5e46` ("E3 grid
confound fixed"): current `phase_e3` takes a fresh deep copy of the on-disk instance config per
grid point (`cfg = json.loads(json.dumps(orig_inst["config"]))`), with the explicit grid
`[(0,.5),(.5,.5),(1,.5),(2,.5),(4,.5),(1,.0)]`. The committed `e3_fairness.csv` (360 rows) records
the ablation as `lambda_member=1.0, lambda_day=0.0` and was produced by the corrected rerun
(`e3_run3.log`, 3632 s) per the reconciliation addendum in RUN_NOTES (commit `e56dcc5`), which
marks anomaly 1 as RESOLVED and says "Do not cite first-run E3 numbers anywhere." So: the
§7/Table 3 "λ_D off at λ_H = 1" ablation **is** the configuration that ran; the CSV and the code
agree; RUN_NOTES anomaly-1 text is stale historical record superseded by its own addendum.
**Concession (wording):** the anomaly body still reads "Reported as-is, NOT patched" without an
inline superseded marker; revision prepends "[SUPERSEDED — see addendum]" to anomaly 1. A reader
who stops at the anomaly paragraph is misled; a reader of the file's addendum is not.
**(b) The 9.8M-eval cross-check is not in the repo — CONCESSION, sentence retracted.** `grep -r
bruteforce/brute`: the only committed brute-force artifact is the 4-POI single-member fixture
(`test_exact_matches_bruteforce_and_n1_semantics`, L1 = 2.1667, verified 14/14 green). The
n = 10, D = 1 9.8M-eval replay script never entered the repo, so "equals a fully independent
brute force … to five decimals" is not reproducible from the artifacts and is withdrawn; the
cross-validation claim rests on (i) the 4-POI independent fixture, (ii) the per-instance
assignments/perm-node accounting against closed-form bounds (Judge 1 Q3 answer, exact match at
every size), and (iii) the checker independence. Revision option: commit the replay script and
rerun it (bounded: 9.8M evaluations of a 10-POI instance is minutes); listed as revision work.

**C7 minor claim-evidence patches (all conceded, text-only revision):** (i) E5 "sub-0.5%
differences in μ and ν" → enumerate honestly: L1 0.13%, ν 0.24%, **μ 0.69%** (0.1501 → 0.1511);
(ii) "coincide to the third decimal" → "within 10⁻³" (1.7672035 vs 1.7664420 differ at digit 3);
(iii) Q4 satisfaction "100% everywhere" → scoped "on the tested cells and seeds (1 small + 5
pilot per D_min)"; (iv) 6 unused bib entries (`chao1996top, souffriau2013mctop, ttp2017,
verbeeck2017tdop, ortools2024cpsat, ford2021patent`) — trimmed in revision.

---

## Concession matrix — what explanation cannot cure

| # | Issue (judge / item) | Status | Cured by | In revision |
|---|----------------------|--------|----------|-------------|
| 1 | Canonical exactness certificate **fails on 8/100 small instances** (n10 s6–s9, d1+d2; F7 slack < delay-recoverable UB, worst margin −0.397 h) (J1-Q2.1) | CONCESSION | departure-delay refinement or named-instance scope note in §4.4/§7 | scope note now; refinement = revision code |
| 2 | Parenthetical closed-depot "impossibility" is wrong (J1-Q4.2) | CONCESSION | paper text replacement (Hamiltonian-cycle-at-s argument) | text |
| 3 | Hash-order nondeterminism D1 (SPEC §6(b)/§8 literally falsified) (J2-Q1) | CONCESSION | `sorted(visited)` one-liner + hardened test (demonstrated at /tmp: pre-fix FAIL/post-fix PASS) | code + test |
| 4 | Byte-reproducibility overclaim (4 timing fields, not 2) (J2-Q2a) | CONCESSION | SPEC §8 + paper §6 enumeration of fields | text |
| 5 | Per-row audited artifacts are transient (J2-Q2b) | CONCESSION | committed `--row` re-audit utility or persisted solution JSONs (procedure demonstrated now) | code/artifacts |
| 6 | Checker trust boundary: self-declared λ/floor; infeasibility free pass; OBJ abs tolerance (J2-Q3a–d) | CONCESSION | request-side pins, `complete`-gated infeasible verdict (exit 2), relative tolerance, 2 forgery tests | code + SPEC §7 |
| 7 | E5 hides operator evidence; per-seed turbulence (13/30 ablated wins, SD 0.179) (J2-Q4a,b) | PARTIAL (operator-usage probe supplied) | emit stats columns; paired restatement | text + CSV columns |
| 8 | E5 off-grid config λ_D = 1 vs 0.5 (J2-Q4c) | CONCESSION | scope sentence now; λ_D = 0.5 arm + ν-responsive cell = revision rerun | text now, rerun later |
| 9 | Snapshot header 367 ≠ stored 5; base from Overpass response order; no LICENSE/NOTICE (J2-Q5) | CONCESSION | deterministic subset rule + PROVENANCE/instance disclosure + pin base osm_id 335641430 + NOTICE file | data/docs |
| 10 | Verification grid degenerate for multi-day (0/100 optima use day 2); W/L/T CIs at n = 200 over-precise (J3-Q1) | CONCESSION | honest n = 100 CIs + scope sentence now; day-2-binding generator family = revision | text now, generator later |
| 11 | Q2 cells within seed noise unmarked (2 cells, z ≈ 0.76/0.96; all-tie cell already disclosed) (J3-Q2) | CONCESSION | SD columns + error bars + restated 8-of-12 claim (no seed ever strictly loses to greedy) | tables/figures |
| 12 | Q2 mechanism sentence contradicted by own ablations (J3-Q3) | CONCESSION | retract sentence; combined-ablation probe supplied (+117% gap persists without worst-day machinery) | text |
| 13 | +42% "fairness recovers value" confounded by search dynamics (J3-Q4) | CONCESSION | downgrade to gradient-as-search-signal; 5×-iteration paired probe supplied (0.311 → 0.383 under compute alone) | text |
| 14 | F8 never exercised; **checker F8 path crashes on first contact** (dict.add bug) (J3-Q5 + new finding) | CONCESSION | scope text now; `inc = set()` + F8 fixtures in revision | text + code |
| 15 | 9.8M-eval brute-force cross-check not in repo (J3-Q6b) | CONCESSION | sentence retracted; rest on 4-POI fixture + accounting cross-checks | text |
| 16 | RUN_NOTES anomaly 1 reads as live disclosure (J3-Q6a) | DATA CLEAN — wording only | "[SUPERSEDED]" marker prepended | docs |
| 17 | C7 numeric patches (μ 0.69% "sub-0.5%"; "third decimal"; "100% everywhere" base; 6 dead bib entries) | CONCESSION | text/bib edits | text |

**Standing as-is (rebuttals with new derivations/evidence):** Prop. 1 full induction incl.
meet-semilattice answer and the F7 one-sidedness (J1-Q1); L1 assignment-determined (J1-Q2.2);
Prop. 2 accounting reconciled by unit separation with closed forms `U₁/U₂`, exact 2.0000×
generator mechanism, and both D=1/D=2 identities (J1-Q3; one imprecise prose sentence conceded);
encodability bookkeeping + decision threshold (J1-Q4.1,4.3, with h_b ≥ 0 pinning conceded as a
SPEC nit); exact-solver cache disclosed as variant (b) and every prune proven infeasibility-only
(J1-Q5; one money/time-trade corner qualified — vacuous on all executed instances since
cost_per_km = 0); floor never prunes internally (J1-Q5.3); diversity-cost bound signed (measured
costs are **upper** bounds; prefix lock refuted with a 3-set counterexample; plateau
characterized as step-function breakpoints of the near-optimal family) (J1-Q6); determinism root
cause and one-line fix demonstrated end-to-end (J2-Q1); checker forgeries reproduced and trust
boundary pinned (J2-Q3); worst-day operator provably exercised 14–18% of iterations (J2-Q4a);
ALNS multi-day advantage survives with zero worst-day machinery (J3-Q3a); λ_H = 0
under-optimization directly measured (J3-Q4a); E3 ablation configuration is the recorded
(1.0, 0.0) — data clean, notes stale (J3-Q6a).

*Prepared against commit 0ce925b. No production paper, code, data, or experiment files were
modified or added by this document.*

---

## Errata (revision 2 — appended, not inline-rewritten)

(i) **Q1 counterexample recomputed under Revision-2 speed integration.** The F7
counterexample in Q1 used per-bucket rounded traversal; under exact speed integration
(SPEC_CORE §2 rev. 2) the same 8-base-minute arc gives `t(505) = 9.0` (5 minutes in the 1.25
bucket cover 4.0 base-units, then 4.0 minutes at factor 1.0) and `t(510) = 8.0` (entirely in
the 1.0 bucket). Arrivals are `505 + 9.0 = 514 < 518 = 510 + 8.0`: order-preserving (FIFO
intact), but the *later* departure carries 1.0 minute less travel time, hence less travel
fatigue (`0.04 × 9.0` vs `0.04 × 8.0` in ψ-weighted units). **Conclusion unchanged**: durations
are not monotone in τ and the F7-on-canonical evaluation is one-sided conservative (may reject
a delay-feasible day, never certifies an infeasible one). The as-printed values
(`t(505) = 9.25`) belonged to the superseded rounded model; the structural claim is unaffected.

(ii) **Q6.2 counterexample repaired.** The prefix-lock counterexample sets are
`A = {1,2,3}`, `B = {1,2,4}`, `C = {1,3,5}` (not `{1,3,4}`): then
`Δ(B,C) = 1 − |{1}|/|{1,2,3,4,5}| = 1 − 1/5 = 0.8 ≥ 0.75` as claimed while `Δ(A,B) = Δ(A,C) =
1 − 2/4 = 0.5 < 0.75`. As printed in the Q6 answer, `C = {1,3,4}` was defective
(`Δ(B,C) = 1 − 2/4 = 0.5 < 0.75`, i.e. the claimed 0.8 did not hold for the printed sets).
(First printing of this erratum wrote `1 − 2/5 = 0.6`; corrected — |B ∪ C| = |{1,2,3,4}| = 4.) With the repaired `C = {1,3,5}` the argument stands verbatim.

(iii) **Q2(b) transcript slip.** The committed CSV value of ν for the rehearsed
`pilot_hoankiem_n20_d2_p2` alns seed 18/29 rows is the `…357` variant (so states
`experiments/out/e2_pilot.csv`); the `…583` suffix quoted in the Q2(b) transcript text does not
occur in the committed CSV — the transcript line was a /tmp copy of the other D1 hash-order
variant. The committed artifact is the `…357` one; post-M1 the deterministic evaluator
reproduces that row within the documented last-ULP class (see `experiments/out/REV2_DETERMINISM.md`
and the `--row` re-audit transcripts in `experiments/out/REV2_ROW_AUDIT.md`).
(Digit-level note, rereview N6: the round-1 CSV cell prints `0.35018743713998357` and the
adopted post-M1 CSV cell prints `0.3501874371399835` — adjacent doubles, Δ = 1 ULP
(5.6×10⁻¹⁷), so a literal `grep 357` no longer matches the CSV; both parse inside the 1e-9
re-audit and 1e-6 checker tolerances. The `…357` shorthand still identifies the committed
variant family modulo this last-ULP representation class; conclusion unchanged.)
