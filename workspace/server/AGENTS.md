# Gin API

`make test`, `make lint`, `make docs` (regenerate Swagger after any annotation change; commit `docs/`).

## Layers and modules

- `controller → usecase → service → repository → model`. `internal/archtest` enforces it; give every new `internal/` package a rule there.
- One usecase struct per report UC family (UC-02 and UC-05 are split); each method is one UC id. One service per data aggregate.
- A service touches its own repository and platform adapters. Usecases combine services; they call services, never other usecases.
- The DAG of services → usecases is `../docs/module-dag.md`. Update it whenever you add a service, usecase, or edge.
- `cmd/api/main.go` builds every dependency; `router` only arranges middlewares and controllers.

## Routes

- Each middleware tier is a gin group with a `{ }` block; a stricter tier nests inside a looser one, so a route's guards are its enclosing groups.
- Paths, path params, headers and `MethodQuery` live in `internal/common`.
- Follow the report's route table (`report/scripts/api_routes.py`): GET reads by id, `QUERY` (RFC 10008) carries a JSON body for searches and calculations that save nothing, POST creates or runs a command.

## Logging

- Log with `logger.Get(ctx)`: inside a request it carries `request_id`, elsewhere it is the app logger set up by `logger.Init` in main. Take a `ctx`, not a logger, in constructors and functions.

## Errors

- The client sees only catalog entries in `internal/response/errors.go`: status, code, message.
- 400 `MALFORMED_REQUEST` when the body cannot be read; 422 `INVALID_INPUT` when data is invalid, with `errors` mapping each field's JSON name to a field code.
- Invalid data: return `model.InvalidFields{"field": model.RuleX}`; binding tags map to rules in `controller/validation.go`.
- Any other client error: add a sentinel in `model/errors.go` wrapping its kind, then a catalog entry placed before that kind.
- Wrap freely with `fmt.Errorf("context: %w", err)`; the text stays in logs.

## Auth and RBAC

- `RequireAdmin` checks account roles; `RequireTripRole` checks the caller's nhóm role by rank. Both are in `middleware/rbac.go`, hand-rolled because the roles are fixed and hierarchical.
- The JWT carries identity and `sid` only. `Authenticate` loads admin role, lock flag and session state on every request. `AuthUC` writes `login_sessions`; middleware reads it.

## Config

- `environment: development` is dev mode: console logs, gin debug, CORS open to any origin, Swagger UI at `/swagger/index.html`. Every other environment requires `cors.allowed_origins`.
- List settings read from env vars are comma-separated; add the key to `listKeys` in `config.go`.

## Comments

- Write one-line comments, three lines at most, saying why.
- Document handlers with Swagger annotations: a first line naming the UC id, then `@Summary`, `@Router`, and one `@Failure` per status listing its codes.

## Go version

- `go.mod` and the Dockerfile's `golang:` image use the same version (1.27.4); change both together.
