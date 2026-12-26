//! The independent checker must accept every plan the solver accepts and reject a broken
//! plan under each rule (F1-F9, OBJ, SCHEMA).

use serde_json::{Value, json};

use harmotrek_worker::checker;
use harmotrek_worker::config::{Method, Solver};
use harmotrek_worker::solve;

fn solver(method: Method) -> Solver {
    Solver {
        method,
        seed: 1,
        k: 1,
        min_diversity: 0.0,
        diversity_top_jitter: 3,
        mandatory_max_nodes: 2000,
        min_iterations: 1500,
        max_iterations: 5000,
        iterations_per_poi_day: 40,
        local_iterations: 200,
        diagnosis_time_limit_s: 2.0,
        different_plan_time_limit_s: 1.0,
        long_walk_time_limit_s: 2.0,
        restarts_without_improvement: 5,
        time_limit_s: 5.0,
        max_days: 7,
        money_unit_vnd: 1000,
    }
}

fn baseline() -> (Value, Value) {
    let instance: Value = serde_json::from_str(include_str!(
        "../../benchmarks/instances/small/small_n6_d1_p2_s1.json"
    ))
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
    output["plans"][0]["days"][0]["visits"][0]["depart"] = json!(
        output["plans"][0]["days"][0]["visits"][0]["depart"]
            .as_f64()
            .unwrap()
            + 1.0
    );
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F3"), "{vs:?}");

    let (instance, mut output) = baseline();
    output["plans"][0]["days"][0]["visits"][0]["arrive"] = json!(0.0);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F3"), "{vs:?}");

    let (instance, mut output) = baseline();
    let offset = output["plans"][0]["days"][0]["visits"][0]["offset"]
        .as_f64()
        .unwrap();
    output["plans"][0]["days"][0]["visits"][0]["offset"] = json!(offset + 1.0);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F3"), "offset mismatch: {vs:?}");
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

    let (mut instance, output) = baseline();
    let member = instance["party"]["members"][0]["id"]
        .as_str()
        .unwrap()
        .to_string();
    for place in instance["places"].as_array_mut().unwrap() {
        if place["id"] == visited {
            place["accessible"] = json!({member.clone(): false});
        }
    }
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F6"), "{vs:?}");
}

#[test]
fn checker_rejects_f7_fatigue_limit() {
    let (mut instance, output) = baseline();
    let member = instance["party"]["members"][0]["id"]
        .as_str()
        .unwrap()
        .to_string();
    instance["party"]["fatigue_limit"] = json!({member: 0.0});
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F7"), "{vs:?}");
}

