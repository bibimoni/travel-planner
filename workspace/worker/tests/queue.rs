//! Queue tests against a real Redis (`TEST_REDIS_URL`, database 15 only, as in Gin).
//! Covers: take → ack, a crash between take and ack loses nothing, the dead-letter
//! list after `max_attempts`, poison envelopes (undecodable, no plan id) and that
//! `worker.concurrency` maybe-takes are respected.

use std::sync::OnceLock;
use std::time::Duration;

use tokio::sync::{Mutex, MutexGuard};

use harmotrek_worker::RESULTS_NAME;
use harmotrek_worker::config::{Config, Queue as QueueConfig};
use harmotrek_worker::contract::Job;
use harmotrek_worker::queue::{Entry, Queue};

fn redis_url() -> String {
    let url = std::env::var("TEST_REDIS_URL").expect(
        "TEST_REDIS_URL must point at the disposable Redis database 15 (see workspace/server/Makefile)",
    );
    let without_query = url.split('?').next().unwrap_or(&url);
    let database = without_query.rsplit('/').next().unwrap_or_default();
    assert_eq!(
        database, "15",
        "refusing to use Redis database {database} for tests: TEST_REDIS_URL must use database 15 exactly"
    );
    url
}

fn queue_config() -> QueueConfig {
    QueueConfig {
        name: "test:plan:solve:queue".into(),
        processing_name: "test:plan:solve:processing".into(),
        processing_times_name: "test:plan:solve:processing_times".into(),
        dead_name: "test:plan:solve:dead".into(),
        visibility_timeout_s: 60,
        max_attempts: 3,
        reserve_timeout_s: 1,
    }
}

/// One test at a time: every test flushes the shared database 15.
fn redis_lock() -> &'static Mutex<()> {
    static LOCK: OnceLock<Mutex<()>> = OnceLock::new();
    LOCK.get_or_init(|| Mutex::new(()))
}

async fn open() -> (
    Queue,
    redis::aio::MultiplexedConnection,
    MutexGuard<'static, ()>,
) {
    let guard = redis_lock().lock().await;
    let url = redis_url();
    let client = redis::Client::open(url.clone()).unwrap();
    let mut connection = client.get_multiplexed_async_connection().await.unwrap();
    reset(&mut connection).await;
    (
        Queue::connect(&url, queue_config()).await.unwrap(),
        connection,
        guard,
    )
}

async fn reset(connection: &mut redis::aio::MultiplexedConnection) {
    redis::cmd("FLUSHDB")
        .query_async::<()>(connection)
        .await
        .unwrap();
    redis::cmd("DEL")
        .arg(RESULTS_NAME)
        .query_async::<()>(connection)
        .await
        .unwrap();
}

fn worker_config() -> Config {
    Config {
        queue: queue_config(),
        ..Config::default()
    }
}

fn entry(plan_id: &str) -> Entry {
    let instance: serde_json::Value =
        serde_json::from_str(include_str!("data/pilot_hoankiem_n60_d2_p4.json")).unwrap();
    Entry {
        job: Job {
            plan_id: plan_id.into(),
            trip_id: "trip-1".into(),
            instance,
            traceparent: String::new(),
        },
        attempts: 0,
    }
}

#[tokio::test]
async fn a_taken_job_is_acknowledged_and_leaves_nothing_behind() {
    let (queue, _, _guard) = open().await;
    queue.enqueue(&entry("p1")).await.unwrap();

    let leased = queue
        .reserve()
        .await
        .unwrap()
        .expect("a waiting job is taken");
    assert_eq!(leased.entry.as_ref().unwrap().job.plan_id, "p1");
    assert_eq!(
        queue.depth().await.unwrap(),
        (0, 1, 0),
        "waiting, processing, dead"
    );
    queue.acknowledge(&leased).await.unwrap();
    assert_eq!(queue.depth().await.unwrap(), (0, 0, 0));
    assert!(queue.reserve().await.unwrap().is_none());
}

