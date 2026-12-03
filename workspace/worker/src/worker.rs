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
use std::time::{Duration, Instant};

use tokio::task::JoinSet;
use tracing::{error, info, warn};

use crate::config::Config;
use crate::queue::{Leased, Queue};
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
    let started = Instant::now();
    let job = &leased.entry.job;
    let output = match solve::solve(&job.instance, &config.solver) {
        Ok(mut output) => {
            output.plan_id = job.plan_id.clone();
            output
        }
        Err(error) => {
            // An instance the solver cannot even read will never succeed: dead-letter.
            warn!(%error, plan_id = job.plan_id, "job cannot be solved, dead-lettering");
            let entry = crate::queue::Entry { job: job.clone(), attempts: config.queue.max_attempts };
            let dead = Leased { entry, raw: leased.raw.clone() };
            if let Err(error) = queue.release(&dead, true).await {
                error!(%error, "dead-letter failed");
            }
            return;
        }
    };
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
        attempts = leased.entry.attempts + 1,
        status = ?output.status,
        wall_s = started.elapsed().as_secs_f64(),
        "job solved"
    );
}
