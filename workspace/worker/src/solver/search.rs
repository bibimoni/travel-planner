//! Greedy construction + ALNS. Port of spip/greedy.py, spip/heuristics.py,
//! spip/alns.py (Ropke & Pisinger 2006 template; SPEC_CORE §6).
//! Deterministic under a single integer seed via an internal SplitMix64 PRNG.

use crate::solver::eval::{Eval, Evaluator};
use crate::solver::model::Instance;
use std::collections::HashMap;

// --------------------------------------------------------------------- PRNG

pub struct Rng(u64);

impl Rng {
    pub fn new(seed: u64) -> Self {
        Rng(seed.wrapping_add(0x9E3779B97F4A7C15))
    }
    fn next_u64(&mut self) -> u64 {
        self.0 = self.0.wrapping_add(0x9E3779B97F4A7C15);
        let mut z = self.0;
        z = (z ^ (z >> 30)).wrapping_mul(0xBF58476D1CE4E5B9);
        z = (z ^ (z >> 27)).wrapping_mul(0x94D049BB133111EB);
        z ^ (z >> 31)
    }
    /// [0,1)
    pub fn random(&mut self) -> f64 {
        (self.next_u64() >> 11) as f64 / (1u64 << 53) as f64
    }
    pub fn randrange(&mut self, n: usize) -> usize {
        (self.next_u64() % n.max(1) as u64) as usize
    }
    /// inclusive [lo, hi]
    pub fn randint(&mut self, lo: usize, hi: usize) -> usize {
        lo + self.randrange(hi - lo + 1)
    }
    pub fn shuffle<T>(&mut self, v: &mut Vec<T>) {
        for i in (1..v.len()).rev() {
            let j = self.randrange(i + 1);
            v.swap(i, j);
        }
    }
}

// ----------------------------------------------------------------- Searcher

pub struct Searcher {
    pub ev: Evaluator,
    pub poi_idx: Vec<usize>,
    pub n_days: usize,
    /// per-place fee contribution
    fee_eff: Vec<f64>,
}

impl Searcher {
    pub fn new(inst: &Instance) -> Self {
        Searcher {
            ev: Evaluator::new(inst),
            poi_idx: inst.poi_indices(),
            n_days: inst.config.days,
            fee_eff: inst
                .places
                .iter()
                .map(|p| {
                    p.fee
                        * if p.fee_kind == "per_person" {
                            inst.n_members() as f64
                        } else {
                            1.0
                        }
                })
                .collect(),
        }
    }

    pub fn empty_plan(&self, inst: &Instance) -> (Vec<Vec<usize>>, Vec<usize>) {
        let eb = inst.end_base_fixed.unwrap_or(inst.start_base);
        let mut end_bases = vec![eb; self.n_days];
        // Night pins (Config.night_pins): pinned days always end at the base.
        for (&d, &b) in inst.night_pin_idx.iter() {
            end_bases[d] = b;
        }
        (vec![Vec::new(); self.n_days], end_bases)
    }

    pub fn evaluate(&self, inst: &Instance, routes: &[Vec<usize>], eb: &[usize]) -> Eval {
        self.ev.evaluate(inst, routes, eb, false)
    }

    pub fn evaluate_partial(&self, inst: &Instance, routes: &[Vec<usize>], eb: &[usize]) -> Eval {
        self.ev.evaluate(inst, routes, eb, true)
    }

