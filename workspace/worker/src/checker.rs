//! Independent feasibility checker, ported from the research branch's `spip/checker.py`.
//!
//! It deliberately shares no code path with `solver::eval`: it parses the raw instance and
//! output JSON, re-derives the travel-time function, schedules, budgets, fatigue ledger,
//! diversity and every objective component on its own.

use serde_json::Value;
use std::collections::{HashMap, HashSet};

const EARTH_RADIUS_KM: f64 = 6371.0088;
const MINDAY: f64 = 1440.0;
const TOL: f64 = 1e-6;
const LEDGER_TOL: f64 = 1e-9;
const MAX_LEG_TOL: f64 = 1e-9;
const COVER_EPS: f64 = 1e-12;
const NORM_FLOOR: f64 = 1e-12;
const OBJ_TOL: f64 = 1e-9;
const F9_TOL: f64 = 1e-9;

#[derive(Debug, Clone, PartialEq)]
pub struct Violation {
    pub plan: Option<usize>,
    pub constraint: &'static str,
    pub detail: String,
}

impl Violation {
    fn new(plan: Option<usize>, constraint: &'static str, detail: impl Into<String>) -> Self {
        Violation {
            plan,
            constraint,
            detail: detail.into(),
        }
    }
}

#[derive(Clone)]
struct ModeRec {
    speed_kmh: f64,
    cost_per_km: f64,
    cost_kind: String,
    fatigue_per_min: Value,
    base_fare: f64,
    base_km: f64,
    cost_per_min: f64,
}

impl ModeRec {
    fn fpm_of(&self, member: &str) -> f64 {
        match &self.fatigue_per_min {
            Value::Number(n) => n.as_f64().unwrap_or(0.0),
            Value::Object(map) => map.get(member).and_then(Value::as_f64).unwrap_or(0.0),
            _ => 0.0,
        }
    }
}

#[derive(Clone)]
struct PlaceRec {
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

struct CheckInstance {
    days: usize,
    day_start: Vec<f64>,
    day_budget: Vec<f64>,
    money_budget: f64,
    lambda_day: f64,
    lambda_member: f64,
    mu_day_mode: String,
    night_pins: HashMap<usize, String>,
    mode_id: String,
    modes: HashMap<String, ModeRec>,
    car_modes: HashSet<String>,
    buckets: Vec<(f64, f64, f64)>,
    matrix: HashMap<String, f64>,
    matrix_km: HashMap<String, f64>,
    members: Vec<String>,
    weights: HashMap<String, f64>,
    raw_weight_sum: f64,
    normalizers: HashMap<String, f64>,
    fatigue_limit: HashMap<String, f64>,
    places: HashMap<String, PlaceRec>,
    start_base: String,
    end_base_fixed: Option<String>,
    lodging: HashMap<String, f64>,
    min_diversity: f64,
    k_alternatives: Option<usize>,
    max_leg_minutes: Option<f64>,
}

fn haversine(lat1: f64, lon1: f64, lat2: f64, lon2: f64) -> f64 {
    let p1 = lat1.to_radians();
    let p2 = lat2.to_radians();
    let a = ((lat2 - lat1).to_radians() / 2.0).sin().powi(2)
        + p1.cos() * p2.cos() * ((lon2 - lon1).to_radians() / 2.0).sin().powi(2);
    2.0 * EARTH_RADIUS_KM * a.sqrt().asin()
}

fn opt_num(v: &Value, key: &str) -> Option<f64> {
    v.get(key).and_then(Value::as_f64)
}

fn text<'a>(v: &'a Value, key: &str) -> Option<&'a str> {
    v.get(key).and_then(Value::as_str)
}

fn num_map(v: Option<&Value>) -> HashMap<String, f64> {
    let mut out = HashMap::new();
    if let Some(Value::Object(map)) = v {
        for (k, val) in map {
            if let Some(x) = val.as_f64() {
                out.insert(k.clone(), x);
            }
        }
    }
    out
}

fn flatten_matrix(v: Option<&Value>, mode_id: &str) -> HashMap<String, f64> {
    let mut out = HashMap::new();
    let Some(Value::Object(top)) = v else {
        return out;
    };
    let nested = top.values().next().map(Value::is_object).unwrap_or(false);
    let src = if nested {
        top.get(mode_id).and_then(Value::as_object)
    } else {
        Some(top)
    };
    if let Some(flat) = src {
        for (k, val) in flat {
            if let Some(x) = val.as_f64() {
                out.insert(k.clone(), x);
            }
        }
    }
    out
}

