//! The independent checker must accept every plan the solver accepts and reject a broken
//! plan under each rule (F1-F9, OBJ, SCHEMA).

use serde_json::{json, Value};

use harmotrek_worker::checker;
use harmotrek_worker::config::{Method, Solver};
use harmotrek_worker::solve;

fn solver(method: Method) -> Solver {
    Solver {
        method,
        seed: 1,
        k: 1,
        min_diversity: 0.0,
        diversity_max_attempts: 8,
        diversity_top_jitter: 3,
        mandatory_max_nodes: 2000,
        time_limit_s: 5.0,
        max_days: 7,
        money_unit_vnd: 1000,
    }
}

fn baseline() -> (Value, Value) {
    let instance: Value =
        serde_json::from_str(include_str!("../../benchmarks/instances/small/small_n6_d1_p2_s1.json"))
            .unwrap();
    let output = solve::solve(&instance, &solver(Method::Greedy)).unwrap();
    (instance, serde_json::to_value(output).unwrap())
}

fn violations(instance: &Value, output: &Value) -> Vec<checker::Violation> {
    checker::check_output(instance, output)
}

fn has(vs: &[checker::Violation], rule: &str) -> bool {
    vs.iter().any(|v| v.constraint == rule)
}

fn first_visit_place(output: &Value) -> String {
    output["plans"][0]["days"][0]["visits"][0]["place_id"]
        .as_str()
        .unwrap()
        .to_string()
}

#[test]
fn checker_accepts_a_real_solver_plan() {
    let (instance, output) = baseline();
    assert!(violations(&instance, &output).is_empty());
}

#[test]
fn checker_rejects_schema_and_non_feasible_inconsistencies() {
    let (instance, mut output) = baseline();
    output["schema"] = json!("spip-output/1");
    assert!(has(&violations(&instance, &output), "SCHEMA"));

    let (instance, mut output) = baseline();
    output["plans"] = json!([]);
    assert!(has(&violations(&instance, &output), "SCHEMA"));
}

#[test]
fn checker_rejects_f1_update_visit_once_and_known_places() {
    let (instance, mut output) = baseline();
    let first = output["plans"][0]["days"][0]["visits"][0].clone();
    output["plans"][0]["days"][0]["visits"]
        .as_array_mut()
        .unwrap()
        .push(first);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F1"), "{vs:?}");
}

#[test]
fn checker_rejects_f2_base_chain() {
    let (instance, mut output) = baseline();
    output["plans"][0]["days"][0]["start_base"] = json!("not-a-base");
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F2"), "{vs:?}");
}

#[test]
fn checker_rejects_f3_timing_windows_and_departures() {
    let (instance, mut output) = baseline();
    output["plans"][0]["days"][0]["visits"][0]["depart"] =
        json!(output["plans"][0]["days"][0]["visits"][0]["depart"].as_f64().unwrap() + 1.0);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F3"), "{vs:?}");

    let (instance, mut output) = baseline();
    output["plans"][0]["days"][0]["visits"][0]["arrive"] = json!(0.0);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F3"), "{vs:?}");
}

#[test]
fn checker_rejects_f4_day_horizon() {
    let (instance, mut output) = baseline();
    let last = output["plans"][0]["days"][0]["visits"]
        .as_array_mut()
        .unwrap()
        .last_mut()
        .unwrap();
    last["start"] = json!(last["start"].as_f64().unwrap() + 3000.0);
    last["depart"] = json!(last["depart"].as_f64().unwrap() + 3000.0);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F4"), "{vs:?}");
}

#[test]
fn checker_rejects_f5_budget() {
    let (mut instance, output) = baseline();
    instance["config"]["money_budget"] = json!(0.0);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F5"), "{vs:?}");
}

#[test]
fn checker_rejects_f6_capacity_and_accessibility() {
    let (mut instance, output) = baseline();
    let visited = first_visit_place(&output);
    for place in instance["places"].as_array_mut().unwrap() {
        if place["id"] == visited {
            place["capacity"] = json!(0.0);
        }
    }
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F6"), "{vs:?}");
}

#[test]
fn checker_rejects_f7_fatigue_limit() {
    let (mut instance, output) = baseline();
    let member = instance["party"]["members"][0]["id"].as_str().unwrap().to_string();
    instance["party"]["fatigue_limit"] = json!({member: 0.0});
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F7"), "{vs:?}");
}

#[test]
fn checker_rejects_f8_mandatory_and_incompatible() {
    let (mut instance, output) = baseline();
    let visited = first_visit_place(&output);
    for place in instance["places"].as_array_mut().unwrap() {
        if place["kind"] == "poi" && place["id"] != visited {
            place["incompatible_with"] = json!([visited.clone()]);
            break;
        }
    }
    // find another visited stop so the incompatible pair is jointly visited
    let visits = output["plans"][0]["days"][0]["visits"].as_array().unwrap();
    let second = visits[1]["place_id"].as_str().unwrap().to_string();
    for place in instance["places"].as_array_mut().unwrap() {
        if place["id"] == visited {
            place["incompatible_with"] = json!([second.clone()]);
        }
    }
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F8"), "{vs:?}");
}

#[test]
fn checker_rejects_f9_diversity() {
    let (mut instance, output) = baseline();
    instance["config"]["min_diversity"] = json!(0.5);
    let mut output = output.clone();
    let second = output["plans"][0].clone();
    output["plans"].as_array_mut().unwrap().push(second);
    output["requested"] = json!(2);
    output["found"] = json!(2);
    output["diversity_satisfied"] = json!(true);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F9"), "{vs:?}");
}

#[test]
fn checker_rejects_obj_integrity() {
    let (instance, mut output) = baseline();
    output["plans"][0]["objective"]["L1"] = json!(output["plans"][0]["objective"]["L1"].as_f64().unwrap() + 1.0);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "OBJ"), "{vs:?}");
}
