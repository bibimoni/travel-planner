# Single-server deployment

This deployment runs the web app, Gin API, PostgreSQL, Redis, Rust solver workers, the Hoàn Kiếm
seed job, Ollama embedding server, Nginx, Synapse, monitoring, and the OpenShell-provisioned Harness on one Docker host.
Only Nginx is public. The Harness has no listener: it claims runs and posts events to Gin outbound
from its OpenShell sandbox.

```text
browser ── Nginx ── Gin ── Redis/PostgreSQL
             │        ▲ │    │
             │        │ │    └── /v1/embeddings ── Ollama (bge-m3)
             │        │ └─────── Rust worker replicas
             └── web   └── claim/events/status ── sandboxed Harness ── LLM
```

## Prerequisites

- A Linux x86_64 or aarch64 server with Docker Engine and Compose v2 (`docker compose version`).
  Docker Desktop on macOS also works for local deployment. The OpenShell provisioner has pinned
  CLI checksums for those two architectures only. The pinned Ollama image publishes both linux/amd64
  and linux/arm64, and its arm64 image was pulled and executed on the target described below.
- A Docker socket at `/var/run/docker.sock`. OpenShell creates sibling Harness/supervisor
  containers, so the gateway needs that socket; it does not run as a privileged container.
- Enough disk for Go/Rust/Node builds and the PostgreSQL, Redis, Synapse, and monitoring volumes.
- TCP port 80 free for Nginx. Grafana additionally binds `127.0.0.1:${GRAFANA_HTTP_PORT:-3000}`; Mailpit, when explicitly
  started for local smoke tests, binds `127.0.0.1:8025`.
- Outbound access to the image registries, GitHub (the pinned OpenShell CLI download), and the LLM.
- For the smoke script: Python 3.10+ and Docker Compose on `PATH`. No Python packages are needed.

The checked-in Nginx server is HTTP-only. Put it behind the server's TLS terminator, or add a
`listen 443 ssl` server and mount its certificate before exposing it to the Internet. Do not expose
OpenShell's loopback-only ports 8080/8081, PostgreSQL, Redis, the API, or sandbox containers.

## Environment and secrets

From `workspace/`:

```sh
cp .env.example .env
chmod 600 .env
# Edit .env, then validate the fully interpolated Compose model without printing it.
docker compose config --quiet
```

`.env` is ignored by Git and is the only file that receives secrets. Generate each independent
secret with `openssl rand -hex 32`; do not reuse `change-me`, a password, or one secret in another
setting. In particular, `AGENT_RUN_TOKEN_SECRET` and `HARNESS_SERVICE_TOKEN` have different trust
boundaries and must differ.

| Variable | Required | Purpose |
| --- | --- | --- |
| `APP_ENVIRONMENT` | yes | Use `production` on a server; `development` enables Gin debug/CORS and Swagger. |
| `AUTH_ACCESS_TOKEN_SECRET` | yes | Gin user access-token HS256 secret. |
| `AGENT_RUN_TOKEN_SECRET` | yes | Gin's short-lived, per-run tool/event token secret. |
| `HARNESS_SERVICE_TOKEN` | yes | Shared secret accepted only on the Harness claim route. |
| `POSTGRES_PASSWORD` | yes | PostgreSQL superuser, used by initial provisioning. |
| `HARMOTREK_MIGRATOR_PASSWORD` | yes | Migration role password. |
| `HARMOTREK_API_PASSWORD` | yes | Runtime API/seed database role password. |
| `SYNAPSE_DB_PASSWORD` | yes | Synapse database role password. |
| `MONITOR_DB_PASSWORD` | yes | Monitoring database role password. |
| `REDIS_PASSWORD` | yes | Redis and all queue clients. |
| `SYNAPSE_REGISTRATION_SHARED_SECRET`, `SYNAPSE_MACAROON_SECRET_KEY`, `SYNAPSE_FORM_SECRET` | yes | Synapse secrets. |
| `MATRIX_JWT_SECRET` | yes | HS256 secret shared by Gin and Synapse. |
| `S3_ACCESS_KEY`, `S3_SECRET_KEY` | yes | SeaweedFS S3 credentials used by Gin. |
| `GRAFANA_ADMIN_PASSWORD` | yes | Local Grafana administrator password. |
| `AUTH_SECRET` | yes | Auth.js/Next.js secret. |
| `AUTH_GOOGLE_ID`, `AUTH_GOOGLE_SECRET` | optional | Google sign-in; leave empty to disable it. |
| `LLM_BASE_URL`, `LLM_API_KEY` | yes | OpenAI-compatible LLM endpoint and real key; also used by Gin's free-text tag interpreter. |
| `EMBEDDING_API_KEY` | optional | Bearer key only if a replacement embeddings endpoint requires one; local Ollama needs none. |
| `TOMTOM_API_KEY` | optional | Live traffic for the next chặng of a running trip; without it travel times stay estimates. |
| `SMTP_HOST`, `SMTP_USERNAME`, `SMTP_PASSWORD` | deployment-dependent | External SMTP; the default host is the local `mailpit` service. |