impl CheckInstance {
    fn parse(raw: &Value) -> Result<Self, String> {
        if raw.get("schema").and_then(Value::as_str) != Some("spip-instance/1") {
            return Err("not a spip-instance/1 document".into());
        }
        let config = raw.get("config").ok_or("missing config")?;
        let days = config
            .get("days")
            .and_then(Value::as_u64)
            .ok_or("missing config.days")? as usize;
        let day_start = config
            .get("day_start_abs")
            .and_then(Value::as_array)
            .ok_or("missing config.day_start_abs")?
            .iter()
            .map(|v| v.as_f64().unwrap_or(f64::NAN))
            .collect::<Vec<_>>();
        let day_budget = config
            .get("day_budget")
            .and_then(Value::as_array)
            .ok_or("missing config.day_budget")?
            .iter()
            .map(|v| v.as_f64().unwrap_or(f64::NAN))
            .collect::<Vec<_>>();
        if day_start.len() < days || day_budget.len() < days {
            return Err("config day arrays shorter than days".into());
        }
        let money_budget = opt_num(config, "money_budget").unwrap_or(f64::NAN);
        let lambda_day = opt_num(config, "lambda_day").unwrap_or(0.0);
        let lambda_member = opt_num(config, "lambda_member").unwrap_or(0.0);
        let mu_day_mode = text(config, "mu_day_mode")
            .unwrap_or("used_only")
            .to_string();
        let mut night_pins = HashMap::new();
        if let Some(Value::Object(pins)) = config.get("night_pins") {
            for (d, b) in pins {
                if let (Ok(day), Some(base)) = (d.parse::<usize>(), b.as_str()) {
                    night_pins.insert(day, base.to_string());
                }
            }
        }
        let min_diversity = opt_num(config, "min_diversity").unwrap_or(0.0);
        let k_alternatives = config
            .get("k_alternatives")
            .and_then(Value::as_u64)
            .map(|v| v as usize);
        let mode_id = text(config, "travel_mode")
            .ok_or("missing config.travel_mode")?
            .to_string();

        let travel = raw.get("travel").ok_or("missing travel")?;
        let modes_raw = travel
            .get("modes")
            .and_then(Value::as_object)
            .ok_or("missing travel.modes")?;
        let mut modes = HashMap::new();
        let mut car_modes = HashSet::new();
        for (mid, mm) in modes_raw {
            let speed = opt_num(mm, "speed_kmh").unwrap_or(f64::NAN);
            let rec = ModeRec {
                speed_kmh: speed,
                cost_per_km: opt_num(mm, "cost_per_km").unwrap_or(0.0),
                cost_kind: text(mm, "cost_kind").unwrap_or("flat").to_string(),
                fatigue_per_min: mm.get("fatigue_per_min").cloned().unwrap_or(Value::Null),
                base_fare: opt_num(mm, "base_fare").unwrap_or(0.0),
                base_km: opt_num(mm, "base_km").unwrap_or(0.0),
                cost_per_min: opt_num(mm, "cost_per_min").unwrap_or(0.0),
            };
            if rec.base_fare > 0.0 || rec.cost_per_min > 0.0 {
                car_modes.insert(mid.clone());
            }
            modes.insert(mid.clone(), rec);
        }
        if !modes.contains_key(&mode_id) {
            return Err(format!("travel mode {mode_id} missing"));
        }
        let buckets = travel
            .get("buckets")
            .and_then(Value::as_array)
            .map(|rows| {
                rows.iter()
                    .filter_map(|row| {
                        let r = row.as_array()?;
                        Some((
                            r.first()?.as_f64()?,
                            r.get(1)?.as_f64()?,
                            r.get(2)?.as_f64()?,
                        ))
                    })
                    .collect::<Vec<_>>()
            })
            .unwrap_or_default();
        let matrix = flatten_matrix(travel.get("matrix"), &mode_id);
        let matrix_km = flatten_matrix(travel.get("matrix_km"), &mode_id);

        let party = raw.get("party").ok_or("missing party")?;
        let members_arr = party
            .get("members")
            .and_then(Value::as_array)
            .ok_or("missing party.members")?;
        let mut members = Vec::new();
        let mut weights = HashMap::new();
        let mut raw_weight_sum = 0.0;
        for m in members_arr {
            let mid = text(m, "id").ok_or("member without id")?.to_string();
            let w = opt_num(m, "weight").unwrap_or(1.0);
            weights.insert(mid.clone(), w);
            raw_weight_sum += w;
            members.push(mid);
        }
        let normalizers = num_map(party.get("normalizers"));
        let fatigue_limit = num_map(party.get("fatigue_limit"));
        let max_leg_minutes = opt_num(party, "max_leg_minutes");

        let places_arr = raw
            .get("places")
            .and_then(Value::as_array)
            .ok_or("missing places")?;
        let mut places = HashMap::new();
        for p in places_arr {
            let pid = text(p, "id").ok_or("place without id")?.to_string();
            let mut windows = HashMap::new();
            if let Some(Value::Object(map)) = p.get("windows") {
                for (day, wins) in map {
                    if let Some(arr) = wins.as_array() {
                        windows.insert(
                            day.clone(),
                            arr.iter()
                                .filter_map(|w| {
                                    let r = w.as_array()?;
                                    Some([r.first()?.as_f64()?, r.get(1)?.as_f64()?])
                                })
                                .collect::<Vec<_>>(),
                        );
                    }
                }
            }
            let accessible = p
                .get("accessible")
                .and_then(Value::as_object)
                .map(|map| {
                    map.iter()
                        .filter_map(|(k, v)| v.as_bool().map(|b| (k.clone(), b)))
                        .collect::<HashMap<_, _>>()
                })
                .unwrap_or_default();
            let incompatible_with = p
                .get("incompatible_with")
                .and_then(Value::as_array)
                .map(|arr| {
                    arr.iter()
                        .filter_map(|v| v.as_str().map(str::to_string))
                        .collect()
                })
                .unwrap_or_default();
            places.insert(
                pid,
                PlaceRec {
                    kind: text(p, "kind").unwrap_or("poi").to_string(),
                    lat: opt_num(p, "lat").unwrap_or(f64::NAN),
                    lon: opt_num(p, "lon").unwrap_or(f64::NAN),
                    duration: opt_num(p, "duration").unwrap_or(0.0),
                    fee: opt_num(p, "fee").unwrap_or(0.0),
                    fee_kind: text(p, "fee_kind").unwrap_or("per_person").to_string(),
                    windows,
                    capacity: opt_num(p, "capacity").unwrap_or(f64::INFINITY),
                    accessible,
                    mandatory: p.get("mandatory").and_then(Value::as_bool).unwrap_or(false),
                    incompatible_with,
                    values: num_map(p.get("values")),
                    fatigue: p.get("fatigue").cloned().unwrap_or(Value::Null),
                },
            );
        }
        let start_base = text(raw, "start_base")
            .ok_or("missing start_base")?
            .to_string();
        let end_base_fixed = text(raw, "end_base_fixed").map(str::to_string);
        let lodging = num_map(raw.get("lodging_cost"));
        Ok(CheckInstance {
            days,
            day_start,
            day_budget,
            money_budget,
            lambda_day,
            lambda_member,
            mu_day_mode,
            night_pins,
            mode_id,
            modes,
            car_modes,
            buckets,
            matrix,
            matrix_km,
            members,
            weights,
            raw_weight_sum,
            normalizers,
            fatigue_limit,
            places,
            start_base,
            end_base_fixed,
            lodging,
            min_diversity,
            k_alternatives,
            max_leg_minutes,
        })
    }

