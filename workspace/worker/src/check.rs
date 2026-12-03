//! Independent feasibility check of a solver plan.
//!
//! Replays the SPEC_CORE constraints F1–F8 over the plan's *own reported times* instead
//! of trusting the search-time evaluator (the report promises that every phương án
//! reaching the user was checked). It shares no code with `solver`: it re-parses the
//! instance, re-derives travel times from scratch and re-walks each day.
//!
//! Not checked: F9 diversity (a job emits one plan) and objective self-consistency
//! (see `solve.rs`, which compares the evaluator's figures with the emitted ones).

use serde_json::Value;
use std::collections::{HashMap, HashSet};

use crate::contract::Plan;

const MINUTES_PER_DAY: f64 = 1440.0;
const EARTH_R_KM: f64 = 6371.0088;
/// Timestamp/window replay tolerance (input noise, SPEC_CORE §7 TOL).
const TOL: f64 = 1e-6;
/// Ledger comparisons: money (F5) and running fatigue (F7), SPEC_CORE §7 LEDGER_TOL.
const LEDGER_TOL: f64 = 1e-9;

#[derive(Debug, Clone, PartialEq)]
pub struct Violation {
    /// F1..F8 of SPEC_CORE.
    pub constraint: String,
    pub detail: String,
}

/// The objective re-derived from the plan by the check.
#[derive(Debug, Clone, PartialEq)]
pub struct Derived {
    pub money: f64,
    pub travel_minutes: f64,
    pub l1: f64,
    pub l2: f64,
    pub mu: f64,
    pub nu: f64,
}

struct Mode {
    speed_kmh: f64,
    cost_per_km: f64,
    cost_kind: String,
    fatigue_per_min: f64,
}

struct Place {
    kind: String,
    lat: f64,
    lon: f64,
    duration: f64,
    fee: f64,
    fee_kind: String,
    windows: HashMap<String, Vec<[f64; 2]>>,
    capacity: f64,
    accessible: HashMap<String, bool>,
    mandatory: bool,
    incompatible_with: Vec<String>,
    values: HashMap<String, f64>,
    fatigue: Value,
}

struct Input {
    places: HashMap<String, Place>,
    members: Vec<(String, f64)>,
    normalizers: HashMap<String, f64>,
    fatigue_limits: HashMap<String, f64>,
    days: usize,
    day_start_abs: Vec<f64>,
    day_budget: Vec<f64>,
    money_budget: f64,
    lambda_day: f64,
    lambda_member: f64,
    mode: Mode,
    buckets: Vec<[f64; 3]>,
    matrix: HashMap<String, f64>,
    start_base: String,
    end_base_fixed: Option<String>,
    lodging: HashMap<String, f64>,
}

