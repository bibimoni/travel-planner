//! Solver tests on the shipped Hoàn Kiếm seed. Feasibility is the vendored evaluator's
//! verdict (`solver/eval.rs`), which is the worker's gate; `dump_reference_output` writes
//! the same plan for the research branch's Python checker when someone wants that audit.

use std::time::Instant;

use harmotrek_worker::config::{Method, Solver};
use harmotrek_worker::contract::OutputStatus;
use harmotrek_worker::{diversity, solve};

fn seed_instance() -> serde_json::Value {
    let text = include_str!("data/pilot_hoankiem_n60_d2_p4.json");
    serde_json::from_str(text).expect("the seed instance parses")
}

fn solver(method: Method, time_limit_s: f64) -> Solver {
    Solver {
        method,
        seed: 1,
        k: 1,
        min_diversity: 0.0,
        diversity_max_attempts: 8,
        diversity_top_jitter: 3,
        time_limit_s,
        max_days: 7,
        money_unit_vnd: 1000,
    }
}

#[test]
fn seed_instance_solves_feasibly_within_the_time_limit() {
    let instance = seed_instance();
    let config = solver(Method::Alns, 10.0);
    let started = Instant::now();
    let output = solve::solve(&instance, &config).expect("the seed instance is solvable");

    assert_eq!(
        output.status,
        OutputStatus::Feasible,
        "reason: {:?}",
        output.reason
    );
    assert_eq!(output.plans.len(), 1);
    assert_eq!(
        output.plans[0].days.len(),
        2,
        "the seed instance is a two-day trip"
    );
    assert!(
        started.elapsed().as_secs_f64() < config.time_limit_s + 2.0,
        "time limit respected"
    );
    assert!(
        output.plans[0]
            .days
            .iter()
            .any(|day| !day.visits.is_empty())
    );

    // The objective the evaluator reports is the objective the contract carries.
    let objective = &output.plans[0].objective;
    assert!(
        objective.money > 0.0,
        "the seed's fees and lodging cost money"
    );
    assert!(objective.travel_minutes >= 0.0);
    assert!((objective.l2 - (objective.money + objective.travel_minutes)).abs() < 1e-9);
    assert!(objective.l1 > 0.0);
}

#[test]
fn seed_instance_with_k_two_returns_two_diverse_plans() {
    let mut instance = seed_instance();
    instance["config"]["k_alternatives"] = serde_json::json!(2);
    instance["config"]["min_diversity"] = serde_json::json!(0.05);
    let output = solve::solve(&instance, &solver(Method::Alns, 10.0)).unwrap();

    assert_eq!(output.status, OutputStatus::Feasible);
    assert_eq!(output.requested, 2);
    assert_eq!(output.found, 2);
    assert!(output.diversity_satisfied);
    assert_eq!(output.plans.len(), 2);
    assert!(diversity::min_pairwise_distance(&output.plans) >= 0.05 - 1e-9);
}

#[test]
fn impossible_diversity_floor_returns_fewer_plans_with_shortfall_flag() {
    let mut instance = seed_instance();
    let mut kept_mandatory = false;
    for place in instance["places"].as_array_mut().unwrap() {
        if place["kind"] == "poi" {
            place["mandatory"] = serde_json::json!(!kept_mandatory);
            kept_mandatory = true;
        }
    }
    instance["places"].as_array_mut().unwrap().retain(|place| {
        place["kind"] == "base" || place["mandatory"] == true
    });
    instance["config"]["k_alternatives"] = serde_json::json!(2);
    instance["config"]["min_diversity"] = serde_json::json!(1.0);
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();

    assert_eq!(output.status, OutputStatus::Feasible);
    assert_eq!(output.requested, 2);
    assert_eq!(output.found, 1);
    assert_eq!(output.plans.len(), 1);
    assert!(!output.diversity_satisfied);
}

#[test]
fn greedy_also_solves_the_seed_instance() {
    let output = solve::solve(&seed_instance(), &solver(Method::Greedy, 10.0)).unwrap();
    assert_eq!(
        output.status,
        OutputStatus::Feasible,
        "reason: {:?}",
        output.reason
    );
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

/// The evaluator, not the model and not a second replay, decides: when every place must
/// be visited but the days are too short to reach any of them, no plan is emitted.
#[test]
fn an_infeasible_instance_emits_no_plan() {
    let mut instance = seed_instance();
    instance["config"]["day_budget"] = serde_json::json!([30, 30]);
    for place in instance["places"].as_array_mut().unwrap() {
        if place["kind"] == "poi" {
            place["mandatory"] = serde_json::json!(true);
        }
    }
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::NoFeasiblePlan);
    assert!(output.plans.is_empty());
}

