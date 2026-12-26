//! Exact small-instance solver: complete enumeration with live pruning.
//!
//! Rust port of the search in `spip/exact.py` for trips with one way of travelling (`solve`
//! refuses the others) and K=1. The plan is re-evaluated by the worker evaluator; `complete`
//! is false when a time/node budget stops enumeration early.

use std::collections::{HashMap, HashSet};
use std::time::Instant;

use crate::solver::eval::{Eval, Evaluator};
use crate::solver::model::{EPS, Instance, REST_PENALIZED, RawPlace};

#[derive(Clone, Debug, Default)]
pub struct ExactStats {
    pub assignments_evaluated: usize,
    pub day_route_solves: usize,
    pub day_cache_hits: usize,
    pub perm_nodes: usize,
    pub complete: bool,
}

struct Best {
    key: (f64, f64),
    routes: Vec<Vec<usize>>,
    end_bases: Vec<usize>,
}

fn fee_of(place: &RawPlace, n_members: usize) -> f64 {
    match place.fee_kind.as_str() {
        "per_person" => place.fee * n_members as f64,
        "per_minute" => place.fee * place.duration,
        _ => place.fee,
    }
}

fn earliest_service(inst: &Instance, place: usize, day: usize, arrive: f64) -> Option<f64> {
    let p = &inst.places[place];
    let windows = p.windows.as_ref()?.get(&day.to_string())?;
    let mut best: Option<f64> = None;
    for [e, l] in windows {
        let start = arrive.max(*e);
        if start + p.duration <= *l + 1e-12 && best.is_none_or(|b| start < b) {
            best = Some(start);
        }
    }
    best
}

fn round9(x: f64) -> f64 {
    (x * 1e9).round() / 1e9
}

fn key_better(new_key: (f64, f64), old_key: (f64, f64)) -> bool {
    if (new_key.0 - old_key.0).abs() > 1e-12 {
        new_key.0 > old_key.0
    } else {
        new_key.1 > old_key.1 + 1e-12
    }
}

struct DayEnumerator<'a> {
    inst: &'a Instance,
    day: usize,
    end_base: usize,
    horizon_end: f64,
    fees: f64,
    lodging: f64,
    psi: Vec<f64>,
    limits: Vec<Option<f64>>,
    time_limit_s: Option<f64>,
    started: Instant,
    max_perm_nodes: Option<usize>,
    perm_nodes: usize,
    complete: bool,
    best_cost: f64,
    best_seq: Option<Vec<usize>>,
    best_travel: f64,
    best_money: f64,
}

impl<'a> DayEnumerator<'a> {
    fn timed_out(&self) -> bool {
        self.time_limit_s
            .is_some_and(|limit| self.started.elapsed().as_secs_f64() > limit)
    }

    fn run(&mut self, set: Vec<usize>, start_base: usize, start_time: f64) {
        let fatigue = vec![0.0; self.inst.members.len()];
        self.rec(Vec::new(), set, start_base, start_time, (0.0, 0.0), fatigue);
    }

    fn rec(
        &mut self,
        prefix: Vec<usize>,
        pool: Vec<usize>,
        cur: usize,
        t: f64,
        travel: (f64, f64),
        fatigue: Vec<f64>,
    ) {
        let (travel_min, travel_cost) = travel;
        if self.timed_out()
            || self
                .max_perm_nodes
                .is_some_and(|max| self.perm_nodes >= max)
        {
            self.complete = false;
            return;
        }
        if self.fees + travel_cost + self.lodging > self.inst.config.money_budget + EPS {
            return;
        }
        if pool.is_empty() {
            let leg = self.inst.travel_min(cur, self.end_base, t);
            if !leg.is_finite() {
                return;
            }
            if leg > self.inst.leg_limit(0) + EPS {
                return;
            }
            if t + leg > self.horizon_end {
                return;
            }
            let mut next_fatigue = fatigue.clone();
            for (m, value) in next_fatigue.iter_mut().enumerate() {
                *value += self.psi[m] * leg;
                if let Some(limit) = self.limits[m]
                    && *value > limit + EPS
                {
                    return;
                }
            }
            let money_d = self.fees
                + travel_cost
                + self.inst.leg_cost(0, cur, self.end_base, t, leg)
                + self.lodging;
            let travel_d = travel_min + leg;
            let cost = money_d + travel_d;
            if cost < self.best_cost - 1e-9 {
                self.best_cost = cost;
                self.best_seq = Some(prefix);
                self.best_travel = travel_d;
                self.best_money = money_d;
            }
            return;
        }

        for k in 0..pool.len() {
            let j = pool[k];
            self.perm_nodes += 1;
            let leg = self.inst.travel_min(cur, j, t);
            if !leg.is_finite() {
                continue;
            }
            if leg > self.inst.leg_limit(0) + EPS {
                continue;
            }
            let arrive = t + leg;
            let Some(start) = earliest_service(self.inst, j, self.day, arrive) else {
                continue;
            };
            let pj = &self.inst.places[j];
            let mut next_fatigue = fatigue.clone();
            let mut ok = true;
            for (m, value) in next_fatigue.iter_mut().enumerate() {
                let after_leg = fatigue[m] + self.psi[m] * leg;
                if let Some(limit) = self.limits[m]
                    && after_leg > limit + EPS
                {
                    ok = false;
                    break;
                }
                let after_stop = after_leg + self.inst.visit_fatigue(j, &self.inst.members[m].id);
                *value = after_stop;
                if let Some(limit) = self.limits[m]
                    && after_stop > limit + EPS
                {
                    ok = false;
                    break;
                }
            }
            if !ok {
                continue;
            }
            let mut new_pool = pool.clone();
            new_pool.remove(k);
            let mut new_prefix = prefix.clone();
            new_prefix.push(j);
            self.rec(
                new_prefix,
                new_pool,
                j,
                start + pj.duration,
                (
                    travel_min + leg,
                    travel_cost + self.inst.leg_cost(0, cur, j, t, leg),
                ),
                next_fatigue,
            );
        }
    }
}

