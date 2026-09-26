# Pre-registration — R3 factor ≡ 1 (flat-bucket) sensitivity arm (item 1, J3-Q5 + J2-Q8/Q9/Q10)

**Status: FROZEN BEFORE THE ARM FIRST RUNS.** This file is committed before `run_all.py`
phase **e6 ("flat-bucket sensitivity")** first executes — the phase that generates the flat
family `smallf_*` (`flat_buckets=True` ⇒ `BUCKETS_FLAT = [[0,1440,1.0]]`, id prefix `smallf_`)
and emits `paper/generated/q_flat_*.tex`. Ordering machine-checkable via `git log`.

**Path note (disclosed):** the defense amendment (`defense_r3decisions_answers_judge3.md` Q5)
names this artifact `experiments/PREREGISTRATION_r3_flat-arm.md`; the orchestrator's lane
assignment placed the text at this path (`reviews/`). Binding requirement unchanged: it must
exist, committed and byte-identical, under `experiments/PREREGISTRATION_r3_flat-arm.md` in or
before the first commit whose phase e6 runs.

## 0. Item-1 A2 reconciliation line (binding restatement — read first)

The flat-arm slack-probe acceptance **is dropped**: per `reviews/decision_r3_item1_speed-profile.md`
amendments A1/A2 (J1-Q4), on flat buckets every arc's delay-sheddable fraction is exactly 0, so the
correct UB ≡ 0 and this package's own engineered slack-0 corner would manufacture false flags.
**Certificate closure is proposition-level**: canonical-class exactness on the flat family follows
from Prop. `prop:canonical`'s departure-independence clause — *with all bucket factors ≡ 1, every
leg duration is a timing-independent constant, so every increment of the F7 prefix ledger — and hence
the entire ledger sequence and its running peak — is independent of departure times; the canonical
and any delayed schedule of the same visit order have identical ledgers, and day-level dominance
follows.* No probe is part of that argument. Consequently **J3-Q5 quantified criterion 4, J2-Q8
acceptance clause 4(v), and the probe sentence inside J2-Q10 clause 6 are rephrased**: the
"0 failing triples on the flat family" demand is replaced by the proposition-level closure above,
plus the standing failure rule — *any flat-family exact/heuristic gap not explained by the
proposition's day-level dominance is reported and changes the paper text (the
factor≡1-certificate-exactness sentence dies), never the buckets*. The slack probe stays in force
for the **bucketed grid only** (span-parameterized UB per item-1 amendment A4). Everything else of
J3-Q5's spec (criteria 1–3, failure handling) and of J2-Q8/Q9/Q10 stands as written below.

## 1. Arm definition (frozen)

- Flat family `smallf_*`: byte-derivation = each `small_*` instance with `buckets` replaced by
  `[[0, 1440, 1.0]]` and `id` prefixed `smallf_`; nothing else changes.
- **Pairing assertion (machine test, `tests/test_smoke_lead.py::test_flat_pair_is_byte_identical`,
  J2-Q8 verbatim):** for every `small_*` instance and its `smallf_*` twin: assert byte-equality
  of the two instances after deleting the `buckets` field (canonical JSON, sorted keys); assert
  `id` differs exactly by the `smallf_` prefix. If the assertion fails for any pair, the arm's
  outputs carry a "between-family" label and orderings are not comparability evidence.
- Comparability target: the committed bucketed-grid CSVs and the `q1_exact` / `q3_fairness` /
  `q4_diversity` tables; the arm's mirrors are auto-generated as `paper/generated/q_flat_*.tex`.

## 2. Frozen metric list (J2-Q8.1 verbatim)

Per grid cell: (a) per-seed gap distributions `L1_m − L1_exact`/`L1_exact` per method m;
(b) W/L/T direction per method pair with tie-aware counts (existing machinery); (c) mean μ
(worst-day), mean ν (worst-member); (d) K-diversity statistics (mean D_min achieved, mean
Jaccard, sequential cost c_j per slot).

## 3. Named statistics (J2-Q8.3 verbatim — no p-value theater)

(a) per-method W/L/T with **Wilson 95% score CI** on the ordering-reversal rate across the
grid's independent cells (`wilson()` at `run_all.py:652`, z = 1.959964); (b) **per-seed paired
sign test** on per-cell mean-gap ordering flips between bucketed and flat arms (sign test =
count statistic + exact binomial tail, reported as `k/n` with its binomial interval — a sign
count, not a parametric claim); (c) sign persistence of arm-vs-arm differences in mean μ/ν with
the **2·SE materiality filter** recomputed from committed per-seed CSVs (J3-Q5 criterion 2
adopted as-is).