    /// every feasible insertion of place p: (day, pos, new_routes, eval)
    pub fn insertion_options<'a>(
        &'a self,
        inst: &'a Instance,
        routes: &'a [Vec<usize>],
        eb: &'a [usize],
        p: usize,
    ) -> impl Iterator<Item = (usize, usize, Vec<Vec<usize>>, Eval)> + 'a {
        (0..self.n_days).flat_map(move |d| {
            let seq = &routes[d];
            (0..=seq.len()).filter_map(move |pos| {
                let mut nr: Vec<Vec<usize>> = routes.to_vec();
                nr[d] = [&seq[..pos], &[p], &seq[pos..]].concat();
                let ev = self.evaluate_partial(inst, &nr, eb);
                if ev.feasible {
                    Some((d, pos, nr, ev))
                } else {
                    None
                }
            })
        })
    }

    /// All base place indices of the instance (lodging nodes, kind="base").
    fn base_indices(&self, inst: &Instance) -> Vec<usize> {
        inst.places
            .iter()
            .enumerate()
            .filter(|(_, p)| p.kind == "base")
            .map(|(i, _)| i)
            .collect()
    }

    /// Relocation-chain move (decision: grand-tour transfer days). When a
    /// mandatory POI has no feasible same-day insertion from the pinned base
    /// chain, try instead to move the chain: on each transfer day shift the
    /// end base one hop closer to the target (haversine towards the POI's
    /// nearest base), then insert the POI on the arrival day. The full
    /// evaluator still has the final word on F3/F4/F5/F7.
    pub fn relocate_chain_insert(
        &self,
        inst: &Instance,
        routes: &[Vec<usize>],
        eb: &[usize],
        p: usize,
    ) -> Option<(Vec<Vec<usize>>, Vec<usize>)> {
        let bases = self.base_indices(inst);
        if bases.len() < 2 {
            return None;
        }
        // candidate targets: bases nearest the POI, nearest first
        let mut targets = bases.clone();
        targets.sort_by(|&a, &b| inst.dist_km(a, p).partial_cmp(&inst.dist_km(b, p)).unwrap());
        for &tb in targets.iter().take(8) {
            for d in 0..self.n_days {
                // build an end-base prefix chain day-by-day towards tb
                let mut neb: Vec<usize> = eb.to_vec();
                // night pins hold regardless of relocation: a pinned day
                // always ends at its named base and the shift must keep it.
                for (&pd, &pb) in inst.night_pin_idx.iter() {
                    neb[pd] = pb;
                }
                let mut cur = if d > 0 { neb[d - 1] } else { inst.start_base };
                if cur == tb { /* day already lands at target */ }
                let ok = true;
                for k in 0..d {
                    // hop to the base closest to tb, strictly closer than cur
                    let mut best: Option<usize> = None;
                    let mut best_gap = inst.dist_km(cur, tb);
                    for &b in &bases {
                        if b == cur {
                            continue;
                        }
                        let gap = inst.dist_km(b, tb);
                        if gap < best_gap - 1e-12 {
                            // transfer-day test: pure leg cur -> b inside day k's horizon
                            let start = inst.config.day_start_abs[k];
                            let dur = inst.config.day_budget[k];
                            if inst.travel_min(cur, b, start) <= dur
                                && inst.base_time_min(cur, b) <= dur
                            {
                                best = Some(b);
                                best_gap = gap;
                            }
                        }
                    }
                    match best {
                        Some(b) => {
                            if let Some(&pb) = inst.night_pin_idx.get(&k) {
                                neb[k] = pb;
                                cur = pb;
                            } else {
                                neb[k] = b;
                                cur = b;
                            }
                        }
                        // already at the closest reachable base to tb: stay
                        // put (transfer done, sightseeing days follow) instead
                        // of rejecting the whole chain.
                        None => neb[k] = cur,
                    }
                }
                if !ok {
                    continue;
                }
                if inst.night_pin_idx.contains_key(&d) {
                    // a pinned target day can only land at its pinned base;
                    // relocation only pays when pin == tb.
                    if inst.night_pin_idx[&d] != tb {
                        continue;
                    }
                }
                neb[d] = tb;
                // keep the chain at tb after arrival: unpinned later days
                // inherit tb, otherwise the pinned far day still forces one
                // impossible single-day leg from the old default base.
                for j in (d + 1)..neb.len() {
                    if inst.night_pin_idx.contains_key(&j) {
                        break;
                    }
                    neb[j] = tb;
                }
                // try inserting p into day d under this chain
                for pos in 0..=routes[d].len() {
                    let mut nr: Vec<Vec<usize>> = routes.to_vec();
                    nr[d] = [&routes[d][..pos], &[p], &routes[d][pos..]].concat();
                    let ev = self.ev.evaluate(inst, &nr, &neb, false);
                    if ev.feasible {
                        return Some((nr, neb));
                    }
                }
            }
        }
        None
    }

    pub fn unvisited(&self, routes: &[Vec<usize>]) -> Vec<usize> {
        let seen: std::collections::HashSet<usize> =
            routes.iter().flat_map(|s| s.iter().copied()).collect();
        self.poi_idx
            .iter()
            .copied()
            .filter(|i| !seen.contains(i))
            .collect()
    }

    pub fn visited(&self, routes: &[Vec<usize>]) -> Vec<(usize, usize, usize)> {
        routes
            .iter()
            .enumerate()
            .flat_map(|(d, seq)| seq.iter().enumerate().map(move |(pos, &i)| (d, pos, i)))
            .collect()
    }

    /// insertion ranking: (ΔL1, ΔL1 / (1 + Δcost))
    fn efficiency(&self, inst: &Instance, base: &Eval, ev: &Eval) -> (f64, f64) {
        let d_l1 = ev.l1 - base.l1;
        let dcost = inst.config.cost_weight_money * (ev.money - base.money)
            + inst.config.cost_weight_time * (ev.travel_minutes - base.travel_minutes);
        (d_l1, d_l1 / (1.0 + dcost.max(0.0)))
    }

    pub fn best_insertion(
        &self,
        inst: &Instance,
        routes: &[Vec<usize>],
        eb: &[usize],
        p: usize,
        rng: Option<&mut Rng>,
        _top_jitter: usize,
    ) -> Option<(f64, f64, Vec<Vec<usize>>, Eval, usize, usize)> {
        let base_ev = self.evaluate_partial(inst, routes, eb);
        let mut cands: Vec<(f64, f64, Vec<Vec<usize>>, Eval, usize, usize)> = Vec::new();
        for (d, pos, nr, ev) in self.insertion_options(inst, routes, eb, p) {
            let (d_l1, ratio) = self.efficiency(inst, &base_ev, &ev);
            cands.push((d_l1, ratio, nr, ev, d, pos));
        }
        if cands.is_empty() {
            return None;
        }
        cands.sort_by(|a, b| {
            b.1.partial_cmp(&a.1)
                .unwrap()
                .then(a.4.cmp(&b.4))
                .then(a.5.cmp(&b.5))
        });
        match rng {
            Some(r) if _top_jitter > 1 && cands.len() > 1 => {
                let pick = r.randrange(_top_jitter.min(cands.len()));
                Some(cands.swap_remove(pick))
            }
            _ => Some(cands.swap_remove(0)),
        }
    }

    /// regret-k insertion over efficiency-ranked options (heuristics.py)
    pub fn regret_insertion(
        &self,
        inst: &Instance,
        routes: &[Vec<usize>],
        eb: &[usize],
        candidates: &[usize],
        k: usize,
        mut rng: Option<&mut Rng>,
        top_jitter: usize,
    ) -> Option<(f64, Vec<Vec<usize>>, Eval)> {
        let base_ev = self.evaluate_partial(inst, routes, eb);
        let mut best_choice: Option<((f64, f64, f64), (f64, Vec<Vec<usize>>, Eval))> = None;
        for &i in candidates {
            let mut opts: Vec<(f64, f64, Vec<Vec<usize>>, Eval)> = Vec::new();
            for (_d, _pos, nr, ev) in self.insertion_options(inst, routes, eb, i) {
                let (d_l1, ratio) = self.efficiency(inst, &base_ev, &ev);
                opts.push((d_l1, ratio, nr, ev));
            }
            if opts.is_empty() {
                continue;
            }
            opts.sort_by(|a, b| b.1.partial_cmp(&a.1).unwrap());
            if opts[0].0 <= 1e-12 && !inst.places[i].mandatory {
                continue;
            }
            let mut regret: f64 = (1..k.min(opts.len())).map(|j| opts[0].1 - opts[j].1).sum();
            if opts.len() == 1 {
                regret += 10.0; // only one feasible spot: very urgent
            }
            let chosen = match rng.as_deref_mut() {
                Some(r) if top_jitter > 1 && opts.len() > 1 => {
                    opts.swap_remove(r.randrange(top_jitter.min(opts.len())))
                }
                _ => opts.swap_remove(0),
            };
            let key = (regret, chosen.1, chosen.0);
            if best_choice
                .as_ref()
                .map(|(bk, _)| key > *bk)
                .unwrap_or(true)
            {
                best_choice = Some((key, (chosen.0, chosen.2, chosen.3)));
            }
        }
        best_choice.map(|(_k, (d_l1, routes, ev))| (d_l1, routes, ev))
    }
}

