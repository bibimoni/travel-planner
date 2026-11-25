# Triển khai bằng Docker Compose

Toàn bộ hệ thống chạy trên một máy, theo Mục *Triển khai và giám sát* của báo cáo. Tệp Compose là `compose.yaml` ở thư mục gốc.

```sh
cp .env.example .env        # điền bí mật (openssl rand -hex 32)
docker compose up -d --build
open http://localhost        # Next.js; /api → Gin API; /_matrix → Synapse
```

## Cấu hình và bí mật

| Ở đâu | Chứa gì | Commit? |
|---|---|---|
| `config/<dịch vụ>/` | Mọi cấu hình không bí mật, mount read-only vào container | Có |
| `.env` (thư mục gốc) | Chỉ bí mật: mật khẩu CSDL, khóa Synapse, khóa S3, `AUTH_SECRET`, … | Không (git-ignored) |

Bí mật đi vào container theo ba cách, tùy dịch vụ có đọc được biến môi trường hay không:

| Dịch vụ | Cách nhận bí mật |
|---|---|
| Gin API | Biến `HARMOTREK_DATABASE__URL`, koanf ghi đè lên `config/api/config.yaml` |
| Next.js, Grafana, Redis, PostgreSQL | Biến môi trường mà image hỗ trợ sẵn |
| Synapse | `homeserver.yaml` có chỗ giữ `${VAR}`. `start.sh` thay giá trị lúc khởi động vào một bản sao trong `/tmp` của container; thiếu biến nào thì dừng và báo tên |
| SeaweedFS | `start.sh` sinh tệp danh tính S3 vào `/tmp` từ `S3_ACCESS_KEY`, `S3_SECRET_KEY` |
| Alloy | `sys.env("…")` trong `config.alloy` |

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
synapse ──► postgres (synapse, collation C)
migrate (chạy một lần) ──► postgres: áp dụng server/migrations bằng golang-migrate

alloy ──► loki       log của mọi container (loki.source.docker)
      └─► prometheus chỉ số đo: cAdvisor, postgres, redis, synapse, seaweedfs (remote_write)
grafana ◄── loki, prometheus (datasource provision sẵn)
```

| Dịch vụ | Image | Cấu hình |
|---|---|---|
| nginx | `nginx:1.28.0-alpine` | `config/nginx/` |
| web | build từ `workspace/frontend` | `config/web/web.env` |
| api | build từ `server` (`golang:1.27.4-trixie` → `scratch`) | `config/api/config.yaml` |
| migrate | `migrate/migrate:v4.18.3` | `server/migrations/` |
| synapse | `matrixdotorg/synapse:v1.130.0` | `config/synapse/` |
| postgres | build từ `docker/postgres` (`postgres:19-trixie` + PostGIS 3) | `config/postgres/initdb/` (chạy một lần khi volume rỗng) |
| redis | `redis:7.4-alpine` | `config/redis/redis.conf` (AOF) |
| seaweedfs | `chrislusf/seaweedfs:3.85` | `config/seaweedfs/start.sh` |
| alloy | `grafana/alloy:v1.9.0` | `config/alloy/config.alloy` |
| loki | `grafana/loki:3.5.0` | `config/loki/loki.yaml` |
| prometheus | `prom/prometheus:v3.4.0` | `config/prometheus/prometheus.yml` |
| grafana | `grafana/grafana:11.6.0` | `config/grafana/` |

Chưa có trong Compose: Rust worker, Harness (Pi) và OpenShell gateway.

## Lưu ý

- **Chỉ Nginx mở cổng.** Grafana mở thêm `127.0.0.1:3000` để quản trị trên chính máy chủ (`http://localhost:3000/grafana/`, đăng nhập `admin` với `GRAFANA_ADMIN_PASSWORD`).
- **`/grafana` qua Nginx cần Gin API.** Nginx hỏi `GET /api/v1/internal/auth/system-admin`. Endpoint này chưa có trong Gin API, nên đường dẫn `/grafana` qua Nginx sẽ lỗi cho tới khi có xác thực. Khi viết endpoint, trả 2xx kèm header `X-HarmoTrek-User` cho System Admin, 401/403 cho người khác. Grafana chỉ tin header danh tính từ địa chỉ cố định của Nginx (`172.28.0.10`).
- **TLS.** `config/nginx/conf.d/harmotrek.conf` phục vụ HTTP cho môi trường máy cá nhân. Khi triển khai thật, thêm server `listen 443 ssl http2` với chứng chỉ trong `config/nginx/certs/`, và đổi `public_baseurl` của Synapse cùng `AUTH_URL` sang `https://`.
- **Init PostgreSQL chỉ chạy một lần.** Đổi mật khẩu trong `.env` sau lần chạy đầu không đổi mật khẩu trong CSDL. Cần `ALTER ROLE … PASSWORD …`, hoặc xóa volume `postgres-data` nếu chưa có dữ liệu.
- **Mật khẩu CSDL nằm trong URL** (Gin API, migrate, Alloy), nên chỉ dùng ký tự an toàn cho URL. `openssl rand -hex` đáp ứng điều này.
