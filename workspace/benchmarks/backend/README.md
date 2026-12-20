# Backend benchmark on Kubernetes

Core services (`nginx`, `web`, `api`, `worker`, `postgres`, `redis`, `seaweedfs`) run in
namespace `harmotrek-core` on k3d. Monitoring (`alloy`, `tempo`, `prometheus`, `grafana`)
runs outside the measured quota in the `harmotrek-bench-monitoring` Compose project.

## Profiles

| Profile | Namespace CPU/memory quota | Fixed worker CPU/memory pool | Per worker at `WORKERS=2` |
| --- | --- | --- | --- |
| `profile-2` | 2 vCPU / 2 GiB | 400m / 768Mi | 200m / 384Mi |
| `profile-4` | 4 vCPU / 4 GiB | 800m / 1536Mi | 400m / 768Mi |
| `profile-6` | 6 vCPU / 6 GiB | 1200m / 2304Mi | 600m / 1152Mi |
| `profile-8` | 8 vCPU / 8 GiB | 1600m / 3072Mi | 800m / 1536Mi |

Every core-service and job container sets `requests = limits`. Each overlay adds a `ResourceQuota`
for the whole core namespace and a pod quota of 20, which also accommodates four workers.
The other replicas are fixed (1 api, 1 nginx/web/postgres/redis/seaweedfs), with no HPA.
Migrations, seeding, and terms jobs also run inside the quota.

`WORKERS` defaults to 2 and may be 1, 2, or 4. The deploy step divides the fixed worker
pool by that count, so changing concurrency does not increase the worker CPU/memory pool,
the non-worker resources, or the namespace quota. `profile-2` permits only 1 or 2 workers:
four would receive 192Mi each, below the approximately 216Mi observed for ALNS at n=60. Worker pods
are ordinary Kubernetes pods and may be scheduled on the same physical node; increasing
`WORKERS` does not imply additional physical nodes.

## Run

```sh
k3d cluster create harmotrek-bench --agents 1 --port "8088:80@loadbalancer" \
  --k3s-arg "--disable=traefik@server:0"

# Build custom images once, then import them into the cluster.
docker build -t harmotrek/api:bench ./server
docker build -t harmotrek/worker:bench ./worker
k3d image import -c harmotrek-bench harmotrek/api:bench harmotrek/worker:bench \
  harmotrek/postgres:19-postgis-pgvector harmotrek/web:local

./benchmarks/backend/scripts/run-profile.sh profile-2
WORKERS=1 ./benchmarks/backend/scripts/run-profile.sh profile-6
WORKERS=2 ./benchmarks/backend/scripts/run-profile.sh profile-6
WORKERS=4 ./benchmarks/backend/scripts/run-profile.sh profile-8
```

`run-profile.sh` validates the profile/worker combination, resets the monitoring stack,
deploys the profile, seeds one user/trip, runs the read and suggest k6 scenarios, and
writes k6 JSON plus per-service CSV to `benchmarks/backend/results/`. The read scenario
uses 5 VUs for 30 seconds (duration-based, with no fixed request count). Suggest defaults
to `SUGGEST_VUS=WORKERS` and 8 iterations per VU, producing 8, 16, or 32 requests for 1,
2, or 4 VUs respectively; its default maximum duration is 15 minutes. Override these with
`READ_VUS`, `READ_DURATION`, `SUGGEST_VUS`, `SUGGEST_ITERATIONS`, and `MAX_DURATION`.

The run ID is the profile name for two workers (for example, `profile-6`) and adds `-wN`
otherwise (for example, `profile-6-w1` or `profile-8-w4`). Per-run files use that ID:
`read-<run-id>.json/.log`, `suggest-<run-id>.json/.log`, `services-<run-id>.csv`,
`nginx-<run-id>.log`, `quota-<run-id>.json`, and `deployments-<run-id>.json`. The saved
deployment manifest retains worker replica and per-worker resource metadata. Seed
credentials use the distinct `/tmp/harmotrek-bench-env-<run-id>.json` path by default.

