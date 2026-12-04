# OpenShell (Harness sandbox)

The Harness runs inside an OpenShell sandbox, pinned to **0.1.11** (accepted 2026-12-04;
see `PIN-0.1.5.md` for the image evidence). `docker compose up -d` starts the gateway and a
one-shot provisioner creates the sandbox. Gin never dials in: the Harness claims runs and posts
events outbound with `HARNESS_SERVICE_TOKEN` and per-run tokens.

```text
  compose ──► openshell-gateway ──creates──► sandbox (harmotrek-harness)
              (loopback only)                  │  policy: LLM host + Gin API only
                                               └─ provider `llm`: the LLM key, never in the sandbox
  compose ──► openshell-provision (one-shot, exits 0)
```

## Files

| File | What |
|---|---|
| `gateway.toml` | Gateway settings: Docker driver, loopback control plane, the callback endpoint the supervisor uses. |
| `policy.yaml` | The sandbox policy: filesystem, process identity and the two allowed network destinations. |
| `llm-profile.yaml` | Provider profile for the LLM gateway, so the key lives in OpenShell instead of the sandbox. |
| `PIN-0.1.5.md` | The unavailable 0.1.5 images and the accepted 0.1.11 pin. |
| `../harness/` | Mounted model, timeout/concurrency settings, system prompt and skill Markdown. |

All templates hold `${PLACEHOLDER}`s that `tools/render-openshell.sh` fills in from
`workspace/.env`: OpenShell rejects unknown fields, so a variable cannot survive into a live
policy.

## Start it

```sh
cp .env.example .env    # fill LLM_BASE_URL / LLM_API_KEY
docker compose up -d    # gateway + provisioner: profile, provider and sandbox are created
docker compose logs openshell-provision   # "provision: provider llm created", "… sandbox … created"

tools/openshell-smoke.sh      # policy, key isolation and the live Harness
OPENSHELL_SMOKE_SECONDS=45 tools/openshell-smoke.sh  # also prove no exit/restart after 45s
tools/openshell-bindings.sh   # control plane really is loopback-only
tools/openshell-provisioned.sh # the compose-managed sandbox exists and is Ready
```

The provisioner is self-sufficient on a fresh machine: it imports the rendered
`llm-profile.yaml` when the gateway has no such profile, creates the provider `llm` from
`LLM_API_KEY` when it is missing, and then creates the sandbox. It is idempotent, so a later
`docker compose up -d` changes nothing. Only that one-shot service receives `LLM_API_KEY` for the
provider; the sandbox never receives it. The optional dev container may receive an explicit local
key because that path talks directly to the LLM.

`tools/harness.sh` is now only for manual control (`status`, `down`, or recreating the sandbox
from a workstation that has the CLI). It is not required to start the stack.

Prompt/model/skill edits need no Harness image rebuild. For OpenShell, refresh the named read-only
config volume and recreate the sandbox:

```sh
docker compose up -d --force-recreate harness-config
# Recreate only the sandbox in the stack you own, then `docker compose up -d --force-recreate openshell-provision`
```

The dev-profile bind mount at `/config/harness` is live. `HARNESS_SERVICE_TOKEN` comes only from
`.env`; it is forwarded by name into the sandbox and required by both paths.

## Fresh-machine validation (one-off, not a script)

The provisioning path was validated once by hand on OrbStack for macOS: this project's
OpenShell volumes and sandboxes were wiped, and a plain `docker compose up -d --build` then
imported the profile, created the provider and left a Ready sandbox. There is deliberately no
script for it. The project uses the shared Compose name `harmotrek`, so a reset that deletes
`harmotrek*` containers or runs `docker compose down` destroys the stack of any other worktree
using the same checkout. Treat a fresh-state run as a manual, one-machine spike that you scope
yourself, never as a repeatable repo test. The guards above are non-destructive and are what
CI or a developer should run.

## What the policy allows

- `llm`: the host of `LLM_BASE_URL` on port 443.
- `api`: the Gin API by its fixed Compose address (`172.28.0.20:8080`), not by name — a
  sandbox is a plain container with host networking and no Docker DNS.
- Everything else is denied by default; the supervisor log shows
  `DENIED … reason:policy_dns_ineligible`.
- `gateway.toml` enables driver config only for the approved `harness-config` named volume.
  Compose labels it `openshell.ai/sandbox-attachable`; the provisioner mounts it read-only at
  `/config/harness` with Docker driver config, not an SSH upload or host bind mount.

## Known limitations

- **The Harness is outbound-only.** It opens no HTTP listener. Because OpenShell has no ingress,
  it claims from `/internal/harness/runs/claim`, posts events, and polls run status; Gin never
  connects to the sandbox. `openshell-smoke.sh` checks this claim path and the read-only config.
- **Dev fallback uses the same image.** `docker compose --profile dev up -d harness` runs the
  reverse poller with a live read-only config mount and no published port. It can optionally use
  a local `LLM_API_KEY` because no OpenShell proxy sits in this path. Sandbox isolation and the
  fallback never apply together.
- **The gateway needs host networking.** Sandboxes are created with host networking and their
  supervisor calls the gateway back at `127.0.0.1:8080`, so the gateway shares the host network
  namespace. Both listeners bind loopback (`tools/openshell-bindings.sh` guards this), and the
  image's `--bind-address 0.0.0.0` default is overridden in Compose.
- **`OPENSHELL_LOCAL_TLS_DIR` is required.** Without it the gateway does not mint the per
  sandbox JWT launch tokens and `sandbox create` fails with
  `docker sandboxes require launch-scoped gateway authentication`.
- **The image must be usable by the sandbox identity.** `process.run_as_user: "1000"` means the
  image's `WORKDIR` must belong to uid 1000, otherwise `sandbox create` fails with
  `OCI WorkingDir is not usable by the sandbox identity`.
- **Only one gateway may own a Docker replica.** Two OpenShell 0.1.11 gateways watching the
  same socket stop each other's workloads after their supervisor checks time out, producing
  `Sandbox Protocol connection lost` and `ContainerExited` in both the ticket-01 stub and real
  Harness. With the second gateway removed, the unmodified real Harness completed a claimed run
  and stayed `Ready` with zero restarts through sustained polling. Isolating a test means new
  image/provider/config/sandbox **names on that one gateway**, or a separate Docker host—not a
  second gateway on the same socket. The smoke refuses this broken two-gateway arrangement.
- **Earlier provisioning was verified on OrbStack for macOS, not Docker Desktop.** The Docker-driver
  assumptions (host networking, `host.docker.internal`) may differ there.