// ------------------------------------------------------------------- greedy

pub fn greedy_solve(inst: &Instance, seed: u64) -> (Vec<Vec<usize>>, Vec<usize>, Eval) {
    greedy_solve_with_jitter(inst, seed, 0)
}

pub fn greedy_solve_with_jitter(
    inst: &Instance,
    seed: u64,
    top_jitter: usize,
) -> (Vec<Vec<usize>>, Vec<usize>, Eval) {
    let mut rng = Rng::new(seed);
    let s = Searcher::new(inst);
    let (mut routes, end_bases) = s.empty_plan(inst);

    // mandatory first
    let mut mandatory: Vec<usize> = s
        .poi_idx
        .iter()
        .copied()
        .filter(|&i| inst.places[i].mandatory)
        .collect();
    mandatory.sort_unstable();
    let mut end_bases = end_bases;
    for i in mandatory {
        match s.best_insertion(inst, &routes, &end_bases, i, None, 0) {
            Some((_d, _r, nr, _ev, _p, _pos)) => routes = nr,
            None => {
                // same-day insert impossible — try relocating the base chain
                // toward the POI (transfer days) before declaring infeasible
                match s.relocate_chain_insert(inst, &routes, &end_bases, i) {
                    Some((nr, neb)) => {
                        routes = nr;
                        end_bases = neb;
                    }
                    None => {
                        let (r2, eb2) = s.empty_plan(inst);
                        let ev = s.evaluate(inst, &r2, &eb2);
                        return (r2, eb2, ev);
                    }
                }
            }
        }
    }

    // regret-2 construction loop
    loop {
        let remaining = s.unvisited(&routes);
        if remaining.is_empty() {
            break;
        }
        match s.regret_insertion(
            inst,
            &routes,
            &end_bases,
            &remaining,
            2,
            Some(&mut rng),
            top_jitter,
        ) {
            None => break,
            Some((d_l1, nr, _ev)) => {
                if d_l1 <= 1e-12 {
                    break; // greedy stays monotone in L1
                }
                routes = nr;
            }
        }
    }
    let ev = s.evaluate(inst, &routes, &end_bases);
    (routes, end_bases, ev)
}