    fn base_min(&self, i: &str, j: &str, mode: &ModeRec) -> Result<f64, String> {
        let key = format!("{i}|{j}");
        let default = &self.modes[&self.mode_id];
        let base = if let Some(minutes) = self.matrix.get(&key) {
            *minutes
        } else {
            let a = self
                .places
                .get(i)
                .ok_or_else(|| format!("unknown place {i}"))?;
            let b = self
                .places
                .get(j)
                .ok_or_else(|| format!("unknown place {j}"))?;
            60.0 * haversine(a.lat, a.lon, b.lat, b.lon) / default.speed_kmh
        };
        Ok(base * default.speed_kmh / mode.speed_kmh)
    }

    fn t_min(&self, i: &str, j: &str, tau: f64, mode_id: &str) -> Result<f64, String> {
        let mode = self
            .modes
            .get(mode_id)
            .ok_or_else(|| format!("unknown mode {mode_id}"))?;
        let mut remaining = self.base_min(i, j, mode)?;
        let mut t = tau;
        let mut dur = 0.0;
        for _ in 0..100 {
            let tod = t.rem_euclid(MINDAY);
            let mut matched = false;
            for &(a, b, f) in &self.buckets {
                if a <= tod && tod < b {
                    let span = b - tod;
                    let cover = span / f;
                    if cover >= remaining - COVER_EPS {
                        return Ok(dur + remaining * f);
                    }
                    remaining -= cover;
                    dur += span;
                    t += span;
                    matched = true;
                    break;
                }
            }
            if !matched {
                return Err(format!("bucket gap at tod={tod}"));
            }
        }
        Err("t_min did not converge".into())
    }

    fn statically_infeasible(&self) -> bool {
        let mut ids: Vec<&String> = self.places.keys().collect();
        ids.sort();
        let mandatory: Vec<&PlaceRec> = ids
            .iter()
            .map(|id| &self.places[*id])
            .filter(|p| p.mandatory)
            .collect();
        let n = self.members.len() as f64;
        for p in &mandatory {
            if p.kind != "poi" {
                return true;
            }
            if n > p.capacity + LEDGER_TOL {
                return true;
            }
            if self
                .members
                .iter()
                .any(|m| p.accessible.get(m).copied() == Some(false))
            {
                return true;
            }
            let fits_any_day = (1..=self.days).any(|d| {
                p.windows.get(&d.to_string()).is_some_and(|wins| {
                    wins.iter()
                        .any(|[open, close]| open + p.duration <= close + LEDGER_TOL)
                })
            });
            if !fits_any_day {
                return true;
            }
        }
        for id in &ids {
            let p = &self.places[*id];
            if !p.mandatory {
                continue;
            }
            for q in &p.incompatible_with {
                if self
                    .places
                    .get(q)
                    .map(|other| other.mandatory)
                    .unwrap_or(false)
                {
                    return true;
                }
            }
        }
        let total_duration: f64 = mandatory.iter().map(|p| p.duration).sum();
        let total_budget: f64 = self.day_budget.iter().sum();
        if total_duration > total_budget + LEDGER_TOL {
            return true;
        }
        let fees: f64 = mandatory
            .iter()
            .map(|p| match p.fee_kind.as_str() {
                "per_person" => p.fee * n,
                "per_minute" => p.fee * p.duration,
                _ => p.fee,
            })
            .sum();
        let min_lodging = self
            .places
            .iter()
            .filter(|(_, p)| p.kind == "base")
            .map(|(id, _)| self.lodging.get(id).copied().unwrap_or(0.0))
            .fold(f64::INFINITY, f64::min);
        let lodging = if min_lodging.is_finite() {
            min_lodging * self.days as f64
        } else {
            0.0
        };
        fees + lodging > self.money_budget + LEDGER_TOL
    }

    fn resolve_mode<'a>(
        &'a self,
        requested: Option<&str>,
        context: &str,
        plan_idx: usize,
        day: usize,
        out: &mut Vec<Violation>,
    ) -> (String, &'a ModeRec) {
        let mid = requested.unwrap_or(&self.mode_id);
        if let Some(mode) = self.modes.get(mid) {
            return (mid.to_string(), mode);
        }
        out.push(Violation::new(
            Some(plan_idx),
            "SCHEMA",
            format!("day {day}: unknown {context} {mid:?}"),
        ));
        (self.mode_id.clone(), &self.modes[&self.mode_id])
    }

    fn dist(&self, i: &str, j: &str) -> f64 {
        let key = format!("{i}|{j}");
        if let Some(minutes) = self.matrix.get(&key) {
            let default = &self.modes[&self.mode_id];
            if let Some(real_km) = self.matrix_km.get(&key) {
                return *real_km;
            }
            return *minutes * default.speed_kmh / 60.0;
        }
        let (Some(a), Some(b)) = (self.places.get(i), self.places.get(j)) else {
            return 0.0;
        };
        haversine(a.lat, a.lon, b.lat, b.lon)
    }

    fn booking_cost(&self, legs: &[(f64, f64)], mode: &ModeRec) -> f64 {
        let mut dist = 0.0;
        let mut minutes = 0.0;
        for (d, bm) in legs {
            dist += *d;
            minutes += *bm;
        }
        let mut cost = mode.cost_per_km * (dist - mode.base_km).max(0.0);
        cost += mode.cost_per_min * minutes;
        if dist > 0.0 {
            cost += mode.base_fare;
        }
        cost
    }

    fn visit_fatigue(&self, place: &PlaceRec, member: &str) -> f64 {
        match &place.fatigue {
            Value::Number(n) => n.as_f64().unwrap_or(0.0),
            Value::Object(map) => map.get(member).and_then(Value::as_f64).unwrap_or(0.0),
            _ => 0.0,
        }
    }
}

