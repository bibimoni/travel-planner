//! Solver tests on the shipped Hoàn Kiếm seed: the plan must be feasible by the
//! independent check and by the reference checker from the research branch.

use std::time::Instant;

use harmotrek_worker::check;
use harmotrek_worker::config::{Method, Solver};
use harmotrek_worker::contract::OutputStatus;
use harmotrek_worker::solve;

fn seed_instance() -> serde_json::Value {
    let text = include_str!("data/pilot_hoankiem_n60_d2_p4.json");
    serde_json::from_str(text).expect("the seed instance parses")
}

fn solver(method: Method, time_limit_s: f64) -> Solver {
    Solver { method, seed: 1, k: 1, min_diversity: 0.0, time_limit_s, max_days: 7, money_unit_vnd: 1000 }
}

#[test]
fn seed_instance_solves_feasibly_within_the_time_limit() {
    let instance = seed_instance();
    let config = solver(Method::Alns, 10.0);
    let started = Instant::now();
    let output = solve::solve(&instance, &config).expect("the seed instance is solvable");

    assert_eq!(output.status, OutputStatus::Feasible, "reason: {:?}", output.reason);
    assert_eq!(output.plans.len(), 1);
    assert_eq!(output.plans[0].days.len(), 2, "the seed instance is a two-day trip");
    assert!(started.elapsed().as_secs_f64() < config.time_limit_s + 2.0, "time limit respected");
    assert!(output.plans[0].days.iter().any(|day| !day.visits.is_empty()));

    let derived = check::check(&instance, &output.plans[0]).expect("the emitted plan passes the check");
    let objective = &output.plans[0].objective;
    assert!((derived.money - objective.money).abs() < 1e-6);
    assert!((derived.travel_minutes - objective.travel_minutes).abs() < 1e-6);
    assert!((derived.l1 - objective.l1).abs() < 1e-6);
}

#[test]
fn greedy_also_solves_the_seed_instance() {
    let output = solve::solve(&seed_instance(), &solver(Method::Greedy, 10.0)).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible, "reason: {:?}", output.reason);
}

#[test]
fn an_unsolvable_instance_reports_no_feasible_plan_with_a_reason() {
    // Marking every place mandatory while the bare one-day horizon is too short to
    // reach any of them makes F8 unsatisfiable.
    let mut instance = seed_instance();
    instance["config"]["day_budget"] = serde_json::json!([60, 60]);
    for place in instance["places"].as_array_mut().unwrap() {
        if place["kind"] == "poi" {
            place["mandatory"] = serde_json::json!(true);
        }
    }
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::NoFeasiblePlan);
    assert!(output.reason.is_some());
    assert!(output.plans.is_empty());
}

#[test]
fn too_many_days_for_the_config_is_a_job_error_not_a_plan() {
    let mut instance = seed_instance();
    instance["config"]["days"] = serde_json::json!(9);
    let error = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap_err();
    assert!(error.contains("solver.max_days"), "{error}");
}

#[test]
fn a_tampered_plan_is_rejected_by_the_check() {
    let instance = seed_instance();
    let mut output = solve::solve(&instance, &solver(Method::Greedy, 10.0)).unwrap();
    let plan = &mut output.plans[0];
    let visited_day = plan
        .days
        .iter_mut()
        .find(|day| !day.visits.is_empty())
        .expect("the greedy plan visits at least one place");
    visited_day.visits[0].start -= 600.0; // before the day starts
    visited_day.visits[0].depart -= 600.0;
    let violations = check::check(&instance, plan).unwrap_err();
    assert!(violations.iter().any(|v| v.constraint == "F3"), "{violations:?}");
}

/// Writes the worker's own contract output so Gin's `service.SolveOutput` can be tested
/// against real bytes (`internal/service/solvecontract_test.go`).
#[test]
#[ignore = "writes /tmp/harmotrek-solve-output.json for the Go contract test"]
fn dump_seed_output() {
    let instance = seed_instance();
    let mut output = solve::solve(&instance, &solver(Method::Alns, 10.0)).unwrap();
    output.plan_id = "plan-dump".into();
    std::fs::write("/tmp/harmotrek-solve-output.json", serde_json::to_string_pretty(&output).unwrap())
        .unwrap();
}

/// Writes the plan as a `spip-output/1` document so the reference checker from the
/// research branch (`python3 -m spip.check`, SPEC_CORE §7) can audit the same plan.
#[test]
#[ignore = "writes /tmp/harmotrek-spip-output.json for the reference checker"]
fn dump_reference_output() {
    let instance = seed_instance();
    let output = solve::solve(&instance, &solver(Method::Alns, 10.0)).unwrap();
    let plan = &output.plans[0];
    let days: Vec<serde_json::Value> = plan
        .days
        .iter()
        .map(|day| {
            serde_json::json!({
                "day": day.day,
                "start_base": day.start_base,
                "end_base": day.end_base,
                "visits": day.visits.iter().map(|visit| serde_json::json!({
                    "place": visit.place_id,
                    "arrive": visit.arrive,
                    "start": visit.start,
                    "depart": visit.depart,
                })).collect::<Vec<_>>(),
            })
        })
        .collect();
    let document = serde_json::json!({
        "schema": "spip-output/1",
        "instance_id": instance["id"],
        "plans": [{ "schema": "spip-plan/1", "instance_id": instance["id"], "solver": "alns-rust", "seed": 1, "days": days }],
        "metadata": { "method": "alns", "seed": 1, "k": 1, "status": "ok", "diversity_satisfied": true },
    });
    std::fs::write("/tmp/harmotrek-spip-output.json", serde_json::to_string_pretty(&document).unwrap()).unwrap();
}