impl Input {
    fn parse(instance: &Value) -> Result<Input, Vec<Violation>> {
        let mut out: Vec<Violation> = Vec::new();
        let config = &instance["config"];
        let mode_name = config["travel_mode"].as_str().unwrap_or("walk");
        let mode_raw = &instance["travel"]["modes"][mode_name];
        if mode_raw.is_null() {
            out.push(v("SCHEMA", format!("travel mode {mode_name} missing")));
        }
        let mode = Mode {
            speed_kmh: mode_raw["speed_kmh"].as_f64().unwrap_or(0.0),
            cost_per_km: mode_raw["cost_per_km"].as_f64().unwrap_or(0.0),
            cost_kind: mode_raw["cost_kind"].as_str().unwrap_or("flat").to_string(),
            fatigue_per_min: mode_raw["fatigue_per_min"].as_f64().unwrap_or(0.0),
        };
        if mode.speed_kmh <= 0.0 {
            out.push(v("SCHEMA", "travel mode speed must be > 0".into()));
        }

        let mut places = HashMap::new();
        for raw in instance["places"].as_array().cloned().unwrap_or_default() {
            let id = raw["id"].as_str().unwrap_or_default().to_string();
            places.insert(
                id,
                Place {
                    kind: raw["kind"].as_str().unwrap_or("poi").to_string(),
                    lat: raw["lat"].as_f64().unwrap_or(0.0),
                    lon: raw["lon"].as_f64().unwrap_or(0.0),
                    duration: raw["duration"].as_f64().unwrap_or(0.0),
                    fee: raw["fee"].as_f64().unwrap_or(0.0),
                    fee_kind: raw["fee_kind"].as_str().unwrap_or("per_person").to_string(),
                    windows: parse_windows(&raw["windows"]),
                    capacity: raw["capacity"].as_f64().unwrap_or(f64::INFINITY),
                    accessible: parse_bools(&raw["accessible"]),
                    mandatory: raw["mandatory"].as_bool().unwrap_or(false),
                    incompatible_with: raw["incompatible_with"]
                        .as_array()
                        .map(|ids| ids.iter().filter_map(|i| i.as_str().map(str::to_string)).collect())
                        .unwrap_or_default(),
                    values: parse_numbers(&raw["values"]),
                    fatigue: raw.get("fatigue").cloned().unwrap_or(Value::Null),
                },
            );
        }

        let members = instance["party"]["members"]
            .as_array()
            .map(|list| {
                list.iter()
                    .filter_map(|m| Some((m["id"].as_str()?.to_string(), m["weight"].as_f64()?)))
                    .collect()
            })
            .unwrap_or_default();
        let start_base = instance["start_base"].as_str().unwrap_or_default().to_string();
        if !places.contains_key(&start_base) {
            out.push(v("SCHEMA", format!("start_base {start_base} is not a place")));
        }
        let end_base_fixed = instance["end_base_fixed"].as_str().map(str::to_string);

        let input = Input {
            places,
            members,
            normalizers: parse_numbers(&instance["party"]["normalizers"]),
            fatigue_limits: parse_numbers(&instance["party"]["fatigue_limit"]),
            days: config["days"].as_u64().unwrap_or(0) as usize,
            day_start_abs: parse_numbers_list(&config["day_start_abs"]),
            day_budget: parse_numbers_list(&config["day_budget"]),
            money_budget: config["money_budget"].as_f64().unwrap_or(0.0),
            lambda_day: config["lambda_day"].as_f64().unwrap_or(0.0),
            lambda_member: config["lambda_member"].as_f64().unwrap_or(0.0),
            mode,
            buckets: config_buckets(&instance["travel"]["buckets"]),
            matrix: parse_numbers(&instance["travel"]["matrix"]),
            start_base,
            end_base_fixed,
            lodging: parse_numbers(&instance["lodging_cost"]),
        };
        if !out.is_empty() {
            return Err(out);
        }
        if input.days == 0
            || input.day_start_abs.len() != input.days
            || input.day_budget.len() != input.days
            || input.members.is_empty()
            || input.buckets.is_empty()
        {
            return Err(vec![v("SCHEMA", "instance config is incomplete".into())]);
        }
        Ok(input)
    }

    fn normalizer(&self, member_id: &str) -> f64 {
        *self.normalizers.get(member_id).unwrap_or(&1.0)
    }

    /// Base travel minutes at full speed; the matrix stores minutes (SPEC_CORE §2 rev 2).
    fn base_time_min(&self, from_id: &str, to_id: &str) -> f64 {
        if let Some(override_min) = self.matrix.get(&format!("{from_id}|{to_id}")) {
            return *override_min;
        }
        let (Some(from), Some(to)) = (self.places.get(from_id), self.places.get(to_id)) else {
            return f64::NAN;
        };
        haversine_km(from.lat, from.lon, to.lat, to.lon) * 60.0 / self.mode.speed_kmh
    }

    /// Exact traversal minutes under a time-of-day speed profile (SPEC_CORE §2).
    fn travel_min(&self, from_id: &str, to_id: &str, depart_abs: f64) -> f64 {
        let mut remaining = self.base_time_min(from_id, to_id);
        if remaining.is_nan() {
            return f64::NAN;
        }
        let mut clock = depart_abs;
        let mut elapsed = 0.0;
        for _ in 0..100 {
            let tod = clock.rem_euclid(MINUTES_PER_DAY);
            let bucket = self.buckets.iter().find(|[start, end, _]| *start <= tod && tod < *end);
            let Some([_, end, factor]) = bucket else { return f64::NAN };
            let span = end - tod;
            let coverable = span / factor;
            if coverable >= remaining - 1e-12 {
                return elapsed + remaining * factor;
            }
            remaining -= coverable;
            elapsed += span;
            clock += span;
        }
        f64::NAN
    }