// --------------------------------------------------------------------- ALNS

const SIGMA_BEST: f64 = 33.0;
const SIGMA_BETTER: f64 = 9.0;
const SIGMA_ACCEPTED: f64 = 13.0;

const DESTROY_OPS: [&str; 5] = ["random", "worst", "related", "day", "relocate"];

/// Multi-base relocation (parity with spip/alns.py destroy_relocate): resite
/// one day boundary's end base. Routes untouched; candidates go through the
/// full evaluator. Night-pinned days are excluded from the choice set; the
/// pinned end base never shifts.
fn destroy_relocate(inst: &Instance, end_bases: &[usize], rng: &mut Rng) -> Vec<usize> {
    let mut free: Vec<usize> = (0..end_bases.len())
        .filter(|d| !inst.night_pin_idx.contains_key(d))
        .collect();
    if inst.end_base_fixed.is_some() {
        free.retain(|&d| d != end_bases.len() - 1);
    }
    if free.is_empty() {
        return end_bases.to_vec();
    }
    let d = free[rng.randrange(free.len())];
    let others: Vec<usize> = (0..inst.places.len())
        .filter(|&i| inst.places[i].kind == "base" && end_bases[d] != i)
        .collect();
    let mut nb = end_bases.to_vec();
    nb[d] = others[rng.randrange(others.len())];
    nb
}
const REPAIR_OPS: [&str; 3] = ["greedy", "regret2", "regret3"];

