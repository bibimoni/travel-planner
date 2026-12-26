//! Plan/day evaluation. Port of spip/evaluate.py: canonical earliest-schedule
//! replay per day (F3/F4), capacity/accessibility (F6), fatigue (F7),
//! plan-level F1/F2/F5/F8, and the lexicographic objective (L1, L2, score).

use crate::solver::model::{EPS, Instance, REST_PENALIZED};
use std::collections::HashMap;
use std::rc::Rc;

#[derive(Clone)]
pub struct VisitEval {
    pub place: usize,
    pub arrive: f64,
    pub start: f64,
    pub depart: f64,
}

/// How one leg is travelled; `mode` is an index into `Instance::modes`.
#[derive(Clone, Default)]
pub struct LegEval {
    pub mode: usize,
    pub minutes: f64,
    pub km: f64,
}

#[derive(Clone, Default)]
pub struct DayEval {
    pub feasible: bool,
    pub visits: Vec<VisitEval>,
    /// The leg into every visit, then the one back to the base.
    pub legs: Vec<LegEval>,
    pub fees: f64,
    pub utility: f64,
    pub has_value_visit: bool,
    pub travel_minutes: f64,
    pub travel_cost: f64,
    pub lodging: f64,
    pub arrive_end: f64,
    pub start_base: usize,
    pub end_base: usize,
}

#[derive(Clone)]
pub struct Eval {
    pub feasible: bool,
    pub days: Vec<DayEval>,
    pub v: Vec<f64>, // member-order V_h
    pub mu: f64,
    pub nu: f64,
    pub l1: f64,
    pub l2: f64,
    pub score: f64,
    pub money: f64,
    pub travel_minutes: f64,
    pub per_day_utility: Vec<f64>,
}

impl Eval {
    pub fn better_than(&self, other: &Eval) -> bool {
        if (self.l1 - other.l1).abs() > EPS {
            return self.l1 > other.l1;
        }
        self.l2 < other.l2 - EPS
    }
}

/// The same stops travelled in different ways, the cheapest sum of money and minutes first.
type DayChoices = Rc<Vec<DayEval>>;
type DayCache = std::cell::RefCell<HashMap<(usize, Vec<usize>, usize, usize), DayChoices>>;

/// A way of travelling the first legs of a day, while the day is still possible.
#[derive(Clone)]
struct Prefix {
    modes: Vec<usize>,
    time: f64,
    money: f64,
    minutes: f64,
    fatigue: Vec<f64>,
}

impl Prefix {
    /// Travel tires every member alike and the stops are the same, so one member tells for all.
    fn no_worse_than(&self, other: &Prefix) -> bool {
        self.time <= other.time
            && self.money <= other.money
            && self.minutes <= other.minutes
            && self.fatigue.first() <= other.fatigue.first()
    }
}

/// Drops every prefix another one beats or equals in time, money, minutes and energy.
fn undominated(mut prefixes: Vec<Prefix>) -> Vec<Prefix> {
    let mut kept: Vec<Prefix> = Vec::with_capacity(prefixes.len());
    prefixes.sort_by(|a, b| {
        (a.money + a.minutes)
            .total_cmp(&(b.money + b.minutes))
            .then(a.time.total_cmp(&b.time))
    });
    for prefix in prefixes {
        if !kept.iter().any(|better| better.no_worse_than(&prefix)) {
            kept.push(prefix);
        }
    }
    kept
}

/// Earliest start inside one window of the place that day with room for the whole visit.
fn earliest_start(inst: &Instance, place: usize, day: usize, arrive: f64) -> Option<f64> {
    let p = &inst.places[place];
    let mut best: Option<f64> = None;
    for [e, l] in p.windows.as_ref()?.get(day.to_string().as_str())? {
        let s = arrive.max(*e);
        if s + p.duration <= *l && best.map(|b| s < b).unwrap_or(true) {
            best = Some(s);
        }
    }
    best
}

