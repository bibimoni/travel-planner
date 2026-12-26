//! One job: parse the instance, solve it, emit the contract.

use std::hash::{Hash, Hasher};
use std::time::{Duration, Instant};

use crate::checker;
use crate::config::{Method, Solver as SolverConfig};
use crate::contract::{
    InfeasibleConstraint, Leg, Metadata, Objective, Output, OutputStatus, Plan, PlanDay,
    Relaxation, Visit,
};
use crate::diversity;
use crate::solver::eval::{Eval, LegEval};
use crate::solver::exact;
use crate::solver::localsearch;
use crate::solver::model::{EPS, Instance};
use crate::solver::search::{self, Searcher};

/// Runs the configured solver on one `spip-instance/1` JSON and answers the job.
///
/// `Ok` means the caller may store the output; `Err` is a job the solver cannot answer
/// at all (bad instance, too many days) and is the caller's signal to dead-letter it
/// instead of retrying: retrying an unparsable instance only burns the attempts.
pub fn solve(instance_json: &serde_json::Value, config: &SolverConfig) -> Result<Output, String> {
    let started = Instant::now();
    let text = serde_json::to_string(instance_json).map_err(|e| format!("encode instance: {e}"))?;
    let mut instance = Instance::load_json(&text)?;
    if instance.config.days > config.max_days {
        return Err(format!(
            "instance needs {} days, solver.max_days is {}",
            instance.config.days, config.max_days
        ));
    }

    let requested = instance.config.k_alternatives.unwrap_or(config.k);
    if requested == 0 {
        return Err("instance config.k_alternatives must be positive".into());
    }
    if config.method == Method::Exact && requested > 1 {
        return Err("exact supports k=1 only".into());
    }
    if config.method == Method::Exact && instance.mixed() {
        return Err("exact supports one way of travelling only".into());
    }
    let min_diversity = instance
        .config
        .min_diversity
        .unwrap_or(config.min_diversity);
    if !min_diversity.is_finite() || !(0.0..=1.0).contains(&min_diversity) {
        return Err("instance config.min_diversity must be between 0 and 1".into());
    }

    let overall_deadline = started + Duration::from_secs_f64(config.time_limit_s);
    let diagnosis_reserve = Duration::from_secs_f64(config.diagnosis_time_limit_s);
    // Kept free for the different-plan search below; one plan needs none.
    let search_deadline = if requested > 1 {
        overall_deadline
            .checked_sub(Duration::from_secs_f64(config.different_plan_time_limit_s))
            .unwrap_or(started)
    } else {
        overall_deadline
    };
    let long_walk_deadline = instance.caps_walks().then(|| {
        search_deadline
            .checked_sub(Duration::from_secs_f64(config.long_walk_time_limit_s))
            .unwrap_or(started)
    });
    let no_plan_deadline = overall_deadline
        .checked_sub(diagnosis_reserve)
        .unwrap_or(started);

    if statically_infeasible(&instance) {
        let output = build_no_plan_output(NoPlanRequest {
            instance: &instance,
            config,
            started,
            requested,
            overall_deadline,
            reason: "the solver proved no feasible plan can exist",
            proven: true,
            complete: None,
            iterations: None,
            attempts: 0,
        });
        return Ok(certify_output(instance_json, output, None));
    }

    let mut plans: Vec<Plan> = Vec::with_capacity(requested);
    let mut attempts = 0usize;
    let mut last_iterations = None;
    let mut exact_complete = None;
    let mut no_improvement = 0usize;

    // While no plan exists, search until the clock minus the diagnosis reserve.
    while plans.is_empty() {
        let now = Instant::now();
        if attempts > 0 && now >= no_plan_deadline {
            break;
        }
        if config.method == Method::Exact && attempts > 0 {
            break;
        }
        // Walking far is better than no plan; the greedy methods give up on their own long before the clock.
        if attempts > 0
            && long_walk_deadline.is_some_and(|deadline| {
                attempts > config.restarts_without_improvement || now >= deadline
            })
        {
            instance.long_walks = true;
        }
        let remaining_s = no_plan_deadline
            .saturating_duration_since(now)
            .as_secs_f64();
        let slice_s = attempt_slice_s(attempts, requested, remaining_s);
        let result = run_attempt(
            &instance,
            config,
            attempts,
            slice_s,
            long_walk_deadline.filter(|_| !instance.long_walks),
            &[],
            min_diversity,
        );
        attempts += 1;
        last_iterations = result.iterations;
        exact_complete = result.exact_complete.or(exact_complete);
        if let Some(eval) = result.eval
            && eval.feasible
        {
            let candidate = build_plan(&instance, &eval, config.money_unit_vnd);
            accept_candidate(&mut plans, candidate, requested, min_diversity);
        }
        if config.method == Method::Exact {
            break;
        }
    }

    if plans.is_empty() {
        let (reason, proven, complete) = match exact_complete {
            Some(true) => (
                "the exact solver proved no feasible plan exists",
                true,
                Some(true),
            ),
            Some(false) => (
                "the exact solver stopped before finding or ruling out a plan",
                false,
                Some(false),
            ),
            None => (
                "the solver did not find a feasible plan within the time budget",
                false,
                None,
            ),
        };
        let output = build_no_plan_output(NoPlanRequest {
            instance: &instance,
            config,
            started,
            requested,
            overall_deadline,
            reason,
            proven,
            complete,
            iterations: last_iterations,
            attempts,
        });
        return Ok(certify_output(instance_json, output, None));
    }

    // Restarts use the rest of the clock until the configured stop rule.
    loop {
        let now = Instant::now();
        let tried_enough = no_improvement >= config.restarts_without_improvement;
        if !instance.long_walks
            && has_empty_day(&plans)
            && long_walk_deadline.is_some_and(|deadline| tried_enough || now >= deadline)
        {
            instance.long_walks = true;
            no_improvement = 0;
        } else if tried_enough || config.method == Method::Exact {
            break;
        }
        if now >= search_deadline {
            break;
        }
        let missing = requested.saturating_sub(plans.len());
        let remaining_s = search_deadline.saturating_duration_since(now).as_secs_f64();
        let slice_s = if missing > 0 {
            remaining_s / missing as f64
        } else {
            remaining_s
        };
        let kept = if missing > 0 {
            place_indices(&instance, &plans)
        } else {
            Vec::new()
        };
        let result = run_attempt(
            &instance,
            config,
            attempts,
            slice_s,
            long_walk_deadline.filter(|_| !instance.long_walks && has_empty_day(&plans)),
            &kept,
            min_diversity,
        );
        attempts += 1;
        last_iterations = result.iterations;
        exact_complete = result.exact_complete.or(exact_complete);
        let primary = result
            .eval
            .filter(|eval| eval.feasible)
            .map(|eval| build_plan(&instance, &eval, config.money_unit_vnd));
        let overall = result
            .overall_eval
            .filter(|eval| eval.feasible)
            .map(|eval| build_plan(&instance, &eval, config.money_unit_vnd));
        let improved = accept_attempt(&mut plans, primary, overall, requested, min_diversity);
        if improved {
            no_improvement = 0;
        } else {
            no_improvement += 1;
        }
    }

    // A plan without a single stop is nothing to show, unless it takes a group that is out back to the hotel.
    let away = instance
        .end_base_fixed
        .is_some_and(|hotel| hotel != instance.start_base);
    plans.retain(|plan| away || plan.days.iter().any(|day| !day.visits.is_empty()));
    if plans.is_empty() {
        let mut output = Output::not_found_in_time(
            "no stop fits the budget and the time of the trip",
            Metadata {
                method: format!("{}-rust", method_name(config.method)),
                seed: config.seed,
                wall_time_s: started.elapsed().as_secs_f64(),
                complete: None,
                iterations: last_iterations,
                attempts: Some(attempts),
            },
        );
        output.requested = requested;
        return Ok(certify_output(instance_json, output, None));
    }

    // Best plan first: the API presents plans[0] as the primary option.
    sort_best_first(&mut plans);
    if requested > 1 {
        plans = pick_alternatives(
            &instance,
            config,
            plans,
            requested,
            min_diversity,
            overall_deadline,
        );
        sort_best_first(&mut plans);
    }
    let found = plans.len();
    let output = Output {
        schema: "harmotrek-solve-output/1".into(),
        plan_id: String::new(),
        status: OutputStatus::Feasible,
        reason: None,
        constraint: None,
        relax: Vec::new(),
        requested,
        found,
        diversity_satisfied: found == requested,
        plans,
        metadata: Metadata {
            method: format!("{}-rust", method_name(config.method)),
            seed: config.seed,
            wall_time_s: started.elapsed().as_secs_f64(),
            complete: exact_complete,
            iterations: last_iterations,
            attempts: Some(attempts),
        },
    };
    Ok(certify_output(instance_json, output, Some(min_diversity)))
}

