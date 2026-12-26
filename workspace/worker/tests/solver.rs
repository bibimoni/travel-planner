//! Solver tests on the shipped Hoàn Kiếm seed. Feasibility is the vendored evaluator's
//! verdict (`solver/eval.rs`), which is the worker's gate; `dump_reference_output` writes
//! the same plan for the research branch's Python checker when someone wants that audit.

use std::collections::{BTreeSet, HashSet};
use std::time::{Duration, Instant};

use harmotrek_worker::checker;
use harmotrek_worker::config::{Method, Solver};
use harmotrek_worker::contract::OutputStatus;
use harmotrek_worker::diversity;
use harmotrek_worker::solve;
use harmotrek_worker::solver::eval::Eval;
use harmotrek_worker::solver::exact;
use harmotrek_worker::solver::localsearch;
use harmotrek_worker::solver::model::Instance;
use harmotrek_worker::solver::search::{self, Searcher};

fn seed_instance() -> serde_json::Value {
    let text = include_str!("data/pilot_hoankiem_n60_d2_p4.json");
    serde_json::from_str(text).expect("the seed instance parses")
}

fn assert_checker_accepts(
    instance: &serde_json::Value,
    output: &harmotrek_worker::contract::Output,
) {
    let value = serde_json::to_value(output).unwrap();
    let violations = checker::check_output(instance, &value);
    assert!(
        violations.is_empty(),
        "independent checker rejected: {violations:?}"
    );
}

fn solver(method: Method, time_limit_s: f64) -> Solver {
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
    assert_checker_accepts(&instance, &output);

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
    assert_checker_accepts(&instance, &output);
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
    instance["places"]
        .as_array_mut()
        .unwrap()
        .retain(|place| place["kind"] == "base" || place["mandatory"] == true);
    instance["config"]["k_alternatives"] = serde_json::json!(2);
    instance["config"]["min_diversity"] = serde_json::json!(1.0);
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();

    assert_eq!(output.status, OutputStatus::Feasible);
    assert_eq!(output.requested, 2);
    assert_eq!(output.found, 1);
    assert_eq!(output.plans.len(), 1);
    assert!(!output.diversity_satisfied);
    assert_checker_accepts(&instance, &output);
}