type DayCache = HashMap<(usize, Vec<usize>, usize, usize), Option<(Vec<usize>, f64, f64)>>;
type ExactResult = (
    Option<Vec<Vec<usize>>>,
    Option<Vec<usize>>,
    Option<Eval>,
    ExactStats,
);

pub struct ExactSolver<'a> {
    inst: &'a Instance,
    ev: Evaluator,
    time_limit_s: Option<f64>,
    max_perm_nodes: Option<usize>,
    started: Option<Instant>,
    pub stats: ExactStats,
    day_cache: DayCache,
    eligible: Vec<bool>,
    window_days: Vec<Vec<usize>>,
    mandatory: Vec<usize>,
    pois: Vec<usize>,
    exc: Vec<(usize, usize)>,
}

impl<'a> ExactSolver<'a> {
    pub fn new(
        inst: &'a Instance,
        time_limit_s: Option<f64>,
        max_perm_nodes: Option<usize>,
    ) -> Self {
        let pois = inst.poi_indices();
        let eligible: Vec<bool> = (0..inst.places.len())
            .map(|i| {
                let p = &inst.places[i];
                if (inst.n_members() as f64) > p.capacity + EPS {
                    return false;
                }
                inst.members.iter().all(|m| {
                    p.accessible
                        .as_ref()
                        .and_then(|a| a.get(&m.id))
                        .copied()
                        .unwrap_or(true)
                })
            })
            .collect();
        let window_days: Vec<Vec<usize>> = inst
            .places
            .iter()
            .map(|p| {
                let mut days: Vec<usize> = p
                    .windows
                    .as_ref()
                    .map(|w| w.keys().filter_map(|k| k.parse::<usize>().ok()).collect())
                    .unwrap_or_default();
                days.sort_unstable();
                days
            })
            .collect();
        let mandatory: Vec<usize> = pois
            .iter()
            .copied()
            .filter(|&i| inst.places[i].mandatory)
            .collect();
        let mut exc_set = HashSet::new();
        for p in &inst.places {
            if let Some(qs) = &p.incompatible_with {
                for q in qs {
                    if let (Some(&a), Some(&b)) =
                        (inst.place_index.get(&p.id), inst.place_index.get(q))
                    {
                        exc_set.insert(if a < b { (a, b) } else { (b, a) });
                    }
                }
            }
        }
        let mut exc: Vec<(usize, usize)> = exc_set.into_iter().collect();
        exc.sort_unstable();
        ExactSolver {
            inst,
            ev: Evaluator::new(inst),
            time_limit_s,
            max_perm_nodes,
            started: None,
            stats: ExactStats {
                complete: true,
                ..ExactStats::default()
            },
            day_cache: HashMap::new(),
            eligible,
            window_days,
            mandatory,
            pois,
            exc,
        }
    }

    fn timed_out(&self) -> bool {
        self.time_limit_s.is_some_and(|limit| {
            self.started
                .is_some_and(|start| start.elapsed().as_secs_f64() > limit)
        })
    }