fn has_empty_day(plans: &[Plan]) -> bool {
    plans
        .iter()
        .any(|plan| plan.days.iter().any(|day| day.visits.is_empty()))
}

fn sort_best_first(plans: &mut [Plan]) {
    plans.sort_by(|a, b| {
        if plan_better(a, b) {
            std::cmp::Ordering::Less
        } else if plan_better(b, a) {
            std::cmp::Ordering::Greater
        } else {
            std::cmp::Ordering::Equal
        }
    });
}

/// Keeps the best plan and fills each other place with the better of the restarts' next plan
/// and a direct search for a different one.
fn pick_alternatives(
    instance: &Instance,
    config: &SolverConfig,
    plans: Vec<Plan>,
    requested: usize,
    min_diversity: f64,
    deadline: Instant,
) -> Vec<Plan> {
    let mut picked = plans[..1].to_vec();
    while picked.len() < requested {
        let now = Instant::now();
        let missing = (requested - picked.len()) as u32;
        let searched = search::find_different(
            instance,
            &place_indices(instance, &picked),
            min_diversity,
            config.seed,
            config.mandatory_max_nodes,
            now + deadline.saturating_duration_since(now) / missing,
        )
        .map(|eval| build_plan(instance, &eval, config.money_unit_vnd));
        let restarted = plans.iter().find(|plan| {
            picked
                .iter()
                .all(|kept| diversity::pair_diverse(plan, kept, min_diversity))
        });
        match (searched, restarted) {
            (Some(a), Some(b)) => picked.push(if plan_better(&a, b) { a } else { b.clone() }),
            (Some(a), None) => picked.push(a),
            (None, Some(b)) => picked.push(b.clone()),
            (None, None) => break,
        }
    }
    // A better second plan must not cost the third when the clock cut the search.
    if picked.len() < plans.len() {
        plans
    } else {
        picked
    }
}

