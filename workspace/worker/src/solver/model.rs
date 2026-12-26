//! spip-instance/1 model + travel-time function. Port of spip/schema.py semantics
//! (SPEC_CORE §2 revision 2: time-of-day speed profile, piecewise integration).

use serde::Deserialize;
use std::collections::HashMap;
use std::rc::Rc;

pub const MINUTES_PER_DAY: f64 = 1440.0;
pub const EARTH_R_KM: f64 = 6371.0088;
pub const EPS: f64 = 1e-9;

#[derive(Deserialize, Clone)]
pub struct RawInstance {
    pub id: String,
    pub provenance: Option<serde_json::Value>,
    pub config: RawConfig,
    pub party: RawParty,
    pub travel: RawTravel,
    pub places: Vec<RawPlace>,
    pub start_base: String,
    pub end_base_fixed: Option<String>,
    #[serde(default)]
    pub lodging_cost: Option<HashMap<String, f64>>,
}

#[derive(Deserialize, Clone)]
pub struct RawConfig {
    pub days: usize,
    pub day_start_abs: Vec<f64>,
    pub day_budget: Vec<f64>,
    pub money_budget: f64,
    pub k_alternatives: Option<usize>,
    pub min_diversity: Option<f64>,
    pub lambda_day: f64,
    pub lambda_member: f64,
    pub cost_weight_money: f64,
    pub cost_weight_time: f64,
    pub travel_mode: String,
    /// The ways the solver chooses from on every chặng; absent means `travel_mode` only.
    #[serde(default)]
    pub leg_modes: Option<Vec<String>>,
    /// Map from 1-based day to the mode of the nhóm's own vehicle, used on every leg of that day.
    #[serde(default)]
    pub day_vehicles: HashMap<String, String>,
    /// The most stops each day may have, day 1 first; absent, or a day past its end, means no limit.
    #[serde(default)]
    pub day_max_stops: Vec<usize>,
    /// 1-based days that are light on purpose; they never count as the weakest day in mu.
    #[serde(default)]
    pub rest_days: Vec<usize>,
    /// "used_only" (default, R1 semantics) or "rest_penalized": an empty day
    /// whose unvisited POIs still have an open window contributes 0 to mu.
    #[serde(default = "default_mu_day_mode")]
    pub mu_day_mode: String,
    /// Per-day night pins: map from 1-based day to base id. Parity with
    /// python spip/schema.py config.night_pins; omitted on every committed
    /// instance so old parse paths stay byte-identical.
    #[serde(default)]
    pub night_pins: std::collections::HashMap<String, String>,
}

/// The `mu_day_mode` that counts an empty day as 0 in μ.
pub const REST_PENALIZED: &str = "rest_penalized";

fn default_mu_day_mode() -> String {
    "used_only".to_string()
}

#[derive(Deserialize, Clone)]
pub struct RawParty {
    pub members: Vec<RawMember>,
    #[serde(default)]
    pub normalizers: Option<HashMap<String, f64>>,
    #[serde(default)]
    pub fatigue_limit: Option<HashMap<String, f64>>,
    #[serde(default)]
    pub max_leg_minutes: Option<f64>,
}

#[derive(Deserialize, Clone)]
pub struct RawMember {
    pub id: String,
    pub weight: f64,
}

#[derive(Deserialize, Clone)]
pub struct RawMode {
    pub speed_kmh: f64,
    /// Price of one leg: `base_fare` covers the first `base_km`, then per km and per minute; the hourly
    /// `fare_buckets` multiply it, `ride_fee` is added, and all of it is paid once per vehicle.
    #[serde(default)]
    pub base_fare: f64,
    #[serde(default)]
    pub base_km: f64,
    #[serde(default)]
    pub cost_per_km: f64,
    #[serde(default)]
    pub cost_per_min: f64,
    #[serde(default)]
    pub ride_fee: f64,
    /// From the minute `fee_share_from` of the trip on, this share of the fare is added instead of `ride_fee`.
    #[serde(default)]
    pub fee_share: f64,
    #[serde(default)]
    pub fee_share_from: f64,
    #[serde(default)]
    pub fare_buckets: Option<Vec<[f64; 3]>>,
    /// Nobody goes this way for longer than this on one leg.
    #[serde(default)]
    pub max_minutes: Option<f64>,
    /// People per vehicle; absent means that everybody fits in one.
    #[serde(default)]
    pub seats: Option<usize>,
    #[serde(default = "flat_kind")]
    pub cost_kind: String,
    #[serde(default)]
    pub fatigue_per_min: f64,
    /// Hourly factors of this mode, in the shape of `RawTravel::buckets`.
    #[serde(default)]
    pub buckets: Option<Vec<[f64; 3]>>,
    /// The mode whose roads this one uses, when it is not its own name.
    #[serde(default)]
    pub roads: Option<String>,
}
fn flat_kind() -> String {
    "flat".into()
}

