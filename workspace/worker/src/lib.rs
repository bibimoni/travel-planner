//! HarmoTrek Rust worker: the SPIP solver behind the Redis solve queue.
//!
//! Gin API builds an `spip-instance/1` per planning request and pushes it as a job; this
//! crate takes the job, solves it, checks the plan independently (SPEC_CORE F1–F8) and
//! publishes the result. Contract and README.md: job in, output out.

pub mod check;
pub mod config;
pub mod contract;
pub mod queue;
pub mod solve;
pub mod solver;
pub mod worker;

/// Result list Gin API pops from; jobs use `queue.name` from the config.
pub const RESULTS_NAME: &str = "plan:solve:results";
