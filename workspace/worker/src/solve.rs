//! One job: parse the instance, solve it, emit the contract.

use std::hash::{Hash, Hasher};
use std::time::{Duration, Instant};

use crate::checker;
use crate::config::{Method, Solver as SolverConfig};
use crate::contract::{
    InfeasibleConstraint, Metadata, Objective, Output, OutputStatus, Plan, PlanDay, Relaxation,
    Visit,
};
use crate::diversity;
use crate::solver::eval::Eval;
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
    let instance = Instance::load_json(&text)?;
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
    let min_diversity = instance
        .config
        .min_diversity
        .unwrap_or(config.min_diversity);
    if !min_diversity.is_finite() || !(0.0..=1.0).contains(&min_diversity) {
        return Err("instance config.min_diversity must be between 0 and 1".into());
    }

    let alns_iterations = config
        .iterations_per_poi_day
        .saturating_mul(instance.poi_indices().len().max(1))
        .saturating_mul(instance.config.days.max(1))
        .clamp(config.min_iterations, config.max_iterations);
    let mut plans = Vec::with_capacity(requested);
    let mut exact_complete: Option<bool> = None;
    let mut last_iterations: Option<usize> = None;
    'alternatives: for alternative in 0..requested {
        let attempts = if requested == 1 {
            1
        } else {
            config.diversity_max_attempts
        };
        for attempt in 0..attempts {
            let alternatives_left = requested - plans.len();
            let attempts_left = attempts - attempt;
            let remaining = (config.time_limit_s - started.elapsed().as_secs_f64())
                / alternatives_left as f64
                / attempts_left as f64;
            if remaining <= 0.0 {
                if plans.is_empty() {
                    return verify_output(
                        instance_json,
                        no_plan_output(
                            &instance,
                            config,
                            started,
                            requested,
                            &format!(
                                "solver time limit of {}s elapsed before a feasible plan was found",
                                config.time_limit_s
                            ),
                            false,
                        ),
                        None,
                    );
                }
                break;
            }
            let seed = if alternative == 0 && attempt == 0 {
                config.seed
            } else {
                derive_seed(config.seed, alternative, attempt, config.method)
            };
            let jitter = if alternative == 0 && attempt == 0 {
                0
            } else {
                config.diversity_top_jitter
            };
            let deadline = Some(Instant::now() + Duration::from_secs_f64(remaining.max(0.0)));
            let (_, _, eval, timed_out, iterations) = match config.method {
                Method::Greedy => {
                    let (routes, bases, eval, timed_out) = search::greedy_solve_with_jitter(
                        &instance,
                        seed,
                        jitter,
                        config.mandatory_max_nodes,
                        deadline,
                    );
                    (routes, bases, eval, timed_out, None)
                }
                Method::Local => {
                    let (routes, bases, eval, timed_out) = localsearch::local_search_solve(
                        &instance,
                        seed,
                        200,
                        jitter,
                        Some(remaining),
                        config.mandatory_max_nodes,
                    );
                    (routes, bases, eval, timed_out, None)
                }
                Method::Alns => {
                    let (routes, bases, eval, timed_out, done) = search::alns_solve_with_jitter(
                        &instance,
                        seed,
                        alns_iterations,
                        Some(remaining),
                        false,
                        jitter,
                        config.mandatory_max_nodes,
                    );
                    (routes, bases, eval, timed_out, Some(done))
                }
                Method::Exact => {
                    let (routes, bases, eval, stats) =
                        exact::exact_solve(&instance, Some(remaining), None);
                    exact_complete = Some(stats.complete);
                    match (routes, bases, eval) {
                        (Some(routes), Some(bases), Some(eval)) => {
                            (routes, bases, eval, !stats.complete, None)
                        }
                        _ => {
                            let metadata = Metadata {
                                method: format!("{}-rust", method_name(config.method)),
                                seed: config.seed,
                                wall_time_s: started.elapsed().as_secs_f64(),
                                complete: Some(stats.complete),
                                iterations: None,
                            };
                            if stats.complete {
                                let mut output = no_plan_output(
                                    &instance,
                                    config,
                                    started,
                                    requested,
                                    "the exact solver proved no feasible plan exists",
                                    true,
                                );
                                output.metadata = metadata;
                                return verify_output(instance_json, output, None);
                            }
                            let mut output = no_plan_output(
                                &instance,
                                config,
                                started,
                                requested,
                                "the exact solver stopped before finding or ruling out a plan",
                                false,
                            );
                            output.metadata = metadata;
                            return verify_output(instance_json, output, None);
                        }
                    }
                }
            };
            last_iterations = iterations;
            if timed_out && !eval.feasible {
                if plans.is_empty() {
                    return verify_output(
                        instance_json,
                        no_plan_output(
                            &instance,
                            config,
                            started,
                            requested,
                            "the solver did not find a feasible plan within its time budget",
                            false,
                        ),
                        None,
                    );
                }
                break;
            }
            if !eval.feasible {
                if plans.is_empty() {
                    return verify_output(
                        instance_json,
                        no_plan_output(
                            &instance,
                            config,
                            started,
                            requested,
                            "the solver found no plan meeting every constraint of the nhóm's preferences",
                            false,
                        ),
                        None,
                    );
                }
                break;
            }

            // A candidate becomes an alternative only when it clears F9 against every earlier plan.
            let plan = build_plan(&instance, &eval, config.money_unit_vnd);
            let mut candidates = plans.clone();
            candidates.push(plan.clone());
            if diversity::pairwise_ok(&candidates, min_diversity) {
                plans.push(plan);
                continue 'alternatives;
            }
        }
        break;
    }

    let found = plans.len();
    verify_output(
        instance_json,
        Output {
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
            },
        },
        Some(min_diversity),
    )
}

