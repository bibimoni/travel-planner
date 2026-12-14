# OpenShell 0.1.5 vs 0.1.11 — accepted pin

The working rules accept **OpenShell 0.1.11** (accepted 2026-12-04), because 0.1.5 has no
published gateway image. The stack consistently pins that release; no deviation remains open.

## Evidence checked on 2026-12-03

| Reference | Result |
|---|---|
| `ghcr.io/nvidia/openshell/gateway:0.1.5` | `denied` — no such manifest |
| `ghcr.io/ai-openshell/gateway:0.1.5` | absent |
| `quay.io/ai-openshell/gateway:0.1.5` | absent (published tags start at `0.1.10`) |
| `quay.io/nvidia/openshell/gateway:0.1.5` | absent |
| GitHub release `v0.1.5` assets | gateway **binaries only**; no OCI image asset |

Every image in `compose.yaml` and `docker/openshell/Dockerfile` therefore pins `0.1.12` (bumped from 0.1.11 on 2026-12-13)
(gateway, init and the checksum-verified CLI), matching the sandbox supervisor/runtime supplied
by that gateway. Building a separate 0.1.5 image would add an unnecessary build subsystem and
would require a fresh policy and network verification.
