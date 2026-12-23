# Rust worker (bộ giải + bộ kiểm tra)

Solves a planning request: takes a job from the Redis queue, runs the SPIP solver, and
publishes the plan the solver's evaluator accepted for Gin API. It never calls a
language model, so the plan does not depend on what the model said, and the model never
decides feasibility.

```
Gin API ──RPUSH plan:solve:queue──▶ worker ──RPUSH plan:solve:results──▶ Gin API
                                     │
                                     ├─ spip-rs model/eval/search (search)
                                     └─ checker.rs, independent replay (emission gate)
```

Run: `docker compose up -d --build worker` (replica count = worker count, see
`compose.yaml`). Locally: `cargo test` (queue tests need `TEST_REDIS_URL` on database 15,
like the Go suite) and `go run .` in `scripts/smoke` for one real job end to end.

## Configuration — `workspace/config/worker/config.yaml`

| key | default | meaning |
|---|---|---|
| `redis_url` | `redis://localhost:6379/0` | fallback; Compose sets `RUST_WORKER_REDIS_URL` |
| `queue.name` | `plan:solve:queue` | jobs waiting |
| `queue.processing_name` | `plan:solve:processing` | jobs taken, under a lease |
| `queue.processing_times_name` | `plan:solve:processing_times` | lease expiry per entry |
| `queue.dead_name` | `plan:solve:dead` | poison jobs after `max_attempts` |
| `queue.visibility_timeout_s` | `120` | a crashed worker's job returns after this |
| `queue.max_attempts` | `3` | failures before dead-lettering (also the lease limit for an unreadable job) |
| `queue.reserve_timeout_s` | `2` | how long one take waits before re-checking shutdown |
| `worker.concurrency` | `2` | parallel takes per process |
| `solver.method` | `alns` | `alns` (anytime) or `greedy` (deterministic) |
| `solver.seed` | `1` | solver RNG seed; the same instance and seed give the same plan |
| `solver.k` | `1` | fallback plan count for a legacy instance without `config.k_alternatives` |
| `solver.min_diversity` | `0.05` | fallback floor of the F9 distance between two plans' places for an instance without `config.min_diversity`; Gin reads this file and sends the value |
| `solver.diversity_top_jitter` | `3` | greedy insertion fan-out used by later alternatives/retries |
| `solver.mandatory_max_nodes` | `2000` | node budget for retrying required-place insertion when the first pass fails |
| `solver.min_iterations` | `1500` | ALNS iteration floor |
| `solver.max_iterations` | `5000` | ALNS iteration cap (chosen from ticket 01 measurements; see `benchmarks/solver/README.md`) |
| `solver.iterations_per_poi_day` | `40` | ALNS iteration budget per POI-day |
| `solver.local_iterations` | `200` | hill-climbing rounds for the local baseline |
| `solver.diagnosis_time_limit_s` | `2` | wall-clock cap for no-plan relaxation diagnosis inside the total budget |
| `solver.different_plan_time_limit_s` | `1` | part of `time_limit_s` kept for finding missing different plans; unused when one plan is asked |
| `solver.long_walk_time_limit_s` | `5` | part of `time_limit_s` kept for a search with walks above `max_minutes`; used only when a mixed trip gets no plan or a day without stops |
| `solver.restarts_without_improvement` | `5` | stop restarts after this many attempts without a better/more diverse plan set |
| `solver.time_limit_s` | `10` | wall-clock budget for the whole sequential-K job, shared by alternatives/retries |
| `solver.max_days` | `7` | longer instances are dead-lettered |
| `solver.money_unit_vnd` | `1000` | VND per instance money unit (fees, budget, lodging) |

## Job contract (in)

One list entry of `queue.name`, JSON (Go twin: `internal/service/solvecontract.go`,
Rust twin: `src/contract.rs`):

```jsonc
{
  "job": {
    "plan_id": "uuid of itinerary_plans row",
    "trip_id": "uuid of the chuyến đi",
    "instance": { "schema": "spip-instance/1", ... }   // solver instance, SPEC_CORE §1
  },
  "attempts": 0
}
```

`travel.modes.<mode>.buckets` holds the hourly factors of a mode; the research instances carry one
`travel.buckets` for every mode instead. With `travel.matrix` (minutes, `{"<mode>": {"from|to": x}}`)
and `travel.matrix_km` the solver and the checker use the road only: a pair that is missing is a leg
nobody may take. Without `travel.matrix` both use the straight line.