#[derive(Deserialize, Clone)]
pub struct RawTravel {
    pub modes: HashMap<String, RawMode>,
    /// [[start_tod, end_tod, factor], ...] covering [0,1440); the research instances
    /// carry this one profile for every mode, Gin sends `RawMode::buckets` instead.
    #[serde(default)]
    pub buckets: Vec<[f64; 3]>,
    /// Road minutes; when present, a pair it lacks is a leg nobody may take.
    /// flat {"i|j": minutes} or nested per-mode {"<mode>": {"i|j": minutes}}
    #[serde(default)]
    pub matrix: Option<serde_json::Value>,
    /// same shape for real road kilometers
    #[serde(default)]
    pub matrix_km: Option<serde_json::Value>,
}

fn flatten_matrix(v: Option<&serde_json::Value>, mode: &str) -> HashMap<String, f64> {
    let mut out = HashMap::new();
    if let Some(m) = v
        && let Some(top) = m.as_object()
    {
        let nested = top.values().next().map(|v| v.is_object()).unwrap_or(false);
        let src = if nested {
            top.get(mode).and_then(|v| v.as_object())
        } else {
            Some(top)
        };
        if let Some(flat) = src {
            for (k, v) in flat {
                if let Some(x) = v.as_f64() {
                    out.insert(k.clone(), x);
                }
            }
        }
    }
    out
}

#[derive(Deserialize, Clone)]
pub struct RawPlace {
    pub id: String,
    pub name: String,
    pub kind: String,
    pub lat: f64,
    pub lon: f64,
    pub duration: f64,
    #[serde(default)]
    pub fee: f64,
    #[serde(default = "per_person_kind")]
    pub fee_kind: String,
    /// day number (1-based, string keys in JSON) -> list of [open, close]
    #[serde(default)]
    pub windows: Option<HashMap<String, Vec<[f64; 2]>>>,
    #[serde(default = "inf_cap")]
    pub capacity: f64,
    #[serde(default)]
    pub accessible: Option<HashMap<String, bool>>,
    #[serde(default)]
    pub mandatory: bool,
    #[serde(default)]
    pub incompatible_with: Option<Vec<String>>,
    #[serde(default)]
    pub values: Option<HashMap<String, f64>>,
    #[serde(default)]
    pub fatigue: serde_json::Value, // number or per-member map
    #[serde(default)]
    pub recovers: bool,
    #[serde(default)]
    pub recovery_cap: Option<f64>,
    #[serde(default)]
    pub category: String,
}
fn per_person_kind() -> String {
    "per_person".into()
}
fn inf_cap() -> f64 {
    f64::INFINITY
}

#[derive(Clone)]
pub struct Instance {
    pub iid: String,
    pub places: Vec<RawPlace>, // index = internal idx
    pub place_index: HashMap<String, usize>,
    pub members: Vec<RawMember>,
    pub normalizers: Vec<f64>,           // member-order
    pub fatigue_limit: Vec<Option<f64>>, // member-order
    pub max_leg_minutes: Option<f64>,
    pub config: RawConfig,
    /// Every way of travelling some day may use; the legs of the solver name them by index.
    pub modes: Vec<Mode>,
    leg_modes: Vec<usize>,
    /// Lets a walk take longer than its `max_minutes` where the budget does not pay a ride.
    pub long_walks: bool,
    /// 0-based day idx -> the one mode of that day.
    day_vehicles: HashMap<usize, [usize; 1]>,
    pub start_base: usize,
    pub end_base_fixed: Option<usize>,
    /// 0-based day idx -> base idx, derived from config.night_pins at load.
    pub night_pin_idx: HashMap<usize, usize>,
    pub lodging: Vec<f64>, // base idx -> cost/night
}