fn remove_entries(routes: &[Vec<usize>], entries: &[(usize, usize, usize)]) -> Vec<Vec<usize>> {
    let mut nr: Vec<Vec<usize>> = routes.to_vec();
    let mut by_day: HashMap<usize, Vec<usize>> = HashMap::new();
    for &(d, pos, _i) in entries {
        by_day.entry(d).or_default().push(pos);
    }
    for (d, mut positions) in by_day {
        positions.sort_unstable_by(|a, b| b.cmp(a));
        for pos in positions {
            nr[d].remove(pos);
        }
    }
    nr
}

fn destroy_random(
    s: &Searcher,
    inst: &Instance,
    routes: &[Vec<usize>],
    rng: &mut Rng,
    q: usize,
) -> (Vec<Vec<usize>>, Vec<usize>) {
    let mut visited = s.visited(routes);
    rng.shuffle(&mut visited);
    let mut picked = Vec::new();
    for e in visited {
        if inst.places[e.2].mandatory {
            continue;
        }
        picked.push(e);
        if picked.len() >= q {
            break;
        }
    }
    let removed: Vec<usize> = picked.iter().map(|e| e.2).collect();
    (remove_entries(routes, &picked), removed)
}

fn destroy_worst(
    s: &Searcher,
    inst: &Instance,
    routes: &[Vec<usize>],
    rng: &mut Rng,
    q: usize,
) -> (Vec<Vec<usize>>, Vec<usize>) {
    let mut scored: Vec<(f64, (usize, usize, usize))> = Vec::new();
    for (d, pos, i) in s.visited(routes) {
        let p = &inst.places[i];
        if p.mandatory {
            continue;
        }
        let seq = &routes[d];
        let tau_mid = inst.config.day_start_abs[d] + inst.config.day_budget[d] / 2.0;
        let prev_idx = if pos > 0 {
            seq[pos - 1]
        } else {
            inst.start_base
        };
        let mut detour = inst.travel_min(prev_idx, i, tau_mid);
        if pos + 1 < seq.len() {
            detour += inst.travel_min(i, seq[pos + 1], tau_mid)
                - inst.travel_min(prev_idx, seq[pos + 1], tau_mid);
        }
        let net = s.ev.gval[i]
            - inst.config.cost_weight_time * detour
            - inst.config.cost_weight_money * s.fee_eff[i];
        scored.push((net + rng.random() * 1e-6, (d, pos, i)));
    }
    scored.sort_by(|a, b| a.0.partial_cmp(&b.0).unwrap());
    let picked: Vec<(usize, usize, usize)> = scored.iter().take(q).map(|&(_c, e)| e).collect();
    let removed: Vec<usize> = picked.iter().map(|e| e.2).collect();
    (remove_entries(routes, &picked), removed)
}

fn destroy_related(
    s: &Searcher,
    inst: &Instance,
    routes: &[Vec<usize>],
    rng: &mut Rng,
    q: usize,
) -> (Vec<Vec<usize>>, Vec<usize>) {
    let visited: Vec<(usize, usize, usize)> = s
        .visited(routes)
        .into_iter()
        .filter(|e| !inst.places[e.2].mandatory)
        .collect();
    if visited.is_empty() {
        return (routes.to_vec(), Vec::new());
    }
    let seed_e = visited[rng.randrange(visited.len())];
    let seed_p = &inst.places[seed_e.2];
    let seed_open = seed_p
        .windows
        .as_ref()
        .and_then(|w| w.get(&(seed_e.0 + 1).to_string()))
        .and_then(|w| w.first())
        .map(|w| w[0])
        .unwrap_or(0.0);
    let mut ranked: Vec<(f64, (usize, usize, usize))> = visited
        .iter()
        .map(|&e| {
            let p = &inst.places[e.2];
            let dist = inst.dist_km(seed_e.2, e.2) + 1e-9;
            let p_open = p
                .windows
                .as_ref()
                .and_then(|w| w.get(&(e.0 + 1).to_string()))
                .and_then(|w| w.first())
                .map(|w| w[0])
                .unwrap_or(0.0);
            let time_diff = (p_open - seed_open).abs() / 1440.0;
            let cat = if p.category == seed_p.category {
                0.0
            } else {
                1.0
            };
            let day_diff = if e.0 == seed_e.0 { 0.0 } else { 1.0 };
            (4.0 * dist + 8.0 * time_diff + 2.0 * cat + 3.0 * day_diff, e)
        })
        .collect();
    ranked.sort_by(|a, b| a.0.partial_cmp(&b.0).unwrap());
    let picked: Vec<(usize, usize, usize)> = ranked.iter().take(q).map(|&(_r, e)| e).collect();
    let removed: Vec<usize> = picked.iter().map(|e| e.2).collect();
    (remove_entries(routes, &picked), removed)
}