Several ways of travelling in one day:

- `config.leg_modes` lists the modes the solver chooses from on every chặng; absent means `config.travel_mode` only,
  and then every plan is the one the single-mode solver gave.
- `config.day_vehicles` (`{"1": "own_motorbike"}`, days from 1) gives a day the nhóm's own vehicle: all its legs use it.
- `config.day_max_stops` (`[1, 3]`, day 1 first) is the most stops a day may have; absent means no limit. The checker
  reports a day above it as `STOPS`.
- `start_base` may be another base than `end_base_fixed`: the rest of a running trip starts at the stop the nhóm is at,
  sent as a base, with day 1 starting when they leave it.
- One leg of a mode costs `((base_fare + cost_per_km * km beyond base_km + cost_per_min * minutes of that part) *
  fare_buckets factor of the minute it leaves + ride_fee) * vehicles`, `vehicles` = members / `seats` rounded up. The
  budget is checked against this price, so Gin sends the high end of its range.
- `max_minutes` ends a mode for longer legs, `roads` names the mode whose matrix it uses, `fatigue_per_min` is its effort.
- When a day would stay without stops, or no plan holds every required stop, the solver searches again with walks above `max_minutes`, but takes one only where
  the budget does not pay the ride. Such a leg says `"long": true`; the checker refuses a longer walk without the mark, a
  mark on a leg within the limit, and the mark on any other mode. `party.max_leg_minutes` still holds.
- A mixed plan without any stop is not a plan: the answer is `not_found_in_time`.

The mode is chosen inside the evaluation of a day (`eval.rs`): it keeps every prefix that no other one beats on time,
money, minutes and energy at once, so for a given order of stops the best ways are found. The order itself comes from
ALNS, so a mixed plan is a heuristic answer; the exact method refuses more than one mode.

The instance already carries everything the solver needs: party members with equal
weights, per-member values and fatigue limits derived from their yêu cầu cá nhân, the
optional group `party.max_leg_minutes` (absent means uncapped), the Hoàn Kiếm places,
the base hotel, day start/budget and the money budget in money units. Gin owns the
instance builder and resolves the strictest member's leg cap; the worker only solves.

## Result contract (out)

One list entry of `plan:solve:results`, JSON:

```jsonc
{
  "schema": "harmotrek-solve-output/1",
  "plan_id": "the job's plan_id",
  "status": "feasible" | "no_feasible_plan" | "not_found_in_time" | "error",
  "reason": "null, or why no plan could be shown (relax budget / days / must-visits)",
  "constraint": "null, or budget | time | must_visit | max_leg_minutes",
  "relax": [{ "field": "budget_vnd", "to": 620000 }],
  "requested": 2,
  "found": 2,
  "diversity_satisfied": true,
  "plans": [                                   // up to config.k_alternatives
    {
      "days": [
        { "day": 1, "start_base": "base_335641430", "end_base": "base_335641430",
          "visits": [ { "place_id": "poi_node_5755485433",
                        "offset": 512.0,      // minutes after the day's start
                        "arrive": 992.0, "start": 992.0, "depart": 1052.0,
                        "travel": { "mode": "car", "minutes": 9.4, "km": 3.1 } } ],   // the leg to this visit
          "return_travel": { "mode": "walk", "minutes": 6.0, "km": 0.4 } }            // the leg back to the base
      ],
      "objective": { "L1": 0.56, "L2": 1391.6, "mu": 0.12, "nu": 0.25,
                     "money": 1255.24, "travel_minutes": 136.4, "money_unit_vnd": 1000 }
    }
  ],
  "metadata": { "method": "alns-rust", "seed": 1, "wall_time_s": 3.8, "iterations": 2000, "attempts": 3 }
}
```

- `arrive`/`start`/`depart` are absolute minutes of the instance epoch (`day_start_abs`);
  `offset` is `start` minus the day's start, which is what `itinerary_items` timestamps
  need once the trip's own dates are known.
