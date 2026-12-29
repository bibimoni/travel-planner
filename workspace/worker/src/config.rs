//! `config/worker/config.yaml`. Every tunable lives here (rules: no hard-coded
//! tunables); code holds only defaults for a missing file section.

use serde::Deserialize;

#[derive(Debug, Clone, Deserialize)]
#[serde(default)]
pub struct Config {
    pub redis_url: String,
    pub queue: Queue,
    pub worker: Worker,
    pub solver: Solver,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(default)]
pub struct Queue {
    /// Waiting jobs, taken from the left.
    pub name: String,
    /// Leased jobs; the visibility sweeper returns them when the lease ends.
    pub processing_name: String,
    /// Lease expiry per job id (milliseconds).
    pub processing_times_name: String,
    /// Jobs that failed `max_attempts` times.
    pub dead_name: String,
    pub visibility_timeout_s: u64,
    pub max_attempts: u32,
    /// How long a blocking take waits before the loop re-checks for shutdown.
    pub reserve_timeout_s: u64,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(default)]
pub struct Worker {
    /// The worker's concurrency, i.e. how many `BLMOVE` takes may be in flight.
    /// Compose runs this many processes by `deploy.replicas`, not threads.
    pub concurrency: usize,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(default)]
pub struct Solver {
    pub method: Method,
    pub seed: u64,
    pub k: usize,
    pub min_diversity: f64,
    pub diversity_top_jitter: usize,
    /// Node budget for retrying required-place insertion when one pass fails.
    pub mandatory_max_nodes: usize,
    /// ALNS iteration budget: clamp(iterations_per_poi_day * n_pois * days, min_iterations, max_iterations).
    pub min_iterations: usize,
    pub max_iterations: usize,
    pub iterations_per_poi_day: usize,
    /// Hill-climbing rounds for the local-search baseline.
    pub local_iterations: usize,
    pub time_limit_s: f64,
    /// Wall-clock cap for the no-plan relaxation diagnosis inside the total budget.
    pub diagnosis_time_limit_s: f64,
    /// Part of the total budget kept for finding missing different plans (only when k > 1).
    pub different_plan_time_limit_s: f64,
    /// Part of the total budget kept for a search with longer walks (only when a day would stay empty).
    pub long_walk_time_limit_s: f64,
    /// Stop restarting after this many attempts in a row without improving the plan set.
    pub restarts_without_improvement: usize,
    pub max_days: usize,
    pub money_unit_vnd: u64,
}

#[derive(Debug, Clone, Copy, Deserialize, PartialEq, Eq)]
#[serde(rename_all = "lowercase")]
pub enum Method {
    Greedy,
    Local,
    Alns,
    Exact,
}

impl Default for Config {
    fn default() -> Self {
        Config {
            redis_url: "redis://localhost:6379/0".into(),
            queue: Queue::default(),
            worker: Worker::default(),
            solver: Solver::default(),
        }
    }
}

impl Default for Queue {
    fn default() -> Self {
        Queue {
            name: "plan:solve:queue".into(),
            processing_name: "plan:solve:processing".into(),
            processing_times_name: "plan:solve:processing_times".into(),
            dead_name: "plan:solve:dead".into(),
            visibility_timeout_s: 120,
            max_attempts: 3,
            reserve_timeout_s: 2,
        }
    }
}

impl Default for Worker {
    fn default() -> Self {
        Worker { concurrency: 2 }
    }
}

impl Default for Solver {
    fn default() -> Self {
        Solver {
            method: Method::Alns,
            seed: 1,
            k: 1,
            min_diversity: 0.0,
            diversity_top_jitter: 3,
            mandatory_max_nodes: 2000,
            min_iterations: 1500,
            max_iterations: 5000,
            iterations_per_poi_day: 40,
            local_iterations: 200,
            time_limit_s: 10.0,
            diagnosis_time_limit_s: 2.0,
            different_plan_time_limit_s: 1.0,
            long_walk_time_limit_s: 5.0,
            restarts_without_improvement: 5,
            max_days: 7,
            money_unit_vnd: 1000,
        }
    }
}

impl Config {
    pub fn load(path: &str) -> Result<Config, String> {
        let text = std::fs::read_to_string(path).map_err(|e| format!("read {path}: {e}"))?;
        let config: Config =
            serde_yaml::from_str(&text).map_err(|e| format!("parse {path}: {e}"))?;
        config.validate()?;
        Ok(config)
    }

