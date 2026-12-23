//! Solver latency harness for the Rust worker solver methods.
//!
//! It deliberately invokes the same `solve::solve` entry point the worker uses,
//! with one process per instance/method/repeat, so wall time includes JSON
//! parsing, solving, and output shaping. It writes one CSV row per run.

use std::fs;
use std::path::{Path, PathBuf};
use std::time::Instant;

use harmotrek_worker::config::{Method, Solver};
use harmotrek_worker::contract::{OutputStatus, Plan, PlanDay};
use harmotrek_worker::diversity;
use harmotrek_worker::solve;

fn usage() -> ! {
    eprintln!(
        "usage: harmotrek-solver-bench --instances <dir> --method <greedy|local|alns|exact> \
         [--repeats N] [--seed N] [--seed-from-name] [--time-limit S] \
         [--min-iterations N] [--max-iterations N] [--iterations-per-poi-day N] \
         [--restarts-without-improvement N] \
         [--alternatives N] [--min-diversity F] [--out <csv>]"
    );
    std::process::exit(2);
}

fn arg(args: &[String], flag: &str) -> Option<String> {
    args.windows(2)
        .find(|pair| pair[0] == flag)
        .map(|pair| pair[1].clone())
}

fn parse_method(value: &str) -> Method {
    match value {
        "greedy" => Method::Greedy,
        "local" => Method::Local,
        "alns" => Method::Alns,
        "exact" => Method::Exact,
        other => {
            eprintln!("unknown method {other}");
            usage();
        }
    }
}

fn method_name(method: Method) -> &'static str {
    match method {
        Method::Greedy => "greedy",
        Method::Local => "local",
        Method::Alns => "alns",
        Method::Exact => "exact",
    }
}

fn status_name(status: OutputStatus) -> &'static str {
    match status {
        OutputStatus::Feasible => "feasible",
        OutputStatus::NoFeasiblePlan => "no_feasible_plan",
        OutputStatus::NotFoundInTime => "not_found_in_time",
        OutputStatus::Error => "error",
    }
}

fn collect_instances(dir: &Path) -> Result<Vec<PathBuf>, String> {
    let mut files = Vec::new();
    for entry in fs::read_dir(dir).map_err(|e| format!("read {}: {e}", dir.display()))? {
        let entry = entry.map_err(|e| format!("read dir entry: {e}"))?;
        let path = entry.path();
        if path.extension().and_then(|e| e.to_str()) == Some("json") {
            files.push(path);
        }
    }
    files.sort();
    if files.is_empty() {
        return Err(format!("no .json instances in {}", dir.display()));
    }
    Ok(files)
}

fn parse_or_exit<T: std::str::FromStr>(value: &str, flag: &str) -> T {
    value.parse().unwrap_or_else(|_| {
        eprintln!("invalid {flag} value {value:?}");
        std::process::exit(2);
    })
}

fn csv_field(value: &str) -> String {
    if value.contains(',') || value.contains('"') || value.contains('\n') {
        format!("\"{}\"", value.replace('"', "\"\""))
    } else {
        value.to_string()
    }
}

/// One word per stop or leg: spaces inside a day, `|` between days, `;` between plans.
fn by_day(plans: &[Plan], words: fn(&PlanDay) -> Vec<&str>) -> String {
    let plan = |plan: &Plan| {
        let days: Vec<String> = plan.days.iter().map(|day| words(day).join(" ")).collect();
        days.join("|")
    };
    plans.iter().map(plan).collect::<Vec<_>>().join(";")
}

fn day_places(day: &PlanDay) -> Vec<&str> {
    day.visits.iter().map(|v| v.place_id.as_str()).collect()
}

