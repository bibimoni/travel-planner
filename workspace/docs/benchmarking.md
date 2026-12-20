Here is the full standalone procedure from the repo root:

```sh
cd /Users/distiled/Dev/travel-planner/workspace/main

# The scripts look for the workspace .env by default at ../../../../.env
# (i.e. ../workspace/.env in this repo layout). Override if needed:
export ENV_FILE=/Users/distiled/Dev/travel-planner/workspace/.env
```

## 1. Prerequisites

Needed on the host:

- Docker running
- `k3d`, `k6`, `kubectl`, `jq`, `htpasswd`
- `.env` with the usual secrets, including `GRAFANA_ADMIN_PASSWORD`

Example on macOS:

```sh
brew install k3d k6 jq
```

`.env` can start from the workspace `.env.example`; the benchmark needs the DB, Redis, S3, SMTP-ish and Grafana passwords configured there.

## 2. Build and import the custom images

```sh
docker build -t harmotrek/api:bench workspace/server
docker build -t harmotrek/worker:bench workspace/worker

# Only needed if these images are not already present locally.
docker build -t harmotrek/postgres:19-postgis-pgvector workspace/docker/postgres
docker build -t harmotrek/web:local workspace/frontend
```

Create the k3d cluster once:

```sh
k3d cluster delete harmotrek-bench 2>/dev/null || true
k3d cluster create harmotrek-bench \
  --agents 1 \
  --port "8088:80@loadbalancer" \
  --k3s-arg "--disable=traefik@server:0" \
  --wait
```

Import the custom images into the cluster:

```sh
k3d image import -c harmotrek-bench \
  harmotrek/api:bench \
  harmotrek/worker:bench \
  harmotrek/postgres:19-postgis-pgvector \
  harmotrek/web:local
```

Public images (`nginx`, `redis`, `seaweedfs`, `migrate`) are pulled by k3s from Docker Hub.

## 3. Run the backend benchmark

The resource profiles are `profile-2`, `profile-4`, `profile-6`, and `profile-8`, with
namespace CPU/memory quotas of 2 vCPU/2 GiB through 8 vCPU/8 GiB respectively. All
core-service and job containers set `requests = limits`; each profile has a pod quota of 20 and no
HPA. The core namespace's non-worker resources and quota stay fixed for a given profile.

Worker concurrency is independent of the profile. `WORKERS` defaults to 2, preserving the
original runs; 1, 2, and 4 are supported except that `profile-2` allows only 1 or 2. Four
workers there would each receive 192Mi, below the approximately 216Mi observed for ALNS at n=60.
The runner rejects that case as an explicit memory guard, not because Kubernetes imposes a
replica-count limit.
The worker Deployment is patched while scaled to zero and starts at `WORKERS` only after
seeding. Per-worker CPU and memory are the fixed profile pool divided by `WORKERS`:

| Profile | Total worker pool | 1 worker | 2 workers | 4 workers |
| --- | --- | --- | --- | --- |
| `profile-2` | 400m / 768Mi | 400m / 768Mi | 200m / 384Mi | 100m / 192Mi (rejected, memory guard) |
| `profile-4` | 800m / 1536Mi | 800m / 1536Mi | 400m / 768Mi | 200m / 384Mi |
| `profile-6` | 1200m / 2304Mi | 1200m / 2304Mi | 600m / 1152Mi | 300m / 576Mi |
| `profile-8` | 1600m / 3072Mi | 1600m / 3072Mi | 800m / 1536Mi | 400m / 768Mi |

Changing worker count repartitions this pool; it does not increase the runtime resource
budget. Kubernetes may schedule different worker pods on the same physical node, so this
dimension varies concurrency rather than claiming additional physical nodes.

```sh
./workspace/benchmarks/backend/scripts/run-profile.sh profile-2
./workspace/benchmarks/backend/scripts/run-profile.sh profile-4
WORKERS=1 ./workspace/benchmarks/backend/scripts/run-profile.sh profile-6
WORKERS=2 ./workspace/benchmarks/backend/scripts/run-profile.sh profile-6
WORKERS=4 ./workspace/benchmarks/backend/scripts/run-profile.sh profile-8
```

Each run:

1. Validates the profile and worker count, then resets the Alloy/Tempo/Prometheus/Grafana stack.
2. Deploys the core namespace with that resource quota and worker pool.
3. Runs migrate/seed/terms jobs and creates the benchmark user/trip/token before starting workers.
4. Runs k6:
   - `read`: 5 VUs for 30 s, duration-based with no fixed request count
   - `suggest`: `SUGGEST_VUS=WORKERS` VUs × 8 iterations per VU, with a 15-minute default maximum duration
5. Allows the OTLP export/spanmetrics pipeline to settle, verifies that all suggest requests
   have both API root and `worker.solve` spans, then collects k6 summaries, Nginx access-log
   latencies, and Prometheus span metrics. Collection fails rather than silently accepting a
   partial suggest trace window. `TRACE_SETTLE_SECONDS` defaults to 8 seconds and
   `WAIT_METRIC_ATTEMPTS` to 60.