    /// Refuses settings the queue or the solver cannot honour.
    pub fn validate(&self) -> Result<(), String> {
        if self.worker.concurrency == 0 {
            return Err("worker.concurrency must be positive".into());
        }
        if self.queue.visibility_timeout_s == 0 || self.queue.max_attempts == 0 {
            return Err(
                "queue.visibility_timeout_s and queue.max_attempts must be positive".into(),
            );
        }
        if self.solver.k == 0 {
            return Err("solver.k must be positive".into());
        }
        if !self.solver.min_diversity.is_finite()
            || !(0.0..=1.0).contains(&self.solver.min_diversity)
        {
            return Err("solver.min_diversity must be between 0 and 1".into());
        }
        if self.solver.diversity_top_jitter == 0 {
            return Err("solver.diversity_top_jitter must be positive".into());
        }
        if !self.solver.time_limit_s.is_finite() || self.solver.time_limit_s <= 0.0 {
            return Err("solver.time_limit_s must be a positive finite number".into());
        }
        if !self.solver.diagnosis_time_limit_s.is_finite()
            || self.solver.diagnosis_time_limit_s <= 0.0
            || self.solver.diagnosis_time_limit_s >= self.solver.time_limit_s
        {
            return Err(
                "solver.diagnosis_time_limit_s must be positive, finite and smaller than solver.time_limit_s"
                    .into(),
            );
        }
        if !self.solver.long_walk_time_limit_s.is_finite()
            || self.solver.long_walk_time_limit_s <= 0.0
            || self.solver.long_walk_time_limit_s >= self.solver.time_limit_s
        {
            return Err(
                "solver.long_walk_time_limit_s must be positive, finite and smaller than solver.time_limit_s"
                    .into(),
            );
        }
        if !self.solver.different_plan_time_limit_s.is_finite()
            || self.solver.different_plan_time_limit_s <= 0.0
            || self.solver.different_plan_time_limit_s >= self.solver.time_limit_s
        {
            return Err(
                "solver.different_plan_time_limit_s must be positive, finite and smaller than solver.time_limit_s"
                    .into(),
            );
        }
        if self.solver.restarts_without_improvement == 0 {
            return Err("solver.restarts_without_improvement must be positive".into());
        }
        if self.solver.max_days == 0
            || self.solver.mandatory_max_nodes == 0
            || self.solver.min_iterations == 0
            || self.solver.max_iterations == 0
            || self.solver.iterations_per_poi_day == 0
            || self.solver.local_iterations == 0
            || self.solver.min_iterations > self.solver.max_iterations
        {
            return Err(
                "solver.max_days, mandatory_max_nodes, local_iterations and iteration bounds must be positive with min_iterations <= max_iterations"
                    .into(),
            );
        }
        if self.solver.money_unit_vnd == 0 {
            return Err("solver.money_unit_vnd must be positive".into());
        }
        if self.redis_url.is_empty() {
            return Err("redis_url is empty: set it or RUST_WORKER_REDIS_URL".into());
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn shipped_config_parses_and_validates() {
        let path = concat!(env!("CARGO_MANIFEST_DIR"), "/../config/worker/config.yaml");
        let config = Config::load(path).expect("the Compose config must parse");
        assert_eq!(config.worker.concurrency, 2);
        assert_eq!(config.solver.money_unit_vnd, 1000);
    }

    #[test]
    fn k_above_one_is_allowed_for_sequential_multi_plan_output() {
        let mut config = Config::default();
        config.solver.k = 2;
        assert!(config.validate().is_ok());
    }

    #[test]
    fn iteration_and_diagnosis_bounds_are_validated() {
        let mut config = Config::default();
        config.solver.min_iterations = 0;
        assert!(config.validate().unwrap_err().contains("iteration"));
        config.solver.min_iterations = 3000;
        config.solver.max_iterations = 2000;
        assert!(config.validate().unwrap_err().contains("min_iterations"));
        config.solver.min_iterations = 1500;
        config.solver.diagnosis_time_limit_s = 0.0;
        assert!(
            config
                .validate()
                .unwrap_err()
                .contains("diagnosis_time_limit_s")
        );
        config.solver.diagnosis_time_limit_s = f64::NAN;
        assert!(
            config
                .validate()
                .unwrap_err()
                .contains("diagnosis_time_limit_s")
        );
        config.solver.diagnosis_time_limit_s = 10.0;
        assert!(config.validate().unwrap_err().contains("smaller than"));
        config.solver.diagnosis_time_limit_s = 2.0;
        for bad in [0.0, f64::NAN, 10.0] {
            config.solver.different_plan_time_limit_s = bad;
            assert!(
                config
                    .validate()
                    .unwrap_err()
                    .contains("different_plan_time_limit_s")
            );
        }
        config.solver.different_plan_time_limit_s = 1.0;
        for bad in [0.0, f64::NAN, 10.0] {
            config.solver.long_walk_time_limit_s = bad;
            assert!(
                config
                    .validate()
                    .unwrap_err()
                    .contains("long_walk_time_limit_s")
            );
        }
        config.solver.long_walk_time_limit_s = 5.0;
        config.solver.time_limit_s = f64::INFINITY;
        assert!(config.validate().unwrap_err().contains("time_limit_s"));
        config.solver.time_limit_s = 10.0;
        config.solver.max_iterations = 0;
        assert!(config.validate().unwrap_err().contains("iteration bounds"));
        config.solver.max_iterations = 2000;
        config.solver.iterations_per_poi_day = 0;
        assert!(config.validate().unwrap_err().contains("iteration bounds"));
        config.solver.iterations_per_poi_day = 40;
        config.solver.local_iterations = 0;
        assert!(config.validate().unwrap_err().contains("local_iterations"));
        config.solver.local_iterations = 200;
        config.solver.restarts_without_improvement = 0;
        assert!(
            config
                .validate()
                .unwrap_err()
                .contains("restarts_without_improvement")
        );
    }

    #[test]
    fn diversity_settings_are_bounded() {
        let mut config = Config::default();
        config.solver.min_diversity = 1.1;
        assert!(
            config
                .validate()
                .unwrap_err()
                .contains("solver.min_diversity")
        );
        config.solver.min_diversity = 0.5;
        config.solver.diversity_top_jitter = 0;
        assert!(
            config
                .validate()
                .unwrap_err()
                .contains("solver.diversity_top_jitter")
        );
    }
}