/// The mode a day falls back to when the budget pays no ride.
const WALK: &str = "walk";

/// One way of travelling with its roads.
#[derive(Clone)]
pub struct Mode {
    pub id: String,
    pub fatigue_per_min: f64,
    price: RawMode,
    vehicles: f64,
    buckets: Vec<[f64; 3]>,
    /// Minutes before any hourly factor and km per pair of places, row by row; infinite without a road.
    minutes: Rc<Vec<f64>>,
    km: Rc<Vec<f64>>,
}

fn haversine_km(a: &RawPlace, b: &RawPlace) -> f64 {
    let (la1, la2) = (a.lat.to_radians(), b.lat.to_radians());
    let dphi = la2 - la1;
    let dlmb = (b.lon - a.lon).to_radians();
    let h = (dphi / 2.0).sin().powi(2) + la1.cos() * la2.cos() * (dlmb / 2.0).sin().powi(2);
    2.0 * EARTH_R_KM * h.sqrt().asin()
}

impl Mode {
    fn build(id: &str, raw: &RawInstance) -> Result<Mode, String> {
        let price = raw
            .travel
            .modes
            .get(id)
            .cloned()
            .ok_or_else(|| format!("travel mode {id} missing"))?;
        if price.speed_kmh <= 0.0 {
            return Err("mode speed must be > 0".into());
        }
        let buckets = price
            .buckets
            .clone()
            .unwrap_or_else(|| raw.travel.buckets.clone());
        if buckets.is_empty() {
            return Err(format!("travel mode {id} has no buckets"));
        }
        for (name, value) in [
            ("base_fare", price.base_fare),
            ("base_km", price.base_km),
            ("cost_per_km", price.cost_per_km),
            ("cost_per_min", price.cost_per_min),
            ("ride_fee", price.ride_fee),
            ("fee_share", price.fee_share),
            ("fee_share_from", price.fee_share_from),
        ] {
            if !value.is_finite() || value < 0.0 {
                return Err(format!("travel mode {id}: {name} must be >= 0"));
            }
        }
        let members = raw.party.members.len();
        let vehicles = match price.seats {
            Some(0) => return Err(format!("travel mode {id}: seats must be > 0")),
            Some(seats) => members.div_ceil(seats) as f64,
            None if price.cost_kind == "flat" => 1.0,
            None => members as f64,
        };
        let roads = price.roads.as_deref().unwrap_or(id);
        let n = raw.places.len();
        let (mut minutes, mut km) = (Vec::with_capacity(n * n), Vec::with_capacity(n * n));
        if let Some(matrix) = &raw.travel.matrix {
            let matrix = flatten_matrix(Some(matrix), roads);
            let matrix_km = flatten_matrix(raw.travel.matrix_km.as_ref(), roads);
            for (i, from) in raw.places.iter().enumerate() {
                for (j, to) in raw.places.iter().enumerate() {
                    let key = format!("{}|{}", from.id, to.id);
                    let (road, length) = match (matrix.get(&key), matrix_km.get(&key)) {
                        _ if i == j => (0.0, 0.0),
                        // real road km — immune to speed overrides
                        (Some(road), Some(length)) => (*road, *length),
                        (Some(road), None) => (*road, road * price.speed_kmh / 60.0),
                        (None, _) => (f64::INFINITY, f64::INFINITY),
                    };
                    minutes.push(road);
                    km.push(length);
                }
            }
        } else {
            for from in &raw.places {
                for to in &raw.places {
                    let length = haversine_km(from, to);
                    minutes.push(60.0 * length / price.speed_kmh);
                    km.push(length);
                }
            }
        }
        Ok(Mode {
            id: id.to_string(),
            fatigue_per_min: price.fatigue_per_min,
            vehicles,
            buckets,
            minutes: Rc::new(minutes),
            km: Rc::new(km),
            price,
        })
    }
}