/// Add one ledger increment and fail the day as soon as a member passes their limit.
fn add_fatigue(
    fatigue: &mut [f64],
    limits: &[Option<f64>],
    member: usize,
    delta: f64,
    feasible: &mut bool,
) {
    fatigue[member] += delta;
    if let Some(limit) = limits[member]
        && fatigue[member] > limit + EPS
    {
        *feasible = false;
    }
}

pub struct Evaluator {
    pub gval: Vec<f64>, // place idx -> group value v_i^G
    mandatory: Vec<String>,
    incompat: Vec<(String, Vec<String>)>,
    vals: Vec<Vec<f64>>, // place idx -> member-order values
    day_cache: DayCache,
}

/// Takes the first way of travelling of every day and, while the trip costs too much, changes
/// the day where another way saves the most money per extra minute.
fn within_budget(choices: &[DayChoices], budget: f64) -> Vec<DayEval> {
    let cost = |day: &DayEval| day.fees + day.travel_cost + day.lodging;
    let mut picked = vec![0; choices.len()];
    while choices
        .iter()
        .zip(&picked)
        .map(|(ways, &way)| cost(&ways[way]))
        .sum::<f64>()
        > budget + EPS
    {
        let mut best: Option<(f64, usize, usize)> = None;
        for (day, ways) in choices.iter().enumerate() {
            let now = &ways[picked[day]];
            for (way, other) in ways.iter().enumerate() {
                let saved = now.travel_cost - other.travel_cost;
                if saved <= 0.0 {
                    continue;
                }
                let rate = saved / (other.travel_minutes - now.travel_minutes).max(EPS);
                if best.is_none_or(|(known, _, _)| rate > known) {
                    best = Some((rate, day, way));
                }
            }
        }
        let Some((_, day, way)) = best else { break };
        picked[day] = way;
    }
    choices
        .iter()
        .zip(picked)
        .map(|(ways, way)| ways[way].clone())
        .collect()
}

impl Evaluator {
    pub fn new(inst: &Instance) -> Self {
        let gval: Vec<f64> = inst
            .places
            .iter()
            .map(|p| {
                inst.members
                    .iter()
                    .enumerate()
                    .map(|(m, _)| {
                        inst.members[m].weight
                            * p.values
                                .as_ref()
                                .and_then(|v| v.get(&inst.members[m].id))
                                .unwrap_or(&0.0)
                            / inst.normalizers[m]
                    })
                    .sum()
            })
            .collect();
        Evaluator {
            gval,
            mandatory: inst
                .places
                .iter()
                .filter(|p| p.mandatory)
                .map(|p| p.id.clone())
                .collect(),
            incompat: inst
                .places
                .iter()
                .filter(|p| {
                    p.incompatible_with
                        .as_ref()
                        .map(|v| !v.is_empty())
                        .unwrap_or(false)
                })
                .map(|p| {
                    (
                        p.id.clone(),
                        p.incompatible_with.clone().unwrap_or_default(),
                    )
                })
                .collect(),
            vals: inst
                .places
                .iter()
                .map(|p| {
                    inst.members
                        .iter()
                        .map(|m| {
                            p.values
                                .as_ref()
                                .and_then(|v| v.get(&m.id))
                                .copied()
                                .unwrap_or(0.0)
                        })
                        .collect()
                })
                .collect(),
            day_cache: std::cell::RefCell::new(HashMap::new()),
        }
    }

