//! The worker loop: take one job, solve, publish the output, acknowledge.
//!
//! A crash between take and acknowledge loses nothing: the entry sits in the processing
//! list under a lease, and `Queue::recover` returns it to the waiting list when the lease
//! runs out.
//!
//! shortcut: the output is published on the result list only; with no database login in
//! this slice Gin copies it into `itinerary_plans.result` when it collects the plan.
//! Upgrade: write the output straight into Postgres once the worker gets its own login
//! (ticket 05's read side already assumes collection through the queue).

use std::sync::Arc;
use std::time::{Duration, Instant, SystemTime};

use tokio::task::JoinSet;
use tracing::{error, info, warn};

use crate::config::Config;
use crate::queue::{Entry, Leased, Queue};
use crate::solve;

/// Runs `worker.concurrency` take-solve-ack loops until `shutdown` resolves.
pub async fn run(config: Config, queue: Queue, shutdown: impl std::future::Future<Output = ()>) {
    let config = Arc::new(config);
    let mut loops: JoinSet<()> = JoinSet::new();
    for _ in 0..config.worker.concurrency {
        loops.spawn(run_loop(queue.clone(), config.clone()));
    }
    tokio::pin!(shutdown);
    tokio::select! {
        _ = &mut shutdown => info!("shutdown requested"),
        Some(_) = loops.join_next() => error!("a worker loop ended unexpectedly"),
    }
    loops.abort_all();
    while loops.join_next().await.is_some() {}
}

async fn run_loop(queue: Queue, config: Arc<Config>) {
    loop {
        match queue.reserve().await {
            Ok(Some(leased)) => process(&queue, &config, &leased).await,
            Ok(None) => {}
            Err(error) => {
                error!(%error, "reserve failed, backing off");
                tokio::time::sleep(Duration::from_millis(500)).await;
            }
        }
    }
}

/// Solves one taken entry, publishes the output and acknowledges it; failures go back
/// to the waiting list (or to the dead-letter list after `queue.max_attempts`).
pub async fn process(queue: &Queue, config: &Config, leased: &Leased) {
    let Some(entry) = &leased.entry else {
        // Nothing can read this envelope, and it carries no attempt count to retry
        // against: dead-letter it verbatim instead of starving the queue.
        warn!(
            raw = leased.raw.as_str(),
            "undecodable job envelope, dead-lettering"
        );
        if let Err(error) = queue.release(leased, true).await {
            error!(%error, "dead-letter failed");
        }
        return;
    };
    let job = &entry.job;
    if job.plan_id.is_empty() {
        // A result without a plan could not be routed back to anyone.
        warn!("job envelope has no plan_id, dead-lettering");
        let dead = Leased {
            entry: Some(Entry {
                job: job.clone(),
                attempts: config.queue.max_attempts,
            }),
            raw: leased.raw.clone(),
        };
        if let Err(error) = queue.release(&dead, true).await {
            error!(%error, "dead-letter failed");
        }
        return;
    }

    let started = Instant::now();
    let wall_started = SystemTime::now();
    let output = match solve::solve(&job.instance, &config.solver) {
        Ok(mut output) => {
            output.plan_id = job.plan_id.clone();
            output
        }
        Err(error) => {
            // An instance the solver cannot even read will never succeed: dead-letter.
            warn!(%error, plan_id = job.plan_id, "job cannot be solved, dead-lettering");
            let dead = Leased {
                entry: Some(Entry {
                    job: job.clone(),
                    attempts: config.queue.max_attempts,
                }),
                raw: leased.raw.clone(),
            };
            if let Err(error) = queue.release(&dead, true).await {
                error!(%error, "dead-letter failed");
            }
            return;
        }
    };
    if output.status == crate::contract::OutputStatus::Error {
        error!(plan_id = job.plan_id, reason = ?output.reason, "solver output rejected by checker");
    }
    let status = match output.status {
        crate::contract::OutputStatus::Feasible => "feasible",
        crate::contract::OutputStatus::NoFeasiblePlan => "no_feasible_plan",
        crate::contract::OutputStatus::NotFoundInTime => "not_found_in_time",
        crate::contract::OutputStatus::Error => "error",
    };
    let _ = tokio::time::timeout(
        Duration::from_millis(500),
        crate::telemetry::emit_solve_span(
            job,
            wall_started,
            SystemTime::now(),
            status,
            &output.metadata.method,
            output.metadata.wall_time_s,
        ),
    )
    .await;
    if let Err(error) = queue.publish(&output).await {
        error!(%error, plan_id = job.plan_id, "publish failed");
        if let Err(error) = queue.release(leased, true).await {
            error!(%error, "release failed");
        }
        return;
    }
    if let Err(error) = queue.acknowledge(leased).await {
        // The lease expires and the job runs again; a second identical output is
        // harmless because the plan row keeps one result.
        error!(%error, plan_id = job.plan_id, "acknowledge failed");
    }
    info!(
        plan_id = job.plan_id,
        attempts = entry.attempts + 1,
        status = ?output.status,
        wall_s = started.elapsed().as_secs_f64(),
        "job solved"
    );
}

/// Takes and processes at most one entry: the body of the loop, callable from tests so a
/// poison envelope is exercised through the real queue path.
pub async fn run_once(queue: &Queue, config: &Config) -> Result<(), String> {
    if let Some(leased) = queue.reserve().await? {
        process(queue, config, &leased).await;
    }
    Ok(())
}