`SMTP_HOST` may be added to `.env`; `smtp.port` and the sender address are non-secret settings in
`config/api/config.yaml`. Local registration smoke tests use Mailpit and need no SMTP credentials.
For local LLM credentials, the repository convention is to source `~/.zshrc` and copy
`$BIOTURING_LLM_URL`/`$BIOTURING_LLM_TOKEN` into the two LLM entries without committing or logging
them.

The current OpenShell policy supports an HTTPS LLM on port 443 and a `/v1/**` provider path. For a
different port or base path, change both `config/openshell/policy.yaml` and `llm-profile.yaml`, then
recreate the sandbox as described below. Non-secret application limits stay in
`config/<service>/config.yaml`, not in source code or `.env`.

Database passwords are consumed by PostgreSQL's first-boot scripts. Changing them in `.env` does not
rotate an existing database role; rotate roles explicitly during maintenance. The one-shot
`postgres-extensions` service uses the superuser password on every Compose start to install pgvector
before the least-privilege migrator runs; this also upgrades an existing volume, because PostgreSQL
first-boot scripts do not rerun there. For externally managed Postgres, a superuser must run
`CREATE EXTENSION IF NOT EXISTS vector;` in the HarmoTrek database before migration 000011. Never run
`down -v` against a deployment whose data must survive.

## Cold start

Run exactly one OpenShell gateway per Docker daemon. Check before the first start:

```sh
docker ps --filter ancestor=quay.io/ai-openshell/gateway:0.1.12
```

If another installation owns a gateway on this socket, coordinate with that owner: two gateways can
stop one another's sandboxes. Separate test projects must share the existing gateway and use unique
sandbox/provider/config-volume names rather than starting a competing gateway.

Then start everything from `workspace/`:

```sh
docker compose up -d --build
docker compose ps -a
docker compose logs --no-color postgres-extensions migrate seed embedding-init embedding-backfill openshell-provision
```

Expected steady state:

- long-running services are `running` (healthy where a healthcheck exists), including `embedding`
  and two `worker` replicas by default;
- `postgres-extensions`, `migrate`, `seed`, `embedding-init`, `embedding-backfill`, `harness-image`,
  `harness-config`, `openshell-init`, and `openshell-provision` are one-shot jobs with exit code 0;
- the provisioner has imported the LLM profile/provider and created one Ready Harness sandbox;
- OpenShell's sandbox and supervisor are sibling Docker containers, so they also appear in
  `docker ps`, not as ordinary long-running Compose services.

`seed` is idempotent by OSM id. The provisioner is also idempotent: an existing profile, provider,
or sandbox is left alone. It gives the real LLM key only to OpenShell's provider store; the Harness
receives an `openshell:resolve:*` placeholder. Its rendered policy permits only the LLM host and
Gin's fixed private Compose address.

Check the sandbox and its isolation with the bundled OpenShell CLI container or an installed
OpenShell 0.1.12 CLI. With an installed CLI:

```sh
OPENSHELL_SMOKE_SECONDS=45 tools/openshell-smoke.sh
```

Do not start the `dev` profile for the production check: its plain Harness container is a local
fallback and would compete for runs with the real sandbox.

## Full-stack smoke through Nginx

Use a disposable deployment with a real `LLM_API_KEY`. The smoke script starts Mailpit only when it
is not already running, stops only a Mailpit it started, inserts a disposable terms version, then
uses public HTTP APIs to register a unique user and create a chuyến đi. It then:

1. verifies `POST /internal/harness/runs/claim` through Nginx returns **404**;
2. asks one free question through Nginx and requires a completed, non-empty LLM answer;
3. asks for a two-day Hoàn Kiếm plan, requires a `suggest_itinerary` tool result from the real Rust
   worker, and prints both user/assistant transcripts;
4. keeps that solver-produced plan and verifies it in the kept-plan list.

```sh
python3 tools/full-stack-smoke.py --self-test
python3 tools/full-stack-smoke.py
# For an isolated local port override:
SMOKE_BASE_URL=http://127.0.0.1:18080 \
SMOKE_MAILPIT_URL=http://127.0.0.1:18025 \
python3 tools/full-stack-smoke.py
```

The script inherits `COMPOSE_PROJECT_NAME` and `COMPOSE_FILE`, so the same isolated Compose project
and overrides used for `up` must be present in its environment. It creates persistent smoke rows;
do not run it on a production database unless those rows are acceptable. Record `docker compose ps
-a` afterward. A clean disposable deployment may then be removed by its owner with
`docker compose down`; add `-v` only when its database and other volumes are intentionally
 disposable.

## Harness transport and runtime configuration

There is no Gin → Harness HTTP client and no Harness port to publish:

- claim: `POST /internal/harness/runs/claim`, Bearer `HARNESS_SERVICE_TOKEN` only;
- events/status: `/internal/harness/runs/:run_id...`, that run's Bearer token only;
- Nginx explicitly returns 404 for `/internal/harness/*`, and Gin has no published host port;
- a claimed Pi child is killed on completion, 410, cancellation, or its deadline.

A general `ask_user` tool handles clarification, fixed choices, and confirmations without a blocking Pi dialog. Its run still ends `completed`; `result.pending_question` and the persisted `tool_calls` in `GET /api/v1/trips/{trip_id}/system-requests` let a browser rebuild the form after reload. The form answers through the same streaming endpoint:

```json
{"answer":{"tool_call_id":"call-id","answers":{"budget_vnd":2000000}}}
```

Gin validates every answer against the stored question (`text`, `integer`, `vnd`, `number`, `date`, `time`, `choice`, `multi_choice`, `confirm`, or `place`), replays the assistant call and tool result, and returns `409 QUESTION_CLOSED` for stale, duplicate, or another sender's question. Typing a normal request instead closes the form with every question in `skipped`. Form state lives in existing request/tool rows, not in a new request status or table. A plan review is one Gin-shaped `form` with every value pre-filled and labelled by source, which Gin asks itself (the run pauses on the `suggest_itinerary` result, and the question id is that call's id plus `-form`); its answer resumes `suggest_itinerary` with `check: false` and Gin confirms that answer run, while a chat edit forces a new check and updated form. The confirmed input and its note fingerprint are stored in the system request's existing JSON result for reuse until those notes change. The maximum questions per call is `agent.ask_user.max_questions` in `config/harness/config.yaml`.

Harness model, run timeout, concurrency, tool cap, retry/cancel/flush/HTTP intervals are in
`config/harness/config.yaml`. Gin's claim wait/timeout, liveness TTL, queue lease, run timeout, and
run-token TTL are in `config/api/config.yaml`. Keep Gin's run timeout below the token TTL, the queue
lease above the run timeout, and the Harness HTTP timeout above Gin's claim long-poll. A solver
wait exceeding `plans.suggest_timeout` is `ASSISTANT_UNAVAILABLE` (lỗi), not `NO_FEASIBLE_PLAN`.

Gin's `agent.context` block controls the five-block input ceiling, compaction threshold, recent/raw-tool
windows, and summary cap. At API boot Gin reads `SYSTEM.md` and `models.json` through its read-only
Harness config mount and requires `compact_at_tokens < max_input_tokens < contextWindow - maxTokens`
and `keep_recent_tokens < compact_at_tokens`. Harness `max_run_tokens` caps summed input/output usage;
summaries use the same model but no tools and the standalone `COMPACT.md` prompt.

After changing `SYSTEM.md`, `COMPACT.md`, `models.json`, skills, or Harness config, refresh the named config
volume and recreate only this deployment's sandbox. Without a host CLI, use the pinned CLI already
in the provisioner image:

```sh
docker compose up -d --force-recreate harness-config
docker compose run --rm --no-deps --entrypoint openshell openshell-provision \
  --gateway-endpoint http://host.docker.internal:8080 sandbox delete harmotrek-harness
docker compose up -d --force-recreate openshell-provision
```

For a non-default sandbox name, replace `harmotrek-harness` everywhere. Recreating only the Compose
provisioner does not replace an existing sandbox; that is why the delete step is necessary.

## Embeddings, tags and model changes

**Decision: Ollama, because TEI is not practically pullable by this host's Docker builder.** The
target is an arm64 Mac (`uname -m` and Docker Server both report `arm64`). TEI's current deployment
table publishes `cpu-arm64-1.10.0` for CPU/aarch64, and its GHCR manifest was inspected directly: it
contains a `linux/arm64` image and documents OpenAI-compatible endpoints. The older `cpu-1.8`/`1.8`
manifests are amd64-only. Nevertheless, both the normal build and a build with an isolated empty
`DOCKER_CONFIG` failed fetching that TEI image from GHCR with `denied`. By contrast,
`docker pull --platform linux/arm64 ollama/ollama:0.40.22` succeeded at digest
`sha256:a61a8fd395dbb931cc8cb1b5da7a2510746575c87113fdc45b647ee59ef7f808`, and the image's
`ollama --version` executed and reported client 0.12.6. Ollama is therefore the ticket's documented
fallback, not a claim that TEI lacks an arm64 build.

Compose runs Ollama's `bge-m3` package of the pre-trained `BAAI/bge-m3` model. After Ollama is
healthy, the one-shot `embedding-init` reads the model id from `config/api/config.yaml` and pulls it,
so Compose does not keep a second model setting; the API waits for this step. The API uses
`embedding.base_url: http://embedding:11434/v1`, `embedding.model: bge-m3`, and
`embedding.dimensions: 1024`. The dimension is also a migration fact: changing to a differently sized
model requires a new vector-column migration, not just a YAML edit. Model files are downloaded only
by `embedding-init` into the `embedding-data` named volume on a real deployment; no model/cache
directory is checked into Git, and tests never download one.

Migration 000011 adds model names and pgvector values for places, global sở thích and trip
requirements. Places also store configured tags. Preference/requirement text goes through the
configured OpenAI-compatible interpreter, whose result is filtered to the same tag whitelist and
configured weight range before storage. `embedding.interpreter.model` is non-secret config; Compose
gets its endpoint and key from `LLM_BASE_URL`/`LLM_API_KEY`. Request-time planning does not call either
service.

The API consumes a bounded Redis list with processing leases, configured attempts and a dead-letter
list. A committed place seed/revision, preference free-text change or requirement free-text change
enqueues work; queue failure is logged and never rolls back the committed write. On startup the API
also drains rows whose `embedding_model` differs from the configured model. Therefore changing the
model means changing `embedding.model`, recreating `embedding-init`, `embedding-backfill` and `api`,
and letting the backfill finish; vectors remain stamped with their old model until replaced.

The one-shot `embedding-backfill` does this after seed on normal Compose startup. To run the same
backfill by hand:

```sh
# Against Compose services and the deployed config:
docker compose up -d --build embedding
docker compose up --build --exit-code-from embedding-init embedding-init
docker compose up --build --exit-code-from embedding-backfill embedding-backfill

# Against a locally configured Postgres/Redis and an OpenAI-style fake or real endpoint:
cd server
make backfill-embeddings
```

The Make target reads database/Redis secrets from `server/.env`; endpoint overrides use
`HARMOTREK_EMBEDDING__BASE_URL`, `HARMOTREK_EMBEDDING__INTERPRETER__BASE_URL`, and their optional
API-key environment variables. Its seed import is idempotent and its stale-row paging respects queue
capacity. Integration tests exercise this same backfill against fake embeddings/interpreter servers,
Compose Postgres/Redis and all 61 seed places; no live LLM is a test dependency.

## Repairing the chat rooms

After a long Synapse outage a room can differ from its group. This one-shot command, shipped in the
API image, repairs the rooms of all trips, ended and archived ones included: members, display names,
room name and read-only state. Run it while `api` and `synapse` are up:

```sh
docker compose exec api /api-reconcile-rooms
```