    fn eval_day(
        &self,
        inst: &Instance,
        day: usize,
        seq: &[usize],
        start_base: usize,
        end_base: usize,
    ) -> DayChoices {
        let key = (day, seq.to_vec(), start_base, end_base);
        if let Some(hit) = self.day_cache.borrow().get(&key) {
            return hit.clone();
        }
        let replay =
            |modes: &[usize]| self.replay_day(inst, day, seq, (start_base, end_base), modes);
        let modes = inst.day_modes(day);
        let mut choices: Vec<DayEval> = if modes.len() > 1 {
            self.ways_to_travel(inst, day, seq, start_base, end_base)
                .iter()
                .map(|way| replay(way))
                .collect()
        } else {
            Vec::new()
        };
        if inst.long_walks {
            let long = |day: &DayEval| {
                day.legs
                    .iter()
                    .any(|leg| inst.is_long_walk(leg.mode, leg.minutes))
            };
            // Without a long walk first, so that only a short budget leads to one.
            choices.sort_by_key(long);
            if choices.first().is_some_and(long) {
                choices.clear();
            }
        }
        if choices.is_empty() {
            let mut day = replay(&vec![modes[0]; seq.len() + 1]);
            day.feasible &= modes.len() == 1;
            choices.push(day);
        }
        let out = Rc::new(choices);
        self.day_cache.borrow_mut().insert(key, out.clone());
        out
    }

    /// The mode of every leg for each way through the day that no other way beats.
    fn ways_to_travel(
        &self,
        inst: &Instance,
        day: usize,
        seq: &[usize],
        start_base: usize,
        end_base: usize,
    ) -> Vec<Vec<usize>> {
        let within = |fatigue: &[f64]| {
            fatigue
                .iter()
                .zip(&inst.fatigue_limit)
                .all(|(value, limit)| limit.is_none_or(|limit| *value <= limit + EPS))
        };
        let start = inst.config.day_start_abs[day - 1];
        let horizon_end = start + inst.config.day_budget[day - 1];
        let mut prefixes = vec![Prefix {
            modes: Vec::new(),
            time: start,
            money: 0.0,
            minutes: 0.0,
            fatigue: vec![0.0; inst.members.len()],
        }];
        let mut from = start_base;
        for (index, &to) in seq.iter().chain([&end_base]).enumerate() {
            let visited = index < seq.len();
            let mut next = Vec::new();
            for prefix in &prefixes {
                for &mode in inst.day_modes(day) {
                    let leg = inst.leg_min(mode, from, to, prefix.time);
                    if !leg.is_finite() || leg > inst.leg_limit(mode) + EPS {
                        continue;
                    }
                    let mut reached = prefix.clone();
                    for value in &mut reached.fatigue {
                        *value += inst.modes[mode].fatigue_per_min * leg;
                    }
                    if !within(&reached.fatigue) {
                        continue;
                    }
                    reached.modes.push(mode);
                    reached.money += inst.leg_cost(mode, from, to, prefix.time, leg);
                    reached.minutes += leg;
                    reached.time += leg;
                    if visited {
                        let Some(begin) = earliest_start(inst, to, day, reached.time) else {
                            continue;
                        };
                        reached.time = begin + inst.places[to].duration;
                        for (value, member) in reached.fatigue.iter_mut().zip(&inst.members) {
                            *value += inst.visit_fatigue(to, &member.id);
                        }
                        if !within(&reached.fatigue) {
                            continue;
                        }
                    }
                    if reached.time <= horizon_end + EPS {
                        next.push(reached);
                    }
                }
            }
            prefixes = undominated(next);
            from = to;
        }
        // Only money and minutes count once the day is over.
        for prefix in &mut prefixes {
            prefix.time = 0.0;
            prefix.fatigue.clear();
        }
        undominated(prefixes)
            .into_iter()
            .map(|prefix| prefix.modes)
            .collect()
    }