fn destroy_day(
    s: &Searcher,
    inst: &Instance,
    routes: &[Vec<usize>],
) -> (Vec<Vec<usize>>, Vec<usize>) {
    let mut per_day: Vec<(f64, usize)> = routes
        .iter()
        .enumerate()
        .filter(|(_, seq)| !seq.is_empty())
        .map(|(d, seq)| (seq.iter().map(|&i| s.ev.gval[i]).sum(), d))
        .collect();
    if per_day.is_empty() {
        return (routes.to_vec(), Vec::new());
    }
    per_day.sort_by(|a, b| a.0.partial_cmp(&b.0).unwrap());
    let d = per_day[0].1;
    let removed: Vec<usize> = routes[d]
        .iter()
        .copied()
        .filter(|&i| !inst.places[i].mandatory)
        .collect();
    let mut nr = routes.to_vec();
    nr[d] = routes[d]
        .iter()
        .copied()
        .filter(|&i| inst.places[i].mandatory)
        .collect();
    (nr, removed)
}

// ------------------------------------------------------------------ repairs

const BIG_N: usize = 200; // same gate as spip/alns.py
const POOL_CAP: usize = 60;

fn fill_pool(s: &Searcher, inst: &Instance, routes: &[Vec<usize>]) -> Vec<usize> {
    let mut extra: Vec<usize> = s
        .unvisited(routes)
        .into_iter()
        .filter(|&i| !inst.places[i].mandatory)
        .collect();
    if s.poi_idx.len() > BIG_N {
        extra.sort_by(|&a, &b| s.ev.gval[b].partial_cmp(&s.ev.gval[a]).unwrap());
        extra.truncate(POOL_CAP);
    }
    extra
}

fn repair_greedy(
    s: &Searcher,
    inst: &Instance,
    routes: &[Vec<usize>],
    eb: &[usize],
    removed: Vec<usize>,
) -> (Vec<Vec<usize>>, Eval) {
    let mut routes = routes.to_vec();
    let mut remaining = removed;
    while !remaining.is_empty() {
        let mut best: Option<(f64, usize, Vec<Vec<usize>>, Eval, f64)> = None;
        for &i in &remaining {
            if let Some(hit) = s.best_insertion(inst, &routes, eb, i, None, 0) {
                if best
                    .as_ref()
                    .map(|b| (hit.1, hit.0) > (b.0, b.4))
                    .unwrap_or(true)
                {
                    best = Some((hit.1, i, hit.2, hit.3, hit.0));
                }
            }
        }
        match best {
            None => break,
            Some((_ratio, i, nr, _ev, _d)) => {
                routes = nr;
                remaining.retain(|&x| x != i);
            }
        }
    }
    for _fill in 0..3 {
        let mut best2: Option<(f64, usize, Vec<Vec<usize>>, Eval, f64)> = None;
        for i in fill_pool(s, inst, &routes) {
            if let Some(hit) = s.best_insertion(inst, &routes, eb, i, None, 0) {
                if hit.0 > 1e-12
                    && best2
                        .as_ref()
                        .map(|b| (hit.1, hit.0) > (b.0, b.4))
                        .unwrap_or(true)
                {
                    best2 = Some((hit.1, i, hit.2, hit.3, hit.0));
                }
            }
        }
        match best2 {
            None => break,
            Some((_r, i, nr, _ev, _d)) => {
                let _ = i;
                routes = nr;
            }
        }
    }
    let ev = s.evaluate_partial(inst, &routes, eb);
    (routes, ev)
}