struct DayResult {
    money: f64,
    travel_min: f64,
    utility: f64,
    has_value: bool,
}

fn booking_runs(leg_modes: &[String], car_modes: &HashSet<String>) -> Vec<(usize, usize)> {
    let mut runs = Vec::new();
    let mut i = 0;
    while i < leg_modes.len() {
        let mode = &leg_modes[i];
        let mut j = i + 1;
        while j < leg_modes.len() && &leg_modes[j] == mode {
            j += 1;
        }
        if car_modes.contains(mode) {
            runs.push((i, j));
        }
        i = j;
    }
    runs
}

impl CheckInstance {
    fn check_day(
        &self,
        plan_idx: usize,
        drec: &Value,
        seen: &mut HashMap<String, usize>,
        out: &mut Vec<Violation>,
        vsum: &mut HashMap<String, f64>,
    ) -> DayResult {
        let mut result = DayResult {
            money: 0.0,
            travel_min: 0.0,
            utility: 0.0,
            has_value: false,
        };
        let Some(day) = drec.get("day").and_then(Value::as_u64).map(|d| d as usize) else {
            out.push(Violation::new(
                Some(plan_idx),
                "F1",
                "day record without a day number",
            ));
            return result;
        };
        if day == 0 || day > self.days {
            out.push(Violation::new(
                Some(plan_idx),
                "F1",
                format!("day {day} out of range 1..={}", self.days),
            ));
            return result;
        }
        let a_d = self.day_start[day - 1];
        let horizon = a_d + self.day_budget[day - 1];
        let visits = drec
            .get("visits")
            .and_then(Value::as_array)
            .cloned()
            .unwrap_or_default();
        let mut fatigue: HashMap<&str, f64> =
            self.members.iter().map(|m| (m.as_str(), 0.0)).collect();
        let start_pid = drec
            .get("start_base")
            .and_then(Value::as_str)
            .unwrap_or(&self.start_base);
        if self.places.get(start_pid).map(|p| p.kind.as_str()) != Some("base") {
            out.push(Violation::new(
                Some(plan_idx),
                "F2",
                format!("day {day}: start base {start_pid} is not a base"),
            ));
        }
        let mut prev_pid = start_pid.to_string();
        let mut prev_dep = a_d;
        let mut leg_modes: Vec<String> = Vec::new();
        let mut leg_dists: Vec<f64> = Vec::new();
        let mut leg_bmins: Vec<f64> = Vec::new();
        let mut day_arc_cost = 0.0;

        let check_leg = |from: &str,
                         to: &str,
                         dep: f64,
                         mode_id: &str,
                         mode: &ModeRec,
                         out: &mut Vec<Violation>,
                         leg_modes: &mut Vec<String>,
                         leg_dists: &mut Vec<f64>,
                         leg_bmins: &mut Vec<f64>,
                         day_arc_cost: &mut f64|
         -> f64 {
            let leg = match self.t_min(from, to, dep, mode_id) {
                Ok(v) => v,
                Err(e) => {
                    out.push(Violation::new(
                        Some(plan_idx),
                        "F3",
                        format!("day {day}: {e}"),
                    ));
                    0.0
                }
            };
            let bmin = match self.base_min(from, to, mode) {
                Ok(v) => v,
                Err(e) => {
                    out.push(Violation::new(
                        Some(plan_idx),
                        "F3",
                        format!("day {day}: {e}"),
                    ));
                    0.0
                }
            };
            let dist = self.dist(from, to);
            leg_modes.push(mode_id.to_string());
            leg_dists.push(dist);
            leg_bmins.push(bmin);
            if !self.car_modes.contains(mode_id) {
                let mult = if mode.cost_kind == "flat" {
                    1.0
                } else {
                    self.members.len() as f64
                };
                *day_arc_cost += mode.cost_per_km * dist * mult;
            }
            if let Some(max) = self.max_leg_minutes
                && leg > max + MAX_LEG_TOL
            {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F3",
                    format!("day {day}: leg {from}->{to} {leg} > max_leg_minutes {max}"),
                ));
            }
            leg
        };

        for rec in &visits {
            let Some(pid) = rec
                .get("place_id")
                .or_else(|| rec.get("place"))
                .and_then(Value::as_str)
            else {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F1",
                    "visit without a place id",
                ));
                continue;
            };
            let Some(place) = self.places.get(pid) else {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F1",
                    format!("unknown place {pid}"),
                ));
                continue;
            };
            if place.kind != "poi" {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F1",
                    format!("non-poi {pid} scheduled as visit"),
                ));
            }
            if seen.contains_key(pid) {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F1",
                    format!("place {pid} visited twice"),
                ));
            }
            seen.insert(pid.to_string(), day);
            let (lmode, mode) = self.resolve_mode(
                rec.get("mode").and_then(Value::as_str),
                "mode",
                plan_idx,
                day,
                out,
            );
            let leg = check_leg(
                &prev_pid,
                pid,
                prev_dep,
                &lmode,
                mode,
                out,
                &mut leg_modes,
                &mut leg_dists,
                &mut leg_bmins,
                &mut day_arc_cost,
            );
            let arrive = rec
                .get("arrive")
                .and_then(Value::as_f64)
                .unwrap_or(f64::NAN);
            let start = rec.get("start").and_then(Value::as_f64).unwrap_or(f64::NAN);
            let depart = rec
                .get("depart")
                .and_then(Value::as_f64)
                .unwrap_or(f64::NAN);
            if !arrive.is_finite() || !start.is_finite() || !depart.is_finite() {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F3",
                    format!("{pid} day {day}: missing or non-finite arrive/start/depart"),
                ));
            }
            if arrive < prev_dep + leg - TOL {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F3",
                    format!(
                        "{pid} day {day}: arrive {arrive} < earliest {}",
                        prev_dep + leg
                    ),
                ));
            }
            if !start.is_finite() || start < arrive.max(a_d) - TOL {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F3",
                    format!("{pid} day {day}: start {start} < max(arrive, day start {a_d})"),
                ));
            }
            let wins = place
                .windows
                .get(&day.to_string())
                .cloned()
                .unwrap_or_default();
            if !start.is_finite()
                || !wins
                    .iter()
                    .any(|[e, l]| *e - TOL <= start && start + place.duration <= *l + TOL)
            {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F3",
                    format!(
                        "{pid} day {day}: no window covers start {start} + dur {} (windows {wins:?})",
                        place.duration
                    ),
                ));
            }
            if !depart.is_finite() || (depart - (start + place.duration)).abs() > TOL {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F3",
                    format!(
                        "{pid} day {day}: depart {depart} != start {start} + duration {}",
                        place.duration
                    ),
                ));
            }
            let offset = rec
                .get("offset")
                .and_then(Value::as_f64)
                .unwrap_or(f64::NAN);
            if !offset.is_finite() || (offset - (start - a_d)).abs() > TOL {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F3",
                    format!("{pid} day {day}: offset {offset} != start {start} - day start {a_d}",),
                ));
            }
            // F7 running ledger: travel leg first, then the stop increment.
            for m in &self.members {
                let f = fatigue.get_mut(m.as_str()).unwrap();
                *f += mode.fpm_of(m) * leg;
                if let Some(limit) = self.fatigue_limit.get(m)
                    && *f > *limit + LEDGER_TOL
                {
                    out.push(Violation::new(
                        Some(plan_idx),
                        "F7",
                        format!(
                            "member {m} day {day}: leg into {pid} raises fatigue to {:.6} > limit {limit}",
                            *f
                        ),
                    ));
                }
            }
            if self.members.len() as f64 > place.capacity + TOL {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F6",
                    format!(
                        "{pid} day {day}: capacity {} < party {}",
                        place.capacity,
                        self.members.len()
                    ),
                ));
            }
            for m in &self.members {
                if place.accessible.get(m).copied() == Some(false) {
                    out.push(Violation::new(
                        Some(plan_idx),
                        "F6",
                        format!("{pid} day {day}: not accessible to {m}"),
                    ));
                }
            }
            match place.fee_kind.as_str() {
                "per_minute" => result.money += place.fee * place.duration,
                "per_person" => result.money += place.fee * self.members.len() as f64,
                _ => result.money += place.fee,
            }
            for m in &self.members {
                let f = fatigue.get_mut(m.as_str()).unwrap();
                *f += self.visit_fatigue(place, m);
                if let Some(limit) = self.fatigue_limit.get(m)
                    && *f > *limit + LEDGER_TOL
                {
                    out.push(Violation::new(
                        Some(plan_idx),
                        "F7",
                        format!(
                            "member {m} day {day}: stop {pid} raises fatigue to {:.6} > limit {limit}",
                            *f
                        ),
                    ));
                }
                let r = self
                    .normalizers
                    .get(m)
                    .copied()
                    .unwrap_or(1.0)
                    .max(NORM_FLOOR);
                *vsum.entry(m.clone()).or_insert(0.0) +=
                    place.values.get(m).copied().unwrap_or(0.0) / r;
            }
            let weight_sum = if self.raw_weight_sum > 0.0 {
                self.raw_weight_sum
            } else {
                1.0
            };
            let place_utility = self
                .members
                .iter()
                .map(|m| {
                    let r = self
                        .normalizers
                        .get(m)
                        .copied()
                        .unwrap_or(1.0)
                        .max(NORM_FLOOR);
                    self.weights.get(m).copied().unwrap_or(0.0)
                        * place.values.get(m).copied().unwrap_or(0.0)
                        / r
                })
                .sum::<f64>()
                / weight_sum;
            result.utility += place_utility;
            if place_utility > 0.0 {
                result.has_value = true;
            }
            result.travel_min += leg;
            prev_pid = pid.to_string();
            prev_dep = depart;
        }

        let Some(end_pid) = drec.get("end_base").and_then(Value::as_str) else {
            out.push(Violation::new(
                Some(plan_idx),
                "F2",
                format!("day {day}: missing end_base"),
            ));
            return result;
        };
        if self.places.get(end_pid).map(|p| p.kind.as_str()) != Some("base") {
            out.push(Violation::new(
                Some(plan_idx),
                "F2",
                format!("day {day}: end base {end_pid} is not a base"),
            ));
        }
        if let Some(pin) = self.night_pins.get(&day)
            && end_pid != pin
        {
            out.push(Violation::new(
                Some(plan_idx),
                "F2",
                format!("day {day}: night pin requires {pin}, got {end_pid}"),
            ));
        }
        let (rmode, return_mode) = self.resolve_mode(
            drec.get("return_mode").and_then(Value::as_str),
            "return_mode",
            plan_idx,
            day,
            out,
        );
        let back = check_leg(
            &prev_pid,
            end_pid,
            prev_dep,
            &rmode,
            return_mode,
            out,
            &mut leg_modes,
            &mut leg_dists,
            &mut leg_bmins,
            &mut day_arc_cost,
        );
        result.travel_min += back;
        let mode = return_mode;
        for m in &self.members {
            let f = fatigue.get_mut(m.as_str()).unwrap();
            *f += mode.fpm_of(m) * back;
            if let Some(limit) = self.fatigue_limit.get(m)
                && *f > *limit + LEDGER_TOL
            {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F7",
                    format!(
                        "member {m} day {day}: return leg raises fatigue to {:.6} > limit {limit}",
                        *f
                    ),
                ));
            }
        }
        if prev_dep + back > horizon + TOL {
            out.push(Violation::new(
                Some(plan_idx),
                "F4",
                format!(
                    "day {day}: return arrival {} > horizon {horizon}",
                    prev_dep + back
                ),
            ));
        }
        for (ra, rb) in booking_runs(&leg_modes, &self.car_modes) {
            let legs: Vec<(f64, f64)> = (ra..rb).map(|i| (leg_dists[i], leg_bmins[i])).collect();
            let mode = &self.modes[&leg_modes[ra]];
            day_arc_cost += self.booking_cost(&legs, mode);
        }
        result.money += day_arc_cost + self.lodging.get(end_pid).copied().unwrap_or(0.0);
        result
    }
}