#[test]
fn checker_rejects_unknown_member_ids_in_party_maps() {
    let (mut instance, output) = baseline();
    instance["party"]["normalizers"] = json!({"ghost": 1.0});
    let vs = violations(&instance, &output);
    assert!(
        has(&vs, "SCHEMA"),
        "normalizers key must be a member id: {vs:?}"
    );

    let (mut instance, output) = baseline();
    instance["party"]["fatigue_limit"] = json!({"ghost": 60.0});
    let vs = violations(&instance, &output);
    assert!(
        has(&vs, "SCHEMA"),
        "fatigue_limit key must be a member id: {vs:?}"
    );

    for bad in [json!({"ghost": null}), json!({"ghost": "1.0"})] {
        let (mut instance, output) = baseline();
        instance["party"]["normalizers"] = bad.clone();
        let vs = violations(&instance, &output);
        assert!(
            has(&vs, "SCHEMA"),
            "unknown or non-numeric normalizer {bad} must fail: {vs:?}"
        );
    }
    let (mut instance, output) = baseline();
    let member = instance["party"]["members"][0]["id"]
        .as_str()
        .unwrap()
        .to_string();
    instance["party"]["normalizers"] = json!({member: "1.0"});
    let vs = violations(&instance, &output);
    assert!(
        has(&vs, "SCHEMA"),
        "a known member with a non-numeric normalizer must fail: {vs:?}"
    );
    let (mut instance, output) = baseline();
    instance["party"]["normalizers"] = json!([]);
    let vs = violations(&instance, &output);
    assert!(
        has(&vs, "SCHEMA"),
        "a non-object normalizers value must fail: {vs:?}"
    );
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

    let (mut instance, output) = baseline();
    let visited = first_visit_place(&output);
    for place in instance["places"].as_array_mut().unwrap() {
        if place["kind"] == "poi" && place["id"] != visited {
            place["mandatory"] = json!(true);
            break;
        }
    }
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F8"), "mandatory not visited: {vs:?}");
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

/// Two plans of the baseline trip; `edit` turns the copy into the second one.
fn f9_details(edit: impl FnOnce(&mut Value)) -> Vec<String> {
    let (instance, mut output) = baseline();
    let mut second = output["plans"][0].clone();
    edit(&mut second["days"]);
    output["plans"].as_array_mut().unwrap().push(second);
    output["requested"] = json!(2);
    output["found"] = json!(2);
    output["diversity_satisfied"] = json!(true);
    violations(&instance, &output)
        .into_iter()
        .filter(|v| v.constraint == "F9")
        .map(|v| v.detail)
        .collect()
}

#[test]
fn checker_compares_plans_by_the_places_they_visit() {
    // Only F9 is read here: the edited copies break other rules on purpose.
    let moved_to_day_two = f9_details(|days| {
        let mut next = days[0].clone();
        next["day"] = json!(2);
        days[0]["visits"] = json!([]);
        days.as_array_mut().unwrap().push(next);
    });
    assert_eq!(moved_to_day_two.len(), 1, "{moved_to_day_two:?}");
    let one_stop_less = f9_details(|days| {
        days[0]["visits"].as_array_mut().unwrap().pop();
    });
    assert_eq!(one_stop_less.len(), 1, "{one_stop_less:?}");
    let (instance, output) = baseline();
    let used: Vec<&str> = output["plans"][0]["days"][0]["visits"]
        .as_array()
        .unwrap()
        .iter()
        .map(|v| v["place_id"].as_str().unwrap())
        .collect();
    let unused = instance["places"]
        .as_array()
        .unwrap()
        .iter()
        .filter(|p| p["kind"] == "poi")
        .find(|p| !used.contains(&p["id"].as_str().unwrap()))
        .expect("the trip leaves a place out")["id"]
        .clone();
    let exchanged = f9_details(|days| days[0]["visits"][0]["place_id"] = unused);
    assert!(exchanged.is_empty(), "{exchanged:?}");
}

#[test]
fn checker_rejects_obj_integrity() {
    let (instance, mut output) = baseline();
    output["plans"][0]["objective"]["L1"] =
        json!(output["plans"][0]["objective"]["L1"].as_f64().unwrap() + 1.0);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "OBJ"), "{vs:?}");
}

#[test]
fn checker_rejects_uncertified_impossible_and_unknown_statuses() {
    let (instance, output) = baseline();

    let mut uncertified = output.clone();
    uncertified["status"] = json!("no_feasible_plan");
    uncertified["plans"] = json!([]);
    uncertified["found"] = json!(0);
    uncertified["diversity_satisfied"] = json!(false);
    assert!(has(&violations(&instance, &uncertified), "TRUST"));

    let mut unknown = output.clone();
    unknown["status"] = json!("definitely_not_a_status");
    unknown["plans"] = json!([]);
    assert!(has(&violations(&instance, &unknown), "SCHEMA"));

    let mut found_with_plans = output.clone();
    found_with_plans["status"] = json!("not_found_in_time");
    assert!(has(&violations(&instance, &found_with_plans), "SCHEMA"));

    let mut bad_plan = uncertified.clone();
    bad_plan["metadata"] = json!({"method": "exact-rust", "seed": 1, "complete": true});
    bad_plan["relax"] = json!([{"field": "budget_vnd"}]);
    assert!(has(&violations(&instance, &bad_plan), "SCHEMA"));
    bad_plan["relax"] = json!([]);
    bad_plan["constraint"] = json!("bogus");
    assert!(has(&violations(&instance, &bad_plan), "SCHEMA"));

    let mut static_instance = instance.clone();
    for place in static_instance["places"].as_array_mut().unwrap() {
        if place["kind"] == "poi" {
            place["mandatory"] = json!(true);
            place["capacity"] = json!(0.0);
            break;
        }
    }
    assert!(
        violations(&static_instance, &uncertified).is_empty(),
        "static proof certifies no_feasible_plan"
    );
}