fn repair_regret(
    s: &Searcher,
    inst: &Instance,
    routes: &[Vec<usize>],
    eb: &[usize],
    removed: Vec<usize>,
    k: usize,
) -> (Vec<Vec<usize>>, Eval) {
    let mut routes = routes.to_vec();
    let mut remaining = removed;
    loop {
        let mut pool = remaining.clone();
        for i in fill_pool(s, inst, &routes) {
            if !pool.contains(&i) {
                pool.push(i);
            }
        }
        match s.regret_insertion(inst, &routes, eb, &pool, k, None, 0) {
            None => break,
            Some((_d, nr, _ev)) => {
                routes = nr;
                let now: std::collections::HashSet<usize> =
                    routes.iter().flat_map(|r| r.iter().copied()).collect();
                remaining.retain(|i| !now.contains(i));
                if remaining.is_empty() {
                    break;
                }
            }
        }
    }
    let ev = s.evaluate_partial(inst, &routes, eb);
    (routes, ev)
}

// ------------------------------------------------------------------ main loop

fn roulette(weights: &[f64; 5], rng: &mut Rng) -> usize {
    let total: f64 = weights.iter().sum();
    let (ws, total) = if total <= 0.0 {
        ([1.0; 5], 5.0)
    } else {
        (*weights, total)
    };
    let r = rng.random() * total;
    let mut acc = 0.0;
    for (i, w) in ws.iter().enumerate() {
        acc += w;
        if r <= acc {
            return i;
        }
    }
    ws.len() - 1
}

fn roulette3(weights: &[f64; 3], rng: &mut Rng) -> usize {
    let total: f64 = weights.iter().sum();
    let r = rng.random() * if total > 0.0 { total } else { 3.0 };
    let mut acc = 0.0;
    for (i, w) in weights.iter().enumerate() {
        acc += if total > 0.0 { *w } else { 1.0 };
        if r <= acc {
            return i;
        }
    }
    2
}

pub fn alns_solve(
    inst: &Instance,
    seed: u64,
    max_iter: Option<usize>,
    time_limit_s: Option<f64>,
    progress: bool,
) -> (Vec<Vec<usize>>, Vec<usize>, Eval, bool) {
    alns_solve_with_jitter(inst, seed, max_iter, time_limit_s, progress, 0)
}

