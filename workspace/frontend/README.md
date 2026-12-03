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

## Docs

- [Setup: Matrix client SDK & Grafana](docs/setup.md)
- [ADR 0002: Matrix login with a JWT from Gin API](../../docs/adr/0002-dang-nhap-matrix-bang-jwt-tu-gin-api.md)