fn place_indices(instance: &Instance, plans: &[Plan]) -> Vec<search::PlaceSet> {
    plans
        .iter()
        .map(|plan| {
            diversity::place_set(plan)
                .into_iter()
                .map(|id| instance.place_index[id])
                .collect()
        })
        .collect()
}

fn attempt_slice_s(attempt: usize, requested: usize, remaining_s: f64) -> f64 {
    if attempt == 0 {
        remaining_s / requested as f64
    } else {
        remaining_s
    }
}

struct AttemptResult {
    eval: Option<Eval>,
    overall_eval: Option<Eval>,
    iterations: Option<usize>,
    exact_complete: Option<bool>,
}

fn attempt_seed(config: &SolverConfig, attempt: usize) -> u64 {
    if attempt == 0 {
        config.seed
    } else {
        derive_seed(config.seed, attempt, config.method)
    }
}

fn run_attempt(
    instance: &Instance,
    config: &SolverConfig,
    attempt: usize,
    time_limit_s: f64,
    empty_day_deadline: Option<Instant>,
    kept: &[search::PlaceSet],
    min_diversity: f64,
) -> AttemptResult {
    let seed = attempt_seed(config, attempt);
    let jitter = if attempt == 0 {
        0
    } else {
        config.diversity_top_jitter
    };
    let attempt_deadline = Instant::now() + Duration::from_secs_f64(time_limit_s.max(0.0));
    match config.method {
        Method::Greedy => {
            let (_, _, eval) = search::greedy_solve_with_jitter(
                instance,
                seed,
                jitter,
                config.mandatory_max_nodes,
                Some(attempt_deadline),
            );
            AttemptResult {
                eval: Some(eval),
                overall_eval: None,
                iterations: None,
                exact_complete: None,
            }
        }
        Method::Local => {
            let (_, _, eval) = localsearch::local_search_solve(
                instance,
                seed,
                config.local_iterations,
                jitter,
                Some(time_limit_s),
                config.mandatory_max_nodes,
            );
            AttemptResult {
                eval: Some(eval),
                overall_eval: None,
                iterations: None,
                exact_complete: None,
            }
        }
        Method::Alns => {
            let alns_iterations = config
                .iterations_per_poi_day
                .saturating_mul(instance.poi_indices().len().max(1))
                .saturating_mul(instance.config.days.max(1))
                .clamp(config.min_iterations, config.max_iterations);
            let result = search::alns_solve_with_jitter(
                instance,
                &search::AlnsParams {
                    seed,
                    max_iter: alns_iterations,
                    time_limit_s: Some(time_limit_s),
                    empty_day_time_limit_s: empty_day_deadline.map(|deadline| {
                        deadline
                            .saturating_duration_since(Instant::now())
                            .as_secs_f64()
                    }),
                    progress: false,
                    initial_jitter: jitter,
                    mandatory_max_nodes: config.mandatory_max_nodes,
                    kept,
                    min_diversity,
                },
            );
            AttemptResult {
                eval: Some(result.eval),
                overall_eval: result.overall_eval,
                iterations: Some(result.iterations),
                exact_complete: None,
            }
        }
        Method::Exact => {
            let (routes, bases, eval, stats) =
                exact::exact_solve(instance, Some(time_limit_s), None);
            let eval = routes.zip(bases).and(eval);
            AttemptResult {
                eval,
                overall_eval: None,
                iterations: None,
                exact_complete: Some(stats.complete),
            }
        }
    }
}

fn plan_better(a: &Plan, b: &Plan) -> bool {
    if (a.objective.l1 - b.objective.l1).abs() > EPS {
        a.objective.l1 > b.objective.l1
    } else {
        a.objective.l2 < b.objective.l2 - EPS
    }
}

/// Accepts the better overall plan first so a diverse extra plan cannot block it.
fn accept_attempt(
    plans: &mut Vec<Plan>,
    primary: Option<Plan>,
    overall: Option<Plan>,
    requested: usize,
    min_diversity: f64,
) -> bool {
    let mut improved = false;
    for candidate in [overall, primary].into_iter().flatten() {
        improved |= accept_candidate(plans, candidate, requested, min_diversity);
    }
    improved
}

/// Adds the candidate when a slot is missing; otherwise lets a better candidate
/// replace the plan it resembles (or any worse plan) while F9 still holds.
fn accept_candidate(
    plans: &mut Vec<Plan>,
    candidate: Plan,
    requested: usize,
    min_diversity: f64,
) -> bool {
    if plans.len() < requested {
        let mut trial = plans.clone();
        trial.push(candidate.clone());
        if diversity::pairwise_ok(&trial, min_diversity) {
            plans.push(candidate);
            return true;
        }
    }
    let mut order: Vec<usize> = (0..plans.len()).collect();
    order.sort_by(|&a, &b| {
        if plan_better(&plans[a], &plans[b]) {
            std::cmp::Ordering::Greater
        } else if plan_better(&plans[b], &plans[a]) {
            std::cmp::Ordering::Less
        } else {
            a.cmp(&b)
        }
    });
    for index in order {
        if !plan_better(&candidate, &plans[index]) {
            continue;
        }
        let mut trial: Vec<Plan> = plans
            .iter()
            .enumerate()
            .filter(|(other, _)| *other != index)
            .map(|(_, plan)| plan.clone())
            .collect();
        trial.push(candidate.clone());
        if diversity::pairwise_ok(&trial, min_diversity) {
            plans[index] = candidate;
            return true;
        }
    }
    // A strictly better best plan must never be lost: drop every kept plan it conflicts
    // with; a free slot is refilled by later attempts (or left as a shortfall at the end).
    if plans.iter().all(|plan| plan_better(&candidate, plan)) {
        plans.retain(|plan| diversity::pair_diverse(&candidate, plan, min_diversity));
        plans.push(candidate);
        return true;
    }
    false
}

