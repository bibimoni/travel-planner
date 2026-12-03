//! One job: parse the instance, solve, check the plan independently, emit the contract.

use std::time::Instant;

use crate::check;
use crate::config::{Method, Solver as SolverConfig};
use crate::contract::{Metadata, Objective, Output, OutputStatus, Plan, PlanDay, Visit};
use crate::solver::eval::Eval;
use crate::solver::model::Instance;
use crate::solver::search;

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

    let time_limit = Some(config.time_limit_s);
    let (_, _, eval) = match config.method {
        Method::Greedy => search::greedy_solve(&instance, config.seed),
        Method::Alns => search::alns_solve(&instance, config.seed, None, time_limit, false),
    };
    let metadata = Metadata {
        method: format!("{}-rust", method_name(config.method)),
        seed: config.seed,
        wall_time_s: started.elapsed().as_secs_f64(),
        feasibility_checked: true,
    };
    if !eval.feasible {
        return Ok(Output::no_feasible_plan(
            "the solver found no plan meeting every constraint of the nhóm's preferences",
            metadata,
        ));
    }

    let plan = build_plan(&instance, &eval, config.money_unit_vnd);
    if let Err(mut violations) = check::check(instance_json, &plan) {
        // The evaluator and the check disagree: refuse the plan (never ship unverified),
        // and keep the first violations as the reason.
        let first = violations
            .drain(..violations.len().min(3))
            .map(|violation| format!("{} {}", violation.constraint, violation.detail))
            .collect::<Vec<_>>()
            .join("; ");
        return Ok(Output::no_feasible_plan(
            format!("feasibility check rejected the solver's plan: {first}"),
            metadata,
        ));
    }
    Ok(Output {
        schema: "harmotrek-solve-output/1".into(),
        plan_id: String::new(),
        status: OutputStatus::Feasible,
        reason: None,
        plans: vec![plan],
        metadata,
    })
}

fn method_name(method: Method) -> &'static str {
    match method {
        Method::Greedy => "greedy",
        Method::Alns => "alns",
    }
}

fn build_plan(instance: &Instance, eval: &Eval, money_unit_vnd: u64) -> Plan {
    let days = eval
        .days
        .iter()
        .enumerate()
        .map(|(index, day)| {
            PlanDay {
                day: index as u32 + 1,
                start_base: instance.places[day.start_base].id.clone(),
                end_base: instance.places[day.end_base].id.clone(),
                visits: day
                    .visits
                    .iter()
                    .map(|visit| Visit {
                        place_id: instance.places[visit.place].id.clone(),
                        offset: visit.start,
                        arrive: visit.arrive,
                        start: visit.start,
                        depart: visit.depart,
                    })
                    .collect(),
            }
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