    fn fatigue_per_min(&self) -> f64 {
        self.mode.fatigue_per_min
    }

    fn arc_cost(&self, from_id: &str, to_id: &str) -> f64 {
        let (Some(from), Some(to)) = (self.places.get(from_id), self.places.get(to_id)) else {
            return 0.0;
        };
        // A matrix override stores minutes: its implied kilometres are minutes × speed.
        let km = match self.matrix.get(&format!("{from_id}|{to_id}")) {
            Some(minutes) => minutes * self.mode.speed_kmh / 60.0,
            None => haversine_km(from.lat, from.lon, to.lat, to.lon),
        };
        let multiplier = if self.mode.cost_kind == "flat" { 1.0 } else { self.members.len() as f64 };
        self.mode.cost_per_km * km * multiplier
    }
}

fn haversine_km(lat1: f64, lon1: f64, lat2: f64, lon2: f64) -> f64 {
    let (la1, la2) = (lat1.to_radians(), lat2.to_radians());
    let dphi = la2 - la1;
    let dlmb = (lon2 - lon1).to_radians();
    let h = (dphi / 2.0).sin().powi(2) + la1.cos() * la2.cos() * (dlmb / 2.0).sin().powi(2);
    2.0 * EARTH_R_KM * h.sqrt().asin()
}

fn parse_numbers(raw: &Value) -> HashMap<String, f64> {
    raw.as_object()
        .map(|map| map.iter().filter_map(|(k, v)| Some((k.clone(), v.as_f64()?))).collect())
        .unwrap_or_default()
}

fn parse_bools(raw: &Value) -> HashMap<String, bool> {
    raw.as_object()
        .map(|map| map.iter().filter_map(|(k, v)| Some((k.clone(), v.as_bool()?))).collect())
        .unwrap_or_default()
}

fn parse_numbers_list(raw: &Value) -> Vec<f64> {
    raw.as_array()
        .map(|items| items.iter().filter_map(Value::as_f64).collect())
        .unwrap_or_default()
}

fn config_buckets(raw: &Value) -> Vec<[f64; 3]> {
    raw.as_array()
        .map(|items| {
            items
                .iter()
                .filter_map(|entry| {
                    let triple = entry.as_array()?;
                    Some([triple.first()?.as_f64()?, triple.get(1)?.as_f64()?, triple.get(2)?.as_f64()?])
                })
                .collect()
        })
        .unwrap_or_default()
}

fn parse_windows(raw: &Value) -> HashMap<String, Vec<[f64; 2]>> {
    raw.as_object()
        .map(|map| {
            map.iter()
                .map(|(day, list)| {
                    let windows = list
                        .as_array()
                        .map(|items| {
                            items
                                .iter()
                                .filter_map(|w| {
                                    let pair = w.as_array()?;
                                    Some([pair.first()?.as_f64()?, pair.get(1)?.as_f64()?])
                                })
                                .collect()
                        })
                        .unwrap_or_default();
                    (day.clone(), windows)
                })
                .collect()
        })
        .unwrap_or_default()
}

fn v(constraint: &str, detail: String) -> Violation {
    Violation { constraint: constraint.into(), detail }
}