impl Instance {
    pub fn load(path: &str) -> Result<Instance, String> {
        let text = std::fs::read_to_string(path).map_err(|e| format!("read {path}: {e}"))?;
        Self::load_json(&text)
    }

    /// The worker's entry point: the instance travels in a Redis job, not in a file.
    pub fn load_json(text: &str) -> Result<Instance, String> {
        let raw: RawInstance =
            serde_json::from_str(text).map_err(|e| format!("parse instance: {e}"))?;
        raw.validate()
    }

    pub fn n_members(&self) -> usize {
        self.members.len()
    }

    pub fn poi_indices(&self) -> Vec<usize> {
        (0..self.places.len())
            .filter(|&i| self.places[i].kind == "poi")
            .collect()
    }

    /// The modes the solver may use on a leg of this 1-based day.
    pub fn day_modes(&self, day: usize) -> &[usize] {
        self.day_vehicles
            .get(&(day - 1))
            .map_or(&self.leg_modes, |vehicle| vehicle.as_slice())
    }

    /// Whether this 1-based day may have so many stops.
    pub fn allows_stops(&self, day: usize, stops: usize) -> bool {
        self.config
            .day_max_stops
            .get(day - 1)
            .is_none_or(|&max| stops <= max)
    }

    /// Whether some leg leaves a choice, or some day uses another mode than the rest.
    pub fn mixed(&self) -> bool {
        self.modes.len() > 1
    }

    /// The least any mode gives; the search orders its moves by it.
    fn least(&self, value: impl Fn(usize) -> f64) -> f64 {
        (0..self.modes.len())
            .map(value)
            .reduce(f64::min)
            .unwrap_or(f64::INFINITY)
    }

    pub fn dist_km(&self, i: usize, j: usize) -> f64 {
        self.least(|mode| self.leg_km(mode, i, j))
    }

    /// base travel minutes at full speed (bucket factor NOT applied); infinite
    /// when the road data has no way from i to j
    pub fn base_time_min(&self, i: usize, j: usize) -> f64 {
        self.least(|mode| self.modes[mode].minutes[i * self.places.len() + j])
    }

    pub fn travel_min(&self, i: usize, j: usize, tau: f64) -> f64 {
        self.least(|mode| self.leg_min(mode, i, j, tau))
    }

    pub fn leg_km(&self, mode: usize, i: usize, j: usize) -> f64 {
        self.modes[mode].km[i * self.places.len() + j]
    }

    /// Exact traversal minutes under v(t)=speed/factor(t mod 1440) when leaving at tau.
    pub fn leg_min(&self, mode: usize, i: usize, j: usize, tau: f64) -> f64 {
        let buckets = &self.modes[mode].buckets;
        let mut remaining = self.modes[mode].minutes[i * self.places.len() + j];
        if remaining.is_infinite() {
            return remaining;
        }
        let mut t = tau;
        let mut dur = 0.0;
        for _ in 0..100 {
            let tod = t.rem_euclid(MINUTES_PER_DAY);
            let mut matched = false;
            for [a, b, f] in buckets {
                if *a <= tod && tod < *b {
                    let span = b - tod;
                    let cover = span / f; // base-minutes of distance coverable here
                    if cover >= remaining - 1e-12 {
                        return dur + remaining * f;
                    }
                    remaining -= cover;
                    dur += span;
                    t += span;
                    matched = true;
                    break;
                }
            }
            if !matched {
                return f64::NAN;
            }
        }
        f64::NAN
    }

    /// Whether somebody who may take a ride is kept from walking as far as they can.
    pub fn caps_walks(&self) -> bool {
        self.leg_modes.len() > 1
            && self.leg_modes.iter().any(|&mode| {
                self.modes[mode].id == WALK && self.modes[mode].price.max_minutes.is_some()
            })
    }

    /// Whether a leg is a walk above the usual limit.
    pub fn is_long_walk(&self, mode: usize, minutes: f64) -> bool {
        let mode = &self.modes[mode];
        mode.id == WALK
            && mode
                .price
                .max_minutes
                .is_some_and(|max| minutes > max + EPS)
    }

