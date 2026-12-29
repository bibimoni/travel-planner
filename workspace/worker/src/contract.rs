//! The job contract shared with Gin API (`internal/service/plan.go` is the Go twin;
//! README.md documents it). Times in `times` are absolute minutes of the instance
//! epoch: day 1 08:00 is 480.
use serde::{Deserialize, Serialize};
use serde_json::Value;

/// One queued solve: the stream entry carries `job` (this struct) and `attempts`.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Job {
    pub plan_id: String,
    pub trip_id: String,
    pub instance: Value,
    /// W3C trace context injected by Gin so the worker span joins the request trace.
    #[serde(default)]
    pub traceparent: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Output {
    pub schema: String,
    pub plan_id: String,
    pub status: OutputStatus,
    /// The solver's reason when `status` is not `feasible`.
    pub reason: Option<String>,
    pub constraint: Option<InfeasibleConstraint>,
    pub relax: Vec<Relaxation>,
    pub plans: Vec<Plan>,
    pub requested: usize,
    pub found: usize,
    pub diversity_satisfied: bool,
    pub metadata: Metadata,
}

#[derive(Debug, Clone, Copy, Serialize, Deserialize, PartialEq, Eq)]
#[serde(rename_all = "snake_case")]
pub enum InfeasibleConstraint {
    Budget,
    Time,
    MustVisit,
    MaxLegMinutes,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Eq)]
pub struct Relaxation {
    pub field: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub to: Option<i64>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub drop: Option<String>,
}

#[derive(Debug, Clone, Copy, Serialize, Deserialize, PartialEq, Eq)]
#[serde(rename_all = "snake_case")]
pub enum OutputStatus {
    /// Every plan below was accepted by the solver's evaluator (SPEC_CORE §4 F1–F8).
    Feasible,
    /// The solver proved no plan can exist for this instance (complete exact search or a
    /// static contradiction); `reason` says what to relax.
    NoFeasiblePlan,
    /// The solver did not find a plan within its time budget; this is not a proof that
    /// no plan exists.
    NotFoundInTime,
    /// The solver produced no output the checker could accept; the job failed at once.
    Error,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Plan {
    pub days: Vec<PlanDay>,
    pub objective: Objective,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct PlanDay {
    pub day: u32,
    pub start_base: String,
    pub end_base: String,
    pub visits: Vec<Visit>,
    /// From the last visit to `end_base`.
    #[serde(default)]
    pub return_travel: Leg,
}

/// One chặng: its mode, and how long and far it is when leaving right after the stop before.
#[derive(Debug, Clone, Default, Serialize, Deserialize, PartialEq)]
pub struct Leg {
    pub mode: String,
    pub minutes: f64,
    pub km: f64,
    /// A walk above the usual `max_minutes`, taken because the budget does not pay a ride.
    #[serde(default, skip_serializing_if = "std::ops::Not::not")]
    pub long: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Visit {
    pub place_id: String,
    /// Minutes from the day's start (day start = 0); `arrive`/`start`/`depart` are
    /// absolute minutes of the instance epoch.
    pub offset: f64,
    pub arrive: f64,
    pub start: f64,
    pub depart: f64,
    /// Into this place.
    #[serde(default)]
    pub travel: Leg,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Objective {
    #[serde(rename = "L1")]
    pub l1: f64,
    #[serde(rename = "L2")]
    pub l2: f64,
    pub mu: f64,
    pub nu: f64,
    pub money: f64,
    pub travel_minutes: f64,
    /// Money is in the instance's money unit; `money_unit_vnd` converts to VND.
    pub money_unit_vnd: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Metadata {
    pub method: String,
    pub seed: u64,
    pub wall_time_s: f64,
    /// Set by the exact solver: false means enumeration stopped on its budget.
    #[serde(skip_serializing_if = "Option::is_none")]
    pub complete: Option<bool>,
    /// ALNS iterations actually run (useful to see whether the iteration or time cap stopped it).
    #[serde(skip_serializing_if = "Option::is_none")]
    pub iterations: Option<usize>,
    /// Solver attempts/restarts run in this job.
    #[serde(skip_serializing_if = "Option::is_none")]
    pub attempts: Option<usize>,
}

impl Output {
    pub fn no_feasible_plan(reason: impl Into<String>, metadata: Metadata) -> Self {
        Self::without_plan(OutputStatus::NoFeasiblePlan, reason, metadata)
    }

    pub fn not_found_in_time(reason: impl Into<String>, metadata: Metadata) -> Self {
        Self::without_plan(OutputStatus::NotFoundInTime, reason, metadata)
    }

    fn without_plan(status: OutputStatus, reason: impl Into<String>, metadata: Metadata) -> Self {
        Output {
            schema: "harmotrek-solve-output/1".into(),
            plan_id: String::new(),
            status,
            reason: Some(reason.into()),
            constraint: None,
            relax: Vec::new(),
            plans: Vec::new(),
            requested: 1,
            found: 0,
            diversity_satisfied: false,
            metadata,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn job_round_trips_through_the_messages_gin_writes() {
        let raw = r#"{"plan_id":"p-1","trip_id":"t-1","instance":{"schema":"spip-instance/1","id":"i"},"traceparent":"00-0123456789abcdef0123456789abcdef-0123456789abcdef-01"}"#;
        let job: Job = serde_json::from_str(raw).unwrap();
        assert_eq!(job.plan_id, "p-1");
        assert_eq!(job.instance["id"], "i");
        assert_eq!(
            job.traceparent,
            "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01"
        );
        let back: Job = serde_json::from_str(&serde_json::to_string(&job).unwrap()).unwrap();
        assert_eq!(job, back);
    }

    #[test]
    fn output_status_uses_snake_case_on_the_wire() {
        let out = Output::no_feasible_plan(
            "no window fits",
            Metadata {
                method: "alns".into(),
                seed: 1,
                wall_time_s: 0.0,
                complete: None,
                iterations: None,
                attempts: None,
            },
        );
        let text = serde_json::to_string(&out).unwrap();
        assert!(text.contains(r#""status":"no_feasible_plan""#), "{text}");
        assert!(text.contains(r#""reason":"no window fits""#), "{text}");
    }
}