fn check_plan(
    inst: &CheckInstance,
    plan_idx: usize,
    plan: &Value,
    out: &mut Vec<Violation>,
) -> HashSet<(String, usize)> {
    let mut pair_set = HashSet::new();
    let mut drecs: Vec<&Value> = plan
        .get("days")
        .and_then(Value::as_array)
        .map(|arr| arr.iter().collect())
        .unwrap_or_default();
    drecs.sort_by_key(|d| d.get("day").and_then(Value::as_u64).unwrap_or(0));
    let day_numbers: Vec<u64> = drecs
        .iter()
        .map(|d| d.get("day").and_then(Value::as_u64).unwrap_or(0))
        .collect();
    let expected: Vec<u64> = (1..=inst.days as u64).collect();
    if day_numbers != expected {
        out.push(Violation::new(
            Some(plan_idx),
            "F1",
            format!("days must be exactly 1..{}", inst.days),
        ));
    }
    if let Some(first) = drecs.first() {
        if first.get("start_base").and_then(Value::as_str) != Some(inst.start_base.as_str()) {
            out.push(Violation::new(
                Some(plan_idx),
                "F2",
                format!(
                    "day 1 must start at instance start_base {}",
                    inst.start_base
                ),
            ));
        }
        for pair in drecs.windows(2) {
            let (a, b) = (pair[0], pair[1]);
            if a.get("end_base").and_then(Value::as_str)
                != b.get("start_base").and_then(Value::as_str)
            {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F2",
                    format!("day {} starts where the previous day ended", b["day"]),
                ));
            }
        }
        if let Some(fixed) = &inst.end_base_fixed {
            for r in &drecs {
                if r.get("end_base").and_then(Value::as_str) != Some(fixed.as_str()) {
                    out.push(Violation::new(
                        Some(plan_idx),
                        "F2",
                        format!("day {}: end base fixed to {fixed}", r["day"]),
                    ));
                }
            }
        }
    }
    let mut seen: HashMap<String, usize> = HashMap::new();
    let mut vsum: HashMap<String, f64> = inst.members.iter().map(|m| (m.clone(), 0.0)).collect();
    let mut money = 0.0;
    let mut travel_total = 0.0;
    let mut per_day_u = Vec::new();
    let mut has_value_days = Vec::new();
    for r in &drecs {
        let day_result = inst.check_day(plan_idx, r, &mut seen, out, &mut vsum);
        money += day_result.money;
        travel_total += day_result.travel_min;
        per_day_u.push(day_result.utility);
        has_value_days.push(day_result.has_value);
        if let Some(day) = r.get("day").and_then(Value::as_u64) {
            for v in r
                .get("visits")
                .and_then(Value::as_array)
                .into_iter()
                .flatten()
            {
                if let Some(pid) = v
                    .get("place_id")
                    .or_else(|| v.get("place"))
                    .and_then(Value::as_str)
                {
                    pair_set.insert((pid.to_string(), day as usize));
                }
            }
        }
    }
    if money > inst.money_budget + LEDGER_TOL {
        out.push(Violation::new(
            Some(plan_idx),
            "F5",
            format!("money {money:.4} > budget {}", inst.money_budget),
        ));
    }
    for (pid, place) in &inst.places {
        if place.mandatory && !seen.contains_key(pid) {
            out.push(Violation::new(
                Some(plan_idx),
                "F8",
                format!("mandatory {pid} not visited"),
            ));
        }
    }
    let mut inc: HashSet<(String, String)> = HashSet::new();
    for (pid, place) in &inst.places {
        for q in &place.incompatible_with {
            let (a, b) = if pid < q {
                (pid.clone(), q.clone())
            } else {
                (q.clone(), pid.clone())
            };
            inc.insert((a, b));
        }
    }
    for (a, b) in inc {
        if seen.contains_key(&a) && seen.contains_key(&b) {
            out.push(Violation::new(
                Some(plan_idx),
                "F8",
                format!("incompatible pair {a},{b} both visited"),
            ));
        }
    }
    let used: Vec<f64> = if inst.mu_day_mode == "rest_penalized" {
        let mut used = Vec::new();
        for (di, (u, hv)) in per_day_u.iter().zip(&has_value_days).enumerate() {
            if *hv {
                used.push(*u);
            } else {
                let day_key = (di + 1).to_string();
                let wasted = inst.places.iter().any(|(pid, p)| {
                    !seen.contains_key(pid)
                        && p.windows.get(&day_key).is_some_and(|w| !w.is_empty())
                });
                if wasted {
                    used.push(0.0);
                }
            }
        }
        used
    } else {
        per_day_u
            .iter()
            .zip(&has_value_days)
            .filter(|(_, hv)| **hv)
            .map(|(u, _)| *u)
            .collect()
    };
    let mu = used.iter().copied().fold(f64::INFINITY, f64::min);
    let mu = if mu.is_finite() { mu } else { 0.0 };
    let nu = vsum.values().copied().fold(f64::INFINITY, f64::min);
    let nu = if nu.is_finite() { nu } else { 0.0 };
    let weight_sum = if inst.raw_weight_sum > 0.0 {
        inst.raw_weight_sum
    } else {
        1.0
    };
    let l1 = inst
        .members
        .iter()
        .map(|m| {
            let w = inst.weights.get(m).copied().unwrap_or(0.0) / weight_sum;
            w * vsum.get(m).copied().unwrap_or(0.0)
        })
        .sum::<f64>()
        + inst.lambda_day * mu
        + inst.lambda_member * nu;
    let l2 = money + travel_total;
    let recomputed = [
        ("L1", l1),
        ("L2", l2),
        ("mu", mu),
        ("nu", nu),
        ("money", money),
        ("travel_minutes", travel_total),
    ];
    let reported = plan.get("objective");
    for (key, value) in recomputed {
        let rep = reported
            .and_then(|o| o.get(key))
            .and_then(Value::as_f64)
            .unwrap_or(f64::NAN);
        let tol = OBJ_TOL * value.abs().max(1.0);
        let diff = (rep - value).abs();
        if !diff.is_finite() || diff > tol {
            out.push(Violation::new(
                Some(plan_idx),
                "OBJ",
                format!("reported {key}={rep} != recomputed {value} (tol {tol:e})"),
            ));
        }
    }
    pair_set
}