/// Every emitted output must pass the independent checker; a rejected one is logged and
/// never returned to the worker for sending.
fn verify_output(
    instance_json: &serde_json::Value,
    output: Output,
    min_diversity: Option<f64>,
) -> Result<Output, String> {
    let value = serde_json::to_value(&output).map_err(|e| format!("encode output: {e}"))?;
    let violations = checker::check_output_with_floor(instance_json, &value, min_diversity);
    if !violations.is_empty() {
        return Err(format!(
            "independent checker rejected solver output: {} violation(s): {violations:?}",
            violations.len()
        ));
    }
    Ok(output)
}

fn no_plan_output(
    instance: &Instance,
    config: &SolverConfig,
    started: Instant,
    requested: usize,
    reason: &str,
    complete: bool,
) -> Output {
    let proven = complete || statically_infeasible(instance);
    let metadata = Metadata {
        method: format!("{}-rust", method_name(config.method)),
        seed: config.seed,
        wall_time_s: started.elapsed().as_secs_f64(),
        complete: if complete { Some(true) } else { None },
        iterations: None,
    };
    let mut output = if proven {
        Output::no_feasible_plan(reason, metadata)
    } else {
        Output::not_found_in_time(reason, metadata)
    };
    output.requested = requested;
    let diagnosis = diagnose(instance, config);
    if proven && diagnosis.constraint == InfeasibleConstraint::MaxLegMinutes {
        output.reason = Some("nới giới hạn quãng di chuyển".into());
    }
    output.constraint = Some(diagnosis.constraint);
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

fn derive_seed(master: u64, alternative: usize, attempt: usize, method: Method) -> u64 {
    let mut hasher = std::collections::hash_map::DefaultHasher::new();
    master.hash(&mut hasher);
    alternative.hash(&mut hasher);
    attempt.hash(&mut hasher);
    method_name(method).hash(&mut hasher);
    hasher.finish()
}

struct Diagnosis {
    constraint: InfeasibleConstraint,
    relax: Vec<Relaxation>,
}

// Each suggestion is accepted only when the same evaluator finds a feasible relaxed plan.
fn diagnose(instance: &Instance, config: &SolverConfig) -> Diagnosis {
    let deadline = Instant::now() + Duration::from_secs_f64(config.diagnosis_time_limit_s);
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
    let mut relaxed = instance.clone();
    relaxed.config.money_budget = f64::INFINITY;
    let (mut routes, bases, eval, timed_out) = search::greedy_solve_with_jitter(
        &relaxed,
        config.seed,
        0,
        config.mandatory_max_nodes,
        Some(deadline),
    );
    if timed_out || !eval.feasible {
        return None;
    }
    // Do not charge optional stops to the budget needed by the mandatory request.
    for route in &mut routes {
        route.retain(|&index| relaxed.places[index].mandatory);
    }
    let mandatory = Searcher::new(&relaxed).evaluate(&relaxed, &routes, &bases);
    if !mandatory.feasible || mandatory.money <= instance.config.money_budget + EPS {
        return None;
    }
    Some((mandatory.money * config.money_unit_vnd as f64).ceil() as i64)
}

fn days_relaxation(instance: &Instance, config: &SolverConfig, deadline: Instant) -> Option<i64> {
    for days in instance.config.days + 1..=config.max_days {
        if Instant::now() >= deadline {
            return None;
        }
        let mut relaxed = instance.clone();
        extend_to_days(&mut relaxed, days);
        let (_, _, eval, timed_out) = search::greedy_solve_with_jitter(
            &relaxed,
            config.seed,
            0,
            config.mandatory_max_nodes,
            Some(deadline),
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
    let mut relaxed = instance.clone();
    relaxed.max_leg_minutes = None;
    let (_, _, eval, timed_out) = search::greedy_solve_with_jitter(
        &relaxed,
        config.seed,
        0,
        config.mandatory_max_nodes,
        Some(deadline),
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
        let (_, _, eval, timed_out) = search::greedy_solve_with_jitter(
            &relaxed,
            config.seed,
            0,
            config.mandatory_max_nodes,
            Some(deadline),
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
                .map(|visit| Visit {
                    place_id: instance.places[visit.place].id.clone(),
                    offset: visit.start - instance.config.day_start_abs[index],
                    arrive: visit.arrive,
                    start: visit.start,
                    depart: visit.depart,
                })
                .collect(),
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
    fn verify_output_accepts_a_real_plan_and_rejects_a_tampered_one() {
        let text = include_str!("../../benchmarks/instances/small/small_n6_d1_p2_s1.json");
        let instance: serde_json::Value = serde_json::from_str(text).unwrap();
        let mut config = crate::config::Config::default().solver;
        config.method = Method::Greedy;
        config.time_limit_s = 5.0;
        let output = solve(&instance, &config).unwrap();
        assert!(verify_output(&instance, output.clone(), None).is_ok());
        let mut bad = output;
        bad.plans[0].objective.l1 += 1.0;
        assert!(verify_output(&instance, bad, None).is_err());
    }
}