#[test]
fn checker_rejects_missing_or_nonfinite_schedule_fields() {
    let (instance, mut output) = baseline();
    output["plans"][0]["days"][0]["visits"][0]
        .as_object_mut()
        .unwrap()
        .remove("arrive");
    let vs = violations(&instance, &output);
    assert!(has(&vs, "F3"), "{vs:?}");
}

#[test]
fn checker_pins_requested_count_to_the_instance() {
    let (mut instance, mut output) = baseline();
    instance["config"]["k_alternatives"] = json!(2);
    output["requested"] = json!(1);
    output["found"] = json!(1);
    output["diversity_satisfied"] = json!(true);
    let vs = violations(&instance, &output);
    assert!(has(&vs, "SCHEMA"), "{vs:?}");
}

#[test]
fn checker_accepts_greedy_plans_on_every_shipped_instance() {
    use std::fs;
    use std::path::Path;
    let root = Path::new(env!("CARGO_MANIFEST_DIR")).join("../benchmarks/instances");
    for sub in ["small", "pilot"] {
        let mut paths: Vec<_> = fs::read_dir(root.join(sub))
            .unwrap()
            .filter_map(|e| e.ok().map(|e| e.path()))
            .filter(|p| p.extension().and_then(|e| e.to_str()) == Some("json"))
            .collect();
        paths.sort();
        for path in paths {
            let instance: Value =
                serde_json::from_str(&fs::read_to_string(&path).unwrap()).unwrap();
            let output = solve::solve(&instance, &solver(Method::Greedy)).unwrap();
            assert_eq!(
                output.status,
                harmotrek_worker::contract::OutputStatus::Feasible,
                "{}",
                path.display()
            );
            assert!(!output.plans.is_empty(), "{}", path.display());
            let value = serde_json::to_value(&output).unwrap();
            let vs = checker::check_output(&instance, &value);
            assert!(vs.is_empty(), "{}: {vs:?}", path.display());
        }
    }
}

#[test]
fn solver_and_checker_agree_when_member_weights_are_not_normalized() {
    let (mut instance, _) = baseline();
    for member in instance["party"]["members"].as_array_mut().unwrap() {
        member["weight"] = json!(1.0);
    }
    let output = solve::solve(&instance, &solver(Method::Greedy)).unwrap();
    assert_eq!(
        output.status,
        harmotrek_worker::contract::OutputStatus::Feasible
    );
    let value = serde_json::to_value(&output).unwrap();
    assert!(checker::check_output(&instance, &value).is_empty());
}