    fn base_combinations(&self) -> Vec<Vec<usize>> {
        let days = self.inst.config.days;
        let mut combos: Vec<Vec<usize>> = if let Some(fixed) = self.inst.end_base_fixed {
            vec![vec![fixed; days]]
        } else {
            let bases: Vec<usize> = self
                .inst
                .places
                .iter()
                .enumerate()
                .filter(|(_, p)| p.kind == "base")
                .map(|(i, _)| i)
                .collect();
            fn product(
                bases: &[usize],
                days: usize,
                cur: &mut Vec<usize>,
                out: &mut Vec<Vec<usize>>,
            ) {
                if cur.len() == days {
                    out.push(cur.clone());
                    return;
                }
                for &b in bases {
                    cur.push(b);
                    product(bases, days, cur, out);
                    cur.pop();
                }
            }
            let mut out = Vec::new();
            product(&bases, days, &mut Vec::new(), &mut out);
            out
        };
        for combo in &mut combos {
            for (&day, &base) in &self.inst.night_pin_idx {
                if day < combo.len() {
                    combo[day] = base;
                }
            }
        }
        combos.sort();
        combos.dedup();
        combos
    }

    pub fn solve(&mut self) -> ExactResult {
        self.started = Some(Instant::now());
        if self
            .mandatory
            .iter()
            .any(|&i| !self.eligible[i] || self.window_days[i].is_empty())
        {
            self.stats.complete = true;
            return (None, None, None, self.stats.clone());
        }
        let mut best: Option<Best> = None;
        for end_bases in self.base_combinations() {
            if self.timed_out() {
                self.stats.complete = false;
                break;
            }
            let mut day_sets = vec![Vec::new(); self.inst.config.days];
            self.assign_rec(0, &mut day_sets, &end_bases, &mut best, 0.0);
        }
        let stats = self.stats.clone();
        let Some(best) = best else {
            return (None, None, None, stats);
        };
        let ev = self
            .ev
            .evaluate(self.inst, &best.routes, &best.end_bases, false);
        (Some(best.routes), Some(best.end_bases), Some(ev), stats)
    }

    fn assign_rec(
        &mut self,
        k: usize,
        day_sets: &mut Vec<Vec<usize>>,
        end_bases: &[usize],
        best: &mut Option<Best>,
        fees_so_far: f64,
    ) {
        if self.timed_out() {
            self.stats.complete = false;
            return;
        }
        let inst = self.inst;
        let lodging_total: f64 = end_bases.iter().map(|&b| inst.lodging[b]).sum();
        if fees_so_far + lodging_total > inst.config.money_budget + EPS {
            return;
        }
        if k == self.pois.len() {
            self.eval_assignment(day_sets, end_bases, best);
            return;
        }
        let i = self.pois[k];
        if !self.eligible[i] || self.window_days[i].is_empty() {
            if inst.places[i].mandatory {
                return;
            }
            self.assign_rec(k + 1, day_sets, end_bases, best, fees_so_far);
            return;
        }
        if !inst.places[i].mandatory {
            self.assign_rec(k + 1, day_sets, end_bases, best, fees_so_far);
        }
        let fee_i = fee_of(&inst.places[i], inst.n_members());
        let window_days = self.window_days[i].clone();
        for day in window_days {
            if day == 0 || day > inst.config.days {
                continue;
            }
            if fees_so_far + fee_i + lodging_total > inst.config.money_budget + EPS {
                continue;
            }
            day_sets[day - 1].push(i);
            self.assign_rec(k + 1, day_sets, end_bases, best, fees_so_far + fee_i);
            day_sets[day - 1].pop();
        }
    }

