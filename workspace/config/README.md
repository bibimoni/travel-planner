# Triển khai bằng Docker Compose

Toàn bộ hệ thống chạy trên một máy, theo Mục *Triển khai và giám sát* của báo cáo. Tệp Compose là `workspace/compose.yaml`; chạy `docker compose` trong thư mục `workspace/`.

```sh
cp .env.example .env        # điền bí mật (openssl rand -hex 32)
docker compose --profile dev up -d --build
open http://localhost        # Next.js; /api → Gin API; /_matrix → Synapse
open http://localhost:8025   # hộp thư Mailpit, chỉ có trong profile dev
```

Khi triển khai thật, chạy `docker compose up -d --build` **không kèm profile `dev`** để không khởi động Mailpit. Đặt `SMTP_HOST` tới máy chủ SMTP sẵn có; Compose chuyển giá trị này thành `HARMOTREK_SMTP__HOST`, ghi đè `smtp.host` trong `config/api/config.yaml`. Môi trường phát triển mặc định dùng `mailpit` trong cùng mạng Compose.

## Cấu hình và bí mật

| Ở đâu | Chứa gì | Commit? |
|---|---|---|
| `config/<dịch vụ>/` | Mọi cấu hình không bí mật, mount read-only vào container | Có |
| `workspace/.env` | Chỉ bí mật: mật khẩu CSDL, khóa Synapse, khóa S3, `AUTH_SECRET`, … | Không (git-ignored) |

Bí mật đi vào container theo ba cách, tùy dịch vụ có đọc được biến môi trường hay không:

| Dịch vụ | Cách nhận bí mật |
|---|---|
| Gin API | Các biến `HARMOTREK_*`, gồm `HARMOTREK_AUTH__ACCESS_TOKEN_SECRET` (từ `AUTH_ACCESS_TOKEN_SECRET`), koanf ghi đè lên `config/api/config.yaml` |
| Harness | `HARNESS_SERVICE_TOKEN` chỉ để claim; run token riêng từng run cho events/status/tool; `LLM_API_KEY` chỉ đi qua provider OpenShell, hoặc được khai báo tùy chọn cho đường dev trực tiếp |
| Next.js, Grafana, Redis, PostgreSQL | Biến môi trường mà image hỗ trợ sẵn |
| Synapse | `homeserver.yaml` có chỗ giữ `${VAR}`. `start.sh` thay giá trị lúc khởi động vào một bản sao trong `/tmp` của container; thiếu biến nào thì dừng và báo tên |
| SeaweedFS | `start.sh` sinh tệp danh tính S3 vào `/tmp` từ `S3_ACCESS_KEY`, `S3_SECRET_KEY` |
| Alloy | `sys.env("…")` trong `config.alloy` |
| Rust worker | `RUST_WORKER_REDIS_URL` (Compose dựng từ `REDIS_PASSWORD`); `config.yaml` chỉ giữ giá trị mặc định |

Next.js không đọc tệp cấu hình riêng. Các giá trị `NEXT_PUBLIC_*` được biên dịch vào bundle nên là build argument trong `compose.yaml`; cấu hình lúc chạy nằm ở `config/web/web.env`.

## Dịch vụ

```text
                    :80
Internet ──► nginx ─┬─ /            → web (Next.js :3000)
                    ├─ /api/auth/   → web (Auth.js)
                    ├─ /api/        → api (Gin :8080), SSE không đệm
                    ├─ /_matrix     → synapse (:8008)
                    └─ /grafana/    → grafana (:3000), qua auth_request tới Gin API

api ──► postgres (harmotrek, PostGIS) · redis · seaweedfs (S3) · synapse (Admin API)
  ├─► worker (qua redis): đẩy tác vụ bộ giải, nhận kết quả
  └─► mailpit (SMTP, chỉ profile dev) hoặc SMTP_HOST có sẵn khi triển khai thật
worker ◄── redis (plan:solve:queue) ──► redis (plan:solve:results) ──► api
mailpit (giao diện thư phát triển) ◄── 127.0.0.1:8025
synapse ──► postgres (synapse, collation C)
migrate (chạy một lần) ──► postgres: áp dụng workspace/server/migrations bằng golang-migrate
seed (chạy một lần) ──► postgres: nạp bảng hoạt động Compendium và 3 điểm đến (Hà Nội, TP.HCM, Đà Nẵng) từ workspace/seed/ (lặp lại không sinh dòng mới)

alloy ──► loki       log của mọi container (loki.source.docker)
      └─► prometheus chỉ số đo: cAdvisor, postgres, redis, synapse, seaweedfs (remote_write)
grafana ◄── loki, prometheus (datasource provision sẵn)
```

