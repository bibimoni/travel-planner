//! Minimal OTLP/HTTP trace export for one solver job.
//!
//! The worker receives Gin's W3C `traceparent` in the job, emits one `worker.solve` span
//! under that trace, and posts OTLP JSON to Alloy. A missing endpoint or failed export
//! never affects job processing.

use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{SystemTime, UNIX_EPOCH};

use serde_json::json;
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::TcpStream;

use crate::contract::Job;

static COUNTER: AtomicU64 = AtomicU64::new(1);

pub async fn emit_solve_span(
    job: &Job,
    started: SystemTime,
    finished: SystemTime,
    status: &str,
    method: &str,
    wall_time_s: f64,
) -> Result<(), String> {
    let endpoint = std::env::var("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT")
        .or_else(|_| std::env::var("OTEL_EXPORTER_OTLP_ENDPOINT"))
        .unwrap_or_default();
    let endpoint = endpoint.trim().to_string();
    if endpoint.is_empty() {
        return Ok(());
    }
    let (host_port, path) = parse_endpoint(&endpoint)?;
    let (trace_id, parent_span_id) =
        parse_traceparent(&job.traceparent).unwrap_or_else(|| (random_hex(16), String::new()));
    let span_id = random_hex(8);
    let start_ns = unix_nanos(started);
    let end_ns = unix_nanos(finished);
    let span = json!({
        "traceId": trace_id,
        "spanId": span_id,
        "parentSpanId": parent_span_id,
        "name": "worker.solve",
        "kind": 1,
        "startTimeUnixNano": start_ns.to_string(),
        "endTimeUnixNano": end_ns.to_string(),
        "attributes": [
            {"key": "plan_id", "value": {"stringValue": job.plan_id}},
            {"key": "status", "value": {"stringValue": status}},
            {"key": "method", "value": {"stringValue": method}},
            {"key": "wall_time_s", "value": {"doubleValue": wall_time_s}},
            {"key": "bench.scenario", "value": {"stringValue": "suggest"}}
        ]
    });
    let body = json!({
        "resourceSpans": [{
            "resource": {"attributes": [
                {"key": "service.name", "value": {"stringValue": "harmotrek-worker"}}
            ]},
            "scopeSpans": [{
                "scope": {"name": "harmotrek-worker"},
                "spans": [span]
            }]
        }]
    })
    .to_string();
    post_otlp(&host_port, &path, &body).await
}

fn parse_endpoint(endpoint: &str) -> Result<(String, String), String> {
    let rest = endpoint
        .strip_prefix("http://")
        .ok_or_else(|| format!("unsupported OTLP endpoint: {endpoint}"))?;
    let (host_port, path) = match rest.split_once('/') {
        Some((host_port, path)) => (host_port, format!("/{path}")),
        None => (rest, "/v1/traces".to_string()),
    };
    if host_port.is_empty() {
        return Err("OTLP endpoint has no host".into());
    }
    let path = if path == "/" {
        "/v1/traces".to_string()
    } else {
        path
    };
    Ok((host_port.to_string(), path))
}

async fn post_otlp(host_port: &str, path: &str, body: &str) -> Result<(), String> {
    let mut stream = TcpStream::connect(host_port)
        .await
        .map_err(|e| format!("connect OTLP endpoint {host_port}: {e}"))?;
    let request = format!(
        "POST {path} HTTP/1.1\r\nHost: {host_port}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{body}",
        body.len()
    );
    stream
        .write_all(request.as_bytes())
        .await
        .map_err(|e| format!("write OTLP request: {e}"))?;
    let mut response = [0u8; 256];
    let _ = stream.read(&mut response).await;
    Ok(())
}

fn parse_traceparent(raw: &str) -> Option<(String, String)> {
    let parts: Vec<&str> = raw.trim().split('-').collect();
    if parts.len() != 4 || parts[0] != "00" || parts[3].len() != 2 {
        return None;
    }
    let trace_id = parts[1];
    let parent = parts[2];
    if trace_id.len() != 32 || parent.len() != 16 {
        return None;
    }
    if !trace_id.bytes().all(|b| b.is_ascii_hexdigit())
        || !parent.bytes().all(|b| b.is_ascii_hexdigit())
    {
        return None;
    }
    if trace_id.bytes().all(|b| b == b'0') || parent.bytes().all(|b| b == b'0') {
        return None;
    }
    Some((trace_id.to_ascii_lowercase(), parent.to_ascii_lowercase()))
}

fn random_hex(bytes: usize) -> String {
    let mut state = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos() as u64)
        .unwrap_or(1)
        ^ COUNTER.fetch_add(1, Ordering::Relaxed);
    let mut out = String::with_capacity(bytes * 2);
    while out.len() < bytes * 2 {
        state ^= state << 13;
        state ^= state >> 7;
        state ^= state << 17;
        out.push_str(&format!("{state:016x}"));
    }
    out.truncate(bytes * 2);
    if out.bytes().all(|b| b == b'0') {
        out.replace_range(0..1, "1");
    }
    out
}

fn unix_nanos(time: SystemTime) -> u128 {
    time.duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos())
        .unwrap_or(0)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_valid_traceparent_and_rejects_zero_ids() {
        assert_eq!(
            parse_traceparent("00-0123456789abcdef0123456789abcdef-0123456789abcdef-01"),
            Some((
                "0123456789abcdef0123456789abcdef".into(),
                "0123456789abcdef".into()
            ))
        );
        assert!(
            parse_traceparent("00-00000000000000000000000000000000-0123456789abcdef-01").is_none()
        );
        assert!(parse_traceparent("").is_none());
    }

    #[test]
    fn parses_otlp_http_endpoint() {
        assert_eq!(
            parse_endpoint("http://host.k3d.internal:4318").unwrap(),
            ("host.k3d.internal:4318".into(), "/v1/traces".into())
        );
        assert_eq!(
            parse_endpoint("http://host:4318/v1/traces").unwrap(),
            ("host:4318".into(), "/v1/traces".into())
        );
    }
}