    fn eval_assignment(
        &mut self,
        day_sets: &[Vec<usize>],
        end_bases: &[usize],
        best: &mut Option<Best>,
    ) {
        let inst = self.inst;
        self.stats.assignments_evaluated += 1;
        let mut visited = HashSet::new();
        for set in day_sets {
            visited.extend(set.iter().copied());
        }
        for &(a, b) in &self.exc {
            if visited.contains(&a) && visited.contains(&b) {
                return;
            }
        }
        for &i in &self.mandatory {
            if !visited.contains(&i) {
                return;
            }
        }

        let mut day_routes: Vec<Vec<usize>> = Vec::with_capacity(inst.config.days);
        let mut money_total = 0.0;
        let mut travel_total = 0.0;
        let mut start_base = inst.start_base;
        for d in 0..inst.config.days {
            let mut set = day_sets[d].clone();
            set.sort_unstable();
            let Some((seq, money_d, travel_d)) =
                self.best_day_route(d + 1, &set, start_base, end_bases[d])
            else {
                return;
            };
            money_total += money_d;
            travel_total += travel_d;
            day_routes.push(seq);
            start_base = end_bases[d];
        }
        if money_total > inst.config.money_budget + EPS {
            return;
        }

        let per_day_u: Vec<f64> = day_routes
            .iter()
            .map(|route| route.iter().map(|&i| self.ev.gval[i]).sum())
            .collect();
        let has_value: Vec<bool> = day_routes
            .iter()
            .map(|route| route.iter().any(|&i| self.ev.gval[i] > 0.0))
            .collect();
        let mu = if inst.config.mu_day_mode == REST_PENALIZED {
            let visited_idx: HashSet<usize> =
                day_routes.iter().flat_map(|r| r.iter().copied()).collect();
            let mut used = Vec::new();
            for (d, utility) in per_day_u.iter().enumerate().take(inst.config.days) {
                if inst.config.rest_days.contains(&(d + 1)) {
                    continue;
                }
                if has_value[d] {
                    used.push(*utility);
                } else {
                    let wasted = inst.places.iter().enumerate().any(|(idx, p)| {
                        !visited_idx.contains(&idx)
                            && p.windows
                                .as_ref()
                                .and_then(|w| w.get(&(d + 1).to_string()))
                                .is_some_and(|w| !w.is_empty())
                    });
                    if wasted {
                        used.push(0.0);
                    }
                }
            }
            used.into_iter().fold(f64::INFINITY, f64::min)
        } else {
            per_day_u
                .iter()
                .copied()
                .zip(&has_value)
                .enumerate()
                .filter(|(d, (_, has))| **has && !inst.config.rest_days.contains(&(d + 1)))
                .map(|(_, (u, _))| u)
                .fold(f64::INFINITY, f64::min)
        };
        let mu = if mu.is_finite() { mu } else { 0.0 };

        let mut v = vec![0.0; inst.members.len()];
        for route in &day_routes {
            for &i in route {
                if let Some(values) = &inst.places[i].values {
                    for (m, member) in inst.members.iter().enumerate() {
                        v[m] +=
                            values.get(&member.id).copied().unwrap_or(0.0) / inst.normalizers[m];
                    }
                }
            }
        }
        let nu = v.iter().copied().fold(f64::INFINITY, f64::min);
        let nu = if nu.is_finite() { nu } else { 0.0 };
        let l1: f64 = inst
            .members
            .iter()
            .enumerate()
            .map(|(m, member)| member.weight * v[m])
            .sum::<f64>()
            + inst.config.lambda_day * mu
            + inst.config.lambda_member * nu;
        let l2 = money_total + travel_total;
        let key = (round9(l1), -round9(l2));
        if best
            .as_ref()
            .is_none_or(|current| key_better(key, current.key))
        {
            *best = Some(Best {
                key,
                routes: day_routes,
                end_bases: end_bases.to_vec(),
            });
        }
    }

    fn best_day_route(
        &mut self,
        day: usize,
        set: &[usize],
        start_base: usize,
        end_base: usize,
    ) -> Option<(Vec<usize>, f64, f64)> {
        let key = (day, set.to_vec(), start_base, end_base);
        if let Some(hit) = self.day_cache.get(&key).cloned() {
            self.stats.day_cache_hits += 1;
            return hit;
        }
        self.stats.day_route_solves += 1;
        let inst = self.inst;
        if !inst.allows_stops(day, set.len()) {
            self.day_cache.insert(key, None);
            return None;
        }
        let start_time = inst.config.day_start_abs[day - 1];
        let horizon_end = start_time + inst.config.day_budget[day - 1];
        let fees: f64 = set
            .iter()
            .map(|&i| fee_of(&inst.places[i], inst.n_members()))
            .sum();
        let lodging = inst.lodging[end_base];
        let psi = vec![inst.modes[0].fatigue_per_min; inst.members.len()];
        let limits = inst.fatigue_limit.clone();
        let mut enumerator = DayEnumerator {
            inst,
            day,
            end_base,
            horizon_end,
            fees,
            lodging,
            psi,
            limits,
            time_limit_s: self.time_limit_s,
            started: self.started.unwrap_or_else(Instant::now),
            max_perm_nodes: self.max_perm_nodes,
            perm_nodes: 0,
            complete: true,
            best_cost: f64::INFINITY,
            best_seq: None,
            best_travel: 0.0,
            best_money: 0.0,
        };
        enumerator.run(set.to_vec(), start_base, start_time);
        self.stats.perm_nodes += enumerator.perm_nodes;
        if !enumerator.complete {
            self.stats.complete = false;
        }
        let result = enumerator
            .best_seq
            .map(|seq| (seq, enumerator.best_money, enumerator.best_travel));
        self.day_cache.insert(key, result.clone());
        result
    }
}

pub fn exact_solve(
    inst: &Instance,
    time_limit_s: Option<f64>,
    max_perm_nodes: Option<usize>,
) -> ExactResult {
    ExactSolver::new(inst, time_limit_s, max_perm_nodes).solve()
}