fn tiny_instance(day_budget: f64, mut places: Vec<serde_json::Value>) -> serde_json::Value {
    let mut all = vec![serde_json::json!({
        "id": "base", "name": "Base", "kind": "base", "lat": 0.0, "lon": 0.0,
        "duration": 0.0, "fee": 0.0, "fee_kind": "flat", "values": {"h1": 0.0},
    })];
    all.append(&mut places);
    serde_json::json!({
        "id": "tiny", "config": {
            "days": 1, "day_start_abs": [480.0], "day_budget": [day_budget],
            "money_budget": 1000.0, "lambda_day": 0.5, "lambda_member": 1.0,
            "cost_weight_money": 0.002, "cost_weight_time": 0.001, "travel_mode": "walk",
        },
        "party": {"members": [{"id": "h1", "weight": 1.0}], "normalizers": {"h1": 1.0}},
        "travel": {"modes": {"walk": {
            "speed_kmh": 4.5, "cost_per_km": 0.0, "cost_kind": "flat", "fatigue_per_min": 0.0,
        }}, "buckets": [[0.0, 1440.0, 1.0]]},
        "places": all, "start_base": "base", "end_base_fixed": "base",
        "lodging_cost": {"base": 100.0},
    })
}

fn tiny_place(id: &str, duration: f64, fee: f64) -> serde_json::Value {
    serde_json::json!({
        "id": id, "name": id, "kind": "poi", "lat": 0.0, "lon": 0.0,
        "duration": duration, "fee": fee, "fee_kind": "shared", "mandatory": true,
        "windows": {"1": [[480.0, 1200.0]]}, "values": {"h1": 1.0}, "fatigue": 0.0,
    })
}

#[test]
fn budget_infeasibility_reports_the_smallest_computed_budget_relaxation() {
    let mut instance = tiny_instance(720.0, vec![tiny_place("Costly visit", 60.0, 200.0)]);
    instance["config"]["money_budget"] = serde_json::json!(100.0);
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    let value = serde_json::to_value(&output).unwrap();
    assert_eq!(output.status, OutputStatus::NoFeasiblePlan);
    assert_eq!(value["constraint"], "budget");
    assert_eq!(
        value["relax"][0],
        serde_json::json!({"field": "budget_vnd", "to": 300000})
    );
}

#[test]
fn time_infeasibility_reports_the_smallest_computed_day_relaxation() {
    let instance = tiny_instance(
        120.0,
        vec![
            tiny_place("First", 90.0, 0.0),
            tiny_place("Second", 90.0, 0.0),
        ],
    );
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    let value = serde_json::to_value(&output).unwrap();
    assert_eq!(output.status, OutputStatus::NoFeasiblePlan);
    assert_eq!(value["constraint"], "time");
    assert_eq!(
        value["relax"][0],
        serde_json::json!({"field": "days", "to": 2})
    );
}

#[test]
fn an_impossible_must_visit_reports_the_single_place_to_drop() {
    let mut place = tiny_place("Closed visit", 60.0, 0.0);
    place["capacity"] = serde_json::json!(0.0);
    let instance = tiny_instance(720.0, vec![place]);
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    let value = serde_json::to_value(&output).unwrap();
    assert_eq!(output.status, OutputStatus::NoFeasiblePlan);
    assert_eq!(value["constraint"], "must_visit");
    assert_eq!(
        value["relax"][0],
        serde_json::json!({"field": "must_visit", "drop": "Closed visit"})
    );
}

#[test]
fn exhausting_the_solver_time_limit_is_an_error_not_infeasibility() {
    let mut place = tiny_place("Impossible", 60.0, 0.0);
    place["capacity"] = serde_json::json!(0.0);
    let instance = tiny_instance(720.0, vec![place]);
    let error = solve::solve(&instance, &solver(Method::Alns, 0.000001)).unwrap_err();
    assert!(error.contains("time limit"), "{error}");
}

/// Writes the worker's own contract output so Gin's `service.SolveOutput` can be tested
/// against real bytes (`internal/service/solvecontract_test.go`).
#[test]
#[ignore = "writes /tmp/harmotrek-solve-output.json for the Go contract test"]
fn dump_seed_output() {
    let instance = seed_instance();
    let mut output = solve::solve(&instance, &solver(Method::Alns, 10.0)).unwrap();
    output.plan_id = "plan-dump".into();
    std::fs::write(
        "/tmp/harmotrek-solve-output.json",
        serde_json::to_string_pretty(&output).unwrap(),
    )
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
    std::fs::write(
        "/tmp/harmotrek-spip-output.json",
        serde_json::to_string_pretty(&document).unwrap(),
    )
    .unwrap();
}