/// Every emitted output passes the independent checker. A rejected plan is logged and
/// dropped; good plans stay. With none left the answer is an immediate error output.
fn certify_output(
    instance_json: &serde_json::Value,
    mut output: Output,
    min_diversity: Option<f64>,
) -> Output {
    loop {
        let value = match serde_json::to_value(&output) {
            Ok(value) => value,
            Err(e) => {
                tracing::error!(%e, "encode output for checker failed");
                return error_output(output, format!("encode output: {e}"));
            }
        };
        let violations = checker::check_output_with_floor(instance_json, &value, min_diversity);
        if violations.is_empty() {
            return output;
        }
        if output.plans.is_empty() {
            tracing::error!(
                ?violations,
                "independent checker rejected non-feasible output"
            );
            return error_output(
                output,
                format!(
                    "independent checker rejected output: {}",
                    violations[0].detail
                ),
            );
        }
        if violations.iter().any(|v| v.plan.is_none()) {
            tracing::error!(?violations, "independent checker rejected output contract");
            return error_output(
                output,
                format!(
                    "independent checker rejected output: {}",
                    violations[0].detail
                ),
            );
        }
        let intrinsic: Vec<usize> = violations
            .iter()
            .filter(|v| v.constraint != "F9")
            .filter_map(|v| v.plan)
            .collect();
        let mut bad: Vec<usize> = if intrinsic.is_empty() {
            violations.iter().filter_map(|v| v.plan).collect()
        } else {
            intrinsic
        };
        bad.sort_unstable();
        bad.dedup();
        for index in &bad {
            let plan_violations: Vec<_> = violations
                .iter()
                .filter(|v| v.plan == Some(*index))
                .collect();
            tracing::error!(plan_index = *index, violations = ?plan_violations, "independent checker rejected plan");
        }
        let kept: Vec<Plan> = output
            .plans
            .iter()
            .enumerate()
            .filter(|(index, _)| !bad.contains(index))
            .map(|(_, plan)| plan.clone())
            .collect();
        if kept.is_empty() {
            tracing::error!(
                rejected = bad.len(),
                "independent checker rejected every plan, returning an error"
            );
            return error_output(
                output,
                format!(
                    "independent checker rejected all {} plan(s): {}",
                    bad.len(),
                    violations[0].detail
                ),
            );
        }
        output.plans = kept;
        output.found = output.plans.len();
        output.diversity_satisfied = output.found == output.requested;
    }
}

fn error_output(mut output: Output, reason: String) -> Output {
    output.status = OutputStatus::Error;
    output.reason = Some(reason);
    output.constraint = None;
    output.relax = Vec::new();
    output.plans = Vec::new();
    output.found = 0;
    output.diversity_satisfied = false;
    output
}

struct NoPlanRequest<'a> {
    instance: &'a Instance,
    config: &'a SolverConfig,
    started: Instant,
    requested: usize,
    overall_deadline: Instant,
    reason: &'a str,
    proven: bool,
    complete: Option<bool>,
    iterations: Option<usize>,
    attempts: usize,
}

fn build_no_plan_output(req: NoPlanRequest<'_>) -> Output {
    let deadline = (Instant::now() + Duration::from_secs_f64(req.config.diagnosis_time_limit_s))
        .min(req.overall_deadline);
    let diagnosis = diagnose(req.instance, req.config, deadline);
    let metadata = Metadata {
        method: format!("{}-rust", method_name(req.config.method)),
        seed: req.config.seed,
        wall_time_s: req.started.elapsed().as_secs_f64(),
        complete: req.complete,
        iterations: req.iterations,
        attempts: Some(req.attempts),
    };
    let mut output = if req.proven {
        Output::no_feasible_plan(req.reason, metadata)
    } else {
        Output::not_found_in_time(req.reason, metadata)
    };
    output.requested = req.requested;
    if req.proven {
        if diagnosis.constraint == InfeasibleConstraint::MaxLegMinutes {
            output.reason = Some("nới giới hạn quãng di chuyển".into());
        }
        output.constraint = Some(diagnosis.constraint);
    }
    output.relax = diagnosis.relax;
    output
}