/// Replays SPEC_CORE F1–F8 for one plan; `Ok` gives the re-derived objective.
pub fn check(instance: &Value, plan: &Plan) -> Result<Derived, Vec<Violation>> {
    let input = Input::parse(instance)?;
    let mut out: Vec<Violation> = Vec::new();

    if plan.days.len() != input.days {
        out.push(v("F1", format!("expected {} days, plan has {}", input.days, plan.days.len())));
    }
    for (index, day) in plan.days.iter().enumerate() {
        if day.day as usize != index + 1 {
            out.push(v("F1", format!("day at position {} is numbered {}", index + 1, day.day)));
        }
    }

    // F1: every visit is a poi, visited once.
    let mut seen: HashSet<&str> = HashSet::new();
    for day in &plan.days {
        for visit in &day.visits {
            match input.places.get(&visit.place_id) {
                None => out.push(v("F1", format!("unknown place {}", visit.place_id))),
                Some(p) if p.kind != "poi" => {
                    out.push(v("F1", format!("non-poi {} scheduled as a visit", visit.place_id)))
                }
                Some(_) if !seen.insert(visit.place_id.as_str()) => {
                    out.push(v("F1", format!("place {} visited twice", visit.place_id)))
                }
                Some(_) => {}
            }
        }
    }

    let mut money = 0.0;
    let mut travel_minutes = 0.0;
    let mut day_utilities: Vec<(bool, f64)> = Vec::new();
    let mut member_values: Vec<f64> = vec![0.0; input.members.len()];
    let mut prev_end_base = input.start_base.clone();

    for day in &plan.days {
        // F2: the chain of bases.
        if day.start_base != prev_end_base {
            out.push(v(
                "F2",
                format!(
                    "day {} starts at {} where the previous day ended at {}",
                    day.day, day.start_base, prev_end_base
                ),
            ));
        }
        match input.places.get(&day.end_base) {
            Some(p) if p.kind == "base" => {}
            _ => out.push(v("F2", format!("day {}: end base {} is not a base", day.day, day.end_base))),
        }
        if let Some(fixed) = &input.end_base_fixed {
            if &day.end_base != fixed {
                out.push(v("F2", format!("day {}: end base must be {fixed}", day.day)));
            }
        }
        prev_end_base = day.end_base.clone();

        let day_no = day.day as usize;
        if day_no == 0 || day_no > input.days {
            continue;
        }
        let a_d = input.day_start_abs[day_no - 1];
        let horizon = a_d + input.day_budget[day_no - 1];
        let mut fatigue = vec![0.0_f64; input.members.len()];
        let mut utility = 0.0;
        let mut has_value = false;
        let mut prev_place = day.start_base.clone();
        let mut prev_depart = a_d;

        for visit in &day.visits {
            let Some(place) = input.places.get(&visit.place_id) else { continue };
            let place_id = &visit.place_id;
            let leg = input.travel_min(&prev_place, &place_id, prev_depart);
            if leg.is_nan() {
                out.push(v("F3", format!("{}: travel time undefined from {}", place_id, prev_place)));
                continue;
            }
            // F3: earliest arrival, day start, a window, departure.
            if visit.arrive < prev_depart + leg - TOL {
                out.push(v(
                    "F3",
                    format!("{}: arrive {} < earliest {}", place_id, visit.arrive, prev_depart + leg),
                ));
            }
            if visit.start < visit.arrive.max(a_d) - TOL {
                out.push(v("F3", format!("{}: start {} before arrival or day start", place_id, visit.start)));
            }
            let windows = place.windows.get(&day_no.to_string()).cloned().unwrap_or_default();
            if !windows
                .iter()
                .any(|[e, l]| *e - TOL <= visit.start && visit.start + place.duration <= l + TOL)
            {
                out.push(v(
                    "F3",
                    format!(
                        "{}: no window covers start {} + duration {} ({windows:?})",
                        place_id, visit.start, place.duration
                    ),
                ));
            }
            if (visit.depart - (visit.start + place.duration)).abs() > TOL {
                out.push(v(
                    "F3",
                    format!(
                        "{}: depart {} != start {} + duration {}",
                        place_id, visit.depart, visit.start, place.duration
                    ),
                ));
            }
            // F6 capacity/accessibility and F7 running peak: the leg, then the stop.
            if input.members.len() as f64 > place.capacity + TOL {
                out.push(v(
                    "F6",
                    format!("{}: capacity {} < party {}", place_id, place.capacity, input.members.len()),
                ));
            }
            for (member_index, (member_id, _)) in input.members.iter().enumerate() {
                if place.accessible.get(member_id).copied().unwrap_or(true) == false {
                    out.push(v("F6", format!("{}: not accessible to {member_id}", place_id)));
                }
                fatigue[member_index] += input.fatigue_per_min() * leg;
                fatigue[member_index] += member_fatigue(&place.fatigue, member_id);
                check_peak(&input, member_id, day.day, fatigue[member_index], "leg and stop", &mut out);
            }
            // F5: fees (per_minute bills the fixed service duration, once per party).
            money += match place.fee_kind.as_str() {
                "per_person" => place.fee * input.members.len() as f64,
                "per_minute" => place.fee * place.duration,
                _ => place.fee,
            };
            let mut group_value = 0.0;
            for (member_index, (member_id, weight)) in input.members.iter().enumerate() {
                let value = place.values.get(member_id).copied().unwrap_or(0.0);
                member_values[member_index] += value;
                group_value += weight * value / input.normalizer(member_id);
            }
            has_value |= group_value > 0.0;
            utility += group_value;
            travel_minutes += leg;
            prev_place = place_id.clone();
            prev_depart = visit.depart;
        }

        // F4: back to the end base inside the horizon, and F7's closing leg.
        let back = input.travel_min(&prev_place, &day.end_base, prev_depart);
        if back.is_nan() {
            out.push(v("F4", format!("day {}: travel time undefined back to {}", day.day, day.end_base)));
        } else {
            travel_minutes += back;
            money += input.arc_cost(&prev_place, &day.end_base);
            for (member_index, (member_id, _)) in input.members.iter().enumerate() {
                fatigue[member_index] += input.fatigue_per_min() * back;
                check_peak(&input, member_id, day.day, fatigue[member_index], "return leg", &mut out);
            }
            if prev_depart + back > horizon + TOL {
                out.push(v(
                    "F4",
                    format!("day {}: return arrival {} > horizon {horizon}", day.day, prev_depart + back),
                ));
            }
        }
        // Fees and travel of the legs into the stops (money counts the whole tour).
        let mut walk_prev = day.start_base.clone();
        for visit in &day.visits {
            money += input.arc_cost(&walk_prev, &visit.place_id);
            walk_prev = visit.place_id.clone();
        }
        money += input.lodging.get(&day.end_base).copied().unwrap_or(0.0);
        day_utilities.push((has_value, utility));
    }

    if money > input.money_budget + LEDGER_TOL {
        out.push(v("F5", format!("money {money:.4} > budget {}", input.money_budget)));
    }
    for (id, place) in &input.places {
        // F8: mandatory coverage and incompatible pairs.
        if place.mandatory && !seen.contains(id.as_str()) {
            out.push(v("F8", format!("mandatory {id} not visited")));
        }
        for other in &place.incompatible_with {
            if seen.contains(id.as_str()) && seen.contains(other.as_str()) {
                out.push(v("F8", format!("incompatible pair {id},{other} both visited")));
            }
        }
    }

    // Objective components (SPEC_CORE §5); only used when no violation was found.
    let v_h: Vec<f64> = input
        .members
        .iter()
        .enumerate()
        .map(|(index, (member_id, _))| member_values[index] / input.normalizer(member_id))
        .collect();
    let mu = finite_min(day_utilities.iter().filter(|(has, _)| *has).map(|(_, u)| *u));
    let nu = finite_min(v_h.iter().copied());
    let l1 = input.members.iter().zip(&v_h).map(|((_, weight), v)| weight * v).sum::<f64>()
        + input.lambda_day * mu
        + input.lambda_member * nu;
    let l2 = money + travel_minutes;

    if out.is_empty() {
        Ok(Derived { money, travel_minutes, l1, l2, mu, nu })
    } else {
        Err(out)
    }
}

fn check_peak(
    input: &Input,
    member_id: &str,
    day: u32,
    running: f64,
    after: &str,
    out: &mut Vec<Violation>,
) {
    if let Some(limit) = input.fatigue_limits.get(member_id) {
        if running > limit + LEDGER_TOL {
            out.push(v(
                "F7",
                format!("member {member_id} day {day}: running fatigue {running:.4} > limit {limit} after the {after}"),
            ));
        }
    }
}

fn member_fatigue(raw: &Value, member_id: &str) -> f64 {
    match raw {
        Value::Number(number) => number.as_f64().unwrap_or(0.0),
        Value::Object(map) => map.get(member_id).and_then(Value::as_f64).unwrap_or(0.0),
        _ => 0.0,
    }
}

fn finite_min(values: impl Iterator<Item = f64>) -> f64 {
    let min = values.fold(f64::INFINITY, f64::min);
    if min.is_finite() {
        min
    } else {
        0.0
    }
}
