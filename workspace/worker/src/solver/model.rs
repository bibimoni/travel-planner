//! spip-instance/1 model + travel-time function. Port of spip/schema.py semantics
//! (SPEC_CORE §2 revision 2: time-of-day speed profile, piecewise integration).

use serde::Deserialize;
use std::collections::HashMap;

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
    #[serde(default)]
    pub cost_per_km: f64,
    #[serde(default = "flat_kind")]
    pub cost_kind: String,
    #[serde(default)]
    pub fatigue_per_min: f64,
    /// Hourly factors of this mode, in the shape of `RawTravel::buckets`.
    #[serde(default)]
    pub buckets: Option<Vec<[f64; 3]>>,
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

fn flatten_matrix(v: Option<serde_json::Value>, mode: &str) -> HashMap<String, f64> {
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
    pub mode: RawMode,
    pub buckets: Vec<[f64; 3]>,
    /// None: the instance has no road data and plans on straight lines.
    pub matrix: Option<HashMap<String, f64>>,
    pub matrix_km: HashMap<String, f64>,
    pub start_base: usize,
    pub end_base_fixed: Option<usize>,
    /// 0-based day idx -> base idx, derived from config.night_pins at load.
    pub night_pin_idx: HashMap<usize, usize>,
    pub lodging: Vec<f64>, // base idx -> cost/night
    pub base_cache: std::cell::RefCell<HashMap<(usize, usize), f64>>,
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

    pub fn haversine_km(&self, i: usize, j: usize) -> f64 {
        let (a, b) = (&self.places[i], &self.places[j]);
        let (la1, la2) = (a.lat.to_radians(), b.lat.to_radians());
        let dphi = la2 - la1;
        let dlmb = (b.lon - a.lon).to_radians();
        let h = (dphi / 2.0).sin().powi(2) + la1.cos() * la2.cos() * (dlmb / 2.0).sin().powi(2);
        2.0 * EARTH_R_KM * h.sqrt().asin()
    }

    pub fn dist_km(&self, i: usize, j: usize) -> f64 {
        let Some(matrix) = &self.matrix else {
            return self.haversine_km(i, j);
        };
        if i == j {
            return 0.0;
        }
        let key = format!("{}|{}", self.places[i].id, self.places[j].id);
        match (matrix.get(&key), self.matrix_km.get(&key)) {
            (Some(_), Some(km)) => *km, // real road km — immune to speed overrides
            (Some(minutes), None) => minutes * self.mode.speed_kmh / 60.0,
            (None, _) => f64::INFINITY,
        }
    }

    /// base travel minutes at full speed (bucket factor NOT applied); infinite
    /// when the road data has no way from i to j
    pub fn base_time_min(&self, i: usize, j: usize) -> f64 {
        if let Some(v) = self.base_cache.borrow().get(&(i, j)) {
            return *v;
        }
        let val = match &self.matrix {
            None => 60.0 * self.haversine_km(i, j) / self.mode.speed_kmh,
            Some(_) if i == j => 0.0,
            Some(matrix) => {
                let key = format!("{}|{}", self.places[i].id, self.places[j].id);
                matrix.get(&key).copied().unwrap_or(f64::INFINITY)
            }
        };
        self.base_cache.borrow_mut().insert((i, j), val);
        val
    }

    pub fn bucket_factor(&self, tau: f64) -> f64 {
        let tod = tau.rem_euclid(MINUTES_PER_DAY);
        for [a, _b, f] in &self.buckets {
            if *a <= tod && tod < *_b {
                return *f;
            }
        }
        f64::NAN // degenerate buckets; caller treats as failure
    }

    /// trav_min(i,j,tau): exact traversal minutes under v(t)=speed/factor(t mod 1440).
    pub fn travel_min(&self, i: usize, j: usize, tau: f64) -> f64 {
        let mut remaining = self.base_time_min(i, j);
        if remaining.is_infinite() {
            return remaining;
        }
        let mut t = tau;
        let mut dur = 0.0;
        for _ in 0..100 {
            let tod = t.rem_euclid(MINUTES_PER_DAY);
            let mut matched = false;
            for [a, b, f] in &self.buckets {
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

    pub fn arc_cost(&self, i: usize, j: usize) -> f64 {
        let mult = if self.mode.cost_kind == "flat" {
            1.0
        } else {
            self.n_members() as f64
        };
        self.mode.cost_per_km * self.dist_km(i, j) * mult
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
        let travel_mode_name = self.config.travel_mode.clone();
        let mode = self
            .travel
            .modes
            .get(&self.config.travel_mode)
            .cloned()
            .ok_or_else(|| format!("travel mode {} missing", self.config.travel_mode))?;
        if mode.speed_kmh <= 0.0 {
            return Err("mode speed must be > 0".into());
        }
        let buckets = mode.buckets.clone().unwrap_or(self.travel.buckets);
        if buckets.is_empty() {
            return Err(format!("travel mode {travel_mode_name} has no buckets"));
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
            mode,
            buckets,
            matrix: self
                .travel
                .matrix
                .map(|matrix| flatten_matrix(Some(matrix), &travel_mode_name)),
            matrix_km: flatten_matrix(self.travel.matrix_km, &travel_mode_name),
            start_base,
            end_base_fixed,
            lodging,
            base_cache: std::cell::RefCell::new(HashMap::new()),
            night_pin_idx,
        })
    }
}