#[test]
fn checker_allows_not_found_relaxation_options_and_honors_floor_when_null() {
    let (instance, output) = baseline();
    let mut not_found = output.clone();
    not_found["status"] = json!("not_found_in_time");
    not_found["plans"] = json!([]);
    not_found["found"] = json!(0);
    not_found["diversity_satisfied"] = json!(false);
    not_found["constraint"] = json!(null);
    not_found["relax"] = json!([{"field": "budget_vnd", "to": 620000}]);
    assert!(violations(&instance, &not_found).is_empty());
    not_found["relax"] = json!([{"field": "budget_vnd"}]);
    assert!(has(&violations(&instance, &not_found), "SCHEMA"));
    not_found["relax"] = json!([{"field": "must_visit", "drop": ""}]);
    assert!(has(&violations(&instance, &not_found), "SCHEMA"));
    not_found["relax"] = json!({"field": "budget_vnd", "to": 1});
    assert!(has(&violations(&instance, &not_found), "SCHEMA"));
    not_found["relax"] = json!([]);
    not_found["constraint"] = json!("budget");
    assert!(has(&violations(&instance, &not_found), "TRUST"));
    not_found["constraint"] = json!(7);
    assert!(has(&violations(&instance, &not_found), "SCHEMA"));
    not_found["constraint"] = json!(null);
    not_found["relax"] = json!([{"field": "bogus", "to": 1}]);
    assert!(has(&violations(&instance, &not_found), "SCHEMA"));

    let (mut instance, output) = baseline();
    instance["config"]["min_diversity"] = json!(null);
    let mut doubled = output;
    let second = doubled["plans"][0].clone();
    doubled["plans"].as_array_mut().unwrap().push(second);
    doubled["requested"] = json!(2);
    doubled["found"] = json!(2);
    doubled["diversity_satisfied"] = json!(true);
    let vs = checker::check_output_with_floor(&instance, &doubled, Some(0.5));
    assert!(has(&vs, "F9"), "{vs:?}");
}

#[test]
fn checker_rejects_missing_requested_found_and_end_base() {
    let (instance, mut output) = baseline();
    output.as_object_mut().unwrap().remove("requested");
    output.as_object_mut().unwrap().remove("found");
    assert!(has(&violations(&instance, &output), "SCHEMA"));

    let (instance, mut output) = baseline();
    output["plans"][0]["days"][0]
        .as_object_mut()
        .unwrap()
        .remove("end_base");
    assert!(has(&violations(&instance, &output), "F2"));
}

fn recovery_instance() -> Value {
    json!({
        "schema": "spip-instance/1",
        "id": "recovery", "config": {
            "days": 1, "day_start_abs": [480.0], "day_budget": [720.0],
            "money_budget": 1000.0, "lambda_day": 0.5, "lambda_member": 1.0,
            "cost_weight_money": 0.002, "cost_weight_time": 0.001, "travel_mode": "walk",
        },
        "party": {"members": [{"id": "h1", "weight": 1.0}], "normalizers": {"h1": 1.0},
            "fatigue_limit": {"h1": 60.0}},
        "travel": {"modes": {"walk": {
            "speed_kmh": 4.5, "cost_per_km": 0.0, "cost_kind": "flat", "fatigue_per_min": 0.0,
        }}, "buckets": [[0.0, 1440.0, 1.0]]},
        "places": [
            {"id": "base", "name": "Base", "kind": "base", "lat": 0.0, "lon": 0.0,
             "duration": 0.0, "fee": 0.0, "fee_kind": "flat", "values": {"h1": 0.0}},
            {"id": "long", "name": "Long walk", "kind": "poi", "lat": 0.0, "lon": 0.0,
             "duration": 10.0, "fee": 0.0, "fee_kind": "shared", "mandatory": true,
             "windows": {"1": [[480.0, 1200.0]]}, "values": {"h1": 1.0}, "fatigue": 100.0},
            {"id": "meal", "name": "Lunch", "kind": "poi", "lat": 0.0, "lon": 0.0,
             "duration": 10.0, "fee": 0.0, "fee_kind": "shared", "mandatory": true,
             "windows": {"1": [[480.0, 1200.0]]}, "values": {"h1": 1.0},
             "fatigue": -80.0, "recovers": true, "recovery_cap": 80.0},
        ],
        "start_base": "base", "end_base_fixed": "base", "lodging_cost": {"base": 100.0},
    })
}

