# HarmoTrek workspace

Source code for HarmoTrek, the group travel planner. Domain terms are in
[`CONTEXT.md`](../CONTEXT.md), decisions in [`docs/adr/`](../docs/adr/), and
the system architecture in `report/Pictures/kien-truc-tong-quan.png`.

## Folders

| Folder                   | What                                            | Status      |
| ------------------------ | ----------------------------------------------- | ----------- |
| [`frontend/`](frontend/) | Next.js web app (Tailwind CSS, shadcn/ui)       | Setup stage |
| `backend/`               | Gin API (Go), Rust worker, Harness (TypeScript) | Not started |

### frontend/

Next.js web app used by all roles (Khách du lịch, Quản trị viên, Quản trị hệ
thống, Siêu quản trị viên). See [`frontend/README.md`](frontend/README.md).

### backend/

Reserved for the backend services. Not set up yet. Per the architecture
diagram it will hold:

- **Gin API** (Go): REST API, JWT, RBAC, SSE; the only identity system.
- **Rust worker**: solver and checker jobs from the Redis queue.
- **Harness** (Pi, TypeScript): LLM calls inside the OpenShell sandbox
  ([ADR 0001](../docs/adr/0001-harness-typescript-cho-llm.md)).

Shared services (Nginx, PostgreSQL, Redis, SeaweedFS, Synapse, Grafana stack)
run with Docker Compose.

## How the frontend reaches the backend

Everything goes through Nginx:

| Path       | Service                                    |
| ---------- | ------------------------------------------ |
| `/api`     | Gin API                                    |
| `/_matrix` | Synapse (Matrix homeserver, chat)          |
| `/grafana` | Grafana (behind `auth_request` to Gin API) |