    /// The longest leg anybody may take this way.
    pub fn leg_limit(&self, mode: usize) -> f64 {
        let mode = &self.modes[mode];
        let lifted = self.long_walks && mode.id == WALK;
        mode.price
            .max_minutes
            .filter(|_| !lifted)
            .unwrap_or(f64::INFINITY)
            .min(self.max_leg_minutes.unwrap_or(f64::INFINITY))
    }

    /// Money for the whole nhóm on one leg that leaves at tau and takes so many minutes.
    pub fn leg_cost(&self, mode: usize, i: usize, j: usize, tau: f64, minutes: f64) -> f64 {
        let km = self.leg_km(mode, i, j);
        if km <= 0.0 {
            return 0.0;
        }
        let Mode {
            price, vehicles, ..
        } = &self.modes[mode];
        let beyond = (km - price.base_km).max(0.0);
        let metered = price.base_fare
            + price.cost_per_km * beyond
            + price.cost_per_min * (minutes * beyond / km);
        let tod = tau.rem_euclid(MINUTES_PER_DAY);
        let factor = price.fare_buckets.as_ref().map_or(1.0, |buckets| {
            buckets
                .iter()
                .find(|[a, b, _]| *a <= tod && tod < *b)
                .map_or(f64::INFINITY, |[_, _, f]| *f)
        });
        let fare = metered * factor;
        let fee = if price.fee_share > 0.0 && tau >= price.fee_share_from {
            fare * price.fee_share
        } else {
            price.ride_fee
        };
        (fare + fee) * vehicles
    }

    /// fatigue cost of visiting place i for the member with id `mid`
    pub fn visit_fatigue(&self, i: usize, mid: &str) -> f64 {
        match &self.places[i].fatigue {
            serde_json::Value::Number(n) => n.as_f64().unwrap_or(0.0),
            serde_json::Value::Object(map) => map.get(mid).and_then(|v| v.as_f64()).unwrap_or(0.0),
            _ => 0.0,
        }
    }
}