The default suggest request totals are therefore 8 for one worker, 16 for two workers, and
32 for four workers. Useful overrides:

```sh
READ_VUS=3 READ_DURATION=15s \
SUGGEST_VUS=1 SUGGEST_ITERATIONS=2 MAX_DURATION=5m \
./workspace/benchmarks/backend/scripts/run-profile.sh profile-2
```

Other profiles:

```sh
./workspace/benchmarks/backend/scripts/run-profile.sh profile-6   # needs 6 GiB
./workspace/benchmarks/backend/scripts/run-profile.sh profile-8   # needs 8 GiB
```

If you change the k3d host port, set `BASE_URL` too, e.g. `BASE_URL=http://127.0.0.1:8089`.

## 4. Results

For `WORKERS=2`, the run ID remains the profile name (for example, `profile-2`); otherwise
it is `<profile>-wN` (for example, `profile-6-w1`). Every per-run JSON, log, CSV, quota,
and deployment filename uses this run ID:

- `read-<run-id>.json` and `.log`; `suggest-<run-id>.json` and `.log`
- `services-<run-id>.csv` (its first column is `run_id`, preserving worker association)
- `nginx-<run-id>.log`
- `quota-<run-id>.json` and `deployments-<run-id>.json`

The deployment JSON preserves the final worker replica count and per-worker resource
requests/limits. The benchmark seed file defaults to the non-colliding path
`/tmp/harmotrek-bench-env-<run-id>.json`.

Backend results:

```sh
cat workspace/benchmarks/backend/results/overall.csv
cat workspace/benchmarks/backend/results/services-profile-2.csv
cat workspace/benchmarks/backend/results/services-profile-6-w1.csv
```

Regenerate `overall.csv` from all recognized read/suggest k6 JSON files, including default
and `-wN` runs, any time with:

```sh
./workspace/benchmarks/backend/scripts/summarize-results.sh
```

An unsuffixed result is interpreted as two workers. The summary is sorted numerically by
profile and worker count, with `read` before `suggest`, and has this schema:

```text
profile,workers,scenario,requests,rps,error_rate,p50_ms,p95_ms,p99_ms,avg_ms,min_ms,max_ms
```

## 5. Run the solver benchmark separately

```sh
cargo build --release --manifest-path workspace/benchmarks/solver/Cargo.toml

BIN=workspace/benchmarks/solver/target/release/harmotrek-solver-bench
OUT=workspace/benchmarks/results

$BIN --instances workspace/benchmarks/instances/pilot \
  --method greedy --repeats 3 --time-limit 3600 \
  --out "$OUT/solver-pilot-greedy.csv"

$BIN --instances workspace/benchmarks/instances/pilot \
  --method local --repeats 3 --time-limit 3600 \
  --out "$OUT/solver-pilot-local.csv"

$BIN --instances workspace/benchmarks/instances/pilot \
  --method alns --repeats 3 --time-limit 3600 \
  --out "$OUT/solver-pilot-alns.csv"

$BIN --instances workspace/benchmarks/instances/small \
  --method exact --repeats 10 --time-limit 60 \
  --out "$OUT/solver-small-exact.csv"
```

The checked-in aggregate used by the report is:

```text
workspace/benchmarks/results/solver-summary.csv
```

## 6. Assistant streaming measurement (separate from k6)

Direct `POST /api/v1/trips/{trip_id}/plans/suggest` returns one complete JSON plan and
runs the solver without an LLM; it is not an SSE endpoint. Assistant streaming is measured
separately on the existing AG-UI endpoint `POST /api/v1/trips/{trip_id}/system-requests`,
where the configured LLM can call `suggest_itinerary` internally.

Nginx intentionally returns 404 for `/internal/harness/*`. The external benchmark Harness
therefore uses a temporary direct port-forward to the benchmark API for its outbound claim
traffic, while user-facing SSE requests still go through the public Nginx entry point:

```sh
# Keep this running while the external benchmark Harness is active:
kubectl -n harmotrek-core port-forward --address 0.0.0.0 svc/api 18080:8080

ENV_FILE=/Users/distiled/Dev/travel-planner/workspace/.env \
  ./workspace/benchmarks/backend/scripts/assistant-harness.sh up
# Check configured (nonsecret) runtime details and stop it after measurements:
./workspace/benchmarks/backend/scripts/assistant-harness.sh status
./workspace/benchmarks/backend/scripts/assistant-harness.sh down
```

The launcher runs a separate container with `harmotrek.benchmark=assistant-harness`;
it does not modify the regular Compose Harness. It validates the core profile/worker
budget, sets the configured model id `deepseek-v4.1-flash`, and verifies that the model is
available from the LLM gateway before accepting work.

Run the streaming probe for a fresh trip (use a new trip per sample to avoid growing
conversation history):