pub fn alns_solve_with_jitter(
    inst: &Instance,
    seed: u64,
    max_iter: Option<usize>,
    time_limit_s: Option<f64>,
    progress: bool,
    initial_jitter: usize,
) -> (Vec<Vec<usize>>, Vec<usize>, Eval, bool) {
    let mut rng = Rng::new(seed);
    let s = Searcher::new(inst);
    let n = s.poi_idx.len().max(1);
    let d = inst.config.days;
    let max_iter = max_iter.unwrap_or_else(|| (2000usize).min((1500usize).max(40 * n * d)));

    let (routes0, end_bases, _) = greedy_solve_with_jitter(inst, seed, initial_jitter);
    let cur_ev = s.evaluate_partial(inst, &routes0, &end_bases);
    let mut cur_aug = cur_ev.score;
    let mut cur_routes = routes0.clone();
    let mut best_routes = routes0;
    let mut best_ev = cur_ev.clone();
    let mut cur_bases = end_bases.clone();
    let mut best_bases = end_bases.clone();

    let n_bases = inst.places.iter().filter(|p| p.kind == "base").count();
    // relocate is the 5th destroy op and joins the default inventory ONLY when
    // the instance has >1 base and no pinned end (parity with spip/alns.py);
    // single/pinned-base runs keep the identical RNG stream so every committed
    // experiment number is preserved.
    let relocate_on = n_bases > 1 && inst.end_base_fixed.is_none();

    let mut w_d = [1.0f64; 5];
    let mut w_r = [1.0f64; 3];
    let mut seg_score_d = [0.0f64; 5];
    let mut seg_score_r = [0.0f64; 3];
    let mut seg_used_d = [0usize; 5];
    let mut seg_used_r = [0usize; 3];

    let delta0 = (cur_ev.score.abs() * 0.05).max(1e-6);
    let mut t = delta0 / std::f64::consts::LN_2;
    let cooling = (1e-3f64).powf(1.0 / max_iter as f64);
    let t_start = std::time::Instant::now();
    let pstep = (max_iter / 100).max(1);
    let mut timed_out = false;

    for it in 0..max_iter {
        if let Some(limit) = time_limit_s {
            if t_start.elapsed().as_secs_f64() > limit {
                timed_out = true;
                break;
            }
        }
        let dop = roulette(&w_d, &mut rng);
        let rop = roulette3(&w_r, &mut rng);
        seg_used_d[dop] += 1;
        seg_used_r[rop] += 1;

        let total_visits: usize = cur_routes.iter().map(|r| r.len()).sum();
        let qmax = (0.35 * total_visits.max(1) as f64) as usize;
        let q = rng.randint(1, qmax.max(1));

        let dop_name = DESTROY_OPS[dop];
        let mut cand_bases = cur_bases.clone();
        let (cand_routes, removed) = match dop_name {
            "random" => destroy_random(&s, inst, &cur_routes, &mut rng, q),
            "worst" => destroy_worst(&s, inst, &cur_routes, &mut rng, q),
            "related" => destroy_related(&s, inst, &cur_routes, &mut rng, q),
            "relocate" if relocate_on => {
                cand_bases = destroy_relocate(inst, &cur_bases, &mut rng);
                (cur_routes.clone(), Vec::new())
            }
            _ => destroy_day(&s, inst, &cur_routes),
        };
        let (cand_routes, cand_ev) = match REPAIR_OPS[rop] {
            "greedy" => repair_greedy(&s, inst, &cand_routes, &cand_bases, removed),
            "regret2" => repair_regret(&s, inst, &cand_routes, &cand_bases, removed, 2),
            _ => repair_regret(&s, inst, &cand_routes, &cand_bases, removed, 3),
        };

        let cand_aug = cand_ev.score;
        let mut reward = 0.0;
        if cand_ev.feasible {
            if cand_ev.better_than(&best_ev) {
                best_routes = cand_routes.clone();
                best_bases = cand_bases.clone();
                best_ev = cand_ev.clone();
                reward = SIGMA_BEST;
            }
            if cand_aug > cur_aug + 1e-9 {
                cur_routes = cand_routes;
                cur_bases = cand_bases.clone();
                cur_aug = cand_aug;
                if reward == 0.0 {
                    reward = SIGMA_BETTER;
                }
            } else if rng.random() < ((cand_aug - cur_aug) / t).exp() {
                cur_routes = cand_routes;
                cur_bases = cand_bases.clone();
                cur_aug = cand_aug;
                reward = SIGMA_ACCEPTED;
            }
        }

        if progress && (it + 1) % pstep == 0 {
            eprintln!("PROGRESS {}/{}", it + 1, max_iter);
        }
        seg_score_d[dop] += reward;
        seg_score_r[rop] += reward;
        if (it + 1) % 100 == 0 {
            for op in 0..5 {
                if seg_used_d[op] > 0 {
                    w_d[op] = w_d[op] * 0.9 + 0.1 * seg_score_d[op] / seg_used_d[op] as f64;
                }
                seg_score_d[op] = 0.0;
                seg_used_d[op] = 0;
            }
            for op in 0..3 {
                if seg_used_r[op] > 0 {
                    w_r[op] = w_r[op] * 0.9 + 0.1 * seg_score_r[op] / seg_used_r[op] as f64;
                }
                seg_score_r[op] = 0.0;
                seg_used_r[op] = 0;
            }
        }
        t *= cooling;
    }

    // strict final evaluation (mandatory coverage + night pins enforced)
    let final_ev = s.evaluate(inst, &best_routes, &best_bases);
    (best_routes, best_bases, final_ev, timed_out)
}