fn validate_relax_fields(output: &Value, allow_constraint: bool, out: &mut Vec<Violation>) {
    match output.get("constraint") {
        None | Some(Value::Null) => {}
        Some(Value::String(c)) => {
            if !allow_constraint {
                out.push(Violation::new(
                    None,
                    "TRUST",
                    "not_found_in_time must not name a cause constraint",
                ));
            } else if !matches!(
                c.as_str(),
                "budget" | "time" | "must_visit" | "max_leg_minutes"
            ) {
                out.push(Violation::new(
                    None,
                    "SCHEMA",
                    format!("unknown constraint {c:?}"),
                ));
            }
        }
        Some(_) => out.push(Violation::new(
            None,
            "SCHEMA",
            "constraint must be a string or null",
        )),
    }
    match output.get("relax") {
        None | Some(Value::Null) => {}
        Some(Value::Array(relax)) => {
            for item in relax {
                let Some(field) = item.get("field").and_then(Value::as_str) else {
                    out.push(Violation::new(
                        None,
                        "SCHEMA",
                        "relax item has no string field",
                    ));
                    continue;
                };
                match field {
                    "budget_vnd" | "days" | "max_leg_minutes" => {
                        let valid = item
                            .get("to")
                            .and_then(Value::as_f64)
                            .is_some_and(f64::is_finite);
                        if !valid {
                            out.push(Violation::new(
                                None,
                                "SCHEMA",
                                format!("relax {field} needs a finite numeric to"),
                            ));
                        }
                    }
                    "must_visit" => {
                        let valid = item
                            .get("drop")
                            .and_then(Value::as_str)
                            .is_some_and(|s| !s.is_empty());
                        if !valid {
                            out.push(Violation::new(
                                None,
                                "SCHEMA",
                                "relax must_visit needs a non-empty drop",
                            ));
                        }
                    }
                    _ => out.push(Violation::new(
                        None,
                        "SCHEMA",
                        format!("unknown relax field {field:?}"),
                    )),
                }
            }
        }
        Some(_) => out.push(Violation::new(
            None,
            "SCHEMA",
            "relax must be an array or null",
        )),
    }
}

