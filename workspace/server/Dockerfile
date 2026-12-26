# Gin API: build with the Go toolchain, run from scratch (only the binary and CA roots).
FROM golang:1.27.5-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Regenerate Swagger docs so the image always matches the annotations.
RUN go tool swag init -g cmd/api/main.go -o docs --parseInternal --outputTypes go,yaml --quiet
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
# The one-shot `seed` Compose job reuses this image.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/backfill-embeddings ./cmd/backfill-embeddings
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/reconcile-rooms ./cmd/reconcile-rooms
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/roads ./cmd/roads

FROM scratch
# CA roots for outbound HTTPS and tzdata for Asia/Ho_Chi_Minh plan timestamps.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=build /out/api /api
COPY --from=build /out/seed /api-seed
COPY --from=build /out/backfill-embeddings /api-backfill-embeddings
COPY --from=build /out/reconcile-rooms /api-reconcile-rooms
COPY --from=build /out/roads /api-roads
# scratch has no /etc/passwd; run as the conventional "nobody" UID/GID.
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/api"]
