# HarmoTrek — frontend

Next.js web app for HarmoTrek. Part of the [workspace](../README.md).

## Stack

- Next.js 16 (App Router), React 19, TypeScript
- Tailwind CSS, shadcn/ui, lucide-react
- TanStack Query, axios, react-hook-form + zod
- NextAuth (Google sign-in)
- matrix-js-sdk (real-time chat via Synapse)
- Grafana dashboards for system admins

## Requirements

- Node.js >= 22 (required by matrix-js-sdk)
- pnpm

## Getting started

```bash
pnpm install
cp .env.example .env.local   # then fill in the values
pnpm dev
```

Open [http://localhost:3000](http://localhost:3000).

## Environment variables

| Variable                            | Purpose                                                    |
| ----------------------------------- | ---------------------------------------------------------- |
| `NEXT_PUBLIC_API_URL`               | Gin API base URL (`/api/v1`, same origin via Nginx)        |
| `NEXT_PUBLIC_API_MOCKING`           | `partial` mocks only routes Gin lacks; `off` mocks nothing |
| `NEXT_PUBLIC_TERMS_VERSION`         | Sent as `accepted_terms_version` (match the DB)            |
| `API_PROXY_TARGET`                  | `pnpm dev` forwards `/api` here (e.g. `http://localhost`)  |
| `NEXT_PUBLIC_MATRIX_HOMESERVER_URL` | Synapse URL; empty = same origin (Nginx `/_matrix`)        |
| `NEXT_PUBLIC_GRAFANA_URL`           | Grafana root; defaults to `/grafana`                       |

## Scripts

| Command           | What it does                |
| ----------------- | --------------------------- |
| `pnpm dev`        | Start the dev server        |
| `pnpm build`      | Production build            |
| `pnpm start`      | Run the production build    |
| `pnpm lint`       | ESLint                      |
| `pnpm format`     | Prettier (write)            |
| `pnpm code:check` | Prettier check + ESLint     |
| `pnpm code:fix`   | Prettier write + ESLint fix |

Git hooks (Husky): pre-commit runs lint-staged and `tsc --noEmit`; commit
messages follow [Conventional Commits](https://www.conventionalcommits.org/).

## Project structure

```
src/
├── app/                  # Routes (App Router), layout, providers, proxy
├── modules/<feature>/    # Feature code
│   ├── components/
│   ├── hooks/
│   ├── services/         # <feature>.api.ts (requests), <feature>.query.ts (React Query)
│   ├── validators/
│   └── types.ts
├── shared/
│   ├── components/       # Shared components; ui/ = shadcn/ui
│   ├── config/           # Service config read from env (Matrix, Grafana)
│   ├── constants/        # Routes, API endpoints
│   ├── lib/              # Clients and helpers (axios, Matrix, Grafana, auth)
│   └── types/
└── styles/
```

Modules so far: `auth`, `chat` (Matrix session).

Import alias: `@/*` → `src/*`. Imports, props and object keys are sorted by
ESLint (perfectionist); run `pnpm code:fix` instead of sorting by hand.

## Slice 4 mock trip assistant

`/mock/trip?tripId=<uuid>` is a clearly labelled, separate reference page for the
frontend team. It does not change or reuse the production trip screens. The
existing frontend auth is not currently wired to Gin: Gin requires an
`Authorization: Bearer` access token while the shared frontend client only sends
cookies. This mock therefore uses the ticket's clearly labelled **dev-only Gin
access token input** (from `/auth/login`), kept in memory only and cleared from
the visible field after connecting. It also sends cookies, ready for the existing
auth path once that integration lands. Set `NEXT_PUBLIC_API_MOCKING=off` to use
Gin rather than the frontend MSW fixtures.

The module is `src/modules/assistant-mock/`. Send and retry streams use
`@ag-ui/client` (`HttpAgent`) directly against Gin SSE. The Harness is never a
browser endpoint. The exact Gin routes below are relative to
`NEXT_PUBLIC_API_URL` (normally `/api/v1`):

| Method | Route                                                  | Use                                                                      |
| ------ | ------------------------------------------------------ | ------------------------------------------------------------------------ |
| `POST` | `/trips/{trip_id}/system-requests`                     | Send a private `RunAgentInput`; response is AG-UI SSE                    |
| `GET`  | `/trips/{trip_id}/system-requests?page=1&page_size=50` | Read only the signed-in member's request history                         |
| `POST` | `/trips/{trip_id}/system-requests/{request_id}/cancel` | Cancel first, then close the local stream                                |
| `POST` | `/trips/{trip_id}/system-requests/{request_id}/retry`  | Start a new run on the original text; response is AG-UI SSE              |
| `POST` | `/trips/{trip_id}/plans/suggest`                       | Solver-backed Gợi ý button (`days`, `budget_vnd`, optional `start_date`) |
| `POST` | `/trips/{trip_id}/plans/{plan_id}/keep`                | Giữ with optional `name`                                                 |
| `GET`  | `/trips/{trip_id}/plans?kept=true`                     | List the nhóm's kept phương án                                           |
| `GET`  | `/trips/{trip_id}/plans/{plan_id}`                     | Open a full plan, including a plan returned by the AI tool               |

Gin sends each JSON event as SSE `event: message` / `data: {...}`. `HttpAgent`
parses and validates the stream. The page subscribes to `RUN_STARTED`,
`STEP_STARTED`, `TOOL_CALL_START`, `TOOL_CALL_RESULT`,
`TEXT_MESSAGE_CONTENT`, `RUN_FINISHED` and `RUN_ERROR`; the client also handles
the matching message/tool/step start, args and end events needed to validate and
aggregate the run. A `suggest_itinerary` tool result carries JSON with `plan_id`
(either directly or under `data`), which the page resolves through the plan GET
route. `TEXT_MESSAGE_CONTENT.delta` values are appended for the streaming answer;
`STEP_STARTED.stepName` and tool names drive the stage indicator. Browser
disconnect is not treated as cancellation.

Run its component and real-`HttpAgent` SSE integration tests with `pnpm test`.

## Docs

- [Setup: Matrix client SDK & Grafana](docs/setup.md)
- [ADR 0002: Matrix login with a JWT from Gin API](../../docs/adr/0002-dang-nhap-matrix-bang-jwt-tu-gin-api.md)