    /// Judges one day travelled in the given modes, one per leg with the way back last.
    fn replay_day(
        &self,
        inst: &Instance,
        day: usize,
        seq: &[usize],
        (start_base, end_base): (usize, usize),
        modes: &[usize],
    ) -> DayEval {
        let a_d = inst.config.day_start_abs[day - 1];
        let horizon_end = a_d + inst.config.day_budget[day - 1];
        let mut de = DayEval {
            feasible: inst.allows_stops(day, seq.len()),
            visits: Vec::new(),
            legs: Vec::with_capacity(modes.len()),
            fees: 0.0,
            utility: 0.0,
            has_value_visit: false,
            travel_minutes: 0.0,
            travel_cost: 0.0,
            lodging: inst.lodging[end_base],
            arrive_end: 0.0,
            start_base,
            end_base,
        };

        // F6 capacity/accessibility + fees/utility (timing-independent)
        for &idx in seq {
            let p = &inst.places[idx];
            if p.kind != "poi" {
                de.feasible = false;
                continue;
            }
            if (inst.n_members() as f64) > p.capacity + EPS {
                de.feasible = false;
            }
            for m in &inst.members {
                if !p
                    .accessible
                    .as_ref()
                    .and_then(|a| a.get(&m.id))
                    .copied()
                    .unwrap_or(true)
                {
                    de.feasible = false;
                }
            }
            de.fees += match p.fee_kind.as_str() {
                "per_person" => p.fee * inst.n_members() as f64,
                "per_minute" => p.fee * p.duration,
                _ => p.fee,
            };
            de.utility += self.gval[idx];
            if self.gval[idx] > 0.0 {
                de.has_value_visit = true;
            }
        }

        // F3/F4 + F7: canonical earliest replay with the running-peak energy ledger in
        // visiting order: leg increment, then stop increment, then the closing return leg.
        let mut fatigue = vec![0.0_f64; inst.members.len()];
        let mut t = a_d;
        let mut cur = start_base;
        let mut windows_ok = true;
        for (&idx, &mode) in seq.iter().zip(modes) {
            let p = &inst.places[idx];
            let leg = inst.leg_min(mode, cur, idx, t);
            if leg.is_infinite() {
                de.feasible = false; // no road: nothing after it can be timed
                windows_ok = false;
                break;
            }
            if leg > inst.leg_limit(mode) + EPS {
                de.feasible = false;
            }
            de.travel_minutes += leg;
            de.travel_cost += inst.leg_cost(mode, cur, idx, t, leg);
            de.legs.push(LegEval {
                mode,
                minutes: leg,
                km: inst.leg_km(mode, cur, idx),
            });
            for mi in 0..inst.members.len() {
                add_fatigue(
                    &mut fatigue,
                    &inst.fatigue_limit,
                    mi,
                    inst.modes[mode].fatigue_per_min * leg,
                    &mut de.feasible,
                );
            }
            let arrive = t + leg;
            let s = match earliest_start(inst, idx, day, arrive) {
                Some(s) => s,
                None => {
                    de.feasible = false;
                    windows_ok = false;
                    break;
                }
            };
            let depart = s + p.duration;
            de.visits.push(VisitEval {
                place: idx,
                arrive,
                start: s,
                depart,
            });
            for (mi, m) in inst.members.iter().enumerate() {
                add_fatigue(
                    &mut fatigue,
                    &inst.fatigue_limit,
                    mi,
                    inst.visit_fatigue(idx, &m.id),
                    &mut de.feasible,
                );
            }
            t = depart;
            cur = idx;
        }
        let mode = modes[seq.len()];
        let leg_end = inst.leg_min(mode, cur, end_base, t);
        if leg_end.is_infinite() {
            de.feasible = false;
        } else if windows_ok {
            if leg_end > inst.leg_limit(mode) + EPS {
                de.feasible = false;
            }
            de.travel_minutes += leg_end;
            de.travel_cost += inst.leg_cost(mode, cur, end_base, t, leg_end);
            de.legs.push(LegEval {
                mode,
                minutes: leg_end,
                km: inst.leg_km(mode, cur, end_base),
            });
            for mi in 0..inst.members.len() {
                add_fatigue(
                    &mut fatigue,
                    &inst.fatigue_limit,
                    mi,
                    inst.modes[mode].fatigue_per_min * leg_end,
                    &mut de.feasible,
                );
            }
            let arrive_end = t + leg_end;
            de.arrive_end = arrive_end;
            if arrive_end > horizon_end + EPS {
                de.feasible = false;
            }
        }
        de
    }