#[test]
fn greedy_also_solves_the_seed_instance() {
    let instance = seed_instance();
    let output = solve::solve(&instance, &solver(Method::Greedy, 10.0)).unwrap();
    assert_eq!(
        output.status,
        OutputStatus::Feasible,
        "reason: {:?}",
        output.reason
    );
    assert_checker_accepts(&instance, &output);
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

/// The rest of a running trip: day 1 goes on from a stop of the nhóm at an odd minute, and a required stop keeps its exact time.
#[test]
fn the_rest_of_a_trip_starts_where_the_group_is_and_keeps_fixed_times_and_stop_limits() {
    let mut instance = seed_instance();
    let places = instance["places"].as_array_mut().unwrap();
    let here = places.iter().position(|p| p["kind"] == "poi").unwrap();
    places[here]["kind"] = serde_json::json!("base");
    places[here]["mandatory"] = serde_json::json!(false);
    let start_base = places[here]["id"].clone();
    let fixed = places.iter_mut().find(|p| p["kind"] == "poi").unwrap();
    let begin = 1440.0 + 607.0 + 22.0 / 60.0;
    fixed["mandatory"] = serde_json::json!(true);
    fixed["duration"] = serde_json::json!(45.5);
    fixed["windows"] = serde_json::json!({"2": [[begin, begin + 45.5]]});
    let fixed_id = fixed["id"].clone();
    instance["end_base_fixed"] = instance["start_base"].clone();
    instance["start_base"] = start_base.clone();
    let start = 690.0 + 1.0 / 3.0;
    instance["config"]["day_start_abs"][0] = serde_json::json!(start);
    instance["config"]["day_budget"][0] = serde_json::json!(1200.0 - start);
    for (limits, most) in [([1, 2], [1, 2]), ([0, 3], [0, 3])] {
        instance["config"]["day_max_stops"] = serde_json::json!(limits);
        let output = solve::solve(&instance, &solver(Method::Alns, 5.0)).unwrap();
        assert_eq!(output.status, OutputStatus::Feasible, "{:?}", output.reason);
        assert_checker_accepts(&instance, &output);
        let days = &output.plans[0].days;
        assert_eq!(serde_json::json!(days[0].start_base), start_base);
        for (day, most) in days.iter().zip(most) {
            assert!(day.visits.len() <= most, "{limits:?}");
        }
        assert!(days[0].visits.iter().all(|visit| visit.arrive >= start));
        let kept = days[1]
            .visits
            .iter()
            .find(|visit| serde_json::json!(visit.place_id) == fixed_id)
            .expect("the required stop stays on its day");
        assert!((kept.start - begin).abs() < 1e-9);

        instance["config"]["day_max_stops"] = serde_json::json!([0, 0]);
        let value = serde_json::to_value(&output).unwrap();
        assert!(
            checker::check_output(&instance, &value)
                .iter()
                .any(|violation| violation.constraint == "STOPS")
        );
    }
}

/// The weakest day counts in the objective. A ngày nghỉ is weak on purpose, so its easy stop must not cost anything.
#[test]
fn an_easy_stop_on_a_rest_day_is_better_than_none() {
    let place = |id: &str, day: &str, value: f64| {
        serde_json::json!({"id": id, "name": id, "kind": "poi", "lat": 0.001, "lon": 0.0,
            "duration": 30.0, "fee": 0.0, "fee_kind": "flat", "values": {"h1": value},
            "windows": {day: [[if day == "1" { 480.0 } else { 1920.0 }, 5000.0]]}})
    };
    let mut instance = tiny_instance(
        600.0,
        vec![place("great", "1", 1.0), place("easy", "2", 0.05)],
    );
    instance["config"]["days"] = serde_json::json!(2);
    instance["config"]["day_start_abs"] = serde_json::json!([480.0, 1920.0]);
    instance["config"]["day_budget"] = serde_json::json!([600.0, 600.0]);
    for method in [Method::Alns, Method::Exact] {
        for (rest, stops) in [(serde_json::json!([]), 0), (serde_json::json!([2]), 1)] {
            instance["config"]["rest_days"] = rest;
            let output = solve::solve(&instance, &solver(method, 5.0)).unwrap();
            assert_eq!(output.status, OutputStatus::Feasible, "{:?}", output.reason);
            assert_checker_accepts(&instance, &output);
            assert_eq!(output.plans[0].days[1].visits.len(), stops);
        }
    }
}

fn tiny_instance(day_budget: f64, mut places: Vec<serde_json::Value>) -> serde_json::Value {
    let mut all = vec![serde_json::json!({
        "id": "base", "name": "Base", "kind": "base", "lat": 0.0, "lon": 0.0,
        "duration": 0.0, "fee": 0.0, "fee_kind": "flat", "values": {"h1": 0.0},
    })];
    all.append(&mut places);
    serde_json::json!({
        "schema": "spip-instance/1",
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

fn parsed_instance(value: &serde_json::Value) -> Instance {
    Instance::load_json(&serde_json::to_string(value).unwrap()).unwrap()
}

const SMALL_N6_K1_L1: f64 = 1.509_834_477_592_654_9;
const SMALL_N6_K1_L2: f64 = 139.503_473_458_377_73;

/// Walks every order of every selection over the days and keeps each feasible set of places.
fn enumerate_sets(
    inst: &Instance,
    s: &Searcher,
    bases: &[usize],
    routes: &mut Vec<Vec<usize>>,
    sets: &mut HashSet<BTreeSet<usize>>,
) {
    if s.evaluate(inst, routes, bases).feasible {
        sets.insert(routes.iter().flatten().copied().collect());
    }
    let last = routes
        .iter()
        .rposition(|route| !route.is_empty())
        .unwrap_or(0);
    for day in last..routes.len() {
        for p in inst.poi_indices() {
            if routes.iter().flatten().any(|&visited| visited == p) {
                continue;
            }
            routes[day].push(p);
            enumerate_sets(inst, s, bases, routes, sets);
            routes[day].pop();
        }
    }
}

/// Every set of places some feasible plan visits, for a trip with one fixed base.
fn feasible_place_sets(value: &serde_json::Value) -> Vec<HashSet<String>> {
    let inst = parsed_instance(value);
    let bases = vec![inst.end_base_fixed.unwrap_or(inst.start_base); inst.config.days];
    let mut sets = HashSet::new();
    enumerate_sets(
        &inst,
        &Searcher::new(&inst),
        &bases,
        &mut vec![Vec::new(); inst.config.days],
        &mut sets,
    );
    sets.iter()
        .map(|set| set.iter().map(|&p| inst.places[p].id.clone()).collect())
        .collect()
}

/// The F9 rule written out again, so the solver's own code does not judge itself.
fn sets_differ(a: &HashSet<String>, b: &HashSet<String>, floor: f64) -> bool {
    let only_a = a.iter().filter(|place| !b.contains(*place)).count();
    let only_b = b.iter().filter(|place| !a.contains(*place)).count();
    let all = b.len() + only_a;
    only_a > 0 && only_b > 0 && (only_a + only_b) as f64 / all as f64 >= floor - 1e-9
}

fn place_sets(output: &harmotrek_worker::contract::Output) -> Vec<HashSet<String>> {
    output
        .plans
        .iter()
        .map(|plan| {
            diversity::place_set(plan)
                .into_iter()
                .map(String::from)
                .collect()
        })
        .collect()
}

/// A shipped small trip with its day cut short, so that not every reachable place fits.
fn short_day_instance(day_budget: f64) -> serde_json::Value {
    let text = include_str!("../../benchmarks/instances/small/small_n6_d1_p2_s1.json");
    let mut instance: serde_json::Value = serde_json::from_str(text).unwrap();
    instance["config"]["day_budget"] = serde_json::json!([day_budget]);
    instance
}

/// Asks for three plans and compares the answer with every feasible set of places.
fn assert_no_different_plan_is_missed(value: &serde_json::Value, floor: f64, config: &Solver) {
    let mut value = value.clone();
    value["config"]["k_alternatives"] = serde_json::json!(3);
    value["config"]["min_diversity"] = serde_json::json!(floor);
    let output = solve::solve(&value, config).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible);
    assert_checker_accepts(&value, &output);
    let kept = place_sets(&output);
    if kept.len() < 3 {
        let missed = feasible_place_sets(&value)
            .into_iter()
            .find(|set| kept.iter().all(|other| sets_differ(set, other, floor)));
        assert_eq!(missed, None, "{} at floor {floor}: {kept:?}", value["id"]);
    }
}

fn longest_leg_minutes(instance: &Instance, eval: &Eval) -> f64 {
    eval.days
        .iter()
        .enumerate()
        .fold(0.0_f64, |longest, (index, day)| {
            let mut previous_departure = instance.config.day_start_abs[index];
            let mut day_longest = longest;
            for visit in &day.visits {
                day_longest = day_longest.max(visit.arrive - previous_departure);
                previous_departure = visit.depart;
            }
            day_longest.max(day.arrive_end - previous_departure)
        })
}

#[test]
fn seed_with_a_tight_leg_cap_never_emits_a_longer_leg() {
    let mut value = seed_instance();
    let uncapped = parsed_instance(&value);
    let (_, _, baseline) = search::greedy_solve(&uncapped, 1, 2000);
    const CAP_MINUTES: f64 = 5.0;
    assert!(longest_leg_minutes(&uncapped, &baseline) > CAP_MINUTES);

    value["party"]["max_leg_minutes"] = serde_json::json!(CAP_MINUTES);
    let capped = parsed_instance(&value);
    let (_, _, eval) = search::greedy_solve(&capped, 1, 2000);
    assert!(eval.feasible);
    assert!(eval.days.iter().any(|day| !day.visits.is_empty()));
    assert!(longest_leg_minutes(&capped, &eval) <= CAP_MINUTES + 1e-9);
}

#[test]
fn evaluator_and_insertion_reject_a_leg_longer_than_the_cap() {
    let mut place = tiny_place("Far", 60.0, 0.0);
    place["lat"] = serde_json::json!(0.01);
    let mut value = tiny_instance(720.0, vec![place]);
    value["party"]["max_leg_minutes"] = serde_json::json!(10.0);
    let instance = parsed_instance(&value);
    let searcher = Searcher::new(&instance);
    let routes = vec![Vec::new()];
    let bases = vec![instance.start_base];
    let poi = instance.place_index["Far"];

    assert_eq!(
        searcher
            .insertion_options(&instance, &routes, &bases, poi)
            .count(),
        0,
        "a position with an over-cap outbound or return leg is not an insertion option"
    );
    assert!(!searcher.evaluate(&instance, &[vec![poi]], &bases).feasible);
}

#[test]
fn an_impossible_leg_cap_reports_the_travel_relaxation() {
    let mut place = tiny_place("Far", 60.0, 0.0);
    place["lat"] = serde_json::json!(0.01);
    let mut instance = tiny_instance(720.0, vec![place]);
    instance["party"]["max_leg_minutes"] = serde_json::json!(1.0);

    let output = solve::solve(&instance, &solver(Method::Exact, 5.0)).unwrap();
    let value = serde_json::to_value(&output).unwrap();
    assert_eq!(output.status, OutputStatus::NoFeasiblePlan);
    assert_eq!(output.metadata.complete, Some(true));
    assert!(output.plans.is_empty());
    assert_eq!(value["constraint"], "max_leg_minutes");
    assert_eq!(
        value["relax"][0],
        serde_json::json!({"field": "max_leg_minutes", "to": 15})
    );
    assert!(
        output
            .reason
            .unwrap()
            .contains("nới giới hạn quãng di chuyển")
    );

    let heuristic = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    assert_eq!(heuristic.status, OutputStatus::NotFoundInTime);
    assert!(heuristic.plans.is_empty());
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
fn exhausting_the_solver_time_limit_reports_not_found_in_time_not_impossible() {
    let mut first = tiny_place("First", 60.0, 0.0);
    first["windows"] = serde_json::json!({"1": [[480.0, 540.0]]});
    let mut second = tiny_place("Second", 60.0, 0.0);
    second["windows"] = serde_json::json!({"1": [[480.0, 540.0]]});
    let instance = tiny_instance(720.0, vec![first, second]);
    let mut config = solver(Method::Alns, 0.3);
    config.diagnosis_time_limit_s = 0.1;
    let started = Instant::now();
    let output = solve::solve(&instance, &config).unwrap();
    assert_eq!(output.status, OutputStatus::NotFoundInTime);
    assert!(output.plans.is_empty());
    assert_ne!(output.status, OutputStatus::NoFeasiblePlan);
    assert!(
        started.elapsed().as_secs_f64() >= 0.18,
        "time was really used"
    );
    assert!(
        started.elapsed().as_secs_f64() <= 0.3 + 0.25,
        "diagnosis stays inside the total"
    );
    assert!(output.metadata.attempts.unwrap_or(0) > 1);
}

#[test]
fn a_short_time_limit_still_returns_a_complete_greedy_construction() {
    let instance = seed_instance();
    let parsed = parsed_instance(&instance);
    let (_, _, complete) = search::greedy_solve(&parsed, 1, 2000);
    let mut config = solver(Method::Greedy, 0.000001);
    config.seed = 1;
    let output = solve::solve(&instance, &config).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible);
    assert!(!output.plans.is_empty());
    assert!(
        (output.plans[0].objective.l1 - complete.l1).abs() < 1e-9,
        "greedy was cut mid-construction: {} vs {}",
        output.plans[0].objective.l1,
        complete.l1
    );
}

#[test]
fn restarts_are_deterministic_when_the_clock_does_not_cut_in() {
    let text = include_str!("../../benchmarks/instances/small/small_n6_d1_p2_s1.json");
    let instance: serde_json::Value = serde_json::from_str(text).unwrap();
    let mut config = solver(Method::Alns, 10.0);
    config.restarts_without_improvement = 2;
    let first = solve::solve(&instance, &config).unwrap();
    let second = solve::solve(&instance, &config).unwrap();
    assert_eq!(first.status, OutputStatus::Feasible);
    assert!(first.metadata.attempts.unwrap_or(0) > 1);
    assert!(
        first.metadata.wall_time_s < 5.0,
        "tiny trip does not burn 10s"
    );
    assert_eq!(first.plans[0].objective.l1, second.plans[0].objective.l1);
    assert_eq!(first.metadata.attempts, second.metadata.attempts);
    assert_eq!(first.plans.len(), second.plans.len());
    assert_eq!(first.plans, second.plans, "same seed gives the same plans");
    assert_checker_accepts(&instance, &first);
}

#[test]
fn asked_alternatives_share_the_clock_and_clear_diversity() {
    let mut instance = seed_instance();
    instance["config"]["k_alternatives"] = serde_json::json!(2);
    instance["config"]["min_diversity"] = serde_json::json!(0.05);
    let mut config = solver(Method::Alns, 5.0);
    config.diagnosis_time_limit_s = 0.2;
    let started = Instant::now();
    let output = solve::solve(&instance, &config).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible);
    assert_eq!(output.plans.len(), 2);
    assert!(output.diversity_satisfied);
    assert!(diversity::min_pairwise_distance(&output.plans) >= 0.05 - 1e-9);
    assert!(started.elapsed().as_secs_f64() <= 5.3);
    assert_checker_accepts(&instance, &output);
}

#[test]
fn a_heuristic_that_finds_no_plan_never_claims_it_is_impossible() {
    // Two required stops each fit their own window, but not both in the same 60-minute
    // window: no static contradiction covers this, so greedy's failure is "not found in
    // time", not a proof of infeasibility.
    let mut first = tiny_place("First", 60.0, 0.0);
    first["windows"] = serde_json::json!({"1": [[480.0, 540.0]]});
    let mut second = tiny_place("Second", 60.0, 0.0);
    second["windows"] = serde_json::json!({"1": [[480.0, 540.0]]});
    let instance = tiny_instance(720.0, vec![first, second]);
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::NotFoundInTime);
    assert!(output.plans.is_empty());
    assert_eq!(output.constraint, None, "not_found must not claim a cause");
    assert!(
        !output.relax.is_empty(),
        "a found relaxation is offered as an option"
    );
    assert!(matches!(
        output.relax[0].field.as_str(),
        "budget_vnd" | "days" | "must_visit" | "max_leg_minutes"
    ));
}

#[test]
fn a_complete_exact_enumeration_proves_infeasibility() {
    let mut first = tiny_place("First", 60.0, 0.0);
    first["windows"] = serde_json::json!({"1": [[480.0, 540.0]]});
    let mut second = tiny_place("Second", 60.0, 0.0);
    second["windows"] = serde_json::json!({"1": [[480.0, 540.0]]});
    let instance = tiny_instance(720.0, vec![first, second]);
    let output = solve::solve(&instance, &solver(Method::Exact, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::NoFeasiblePlan);
    assert_eq!(output.metadata.complete, Some(true));
    assert!(output.plans.is_empty());
}

#[test]
fn a_static_contradiction_does_not_claim_exact_completeness() {
    let mut place = tiny_place("Closed visit", 60.0, 0.0);
    place["capacity"] = serde_json::json!(0.0);
    let instance = tiny_instance(720.0, vec![place]);
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::NoFeasiblePlan);
    assert_eq!(output.metadata.complete, None, "no enumeration ran");
    let value = serde_json::to_value(&output).unwrap();
    assert!(
        checker::check_output(&instance, &value).is_empty(),
        "checker proves the static contradiction itself"
    );
    let mut without_contradiction = instance.clone();
    without_contradiction["places"][1]["capacity"] = serde_json::json!(8.0);
    assert!(
        checker::check_output(&without_contradiction, &value)
            .iter()
            .any(|violation| violation.constraint == "TRUST"),
        "a wrong static claim must be refused"
    );
}

#[test]
fn k_three_finds_three_diverse_plans_when_enumeration_shows_three_exist() {
    let mut instance = short_day_instance(200.0);
    let sets = feasible_place_sets(&instance);
    assert!(
        sets.iter().enumerate().any(|(i, a)| {
            sets[i + 1..].iter().enumerate().any(|(j, b)| {
                sets_differ(a, b, 0.05)
                    && sets[i + j + 2..]
                        .iter()
                        .any(|c| sets_differ(a, c, 0.05) && sets_differ(b, c, 0.05))
            })
        }),
        "enumeration must show 3 plans at floor 0.05 (got {} distinct feasible sets)",
        sets.len()
    );
    instance["config"]["k_alternatives"] = serde_json::json!(3);
    instance["config"]["min_diversity"] = serde_json::json!(0.05);
    let config = solver(Method::Alns, 10.0);
    let started = Instant::now();
    let output = solve::solve(&instance, &config).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible);
    assert_eq!(
        output.plans.len(),
        3,
        "reason: {:?}, attempts: {:?}",
        output.reason,
        output.metadata.attempts
    );
    assert!(output.diversity_satisfied);
    assert!(diversity::min_pairwise_distance(&output.plans) >= 0.05 - 1e-9);
    assert_checker_accepts(&instance, &output);
    let mut one = instance.clone();
    one["config"]["k_alternatives"] = serde_json::json!(1);
    let single = solve::solve(&one, &config).unwrap();
    assert!(
        output.plans[0].objective.l1 >= single.plans[0].objective.l1 - 1e-9,
        "best plan quality must not drop below the k=1 answer: {}",
        output.plans[0].objective.l1
    );
    for i in 0..output.plans.len() {
        for j in i + 1..output.plans.len() {
            let a = &output.plans[i];
            let b = &output.plans[j];
            let ordered = a.objective.l1 > b.objective.l1 + 1e-9
                || ((a.objective.l1 - b.objective.l1).abs() <= 1e-9
                    && a.objective.l2 <= b.objective.l2 + 1e-9);
            assert!(ordered, "plans must be best-first: {i} before {j}");
        }
    }
    assert!(
        started.elapsed().as_secs_f64() < 10.0 + 1.0,
        "job must stay inside its limit"
    );
}