- `money` is in money units; multiply by `money_unit_vnd` for VND.
- `status = "no_feasible_plan"` with an empty `plans` list means the solver proved no plan
  can exist (complete exact enumeration or a static contradiction); Gin maps `constraint` to a
  typed reason and presents `relax` to the agent. `status = "not_found_in_time"` means the
  solver did not find a plan in its budget and is deliberately a different answer; it never
  carries a cause `constraint`, and `relax` (when the time-bounded diagnosis found one) is
  offered to the member as an option that worked ("with budget X / N days / without place Y a
  plan was found"), not as a proven cause. The worker retains only relaxations whose relaxed
  instance passes the evaluator; budget removes optional stops before computing the mandatory
  cost, days are increased one at a time, an over-tight `max_leg_minutes` is raised to the
  longest leg of a feasible relaxed route ("nới giới hạn quãng di chuyển"), must-visits are
  dropped one at a time, and the whole diagnosis shares `solver.diagnosis_time_limit_s` inside
  the configured total. The solver keeps restarting with new seeds while a plan is missing or
  until `restarts_without_improvement` attempts in a row fail to improve the plan set; the best
  (and F9-diverse) plans found are kept. `status = "error"` means the independent checker
  rejected every plan (or the output contract); rejected plans are logged and dropped, good
  plans are kept, and with none left Gin fails the solve at once instead of waiting out
  `plans.suggest_timeout`.
- The independent checker (`src/checker.rs`, ported from `spip/checker.py`) replays every
  emitted plan from the raw instance and output JSON without calling the solver evaluator. A
  rejected plan is logged and never published.
- Feasibility is the evaluator's verdict (`src/solver/eval.rs`, SPEC_CORE §4 F1–F8):
  a plan is emitted only when it passes. Alternatives additionally pass F9 in
  `src/diversity.rs`: two plans are different when the Jaccard distance of their sets of
  places is at least `min_diversity` and each visits a place the other does not. The day, the
  order and the base do not count, so swapped days or one stop less is the same plan.
  `checker.rs` applies the same rule in its own code.
- After the restarts, `search::find_different` looks for each further plan directly: it forces
  in places the earlier plans lack and fills the rest without rebuilding one of them. The
  better of that plan and the restarts' plan is kept. A trip whose places all fit in one plan
  has nothing left to force in, so it answers with one plan and does not wait for the clock.
  Plans that only cut stops from the best plan are never offered. Failure to fill the request returns the plans found with
  `diversity_satisfied: false`; `no_feasible_plan` is reserved for zero plans.

## Feasibility and delivery guarantees

- The planner is checked by `src/solver/eval.rs` inside the search and again by
  `src/checker.rs` before emission; the ported checker accepts every plan in `tests/checker.rs`.
  For an outside audit the research branch's Python checker (`python3 -m spip.check`,
  SPEC_CORE §7) accepts the same plan: `cargo test --test solver dump_reference_output` writes it.
- Take → acknowledge is a lease: `BLMOVE` into the processing list plus a lease score.
  A worker that dies in between loses nothing; whoever runs next returns the entry to
  the queue when the lease ends (`queue.visibility_timeout_s`).
- A job the worker cannot even read (bad instance, too many days) is dead-lettered at
  once instead of burning attempts; other failures retry until `max_attempts`.
- An envelope that does not decode at all carries no attempt count, so no retry could
  ever make it readable: it is dead-lettered verbatim on sight. So is a decoded job
  with no `plan_id`, since its result could not be routed.

## Layout

| path | content |
|---|---|
| `src/solver/` | spip-rs `model`, `eval`, `search` copied from the `LLM-research` branch; origin commit and license in `README.md` there |
| `src/contract.rs` | job in, output out |
| `src/queue.rs` | BLMOVE queue, lease, recovery, dead-letter, result list |
| `src/solve.rs` | instance → sequential-K solver → contract output |
| `src/diversity.rs` | F9 place sets, Jaccard distance and the rule for two different plans |
| `src/checker.rs` | independent replay checker (F1–F9 + objective), ported from `spip/checker.py` |
| `src/config.rs` | `config/worker/config.yaml` |
| `tests/solver.rs` | seed instance feasible within the time limit, unsolvable and infeasible cases |
| `tests/checker.rs` | checker accepts real plans and rejects broken plans per rule |
| `tests/queue.rs` | real Redis on database 15: ack, crash recovery, dead-letter, concurrency, end to end |