    /// Full plan evaluation. mandatory_pending=true skips the "mandatory not
    /// yet visited" half of F8 (search states); final plans use strict mode.
    pub fn evaluate(
        &self,
        inst: &Instance,
        routes: &[Vec<usize>],
        end_bases: &[usize],
        mandatory_pending: bool,
    ) -> Eval {
        let mut feasible = true;
        let mut seen: HashMap<String, usize> = HashMap::new();

        // F1: well-formed, visit-once
        for (d, seq) in routes.iter().enumerate() {
            for &idx in seq {
                let pid = &inst.places[idx].id;
                if inst.places[idx].kind != "poi" {
                    feasible = false;
                }
                if seen.insert(pid.clone(), d + 1).is_some() {
                    feasible = false;
                }
            }
        }
        // F2: end bases
        if let Some(ebf) = inst.end_base_fixed {
            for &eb in end_bases {
                if eb != ebf {
                    feasible = false;
                }
            }
        }
        // F2-pin: a night-pinned day must end at its named base
        for (&d, &b) in inst.night_pin_idx.iter() {
            if end_bases[d] != b {
                feasible = false;
            }
        }
        // day evaluations
        let mut choices: Vec<DayChoices> = Vec::with_capacity(inst.config.days);
        let mut sb = inst.start_base;
        for d in 0..inst.config.days {
            let eb = end_bases[d];
            choices.push(self.eval_day(inst, d + 1, &routes[d], sb, eb));
            sb = eb;
        }
        let days = within_budget(&choices, inst.config.money_budget);
        if days.iter().any(|d| !d.feasible) {
            feasible = false;
        }
        let money: f64 = days
            .iter()
            .map(|d| d.fees + d.travel_cost + d.lodging)
            .sum();
        let travel_minutes: f64 = days.iter().map(|d| d.travel_minutes).sum();

        // F5
        if money > inst.config.money_budget + EPS {
            feasible = false;
        }
        // F8
        let visited: std::collections::HashSet<&String> = seen.keys().collect();
        if !mandatory_pending {
            for pid in &self.mandatory {
                if !visited.contains(pid) {
                    feasible = false;
                }
            }
        }
        for (pid, qs) in &self.incompat {
            if visited.contains(pid) && qs.iter().any(|q| visited.contains(&q)) {
                feasible = false;
            }
        }

        // objective (defined even when infeasible; scoring uses feasible only)
        let mut sv: Vec<&String> = visited.iter().copied().collect();
        sv.sort();
        let v: Vec<f64> = (0..inst.members.len())
            .map(|j| {
                sv.iter()
                    .map(|pid| self.vals[inst.place_index[*pid]][j])
                    .sum::<f64>()
                    / inst.normalizers[j]
            })
            .collect();
        let per_day_utility: Vec<f64> = days.iter().map(|d| d.utility).collect();
        let mu = if inst.config.mu_day_mode == REST_PENALIZED {
            // Parity with python spip.evaluate.Evaluator._mu_days: a visitless
            // day enters mu at 0.0 when some unvisited POI still has an open
            // window on it; genuinely exhausted days stay excused.
            days.iter()
                .enumerate()
                .filter(|(di, _)| !inst.config.rest_days.contains(&(di + 1)))
                .filter_map(|(di, d)| {
                    if d.has_value_visit {
                        Some(d.utility)
                    } else {
                        let wasted = inst.places.iter().any(|p| {
                            !visited.contains(&p.id)
                                && p.windows
                                    .as_ref()
                                    .and_then(|w| w.get((di + 1).to_string().as_str()))
                                    .is_some_and(|w| !w.is_empty())
                        });
                        if wasted { Some(0.0) } else { None }
                    }
                })
                .fold(f64::INFINITY, f64::min)
        } else {
            days.iter()
                .enumerate()
                .filter(|(di, d)| d.has_value_visit && !inst.config.rest_days.contains(&(di + 1)))
                .map(|(_, d)| d.utility)
                .fold(f64::INFINITY, f64::min)
        };
        let mu = if mu.is_finite() { mu } else { 0.0 };
        let nu = v.iter().cloned().fold(f64::INFINITY, f64::min);
        let nu = if nu.is_finite() { nu } else { 0.0 };
        let l1: f64 = (0..inst.members.len())
            .map(|j| inst.members[j].weight * v[j])
            .sum::<f64>()
            + inst.config.lambda_day * mu
            + inst.config.lambda_member * nu;
        let l2 = money + travel_minutes;
        let score = l1
            - inst.config.cost_weight_money * money
            - inst.config.cost_weight_time * travel_minutes;
        Eval {
            feasible,
            days,
            v,
            mu,
            nu,
            l1,
            l2,
            score,
            money,
            travel_minutes,
            per_day_utility,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    /// Three stops by three modes with a rush hour, and limits that some ways break.
    #[test]
    fn the_ways_through_a_day_hold_the_best_and_the_cheapest_of_all_ways() {
        let place = |id: &str, lat: f64, open: f64| {
            json!({"id": id, "name": id, "kind": "poi", "lat": lat, "lon": 0.0, "duration": 40.0,
                   "windows": {"1": [[open, 1000.0]]}, "values": {"h": 1.0}, "fatigue": 20.0})
        };
        let mode = |speed: f64, base: f64, per_km: f64, tired: f64| {
            json!({"speed_kmh": speed, "base_fare": base, "base_km": 2.0, "cost_per_km": per_km,
                   "fatigue_per_min": tired,
                   "buckets": [[0.0, 540.0, 1.6], [540.0, 1440.0, 1.0]],
                   "fare_buckets": [[0.0, 540.0, 1.5], [540.0, 1440.0, 1.0]]})
        };
        for (day_budget, limit) in [
            (600.0, 400.0),
            (400.0, 400.0),
            (330.0, 160.0),
            (270.0, 160.0),
        ] {
            let raw = json!({
                "id": "ways",
                "config": {"days": 1, "day_start_abs": [480.0], "day_budget": [day_budget],
                    "money_budget": 1000.0, "lambda_day": 0.5, "lambda_member": 1.0,
                    "cost_weight_money": 0.002, "cost_weight_time": 0.001,
                    "travel_mode": "walk", "leg_modes": ["walk", "motorbike", "car"]},
                "party": {"members": [{"id": "h", "weight": 1.0}], "fatigue_limit": {"h": limit}},
                "travel": {"modes": {"walk": mode(4.5, 0.0, 0.0, 2.5),
                    "motorbike": mode(20.0, 13.0, 4.0, 1.8), "car": mode(25.0, 28.0, 10.0, 0.3)}},
                "places": [{"id": "base", "name": "base", "kind": "base", "lat": 0.0, "lon": 0.0, "duration": 0.0},
                    place("a", 0.01, 480.0), place("b", 0.05, 560.0), place("c", 0.03, 480.0)],
                "start_base": "base", "end_base_fixed": "base",
            });
            let inst = Instance::load_json(&raw.to_string()).unwrap();
            let evaluator = Evaluator::new(&inst);
            let seq = [1, 2, 3];
            let (mut best, mut cheapest) = (f64::INFINITY, f64::INFINITY);
            for code in 0..81 {
                let modes: Vec<usize> = (0..4).map(|leg| code / 3usize.pow(leg) % 3).collect();
                let day = evaluator.replay_day(&inst, 1, &seq, (0, 0), &modes);
                if day.feasible {
                    best = best.min(day.travel_cost + day.travel_minutes);
                    cheapest = cheapest.min(day.travel_cost);
                }
            }
            let ways = evaluator.eval_day(&inst, 1, &seq, 0, 0);
            assert_eq!(ways[0].feasible, best.is_finite());
            if best.is_finite() {
                assert!((ways[0].travel_cost + ways[0].travel_minutes - best).abs() < 1e-9);
                let least = ways
                    .iter()
                    .map(|way| way.travel_cost)
                    .fold(f64::INFINITY, f64::min);
                assert!((least - cheapest).abs() < 1e-9);
            }
        }
    }
}