#[test]
fn k_more_than_one_returns_only_the_plans_that_exist_and_stops_well_before_the_limit() {
    let instance = tiny_instance(
        720.0,
        vec![tiny_place("A", 60.0, 0.0), tiny_place("B", 60.0, 0.0)],
    );
    assert_eq!(
        feasible_place_sets(&instance).len(),
        1,
        "enumeration shows one distinct feasible assignment set"
    );
    let mut instance = instance;
    instance["config"]["k_alternatives"] = serde_json::json!(3);
    instance["config"]["min_diversity"] = serde_json::json!(0.05);
    let mut config = solver(Method::Alns, 10.0);
    config.restarts_without_improvement = 3;
    let started = Instant::now();
    let output = solve::solve(&instance, &config).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible);
    assert_eq!(output.plans.len(), 1);
    assert_eq!(output.found, 1);
    assert_eq!(output.requested, 3);
    assert!(!output.diversity_satisfied);
    let attempts = output.metadata.attempts.unwrap_or(0);
    assert!(attempts > 1);
    assert!(
        attempts <= 1 + config.restarts_without_improvement,
        "stop rule caps restarts after the first plan: {attempts}"
    );
    assert!(
        started.elapsed().as_secs_f64() < 3.0,
        "small trip with fewer distinct plans must not burn the whole limit"
    );
    assert_checker_accepts(&instance, &output);
}

#[test]
fn k_one_keeps_the_same_plan_for_a_fixed_seed_when_the_clock_does_not_cut_it() {
    let text = include_str!("../../benchmarks/instances/small/small_n6_d1_p2_s1.json");
    let instance: serde_json::Value = serde_json::from_str(text).unwrap();
    let mut config = solver(Method::Alns, 10.0);
    config.seed = 1;
    let started = Instant::now();
    let output = solve::solve(&instance, &config).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible);
    assert_eq!(output.plans.len(), 1);
    assert_eq!(output.metadata.iterations, Some(1500));
    assert_eq!(output.metadata.attempts, Some(6));
    assert!(
        started.elapsed().as_secs_f64() < 5.0,
        "clock must not cut this run"
    );
    let visits: Vec<&str> = output.plans[0].days[0]
        .visits
        .iter()
        .map(|visit| visit.place_id.as_str())
        .collect();
    assert_eq!(visits, vec!["q4", "q2", "q1", "q3"]);
    assert!((output.plans[0].objective.l1 - SMALL_N6_K1_L1).abs() < 1e-9);
    assert!((output.plans[0].objective.l2 - SMALL_N6_K1_L2).abs() < 1e-9);
    assert_checker_accepts(&instance, &output);
}