```sh
cd workspace/benchmarks/backend/streambench
go test ./...
# Store the access token privately; never include it in artifacts.
TOKEN_FILE=$(mktemp); chmod 600 "$TOKEN_FILE"
jq -r '.token' /tmp/harmotrek-bench-env-assistant.json > "$TOKEN_FILE"
go run . --base-url http://127.0.0.1:8088 --token-file "$TOKEN_FILE" \
  --trip-id "$(jq -r '.trip_id' /tmp/harmotrek-bench-env-assistant.json)" \
  --model-id deepseek-v4.1-flash --run-id assistant-sse-01 --iterations 1 \
  --answers-file sample-answers.json --out-dir ../results --phase-timeout 300s
rm -f "$TOKEN_FILE"
```

See `workspace/benchmarks/backend/streambench/README.md` for the exact metric definitions.
The recorded results are `results/assistant-sse.csv` (two HTTP stages per workflow) and
`results/assistant-sse-summary.csv` (p50/p95 over the ten fresh-trip samples).

## 7. Concurrent-user load levels

The separate `k6/load-users.js` script measures user load without changing the original
fixed-request benchmark files. `SCENARIO=read-rate` uses k6's `constant-arrival-rate`
executor, so requests are evenly paced (no manual sleep). User counts are load equivalents
derived from request rate and the stated read frequency; they are not the number of VUs launched
by k6. Three load points are recorded at 60 s each:

- 100 req/s: 100 users each reading once per second
- 1,000 req/s: 1,000 users each reading once per second
- 167 req/s: 10,000 users each reading once per 60 s

`SCENARIO=suggest` uses one `plans/suggest` request per VU, at 8, 16, 24 and 32
concurrent requests; these levels probe behavior around the observed worker-pool queueing range
without assuming a maximum capacity.

```sh
k6 run \
  -e BASE_URL=http://127.0.0.1:8088 -e TOKEN="$(cat /tmp/harmotrek-bench-load-token)" \
  -e TRIP_ID="$(jq -r '.trip_id' /tmp/harmotrek-bench-env-load.json)" \
  -e SCENARIO=read-rate -e RATE=1000 -e DURATION=60s \
  -e PRE_VUS=100 -e MAX_VUS=1000 \
  -e SUMMARY_OUT=workspace/benchmarks/backend/results/load-read-rate-1000.json \
  workspace/benchmarks/backend/k6/load-users.js
# Suggest: SCENARIO=suggest VUS=8|16|24|32 ITERATIONS=1 REQUEST_TIMEOUT=90s
```

Consolidated results are in `results/load-read-rate-summary.csv` and
`results/load-suggest-summary.csv`, with raw JSON files alongside them.

Recorded read results (`constant-arrival-rate`, 60 s):

- 100 req/s: 5,948/5,948 HTTP 200, zero transport errors, p50 1.91 ms, p95 5.57 ms,
  p99 594.92 ms; 52 of 6,000 scheduled iterations dropped (achieved 99.13 req/s).
- 1,000 req/s: 59,888/59,888 HTTP 200, zero transport errors, p50 0.81 ms, p95 75.21 ms,
  p99 162.48 ms; 113 of 60,000 dropped (achieved 998.10 req/s).
- 167 req/s (10,000 users at 1 read/60 s): 9,858/9,859 HTTP 200, one transport EOF, p50
  1.41 ms, p95 136.34 ms, p99 1,210.72 ms; 162 of 10,020 dropped (achieved 164.22 req/s).
- No HTTP 4xx/5xx or 429 occurred at any level. The read path does not call workers or
  the LLM.

Recorded suggest results with two 400m-CPU worker pods:

- 8 concurrent requests: 8/8 HTTP 200, p50 37.79 s, p95 42.95 s.
- 16/24/32 concurrent requests: 8/8/10 HTTP 200; most others returned 503 after the 60 s
  wait (p50 42.53/60.35/60.46 s, p95 60.10/60.53/60.48 s). These runs do not establish
  the pool's maximum capacity; within this 60 s wait window, most requests above the
  8-request level fail or time out.

VU traffic is not rate-limited: auth rate limits apply only to authentication endpoints,
and benchmark requests reuse a pre-login token. No LLM is called by either load scenario.
The assistant SSE probe runs separately and sequentially; it does not measure SSE
concurrency or external LLM rate limits.

## 8. Inspect monitoring while it runs

- Grafana: `http://127.0.0.1:3001`
- Prometheus: `http://127.0.0.1:9091`
- Tempo: `http://127.0.0.1:3200`

Grafana uses the admin password from `GRAFANA_ADMIN_PASSWORD` in `.env`.

## 9. Teardown

```sh
k3d cluster delete harmotrek-bench
docker compose --env-file "$ENV_FILE" \
  -f workspace/benchmarks/backend/monitoring/docker-compose.yaml \
  down -v
```

Note: `run-profile.sh` overwrites result files for the same run ID on each run, without
overwriting another worker-count variant. The monitoring stack resets for every run and
keeps only the latest run's Prometheus data, while per-run CSV/JSON files remain on disk.