fn day_modes(day: &PlanDay) -> Vec<&str> {
    let legs = day.visits.iter().map(|v| &v.travel);
    let back = (!day.visits.is_empty()).then_some(&day.return_travel);
    legs.chain(back).map(|leg| leg.mode.as_str()).collect()
}

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let Some(instances_dir) = arg(&args, "--instances") else {
        usage();
    };
    let Some(method_arg) = arg(&args, "--method") else {
        usage();
    };
    let method = parse_method(&method_arg);
    let repeats: usize = arg(&args, "--repeats")
        .map(|s| parse_or_exit(&s, "--repeats"))
        .unwrap_or(1);
    let seed: u64 = arg(&args, "--seed")
        .map(|s| parse_or_exit(&s, "--seed"))
        .unwrap_or(1);
    let time_limit_s: f64 = arg(&args, "--time-limit")
        .map(|s| parse_or_exit(&s, "--time-limit"))
        .unwrap_or(3600.0);
    if repeats == 0 {
        eprintln!("--repeats must be positive");
        std::process::exit(2);
    }
    if !time_limit_s.is_finite() || time_limit_s <= 0.0 {
        eprintln!("--time-limit must be a positive finite number");
        std::process::exit(2);
    }
    let seed_from_name = args.iter().any(|a| a == "--seed-from-name");
    let alternatives: Option<u64> =
        arg(&args, "--alternatives").map(|s| parse_or_exit(&s, "--alternatives"));
    let min_diversity: Option<f64> =
        arg(&args, "--min-diversity").map(|s| parse_or_exit(&s, "--min-diversity"));
    let out_path = arg(&args, "--out");

    let files = match collect_instances(Path::new(&instances_dir)) {
        Ok(files) => files,
        Err(error) => {
            eprintln!("{error}");
            std::process::exit(1);
        }
    };

    let mut config = Solver {
        method,
        seed,
        time_limit_s,
        ..Solver::default()
    };
    if let Some(s) = arg(&args, "--min-iterations") {
        config.min_iterations = parse_or_exit(&s, "--min-iterations");
    }
    if let Some(s) = arg(&args, "--max-iterations") {
        config.max_iterations = parse_or_exit(&s, "--max-iterations");
    }
    if let Some(s) = arg(&args, "--iterations-per-poi-day") {
        config.iterations_per_poi_day = parse_or_exit(&s, "--iterations-per-poi-day");
    }
    if let Some(s) = arg(&args, "--restarts-without-improvement") {
        config.restarts_without_improvement = parse_or_exit(&s, "--restarts-without-improvement");
    }
    if config.min_iterations == 0
        || config.max_iterations == 0
        || config.iterations_per_poi_day == 0
        || config.restarts_without_improvement == 0
        || config.min_iterations > config.max_iterations
    {
        eprintln!(
            "iteration and restart bounds must be positive with min-iterations <= max-iterations"
        );
        std::process::exit(2);
    }
    if alternatives == Some(0) {
        eprintln!("--alternatives must be positive");
        std::process::exit(2);
    }
    if min_diversity.is_some_and(|v| !v.is_finite() || !(0.0..=1.0).contains(&v)) {
        eprintln!("--min-diversity must be between 0 and 1");
        std::process::exit(2);
    }

    let mut csv = String::from(
        "method,instance,n_pois,days,party,seed,repeat,wall_ms,inprocess_ms,status,complete,plans,l1,l2,iterations,attempts,plan_l1s,min_distance,travel_minutes,places,leg_modes\n",
    );
    for path in files {
        let text = match fs::read_to_string(&path) {
            Ok(text) => text,
            Err(error) => {
                eprintln!("read {}: {error}", path.display());
                std::process::exit(1);
            }
        };
        let mut value: serde_json::Value = match serde_json::from_str(&text) {
            Ok(value) => value,
            Err(error) => {
                eprintln!("parse {}: {error}", path.display());
                std::process::exit(1);
            }
        };
        let stem = path
            .file_stem()
            .and_then(|s| s.to_str())
            .unwrap_or("instance");
        if let Some(k) = alternatives {
            value["config"]["k_alternatives"] = serde_json::json!(k);
        }
        if let Some(floor) = min_diversity {
            value["config"]["min_diversity"] = serde_json::json!(floor);
        }
        let mut run_config = config.clone();
        if seed_from_name {
            let parsed = stem
                .rsplit_once('_')
                .and_then(|(_, tail)| tail.strip_prefix('s'))
                .and_then(|n| n.parse::<u64>().ok());
            if let Some(n) = parsed {
                run_config.seed = n;
            }
        }
        let n_pois = value["places"]
            .as_array()
            .map(|places| {
                places
                    .iter()
                    .filter(|place| place["kind"].as_str() == Some("poi"))
                    .count()
            })
            .unwrap_or(0);
        let days = value["config"]["days"].as_u64().unwrap_or(0);
        let party = value["party"]["members"]
            .as_array()
            .map(|members| members.len())
            .unwrap_or(0);

        for repeat in 1..=repeats {
            let started = Instant::now();
            let result = solve::solve(&value, &run_config);
            let wall_ms = started.elapsed().as_secs_f64() * 1000.0;
            let (
                status,
                complete,
                plans,
                l1,
                l2,
                inprocess_ms,
                iterations,
                attempts,
                plan_l1s,
                min_distance,
                travel_minutes,
                visited,
                leg_modes,
            ) = match result {
                Ok(output) => {
                    let (l1, l2) = output
                        .plans
                        .first()
                        .map(|plan| (plan.objective.l1, plan.objective.l2))
                        .unwrap_or((f64::NAN, f64::NAN));
                    (
                        status_name(output.status),
                        output
                            .metadata
                            .complete
                            .map(|value| value.to_string())
                            .unwrap_or_default(),
                        output.plans.len(),
                        l1,
                        l2,
                        output.metadata.wall_time_s * 1000.0,
                        output
                            .metadata
                            .iterations
                            .map(|v| v.to_string())
                            .unwrap_or_default(),
                        output
                            .metadata
                            .attempts
                            .map(|v| v.to_string())
                            .unwrap_or_default(),
                        output
                            .plans
                            .iter()
                            .map(|plan| format!("{:.9}", plan.objective.l1))
                            .collect::<Vec<_>>()
                            .join(";"),
                        if output.plans.len() > 1 {
                            format!("{:.4}", diversity::min_pairwise_distance(&output.plans))
                        } else {
                            String::new()
                        },
                        output
                            .plans
                            .first()
                            .map(|plan| plan.objective.travel_minutes)
                            .unwrap_or(f64::NAN),
                        by_day(&output.plans, day_places),
                        by_day(&output.plans, day_modes),
                    )
                }
                Err(error) => {
                    eprintln!("solve {} [{method_arg}]: {error}", path.display());
                    (
                        "error",
                        String::new(),
                        0,
                        f64::NAN,
                        f64::NAN,
                        f64::NAN,
                        String::new(),
                        String::new(),
                        String::new(),
                        String::new(),
                        f64::NAN,
                        String::new(),
                        String::new(),
                    )
                }
            };
            csv.push_str(&format!(
                "{},{},{},{},{},{},{},{:.3},{:.3},{},{},{},{:.9},{:.9},{},{},{},{},{:.6},{},{}\n",
                method_name(method),
                csv_field(stem),
                n_pois,
                days,
                party,
                run_config.seed,
                repeat,
                wall_ms,
                inprocess_ms,
                status,
                complete,
                plans,
                l1,
                l2,
                iterations,
                attempts,
                plan_l1s,
                min_distance,
                travel_minutes,
                visited,
                leg_modes
            ));
        }
    }

    if let Some(path) = out_path {
        if let Err(error) = fs::write(&path, &csv) {
            eprintln!("write {path}: {error}");
            std::process::exit(1);
        }
    } else {
        print!("{csv}");
    }
}