fn optional_place(id: &str, duration: f64, value: f64) -> serde_json::Value {
    let mut place = tiny_place(id, duration, 0.0);
    place["mandatory"] = serde_json::json!(false);
    place["values"] = serde_json::json!({"h1": value});
    place
}

#[test]
fn a_plan_is_not_offered_again_minus_one_stop() {
    let instance = tiny_instance(
        720.0,
        vec![
            tiny_place("Required", 60.0, 0.0),
            optional_place("Optional", 60.0, 1.0),
        ],
    );
    let mut config = solver(Method::Alns, 10.0);
    config.restarts_without_improvement = 1;
    assert_no_different_plan_is_missed(&instance, 0.05, &config);
    let mut asked = instance;
    asked["config"]["k_alternatives"] = serde_json::json!(3);
    let output = solve::solve(&asked, &config).unwrap();
    assert_eq!((output.requested, output.found), (3, 1));
    assert!(!output.diversity_satisfied);
}

#[test]
fn an_exchange_repair_never_makes_is_still_offered() {
    // A and B fill the day; C only fits when one of them leaves, and it is worth less, so
    // every repair goes back to A and B.
    let instance = tiny_instance(
        120.0,
        vec![
            optional_place("A", 60.0, 5.0),
            optional_place("B", 60.0, 5.0),
            optional_place("C", 60.0, 0.1),
        ],
    );
    for method in [Method::Alns, Method::Greedy, Method::Local] {
        let mut asked = instance.clone();
        asked["config"]["k_alternatives"] = serde_json::json!(3);
        asked["config"]["min_diversity"] = serde_json::json!(0.05);
        let output = solve::solve(&asked, &solver(method, 10.0)).unwrap();
        assert_eq!(output.found, 3, "{method:?}");
        assert!(output.diversity_satisfied);
        assert_checker_accepts(&asked, &output);
        assert_eq!(
            place_sets(&output)[0],
            HashSet::from(["A".to_string(), "B".to_string()]),
            "the best plan stays first"
        );
    }
}

#[test]
fn required_places_are_shared_by_every_plan() {
    let instance = tiny_instance(
        120.0,
        vec![
            tiny_place("Required", 60.0, 0.0),
            optional_place("A", 60.0, 1.0),
            optional_place("B", 60.0, 1.0),
            optional_place("C", 60.0, 1.0),
        ],
    );
    let mut asked = instance.clone();
    asked["config"]["k_alternatives"] = serde_json::json!(3);
    asked["config"]["min_diversity"] = serde_json::json!(0.05);
    let output = solve::solve(&asked, &solver(Method::Alns, 10.0)).unwrap();
    assert_eq!(output.found, 3);
    assert!(
        place_sets(&output)
            .iter()
            .all(|set| set.len() == 2 && set.contains("Required"))
    );
}

#[test]
fn the_same_places_on_swapped_days_are_one_plan() {
    let mut instance = tiny_instance(
        60.0,
        vec![
            optional_place("A", 60.0, 1.0),
            optional_place("B", 60.0, 1.0),
        ],
    );
    instance["config"]["days"] = serde_json::json!(2);
    instance["config"]["day_start_abs"] = serde_json::json!([480.0, 1920.0]);
    instance["config"]["day_budget"] = serde_json::json!([60.0, 60.0]);
    for place in &mut instance["places"].as_array_mut().unwrap()[1..] {
        place["windows"] = serde_json::json!({"1": [[480.0, 1200.0]], "2": [[1920.0, 2640.0]]});
    }
    instance["config"]["k_alternatives"] = serde_json::json!(2);
    let output = solve::solve(&instance, &solver(Method::Alns, 10.0)).unwrap();
    assert_eq!((output.requested, output.found), (2, 1));
    assert_eq!(place_sets(&output)[0].len(), 2);
}

#[test]
fn no_different_plan_is_missed_on_enumerated_trips() {
    let mut config = solver(Method::Alns, 10.0);
    config.restarts_without_improvement = 1;
    for text in [
        include_str!("../../benchmarks/instances/small/small_n6_d1_p2_s1.json"),
        include_str!("../../benchmarks/instances/small/small_n6_d2_p2_s1.json"),
    ] {
        let instance: serde_json::Value = serde_json::from_str(text).unwrap();
        assert_no_different_plan_is_missed(&instance, 0.05, &config);
    }
    for day_budget in [120.0, 160.0, 200.0, 240.0] {
        for floor in [0.0, 0.05, 0.5, 0.8, 1.0] {
            assert_no_different_plan_is_missed(&short_day_instance(day_budget), floor, &config);
        }
    }
}