#[test]
fn checker_runs_the_energy_ledger_in_visiting_order_with_meals() {
    let instance = recovery_instance();
    let output =
        serde_json::to_value(solve::solve(&instance, &solver(Method::Greedy)).unwrap()).unwrap();
    assert!(
        violations(&instance, &output).is_empty(),
        "{:?}",
        violations(&instance, &output)
    );

    let mut swapped = output.clone();
    let visits = swapped["plans"][0]["days"][0]["visits"]
        .as_array_mut()
        .unwrap();
    assert_eq!(visits[0]["place_id"], "meal", "solver put lunch first");
    visits.swap(0, 1);
    for (index, visit) in visits.iter_mut().enumerate() {
        let start = 480.0 + index as f64 * 10.0;
        visit["offset"] = json!(start - 480.0);
        visit["arrive"] = json!(start);
        visit["start"] = json!(start);
        visit["depart"] = json!(start + 10.0);
    }
    let vs = violations(&instance, &swapped);
    assert!(
        has(&vs, "F7"),
        "lunch at the end does not erase the earlier peak: {vs:?}"
    );

    let mut bad_instance = instance.clone();
    for place in bad_instance["places"].as_array_mut().unwrap() {
        if place["id"] == "meal" {
            place["recovers"] = json!(false);
        }
    }
    let vs = violations(&bad_instance, &output);
    assert!(
        has(&vs, "SCHEMA"),
        "negative fatigue needs recovers: {vs:?}"
    );
}

#[test]
fn checker_rejects_a_leg_without_a_road() {
    let mut instance = recovery_instance();
    let mut roads = serde_json::Map::new();
    for from in ["base", "long", "meal"] {
        for to in ["base", "long", "meal"] {
            roads.insert(format!("{from}|{to}"), json!(0.0));
        }
    }
    instance["travel"]["matrix"] = json!({"walk": roads});
    let output =
        serde_json::to_value(solve::solve(&instance, &solver(Method::Greedy)).unwrap()).unwrap();
    assert_eq!(violations(&instance, &output), []);

    instance["travel"]["matrix"]["walk"]
        .as_object_mut()
        .unwrap()
        .remove("meal|long");
    let vs = violations(&instance, &output);
    assert!(
        vs.iter()
            .any(|v| v.constraint == "F3" && v.detail.contains("no road meal->long")),
        "the places lie on one spot, still nobody may cross: {vs:?}"
    );
}

#[test]
fn checker_takes_a_walk_above_the_cap_only_when_the_plan_says_so() {
    let mut instance = recovery_instance();
    instance["config"]["leg_modes"] = json!(["walk", "car"]);
    instance["travel"]["modes"]["car"] = json!({"speed_kmh": 20.0, "base_fare": 25.0, "seats": 4,
        "fatigue_per_min": 0.0});
    instance["places"][1]["lat"] = json!(0.02);
    let mut output =
        serde_json::to_value(solve::solve(&instance, &solver(Method::Greedy)).unwrap()).unwrap();
    assert_eq!(
        output["plans"][0]["days"][0]["return_travel"]["mode"],
        "walk"
    );
    let minutes = output["plans"][0]["days"][0]["return_travel"]["minutes"]
        .as_f64()
        .unwrap();
    assert_eq!(violations(&instance, &output), []);
    let mark = |output: &mut Value, long: bool| {
        let day = &mut output["plans"][0]["days"][0];
        day["return_travel"]["long"] = json!(long);
        for visit in day["visits"].as_array_mut().unwrap() {
            let above = visit["travel"]["minutes"].as_f64().unwrap() > minutes - 1.0;
            visit["travel"]["long"] = json!(long && above);
        }
    };
    let mut capped = instance.clone();
    capped["travel"]["modes"]["walk"]["max_minutes"] = json!(minutes - 1.0);
    assert!(has(&violations(&capped, &output), "F3"));
    mark(&mut output, true);
    assert_eq!(violations(&capped, &output), []);
    // The mark must be true, and the limit the members asked for still holds.
    assert!(has(&violations(&instance, &output), "F3"));
    capped["party"]["max_leg_minutes"] = json!(minutes - 1.0);
    assert!(has(&violations(&capped, &output), "F3"));
}

