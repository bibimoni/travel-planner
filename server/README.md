# server

Gin API của HarmoTrek: Go, Gin, PostgreSQL (pgx v5).

## Cấu trúc

The layering follows [bxcodec/go-clean-arch](https://github.com/bxcodec/go-clean-arch) v4, flattened to one level:

```text
server/
├── main.go        # composition root: dựng mọi phụ thuộc, tiêm qua constructor
├── config/        # đọc biến môi trường
├── domain/        # thực thể và lỗi dùng chung; không import gói nào khác trong module
├── trip/          # use case; khai báo interface Repository mà nó cần
├── postgres/      # hiện thực repository bằng pgx
├── rest/          # adapter HTTP (Gin); khai báo interface TripService mà handler cần
└── migrations/    # sinh từ eerd/mapping (build.sh); không sửa tay
```

Chiều phụ thuộc: `rest → trip → domain ← postgres`. `main` là nơi duy nhất nối chúng lại với nhau:

```go
tripSvc := trip.NewService(postgres.NewTripRepository(pool))
srv := &http.Server{Handler: rest.NewRouter(pool, tripSvc)}
```

Interface được khai báo ở phía dùng (`trip.Repository`, `rest.TripService`), nên mỗi tầng kiểm thử được bằng fake mà không cần mock framework.

Thêm một module mới, ví dụ `poll`: tạo `poll/service.go` (use case và interface repository), `postgres/poll.go`, `rest/poll.go`, rồi nối chúng trong `main.go`.

## Chạy

```sh
cp .env.example .env               # sửa DATABASE_URL
make migrate-up                    # cần psql và extension PostGIS
make run
curl -X POST localhost:8080/api/v1/trips -d '{"name":"Đà Lạt"}' -H 'Content-Type: application/json'
```

| Lệnh | Việc |
|---|---|
| `make test` | Unit test. Thêm `TEST_DATABASE_URL` để chạy cả integration test ở `postgres/`. |
| `make migrate-up` / `make migrate-down` | Áp dụng hoặc hoàn tác `migrations/` bằng `psql`. |
| `make lint` | `gofmt` và `go vet`. |

Tên tệp migration theo quy ước `golang-migrate`. Nếu sau này dùng CLI đó, `migrate -path migrations -database "$DATABASE_URL" up` chạy được ngay.
