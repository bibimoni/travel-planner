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
    id: String,
    speed_kmh: f64,
    base_fare: f64,
    base_km: f64,
    cost_per_km: f64,
    cost_per_min: f64,
    ride_fee: f64,
    /// From the minute `fee_share_from` on, this share of the fare is added instead of `ride_fee`.
    fee_share: f64,
    fee_share_from: f64,
    /// Empty means one price all day.
    fare_hours: Vec<(f64, f64, f64)>,
    max_minutes: Option<f64>,
    /// How many vehicles the party pays for.
    vehicles: f64,
    fatigue_per_min: Value,
    buckets: Vec<(f64, f64, f64)>,
    matrix: Option<HashMap<String, f64>>,
    matrix_km: HashMap<String, f64>,
}

impl ModeRec {
    fn fpm_of(&self, member: &str) -> f64 {
        match &self.fatigue_per_min {
            Value::Number(n) => n.as_f64().unwrap_or(0.0),
            Value::Object(map) => map.get(member).and_then(Value::as_f64).unwrap_or(0.0),
            _ => 0.0,
        }
    }

    fn parse(travel: &Value, id: &str, party: usize) -> Result<Self, String> {
        let mode = travel
            .get("modes")
            .and_then(|modes| modes.get(id))
            .ok_or_else(|| format!("travel mode {id} missing"))?;
        let price = |key: &str| opt_num(mode, key).unwrap_or(0.0);
        let party = party as f64;
        let vehicles = match (opt_num(mode, "seats"), text(mode, "cost_kind")) {
            (Some(seats), _) => (party / seats).ceil(),
            (None, None | Some("flat")) => 1.0,
            (None, Some(_)) => party,
        };
        let roads = text(mode, "roads").unwrap_or(id);
        let own = mode.get("buckets").filter(|own| !own.is_null());
        Ok(ModeRec {
            id: id.to_string(),
            speed_kmh: opt_num(mode, "speed_kmh").unwrap_or(f64::NAN),
            base_fare: price("base_fare"),
            base_km: price("base_km"),
            cost_per_km: price("cost_per_km"),
            cost_per_min: price("cost_per_min"),
            ride_fee: price("ride_fee"),
            fee_share: price("fee_share"),
            fee_share_from: price("fee_share_from"),
            fare_hours: hourly(mode.get("fare_buckets")),
            max_minutes: opt_num(mode, "max_minutes"),
            vehicles,
            fatigue_per_min: mode.get("fatigue_per_min").cloned().unwrap_or(Value::Null),
            buckets: hourly(own.or_else(|| travel.get("buckets"))),
            matrix: travel
                .get("matrix")
                .filter(|all| !all.is_null())
                .map(|all| flatten_matrix(Some(all), roads)),
            matrix_km: flatten_matrix(travel.get("matrix_km"), roads),
        })
    }

    /// What the party pays for one leg that leaves at `dep`; no price for that hour is an error.
    fn fare(&self, km: f64, minutes: f64, dep: f64) -> Result<f64, String> {
        if km <= 0.0 {
            return Ok(0.0);
        }
        let clock = dep.rem_euclid(MINDAY);
        let hour = if self.fare_hours.is_empty() {
            1.0
        } else {
            self.fare_hours
                .iter()
                .find(|(from, to, _)| (*from..*to).contains(&clock))
                .map(|(_, _, factor)| *factor)
                .ok_or_else(|| format!("no fare at tod={clock}"))?
        };
        let paid_km = if km > self.base_km {
            km - self.base_km
        } else {
            0.0
        };
        let meter = self.base_fare
            + paid_km * self.cost_per_km
            + minutes * (paid_km / km) * self.cost_per_min;
        let fare = hour * meter;
        let fee = if self.fee_share > 0.0 && dep >= self.fee_share_from {
            fare * self.fee_share
        } else {
            self.ride_fee
        };
        Ok(self.vehicles * (fare + fee))
    }
}

