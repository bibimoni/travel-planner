# OpenShell (Harness sandbox)

The Harness runs inside an OpenShell sandbox, pinned to **0.1.11** (gateway, supervisor and
sandbox runtime images share that tag). Docker Compose starts the gateway; the operator
creates the sandbox with `tools/harness.sh up`.

```text
                    host networking
  compose ──► openshell-gateway ──creates──► sandbox (harmotrek-harness)
                    (0.1.11)                   │  policy: LLM host + Gin API only
                                               └─ provider `llm`: the LLM key, never in the sandbox
```

## Files

| File | What |
|---|---|
| `gateway.toml` | Gateway settings: Docker driver, unauthenticated plaintext control plane, the callback endpoint the supervisor uses. |
| `policy.yaml` | The sandbox policy: filesystem, process identity and the two allowed network destinations. |
| `llm-profile.yaml` | Provider profile for the LLM gateway, so the key lives in OpenShell instead of the sandbox. |

All three hold `${PLACEHOLDER}`s that `tools/harness.sh` fills in from `workspace/.env`:
OpenShell rejects unknown fields, so a variable cannot survive into a live policy.

## Start it

```sh
# 1. The gateway (and the rest of the stack).
docker compose up -d

# 2. The sandbox. Needs the OpenShell CLI 0.1.11: OPENSHELL_CLI=/path/to/openshell.
tools/harness.sh up
tools/harness.sh status           # "phase": "Ready"

# 3. Acceptance checks, from inside the sandbox.
tools/openshell-smoke.sh
```

`tools/harness.sh up` also imports `llm-profile.yaml` and creates the provider `llm` from
`LLM_API_KEY` in `.env`, so the sandbox holds `openshell:resolve:env:…` and the proxy swaps in
the real key at `llm.bioturing.com` only.

## What the policy allows

- `llm`: the host of `LLM_BASE_URL` on port 443.
- `api`: the Gin API by its fixed Compose address (`172.28.0.20:8080`), not by name — a
  sandbox is a plain container with host networking and no Docker DNS.
- Everything else is denied by default; the supervisor log shows `DENIED … reason:policy_dns_ineligible`.

## Known limitations (macOS, Docker Desktop/OrbStack)

- **The sandbox does not listen on host ports.** The workload runs behind an OpenShell
  supervisor that owns the isolation boundary; its services are reachable with
  `openshell sandbox exec` (or an OpenShell service route), not by connecting to a host port.
  Ticket 03 must therefore pick the Harness transport while keeping the sandbox: see
  `.scratch/ai-assistant/reports/01.md`.
- **The gateway needs host networking.** Sandboxes are created with host networking and their
  supervisor calls the gateway back at `127.0.0.1:8080`; a published port cannot stand in for
  that, so the gateway shares the host network namespace, with the control plane on loopback
  only. TLS is off: this is a local development shape. A server deployment enables mTLS and
  keeps the control plane on loopback.
- **`OPENSHELL_LOCAL_TLS_DIR` is required.** Without it the gateway does not mint the per
  sandbox JWT launch tokens and `sandbox create` fails with
  `docker sandboxes require launch-scoped gateway authentication`.
- **The image must be usable by the sandbox identity.** `process.run_as_user: "1000"` means
  the image's `WORKDIR` must belong to uid 1000, otherwise `sandbox create` fails with
  `OCI WorkingDir is not usable by the sandbox identity`.
