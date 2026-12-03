# OpenShell 0.1.5 vs 0.1.11 — pin deviation, unresolved

The working rules pin **OpenShell 0.1.5**. This stack runs **0.1.11**. The coordinator has not
granted an exception, so this file records the evidence and leaves the question open; it is not
a decision.

## What was checked (2026-12-03)

| Reference | Result |
|---|---|
| `ghcr.io/nvidia/openshell/gateway:0.1.5` | `denied` — no such manifest |
| `ghcr.io/ai-openshell/gateway:0.1.5` | absent |
| `quay.io/ai-openshell/gateway:0.1.5` | absent (published tags start at `0.1.10`) |
| `quay.io/nvidia/openshell/gateway:0.1.5` | absent |
| GitHub release `v0.1.5` assets | gateway **binaries only** (`openshell-gateway-{aarch64,x86_64}-unknown-linux-gnu.tar.gz`); no OCI image asset |

So no published 0.1.5 **container image** exists. The tag `v0.1.5` does publish the gateway
binary, so an image could be built from it — which is a new build/versioning subsystem, out of
scope for this ticket and not attempted.

## Consequence

- Every image in `compose.yaml` and `docker/openshell/Dockerfile` is pinned to `0.1.11`
  (gateway, init, supervisor/runtime via the gateway, and the pinned CLI tarball with its
  sha256), so the stack is internally consistent and reproducible.
- The deviation from the 0.1.5 pin stands **unresolved** until someone either grants the
  exception or decides to build a 0.1.5 gateway image.

## What a 0.1.5 attempt would need (not done)

`openshell-gateway` 0.1.5 plus a matching `openshell-sandbox` supervisor binary (the Docker
driver bind-mounts it from the host at the same absolute path), a `Dockerfile` in
`docker/openshell/gateway/`, and a re-run of `tools/openshell-smoke.sh` and
`tools/openshell-bindings.sh`. Behaviour would have to be re-verified: the loopback binding fix
relies on the image's `--bind-address` default, which 0.1.5 may not share.