It continues past a room it cannot repair, lists every failure by trip id and then exits non-zero.
Rooms nobody has created yet are skipped. It is safe to run again; do so if a group changed while it
was running. A trip without active members is reported and its room is left alone.

The adapter also has a live test, skipped unless these variables name a disposable Synapse whose
server name is `harmotrek.local`:

```sh
cd server
TEST_SYNAPSE_URL=http://localhost:8008 TEST_SYNAPSE_JWT_SECRET=... TEST_SYNAPSE_REGISTRATION_SECRET=... \
  go test -count=1 -run TestLiveSynapse ./internal/platform
```

## Browser journey on a real stack

`tools/e2e-stack.sh` runs a separate copy of the stack: project `harmotrek-e2e`, its own images,
subnet, volumes and generated secrets, on loopback ports 18080 (web) and 18025 (mail). It leaves out
the Harness, OpenShell, embeddings and monitoring, so nothing calls a model.

```sh
tools/e2e-stack.sh up                          # build, start, wait
cd frontend && pnpm install && pnpm exec playwright install chromium   # first time only
pnpm e2e                                       # several people, each in their own browser
cd .. && tools/e2e-stack.sh stop               # pause; `up` continues with the same data
tools/e2e-stack.sh down                        # remove containers, volumes and secrets
```

The journey stops and restarts Synapse, so do not share the stack while it runs. Screenshots go to
`.e2e/screenshots/`, which Git ignores. Several runs within a few minutes can hit the sign-in limits.

## Logs, metrics and distributed traces

The normal Compose network runs Alloy, Loki, Tempo, Prometheus and Grafana. It retains the
existing cAdvisor/Postgres/Redis/Synapse/SeaweedFS metrics and Docker-container log collection;
Tempo adds distributed traces rather than replacing those signals.

- Nginx uses the matching `nginx:1.30.9-alpine-otel` image and its native `ngx_otel_module`.
  It creates root spans, propagates W3C Trace Context through `traceparent`, and records
  `request_id`, `trace_id` and `span_id` in JSON access logs. Its method-only span names avoid
  making a Prometheus series for every chuyến đi UUID; native HTTP attributes retain the URL.
- Gin accepts the W3C context, creates route-template server spans, and instruments GORM
  Postgres and go-redis calls within request contexts. Its OTLP gRPC exporter sends to
  `alloy:4317`.
- Rust worker joins the same trace from the solve job's `traceparent` and sends its
  `worker.solve` span through OTLP/HTTP JSON to `alloy:4318`.
- Alloy forwards traces to Tempo and produces span-duration and span-count metrics in
  Prometheus. Postgres/Redis appear as client operations under the API, not as independently
  instrumented database servers.

Tempo and the OTLP receivers are **private to the Compose network**, with no host port
publication. Grafana stays authenticated at `/grafana` or `127.0.0.1:3000`; its `Tempo` and
`Loki` data sources are provisioned automatically. The persistent dashboard is
`/d/harmotrek-observability/harmotrek-application-observability` in folder `HarmoTrek`.
Local Grafana access uses `GRAFANA_HTTP_PORT` (default 3000). If another application owns that
port, set a free port such as `GRAFANA_HTTP_PORT=3100` when running Compose; do not stop that
application. Grafana's internal port remains 3000, so Nginx's `/grafana` route is unchanged.
The Nginx log panel contains a `TraceID` link back to the same trace, and Explore supports
searching by trace ID in Tempo. Tempo uses the `tempo-data` volume and retains local trace
blocks for 24 hours; do not use `down -v` when monitoring history must be retained.

For an existing deployment, activate the new configuration and application binaries with:

```sh
docker compose up -d --build api worker nginx alloy tempo prometheus grafana
```

For a fresh deployment, continue using `docker compose up -d --build`. The API defaults to
OTLP enabled with `sample_ratio=1.0` for complete local traces. `OTEL_ENABLED` and
`OTEL_SAMPLE_RATIO` can override that Gin behavior; alternative non-secret exporter endpoints
are `HARMOTREK_OBSERVABILITY__OTLP_ENDPOINT` for Gin and
`OTEL_WORKER_EXPORTER_OTLP_ENDPOINT` for the worker. These endpoints contain no credentials.

