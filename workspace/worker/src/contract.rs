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
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Output {
    pub schema: String,
    pub plan_id: String,
    pub status: OutputStatus,
    /// The solver's reason when `status` is not `feasible`.
    pub reason: Option<String>,
    pub plans: Vec<Plan>,
    pub metadata: Metadata,
}

#[derive(Debug, Clone, Copy, Serialize, Deserialize, PartialEq, Eq)]
#[serde(rename_all = "snake_case")]
pub enum OutputStatus {
    /// Every plan below passed the feasibility check.
    Feasible,
    /// The solver produced nothing (or only plans the check rejected).
    NoFeasiblePlan,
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
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Visit {
    pub place_id: String,
    /// Minutes from the day's start (day start = 0); `arrive`/`start`/`depart` are
    /// absolute minutes of the instance epoch, which the check replays.
    pub offset: f64,
    pub arrive: f64,
    pub start: f64,
    pub depart: f64,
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
    /// Whether the independent feasibility check passed for every emitted plan.
    pub feasibility_checked: bool,
}

impl Output {
    pub fn no_feasible_plan(reason: impl Into<String>, metadata: Metadata) -> Self {
        Output {
            schema: "harmotrek-solve-output/1".into(),
            plan_id: String::new(),
            status: OutputStatus::NoFeasiblePlan,
            reason: Some(reason.into()),
            plans: Vec::new(),
            metadata,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn job_round_trips_through_the_messages_gin_writes() {
        let raw = r#"{"plan_id":"p-1","trip_id":"t-1","instance":{"schema":"spip-instance/1","id":"i"}}"#;
        let job: Job = serde_json::from_str(raw).unwrap();
        assert_eq!(job.plan_id, "p-1");
        assert_eq!(job.instance["id"], "i");
        let back: Job = serde_json::from_str(&serde_json::to_string(&job).unwrap()).unwrap();
        assert_eq!(job, back);
    }

    #[test]
    fn output_status_uses_snake_case_on_the_wire() {
        let out = Output::no_feasible_plan(
            "no window fits",
            Metadata { method: "alns".into(), seed: 1, wall_time_s: 0.0, feasibility_checked: true },
        );
        let text = serde_json::to_string(&out).unwrap();
        assert!(text.contains(r#""status":"no_feasible_plan""#), "{text}");
        assert!(text.contains(r#""reason":"no window fits""#), "{text}");
    }
}
