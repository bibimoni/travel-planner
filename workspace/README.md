# HarmoTrek workspace

Source code for HarmoTrek, the group travel planner. Domain terms are in
[`CONTEXT.md`](../CONTEXT.md), decisions in [`docs/adr/`](../docs/adr/), and
the system architecture in `report/Pictures/kien-truc-tong-quan.png`.

## Folders

| Folder                   | What                                             | Status      |
| ------------------------ | ------------------------------------------------ | ----------- |
| [`frontend/`](frontend/) | Next.js web app (Tailwind CSS, shadcn/ui)        | Setup stage |
| [`server/`](server/)     | Gin API (Go), migrations in `server/migrations/` | Skeleton    |
| [`tools/`](tools/)       | OpenShell scripts for the Harness sandbox        | Spike done  |
| [`worker/`](worker/)     | Rust worker: SPIP solver behind the Redis queue  | Solver done |
| [`seed/`](seed/)         | Compendium activities and three-city place data  | Seeded      |
| —                        | Harness (TypeScript)                             | Not started |

### frontend/

Next.js web app used by all roles (Khách du lịch, Quản trị viên, Quản trị hệ
thống, Siêu quản trị viên). See [`frontend/README.md`](frontend/README.md).

### server/

**Gin API** (Go): REST API, JWT, RBAC, SSE; the only identity system. Layered
clean architecture with enforced dependencies; see
[`server/README.md`](server/README.md). The PostgreSQL migrations live in
`server/migrations/` (000001 is generated from `eerd/mapping/schema.dbml`).

### worker/

**Rust worker**: takes solver jobs from the Redis queue, solves them with the SPIP
solver copied from the research branch, and publishes only a plan its evaluator
accepted (feasibility never comes from the model). Job and result contract:
[`worker/README.md`](worker/README.md).

### seed/

The 2024 Adult Compendium table (`seed/compendium/activities.csv` with `PROVENANCE.md`) and
the three-city place catalog (`seed/places/`, OpenStreetMap ODbL 1.0 — see `PROVENANCE.md`
and `NOTICE`, with official-site facts marked `prepared` until the team confirms them),
loaded into `activities`, `destinations` and `places` by `cmd/seed` (preview by default,
`-apply` to write).

Still to come, per the architecture diagram:

- **Harness** (Pi, TypeScript): LLM calls inside the OpenShell sandbox
  ([ADR 0001](../docs/adr/0001-harness-typescript-cho-llm.md)).

Shared services (Nginx, PostgreSQL, Redis, SeaweedFS, Synapse, Grafana stack)
run with Docker Compose: [`compose.yaml`](compose.yaml), settings in
[`config/`](config/README.md).

## How the frontend reaches the backend

Everything goes through Nginx:

| Path       | Service                                    |
| ---------- | ------------------------------------------ |
| `/api`     | Gin API                                    |
| `/_matrix` | Synapse (Matrix homeserver, chat)          |
| `/grafana` | Grafana (behind `auth_request` to Gin API) |