/// Rows of [from minute, to minute, factor].
fn hourly(rows: Option<&Value>) -> Vec<(f64, f64, f64)> {
    rows.and_then(Value::as_array)
        .into_iter()
        .flatten()
        .filter_map(|row| {
            let r = row.as_array()?;
            Some((
                r.first()?.as_f64()?,
                r.get(1)?.as_f64()?,
                r.get(2)?.as_f64()?,
            ))
        })
        .collect()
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
    recovers: bool,
    recovery_cap: Option<f64>,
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
    modes: HashMap<String, ModeRec>,
    /// What a leg may use on a day without a vehicle of its own.
    leg_modes: Vec<String>,
    day_vehicles: HashMap<usize, String>,
    day_max_stops: Vec<u64>,
    /// Days, from 1, that never count as the weakest one.
    rest_days: Vec<usize>,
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
        let leg_modes: Vec<String> = match config.get("leg_modes").filter(|v| !v.is_null()) {
            Some(names) => serde_json::from_value(names.clone())
                .map_err(|e| format!("config.leg_modes: {e}"))?,
            None => vec![
                text(config, "travel_mode")
                    .ok_or("missing config.travel_mode")?
                    .to_string(),
            ],
        };
        if leg_modes.is_empty() {
            return Err("config.leg_modes is empty".into());
        }
        let mut day_vehicles = HashMap::new();
        for (day, mode) in config
            .get("day_vehicles")
            .and_then(Value::as_object)
            .into_iter()
            .flatten()
        {
            let (Ok(day), Some(mode)) = (day.parse::<usize>(), mode.as_str()) else {
                return Err(format!("config.day_vehicles: bad entry {day}"));
            };
            day_vehicles.insert(day, mode.to_string());
        }
        let day_max_stops: Vec<u64> = match config.get("day_max_stops").filter(|v| !v.is_null()) {
            Some(limits) => serde_json::from_value(limits.clone())
                .map_err(|e| format!("config.day_max_stops: {e}"))?,
            None => Vec::new(),
        };
        let rest_days: Vec<usize> = match config.get("rest_days").filter(|v| !v.is_null()) {
            Some(days) => serde_json::from_value(days.clone())
                .map_err(|e| format!("config.rest_days: {e}"))?,
            None => Vec::new(),
        };
        let travel = raw.get("travel").ok_or("missing travel")?;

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
        let mut modes = HashMap::new();
        for id in leg_modes.iter().chain(day_vehicles.values()) {
            modes.insert(id.clone(), ModeRec::parse(travel, id, members.len())?);
        }
        let normalizers = match party.get("normalizers") {
            None | Some(Value::Null) => HashMap::new(),
            Some(Value::Object(map)) => {
                let mut values = HashMap::new();
                for (member, raw) in map {
                    if !members.iter().any(|m| m == member) {
                        return Err(format!("party.normalizers: unknown member {member}"));
                    }
                    let value = raw.as_f64().filter(|v| v.is_finite()).ok_or_else(|| {
                        format!("party.normalizers.{member} is not a finite number")
                    })?;
                    values.insert(member.clone(), value);
                }
                values
            }
            Some(_) => return Err("party.normalizers must be an object".into()),
        };
        let fatigue_limit = match party.get("fatigue_limit") {
            None | Some(Value::Null) => HashMap::new(),
            Some(Value::Object(map)) => {
                let mut limits = HashMap::new();
                for (member, raw) in map {
                    if !members.iter().any(|m| m == member) {
                        return Err(format!("party.fatigue_limit: unknown member {member}"));
                    }
                    let value = raw.as_f64().filter(|v| v.is_finite()).ok_or_else(|| {
                        format!("party.fatigue_limit.{member} is not a finite number")
                    })?;
                    limits.insert(member.clone(), value);
                }
                limits
            }
            Some(_) => return Err("party.fatigue_limit must be an object".into()),
        };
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
                    recovers: p.get("recovers").and_then(Value::as_bool).unwrap_or(false),
                    recovery_cap: p.get("recovery_cap").and_then(Value::as_f64),
                },
            );
        }
        for (pid, place) in &places {
            if place.recovery_cap.is_some() && !place.recovers {
                return Err(format!("place {pid}: recovery_cap requires recovers: true"));
            }
            if place.recovers && place.recovery_cap.is_none() {
                return Err(format!(
                    "place {pid}: recovers places must declare recovery_cap"
                ));
            }
            if let Some(cap) = place.recovery_cap
                && (!cap.is_finite() || cap < 0.0)
            {
                return Err(format!("place {pid}: recovery_cap must be >= 0"));
            }
            let values: Vec<(String, f64)> = match &place.fatigue {
                Value::Number(n) => {
                    let value = n.as_f64().unwrap_or(f64::NAN);
                    members.iter().map(|m| (m.clone(), value)).collect()
                }
                Value::Object(map) => {
                    let mut values = Vec::with_capacity(map.len());
                    for (m, raw) in map {
                        if !members.iter().any(|member| member == m) {
                            return Err(format!("place {pid}: unknown fatigue member {m}"));
                        }
                        let value = raw.as_f64().filter(|v| v.is_finite()).ok_or_else(|| {
                            format!("place {pid}: fatigue for {m} is not a finite number")
                        })?;
                        values.push((m.clone(), value));
                    }
                    values
                }
                Value::Null => Vec::new(),
                _ => {
                    return Err(format!(
                        "place {pid}: fatigue must be a number or member map"
                    ));
                }
            };
            for (member, value) in values {
                if !value.is_finite() {
                    return Err(format!("place {pid}: fatigue for {member} is not finite"));
                }
                if place.recovers {
                    let cap = place.recovery_cap.unwrap_or(0.0);
                    if value < -cap || value > 0.0 {
                        return Err(format!(
                            "place {pid}: recovery fatigue for {member} must lie in [-{cap}, 0]"
                        ));
                    }
                } else if value < 0.0 {
                    return Err(format!("place {pid}: fatigue for {member} must be >= 0"));
                }
            }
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
            modes,
            leg_modes,
            day_vehicles,
            day_max_stops,
            rest_days,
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

    fn base_min(&self, mode: &ModeRec, i: &str, j: &str) -> Result<f64, String> {
        if let Some(roads) = &mode.matrix {
            if i == j {
                return Ok(0.0);
            }
            return roads
                .get(&format!("{i}|{j}"))
                .copied()
                .ok_or_else(|| format!("no road {i}->{j}"));
        }
        let a = self
            .places
            .get(i)
            .ok_or_else(|| format!("unknown place {i}"))?;
        let b = self
            .places
            .get(j)
            .ok_or_else(|| format!("unknown place {j}"))?;
        Ok(60.0 * haversine(a.lat, a.lon, b.lat, b.lon) / mode.speed_kmh)
    }

    fn t_min(&self, mode: &ModeRec, i: &str, j: &str, tau: f64) -> Result<f64, String> {
        let mut remaining = self.base_min(mode, i, j)?;
        let mut t = tau;
        let mut dur = 0.0;
        for _ in 0..100 {
            let tod = t.rem_euclid(MINDAY);
            let mut matched = false;
            for &(a, b, f) in &mode.buckets {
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

    fn dist(&self, mode: &ModeRec, i: &str, j: &str) -> f64 {
        if let Some(roads) = &mode.matrix {
            let key = format!("{i}|{j}");
            // A pair without a road is already a violation in base_min; it has no length.
            return match (roads.get(&key), mode.matrix_km.get(&key)) {
                (Some(_), Some(real_km)) => *real_km,
                (Some(minutes), None) => *minutes * mode.speed_kmh / 60.0,
                (None, _) => 0.0,
            };
        }
        let (Some(a), Some(b)) = (self.places.get(i), self.places.get(j)) else {
            return 0.0;
        };
        haversine(a.lat, a.lon, b.lat, b.lon)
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
        if let Some(max) = self.day_max_stops.get(day - 1)
            && visits.len() as u64 > *max
        {
            out.push(Violation::new(
                Some(plan_idx),
                "STOPS",
                format!("day {day}: {} stops > {max}", visits.len()),
            ));
        }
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
        let mut day_arc_cost = 0.0;

        // The mode the plan names for a leg; a plan may leave it out where there is only one.
        let allowed: Vec<&str> = match self.day_vehicles.get(&day) {
            Some(vehicle) => vec![vehicle.as_str()],
            None => self.leg_modes.iter().map(String::as_str).collect(),
        };
        let mode_of = |travel: Option<&Value>, out: &mut Vec<Violation>| -> &ModeRec {
            let named = travel.and_then(|leg| text(leg, "mode"));
            let id = match (named, allowed.as_slice()) {
                (Some(id), _) if allowed.contains(&id) => id,
                (None, [only]) => only,
                _ => {
                    out.push(Violation::new(
                        Some(plan_idx),
                        "MODE",
                        format!("day {day}: mode {named:?} is not one of {allowed:?}"),
                    ));
                    allowed[0]
                }
            };
            &self.modes[id]
        };

        let mut check_leg = |mode: &ModeRec,
                             travel: Option<&Value>,
                             (from, to): (&str, &str),
                             dep: f64,
                             out: &mut Vec<Violation>|
         -> f64 {
            let leg = match self.t_min(mode, from, to, dep) {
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
            let dist = self.dist(mode, from, to);
            match mode.fare(dist, leg, dep) {
                Ok(fare) => day_arc_cost += fare,
                Err(e) => out.push(Violation::new(
                    Some(plan_idx),
                    "F5",
                    format!("day {day}: {e}"),
                )),
            }
            for (key, expected) in [("minutes", leg), ("km", dist)] {
                if let Some(told) = travel.and_then(|record| record.get(key))
                    && !told.as_f64().is_some_and(|v| (v - expected).abs() <= TOL)
                {
                    out.push(Violation::new(
                        Some(plan_idx),
                        "F3",
                        format!("day {day}: leg {from}->{to} reports {key} {told}, not {expected}"),
                    ));
                }
            }
            // A plan may break the cap of walking only by saying so, and only where it does.
            let long = mode.id == "walk"
                && travel
                    .and_then(|record| record.get("long"))
                    .and_then(Value::as_bool)
                    == Some(true);
            if long && mode.max_minutes.is_none_or(|max| leg <= max) {
                out.push(Violation::new(
                    Some(plan_idx),
                    "F3",
                    format!(
                        "day {day}: leg {from}->{to} {leg} is not above the cap it claims to break"
                    ),
                ));
            }
            for (rule, limit) in [
                ("max_leg_minutes", self.max_leg_minutes),
                (
                    "max_minutes of the mode",
                    mode.max_minutes.filter(|_| !long),
                ),
            ] {
                if let Some(max) = limit
                    && leg > max + MAX_LEG_TOL
                {
                    out.push(Violation::new(
                        Some(plan_idx),
                        "F3",
                        format!("day {day}: leg {from}->{to} {leg} > {rule} {max}"),
                    ));
                }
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
            let travel = rec.get("travel");
            let mode = mode_of(travel, out);
            let leg = check_leg(mode, travel, (&prev_pid, pid), prev_dep, out);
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
        let travel = drec.get("return_travel");
        let mode = mode_of(travel, out);
        let back = check_leg(mode, travel, (&prev_pid, end_pid), prev_dep, out);
        result.travel_min += back;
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
        result.money += day_arc_cost + self.lodging.get(end_pid).copied().unwrap_or(0.0);
        result
    }
}

fn check_plan(
    inst: &CheckInstance,
    plan_idx: usize,
    plan: &Value,
    out: &mut Vec<Violation>,
) -> HashSet<String> {
    let mut visited_places = HashSet::new();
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
                visited_places.insert(pid.to_string());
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
            if inst.rest_days.contains(&(di + 1)) {
                continue;
            }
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
            .enumerate()
            .filter(|(di, (_, hv))| **hv && !inst.rest_days.contains(&(di + 1)))
            .map(|(_, (u, _))| *u)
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
    visited_places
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
    let mut place_sets = Vec::new();
    for (idx, plan) in plans.iter().enumerate() {
        place_sets.push(check_plan(&inst, idx, plan, &mut out));
    }
    if place_sets.len() > 1 {
        for i in 0..place_sets.len() {
            for j in (i + 1)..place_sets.len() {
                let a = &place_sets[i];
                let b = &place_sets[j];
                let only_a = a.difference(b).count();
                let only_b = b.difference(a).count();
                if only_a == 0 || only_b == 0 {
                    out.push(Violation::new(
                        Some(j),
                        "F9",
                        format!("plans {i} and {j} do not each visit a place the other lacks"),
                    ));
                    continue;
                }
                let dist = (only_a + only_b) as f64 / (a.len() + only_b) as f64;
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
