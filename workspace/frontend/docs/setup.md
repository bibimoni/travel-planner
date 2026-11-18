# Frontend setup — Matrix client SDK & Grafana

Setup stage only: dependencies, config and thin helpers. No chat UI or admin
pages yet.

Source: `report/Pictures/kien-truc-tong-quan.png` (Client → Next.js (web)).
The web app talks to everything through Nginx:

| Nginx path | Target  | Used by the frontend for                          |
| ---------- | ------- | ------------------------------------------------- |
| `/api`     | Gin API | REST + SSE (`src/shared/lib/api.ts`)              |
| `/_matrix` | Synapse | Real-time chat via Matrix Client-Server API       |
| `/grafana` | Grafana | Dashboards for Quản trị hệ thống (`auth_request`) |

## 1. Environment variables

Copy `.env.example` to `.env.local` and fill in:

```bash
cp .env.example .env.local
```

| Variable                            | Default        | Notes                                                           |
| ----------------------------------- | -------------- | --------------------------------------------------------------- |
| `NEXT_PUBLIC_API_URL`               | —              | Gin API base URL                                                |
| `NEXT_PUBLIC_MATRIX_HOMESERVER_URL` | current origin | Empty behind Nginx; `http://localhost:8008` for a local Synapse |
| `NEXT_PUBLIC_GRAFANA_URL`           | `/grafana`     | Grafana root as served by Nginx                                 |

`.gitignore` now keeps `.env.example` in git (`!.env.example`); other `.env*`
files stay ignored.

## 2. Matrix client SDK

```bash
pnpm add matrix-js-sdk   # installed: ^45.0.0 (requires Node >= 22)
```

### Session flow (JWT login + refresh token)

Decision: [ADR 0002](../../../docs/adr/0002-dang-nhap-matrix-bang-jwt-tu-gin-api.md).
Gin API is the only identity system; Synapse trusts a short-lived JWT that Gin signs.

```
1. User is signed in to Gin API
2. POST /api/matrix/login-token                 → { data: { token } }  (JWT, ~60s)
3. POST /_matrix/client/v3/login
     { type: "org.matrix.login.jwt", token,
       device_id: <stored>, refresh_token: true }
                                                → user_id, device_id, access_token,
                                                  refresh_token, expires_in_ms
4. Before expiry: POST /_matrix/client/v3/refresh { refresh_token }
                                                → new access_token + refresh_token
5. Refresh fails (session gone) → back to step 2
6. Logout: POST /_matrix/client/v3/logout, clear stored device_id
```

matrix-js-sdk v45 refreshes tokens on its own **only for OAuth-native sessions**
(Matrix Authentication Service). For Synapse's own refresh tokens it gives up
and logs out, so `src/shared/lib/matrix.ts` runs the refresh loop itself:

- schedules a refresh `refreshMarginMs` (60s) before `expires_in_ms` runs out;
- refresh tokens are single-use, so each new one replaces the old one;
- a network error retries after `refreshRetryMs` (30s); a Matrix error (token
  revoked or used) ends the session and calls `onSessionExpired`;
- background tabs throttle timers, so it also checks on `visibilitychange`;
- `HttpApiEvent.SessionLoggedOut` (an `M_UNKNOWN_TOKEN` on any request) also
  calls `onSessionExpired`.

Tokens stay in memory only. After a page reload the app asks Gin for a new
login token and logs in again with the **stored `device_id`**, so the browser
stays one Matrix device instead of creating a new one per login.

### Files

- `src/shared/config/matrix.ts` — `MATRIX_CONFIG`: homeserver URL, login type,
  device name, `localStorage` key for the device ID, refresh timings.
- `src/shared/types/matrix.ts` — `MatrixSession` (`userId`, `deviceId`,
  `accessToken`, `refreshToken?`, `expiresInMs?`).
- `src/shared/lib/matrix.ts`
  - `loginToMatrix(loginToken)` — step 3; stores the device ID.
  - `getMatrixClient(session, { onSessionExpired })` — one shared `MatrixClient`
    per user; applies new tokens to it and starts the refresh loop.
  - `stopMatrixClient()` — stops the client and the refresh loop.
  - `logoutMatrixClient()` — step 6.
- `src/shared/constants/endpoints.ts` — `ENDPOINTS.MATRIX.LOGIN_TOKEN`.
- `src/modules/chat/`
  - `services/chat.api.ts` — `getMatrixLoginToken()` (step 2), `createMatrixSession()` (steps 2–3).
  - `services/chat.query.ts` — `useMatrixSession()` (React Query, cached for the
    page lifetime), `useMatrixLogout()`.
  - `hooks/useMatrixClient.ts` — `useMatrixClient()` returns `{ client, ...query }`;
    on `onSessionExpired` it refetches the session (back to step 2).

Usage in a client component:

```tsx
'use client';

const { client, isPending } = useMatrixClient();

useEffect(() => {
  if (!client) return;
  void client.startClient({ initialSyncLimit: 20 });
}, [client]);
```

