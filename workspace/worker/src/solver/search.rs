//! Greedy construction + ALNS. Port of spip/greedy.py, spip/heuristics.py,
//! spip/alns.py (Ropke & Pisinger 2006 template; SPEC_CORE §6).
//! Deterministic under a single integer seed via an internal SplitMix64 PRNG.

use crate::diversity;
use crate::solver::eval::{Eval, Evaluator};
use crate::solver::model::{Instance, REST_PENALIZED};
use std::collections::{BTreeSet, HashMap, HashSet, VecDeque};
use std::time::{Duration, Instant};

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
    pub fn shuffle<T>(&mut self, v: &mut [T]) {
        for i in (1..v.len()).rev() {
            let j = self.randrange(i + 1);
            v.swap(i, j);
        }
    }
}

// ----------------------------------------------------------------- Searcher

type InsertionCandidate = (f64, f64, Vec<Vec<usize>>, Eval, usize, usize);
type RegretOption = (f64, f64, Vec<Vec<usize>>, Eval);
type RegretHit = (f64, Vec<Vec<usize>>, Eval);
type RegretChoice = ((f64, f64, f64), RegretHit);
type RepairCandidate = (f64, usize, Vec<Vec<usize>>, Eval, f64);

/// Places one plan visits, as indices into `Instance::places`.
pub type PlaceSet = HashSet<usize>;

fn route_places(routes: &[Vec<usize>]) -> PlaceSet {
    routes.iter().flatten().copied().collect()
}

