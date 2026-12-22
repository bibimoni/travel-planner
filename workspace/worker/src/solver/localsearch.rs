//! Local-search baseline: best-improvement hill climbing.
//!
//! Rust port of `spip/localsearch.py` for the single-mode model used by the
//! worker. Every candidate is fully evaluated; a move is accepted only when it
//! is feasible and lexicographically better on (L1, -L2).

use std::time::{Duration, Instant};

use crate::solver::eval::Eval;
use crate::solver::model::Instance;
use crate::solver::search::{self, Searcher};

fn without(seq: &[usize], pos: usize) -> Vec<usize> {
    let mut out = Vec::with_capacity(seq.len().saturating_sub(1));
    out.extend_from_slice(&seq[..pos]);
    out.extend_from_slice(&seq[pos + 1..]);
    out
}

fn with_inserted(seq: &[usize], pos: usize, value: usize) -> Vec<usize> {
    let mut out = Vec::with_capacity(seq.len() + 1);
    out.extend_from_slice(&seq[..pos]);
    out.push(value);
    out.extend_from_slice(&seq[pos..]);
    out
}

pub fn local_search_solve(
    inst: &Instance,
    seed: u64,
    max_rounds: usize,
    start_jitter: usize,
    time_limit_s: Option<f64>,
    mandatory_max_nodes: usize,
) -> (Vec<Vec<usize>>, Vec<usize>, Eval, bool) {
    let searcher = Searcher::new(inst);
    let started = Instant::now();
    let deadline = time_limit_s.map(|limit| started + Duration::from_secs_f64(limit.max(0.0)));
    let (mut routes, mut end_bases, _, greedy_timed_out) =
        search::greedy_solve_with_jitter(inst, seed, start_jitter, mandatory_max_nodes, deadline);
    let mut current = searcher.evaluate(inst, &routes, &end_bases);
    let mut timed_out = greedy_timed_out;
    let dn = inst.config.days;
    let bases: Vec<usize> = inst
        .places
        .iter()
        .enumerate()
        .filter(|(_, p)| p.kind == "base")
        .map(|(i, _)| i)
        .collect();

    for _ in 0..max_rounds {
        if time_limit_s.is_some_and(|limit| started.elapsed().as_secs_f64() >= limit) {
            timed_out = true;
            break;
        }

        let visited = searcher.visited(&routes);
        let unvisited = searcher.unvisited(&routes);

        let next = {
            let mut best: Option<(Eval, Vec<Vec<usize>>, Vec<usize>)> = None;
            let mut consider = |nr: Vec<Vec<usize>>, nb: Vec<usize>| {
                let ev = searcher.evaluate(inst, &nr, &nb);
                if !ev.feasible {
                    return;
                }
                if ev.better_than(&current)
                    && (best.is_none() || ev.better_than(&best.as_ref().unwrap().0))
                {
                    best = Some((ev, nr, nb));
                }
            };

            // relocate within a day / across days
            for &(d, pos, i) in &visited {
                let base_seq = without(&routes[d], pos);
                for d2 in 0..dn {
                    let upto = if d2 == d {
                        base_seq.len() + 1
                    } else {
                        routes[d2].len() + 1
                    };
                    for pos2 in 0..upto {
                        if d2 == d && pos2 == pos {
                            continue;
                        }
                        let mut nr = routes.clone();
                        nr[d] = base_seq.clone();
                        if d2 == d {
                            nr[d] = with_inserted(&base_seq, pos2, i);
                        } else {
                            nr[d2] = with_inserted(&routes[d2], pos2, i);
                        }
                        if d == d2 && nr[d] == routes[d] {
                            continue;
                        }
                        consider(nr, end_bases.clone());
                    }
                }
            }

            // 2-opt within a day
            for d in 0..dn {
                let seq = &routes[d];
                for a in 0..seq.len() {
                    for b in (a + 2)..=seq.len() {
                        let mut nr = routes.clone();
                        let mut ns = Vec::with_capacity(seq.len());
                        ns.extend_from_slice(&seq[..a]);
                        ns.extend(seq[a..b].iter().rev().copied());
                        ns.extend_from_slice(&seq[b..]);
                        nr[d] = ns;
                        if nr[d] != routes[d] {
                            consider(nr, end_bases.clone());
                        }
                    }
                }
            }

            // swap across days
            for &(d1, p1, i1) in &visited {
                for &(d2, p2, i2) in &visited {
                    if d2 <= d1 {
                        continue;
                    }
                    let mut nr = routes.clone();
                    nr[d1][p1] = i2;
                    nr[d2][p2] = i1;
                    consider(nr, end_bases.clone());
                }
            }

            // removal (only non-mandatory)
            for &(d, pos, i) in &visited {
                if inst.places[i].mandatory {
                    continue;
                }
                let mut nr = routes.clone();
                nr[d] = without(&routes[d], pos);
                consider(nr, end_bases.clone());
            }

            // insertion of an unvisited place
            for &i in &unvisited {
                for d in 0..dn {
                    for pos in 0..=routes[d].len() {
                        let mut nr = routes.clone();
                        nr[d] = with_inserted(&routes[d], pos, i);
                        consider(nr, end_bases.clone());
                    }
                }
            }

            // end-base relocation for unpinned multi-base instances
            if inst.end_base_fixed.is_none() && bases.len() > 1 {
                for d in 0..dn {
                    for &b in &bases {
                        if b == end_bases[d] {
                            continue;
                        }
                        let mut nb = end_bases.clone();
                        nb[d] = b;
                        consider(routes.clone(), nb);
                    }
                }
            }

            best
        };

        match next {
            Some((ev, nr, nb)) => {
                current = ev;
                routes = nr;
                end_bases = nb;
            }
            None => break,
        }
    }

    let final_eval = searcher.evaluate(inst, &routes, &end_bases);
    (routes, end_bases, final_eval, timed_out)
}
