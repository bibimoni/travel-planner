//! Plan/day evaluation. Port of spip/evaluate.py: canonical earliest-schedule
//! replay per day (F3/F4), capacity/accessibility (F6), fatigue (F7),
//! plan-level F1/F2/F5/F8, and the lexicographic objective (L1, L2, score).

use crate::solver::model::{EPS, Instance};
use std::collections::HashMap;

#[derive(Clone)]
pub struct VisitEval {
    pub place: usize,
    pub arrive: f64,
    pub start: f64,
    pub depart: f64,
}

#[derive(Clone, Default)]
pub struct DayEval {
    pub feasible: bool,
    pub visits: Vec<VisitEval>,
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

type DayCache = std::cell::RefCell<HashMap<(usize, Vec<usize>, usize, usize), DayEval>>;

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

    pub fn eval_day(
        &self,
        inst: &Instance,
        day: usize,
        seq: &[usize],
        start_base: usize,
        end_base: usize,
    ) -> DayEval {
        let key = (day, seq.to_vec(), start_base, end_base);
        if let Some(hit) = self.day_cache.borrow().get(&key) {
            return hit.clone();
        }
        let out = self.eval_day_uncached(inst, day, seq, start_base, end_base);
        self.day_cache.borrow_mut().insert(key, out.clone());
        out
    }

    fn eval_day_uncached(
        &self,
        inst: &Instance,
        day: usize,
        seq: &[usize],
        start_base: usize,
        end_base: usize,
    ) -> DayEval {
        let a_d = inst.config.day_start_abs[day - 1];
        let horizon_end = a_d + inst.config.day_budget[day - 1];
        let mut de = DayEval {
            feasible: true,
            visits: Vec::new(),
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
        for &idx in seq {
            let p = &inst.places[idx];
            let leg = inst.travel_min(cur, idx, t);
            if leg.is_infinite() {
                de.feasible = false; // no road: nothing after it can be timed
                windows_ok = false;
                break;
            }
            if inst.max_leg_minutes.is_some_and(|max| leg > max + EPS) {
                de.feasible = false;
            }
            de.travel_minutes += leg;
            de.travel_cost += inst.arc_cost(cur, idx);
            for mi in 0..inst.members.len() {
                add_fatigue(
                    &mut fatigue,
                    &inst.fatigue_limit,
                    mi,
                    inst.mode.fatigue_per_min * leg,
                    &mut de.feasible,
                );
            }
            let arrive = t + leg;
            // earliest feasible start inside one window with room for duration
            let mut best: Option<f64> = None;
            if let Some(wins) = p
                .windows
                .as_ref()
                .and_then(|w| w.get(day.to_string().as_str()))
            {
                for [e, l] in wins {
                    let s = arrive.max(*e);
                    if s + p.duration <= *l && best.map(|b| s < b).unwrap_or(true) {
                        best = Some(s);
                    }
                }
            }
            let s = match best {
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
        let leg_end = inst.travel_min(cur, end_base, t);
        if leg_end.is_infinite() {
            de.feasible = false;
        } else if windows_ok {
            if inst.max_leg_minutes.is_some_and(|max| leg_end > max + EPS) {
                de.feasible = false;
            }
            de.travel_minutes += leg_end;
            de.travel_cost += inst.arc_cost(cur, end_base);
            for mi in 0..inst.members.len() {
                add_fatigue(
                    &mut fatigue,
                    &inst.fatigue_limit,
                    mi,
                    inst.mode.fatigue_per_min * leg_end,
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
        let mut days: Vec<DayEval> = Vec::with_capacity(inst.config.days);
        let mut sb = inst.start_base;
        for d in 0..inst.config.days {
            let eb = end_bases[d];
            days.push(self.eval_day(inst, d + 1, &routes[d], sb, eb));
            sb = eb;
        }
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
        let mu = if inst.config.mu_day_mode == "rest_penalized" {
            // Parity with python spip.evaluate.Evaluator._mu_days: a visitless
            // day enters mu at 0.0 when some unvisited POI still has an open
            // window on it; genuinely exhausted days stay excused.
            days.iter()
                .enumerate()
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
                .filter(|d| d.has_value_visit)
                .map(|d| d.utility)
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