| Dịch vụ | Image | Cấu hình |
|---|---|---|
| nginx | `nginx:1.30.9-alpine` | `config/nginx/` |
| web | build từ `workspace/frontend` | `config/web/web.env` |
| api | build từ `server` (`golang:1.27.5-trixie` → `scratch`) | `config/api/config.yaml` |
| migrate | `migrate/migrate:v4.20.1` | `workspace/server/migrations/` (chạy bằng `harmotrek_migrator`) |
| mailpit (chỉ profile `dev`) | `axllent/mailpit:v1.35.1` | SMTP :1025 trong Compose; giao diện thư tại `http://localhost:8025` |
| synapse | `matrixdotorg/synapse:v1.167.0` | `config/synapse/` |
| postgres | build từ `workspace/docker/postgres` (`postgres:19-trixie` + PostGIS 3) | `config/postgres/initdb/` (chạy một lần khi volume rỗng) |
| redis | `redis:8.12.2-alpine` | `config/redis/redis.conf` (AOF) |
| openshell-gateway + openshell-init + openshell-provision | `quay.io/ai-openshell/gateway:0.1.12` (CLI provisioner: `docker/openshell/`) | `config/openshell/`; provisioner tạo sandbox cho `docker compose up -d` |
| harness (chỉ profile `dev`) | build từ `workspace/harness`, cùng image với sandbox Pi 1.10.0 | `config/harness/`; poller outbound, không mở cổng |
| worker | build từ `worker` (`rust:1.95-slim-trixie` → `debian:trixie-slim`), `deploy.replicas` = số worker | `config/worker/config.yaml` |
| seed | `harmotrek/api:local`, chạy `/api-seed` một lần | `workspace/seed/` (`places/`, `compendium/`, `roads/` nếu có) |
| router + roads (chỉ profile `roads`) | `ghcr.io/valhalla/valhalla-scripted:3.9.3`; `harmotrek/api:local` chạy `/api-roads` | `tools/road-matrix.sh` tính thời gian và đường đi rồi ghi `workspace/seed/roads/roads.json`; `roads` trong `config/api/config.yaml`; `config/router/valhalla.json` |
| seaweedfs | `chrislusf/seaweedfs:4.57` | `config/seaweedfs/start.sh` |
| alloy | `grafana/alloy:v1.22.1` | `config/alloy/config.alloy` |
| loki | `grafana/loki:3.7.11` | `config/loki/loki.yaml` |
| prometheus | `prom/prometheus:v3.17.0` | `config/prometheus/prometheus.yml` |
| grafana | `grafana/grafana:13.4.0` | `config/grafana/` |

OpenShell provisioner tạo Harness thật (Pi 1.10.0 RPC) khi `docker compose up`. Harness claim run
và đăng events/status outbound; không có Gin → Harness ingress. Xem `docs/deploy.md` cho lệnh
production/dev và cách cập nhật prompt mà không build lại image.

## Vai trò PostgreSQL

Chia ba tầng: cấp phát (tạo vai trò, mật khẩu, extension), migration (lược đồ và `GRANT`), và lúc chạy (chỉ đọc/ghi dòng).

| Tầng | Ai làm | Ở đâu |
|---|---|---|
| Cấp phát | superuser, một lần | `config/postgres/initdb/` (môi trường thật: Terraform hoặc tạo tay, cùng tên vai trò) |
| Migration | `harmotrek_migrator`, mỗi lần phát hành | `workspace/server/migrations/`, dịch vụ `migrate` (golang-migrate) |
| Lúc chạy | `harmotrek_api` | Gin API |

```text
Vai trò nhóm (NOLOGIN, giữ quyền)          Người dùng đăng nhập (giữ mật khẩu từ .env)
harmotrek_owner  sở hữu mọi đối tượng  ◄── harmotrek_migrator   (phiên chạy với vai trò owner)
harmotrek_rw     SELECT/INSERT/UPDATE/DELETE ◄── harmotrek_api
harmotrek_ro     SELECT                     (chưa có người dùng)
pg_monitor                              ◄── monitor             (Alloy)
                                            synapse             (sở hữu CSDL synapse)
```

- Migration chỉ nhắc tới vai trò nhóm, nên không chứa bí mật và chạy được ở mọi môi trường. `000002_grants` cấp quyền cho bảng hiện có và đặt `ALTER DEFAULT PRIVILEGES`, nên bảng do migration sau tạo ra tự có quyền.
- `harmotrek_api` không `CREATE`, `DROP`, `ALTER`, `TRUNCATE` được, không tạo được vai trò, và không sửa được `schema_migrations`. `TestAPIRoleIsLeastPrivilege` kiểm tra điều này.
- Đổi mật khẩu: tạo người dùng mới trong cùng nhóm, đổi URL, rồi xóa người dùng cũ. Không cần migration.

## Lưu ý

- **Chỉ Nginx mở cổng ra ngoài.** Grafana mở thêm `127.0.0.1:3000`; profile `dev` mở Mailpit tại `127.0.0.1:8025` để quản trị/đọc thư trên chính máy chủ (Grafana: `http://localhost:3000/grafana/`, đăng nhập `admin` với `GRAFANA_ADMIN_PASSWORD`).
- **`/grafana` qua Nginx cần Gin API.** Nginx hỏi `GET /api/v1/internal/auth/system-admin`. Endpoint này chưa có trong Gin API, nên đường dẫn `/grafana` qua Nginx sẽ lỗi cho tới khi có xác thực. Khi viết endpoint, trả 2xx kèm header `X-HarmoTrek-User` cho System Admin, 401/403 cho người khác. Grafana chỉ tin header danh tính từ địa chỉ cố định của Nginx (`172.28.0.10`).
- **TLS.** `config/nginx/conf.d/harmotrek.conf` phục vụ HTTP cho môi trường máy cá nhân. Khi triển khai thật, thêm server `listen 443 ssl http2` với chứng chỉ trong `config/nginx/certs/`, và đổi `public_baseurl` của Synapse cùng `AUTH_URL` sang `https://`.
- **Init PostgreSQL chỉ chạy một lần.** Đổi mật khẩu trong `.env` sau lần chạy đầu không đổi mật khẩu trong CSDL. Cần `ALTER ROLE … PASSWORD …`, hoặc xóa volume `postgres-data` nếu chưa có dữ liệu.
- **Mật khẩu CSDL nằm trong URL** (Gin API, migrate, Alloy), nên chỉ dùng ký tự an toàn cho URL. `openssl rand -hex` đáp ứng điều này.