#[tokio::test]
async fn a_worker_crash_between_take_and_ack_loses_nothing() {
    let _guard = redis_lock().lock().await;
    let config = QueueConfig {
        visibility_timeout_s: 1,
        ..queue_config()
    };
    let url = redis_url();
    let queue = Queue::connect(&url, config).await.unwrap();
    let mut connection = redis::Client::open(url)
        .unwrap()
        .get_multiplexed_async_connection()
        .await
        .unwrap();
    reset(&mut connection).await;
    queue.enqueue(&entry("p-crash")).await.unwrap();

    // The process dies here: the entry stays in the processing list under its lease.
    let taken_elsewhere = queue.reserve().await.unwrap().expect("taken");
    assert_eq!(queue.depth().await.unwrap(), (0, 1, 0));
    tokio::time::sleep(Duration::from_millis(1100)).await;

    let recovered = queue
        .reserve()
        .await
        .unwrap()
        .expect("the expired lease returns the job");
    assert_eq!(recovered.entry.as_ref().unwrap().job.plan_id, "p-crash");
    assert_eq!(
        recovered.entry.as_ref().unwrap().attempts,
        0,
        "a lost lease is not a failure"
    );
    queue.acknowledge(&recovered).await.unwrap();
    assert_eq!(queue.depth().await.unwrap(), (0, 0, 0));
    let _ = taken_elsewhere;
}

#[tokio::test]
async fn an_idle_take_blocks_for_the_reserve_timeout() {
    // BLMOVE inside a Lua script never blocks, which turned the idle loop into a spin of
    // hundreds of thousands of Redis calls a second; an empty take must really wait.
    let (queue, _, _guard) = open().await;
    let started = std::time::Instant::now();
    assert!(queue.reserve().await.unwrap().is_none());
    assert!(
        started.elapsed() >= Duration::from_millis(900),
        "an empty take returned after {:?}, not after reserve_timeout_s",
        started.elapsed()
    );
}

#[tokio::test]
async fn an_entry_without_a_lease_is_adopted_and_requeued_only_after_the_visibility_timeout() {
    let _guard = redis_lock().lock().await;
    let config = QueueConfig {
        visibility_timeout_s: 1,
        ..queue_config()
    };
    let url = redis_url();
    let queue = Queue::connect(&url, config).await.unwrap();
    let mut connection = redis::Client::open(url)
        .unwrap()
        .get_multiplexed_async_connection()
        .await
        .unwrap();
    reset(&mut connection).await;
    // A take whose lease is not written yet: another worker may be between its BLMOVE and
    // its ZADD, so recovery must not hand the job to a second worker straight away.
    let raw = serde_json::to_string(&entry("p-unscored")).unwrap();
    redis::cmd("RPUSH")
        .arg(queue_config().processing_name)
        .arg(&raw)
        .query_async::<()>(&mut connection)
        .await
        .unwrap();

    assert!(
        queue.reserve().await.unwrap().is_none(),
        "a fresh unleased take is not stolen"
    );
    tokio::time::sleep(Duration::from_millis(1100)).await;
    let recovered = queue
        .reserve()
        .await
        .unwrap()
        .expect("a crashed take returns after the timeout");
    assert_eq!(recovered.entry.as_ref().unwrap().job.plan_id, "p-unscored");
}

#[tokio::test]
async fn a_poison_job_goes_to_the_dead_letter_list_after_max_attempts() {
    let (queue, mut connection, _guard) = open().await;
    queue.enqueue(&entry("p-poison")).await.unwrap();

    for attempt in 1..=3 {
        let leased = queue.reserve().await.unwrap().expect("still waiting");
        queue.release(&leased, true).await.unwrap();
        let (waiting, processing, dead) = queue.depth().await.unwrap();
        if attempt < 3 {
            assert_eq!((waiting, processing, dead), (1, 0, 0), "attempt {attempt}");
        } else {
            assert_eq!(
                (waiting, processing, dead),
                (0, 0, 1),
                "dead-lettered on attempt 3"
            );
        }
    }
    let dead: Vec<String> = redis::cmd("LRANGE")
        .arg(queue_config().dead_name)
        .arg(0)
        .arg(-1)
        .query_async(&mut connection)
        .await
        .unwrap();
    let entry: Entry = serde_json::from_str(&dead[0]).unwrap();
    assert_eq!(entry.attempts, 3);
    assert_eq!(entry.job.plan_id, "p-poison");
}