impl RawInstance {
    fn validate(self) -> Result<Instance, String> {
        let member_ids: Vec<String> = self.party.members.iter().map(|m| m.id.clone()).collect();
        for (field, map) in [
            ("party.normalizers", self.party.normalizers.as_ref()),
            ("party.fatigue_limit", self.party.fatigue_limit.as_ref()),
        ] {
            if let Some(map) = map {
                for id in map.keys() {
                    if !member_ids.iter().any(|member| member == id) {
                        return Err(format!("{field}: unknown member {id}"));
                    }
                }
            }
        }
        for place in &self.places {
            if place.recovery_cap.is_some() && !place.recovers {
                return Err(format!(
                    "place {}: recovery_cap requires recovers: true",
                    place.id
                ));
            }
            if place.recovers && place.recovery_cap.is_none() {
                return Err(format!(
                    "place {}: recovers places must declare recovery_cap",
                    place.id
                ));
            }
            if let Some(cap) = place.recovery_cap
                && (!cap.is_finite() || cap < 0.0)
            {
                return Err(format!("place {}: recovery_cap must be >= 0", place.id));
            }
            let values: Vec<(String, f64)> = match &place.fatigue {
                serde_json::Value::Number(n) => {
                    let v = n.as_f64().unwrap_or(f64::NAN);
                    member_ids.iter().map(|id| (id.clone(), v)).collect()
                }
                serde_json::Value::Object(map) => {
                    let mut values = Vec::with_capacity(map.len());
                    for (id, raw) in map {
                        if !member_ids.iter().any(|member| member == id) {
                            return Err(format!("place {}: unknown fatigue member {id}", place.id));
                        }
                        let value = raw.as_f64().filter(|v| v.is_finite()).ok_or_else(|| {
                            format!(
                                "place {}: fatigue for {id} is not a finite number",
                                place.id
                            )
                        })?;
                        values.push((id.clone(), value));
                    }
                    values
                }
                serde_json::Value::Null => Vec::new(),
                _ => {
                    return Err(format!(
                        "place {}: fatigue must be a number or member map",
                        place.id
                    ));
                }
            };
            for (member, value) in values {
                if !value.is_finite() {
                    return Err(format!(
                        "place {}: fatigue for {member} is not finite",
                        place.id
                    ));
                }
                if place.recovers {
                    let cap = place.recovery_cap.unwrap_or(0.0);
                    if value < -cap || value > 0.0 {
                        return Err(format!(
                            "place {}: recovery fatigue for {member} must lie in [-{cap}, 0]",
                            place.id
                        ));
                    }
                } else if value < 0.0 {
                    return Err(format!(
                        "place {}: fatigue for {member} must be >= 0",
                        place.id
                    ));
                }
            }
        }
        let place_index: HashMap<String, usize> = self
            .places
            .iter()
            .enumerate()
            .map(|(i, p)| (p.id.clone(), i))
            .collect();
        let mut modes: Vec<Mode> = Vec::new();
        let mut index_of = |id: &str| -> Result<usize, String> {
            if let Some(known) = modes.iter().position(|mode| mode.id == id) {
                return Ok(known);
            }
            modes.push(Mode::build(id, &self)?);
            Ok(modes.len() - 1)
        };
        let mut leg_modes = Vec::new();
        for id in self
            .config
            .leg_modes
            .as_deref()
            .unwrap_or(std::slice::from_ref(&self.config.travel_mode))
        {
            leg_modes.push(index_of(id)?);
        }
        if leg_modes.is_empty() {
            return Err("config.leg_modes must name a mode".into());
        }
        let mut day_vehicles = HashMap::new();
        for (day, id) in &self.config.day_vehicles {
            let day: usize = day
                .parse()
                .ok()
                .filter(|day| (1..=self.config.days).contains(day))
                .ok_or_else(|| format!("day_vehicles key {day:?} is not a day of the trip"))?;
            day_vehicles.insert(day - 1, [index_of(id)?]);
        }
        let start_base = *place_index
            .get(&self.start_base)
            .ok_or_else(|| "start_base not a place".to_string())?;
        let end_base_fixed = self
            .end_base_fixed
            .map(|s| *place_index.get(&s).expect("end_base_fixed not a place"));
        let mut lodging = vec![0.0; self.places.len()];
        for (pid, c) in self.lodging_cost.unwrap_or_default() {
            if let Some(&i) = place_index.get(&pid) {
                lodging[i] = c;
            }
        }
        let max_leg_minutes = self.party.max_leg_minutes;
        let norms = self.party.normalizers.unwrap_or_default();
        let fats = self.party.fatigue_limit.unwrap_or_default();
        let normalizers: Vec<f64> = self
            .party
            .members
            .iter()
            .map(|m| *norms.get(&m.id).unwrap_or(&1.0))
            .collect();
        let fatigue_limit: Vec<Option<f64>> = self
            .party
            .members
            .iter()
            .map(|m| fats.get(&m.id).copied())
            .collect();
        let mut members = self.party.members;
        let weight_sum: f64 = members.iter().map(|m| m.weight).sum();
        if !weight_sum.is_finite() || weight_sum <= 0.0 {
            return Err("party member weights must sum to a positive number".into());
        }
        for member in &mut members {
            member.weight /= weight_sum;
        }
        let mut night_pin_idx: HashMap<usize, usize> = HashMap::new();
        for (d, b) in self.config.night_pins.iter() {
            let di: usize = d
                .parse()
                .map_err(|_| format!("night_pins key {d:?} is not a day number"))?;
            if di < 1 || di > self.config.days {
                return Err(format!(
                    "night_pins day {di} out of range 1..={}",
                    self.config.days
                ));
            }
            let bi = *place_index
                .get(b)
                .ok_or_else(|| format!("night_pins day {di}: {b} is not a place"))?;
            if self.places[bi].kind != "base" {
                return Err(format!("night_pins day {di}: {b} is not a base"));
            }
            night_pin_idx.insert(di - 1, bi);
        }
        Ok(Instance {
            iid: self.id,
            places: self.places,
            place_index,
            members,
            normalizers,
            fatigue_limit,
            max_leg_minutes,
            config: self.config,
            modes,
            leg_modes,
            long_walks: false,
            day_vehicles,
            start_base,
            end_base_fixed,
            lodging,
            night_pin_idx,
        })
    }
}