/// Checks an entire `harmotrek-solve-output/1` against a raw `spip-instance/1`.
/// A non-empty result means the output must not be sent to anyone.
pub fn check_output(instance: &Value, output: &Value) -> Vec<Violation> {
    check_output_with_floor(instance, output, None)
}

/// Like [`check_output`], with the worker's configured diversity fallback when the
/// instance itself omits `min_diversity`.
pub fn check_output_with_floor(
    instance: &Value,
    output: &Value,
    min_diversity: Option<f64>,
) -> Vec<Violation> {
    let mut out = Vec::new();
    if output.get("schema").and_then(Value::as_str) != Some("harmotrek-solve-output/1") {
        out.push(Violation::new(
            None,
            "SCHEMA",
            "output is not harmotrek-solve-output/1",
        ));
        return out;
    }
    let mut inst = match CheckInstance::parse(instance) {
        Ok(inst) => inst,
        Err(e) => {
            out.push(Violation::new(None, "SCHEMA", format!("instance: {e}")));
            return out;
        }
    };
    if let Some(floor) = min_diversity
        && instance
            .get("config")
            .and_then(|c| c.get("min_diversity"))
            .and_then(Value::as_f64)
            .is_none()
    {
        inst.min_diversity = floor;
    }
    let status = output.get("status").and_then(Value::as_str).unwrap_or("");
    let plans = output
        .get("plans")
        .and_then(Value::as_array)
        .cloned()
        .unwrap_or_default();
    match status {
        "not_found_in_time" => {
            if !plans.is_empty() {
                out.push(Violation::new(
                    None,
                    "SCHEMA",
                    "not_found_in_time output carries plans",
                ));
            }
            validate_relax_fields(output, false, &mut out);
            if output
                .get("metadata")
                .and_then(|m| m.get("complete"))
                .and_then(Value::as_bool)
                == Some(true)
            {
                out.push(Violation::new(
                    None,
                    "TRUST",
                    "a complete enumeration cannot report not_found_in_time",
                ));
            }
            return out;
        }
        "no_feasible_plan" => {
            if !plans.is_empty() {
                out.push(Violation::new(
                    None,
                    "SCHEMA",
                    "no_feasible_plan output carries plans",
                ));
            }
            let complete = output
                .get("metadata")
                .and_then(|m| m.get("complete"))
                .and_then(Value::as_bool)
                == Some(true);
            if !complete && !inst.statically_infeasible() {
                out.push(Violation::new(
                    None,
                    "TRUST",
                    "no_feasible_plan is not certified by complete exact search or a static proof",
                ));
            }
            validate_relax_fields(output, true, &mut out);
            return out;
        }
        "feasible" => {}
        other => {
            out.push(Violation::new(
                None,
                "SCHEMA",
                format!("unknown solver status {other:?}"),
            ));
            return out;
        }
    }
    if plans.is_empty() {
        out.push(Violation::new(
            None,
            "SCHEMA",
            "feasible output has no plans",
        ));
        return out;
    }
    let requested = match output.get("requested").and_then(Value::as_u64) {
        Some(v) => v,
        None => {
            out.push(Violation::new(
                None,
                "SCHEMA",
                "feasible output has no requested count",
            ));
            plans.len() as u64
        }
    };
    let found = match output.get("found").and_then(Value::as_u64) {
        Some(v) => v,
        None => {
            out.push(Violation::new(
                None,
                "SCHEMA",
                "feasible output has no found count",
            ));
            plans.len() as u64
        }
    };
    if let Some(k) = inst.k_alternatives
        && requested != k as u64
    {
        out.push(Violation::new(
            None,
            "SCHEMA",
            format!("requested={requested} but instance asks for k_alternatives={k}"),
        ));
    }
    if found as usize != plans.len() {
        out.push(Violation::new(
            None,
            "SCHEMA",
            format!("found={found} but {} plans emitted", plans.len()),
        ));
    }
    if found > requested {
        out.push(Violation::new(
            None,
            "SCHEMA",
            format!("found={found} > requested={requested}"),
        ));
    }
    if found < requested
        && output.get("diversity_satisfied").and_then(Value::as_bool) != Some(false)
    {
        out.push(Violation::new(
            None,
            "SCHEMA",
            format!("found={found} < requested={requested} without diversity_satisfied=false"),
        ));
    }
    if output.get("diversity_satisfied").and_then(Value::as_bool) == Some(true)
        && found != requested
    {
        out.push(Violation::new(
            None,
            "SCHEMA",
            format!("diversity_satisfied=true but found={found} != requested={requested}"),
        ));
    }
    let mut pair_sets = Vec::new();
    for (idx, plan) in plans.iter().enumerate() {
        pair_sets.push(check_plan(&inst, idx, plan, &mut out));
    }
    if pair_sets.len() > 1 {
        for i in 0..pair_sets.len() {
            for j in (i + 1)..pair_sets.len() {
                let a = &pair_sets[i];
                let b = &pair_sets[j];
                let union = a.union(b).count();
                let dist = if union == 0 {
                    0.0
                } else {
                    1.0 - a.intersection(b).count() as f64 / union as f64
                };
                if dist < inst.min_diversity - F9_TOL {
                    out.push(Violation::new(
                        Some(j),
                        "F9",
                        format!(
                            "Jaccard({i},{j}) = {dist:.4} < floor {}",
                            inst.min_diversity
                        ),
                    ));
                }
            }
        }
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    fn car_mode() -> ModeRec {
        ModeRec {
            speed_kmh: 22.0,
            cost_per_km: 1.1,
            cost_kind: "flat".into(),
            fatigue_per_min: Value::Null,
            base_fare: 25.0,
            base_km: 2.0,
            cost_per_min: 0.4,
        }
    }

    #[test]
    fn booking_runs_group_maximal_same_mode_car_legs() {
        let modes: Vec<String> = ["walk", "car", "car", "walk"]
            .iter()
            .map(|s| s.to_string())
            .collect();
        let cars: HashSet<String> = ["car".to_string()].into_iter().collect();
        assert_eq!(booking_runs(&modes, &cars), vec![(1, 3)]);
    }

    #[test]
    fn booking_cost_bills_base_fare_plus_extra_km_and_base_minutes() {
        let inst = CheckInstance::parse(&serde_json::json!({
            "schema": "spip-instance/1", "id": "unit",
            "config": {"days": 1, "day_start_abs": [0], "day_budget": [1440],
                       "money_budget": 0, "travel_mode": "walk"},
            "party": {"members": [{"id": "h1", "weight": 1}], "normalizers": {"h1": 1}},
            "travel": {"modes": {"walk": {"speed_kmh": 4.5}, "car": {
                "speed_kmh": 22.0, "cost_per_km": 1.1, "cost_kind": "flat",
                "base_fare": 25.0, "base_km": 2.0, "cost_per_min": 0.4}},
                "buckets": [[0, 1440, 1]]},
            "places": [], "start_base": "b", "end_base_fixed": "b",
        }))
        .unwrap();
        let cost = inst.booking_cost(&[(3.0, 10.0), (1.5, 4.0)], &car_mode());
        assert!((cost - (25.0 + 1.1 * 2.5 + 0.4 * 14.0)).abs() < 1e-9);
    }
}