#[tokio::test]
async fn a_released_job_keeps_its_attempt_count_and_runs_again() {
    let (queue, _, _guard) = open().await;
    queue.enqueue(&entry("p-retry")).await.unwrap();
    let leased = queue.reserve().await.unwrap().unwrap();
    queue.release(&leased, true).await.unwrap();

    let again = queue
        .reserve()
        .await
        .unwrap()
        .expect("released jobs wait again");
    assert_eq!(again.entry.as_ref().unwrap().attempts, 1);
    assert_eq!(again.entry.as_ref().unwrap().job.plan_id, "p-retry");
}

#[tokio::test]
async fn concurrency_limits_how_many_takes_are_in_flight_on_one_process() {
    let (queue, _, _guard) = open().await;
    for index in 0..4 {
        queue.enqueue(&entry(&format!("p{index}"))).await.unwrap();
    }
    let config = Config {
        worker: harmotrek_worker::config::Worker { concurrency: 2 },
        ..Config::default()
    };

    // Two loops take at most one job each; the other two jobs stay waiting.
    let mut taken = Vec::new();
    for _ in 0..config.worker.concurrency {
        taken.push(
            queue
                .reserve()
                .await
                .unwrap()
                .expect("each loop takes one job"),
        );
    }
    assert_eq!(queue.depth().await.unwrap(), (2, 2, 0));
    for leased in &taken {
        queue.acknowledge(leased).await.unwrap();
    }
    assert_eq!(queue.depth().await.unwrap(), (2, 0, 0));
}

/// The whole worker step on a real Redis: reserve → solve → publish → ack.
#[tokio::test]
async fn one_job_runs_end_to_end_and_publishes_a_feasible_plan() {
    let url = redis_url();
    let _guard = redis_lock().lock().await;
    let mut connection = redis::Client::open(url.clone())
        .unwrap()
        .get_multiplexed_async_connection()
        .await
        .unwrap();
    reset(&mut connection).await;
    let mut config = Config {
        worker: harmotrek_worker::config::Worker { concurrency: 1 },
        ..Config::default()
    };
    config.queue = queue_config();
    config.solver.time_limit_s = 2.0;
    let queue = Queue::connect(&url, config.queue.clone()).await.unwrap();
    queue.enqueue(&entry("p-e2e")).await.unwrap();

    let leased = queue.reserve().await.unwrap().expect("job waiting");
    harmotrek_worker::worker::process(&queue, &config, &leased).await;

    assert_eq!(
        queue.depth().await.unwrap(),
        (0, 0, 0),
        "acknowledged, nothing dead"
    );
    let results = queue.collect(10).await.unwrap();
    assert_eq!(results.len(), 1);
    assert_eq!(results[0].plan_id, "p-e2e");
    assert_eq!(
        results[0].status,
        harmotrek_worker::contract::OutputStatus::Feasible
    );
}

/// An unparsable job never succeeds, so it is dead-lettered instead of retried.
#[tokio::test]
async fn an_unparsable_job_is_dead_lettered_at_once() {
    let url = redis_url();
    let _guard = redis_lock().lock().await;
    let mut connection = redis::Client::open(url.clone())
        .unwrap()
        .get_multiplexed_async_connection()
        .await
        .unwrap();
    reset(&mut connection).await;
    let config = Config {
        queue: queue_config(),
        ..Config::default()
    };
    let queue = Queue::connect(&url, config.queue.clone()).await.unwrap();
    queue
        .enqueue(&Entry {
            job: Job {
                plan_id: "p-bad".into(),
                trip_id: "t".into(),
                instance: serde_json::json!({ "schema": "spip-instance/1" }),
                traceparent: String::new(),
            },
            attempts: 0,
        })
        .await
        .unwrap();

    let leased = queue.reserve().await.unwrap().unwrap();
    harmotrek_worker::worker::process(&queue, &config, &leased).await;
    assert_eq!(queue.depth().await.unwrap(), (0, 0, 1));
    assert!(queue.collect(10).await.unwrap().is_empty());
}