/// Cheap contradictions that hold without search: a mandatory stop the party cannot
/// visit at all, an incompatible mandatory pair, more mandatory visit time than the whole
/// trip horizon, or mandatory fees plus the cheapest possible lodging above the budget.
fn statically_infeasible(instance: &Instance) -> bool {
    let n = instance.n_members() as f64;
    let mut mandatory: Vec<usize> = instance
        .places
        .iter()
        .enumerate()
        .filter(|(_, p)| p.mandatory)
        .map(|(i, _)| i)
        .collect();
    mandatory.sort_by(|&a, &b| instance.places[a].id.cmp(&instance.places[b].id));
    for &i in &mandatory {
        let p = &instance.places[i];
        if p.kind != "poi" {
            return true;
        }
        if n > p.capacity + EPS {
            return true;
        }
        if instance.members.iter().any(|m| {
            !p.accessible
                .as_ref()
                .and_then(|a| a.get(&m.id))
                .copied()
                .unwrap_or(true)
        }) {
            return true;
        }
        let fit_any_day = (1..=instance.config.days).any(|d| {
            p.windows
                .as_ref()
                .and_then(|w| w.get(&d.to_string()))
                .is_some_and(|wins| {
                    wins.iter()
                        .any(|[open, close]| open + p.duration <= close + EPS)
                })
        });
        if !fit_any_day {
            return true;
        }
    }
    for &i in &mandatory {
        let p = &instance.places[i];
        if let Some(qs) = &p.incompatible_with {
            for q in qs {
                if let Some(&j) = instance.place_index.get(q)
                    && instance.places[j].mandatory
                {
                    return true;
                }
            }
        }
    }
    let total_duration: f64 = mandatory.iter().map(|&i| instance.places[i].duration).sum();
    let total_day_budget: f64 = instance.config.day_budget.iter().sum();
    if total_duration > total_day_budget + EPS {
        return true;
    }
    let mandatory_fees: f64 = mandatory
        .iter()
        .map(|&i| {
            let p = &instance.places[i];
            match p.fee_kind.as_str() {
                "per_person" => p.fee * n,
                "per_minute" => p.fee * p.duration,
                _ => p.fee,
            }
        })
        .sum();
    let min_lodging = instance
        .places
        .iter()
        .enumerate()
        .filter(|(_, p)| p.kind == "base")
        .map(|(i, _)| instance.lodging[i])
        .fold(f64::INFINITY, f64::min);
    let lodging = if min_lodging.is_finite() {
        min_lodging * instance.config.days as f64
    } else {
        0.0
    };
    mandatory_fees + lodging > instance.config.money_budget + EPS
}

fn derive_seed(master: u64, attempt: usize, method: Method) -> u64 {
    let mut hasher = std::collections::hash_map::DefaultHasher::new();
    master.hash(&mut hasher);
    attempt.hash(&mut hasher);
    method_name(method).hash(&mut hasher);
    hasher.finish()
}

struct Diagnosis {
    constraint: InfeasibleConstraint,
    relax: Vec<Relaxation>,
}

// Each suggestion is accepted only when the same evaluator finds a feasible relaxed plan.
fn diagnose(instance: &Instance, config: &SolverConfig, deadline: Instant) -> Diagnosis {
    if let Some(required) = budget_relaxation(instance, config, deadline) {
        return Diagnosis {
            constraint: InfeasibleConstraint::Budget,
            relax: vec![Relaxation {
                field: "budget_vnd".into(),
                to: Some(required),
                drop: None,
            }],
        };
    }
    if let Some(required) = days_relaxation(instance, config, deadline) {
        return Diagnosis {
            constraint: InfeasibleConstraint::Time,
            relax: vec![Relaxation {
                field: "days".into(),
                to: Some(required),
                drop: None,
            }],
        };
    }
    if let Some(required) = max_leg_relaxation(instance, config, deadline) {
        return Diagnosis {
            constraint: InfeasibleConstraint::MaxLegMinutes,
            relax: vec![Relaxation {
                field: "max_leg_minutes".into(),
                to: Some(required),
                drop: None,
            }],
        };
    }
    if let Some(drop) = must_visit_relaxation(instance, config, deadline) {
        return Diagnosis {
            constraint: InfeasibleConstraint::MustVisit,
            relax: vec![Relaxation {
                field: "must_visit".into(),
                to: None,
                drop: Some(drop),
            }],
        };
    }
    let constraint = if instance.places.iter().any(|place| place.mandatory) {
        InfeasibleConstraint::MustVisit
    } else {
        InfeasibleConstraint::Budget
    };
    Diagnosis {
        constraint,
        relax: Vec::new(),
    }
}

fn budget_relaxation(instance: &Instance, config: &SolverConfig, deadline: Instant) -> Option<i64> {
    if Instant::now() >= deadline {
        return None;
    }
    let mut relaxed = instance.clone();
    relaxed.config.money_budget = f64::INFINITY;
    let (mut routes, bases, eval, timed_out) = search::greedy_solve_bounded(
        &relaxed,
        config.seed,
        0,
        config.mandatory_max_nodes,
        deadline,
    );
    if timed_out || !eval.feasible {
        return None;
    }
    // Do not charge optional stops to the budget needed by the mandatory request.
    for route in &mut routes {
        route.retain(|&index| relaxed.places[index].mandatory);
    }
    let mandatory = Searcher::new(&relaxed).evaluate(&relaxed, &routes, &bases);
    // Without any money every chặng goes the cheapest way that still fits the day.
    relaxed.config.money_budget = 0.0;
    let cheapest = Searcher::new(&relaxed)
        .evaluate(&relaxed, &routes, &bases)
        .money;
    if !mandatory.feasible || cheapest <= instance.config.money_budget + EPS {
        return None;
    }
    Some((cheapest * config.money_unit_vnd as f64).ceil() as i64)
}