After each scenario, collection allows the OTLP/Alloy/spanmetrics pipeline to settle
(`TRACE_SETTLE_SECONDS`, default 8 s). Suggest additionally waits (60 attempts by default,
tunable with `WAIT_METRIC_ATTEMPTS`) until Prometheus has one API root span and one
`worker.solve` span for each completed request. An incomplete export fails the run instead
of silently reporting a partial trace window as service latency. Nginx collection reads plain
and gzip-rotated CRI log files from the pod's node, with `kubectl logs` as a fallback. If log
rotation could discard records before collection, stream `kubectl logs -f` into the run log
during the scenario and verify the read/suggest counts against k6's `http_reqs` count.

## Assistant SSE benchmark

The separate `streambench/` client measures the existing assistant SSE flow
(`POST /api/v1/trips/{trip_id}/system-requests`) through Nginx, including the internal
`suggest_itinerary` call and generated-text arrival. It records client-side TTFB,
first-event time, first valid plan result, TTFT, completion, text-stall gap, and word
throughput. It leaves the direct JSON `/plans/suggest` flow unchanged.

Because Nginx blocks `/internal/harness/*`, run a temporary port-forward from the host to
the benchmark API and start the isolated benchmark Harness with
`BENCH_API_URL=http://host.docker.internal:18080` via `scripts/assistant-harness.sh`.
The launcher verifies the 4 vCPU/4 GiB, two-worker layout and model availability; it never
changes the regular Compose Harness. See `streambench/README.md` and
`../../docs/benchmarking.md` for the exact commands and metric definitions.

## Concurrent-user load

`k6/load-users.js` models user load separately from the fixed-request benchmarks.
`SCENARIO=read-rate` uses k6's `constant-arrival-rate` executor for three 60 s points:
100 req/s (100 users, 1 read/s), 1,000 req/s (1,000 users, 1 read/s), and 167 req/s
(10,000 users, 1 read/60 s). `SCENARIO=suggest` uses 8, 16, 24, and 32 concurrent
`plans/suggest` requests around the worker-pool limit.

Results are consolidated in `results/load-read-rate-summary.csv` and
`results/load-suggest-summary.csv`; the raw per-level JSON files remain alongside them.

Recorded read results:

- 100 req/s: 5,948/5,948 HTTP 200, zero transport errors, p50 1.91 ms, p95 5.57 ms,
  p99 594.92 ms; 52 dropped iterations (achieved 99.13 req/s).
- 1,000 req/s: 59,888/59,888 HTTP 200, zero transport errors, p50 0.81 ms, p95 75.21 ms,
  p99 162.48 ms; 113 dropped iterations (achieved 998.10 req/s).
- 167 req/s: 9,858/9,859 HTTP 200, one transport EOF, p50 1.41 ms, p95 136.34 ms, p99
  1,210.72 ms; 162 dropped iterations (achieved 164.22 req/s).
- No HTTP 4xx/5xx or 429 occurred.

Recorded suggest results:

- 8 concurrent requests: 8/8 HTTP 200 (p50 37.79 s, p95 42.95 s).
- 16/24/32 concurrent requests: 8/8/10 HTTP 200; most others returned 503 after the
  60 s wait (p95 total 60.10/60.53/60.48 s).

VU traffic is not rate-limited: auth rate limits are only on authentication endpoints and
benchmark requests reuse a pre-login token. No LLM is called by either load scenario;
assistant SSE concurrency and external LLM limits are measured separately.

## Telemetry

- API: OTLP gRPC to Alloy (`http://host.k3d.internal:4317`); `otelgin` server spans plus
  GORM `postgres.*` and go-redis `redis.*` client spans only inside active requests.
- Worker: OTLP/HTTP JSON to Alloy (`http://host.k3d.internal:4318`), one `worker.solve`
  span linked to the API trace via the job's W3C `traceparent`.
- Alloy: OTLP receiver -> Tempo exporter + `otelcol.connector.spanmetrics` -> Prometheus
  remote write (`metrics_flush_interval = 2s`).
- Nginx: native `ngx_otel_module` spans exported over OTLP/gRPC to Alloy; W3C context is
  propagated to Gin, so the root trace contains Nginx, Gin, Postgres/Redis client calls and
  the worker. JSON access log `request_time` is retained for direct end-to-end measurements.
  The raw Tempo traces shown in the report appendix are saved as `results/trace-read.json`
  and `results/trace-suggest.json`; each run resets the live Tempo volume.
- Scenario separation: k6 sends `X-Bench-Scenario`; the API copies it to the server span
  as `bench.scenario`, which becomes a spanmetrics dimension.