#[test]
fn an_exchange_that_needs_a_rest_stop_is_not_missed() {
    // Climb alone passes the energy limit; it only fits after Lunch.
    let mut climb = optional_place("Climb", 60.0, 0.1);
    climb["fatigue"] = serde_json::json!(12.0);
    let mut lunch = optional_place("Lunch", 30.0, 0.5);
    lunch["recovers"] = serde_json::json!(true);
    lunch["recovery_cap"] = serde_json::json!(5.0);
    lunch["fatigue"] = serde_json::json!(-5.0);
    let mut start = tiny_place("Start", 30.0, 0.0);
    start["fatigue"] = serde_json::json!(5.0);
    let mut instance = tiny_instance(
        120.0,
        vec![start, lunch, climb, optional_place("A", 60.0, 5.0)],
    );
    instance["party"]["fatigue_limit"] = serde_json::json!({"h1": 13.0});
    let parsed = parsed_instance(&instance);
    let place = |id: &str| parsed.place_index[id];
    let kept = HashSet::from([place("Start"), place("Lunch"), place("A")]);
    let found = search::find_different(
        &parsed,
        &[kept],
        0.05,
        1,
        2000,
        Instant::now() + Duration::from_secs(5),
    )
    .expect("Start, Lunch, Climb is a different plan");
    let visited: HashSet<usize> = found.days[0].visits.iter().map(|v| v.place).collect();
    assert_eq!(
        visited,
        HashSet::from([place("Start"), place("Lunch"), place("Climb")])
    );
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

#[test]
fn local_search_on_a_small_instance_is_feasible() {
    let text = include_str!("../../benchmarks/instances/small/small_n6_d1_p2_s1.json");
    let instance = Instance::load_json(text).unwrap();
    let (_, _, eval) = localsearch::local_search_solve(&instance, 1, 200, 0, Some(5.0), 2000);
    assert!(eval.feasible);
    let value: serde_json::Value = serde_json::from_str(text).unwrap();
    let output = solve::solve(&value, &solver(Method::Local, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible);
    assert_checker_accepts(&value, &output);
}

#[test]
fn exact_on_a_small_instance_is_complete_and_at_least_as_good_as_greedy() {
    let text = include_str!("../../benchmarks/instances/small/small_n6_d1_p2_s1.json");
    let instance = Instance::load_json(text).unwrap();
    let (routes, bases, eval, stats) = exact::exact_solve(&instance, Some(5.0), None);
    assert!(stats.complete);
    assert!(routes.is_some() && bases.is_some());
    let exact_eval = eval.expect("the small instance is feasible");
    assert!(exact_eval.feasible);
    let (_, _, greedy) = search::greedy_solve(&instance, 1, 2000);
    assert!(
        exact_eval.l1 + 1e-9 >= greedy.l1,
        "exact L1 {} should not be worse than greedy L1 {}",
        exact_eval.l1,
        greedy.l1
    );
    let value: serde_json::Value = serde_json::from_str(text).unwrap();
    let output = solve::solve(&value, &solver(Method::Exact, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible);
    assert_checker_accepts(&value, &output);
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

/// The greedy mandatory pass tries the sorted order and gives up when a earlier
/// required place was placed on the day the next one needs; moving it to the other
/// day finds the plan.
#[test]
fn a_required_place_is_retried_in_other_positions_before_giving_up() {
    let value = serde_json::json!({
        "schema": "spip-instance/1",
        "id": "required-retry",
        "config": {
            "days": 2, "day_start_abs": [480.0, 1920.0], "day_budget": [300.0, 300.0],
            "money_budget": 1000.0, "lambda_day": 0.5, "lambda_member": 1.0,
            "cost_weight_money": 0.002, "cost_weight_time": 0.001, "travel_mode": "walk",
        },
        "party": {"members": [{"id": "h1", "weight": 1.0}], "normalizers": {"h1": 1.0}},
        "travel": {"modes": {"walk": {
            "speed_kmh": 4.5, "cost_per_km": 0.0, "cost_kind": "flat", "fatigue_per_min": 0.0,
        }}, "buckets": [[0.0, 1440.0, 1.0]]},
        "places": [
            {"id": "base", "name": "Base", "kind": "base", "lat": 0.0, "lon": 0.0,
             "duration": 0.0, "fee": 0.0, "fee_kind": "flat", "values": {"h1": 0.0}},
            {"id": "a_flexible", "name": "A", "kind": "poi", "lat": 0.0, "lon": 0.0,
             "duration": 70.0, "fee": 0.0, "fee_kind": "shared", "mandatory": true,
             "windows": {"1": [[520.0, 590.0]], "2": [[1960.0, 2030.0]]},
             "values": {"h1": 1.0}, "fatigue": 0.0},
            {"id": "b_day_one_only", "name": "B", "kind": "poi", "lat": 0.0, "lon": 0.0,
             "duration": 60.0, "fee": 0.0, "fee_kind": "shared", "mandatory": true,
             "windows": {"1": [[480.0, 540.0]]},
             "values": {"h1": 1.0}, "fatigue": 0.0},
        ],
        "start_base": "base", "end_base_fixed": "base",
        "lodging_cost": {"base": 0.0},
    });
    let output = solve::solve(&value, &solver(Method::Greedy, 5.0)).unwrap();
    assert_eq!(
        output.status,
        OutputStatus::Feasible,
        "reason: {:?}",
        output.reason
    );
    assert_checker_accepts(&value, &output);
    let day1: Vec<&str> = output.plans[0].days[0]
        .visits
        .iter()
        .map(|v| v.place_id.as_str())
        .collect();
    let day2: Vec<&str> = output.plans[0].days[1]
        .visits
        .iter()
        .map(|v| v.place_id.as_str())
        .collect();
    assert_eq!(day1, vec!["b_day_one_only"]);
    assert_eq!(day2, vec!["a_flexible"]);
}

#[test]
fn alns_also_retries_a_required_place_before_giving_up() {
    let value = serde_json::json!({
        "schema": "spip-instance/1",
        "id": "required-retry-alns",
        "config": {
            "days": 2, "day_start_abs": [480.0, 1920.0], "day_budget": [300.0, 300.0],
            "money_budget": 1000.0, "lambda_day": 0.5, "lambda_member": 1.0,
            "cost_weight_money": 0.002, "cost_weight_time": 0.001, "travel_mode": "walk",
        },
        "party": {"members": [{"id": "h1", "weight": 1.0}], "normalizers": {"h1": 1.0}},
        "travel": {"modes": {"walk": {
            "speed_kmh": 4.5, "cost_per_km": 0.0, "cost_kind": "flat", "fatigue_per_min": 0.0,
        }}, "buckets": [[0.0, 1440.0, 1.0]]},
        "places": [
            {"id": "base", "name": "Base", "kind": "base", "lat": 0.0, "lon": 0.0,
             "duration": 0.0, "fee": 0.0, "fee_kind": "flat", "values": {"h1": 0.0}},
            {"id": "a_flexible", "name": "A", "kind": "poi", "lat": 0.0, "lon": 0.0,
             "duration": 70.0, "fee": 0.0, "fee_kind": "shared", "mandatory": true,
             "windows": {"1": [[520.0, 590.0]], "2": [[1960.0, 2030.0]]},
             "values": {"h1": 1.0}, "fatigue": 0.0},
            {"id": "b_day_one_only", "name": "B", "kind": "poi", "lat": 0.0, "lon": 0.0,
             "duration": 60.0, "fee": 0.0, "fee_kind": "shared", "mandatory": true,
             "windows": {"1": [[480.0, 540.0]]},
             "values": {"h1": 1.0}, "fatigue": 0.0},
        ],
        "start_base": "base", "end_base_fixed": "base",
        "lodging_cost": {"base": 0.0},
    });
    let output = solve::solve(&value, &solver(Method::Alns, 5.0)).unwrap();
    assert_eq!(
        output.status,
        OutputStatus::Feasible,
        "reason: {:?}",
        output.reason
    );
    assert_checker_accepts(&value, &output);
}

#[test]
fn an_alns_timeout_after_a_failed_greedy_is_not_found_in_time() {
    let mut first = tiny_place("First", 60.0, 0.0);
    first["windows"] = serde_json::json!({"1": [[480.0, 540.0]]});
    let mut second = tiny_place("Second", 60.0, 0.0);
    second["windows"] = serde_json::json!({"1": [[480.0, 540.0]]});
    let instance = tiny_instance(720.0, vec![first, second]);
    let mut config = solver(Method::Alns, 0.3);
    config.diagnosis_time_limit_s = 0.1;
    let output = solve::solve(&instance, &config).unwrap();
    assert_eq!(output.status, OutputStatus::NotFoundInTime);
    assert!(output.plans.is_empty());
    assert_eq!(output.constraint, None);
    assert!(!output.relax.is_empty());
}

#[test]
fn a_day_with_a_positive_stop_and_negative_day_sum_still_counts_for_mu() {
    let mut negative = tiny_place("Negative", 60.0, 0.0);
    negative["values"] = serde_json::json!({"h1": -10.0});
    negative["windows"] = serde_json::json!({"1": [[480.0, 540.0]]});
    let mut positive = tiny_place("Positive", 60.0, 0.0);
    positive["values"] = serde_json::json!({"h1": 5.0});
    positive["windows"] = serde_json::json!({"1": [[540.0, 600.0]]});
    let instance = tiny_instance(720.0, vec![negative, positive]);
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    assert_eq!(
        output.status,
        OutputStatus::Feasible,
        "reason: {:?}",
        output.reason
    );
    assert!(
        output.plans[0].objective.mu < 0.0,
        "day utility must enter mu"
    );
    assert_checker_accepts(&instance, &output);
}

#[test]
fn not_found_in_time_still_offers_a_budget_option() {
    // The mandatory fee + lodging fit the budget, so this is not a static proof; travel
    // cost makes every plan exceed it, and the diagnosis finds the budget that works.
    let mut value = tiny_instance(720.0, vec![tiny_place("Need a ride", 60.0, 0.0)]);
    value["places"][1]["lat"] = serde_json::json!(0.01);
    value["travel"]["modes"]["walk"]["cost_per_km"] = serde_json::json!(1.0);
    value["config"]["money_budget"] = serde_json::json!(0.5);
    value["lodging_cost"] = serde_json::json!({"base": 0.0});
    let output = solve::solve(&value, &solver(Method::Alns, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::NotFoundInTime);
    assert!(output.plans.is_empty());
    assert_eq!(output.constraint, None, "not_found must not claim a cause");
    assert_eq!(output.relax[0].field, "budget_vnd");
    assert!(output.relax[0].to.unwrap() > 500);
    assert!(output.metadata.iterations.is_some());

    let mut no_time = solver(Method::Alns, 5.0);
    no_time.diagnosis_time_limit_s = 0.000001;
    let timed = solve::solve(&value, &no_time).unwrap();
    assert_eq!(timed.status, OutputStatus::NotFoundInTime);
    assert!(
        timed.relax.is_empty(),
        "expired diagnosis deadline stops advice"
    );
}

#[test]
fn a_real_no_plan_run_keeps_its_relaxation_advice_inside_the_total() {
    let mut instance = seed_instance();
    instance["party"]["max_leg_minutes"] = serde_json::json!(1.0);
    for place in instance["places"].as_array_mut().unwrap() {
        if place["kind"] == "poi" {
            place["mandatory"] = serde_json::json!(true);
            break;
        }
    }
    let mut config = solver(Method::Alns, 0.5);
    config.diagnosis_time_limit_s = 0.2;
    let started = Instant::now();
    let output = solve::solve(&instance, &config).unwrap();
    assert_eq!(output.status, OutputStatus::NotFoundInTime);
    assert!(output.plans.is_empty());
    assert!(
        !output.relax.is_empty(),
        "diagnosis advice survives the reserve"
    );
    assert_eq!(output.relax[0].field, "max_leg_minutes");
    assert!(started.elapsed().as_secs_f64() <= 0.8);
}

#[test]
fn mandatory_retry_does_not_run_far_past_a_tight_limit() {
    let mut instance = seed_instance();
    let mut marked = 0;
    for place in instance["places"].as_array_mut().unwrap() {
        if place["kind"] == "poi" && marked < 20 {
            place["mandatory"] = serde_json::json!(true);
            place["duration"] = serde_json::json!(45.0);
            place["fee"] = serde_json::json!(0.0);
            marked += 1;
        }
    }
    let mut config = solver(Method::Alns, 0.05);
    config.diagnosis_time_limit_s = 0.01;
    config.mandatory_max_nodes = 2000;
    let started = Instant::now();
    let output = solve::solve(&instance, &config).unwrap();
    assert!(
        output.status != OutputStatus::Feasible,
        "20 tight required stops do not fit two days"
    );
    assert!(
        started.elapsed().as_secs_f64() < 0.5,
        "retry must respect the attempt limit: {:.2}s",
        started.elapsed().as_secs_f64()
    );
}

fn recovery_instance() -> serde_json::Value {
    let mut instance = tiny_instance(
        720.0,
        vec![
            serde_json::json!({
                "id": "long", "name": "Long walk", "kind": "poi", "lat": 0.0, "lon": 0.0,
                "duration": 10.0, "fee": 0.0, "fee_kind": "shared", "mandatory": true,
                "windows": {"1": [[480.0, 1200.0]]}, "values": {"h1": 1.0}, "fatigue": 100.0,
            }),
            serde_json::json!({
                "id": "meal", "name": "Lunch", "kind": "poi", "lat": 0.0, "lon": 0.0,
                "duration": 10.0, "fee": 0.0, "fee_kind": "shared", "mandatory": true,
                "windows": {"1": [[480.0, 1200.0]]}, "values": {"h1": 1.0},
                "fatigue": -80.0, "recovers": true, "recovery_cap": 80.0,
            }),
        ],
    );
    instance["party"]["fatigue_limit"] = serde_json::json!({"h1": 60.0});
    instance
}

#[test]
fn a_meal_before_a_long_walk_is_feasible_and_at_the_end_is_not() {
    let instance = recovery_instance();
    let inst = parsed_instance(&instance);
    let s = Searcher::new(&inst);
    let base = inst.start_base;
    let long = inst.place_index["long"];
    let meal = inst.place_index["meal"];
    let before = s.evaluate(&inst, &[vec![meal, long]], &[base]);
    assert!(
        before.feasible,
        "lunch first keeps the running peak inside the limit"
    );
    let after = s.evaluate(&inst, &[vec![long, meal]], &[base]);
    assert!(
        !after.feasible,
        "a meal at the end cannot erase an earlier peak"
    );
    let mut exact = solver(Method::Exact, 5.0);
    exact.max_days = 7;
    let output = solve::solve(&instance, &exact).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible, "{output:?}");
    let first = &output.plans[0].days[0].visits[0];
    assert_eq!(
        first.place_id, "meal",
        "the solver puts lunch before the long walk"
    );
}

#[test]
fn recovery_fatigue_must_stay_behind_its_cap_and_flag() {
    let base = recovery_instance();
    let mut too_big = base.clone();
    for place in too_big["places"].as_array_mut().unwrap() {
        if place["id"] == "meal" {
            place["fatigue"] = serde_json::json!(-81.0);
        }
    }
    assert!(Instance::load_json(&serde_json::to_string(&too_big).unwrap()).is_err());

    let mut unflagged = base.clone();
    for place in unflagged["places"].as_array_mut().unwrap() {
        if place["id"] == "meal" {
            place["recovers"] = serde_json::json!(false);
        }
    }
    assert!(Instance::load_json(&serde_json::to_string(&unflagged).unwrap()).is_err());

    let mut positive = base;
    for place in positive["places"].as_array_mut().unwrap() {
        if place["id"] == "meal" {
            place["fatigue"] = serde_json::json!(5.0);
        }
    }
    assert!(Instance::load_json(&serde_json::to_string(&positive).unwrap()).is_err());

    let mut malformed = recovery_instance();
    for place in malformed["places"].as_array_mut().unwrap() {
        if place["id"] == "long" {
            place["fatigue"] = serde_json::json!({"h1": "heavy"});
        }
    }
    assert!(Instance::load_json(&serde_json::to_string(&malformed).unwrap()).is_err());

    let mut unknown_member = recovery_instance();
    for place in unknown_member["places"].as_array_mut().unwrap() {
        if place["id"] == "long" {
            place["fatigue"] = serde_json::json!({"h9": 30.0});
        }
    }
    assert!(Instance::load_json(&serde_json::to_string(&unknown_member).unwrap()).is_err());
}

#[test]
fn fatigue_limit_and_normalizers_refuse_unknown_member_ids() {
    let mut bad_limit = recovery_instance();
    bad_limit["party"]["fatigue_limit"] = serde_json::json!({"h1": 60.0, "h9": 30.0});
    assert!(
        Instance::load_json(&serde_json::to_string(&bad_limit).unwrap()).is_err(),
        "fatigue_limit keys must be member ids"
    );

    let mut bad_normalizer = recovery_instance();
    bad_normalizer["party"]["normalizers"] = serde_json::json!({"h1": 1.0, "h9": 1.0});
    assert!(
        Instance::load_json(&serde_json::to_string(&bad_normalizer).unwrap()).is_err(),
        "normalizer keys must be member ids"
    );
}

/// Base and "near" on one bank, "across" 550 m away in a straight line on the other one.
fn river_instance(matrix: serde_json::Value, matrix_km: serde_json::Value) -> serde_json::Value {
    let mut near = tiny_place("near", 60.0, 0.0);
    near["lat"] = serde_json::json!(0.001);
    let mut across = tiny_place("across", 60.0, 0.0);
    across["lat"] = serde_json::json!(0.005);
    let mut value = tiny_instance(720.0, vec![near, across]);
    value["travel"]["matrix"] = matrix;
    value["travel"]["matrix_km"] = matrix_km;
    value
}

#[test]
fn a_plan_follows_the_road_over_the_bridge_and_not_the_straight_line() {
    let pairs = |near: f64, bridge: f64| {
        serde_json::json!({"walk": {
            "base|near": near, "near|base": near,
            "base|across": bridge, "across|base": bridge,
            "near|across": bridge, "across|near": bridge,
        }})
    };
    let instance = river_instance(pairs(2.0, 100.0), pairs(0.15, 7.5));
    for method in [Method::Greedy, Method::Local, Method::Alns, Method::Exact] {
        let output = solve::solve(&instance, &solver(method, 10.0)).unwrap();
        assert_eq!(output.status, OutputStatus::Feasible, "{method:?}");
        assert_checker_accepts(&instance, &output);
        // base-near-across-base or its reverse: one short leg and the bridge twice.
        let travel = output.plans[0].objective.travel_minutes;
        assert!((travel - 202.0).abs() < 1e-6, "{method:?}: {travel}");
    }
}

#[test]
fn a_pair_without_a_road_is_never_travelled() {
    // "across" can be reached from "near" only, and left towards the base only.
    let mut instance = river_instance(
        serde_json::json!({"walk": {
            "base|near": 2.0, "near|base": 2.0, "near|across": 100.0, "across|base": 100.0,
        }}),
        serde_json::json!({"walk": {}}),
    );
    for method in [Method::Greedy, Method::Local, Method::Alns, Method::Exact] {
        let output = solve::solve(&instance, &solver(method, 10.0)).unwrap();
        assert_eq!(output.status, OutputStatus::Feasible, "{method:?}");
        assert_checker_accepts(&instance, &output);
        let order: Vec<&str> = output.plans[0].days[0]
            .visits
            .iter()
            .map(|visit| visit.place_id.as_str())
            .collect();
        assert_eq!(order, ["near", "across"], "{method:?}");
    }

    // Without any way there the required place cannot be planned, however close it looks.
    instance["travel"]["matrix"]["walk"]
        .as_object_mut()
        .unwrap()
        .remove("near|across");
    let output = solve::solve(&instance, &solver(Method::Alns, 2.0)).unwrap();
    assert_ne!(output.status, OutputStatus::Feasible);
}

#[test]
fn the_hourly_factors_of_the_chosen_mode_are_used() {
    let mut place = tiny_place("far", 60.0, 0.0);
    place["lat"] = serde_json::json!(0.02);
    let mut instance = tiny_instance(720.0, vec![place]);
    let mut other = instance["travel"]["modes"]["walk"].clone();
    other["buckets"] = serde_json::json!([[0.0, 1440.0, 2.0]]);
    instance["travel"]["modes"]["motorbike"] = other;
    let minutes = |instance: &serde_json::Value| {
        let output = solve::solve(instance, &solver(Method::Greedy, 2.0)).unwrap();
        assert_checker_accepts(instance, &output);
        output.plans[0].objective.travel_minutes
    };
    let flat = minutes(&instance);
    instance["config"]["travel_mode"] = serde_json::json!("motorbike");
    assert!((minutes(&instance) - 2.0 * flat).abs() < 1e-6);
}

/// Two stops a short walk from the base and one 6 km away, by foot or by car.
fn mixed_instance(members: usize, budget: f64) -> serde_json::Value {
    let spots = [("base", 0.0), ("near", 0.5), ("next", 0.8), ("far", 6.0)];
    let mut places = Vec::new();
    let (mut walk, mut car, mut km) = (json_map(), json_map(), json_map());
    for (id, at) in spots {
        if id != "base" {
            places.push(tiny_place(id, 60.0, 0.0));
        }
        for (other, to) in spots {
            if id != other {
                let length = f64::abs(at - to);
                let pair = format!("{id}|{other}");
                walk.insert(pair.clone(), serde_json::json!(length * 60.0 / 4.5));
                car.insert(pair.clone(), serde_json::json!(length * 60.0 / 20.0));
                km.insert(pair, serde_json::json!(length));
            }
        }
    }
    let mut value = tiny_instance(720.0, places);
    value["config"]["money_budget"] = serde_json::json!(budget);
    value["config"]["leg_modes"] = serde_json::json!(["walk", "car"]);
    value["travel"]["modes"]["walk"]["max_minutes"] = serde_json::json!(30.0);
    value["travel"]["modes"]["car"] = serde_json::json!({
        "speed_kmh": 20.0, "base_fare": 28.473, "base_km": 2.0, "cost_per_km": 9.818,
        "cost_per_min": 0.442, "ride_fee": 9.0, "seats": 4, "fatigue_per_min": 0.3,
        "buckets": [[0.0, 1440.0, 1.0]],
        "fare_buckets": [[0.0, 540.0, 1.5], [540.0, 1440.0, 1.0]],
    });
    value["travel"]["matrix"] = serde_json::json!({"walk": walk, "car": car});
    value["travel"]["matrix_km"] = serde_json::json!({"walk": km.clone(), "car": km});
    let first = value["party"]["members"][0].clone();
    let ids: Vec<String> = (1..=members).map(|n| format!("h{n}")).collect();
    value["party"]["members"] = ids
        .iter()
        .map(|id| serde_json::json!({"id": id, "weight": first["weight"]}))
        .collect();
    for place in value["places"].as_array_mut().unwrap() {
        let worth = if place["kind"] == "base" { 0.0 } else { 1.0 };
        place["values"] = ids
            .iter()
            .map(|id| (id.clone(), serde_json::json!(worth)))
            .collect();
        place["fatigue"] = serde_json::json!(0.0);
    }
    value["party"]["normalizers"] = serde_json::json!({});
    value["party"]["fatigue_limit"] = serde_json::json!({});
    value
}

fn json_map() -> serde_json::Map<String, serde_json::Value> {
    serde_json::Map::new()
}

/// (place or "base" for the way back, mode) of every leg of the first day.
fn legs(output: &harmotrek_worker::contract::Output) -> Vec<(String, String)> {
    let day = &output.plans[0].days[0];
    day.visits
        .iter()
        .map(|visit| (visit.place_id.clone(), visit.travel.mode.clone()))
        .chain([("base".to_string(), day.return_travel.mode.clone())])
        .collect()
}

/// The fare of `mixed_instance` for one car that leaves after nine.
fn car_fare(km: f64) -> f64 {
    let beyond = km - 2.0;
    28.473 + 9.818 * beyond + 0.442 * beyond * 3.0 + 9.0
}

#[test]
fn a_far_stop_is_reached_by_car_and_the_near_ones_on_foot() {
    let instance = mixed_instance(2, 1000.0);
    for method in [Method::Greedy, Method::Local, Method::Alns] {
        let output = solve::solve(&instance, &solver(method, 5.0)).unwrap();
        assert_eq!(output.status, OutputStatus::Feasible, "{method:?}");
        assert_checker_accepts(&instance, &output);
        let legs = legs(&output);
        assert_eq!(legs.len(), 4, "{method:?}: {legs:?}");
        for (index, (to, mode)) in legs.iter().enumerate() {
            let from_far = index > 0 && legs[index - 1].0 == "far";
            let expected = if to == "far" || from_far {
                "car"
            } else {
                "walk"
            };
            assert_eq!(mode, expected, "{method:?}: {legs:?}");
        }
    }
}

#[test]
fn six_people_pay_for_two_cars() {
    let mut instance = mixed_instance(6, 1000.0);
    keep_only(&mut instance, "far");
    // Leaving at nine, after the dear hour.
    instance["config"]["day_start_abs"] = serde_json::json!([540.0]);
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    assert_checker_accepts(&instance, &output);
    let lodging = 100.0;
    let expected = lodging + 2.0 * 2.0 * car_fare(6.0);
    let money = output.plans[0].objective.money;
    assert!((money - expected).abs() < 1e-9, "{money} != {expected}");
}

#[test]
fn a_ride_costs_what_its_hour_says() {
    let mut instance = mixed_instance(1, 1000.0);
    keep_only(&mut instance, "far");
    let money = |start: f64| {
        let mut instance = instance.clone();
        instance["config"]["day_start_abs"] = serde_json::json!([start]);
        let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
        assert_checker_accepts(&instance, &output);
        output.plans[0].objective.money
    };
    let extra = 0.5 * (car_fare(6.0) - 9.0);
    assert!((money(480.0) - money(540.0) - extra).abs() < 1e-9);
}

#[test]
fn from_its_day_on_the_fee_is_a_share_of_the_fare() {
    let mut instance = mixed_instance(1, 1000.0);
    keep_only(&mut instance, "far");
    instance["config"]["day_start_abs"] = serde_json::json!([540.0]);
    let money = |from: f64| {
        let mut instance = instance.clone();
        instance["travel"]["modes"]["car"]["fee_share"] = serde_json::json!(0.07);
        instance["travel"]["modes"]["car"]["fee_share_from"] = serde_json::json!(from);
        let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
        assert_checker_accepts(&instance, &output);
        output.plans[0].objective.money
    };
    let lodging = 100.0;
    let metered = car_fare(6.0) - 9.0;
    assert!((money(0.0) - (lodging + 2.0 * metered * 1.07)).abs() < 1e-9);
    assert!((money(1440.0) - (lodging + 2.0 * car_fare(6.0))).abs() < 1e-9);
}

#[test]
fn a_ride_that_the_budget_cannot_pay_is_walked() {
    let lodging = 100.0;
    let mut instance = mixed_instance(1, lodging + 40.0);
    keep_only(&mut instance, "far");
    instance["travel"]["modes"]["walk"] = serde_json::json!({
        "speed_kmh": 4.5, "fatigue_per_min": 0.0, "buckets": [[0.0, 1440.0, 3.0]],
    });
    let output = solve::solve(&instance, &solver(Method::Alns, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible);
    assert_checker_accepts(&instance, &output);
    assert!(legs(&output).iter().all(|(_, mode)| mode == "walk"));
    assert_eq!(output.plans[0].objective.money, lodging);
}

/// One optional stop 6 km away, with a budget that pays the hotel and little more.
fn far_stop_without_ride_money(fee: f64) -> serde_json::Value {
    let mut instance = mixed_instance(1, 110.0);
    keep_only(&mut instance, "far");
    for place in instance["places"].as_array_mut().unwrap() {
        if place["id"] == "far" {
            place["mandatory"] = serde_json::json!(false);
            place["fee"] = serde_json::json!(fee);
        }
    }
    instance
}

#[test]
fn a_day_the_walking_cap_would_leave_empty_gets_marked_long_walks() {
    let instance = far_stop_without_ride_money(0.0);
    for method in [Method::Greedy, Method::Local, Method::Alns] {
        let output = solve::solve(&instance, &solver(method, 5.0)).unwrap();
        assert_eq!(output.status, OutputStatus::Feasible, "{method:?}");
        assert_checker_accepts(&instance, &output);
        let day = &output.plans[0].days[0];
        assert_eq!(day.visits.len(), 1, "{method:?}");
        assert!(day.visits[0].travel.long && day.return_travel.long);
    }

    // With money for the ride nobody walks that far.
    let mut rich = instance.clone();
    rich["config"]["money_budget"] = serde_json::json!(1000.0);
    let output = solve::solve(&rich, &solver(Method::Alns, 5.0)).unwrap();
    assert!(legs(&output).iter().all(|(_, mode)| mode == "car"));

    // A second day nothing is open on stays empty, and that is no reason to walk far on the first.
    rich["config"]["days"] = serde_json::json!(2);
    rich["config"]["day_start_abs"] = serde_json::json!([480.0, 1920.0]);
    rich["config"]["day_budget"] = serde_json::json!([720.0, 720.0]);
    let output = solve::solve(&rich, &solver(Method::Alns, 5.0)).unwrap();
    assert_checker_accepts(&rich, &output);
    assert!(output.plans[0].days.iter().any(|day| day.visits.is_empty()));
    assert!(output.plans[0].days.iter().all(|day| {
        !day.return_travel.long && day.visits.iter().all(|visit| !visit.travel.long)
    }));
}

#[test]
fn a_required_stop_the_budget_pays_no_ride_to_is_walked_to() {
    let mut instance = far_stop_without_ride_money(0.0);
    for place in instance["places"].as_array_mut().unwrap() {
        if place["id"] == "far" {
            place["mandatory"] = serde_json::json!(true);
        }
    }
    for method in [Method::Greedy, Method::Local, Method::Alns] {
        let started = Instant::now();
        let output = solve::solve(&instance, &solver(method, 5.0)).unwrap();
        assert_eq!(output.status, OutputStatus::Feasible, "{method:?}");
        assert!(started.elapsed().as_secs_f64() < 5.5, "{method:?}");
        assert_checker_accepts(&instance, &output);
        let day = &output.plans[0].days[0];
        assert!(day.visits[0].travel.long && day.return_travel.long);
    }
}

#[test]
fn a_trip_without_any_stop_is_not_called_found() {
    // The entrance fee alone is above what the hotel leaves.
    let mut instance = far_stop_without_ride_money(50.0);
    let output = solve::solve(&instance, &solver(Method::Alns, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::NotFoundInTime);
    assert!(output.plans.is_empty() && output.reason.is_some());
    assert_checker_accepts(&instance, &output);

    // With one way of travelling it is the same answer.
    let config = instance["config"].as_object_mut().unwrap();
    config.remove("leg_modes");
    let output = solve::solve(&instance, &solver(Method::Alns, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::NotFoundInTime);
    assert!(output.plans.is_empty() && output.reason.is_some());
    assert_checker_accepts(&instance, &output);
}

// The rest of today starts where the group is: with nothing left that fits, going back is still an answer.
#[test]
fn a_trip_without_any_stop_that_starts_away_from_the_hotel_goes_back() {
    let mut instance = far_stop_without_ride_money(50.0);
    let mut here = instance["places"][0].clone();
    here["id"] = "here".into();
    instance["places"].as_array_mut().unwrap().push(here);
    instance["start_base"] = "here".into();
    for matrices in ["matrix", "matrix_km"] {
        for mode in ["walk", "car"] {
            let roads = instance["travel"][matrices][mode]
                .as_object_mut()
                .unwrap();
            roads.insert("here|base".into(), 1.0.into());
            roads.insert("here|far".into(), 1.0.into());
        }
    }
    // One way of travelling, and a mixed trip.
    for mixed in [true, false] {
        if !mixed {
            instance["config"]
                .as_object_mut()
                .unwrap()
                .remove("leg_modes");
        }
        let output = solve::solve(&instance, &solver(Method::Alns, 5.0)).unwrap();
        assert_eq!(output.status, OutputStatus::Feasible, "mixed: {mixed}");
        assert!(output.plans[0].days[0].visits.is_empty());
        assert_checker_accepts(&instance, &output);
    }
}

#[test]
fn a_pair_without_a_road_in_one_mode_is_travelled_in_the_other() {
    let mut instance = mixed_instance(1, 1000.0);
    keep_only(&mut instance, "far");
    instance["travel"]["matrix"]["car"]
        .as_object_mut()
        .unwrap()
        .remove("base|far");
    instance["travel"]["modes"]["walk"]["max_minutes"] = serde_json::json!(80.0);
    instance["travel"]["matrix"]["car"]["far|base"] = serde_json::json!(1.0);
    let output = solve::solve(&instance, &solver(Method::Greedy, 5.0)).unwrap();
    assert_checker_accepts(&instance, &output);
    let modes: Vec<String> = legs(&output).into_iter().map(|(_, mode)| mode).collect();
    assert_eq!(modes, ["walk", "car"]);
}

#[test]
fn an_own_vehicle_is_used_all_day_and_only_on_its_days() {
    let mut instance = mixed_instance(5, 1000.0);
    // The first day has room for the far stop only, so the others wait for the second one.
    instance["config"]["days"] = serde_json::json!(2);
    instance["config"]["day_start_abs"] = serde_json::json!([480.0, 1920.0]);
    instance["config"]["day_budget"] = serde_json::json!([100.0, 720.0]);
    instance["config"]["day_vehicles"] = serde_json::json!({"1": "own_car"});
    instance["travel"]["modes"]["own_car"] = serde_json::json!({
        "speed_kmh": 20.0, "cost_per_km": 1.5, "seats": 5, "roads": "car",
        "fatigue_per_min": 0.3, "buckets": [[0.0, 1440.0, 1.0]],
    });
    for place in instance["places"].as_array_mut().unwrap() {
        let far = place["id"] == "far";
        place["windows"] = if far {
            serde_json::json!({"1": [[480.0, 1200.0]]})
        } else {
            serde_json::json!({"2": [[1920.0, 2640.0]]})
        };
    }
    let output = solve::solve(&instance, &solver(Method::Alns, 5.0)).unwrap();
    assert_eq!(output.status, OutputStatus::Feasible, "{:?}", output.reason);
    assert_checker_accepts(&instance, &output);
    let modes = |day: usize| -> Vec<&str> {
        let day = &output.plans[0].days[day];
        day.visits
            .iter()
            .map(|visit| visit.travel.mode.as_str())
            .chain([day.return_travel.mode.as_str()])
            .collect()
    };
    assert_eq!(modes(0), ["own_car", "own_car"]);
    assert_eq!(modes(1), ["walk", "walk", "walk"]);
    // 12 km of fuel for one car, and two nights.
    assert!((output.plans[0].objective.money - (200.0 + 12.0 * 1.5)).abs() < 1e-9);
    assert!(solve::solve(&instance, &solver(Method::Exact, 5.0)).is_err());
}

fn keep_only(instance: &mut serde_json::Value, id: &str) {
    instance["places"]
        .as_array_mut()
        .unwrap()
        .retain(|place| place["kind"] == "base" || place["id"] == id);
}

/// One place in an empty day makes that day the weakest (μ), so no single insertion starts it,
/// although the day filled is worth more.
#[test]
fn no_day_stays_empty_when_filling_it_is_worth_more() {
    let mut value = seed_instance();
    value["config"]["lambda_day"] = serde_json::json!(5.0);
    value["config"]["day_max_stops"] = serde_json::json!([3, 3]);
    let instance = parsed_instance(&value);
    let (_, _, eval) = search::greedy_solve(&instance, 1, 2000);
    assert!(eval.feasible);
    assert!(
        eval.days.iter().all(|day| !day.visits.is_empty()),
        "visits per day: {:?}",
        eval.days
            .iter()
            .map(|day| day.visits.len())
            .collect::<Vec<_>>()
    );
}