fn days_relaxation(instance: &Instance, config: &SolverConfig, deadline: Instant) -> Option<i64> {
    for days in instance.config.days + 1..=config.max_days {
        if Instant::now() >= deadline {
            return None;
        }
        let mut relaxed = instance.clone();
        extend_to_days(&mut relaxed, days);
        let (_, _, eval, timed_out) = search::greedy_solve_bounded(
            &relaxed,
            config.seed,
            0,
            config.mandatory_max_nodes,
            deadline,
        );
        if !timed_out && eval.feasible {
            return Some(days as i64);
        }
    }
    None
}

fn extend_to_days(instance: &mut Instance, days: usize) {
    let original_days = instance.config.days;
    for day in original_days + 1..=days {
        let source = (day - 1) % original_days + 1;
        let offset = ((day - source) * 1440) as f64;
        let start = *instance.config.day_start_abs.last().unwrap() + 1440.0;
        instance.config.day_start_abs.push(start);
        instance
            .config
            .day_budget
            .push(instance.config.day_budget[source - 1]);
        for place in &mut instance.places {
            let windows = place
                .windows
                .as_ref()
                .and_then(|windows| windows.get(&source.to_string()))
                .cloned();
            if let (Some(windows), Some(all)) = (windows, place.windows.as_mut()) {
                let shifted = windows
                    .into_iter()
                    .map(|[open, close]| [open + offset, close + offset])
                    .collect();
                all.insert(day.to_string(), shifted);
            }
        }
    }
    instance.config.days = days;
}

fn max_leg_relaxation(
    instance: &Instance,
    config: &SolverConfig,
    deadline: Instant,
) -> Option<i64> {
    instance.max_leg_minutes?;
    if Instant::now() >= deadline {
        return None;
    }
    let mut relaxed = instance.clone();
    relaxed.max_leg_minutes = None;
    let (_, _, eval, timed_out) = search::greedy_solve_bounded(
        &relaxed,
        config.seed,
        0,
        config.mandatory_max_nodes,
        deadline,
    );
    if timed_out || !eval.feasible {
        return None;
    }
    let longest = eval
        .days
        .iter()
        .enumerate()
        .fold(0.0_f64, |longest, (index, day)| {
            let mut previous = relaxed.config.day_start_abs[index];
            let mut day_longest = longest;
            for visit in &day.visits {
                day_longest = day_longest.max(visit.arrive - previous);
                previous = visit.depart;
            }
            day_longest.max(day.arrive_end - previous)
        });
    Some(longest.ceil() as i64)
}

fn must_visit_relaxation(
    instance: &Instance,
    config: &SolverConfig,
    deadline: Instant,
) -> Option<String> {
    let mut mandatory = instance
        .places
        .iter()
        .enumerate()
        .filter(|(_, place)| place.mandatory)
        .map(|(index, place)| (index, place.name.clone()))
        .collect::<Vec<_>>();
    mandatory.sort_by(|a, b| a.1.cmp(&b.1).then(a.0.cmp(&b.0)));
    for (index, name) in mandatory {
        if Instant::now() >= deadline {
            return None;
        }
        let mut relaxed = instance.clone();
        relaxed.places[index].mandatory = false;
        let (_, _, eval, timed_out) = search::greedy_solve_bounded(
            &relaxed,
            config.seed,
            0,
            config.mandatory_max_nodes,
            deadline,
        );
        if !timed_out && eval.feasible {
            return Some(name);
        }
    }
    None
}

fn method_name(method: Method) -> &'static str {
    match method {
        Method::Greedy => "greedy",
        Method::Local => "local",
        Method::Alns => "alns",
        Method::Exact => "exact",
    }
}

fn contract_leg(instance: &Instance, leg: &LegEval) -> Leg {
    Leg {
        mode: instance.modes[leg.mode].id.clone(),
        minutes: leg.minutes,
        km: leg.km,
        long: instance.is_long_walk(leg.mode, leg.minutes),
    }
}

