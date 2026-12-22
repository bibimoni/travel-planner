//! Solve queue: `BLMOVE` from the waiting list into a processing list, a lease per
//! taken entry, a visibility sweeper that returns entries whose lease ended (a crashed
//! worker loses nothing), and a dead-letter list for poison jobs.
//!
//! Same shape as the e-mail queue in Gin (`internal/platform/emailqueue.go`), so the
//! whole system has one queue idiom with two implementations.

use std::sync::Arc;
use std::time::{SystemTime, UNIX_EPOCH};

use redis::AsyncConnectionConfig;
use redis::Script;
use redis::aio::MultiplexedConnection;
use serde::{Deserialize, Serialize};
use tokio::sync::Mutex;

use crate::config::Queue as QueueConfig;

/// One entry of the waiting/processing list: the job plus its delivery attempts.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Entry {
    pub job: crate::contract::Job,
    #[serde(default)]
    pub attempts: u32,
}

/// A taken entry and the Redis value to acknowledge it with.
///
/// `entry` is `None` when the envelope does not decode. The raw value is kept either
/// way: an undecodable envelope has no `attempts` field to count against, so it cannot
/// be retried soundly and the caller dead-letters it at once.
#[derive(Debug, Clone)]
pub struct Leased {
    pub entry: Option<Entry>,
    pub raw: String,
}

#[derive(Clone)]
pub struct Queue {
    connection: MultiplexedConnection,
    /// The blocking take gets its own connection: a BLMOVE waiting on the shared one would
    /// hold up every ack and release queued behind it for up to `reserve_timeout_s`.
    blocking: Arc<Mutex<MultiplexedConnection>>,
    config: QueueConfig,
}

/// Moves every entry whose lease expired back to the waiting list. An entry with no lease
/// yet is adopted with a fresh one instead of re-queued: its worker may be between its
/// BLMOVE and its ZADD (which then overwrites this lease); if that worker crashed, the
/// adopted lease expires and the first loop returns the entry.
const RECOVER: &str = r#"
for _, value in ipairs(redis.call('ZRANGEBYSCORE', KEYS[2], '-inf', ARGV[1])) do
  if redis.call('LREM', KEYS[1], 1, value) == 1 then
    redis.call('ZREM', KEYS[2], value)
    redis.call('RPUSH', KEYS[3], value)
  end
end
for _, value in ipairs(redis.call('LRANGE', KEYS[1], 0, -1)) do
  if not redis.call('ZSCORE', KEYS[2], value) then
    redis.call('ZADD', KEYS[2], ARGV[2], value)
  end
end
return 0
"#;

const ACK: &str = r#"
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then redis.call('ZREM', KEYS[2], ARGV[1]) end
return 0
"#;

/// Re-queues (or dead-letters) a lease that was not acknowledged.
const RELEASE: &str = r#"
if redis.call('LREM', KEYS[1], 1, ARGV[1]) == 1 then
  redis.call('ZREM', KEYS[2], ARGV[1])
  redis.call('RPUSH', KEYS[3], ARGV[2])
end
return 0
"#;

impl Queue {
    pub async fn connect(url: &str, config: QueueConfig) -> Result<Queue, String> {
        let client = redis::Client::open(url).map_err(|e| format!("redis url: {e}"))?;
        // redis 1.x times out every response after 500ms by default; BLMOVE legitimately
        // waits `reserve_timeout_s`, so both connections keep the pre-1.0 "no timeout".
        let no_response_timeout = AsyncConnectionConfig::new().set_response_timeout(None);
        let connection = client
            .get_multiplexed_async_connection_with_config(&no_response_timeout)
            .await
            .map_err(|e| format!("redis connect: {e}"))?;
        let blocking = client
            .get_multiplexed_async_connection_with_config(&no_response_timeout)
            .await
            .map_err(|e| format!("redis connect: {e}"))?;
        Ok(Queue {
            connection,
            blocking: Arc::new(Mutex::new(blocking)),
            config,
        })
    }

    fn keys(&self) -> (String, String, String) {
        (
            self.config.name.clone(),
            self.config.processing_name.clone(),
            self.config.processing_times_name.clone(),
        )
    }

    /// Returns leases whose visibility timeout ran out to the waiting list.
    pub async fn recover(&self) -> Result<(), String> {
        let mut connection = self.connection.clone();
        let stale_before = now_ms().saturating_sub(self.config.visibility_timeout_s * 1000) as i64;
        Script::new(RECOVER)
            .key(self.config.processing_name.clone())
            .key(self.config.processing_times_name.clone())
            .key(self.config.name.clone())
            .arg(stale_before)
            .arg(now_ms() as i64)
            .invoke_async::<()>(&mut connection)
            .await
            .map_err(|e| format!("recover expired solve jobs: {e}"))
    }