/// A second worker process sees a crashed worker's job and finishes it: one process
/// takes the entry and disappears, another recovers it after the lease ends.
#[tokio::test]
async fn another_process_finishes_a_crashed_workers_job() {
    let url = redis_url();
    let _guard = redis_lock().lock().await;
    let mut connection = redis::Client::open(url.clone())
        .unwrap()
        .get_multiplexed_async_connection()
        .await
        .unwrap();
    reset(&mut connection).await;
    let config = queue_config();
    let crashed = Queue::connect(&url, config.clone()).await.unwrap();
    let surviving = Queue::connect(
        &url,
        QueueConfig {
            visibility_timeout_s: 1,
            ..config.clone()
        },
    )
    .await
    .unwrap();
    let mut worker_config = Config {
        queue: config,
        ..Config::default()
    };
    worker_config.solver.time_limit_s = 2.0;

    surviving.enqueue(&entry("p-orphan")).await.unwrap();
    let taken = crashed
        .reserve()
        .await
        .unwrap()
        .expect("the doomed process takes it");
    assert_eq!(taken.entry.as_ref().unwrap().job.plan_id, "p-orphan");
    drop(crashed);

    tokio::time::sleep(Duration::from_millis(1100)).await;
    let leased = surviving
        .reserve()
        .await
        .unwrap()
        .expect("the survivor takes over");
    harmotrek_worker::worker::process(&surviving, &worker_config, &leased).await;

    let results = surviving.collect(10).await.unwrap();
    assert_eq!(results.len(), 1);
    assert_eq!(results[0].plan_id, "p-orphan");
    assert_eq!(surviving.depth().await.unwrap(), (0, 0, 0));
}

/// An envelope Redis hands back that cannot be decoded must not stall the queue: it has
/// no attempts field, so it is dead-lettered at once instead of being recovered and
/// retried forever through the worker loop.
#[tokio::test]
async fn an_undecodable_envelope_is_dead_lettered_at_once() {
    let (queue, mut connection, _guard) = open().await;
    let raw = "{not json at all";
    redis::cmd("RPUSH")
        .arg(queue_config().name)
        .arg(raw)
        .query_async::<()>(&mut connection)
        .await
        .unwrap();

    let _ = harmotrek_worker::worker::run_once(&queue, &worker_config()).await;

    assert_eq!(
        queue.depth().await.unwrap(),
        (0, 0, 1),
        "waiting, processing, dead"
    );
    let dead: Vec<String> = redis::cmd("LRANGE")
        .arg(queue_config().dead_name)
        .arg(0)
        .arg(-1)
        .query_async(&mut connection)
        .await
        .unwrap();
    assert_eq!(
        dead,
        vec![raw.to_string()],
        "the undecodable envelope is preserved verbatim"
    );
    assert!(queue.collect(10).await.unwrap().is_empty());
}

/// An envelope that decodes but names no plan is poison too: Gin could never route the
/// result, so it is dead-lettered rather than retried.
#[tokio::test]
async fn an_envelope_without_a_plan_id_is_dead_lettered_at_once() {
    let (queue, mut connection, _guard) = open().await;
    let raw = r#"{"job":{"plan_id":"","trip_id":"trip-1","instance":{}},"attempts":0}"#;
    redis::cmd("RPUSH")
        .arg(queue_config().name)
        .arg(raw)
        .query_async::<()>(&mut connection)
        .await
        .unwrap();

    let _ = harmotrek_worker::worker::run_once(&queue, &worker_config()).await;

    assert_eq!(queue.depth().await.unwrap(), (0, 0, 1));
}
