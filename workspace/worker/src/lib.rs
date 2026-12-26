//! HarmoTrek Rust worker: the SPIP solver behind the Redis solve queue.
//!
//! Gin API builds an `spip-instance/1` per planning request and pushes it as a job; this
//! crate takes the job, solves it and publishes the result. Feasibility is the vendored
//! evaluator's verdict (SPEC_CORE §4, `solver/eval.rs`). Contract: README.md.

pub mod checker;
pub mod config;
pub mod contract;
pub mod diversity;
pub mod queue;
pub mod solve;
pub mod solver;
pub mod telemetry;
pub mod worker;

/// Result list Gin API pops from; jobs use `queue.name` from the config.
pub const RESULTS_NAME: &str = "plan:solve:results";