## 4. Quantified acceptance criteria (J3-Q5, criteria 1–4)

1. **Gap ordering (W/L/T channel).** For every grid cell, the mean-gap rank ordering of
   {greedy, local, ALNS} in each `q_flat_exact` mirror equals the bucketed-grid ordering; a
   flip in any cell is reported per-cell, not averaged away.
2. **Fairness signature.** In the `q_flat_fairness` mirror: the sign of every arm-vs-arm
   difference in mean μ (worst-day) and mean ν (worst-member) that is material on the bucketed
   grid (|Δ| > 2·SE, SE recomputed from the committed per-seed CSVs) is preserved on the flat
   grid.
3. **Diversity signature.** `q_flat_diversity` mirror: arm ordering by mean D_min and mean
   Jaccard preserved.
4. **Certificate closure — REPHRASED per §0 (item-1 A2):** proposition-level closure via
   Prop. `prop:canonical`'s departure-independence clause; the slack probe is **not** run on
   the flat family as an acceptance instrument; the failure rule is: any flat-family
   exact/heuristic gap not explained by the proposition's day-level dominance is reported and
   the paper text changes, never the buckets.

**Pass/fail thresholds (J2-Q8.4, quantified, frozen).** "Persists" ⇔ all of:
(i) 0 cells with an ordering reversal in W/L/T *at Wilson CI covering the reversal rate
strictly inside [0, 5%]* (i.e., reversal rate CI excludes material reversal; exactly: upper CI
bound on reversal rate < 5%);
(ii) sign test on flips: flips ≤ 5% of cells with binomial upper bound < 10%;
(iii) every material (2·SE) μ/ν sign preserved (criterion 2);
(iv) diversity arm-ordering preserved on mean D_min / mean Jaccard (criterion 3);
(v) certificate closure per §0 (proposition-level; flat-family gaps unexplained by day-level
dominance = failure).

## 5. Budget-liveness coinvariant (J2-Q10, clause 6 verbatim, probe sentence reconciled per §0)

For every grid cell, the flat run reports the F7-binding indicator per the J2-Q2 measurement
definition (`min over (d,h) [W_h − peak_{d,h}] ≤ 1e-9` at the incumbent) **on both families**.
The cell set `L` := {cells budget-live on the bucketed grid}. Acceptance: for every cell in
`L`, either (a) it remains budget-live on the flat family — then its bucketed-vs-flat
persistence verdicts count toward the §4 thresholds — or (b) it died under flattening — then it
is reported per cell in `q_flat_*.tex` with the label *"constraint-mortal under flattening"*
and is excluded from that cell's persistence claim (the comparability claim is then taken over
the surviving subset only, and the paper sentence names the mortality count). (J2-Q10's
final-sentence probe expectation — 0 failing triples on the flat family — is superseded by §0:
no probe runs on the flat family; the hole-closure statement is the proposition's.) The
budget-liveness panel is printed **in the same generated table**, so closure cannot present
vacuous robustness. If `|L|` differs between the two families, the paper prints both lists;
nothing is averaged away.

## 6. Scope (J2-Q9, verbatim sentence pair frozen for the arm's paper paragraph)

> "The sensitivity arm tests robustness **toward flatter time-of-day profiles only**
> (factor ≡ 1), not toward harsher rush-hour envelopes. The vehicular benchmark divisors of
> the TDVRP literature (Ichoua et al. 2003, α = 1.5–4) do **not** transfer to a 4.5 km/h
> pedestrian profile over a ~1 km district: car congestion scales motorized free-flow speed
> with signal and traffic density, whereas walking speed is crowding-limited, and no measured
> pedestrian time-of-day instrument exists for Hanoi (item-1 record §1b); our 1.0–1.25
> envelope remains labeled synthetic, with robustness claims restricted to the flattened
> direction this arm measures."

A harsher-bucket arm (envelope up to 1.5) is recorded in `paper/TODO.md` as future work with
the transfer caveat attached — listed, not hidden; it is a one-flag extension of the same e6
harness (`BUCKETS_HARSH`) if the panel insists.

## 7. Decision rule (stated before running) and voiding rule

"Persists" = criteria 1–3 (with 4 and the §5 coinvariant) all pass at the §4 thresholds.
**Failure handling (J3-Q5 verbatim):** outcomes report as failures, per cell; **no bucket
re-tuning, no scope-shifting of the statistic set** — exactly the post-hoc-redefinition block
the judges demand. The paper's sentence "results are robust" may only cite cells passing all
clauses of §4. Same voiding rule as the energy arm: running additional seeds/points, or
changing the metric set, after seeing results voids this pre-registration and requires a
replacement commit.