fn build_plan(instance: &Instance, eval: &Eval, money_unit_vnd: u64) -> Plan {
    let days = eval
        .days
        .iter()
        .enumerate()
        .map(|(index, day)| PlanDay {
            day: index as u32 + 1,
            start_base: instance.places[day.start_base].id.clone(),
            end_base: instance.places[day.end_base].id.clone(),
            visits: day
                .visits
                .iter()
                .zip(&day.legs)
                .map(|(visit, leg)| Visit {
                    place_id: instance.places[visit.place].id.clone(),
                    offset: visit.start - instance.config.day_start_abs[index],
                    arrive: visit.arrive,
                    start: visit.start,
                    depart: visit.depart,
                    travel: contract_leg(instance, leg),
                })
                .collect(),
            return_travel: day
                .legs
                .last()
                .map(|leg| contract_leg(instance, leg))
                .unwrap_or_default(),
        })
        .collect();
    Plan {
        days,
        objective: Objective {
            l1: eval.l1,
            l2: eval.l2,
            mu: eval.mu,
            nu: eval.nu,
            money: eval.money,
            travel_minutes: eval.travel_minutes,
            money_unit_vnd,
        },
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn certify_output_drops_only_rejected_plans_and_errors_when_none_left() {
        let text = include_str!("../../benchmarks/instances/small/small_n6_d1_p2_s1.json");
        let mut instance: serde_json::Value = serde_json::from_str(text).unwrap();
        instance["config"]["k_alternatives"] = serde_json::json!(2);
        // A short day leaves places out, so two different plans exist.
        instance["config"]["day_budget"] = serde_json::json!([200.0]);
        let mut config = crate::config::Config::default().solver;
        config.method = Method::Greedy;
        config.time_limit_s = 5.0;
        let two = solve(&instance, &config).unwrap();
        assert_eq!(two.plans.len(), 2, "the trip has two different plans");
        let checked = certify_output(&instance, two.clone(), Some(0.0));
        assert_eq!(
            checked.plans.len(),
            2,
            "status={:?} reason={:?}",
            checked.status,
            checked.reason
        );
        let mut one_bad = two.clone();
        one_bad.plans[0].objective.l1 += 1.0;
        let kept = certify_output(&instance, one_bad, Some(0.0));
        assert_eq!(kept.status, OutputStatus::Feasible);
        assert_eq!(kept.plans.len(), 1);
        assert_eq!(kept.found, 1);
        assert_eq!(kept.requested, 2);
        assert!(!kept.diversity_satisfied);
        let mut all_bad = two;
        all_bad.plans[0].objective.l1 += 1.0;
        all_bad.plans[1].objective.l1 += 1.0;
        let failed = certify_output(&instance, all_bad, Some(0.0));
        assert_eq!(failed.status, OutputStatus::Error);
        assert!(failed.plans.is_empty());
        assert!(failed.reason.is_some());
    }

    #[test]
    fn accept_candidate_replaces_only_with_a_better_diverse_plan() {
        let mut plans = Vec::new();
        let plan = |l1: f64, place: &str| Plan {
            days: vec![PlanDay {
                day: 1,
                start_base: "base".into(),
                end_base: "base".into(),
                return_travel: Leg::default(),
                visits: vec![Visit {
                    place_id: place.into(),
                    offset: 0.0,
                    arrive: 0.0,
                    start: 0.0,
                    depart: 60.0,
                    travel: Leg::default(),
                }],
            }],
            objective: Objective {
                l1,
                l2: 10.0,
                mu: 0.0,
                nu: 0.0,
                money: 0.0,
                travel_minutes: 0.0,
                money_unit_vnd: 1000,
            },
        };
        assert!(accept_candidate(&mut plans, plan(0.5, "a"), 1, 0.0));
        assert!(!accept_candidate(&mut plans, plan(0.4, "b"), 1, 0.0));
        assert_eq!(plans[0].objective.l1, 0.5);
        assert!(accept_candidate(&mut plans, plan(0.6, "a"), 1, 0.5));
        assert_eq!(plans[0].objective.l1, 0.6);
        assert!(accept_candidate(&mut plans, plan(0.3, "c"), 2, 0.5));
        assert_eq!(plans.len(), 2);
        assert!(!accept_candidate(&mut plans, plan(0.2, "d"), 2, 0.5));
        assert!(accept_candidate(&mut plans, plan(0.8, "d"), 2, 0.5));
        assert_eq!(plans.len(), 2);
        assert!(
            plans
                .iter()
                .any(|plan| plan.days[0].visits[0].place_id == "d")
        );
    }

    #[test]
    fn certify_output_does_not_drop_a_good_plan_for_an_f9_pair_with_a_bad_one() {
        let text = include_str!("../../benchmarks/instances/small/small_n6_d1_p2_s1.json");
        let mut instance: serde_json::Value = serde_json::from_str(text).unwrap();
        instance["config"]["k_alternatives"] = serde_json::json!(2);
        instance["config"]["min_diversity"] = serde_json::json!(0.5);
        let mut config = crate::config::Config::default().solver;
        config.method = Method::Greedy;
        config.time_limit_s = 5.0;
        let output = solve(&instance, &config).unwrap();
        let mut two = output.clone();
        while two.plans.len() < 2 {
            let copy = two.plans[0].clone();
            two.plans.push(copy);
        }
        two.plans.truncate(2);
        two.requested = 2;
        two.found = 2;
        two.diversity_satisfied = true;
        let good_l1 = two.plans[1].objective.l1;
        two.plans[0].objective.l1 += 1.0;
        let kept = certify_output(&instance, two, Some(0.5));
        assert_eq!(kept.status, OutputStatus::Feasible);
        assert_eq!(kept.plans.len(), 1);
        assert_eq!(kept.plans[0].objective.l1, good_l1);
    }

    #[test]
    fn a_better_similar_candidate_replaces_the_plan_it_resembles() {
        let make = |l1: f64, places: &[&str]| Plan {
            days: vec![PlanDay {
                day: 1,
                start_base: "base".into(),
                end_base: "base".into(),
                return_travel: Leg::default(),
                visits: places
                    .iter()
                    .map(|id| Visit {
                        place_id: (*id).into(),
                        offset: 0.0,
                        arrive: 0.0,
                        start: 0.0,
                        depart: 60.0,
                        travel: Leg::default(),
                    })
                    .collect(),
            }],
            objective: Objective {
                l1,
                l2: 10.0,
                mu: 0.0,
                nu: 0.0,
                money: 0.0,
                travel_minutes: 0.0,
                money_unit_vnd: 1000,
            },
        };
        // Candidate beats both, but keeping the best (a) breaks F9 against it; the
        // resembled plan (a) must be replaced, not thrown away.
        let a = make(0.9, &["a", "b"]);
        let b = make(0.5, &["c", "d"]);
        let candidate = make(1.0, &["a", "b", "c"]);
        let mut plans = vec![a, b];
        assert!(accept_candidate(&mut plans, candidate, 2, 0.5));
        assert_eq!(plans.len(), 2);
        assert!(plans.iter().any(|p| (p.objective.l1 - 1.0).abs() < 1e-9));
        assert!(plans.iter().any(|p| (p.objective.l1 - 0.5).abs() < 1e-9));
    }

    #[test]
    fn a_better_candidate_replaces_the_worst_plan_when_diversity_allows() {
        let make = |l1: f64, places: &[&str]| Plan {
            days: vec![PlanDay {
                day: 1,
                start_base: "base".into(),
                end_base: "base".into(),
                return_travel: Leg::default(),
                visits: places
                    .iter()
                    .map(|id| Visit {
                        place_id: (*id).into(),
                        offset: 0.0,
                        arrive: 0.0,
                        start: 0.0,
                        depart: 60.0,
                        travel: Leg::default(),
                    })
                    .collect(),
            }],
            objective: Objective {
                l1,
                l2: 10.0,
                mu: 0.0,
                nu: 0.0,
                money: 0.0,
                travel_minutes: 0.0,
                money_unit_vnd: 1000,
            },
        };
        let better = make(0.9, &["a", "b"]);
        let worst = make(0.5, &["c", "d"]);
        let candidate = make(1.0, &["a", "e"]);
        let mut plans = vec![better, worst];
        assert!(accept_candidate(&mut plans, candidate, 2, 0.05));
        let l1s: Vec<f64> = plans.iter().map(|p| p.objective.l1).collect();
        assert!(
            l1s.contains(&1.0) && l1s.contains(&0.9),
            "worst kept: {l1s:?}"
        );
    }

    #[test]
    fn a_better_overall_plan_is_accepted_before_the_diverse_one() {
        let make = |l1: f64, places: &[&str]| Plan {
            days: vec![PlanDay {
                day: 1,
                start_base: "base".into(),
                end_base: "base".into(),
                return_travel: Leg::default(),
                visits: places
                    .iter()
                    .map(|id| Visit {
                        place_id: (*id).into(),
                        offset: 0.0,
                        arrive: 0.0,
                        start: 0.0,
                        depart: 60.0,
                        travel: Leg::default(),
                    })
                    .collect(),
            }],
            objective: Objective {
                l1,
                l2: 10.0,
                mu: 0.0,
                nu: 0.0,
                money: 0.0,
                travel_minutes: 0.0,
                money_unit_vnd: 1000,
            },
        };
        let b1 = make(0.9, &["a", "b", "c", "d"]);
        let b2 = make(1.0, &["a", "b", "c", "e"]);
        let diverse = make(0.5, &["a", "b", "e", "f"]);
        let mut plans = vec![b1];
        assert!(accept_attempt(&mut plans, Some(diverse), Some(b2), 2, 0.5));
        assert_eq!(plans.len(), 1);
        assert!(
            (plans[0].objective.l1 - 1.0).abs() < 1e-9,
            "the better overall plan must win: {:?}",
            plans.iter().map(|p| p.objective.l1).collect::<Vec<_>>()
        );
    }

    #[test]
    fn a_better_candidate_than_every_kept_plan_replaces_all_it_conflicts_with() {
        let make = |l1: f64, places: &[&str]| Plan {
            days: vec![PlanDay {
                day: 1,
                start_base: "base".into(),
                end_base: "base".into(),
                return_travel: Leg::default(),
                visits: places
                    .iter()
                    .map(|id| Visit {
                        place_id: (*id).into(),
                        offset: 0.0,
                        arrive: 0.0,
                        start: 0.0,
                        depart: 60.0,
                        travel: Leg::default(),
                    })
                    .collect(),
            }],
            objective: Objective {
                l1,
                l2: 10.0,
                mu: 0.0,
                nu: 0.0,
                money: 0.0,
                travel_minutes: 0.0,
                money_unit_vnd: 1000,
            },
        };
        let a = make(0.9, &["a", "b", "c", "d"]);
        let b = make(0.8, &["a", "b", "e", "f"]);
        let distant = make(0.7, &["g", "h", "i", "j"]);
        let candidate = make(1.0, &["a", "b", "c", "e"]);
        let mut plans = vec![a, b, distant];
        assert!(accept_candidate(&mut plans, candidate.clone(), 3, 0.5));
        assert_eq!(plans.len(), 2, "the two conflicts are replaced by one plan");
        assert!(
            plans
                .iter()
                .any(|plan| (plan.objective.l1 - 1.0).abs() < 1e-9)
        );
        assert!(
            plans
                .iter()
                .any(|plan| (plan.objective.l1 - 0.7).abs() < 1e-9)
        );
        assert!(diversity::pairwise_ok(&plans, 0.5));
        assert!(
            !accept_candidate(&mut plans, candidate, 3, 0.5),
            "the same best plan is not an improvement twice"
        );
        assert_eq!(plans.len(), 2);
    }

    #[test]
    fn only_the_first_no_plan_attempt_shares_the_remaining_time() {
        assert!((attempt_slice_s(0, 3, 6.0) - 2.0).abs() < 1e-9);
        assert!((attempt_slice_s(1, 3, 5.0) - 5.0).abs() < 1e-9);
        assert!((attempt_slice_s(2, 3, 1.5) - 1.5).abs() < 1e-9);
        assert!((attempt_slice_s(0, 1, 6.0) - 6.0).abs() < 1e-9);
    }
}
