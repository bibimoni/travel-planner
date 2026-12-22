# server

Gin API của HarmoTrek.

| Phần | Thư viện |
|---|---|
| Web | Gin |
| CSDL | GORM trên PostgreSQL (driver pgx v5); lược đồ do `migrations/*.sql` quản lý, không dùng AutoMigrate |
| Cấu hình | koanf: `workspace/config/api/config.yaml` + biến môi trường |
| Log | zerolog (console có màu khi `environment: development`, JSON ở môi trường khác) |
| Test | testify (`assert`, `require`, `mock`) |

## Cấu trúc

Kết hợp hai nguồn:

- [kienmatu/togo](https://github.com/kienmatu/togo), từ bài viết trên Viblo: `cmd/`, `internal/`, presenter tách khỏi handler.
- [bibimoni/Online-judge](https://github.com/bibimoni/Online-judge) (`submission-judge`): `InvokeUseCase(GetInput, Invoke, WriteOutput)`, use case có `Input`/`Output` riêng, và stack Gin + zerolog.

Không lồng thư mục sâu. Mỗi tầng là một package ngay dưới `internal/`:

```text
workspace/server/
├── cmd/api/main.go     # vòng đời tiến trình và hạ tầng runtime
├── .env.example        # URL CSDL cho make test-integration / migrate-up; chép thành .env (git-ignored)
├── migrations/         # sinh từ eerd/mapping (build.sh); không sửa tay
└── internal/
    ├── app/            # composition root dùng chung cho API và e2e test app
    ├── model/          # thực thể + lỗi miền; chỉ dùng thư viện chuẩn
    ├── repository/     # truy cập dữ liệu (GORM); struct dòng bảng là private
    ├── service/        # nghiệp vụ dùng lại được + hệ thống ngoài (Matrix, …)
    ├── usecase/        # mỗi hành động người dùng một hàm: Input → Output
    ├── controller/     # Invoke(GetInput, usecase, WriteOutput), presenter, map lỗi → HTTP
    ├── router/         # bảng route
    ├── middleware/     # request id + log theo request
    ├── config/         # Config (koanf) + logger
    ├── database/       # mở kết nối GORM
    └── archtest/       # test kiểm tra quy tắc import giữa các tầng
```

## Quy tắc phụ thuộc

```text
controller ──► usecase ──► service ──► repository ──► model
    │             │           │             │
    └─────────────┴───────────┴─────────────┴──► model   (tầng nào cũng được dùng model)
router ──► controller, middleware        cmd/api ──► mọi package
```

| Package | Được import (nội bộ) | Cấm |
|---|---|---|
| `model` | không có | mọi thư viện ngoài |
| `repository` | `model` | Gin |
| `service` | `model`, `repository` | Gin, GORM |
| `usecase` | `model`, `service` | Gin, GORM, `repository` |
| `controller` | `model`, `usecase` | GORM |
| `router` | `controller`, `middleware` | GORM |

`internal/archtest` kiểm tra bảng này mỗi lần chạy `go test ./...`. Import sai tầng làm test đỏ ngay, trước khi kịp thành vòng import. Thêm package mới dưới `internal/` mà chưa khai báo quy tắc cho nó cũng làm test đỏ.

Mỗi loại struct chỉ có một chỗ:

| Struct | Ở đâu |
|---|---|
| Thực thể (`Trip`, `TripDraft`) và lỗi miền | `model` |
| Struct dòng bảng có tag GORM | `repository`, unexported |
| Tham số repository (`CreateTripParams`) | `repository` |
| Input/Output của use case | `usecase` |
| JSON request/response | `controller` |

Mỗi repository, service và use case là một interface export kèm bản hiện thực unexported. Constructor trả về interface, nên tầng trên chỉ thấy interface và test dùng được `testify/mock`.

## Một endpoint đi qua các tầng

```text
POST /api/v1/trips
  controller.Invoke
    Input   toCreateTripInput        bind JSON → usecase.CreateTripInput
    Logic   usecase.CreateTrip
              model.NewTripDraft     kiểm tra tên
              service.ChatService.CreateRoom          → room_id (Matrix)
              service.TripService.Create
                repository.TripRepository.Create      groups + conversations + trips, một transaction
    Output  writeTrip → presentTrip  201 {"success": true, "data": {...}}
  lỗi ở bất kỳ bước nào → response.Error: mã và thông báo lấy từ model.Error (model/errors.go); lỗi khác → 500 INTERNAL_ERROR
```

Thêm một tính năng, ví dụ bình chọn: viết thêm `model/poll.go`, `repository/poll.go`, `service/poll.go`, `usecase/poll.go`, `controller/poll.go`, khai báo route trong `router.go`, rồi nối các constructor trong `internal/app`. E2e test app trong `internal/e2e/app_test.go` dùng lại composition root này.

## Cấu hình

| Nguồn | Chứa gì | Ví dụ |
|---|---|---|
| `workspace/config/api/config.yaml` | Mọi thứ không bí mật; Compose mount vào `/config/api/config.yaml` | `server.port: 8080`, `log.level: info` |
| Biến môi trường | Bí mật, do `compose.yaml` lấy từ `workspace/.env`; ghi đè tệp trên | `HARMOTREK_DATABASE__URL`, `HARMOTREK_SERVER__PORT=9000` |

Tên biến: tiền tố `HARMOTREK_`, dùng `__` để tách cấp lồng nhau. Đường dẫn tệp đổi bằng `-config`.

## Chạy

API chạy trong Docker Compose cùng cả hệ thống, xem `config/README.md`:

```sh
docker compose up -d --build api     # trong workspace/
curl -X POST localhost/api/v1/trips -H 'Content-Type: application/json' -d '{"name":"Đà Lạt"}'
```

| Lệnh | Việc |
|---|---|
| `make test` | Unit test và archtest |
| `make test-integration` | Test repository với CSDL thật (dùng URL trong `.env`) |
| `make lint` | `gofmt` + `go vet` |
| `make migrate-up` / `make migrate-down` | Chạy `migrations/` bằng `psql` |