For inspection, enable trace export before generating traffic and allow a few seconds for the
API, Alloy, Tempo and spanmetrics pipeline to settle. A missing export must not be interpreted
as a request that omitted the solver: successful suggest responses still require a collected
solver result.

## Road times

Plans use road times and map lines (paths) that are computed ahead (`docs/adr/0004`); the running stack has no router. `seed` loads
them from `seed/roads/roads.json` when that file exists. A điểm đến without road rows gets no plan, and the member
reads why. A chặng without a stored path is
drawn as a straight line on the map. The file's schema is `harmotrek-roads/2`; `seed` refuses an older one. To compute them again after a new map or new places:

```sh
tools/road-matrix.sh   # heavy: OpenStreetMap extract of Vietnam, Valhalla tiles, matrices with paths, export
```

It starts the `roads` profile, which a normal `up` never does, prints the time, disk and peak memory of each step
and stops the router again. A stopped run continues where it was. Time, length and path of
a road come from one matrix answer; only the algorithm set in `config/router/valhalla.json` gives paths. `ROADS_CPUS` (4) and `ROADS_MEMORY` (6g) limit
the router; delete `.roads/` to fetch a newer map. Commit the new `roads.json`.
Stored pairs of the same map are kept, so after a change of `roads` in `config/api/config.yaml` that moves roads,
empty the table `road_pairs` first.

## Scale solver workers

The default is two replicas. Each replica runs `worker.concurrency` takes and spends up to
`solver.time_limit_s` per solve:

```sh
# Example: 4 processes × config worker.concurrency=2 = at most 8 in-flight takes.
docker compose up -d --scale worker=4 worker
docker compose ps worker
```

Scale back with the same command and a lower count. CPU limits, `worker.concurrency`,
`solver.time_limit_s`, `solver.max_days`, K, money unit, and queue leases are in
`config/worker/config.yaml`; after editing them, recreate workers and the API/seed consumers that
read the shared money-unit file. Worker jobs use Redis `BLMOVE` leases, so an unacknowledged job
returns after `queue.visibility_timeout_s`. Scaling workers does not increase the Harness's
`max_concurrent_runs`; tune that independently only after considering LLM and API capacity.

## Upgrade the Pi or OpenShell pins

Both are deliberately pinned. Upgrade one at a time on a disposable deployment, review its release
notes, run its tests and the real smoke script, and record the new versions and checksums.

**Pi (currently 1.10.0):**

1. Update the exact `@earendil-works/pi-coding-agent` version in `harness/package.json` and regenerate
   `harness/package-lock.json` with npm. Do not use a floating range.
2. Review RPC event/model compatibility; update `config/harness/models.json` and the configured model
   only when intentionally changing the model too.
3. Run `cd harness && npm ci --ignore-scripts && npm test`, then rebuild the Harness image and recreate
   the sandbox. Run the free-question and planning smoke, including Giữ.

**OpenShell gateway and CLI (currently 0.1.12):**

1. Update both gateway image references in `compose.yaml`, `OPENSHELL_VERSION` in
   `docker/openshell/Dockerfile`, and the release SHA256 values for **both** supported architectures.
   Verify checksums against the intended GitHub release; never disable checksum verification.
2. Review `gateway.toml`, provider-profile, policy, and driver-config migration notes. Re-render and
   validate the policy rather than assuming an old v0.x configuration remains compatible.
3. During a maintenance window, delete this deployment's sandbox, recreate the gateway/provisioner,
   and verify one gateway is healthy. Run `OPENSHELL_SMOKE_SECONDS=45 tools/openshell-smoke.sh` and
   the full-stack smoke before opening traffic.

## Test and operations commands

```sh
cd harness && npm ci --ignore-scripts && npm test
# Opt-in real-LLM unit smoke (fake Gin), not a substitute for the Nginx smoke:
HARNESS_LLM_SMOKE=1 LLM_BASE_URL=... LLM_API_KEY=... npm run test:llm

cd ../worker && cargo test

cd ../server
make check
make test-integration  # real Postgres plus disposable Redis DB 15; see Makefile env inputs
```

For routine inspection use `docker compose ps -a`, targeted `docker compose logs`, and Docker's
OpenShell sibling-container status. Preserve volumes with `docker compose down`. Never use a broad
`harmotrek*` container/volume cleanup command: it can destroy another worktree's running stack.
