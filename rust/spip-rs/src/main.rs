//! spip-rs: Rust companion solver for SPIP instances.
//!
//!   spip-rs --instance <spip-instance/1.json> --method greedy|alns
//!           [--seed 1] [--iters N] [--time-limit S] [--out out.json]
//!
//! Emits spip-output/1 JSON (plan verified independently by `python3 -m
//! spip.check <instance> <out>`). Solver name recorded as greedy-rust/alns-rust.

mod eval;
mod model;
mod search;

use model::Instance;
use std::time::Instant;

fn arg(args: &[String], flag: &str) -> Option<String> {
    args.windows(2).find(|w| w[0] == flag).map(|w| w[1].clone())
}

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let inst_path = match arg(&args, "--instance") {
        Some(p) => p,
        None => {
            eprintln!("usage: spip-rs --instance F.json --method greedy|alns [--seed N] [--iters N] [--time-limit S] [--out F]");
            std::process::exit(2);
        }
    };
    let method = arg(&args, "--method").unwrap_or_else(|| "alns".into());
    let seed: u64 = arg(&args, "--seed").and_then(|s| s.parse().ok()).unwrap_or(1);
    let iters: Option<usize> = arg(&args, "--iters").and_then(|s| s.parse().ok());
    let time_limit: Option<f64> = arg(&args, "--time-limit").and_then(|s| s.parse().ok());
    let progress = args.iter().any(|a| a == "--progress");
    let lam_member: Option<f64> = arg(&args, "--lambda-member").and_then(|s| s.parse().ok());
    let lam_day: Option<f64> = arg(&args, "--lambda-day").and_then(|s| s.parse().ok());
    let mu_day_mode: Option<String> = arg(&args, "--mu-day-mode")
        .filter(|m| m == "used_only" || m == "rest_penalized");

    let mut inst = match Instance::load(&inst_path) {
        Ok(i) => i,
        Err(e) => {
            eprintln!("instance error: {e}");
            std::process::exit(1);
        }
    };
    if let Some(v) = lam_member {
        inst.config.lambda_member = v;
    }
    if let Some(v) = lam_day {
        inst.config.lambda_day = v;
    }
    if let Some(m) = mu_day_mode {
        inst.config.mu_day_mode = m;
    }

    let t0 = Instant::now();
    let (routes, end_bases, ev) = match method.as_str() {
        "greedy" => {
            if progress { eprintln!("PROGRESS 1/1"); }
            search::greedy_solve(&inst, seed)
        }
        "alns" => search::alns_solve(&inst, seed, iters, time_limit, progress),
        _ => {
            eprintln!("unknown method {method} (greedy|alns)");
            std::process::exit(2);
        }
    };
    let wall = t0.elapsed().as_secs_f64();

    // render spip-plan/1
    let member_ids: Vec<&str> = inst.members.iter().map(|m| m.id.as_str()).collect();
    let v_map: serde_json::Map<String, serde_json::Value> = member_ids
        .iter()
        .enumerate()
        .map(|(j, id)| (id.to_string(), serde_json::json!(ev.v[j])))
        .collect();
    let days: Vec<serde_json::Value> = ev
        .days
        .iter()
        .enumerate()
        .map(|(di, de)| {
            serde_json::json!({
                "day": di + 1,
                "start_base": inst.places[de.start_base].id,
                "end_base": inst.places[de.end_base].id,
                "visits": de.visits.iter().map(|v| serde_json::json!({
                    "place": inst.places[v.place].id,
                    "arrive": v.arrive,
                    "start": v.start,
                    "depart": v.depart,
                })).collect::<Vec<_>>(),
            })
        })
        .collect();
    let plan = serde_json::json!({
        "schema": "spip-plan/1",
        "instance_id": inst.iid,
        "solver": format!("{method}-rust"),
        "seed": seed,
        "days": days,
        "objective": {
            "L1": ev.l1, "L2": ev.l2, "mu": ev.mu, "nu": ev.nu,
            "V": serde_json::Value::Object(v_map),
            "money": ev.money,
            "travel_minutes": ev.travel_minutes,
            "per_day_utility": ev.per_day_utility,
            "lexicographic_optimal": false,
        },
    });
    let status = if ev.feasible { "ok" } else { "no_feasible_plan_found" };
    let plans = if ev.feasible { vec![plan] } else { vec![] };
    let out = serde_json::json!({
        "schema": "spip-output/1",
        "instance_id": inst.iid,
        "plans": plans,
        "metadata": {
            "method": method,
            "seed": seed,
            "lambda_day": inst.config.lambda_day,
            "lambda_member": inst.config.lambda_member,
            "mu_day_mode": inst.config.mu_day_mode,
            "k": 1,
            "solver_impl": "spip-rs (Rust companion)",
            "status": status,
            "wall_time_s": wall,
        },
    });
    let text = serde_json::to_string_pretty(&out).unwrap();
    if let Some(path) = arg(&args, "--out") {
        std::fs::write(&path, &text).expect("write out");
        eprintln!("wrote {path} [{status}] wall={wall:.3}s");
    } else {
        println!("{text}");
    }
    if !ev.feasible {
        std::process::exit(0); // empty plan is a valid, checkable answer
    }
    let _ = routes; // (routes retained in ev.days)
    let _ = end_bases;
}