pub struct Searcher {
    pub ev: Evaluator,
    pub poi_idx: Vec<usize>,
    pub n_days: usize,
    /// per-place fee contribution
    fee_eff: Vec<f64>,
    /// plans an insertion must not grow into (F9); empty means no restriction
    kept: Vec<PlaceSet>,
    min_diversity: f64,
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
                .map(|p| match p.fee_kind.as_str() {
                    "per_person" => p.fee * inst.n_members() as f64,
                    "per_minute" => p.fee * p.duration,
                    _ => p.fee,
                })
                .collect(),
            kept: Vec::new(),
            min_diversity: 0.0,
        }
    }

    fn away_from(inst: &Instance, kept: &[PlaceSet], min_diversity: f64) -> Self {
        Searcher {
            kept: kept.to_vec(),
            min_diversity,
            ..Searcher::new(inst)
        }
    }

    /// Only a place of a kept plan can bring the routes closer to that plan.
    fn stays_different(&self, routes: &[Vec<usize>], p: usize) -> bool {
        self.kept
            .iter()
            .filter(|kept| kept.contains(&p))
            .all(|kept| {
                let mut places = route_places(routes);
                places.insert(p);
                diversity::different(&places, kept, self.min_diversity)
            })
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
        let days = if self.stays_different(routes, p) {
            self.n_days
        } else {
            0
        };
        (0..days).flat_map(move |d| {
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
                for (k, slot) in neb.iter_mut().enumerate().take(d) {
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
                                *slot = pb;
                                cur = pb;
                            } else {
                                *slot = b;
                                cur = b;
                            }
                        }
                        // already at the closest reachable base to tb: stay
                        // put (transfer done, sightseeing days follow) instead
                        // of rejecting the whole chain.
                        None => *slot = cur,
                    }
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
                for (j, slot) in neb.iter_mut().enumerate().skip(d + 1) {
                    if inst.night_pin_idx.contains_key(&j) {
                        break;
                    }
                    *slot = tb;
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
    ) -> Option<InsertionCandidate> {
        let base_ev = self.evaluate_partial(inst, routes, eb);
        let mut cands: Vec<InsertionCandidate> = Vec::new();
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
        jitter: Option<(&mut Rng, usize)>,
    ) -> Option<RegretHit> {
        let (mut rng, top_jitter) = match jitter {
            Some((r, j)) => (Some(r), j),
            None => (None, 0),
        };
        let base_ev = self.evaluate_partial(inst, routes, eb);
        let mut best_choice: Option<RegretChoice> = None;
        for &i in candidates {
            let mut opts: Vec<RegretOption> = Vec::new();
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

pub fn greedy_solve(
    inst: &Instance,
    seed: u64,
    mandatory_max_nodes: usize,
) -> (Vec<Vec<usize>>, Vec<usize>, Eval) {
    let (routes, bases, eval, _) =
        greedy_solve_inner(inst, seed, 0, mandatory_max_nodes, None, None);
    (routes, bases, eval)
}

/// Complete greedy construction; only the mandatory retry is bounded by `retry_deadline`.
pub fn greedy_solve_with_jitter(
    inst: &Instance,
    seed: u64,
    top_jitter: usize,
    mandatory_max_nodes: usize,
    retry_deadline: Option<Instant>,
) -> (Vec<Vec<usize>>, Vec<usize>, Eval) {
    let (routes, bases, eval, _) = greedy_solve_inner(
        inst,
        seed,
        top_jitter,
        mandatory_max_nodes,
        None,
        retry_deadline,
    );
    (routes, bases, eval)
}

/// Diagnosis variant: the whole construction may be cut by `deadline`.
pub fn greedy_solve_bounded(
    inst: &Instance,
    seed: u64,
    top_jitter: usize,
    mandatory_max_nodes: usize,
    deadline: Instant,
) -> (Vec<Vec<usize>>, Vec<usize>, Eval, bool) {
    greedy_solve_inner(
        inst,
        seed,
        top_jitter,
        mandatory_max_nodes,
        Some(deadline),
        Some(deadline),
    )
}

fn greedy_timed_out(deadline: Option<Instant>) -> bool {
    deadline.is_some_and(|d| Instant::now() >= d)
}

struct RetryCtx<'a> {
    rng: &'a mut Rng,
    deadline: Option<Instant>,
}

fn insert_mandatory_retry(
    s: &Searcher,
    inst: &Instance,
    mandatory: &[usize],
    routes: Vec<Vec<usize>>,
    end_bases: Vec<usize>,
    budget: &mut usize,
    ctx: &mut RetryCtx<'_>,
) -> Option<(Vec<Vec<usize>>, Vec<usize>)> {
    let deadline = ctx.deadline;
    if mandatory.is_empty() {
        return Some((routes, end_bases));
    }
    if *budget == 0 || greedy_timed_out(deadline) {
        return None;
    }
    for (idx, &place) in mandatory.iter().enumerate() {
        if *budget == 0 || greedy_timed_out(deadline) {
            break;
        }
        let mut options: Vec<(f64, Vec<Vec<usize>>, Vec<usize>)> = Vec::new();
        for (_d, _pos, nr, ev) in s.insertion_options(inst, &routes, &end_bases, place) {
            *budget = budget.saturating_sub(1);
            options.push((ev.l1, nr, end_bases.clone()));
            if *budget == 0 || greedy_timed_out(deadline) {
                break;
            }
        }
        if options.is_empty()
            && !greedy_timed_out(deadline)
            && let Some((nr, neb)) = s.relocate_chain_insert(inst, &routes, &end_bases, place)
        {
            *budget = budget.saturating_sub(1);
            options.push((RELOCATE_RETRY_SCORE, nr, neb));
        }
        options.sort_by(|a, b| b.0.partial_cmp(&a.0).unwrap_or(std::cmp::Ordering::Equal));
        let mut rests: Vec<usize> = mandatory
            .iter()
            .enumerate()
            .filter(|&(k, _)| k != idx)
            .map(|(_, &p)| p)
            .collect();
        ctx.rng.shuffle(&mut rests);
        for (_score, nr, neb) in options {
            if greedy_timed_out(deadline) {
                return None;
            }
            if let Some(found) = insert_mandatory_retry(s, inst, &rests, nr, neb, budget, ctx) {
                return Some(found);
            }
        }
    }
    None
}

fn greedy_solve_inner(
    inst: &Instance,
    seed: u64,
    top_jitter: usize,
    mandatory_max_nodes: usize,
    cut_deadline: Option<Instant>,
    retry_deadline: Option<Instant>,
) -> (Vec<Vec<usize>>, Vec<usize>, Eval, bool) {
    let mut rng = Rng::new(seed);
    let s = Searcher::new(inst);
    let (mut routes, end_bases) = s.empty_plan(inst);

    let mut mandatory: Vec<usize> = s
        .poi_idx
        .iter()
        .copied()
        .filter(|&i| inst.places[i].mandatory)
        .collect();
    mandatory.sort_unstable();
    let mut end_bases = end_bases;
    let mut failed = false;
    for &i in &mandatory {
        if greedy_timed_out(cut_deadline) {
            let ev = s.evaluate(inst, &routes, &end_bases);
            return (routes, end_bases, ev, true);
        }
        match s.best_insertion(inst, &routes, &end_bases, i, None, 0) {
            Some((_d, _r, nr, _ev, _p, _pos)) => routes = nr,
            None => match s.relocate_chain_insert(inst, &routes, &end_bases, i) {
                Some((nr, neb)) => {
                    routes = nr;
                    end_bases = neb;
                }
                None => {
                    failed = true;
                    break;
                }
            },
        }
    }
    if failed {
        let (r2, eb2) = s.empty_plan(inst);
        let mut budget = mandatory_max_nodes;
        let mut order = mandatory.clone();
        rng.shuffle(&mut order);
        let mut ctx = RetryCtx {
            rng: &mut rng,
            deadline: retry_deadline,
        };
        match insert_mandatory_retry(
            &s,
            inst,
            &order,
            r2.clone(),
            eb2.clone(),
            &mut budget,
            &mut ctx,
        ) {
            Some((nr, neb)) => {
                routes = nr;
                end_bases = neb;
            }
            None => {
                let ev = s.evaluate(inst, &r2, &eb2);
                return (r2, eb2, ev, greedy_timed_out(cut_deadline));
            }
        }
    }

    let (routes, timed_out) = fill_profitable(
        &s,
        inst,
        routes,
        &end_bases,
        Some((&mut rng, top_jitter)),
        cut_deadline,
    );
    let ev = s.evaluate(inst, &routes, &end_bases);
    // μ is the weakest day with stops, so one place never starts an empty day although a filled
    // day may be worth more: build again counting empty days, and keep what the real L1 prefers.
    if inst.config.mu_day_mode != REST_PENALIZED && routes.iter().any(Vec::is_empty) {
        let mut spread = inst.clone();
        spread.config.mu_day_mode = REST_PENALIZED.into();
        let (other, other_bases, _, cut) = greedy_solve_inner(
            &spread,
            seed,
            top_jitter,
            mandatory_max_nodes,
            cut_deadline,
            retry_deadline,
        );
        let other_ev = s.evaluate(inst, &other, &other_bases);
        if other_ev.better_than(&ev) {
            return (other, other_bases, other_ev, cut);
        }
    }
    (routes, end_bases, ev, timed_out)
}

/// Adds optional stops by regret until none raises L1; true when the deadline cut it.
fn fill_profitable(
    s: &Searcher,
    inst: &Instance,
    mut routes: Vec<Vec<usize>>,
    end_bases: &[usize],
    mut jitter: Option<(&mut Rng, usize)>,
    deadline: Option<Instant>,
) -> (Vec<Vec<usize>>, bool) {
    loop {
        if greedy_timed_out(deadline) {
            return (routes, true);
        }
        let remaining = s.unvisited(&routes);
        let jitter = jitter.as_mut().map(|(rng, top)| (&mut **rng, *top));
        match s.regret_insertion(inst, &routes, end_bases, &remaining, 2, jitter) {
            Some((d_l1, nr, _ev)) if d_l1 > 1e-12 => routes = nr,
            _ => return (routes, false),
        }
    }
}

/// The best plan found that F9 calls different from every kept plan, or `None`.
///
/// Repair re-adds every profitable stop, so on a small trip ALNS keeps returning to the kept
/// places. This walks the other way: from the required places alone it adds places a kept
/// plan lacks until the set is different from all of them, then fills up without growing
/// back into one. Every different plan contains such a set, so none is missed as long as
/// leaving out a stop that is not a rest keeps a plan feasible and no limit cuts the walk.
pub fn find_different(
    inst: &Instance,
    kept: &[PlaceSet],
    min_diversity: f64,
    seed: u64,
    mandatory_max_nodes: usize,
    deadline: Instant,
) -> Option<Eval> {
    let s = Searcher::new(inst);
    let away = Searcher::away_from(inst, kept, min_diversity);
    let mut rng = Rng::new(seed);
    let required: BTreeSet<usize> = s
        .poi_idx
        .iter()
        .copied()
        .filter(|&i| inst.places[i].mandatory)
        .collect();
    let mut by_value = s.poi_idx.clone();
    by_value.sort_by(|&a, &b| s.ev.gval[a].total_cmp(&s.ev.gval[b]));
    let mut seen = HashSet::from([required.clone()]);
    let mut queue = VecDeque::from([required]);
    let mut best: Option<Eval> = None;
    while let Some(forced) = queue.pop_back() {
        if Instant::now() >= deadline {
            break;
        }
        let order: Vec<usize> = forced.iter().copied().collect();
        let (routes, bases) = s.empty_plan(inst);
        let mut ctx = RetryCtx {
            rng: &mut rng,
            deadline: Some(deadline),
        };
        let mut budget = mandatory_max_nodes;
        let Some((routes, bases)) =
            insert_mandatory_retry(&s, inst, &order, routes, bases, &mut budget, &mut ctx)
        else {
            // It may still fit after a rest stop; tried last, because most sets never fit.
            for &p in s.poi_idx.iter().filter(|&&p| inst.places[p].recovers) {
                let mut rested = forced.clone();
                if rested.insert(p) && seen.insert(rested.clone()) {
                    queue.push_front(rested);
                }
            }
            continue;
        };
        let places: PlaceSet = forced.iter().copied().collect();
        if let Some(close) = kept
            .iter()
            .find(|kept| !diversity::different(&places, kept, min_diversity))
        {
            // Pushed by rising value, so the most valuable place is tried first.
            for &p in &by_value {
                if close.contains(&p) || forced.contains(&p) {
                    continue;
                }
                let mut next = forced.clone();
                next.insert(p);
                if seen.insert(next.clone()) {
                    queue.push_back(next);
                }
            }
            continue;
        }
        let (routes, _) = fill_profitable(&away, inst, routes, &bases, None, Some(deadline));
        let eval = away.evaluate(inst, &routes, &bases);
        if eval.feasible && best.as_ref().is_none_or(|b| eval.better_than(b)) {
            best = Some(eval);
        }
    }
    best
}

// --------------------------------------------------------------------- ALNS

// Relocation is a feasibility retry; it ranks after every real insertion option.
const RELOCATE_RETRY_SCORE: f64 = f64::NEG_INFINITY;

const SIGMA_BEST: f64 = 33.0;
const SIGMA_BETTER: f64 = 9.0;
const SIGMA_ACCEPTED: f64 = 13.0;

const BASE_DESTROY_OPS: [&str; 4] = ["random", "worst", "related", "day"];

fn active_destroy_ops(inst: &Instance) -> Vec<&'static str> {
    let mut ops = BASE_DESTROY_OPS.to_vec();
    let n_bases = inst.places.iter().filter(|p| p.kind == "base").count();
    if n_bases > 1 && (inst.end_base_fixed.is_none() || !inst.night_pin_idx.is_empty()) {
        ops.push("relocate");
    }
    ops
}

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
    end_bases: &[usize],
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
        let day_start_base = if d == 0 {
            inst.start_base
        } else {
            end_bases[d - 1]
        };
        let prev_idx = if pos > 0 {
            seq[pos - 1]
        } else {
            day_start_base
        };
        let next_idx = if pos + 1 < seq.len() {
            seq[pos + 1]
        } else {
            end_bases[d]
        };
        let detour = inst.travel_min(prev_idx, i, tau_mid) + inst.travel_min(i, next_idx, tau_mid)
            - inst.travel_min(prev_idx, next_idx, tau_mid);
        // No road between its neighbours: the day needs this stop, so it goes last.
        let detour = if detour.is_nan() {
            f64::NEG_INFINITY
        } else {
            detour
        };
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

fn acceptance_reward(new_best: bool, improves_cur: bool, accepted_worse: bool) -> f64 {
    if new_best {
        SIGMA_BEST
    } else if improves_cur {
        SIGMA_BETTER
    } else if accepted_worse {
        SIGMA_ACCEPTED
    } else {
        0.0
    }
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
        let mut best: Option<RepairCandidate> = None;
        for &i in &remaining {
            if let Some(hit) = s.best_insertion(inst, &routes, eb, i, None, 0)
                && best
                    .as_ref()
                    .map(|b| (hit.1, hit.0) > (b.0, b.4))
                    .unwrap_or(true)
            {
                best = Some((hit.1, i, hit.2, hit.3, hit.0));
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
        let mut best2: Option<RepairCandidate> = None;
        for i in fill_pool(s, inst, &routes) {
            if let Some(hit) = s.best_insertion(inst, &routes, eb, i, None, 0)
                && hit.0 > 1e-12
                && best2
                    .as_ref()
                    .map(|b| (hit.1, hit.0) > (b.0, b.4))
                    .unwrap_or(true)
            {
                best2 = Some((hit.1, i, hit.2, hit.3, hit.0));
            }
        }
        match best2 {
            None => break,
            Some((_r, _i, nr, _ev, _d)) => {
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
        match s.regret_insertion(inst, &routes, eb, &pool, k, None) {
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

fn roulette(weights: &[f64], rng: &mut Rng) -> usize {
    let total: f64 = weights.iter().sum();
    let fallback = total <= 0.0;
    let r = rng.random()
        * if fallback {
            weights.len() as f64
        } else {
            total
        };
    let mut acc = 0.0;
    for (i, w) in weights.iter().enumerate() {
        acc += if fallback { 1.0 } else { *w };
        if r <= acc {
            return i;
        }
    }
    weights.len() - 1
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

pub struct AlnsResult {
    /// Returned solution: the best plan diverse from `kept` when any were given and one
    /// exists, otherwise the overall best (unchanged when nothing is kept).
    pub eval: Eval,
    /// Overall best when it differs from the returned diverse plan.
    pub overall_eval: Option<Eval>,
    pub iterations: usize,
}

fn is_different(routes: &[Vec<usize>], kept: &[PlaceSet], min_diversity: f64) -> bool {
    let places = route_places(routes);
    kept.iter()
        .all(|kept| diversity::different(&places, kept, min_diversity))
}

#[derive(Clone, Copy)]
pub struct AlnsParams<'a> {
    pub seed: u64,
    pub max_iter: usize,
    pub time_limit_s: Option<f64>,
    /// Ends the search earlier when its best plan still lacks a required stop or has a day without stops.
    pub empty_day_time_limit_s: Option<f64>,
    pub progress: bool,
    pub initial_jitter: usize,
    pub mandatory_max_nodes: usize,
    pub kept: &'a [PlaceSet],
    pub min_diversity: f64,
}

pub fn alns_solve_with_jitter(inst: &Instance, params: &AlnsParams<'_>) -> AlnsResult {
    let AlnsParams {
        seed,
        max_iter,
        time_limit_s,
        empty_day_time_limit_s,
        progress,
        initial_jitter,
        mandatory_max_nodes,
        kept,
        min_diversity,
    } = *params;
    let mut rng = Rng::new(seed);
    let s = Searcher::new(inst);
    let t_start = Instant::now();
    let retry_deadline =
        time_limit_s.map(|limit| t_start + Duration::from_secs_f64(limit.max(0.0)));

    // ALNS's first construction must respect the attempt clock too, so a no-plan
    // attempt cannot eat the diagnosis reserve.
    let construction_deadline = empty_day_time_limit_s
        .map(|limit| t_start + Duration::from_secs_f64(limit))
        .into_iter()
        .chain(retry_deadline)
        .min();
    let (routes0, end_bases, _, _) = greedy_solve_inner(
        inst,
        seed,
        initial_jitter,
        mandatory_max_nodes,
        construction_deadline,
        construction_deadline,
    );
    let required: Vec<usize> = (0..inst.places.len())
        .filter(|&place| inst.places[place].mandatory)
        .collect();
    let unfinished = |routes: &[Vec<usize>]| {
        routes.iter().any(Vec::is_empty)
            || required
                .iter()
                .any(|place| !routes.iter().any(|route| route.contains(place)))
    };
    let cur_ev = s.evaluate_partial(inst, &routes0, &end_bases);
    let mut cur_aug = cur_ev.score;
    let mut cur_routes = routes0.clone();
    let mut best_routes = routes0;
    let mut best_ev = cur_ev.clone();
    let mut cur_bases = end_bases.clone();
    let mut best_bases = end_bases.clone();
    let track_diverse = !kept.is_empty();
    let mut diverse_best: Option<(Vec<Vec<usize>>, Vec<usize>, Eval)> = None;
    if track_diverse && cur_ev.feasible && is_different(&cur_routes, kept, min_diversity) {
        diverse_best = Some((cur_routes.clone(), cur_bases.clone(), cur_ev.clone()));
    }

    let destroy_ops = active_destroy_ops(inst);
    let n_destroy = destroy_ops.len();
    let mut w_d = vec![1.0f64; n_destroy];
    let mut w_r = [1.0f64; 3];
    let mut seg_score_d = vec![0.0f64; n_destroy];
    let mut seg_score_r = [0.0f64; 3];
    let mut seg_used_d = vec![0usize; n_destroy];
    let mut seg_used_r = [0usize; 3];

    let delta0 = (cur_ev.score.abs() * 0.05).max(1e-6);
    let mut t = delta0 / std::f64::consts::LN_2;
    let cooling = (1e-3f64).powf(1.0 / max_iter as f64);
    let pstep = (max_iter / 100).max(1);
    let mut iterations_done = 0;

    for it in 0..max_iter {
        if let Some(limit) = time_limit_s
            && t_start.elapsed().as_secs_f64() > limit
        {
            break;
        }
        if let Some(limit) = empty_day_time_limit_s
            && t_start.elapsed().as_secs_f64() > limit
            && unfinished(&best_routes)
        {
            break;
        }
        iterations_done = it + 1;
        let dop = roulette(&w_d, &mut rng);
        let rop = roulette3(&w_r, &mut rng);
        seg_used_d[dop] += 1;
        seg_used_r[rop] += 1;

        let total_visits: usize = cur_routes.iter().map(|r| r.len()).sum();
        let qmax = (0.35 * total_visits.max(1) as f64) as usize;
        let q = rng.randint(1, qmax.max(1));

        let dop_name = destroy_ops[dop];
        let mut cand_bases = cur_bases.clone();
        let (cand_routes, removed) = match dop_name {
            "random" => destroy_random(&s, inst, &cur_routes, &mut rng, q),
            "worst" => destroy_worst(&s, inst, &cur_routes, &cur_bases, &mut rng, q),
            "related" => destroy_related(&s, inst, &cur_routes, &mut rng, q),
            "relocate" => {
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
            let new_best = cand_ev.better_than(&best_ev);
            let improves_cur = cand_aug > cur_aug + 1e-9;
            if new_best {
                best_routes = cand_routes.clone();
                best_bases = cand_bases.clone();
                best_ev = cand_ev.clone();
            }
            if track_diverse
                && diverse_best
                    .as_ref()
                    .is_none_or(|(_, _, ev)| cand_ev.better_than(ev))
                && is_different(&cand_routes, kept, min_diversity)
            {
                diverse_best = Some((cand_routes.clone(), cand_bases.clone(), cand_ev.clone()));
            }
            let mut accepted_worse = false;
            if improves_cur {
                cur_routes = cand_routes;
                cur_bases = cand_bases.clone();
                cur_aug = cand_aug;
            } else if rng.random() < ((cand_aug - cur_aug) / t).exp() {
                cur_routes = cand_routes;
                cur_bases = cand_bases.clone();
                cur_aug = cand_aug;
                accepted_worse = true;
            }
            reward = acceptance_reward(new_best, improves_cur, accepted_worse);
        }

        if progress && (it + 1) % pstep == 0 {
            eprintln!("PROGRESS {}/{}", it + 1, max_iter);
        }
        seg_score_d[dop] += reward;
        seg_score_r[rop] += reward;
        if (it + 1) % 100 == 0 {
            for op in 0..n_destroy {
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
    let mut selected: Option<(Vec<Vec<usize>>, Vec<usize>, Eval)> = None;
    if let Some((diverse_routes, diverse_bases, _)) = diverse_best {
        let ev = s.evaluate(inst, &diverse_routes, &diverse_bases);
        if ev.feasible {
            selected = Some((diverse_routes, diverse_bases, ev));
        }
    }
    if let Some((diverse_routes, diverse_bases, diverse_ev)) = selected {
        let differs = best_routes != diverse_routes || best_bases != diverse_bases;
        let overall_eval = if differs {
            let ev = s.evaluate(inst, &best_routes, &best_bases);
            ev.feasible.then_some(ev)
        } else {
            None
        };
        return AlnsResult {
            eval: diverse_ev,
            overall_eval,
            iterations: iterations_done,
        };
    }
    let final_ev = s.evaluate(inst, &best_routes, &best_bases);
    AlnsResult {
        eval: final_ev,
        overall_eval: None,
        iterations: iterations_done,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    fn linear_instance(
        places: Vec<serde_json::Value>,
        days: usize,
        bases: Vec<serde_json::Value>,
        start_base: &str,
    ) -> Instance {
        let mut all = bases;
        all.extend(places);
        let day_start_abs: Vec<f64> = (0..days).map(|d| 480.0 + 1440.0 * d as f64).collect();
        let day_budget = vec![4000.0; days];
        let raw = json!({
            "id": "worst-test",
            "config": {
                "days": days, "day_start_abs": day_start_abs, "day_budget": day_budget,
                "money_budget": 100000.0, "lambda_day": 0.5, "lambda_member": 1.0,
                "cost_weight_money": 0.002, "cost_weight_time": 0.001, "travel_mode": "walk",
            },
            "party": {"members": [{"id": "h1", "weight": 1.0}], "normalizers": {"h1": 1.0}},
            "travel": {"modes": {"walk": {"speed_kmh": 4.5, "cost_per_km": 0.0, "cost_kind": "flat", "fatigue_per_min": 0.0}},
                       "buckets": [[0.0, 1440.0, 1.0]]},
            "places": all,
            "start_base": start_base,
            "end_base_fixed": null,
            "lodging_cost": {},
        });
        Instance::load_json(&serde_json::to_string(&raw).unwrap()).unwrap()
    }

    fn base(id: &str, lat: f64) -> serde_json::Value {
        json!({"id": id, "name": id, "kind": "base", "lat": lat, "lon": 0.0, "duration": 0.0,
               "fee": 0.0, "fee_kind": "flat", "values": {"h1": 0.0}})
    }

    fn poi(id: &str, lat: f64, value: f64) -> serde_json::Value {
        json!({"id": id, "name": id, "kind": "poi", "lat": lat, "lon": 0.0, "duration": 0.0,
               "fee": 0.0, "fee_kind": "flat", "values": {"h1": value}, "fatigue": 0.0})
    }

    #[test]
    fn worse_removal_measures_the_first_leg_from_that_days_base() {
        // Day 2 starts and ends at base1; A sits between base0 and base1. The old
        // trip-start basis sees no detour for A, so it removes P instead of the real worst A.
        let inst = linear_instance(
            vec![poi("P", 0.25, 1.0), poi("A", 0.25, 1.1)],
            2,
            vec![base("base0", 0.0), base("base1", 0.5)],
            "base0",
        );
        let b = |id: &str| inst.place_index[id];
        let routes = vec![vec![b("P")], vec![b("A")]];
        let end_bases = vec![b("base1"), b("base1")];
        let s = Searcher::new(&inst);
        let (_routes, removed) = destroy_worst(&s, &inst, &routes, &end_bases, &mut Rng::new(1), 1);
        assert_eq!(removed, vec![b("A")]);
    }

    #[test]
    fn worse_removal_counts_the_leg_back_for_the_last_stop() {
        // Q is the last stop and lies beyond P from the base: removing Q must pay the
        // return leg, which flips the worst stop from P to Q.
        let mut inst = linear_instance(
            vec![poi("P", 0.2, 0.98), poi("Q", 0.3, 1.0)],
            1,
            vec![base("base0", 0.0)],
            "base0",
        );
        inst.config.cost_weight_time = 0.0001;
        let b = |id: &str| inst.place_index[id];
        let routes = vec![vec![b("P"), b("Q")]];
        let end_bases = vec![b("base0")];
        let s = Searcher::new(&inst);
        let (_routes, removed) = destroy_worst(&s, &inst, &routes, &end_bases, &mut Rng::new(1), 1);
        assert_eq!(removed, vec![b("Q")]);
    }

    #[test]
    fn single_base_instances_do_not_offer_relocate_as_a_fifth_destroy_op() {
        let inst = linear_instance(
            vec![poi("A", 0.01, 1.0)],
            1,
            vec![base("base0", 0.0)],
            "base0",
        );
        assert_eq!(
            active_destroy_ops(&inst),
            vec!["random", "worst", "related", "day"]
        );
    }

    #[test]
    fn new_best_reward_is_not_overwritten_by_an_accepted_worse_candidate() {
        assert_eq!(acceptance_reward(true, false, true), SIGMA_BEST);
        assert_eq!(acceptance_reward(true, true, false), SIGMA_BEST);
        assert_eq!(acceptance_reward(false, false, true), SIGMA_ACCEPTED);
        assert_eq!(acceptance_reward(false, true, false), SIGMA_BETTER);
    }

    #[test]
    fn mandatory_retry_uses_a_collected_option_even_when_budget_hits_zero() {
        let mut place = poi("A", 0.01, 1.0);
        place["windows"] = json!({"1": [[480.0, 1200.0]]});
        let mut inst = linear_instance(vec![place], 1, vec![base("base0", 0.0)], "base0");
        let p = inst.place_index["A"];
        inst.places[p].mandatory = true;
        let s = Searcher::new(&inst);
        let (routes, end_bases) = s.empty_plan(&inst);
        let mut budget = 1;
        let mut rng = Rng::new(1);
        let mut ctx = RetryCtx {
            rng: &mut rng,
            deadline: None,
        };
        let found =
            insert_mandatory_retry(&s, &inst, &[p], routes, end_bases, &mut budget, &mut ctx);
        assert!(
            found.is_some(),
            "the already-collected option must be tried"
        );
    }

    #[test]
    fn mandatory_retry_stops_when_its_deadline_is_past() {
        let mut place = poi("A", 0.01, 1.0);
        place["windows"] = json!({"1": [[480.0, 1200.0]]});
        let mut inst = linear_instance(vec![place], 1, vec![base("base0", 0.0)], "base0");
        let p = inst.place_index["A"];
        inst.places[p].mandatory = true;
        let s = Searcher::new(&inst);
        let (routes, end_bases) = s.empty_plan(&inst);
        let mut budget = 2000;
        let mut rng = Rng::new(1);
        let deadline = std::time::Instant::now()
            .checked_sub(std::time::Duration::from_millis(1))
            .unwrap();
        let mut ctx = RetryCtx {
            rng: &mut rng,
            deadline: Some(deadline),
        };
        assert!(
            insert_mandatory_retry(&s, &inst, &[p], routes, end_bases, &mut budget, &mut ctx,)
                .is_none()
        );
    }
}