    /// Takes at most one entry; `None` when the reserve timeout passed with an empty list.
    ///
    /// BLMOVE is issued as a plain command: inside a Lua script Redis never blocks, and an
    /// idle loop would spin. The lease is written right after; a crash in between is healed
    /// by `recover`, which adopts the unleased entry and returns it once that lease expires.
    pub async fn reserve(&self) -> Result<Option<Leased>, String> {
        self.recover().await?;
        let value: Option<String> = {
            let mut blocking = self.blocking.lock().await;
            redis::cmd("BLMOVE")
                .arg(&self.config.name)
                .arg(&self.config.processing_name)
                .arg("LEFT")
                .arg("LEFT")
                .arg(self.config.reserve_timeout_s)
                .query_async(&mut *blocking)
                .await
                .map_err(|e| format!("reserve solve job: {e}"))?
        };
        let Some(raw) = value else { return Ok(None) };
        let mut connection = self.connection.clone();
        redis::cmd("ZADD")
            .arg(&self.config.processing_times_name)
            .arg(now_ms() as i64)
            .arg(&raw)
            .query_async::<()>(&mut connection)
            .await
            .map_err(|e| format!("lease solve job: {e}"))?;
        let entry = serde_json::from_str(&raw).ok();
        Ok(Some(Leased { entry, raw }))
    }

    /// Removes a finished entry from the processing list.
    pub async fn acknowledge(&self, leased: &Leased) -> Result<(), String> {
        let mut connection = self.connection.clone();
        let (_, processing, times) = self.keys();
        Script::new(ACK)
            .key(processing)
            .key(times)
            .arg(&leased.raw)
            .invoke_async::<()>(&mut connection)
            .await
            .map_err(|e| format!("acknowledge solve job: {e}"))
    }

    /// Puts a failed entry back at the end of the waiting list, or on the dead-letter
    /// list once it reached `max_attempts`. An envelope that never decoded goes to the
    /// dead-letter list unchanged: nothing could read it, so no retry can.
    pub async fn release(&self, leased: &Leased, failed: bool) -> Result<(), String> {
        let mut destination = self.config.name.clone();
        let encoded = match &leased.entry {
            None => {
                destination = self.config.dead_name.clone();
                leased.raw.clone()
            }
            Some(current) => {
                let mut entry = current.clone();
                if failed {
                    entry.attempts += 1;
                    if entry.attempts >= self.config.max_attempts {
                        destination = self.config.dead_name.clone();
                    }
                }
                serde_json::to_string(&entry).map_err(|e| format!("encode job: {e}"))?
            }
        };
        let mut connection = self.connection.clone();
        let (_, processing, times) = self.keys();
        Script::new(RELEASE)
            .key(processing)
            .key(times)
            .key(destination)
            .arg(&leased.raw)
            .arg(encoded)
            .invoke_async::<()>(&mut connection)
            .await
            .map_err(|e| format!("release solve job: {e}"))
    }

    /// Pushes a job; used by tests and by the smoke script.
    pub async fn enqueue(&self, entry: &Entry) -> Result<(), String> {
        let encoded = serde_json::to_string(entry).map_err(|e| format!("encode job: {e}"))?;
        let mut connection = self.connection.clone();
        redis::cmd("RPUSH")
            .arg(&self.config.name)
            .arg(encoded)
            .query_async::<()>(&mut connection)
            .await
            .map_err(|e| format!("enqueue solve job: {e}"))
    }

    /// Publishes one solved job for Gin to collect (`contract::Output` JSON).
    pub async fn publish(&self, output: &crate::contract::Output) -> Result<(), String> {
        let encoded = serde_json::to_string(output).map_err(|e| format!("encode output: {e}"))?;
        let mut connection = self.connection.clone();
        redis::cmd("RPUSH")
            .arg(crate::RESULTS_NAME)
            .arg(encoded)
            .query_async::<()>(&mut connection)
            .await
            .map_err(|e| format!("publish solve output: {e}"))
    }

    /// Reads up to `max` published outputs (what Gin's collector does).
    pub async fn collect(&self, max: usize) -> Result<Vec<crate::contract::Output>, String> {
        let mut connection = self.connection.clone();
        let raw: Vec<String> = redis::cmd("LPOP")
            .arg(crate::RESULTS_NAME)
            .arg(max)
            .query_async(&mut connection)
            .await
            .map_err(|e| format!("collect solve output: {e}"))?;
        raw.iter()
            .map(|text| {
                serde_json::from_str(text).map_err(|e| format!("malformed solve output: {e}"))
            })
            .collect()
    }

    /// Entries waiting or in flight right now (tests and the smoke script).
    pub async fn depth(&self) -> Result<(i64, i64, i64), String> {
        let mut connection = self.connection.clone();
        let waiting: i64 = redis::cmd("LLEN")
            .arg(&self.config.name)
            .query_async(&mut connection)
            .await
            .map_err(|e| e.to_string())?;
        let processing: i64 = redis::cmd("LLEN")
            .arg(&self.config.processing_name)
            .query_async(&mut connection)
            .await
            .map_err(|e| e.to_string())?;
        let dead: i64 = redis::cmd("LLEN")
            .arg(&self.config.dead_name)
            .query_async(&mut connection)
            .await
            .map_err(|e| e.to_string())?;
        Ok((waiting, processing, dead))
    }
}

fn now_ms() -> u64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_millis() as u64)
        .unwrap_or(0)
}
