# Gin API

`make check` (lint, Swagger drift, tests) runs in the pre-commit hook and in CI (`.github/workflows/server.yml`). Run `make hooks` once per clone. After any annotation change run `make docs` and commit `docs/`.

## Layers and modules

- `controller → usecase → service → repository → model`. `internal/archtest` enforces it; give every new package directory, sub-packages included, a rule there.
- One usecase struct per report UC family (UC-02 and UC-05 are split); each method is one UC id. One service per data aggregate.
- A service touches its own repository and platform adapters. Usecases combine services; they call services, never other usecases.
- The DAG of services → usecases is `../docs/module-dag.md`. Update it whenever you add a service, usecase, or edge.
- `internal/app` is the single composition root used by `cmd/api/main.go` and the e2e test app; main owns process infrastructure and lifecycle, while `router` only arranges middlewares and controllers.

## Routes

- Each middleware tier is a gin group with a `{ }` block; a stricter tier nests inside a looser one, so a route's guards are its enclosing groups.
- Paths, path params, headers and `MethodQuery` live in `internal/common`, which imports nothing so every layer can use it.
- Answer through `common/response`: `response.OK`, `response.Accepted`, `response.Created`, `response.Error`. They write the wrapper `{"success", "data"}` or `{"success", "code", "message", "errors"}`; `response.File` sends a file to download, without the wrapper; SSE endpoints use `controller.InvokeStream`; nothing else writes to the stream.
- Follow the report's route table (`report/scripts/api_routes.py`): GET reads by id, `QUERY` (RFC 10008) carries a JSON body for searches and calculations that save nothing, POST creates or runs a command.

## Controllers

- Every handler is one `Invoke`, `InvokeNoContent` or `InvokeStream` call; input via `toXxxInput`, output via `writeXxx`/`present…`; cookies via the cookie helpers.

## Logging

- Log with `logger.Get(ctx)`: inside a request it carries `request_id`, elsewhere it is the app logger set up by `logger.Init` in main. Take a `ctx`, not a logger, in constructors and functions.

## Errors

- Every error the client can see is one `model.Error` line in `model/errors.go`: kind, code, message. New error: add one line there, e.g. `ErrTripEnded = &Error{KindConflict, "TRIP_ENDED", "This trip has already ended."}`.
- The kind decides the HTTP status through the table in `common/response/errors.go`; edit it only when adding a new kind.
- `errors.Is(err, model.ErrNotFound)` also matches specific errors of that kind, such as `ErrTripNotFound`.
- Invalid data: return `model.InvalidFields{"field": model.RuleRequired}` → 422 with an `errors` map. Binding tags map to rules in `controller/validation.go`.
- Wrap freely with `fmt.Errorf("context: %w", err)`; the client still gets the code and message, and anything that is not a `model.Error` becomes `INTERNAL_ERROR` with details only in the log.
- Side effects after a committed write (e-mail, notify) are logged on failure, never returned.

## Testing

- A use case is complete only when every flow in its report specification (`report/Sections/phu-luc-use-case.tex`) has an e2e test: the basic flow, each alternative flow and each exception flow.
- An e2e test sends real HTTP requests through the router, middlewares, usecases, services and repositories to a Postgres with `migrations/` applied. Fake only third-party platforms (SMTP, Synapse, S3).
- E2e tests live in `internal/e2e`, one file per report UC, named with its family prefix (`auth_`, `user_`, `friend_`, `notification_`); keep every test for a UC in that one file and family helpers in family-prefixed helper files. Keep health, schema and e2e test app infrastructure tests separate.
- Name UC tests `TestUC_XX_XXXX_<Basic|Alternative|Exception|Extra>_<Name>`. `Extra` covers cross-cutting checks such as concurrency, batching and privacy; infrastructure tests keep their descriptive names.

## Auth and RBAC

- `RequireAdmin` checks account roles; `RequireTripRole` checks the caller's nhóm role by rank; `RequireMember` admits any active member. All three are in `middleware/rbac.go`, hand-rolled because the roles are fixed and hierarchical.
- Agent routes (`/api/v1/agent/*`) accept **run tokens only**, never user tokens. `RequireRunTool` (`middleware/runtoken.go`) takes the tool name the route serves, verifies the token with the run-token secret, refuses a token that does not list that tool (`FORBIDDEN`), and refuses a token whose run is no longer `processing`. The user and the chuyến đi always come from the token, never from the request body.
- The Harness dials out, never Gin into the sandbox. `POST /internal/harness/runs/claim` accepts only the Harness service token via `RequireServiceToken`; run tokens cannot claim. `/internal/harness/runs/:run_id/events` and `GET /internal/harness/runs/:run_id` accept only that run's token via `RequireRunToken`; the service token cannot post events or read status. A terminal run returns **410 Gone** so the Harness kills its Pi child.
- The JWT carries identity and `sid` only. `Authenticate` loads admin role, lock flag and session state on every request. `AuthUC` writes `login_sessions`; middleware reads it.

## Config

- Every tunable (limit, size, count, TTL, timeout, interval, rate, batch) is a config field with its default in `config/api/config.yaml`; code holds only protocol facts and report-defined domain rules, as named constants in `model`.
- The only config file is `workspace/config/api/config.yaml`, mounted by Compose; secrets come from env vars set in `workspace/compose.yaml` from `workspace/.env`.
- `environment: development` is dev mode: console logs, gin debug, CORS open to any origin, Swagger UI at `/swagger/index.html`. Every other environment requires `cors.allowed_origins`.
- List settings read from env vars are comma-separated; add the key to `listKeys` in `config.go`.

## Comments

- Write one-line comments, three lines at most, saying why.
- Document handlers with Swagger annotations: a first line naming the UC id, then `@Summary`, `@Router`, and one `@Failure` per status listing its codes.

## Go version

- `go.mod` and the Dockerfile's `golang:` image use the same version (1.27.4); change both together.