Call `useMatrixLogout()` as part of the app logout.

### Server side this relies on (not in this folder)

Synapse `homeserver.yaml`:

```yaml
jwt_config:
  enabled: true
  secret: '<shared with Gin API>' # or RS256: Gin keeps the private key
  algorithm: HS256
  issuer: harmotrek-api
  audiences: [synapse]
refreshable_access_token_lifetime: 1h
```

Gin API:

- `POST /matrix/login-token` (authenticated) → `{ "data": { "token": "<JWT>" } }`,
  JWT claims: `sub` = Matrix localpart, `iss`, `aud`, `exp` ≈ 60s.
- Creates the Matrix user with the Synapse Admin API
  (`PUT /_synapse/admin/v2/users/@<localpart>:<server>`) when the app account
  is created, and creates rooms / invites members with its own account.
- Never sends the Synapse admin token to the browser.

### Rules

- The SDK is **browser-only**. Import `@/shared/lib/matrix` only from
  `'use client'` code; it throws on the server.
- The client is created but not started. A future chat module calls
  `client.startClient()` and listens to `ClientEvent.Sync` / `RoomEvent.Timeline`.
- Known limit: two tabs share one device ID. If Synapse ends the older tab's
  tokens when the newer tab logs in, the older tab re-logs in through
  `onSessionExpired`. Revisit if this causes a login loop.
- End-to-end encryption is not enabled. If needed later, call
  `await client.initRustCrypto()` before `startClient()` (loads a WASM module).

## 3. Grafana

Files:

- `src/shared/config/grafana.ts` — `GRAFANA_CONFIG` (`baseUrl`, `orgId`, `dashboards` UID map).
- `src/shared/lib/grafana.ts` — `getGrafanaDashboardUrl(uid, { from, to, theme, kiosk })`
  builds `/grafana/d/<uid>?orgId=1&...` for a link or an `<iframe>`.

Add dashboard UIDs to `GRAFANA_CONFIG.dashboards` once they are provisioned.

Server-side settings the frontend relies on (live in the Docker Compose /
Nginx / Grafana config, not in this repo folder):

- Grafana served from a sub-path: `root_url = %(protocol)s://%(domain)s/grafana/`,
  `serve_from_sub_path = true`.
- Nginx `location /grafana/` uses `auth_request` against Gin API to check the
  Quản trị hệ thống role. Browser navigation and iframes send **cookies**, not
  the `Authorization` header, so the auth check must read the session cookie
  (`accessToken`, same cookie `src/app/proxy.ts` reads).
- Embedding in an `<iframe>` needs `allow_embedding = true` in Grafana. If
  Grafana should trust the Gin role, use auth proxy (`[auth.proxy]`) with a
  header that Nginx sets from the `auth_request` response.

## 4. Verify

```bash
pnpm install
pnpm code:check
pnpm exec tsc --noEmit
pnpm build
```

## Other changes

- `zod` was declared as `link:@hookform/resolvers/zod`, which resolves to the
  resolver package rather than zod and breaks `import 'zod'` after a fresh
  install. It is now a normal dependency: `zod@^4.3.6`.

## References

Matrix

- matrix-js-sdk: https://github.com/matrix-org/matrix-js-sdk
- matrix-js-sdk API docs: https://matrix-org.github.io/matrix-js-sdk/
- Client-Server API spec: https://spec.matrix.org/latest/client-server-api/
- Login (`POST /login`): https://spec.matrix.org/latest/client-server-api/#post_matrixclientv3login
- Refresh tokens (`POST /refresh`): https://spec.matrix.org/latest/client-server-api/#refreshing-access-tokens
- Synapse JWT login: https://element-hq.github.io/synapse/latest/jwt.html
- Synapse `jwt_config` / `refreshable_access_token_lifetime`: https://element-hq.github.io/synapse/latest/usage/configuration/config_documentation.html
- Synapse Admin API (users): https://element-hq.github.io/synapse/latest/admin_api/user_admin_api.html
- Synapse behind a reverse proxy: https://element-hq.github.io/synapse/latest/reverse_proxy.html

Grafana / Nginx

- Run Grafana behind a reverse proxy (sub-path): https://grafana.com/tutorials/run-grafana-behind-a-proxy/
- Grafana config (`root_url`, `serve_from_sub_path`, `allow_embedding`): https://grafana.com/docs/grafana/latest/setup-grafana/configure-grafana/
- Auth proxy: https://grafana.com/docs/grafana/latest/setup-grafana/configure-security/configure-authentication/auth-proxy/
- Kiosk mode / dashboard URL params: https://grafana.com/docs/grafana/latest/dashboards/use-dashboards/
- Nginx `auth_request`: https://nginx.org/en/docs/http/ngx_http_auth_request_module.html

Next.js

- Environment variables: https://nextjs.org/docs/app/guides/environment-variables
- Client components: https://nextjs.org/docs/app/getting-started/server-and-client-components