#[test]
fn checker_judges_the_mode_and_the_price_of_every_leg() {
    let mut instance = recovery_instance();
    instance["config"]["leg_modes"] = json!(["walk", "car"]);
    instance["travel"]["modes"]["car"] = json!({"speed_kmh": 20.0, "base_fare": 25.0, "seats": 4,
        "fatigue_per_min": 0.0, "fare_buckets": [[0.0, 720.0, 1.5], [720.0, 1440.0, 1.0]]});
    // Too far to walk within the leg limit.
    instance["places"][1]["lat"] = json!(0.05);
    instance["party"]["max_leg_minutes"] = json!(30.0);
    let output =
        serde_json::to_value(solve::solve(&instance, &solver(Method::Greedy)).unwrap()).unwrap();
    assert_eq!(violations(&instance, &output), []);
    let day = &output["plans"][0]["days"][0];
    assert_eq!(day["return_travel"]["mode"], "car");

    let mut other = output.clone();
    other["plans"][0]["days"][0]["return_travel"]["mode"] = json!("helicopter");
    assert!(has(&violations(&instance, &other), "MODE"));

    let mut silent = output.clone();
    silent["plans"][0]["days"][0]
        .as_object_mut()
        .unwrap()
        .remove("return_travel");
    assert!(has(&violations(&instance, &silent), "MODE"));

    let mut wrong_time = output.clone();
    wrong_time["plans"][0]["days"][0]["return_travel"]["minutes"] = json!(1.0);
    assert!(has(&violations(&instance, &wrong_time), "F3"));

    let mut dearer = instance.clone();
    dearer["travel"]["modes"]["car"]["fare_buckets"][0][2] = json!(1.6);
    assert!(has(&violations(&dearer, &output), "OBJ"));

    let mut capped = instance.clone();
    capped["travel"]["modes"]["car"]["max_minutes"] = json!(5.0);
    assert!(has(&violations(&capped, &output), "F3"));
    // Only a walk may say that it is longer than usual.
    let mut long_ride = output.clone();
    long_ride["plans"][0]["days"][0]["return_travel"]["long"] = json!(true);
    assert!(has(&violations(&capped, &long_ride), "F3"));

    let mut own = instance.clone();
    own["config"]["day_vehicles"] = json!({"1": "walk"});
    assert!(has(&violations(&own, &output), "MODE"));
}

/// Not a test of the checker: judges the recorded plans of a run on the real stack (tools/final-trip.py).
/// HARMOTREK_CHECK_DIR holds files {"instance", "output"}; each violation is printed as one line.
#[test]
#[ignore = "needs HARMOTREK_CHECK_DIR"]
fn recorded_plans() {
    let dir = std::env::var("HARMOTREK_CHECK_DIR").expect("HARMOTREK_CHECK_DIR");
    let mut files: Vec<_> = std::fs::read_dir(dir)
        .unwrap()
        .map(|entry| entry.unwrap().path())
        .filter(|path| path.extension().is_some_and(|ext| ext == "json"))
        .collect();
    files.sort();
    assert!(!files.is_empty(), "nothing to check");
    for path in files {
        let pair: Value = serde_json::from_str(&std::fs::read_to_string(&path).unwrap()).unwrap();
        let name = path.file_stem().unwrap().to_string_lossy().into_owned();
        let found = violations(&pair["instance"], &pair["output"]);
        println!("CHECKED {name} {}", found.len());
        for v in found {
            println!("VIOLATION {name} {} {}", v.constraint, v.detail);
        }
    }
}

/// The day Gin warns about after a hand change (server `energy_test.go` reads the same file): the meal gives energy
/// back only after member `a` has already passed their limit on the way to it.
#[test]
fn checker_finds_the_member_gin_warns_about() {
    let day: Value = serde_json::from_str(include_str!("data/energy_day.json")).unwrap();
    let found = violations(&day["instance"], &day["output"]);
    let tired: Vec<&str> = found
        .iter()
        .filter(|v| v.constraint == "F7")
        .map(|v| v.detail.as_str())
        .collect();
    assert_eq!(tired.len(), 1, "{found:?}");
    assert!(
        tired[0].starts_with("member a day 1: leg into lunch"),
        "{found:?}"
    );
}
