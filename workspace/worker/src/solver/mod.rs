//! The SPIP solver, copied from the research repository (see README.md here for the
//! origin commit and license). `model` parses an `spip-instance/1` JSON, `search`
//! solves it, `eval` is the search-time evaluator; the worker treats all three as a
//! library; local sequential-K hooks are limited to request fields and construction jitter.

pub mod eval;
pub mod model;
pub mod search;
