# Deploy HarmoTrek with the reverse Harness transport

Run Docker Compose from `workspace/` after copying `.env.example` to `.env` and filling every
secret. `HARNESS_SERVICE_TOKEN` and `AGENT_RUN_TOKEN_SECRET` are independent random secrets.
`LLM_BASE_URL` and `LLM_API_KEY` select the OpenAI-compatible model endpoint.

## OpenShell (production path)

```sh
docker compose up -d --build
```

This builds the API and `harmotrek/harness:local`, starts the gateway, and runs the provisioner.
The provisioner imports the model provider, holds the real `LLM_API_KEY` in OpenShell, populates
the read-only Harness config volume, and creates the sandbox. The sandbox receives a placeholder
key instead. It can reach only the configured LLM host and the API's fixed address.

Run only one OpenShell gateway per Docker daemon. A second gateway watching the same socket
can stop this sandbox during its supervisor check; separate test sandboxes need distinct names
on the shared gateway, not another gateway. To check sustained process health as well as policy
and outbound access, run `OPENSHELL_SMOKE_SECONDS=45 tools/openshell-smoke.sh`.

There is no Harness listener and no Gin → Harness HTTP client:

```text
browser ──SSE── Gin ──claim/events/status── Harness ── outbound only
                    ▲                         │
                    └────── run + tool tokens ┘
OpenShell provider ── actual LLM key; Harness only sees a placeholder
```

- Claim: `POST /internal/harness/runs/claim`, Bearer `HARNESS_SERVICE_TOKEN` only.
- Events/status: `/internal/harness/runs/:run_id...`, that run's Bearer token only.
- A claimed child is killed on completion, 410, cancellation, or its deadline.
- `/internal` is not routed through Nginx and the API has no published host port.

To edit `config/harness/config.yaml`, `SYSTEM.md`, `models.json` or a skill without rebuilding the
Harness image, refresh the config volume and recreate **only the sandbox in the stack you own**:

```sh
docker compose up -d --force-recreate harness-config
# recreate your own sandbox, then:
docker compose up -d --force-recreate openshell-provision
```

Use `tools/openshell-smoke.sh` for the policy, key isolation, mounted config, live process and
outbound claim checks. Do not run a destructive reset of the shared `harmotrek` project from a
ticket worktree.

## Plain container (local `dev` path)

Use the same image and config files without creating an OpenShell sandbox:

```sh
docker compose --profile dev up -d --build harness
workspace/tools/dev-harness-smoke.sh   # run from workspace/
```

The container binds `./config/harness` read-only, opens no host port, and claims from the API
outbound. Prompt and skill edits therefore appear immediately on restart. This direct path may
receive an explicit local `LLM_API_KEY`; it is just `openshell-placeholder` when no key is set.
The smoke script checks the process, image, credentials, mount, missing host port and outbound
claim, not an obsolete `/probe` endpoint.

## Configuration and test commands

Harness tunables (model, run timeout, concurrency, tool cap, flush/cancel/retry/HTTP intervals)
are in `config/harness/config.yaml`; no durations or model IDs belong in code. Gin's claim wait,
claim timeout, liveness TTL, queue lease, run timeout and token TTL are in `config/api/config.yaml`.
The Gin timeout must stay below the run-token TTL and the queue lease must outlast the run.

```sh
cd harness && npm ci --ignore-scripts && npm test
# opt-in, only when real credentials are available:
HARNESS_LLM_SMOKE=1 LLM_BASE_URL=... LLM_API_KEY=... npm run test:llm

cd ../server
make check
make test-integration  # requires real Postgres and disposable Redis DB 15
```

The real-LLM test is skipped unless both `HARNESS_LLM_SMOKE=1` and `LLM_API_KEY` are present.
It runs one free question through the fake Gin transport and prints the returned transcript.
