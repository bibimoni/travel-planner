-include .env
export

.PHONY: run build test lint migrate-up migrate-down

run:
	go run .

build:
	go build -o bin/server .

test:
	go test ./...

lint:
	@test -z "$$(gofmt -l .)" || (gofmt -l .; exit 1)
	go vet ./...

migrate-up:
	psql "$(DATABASE_URL)" -q -v ON_ERROR_STOP=1 -f migrations/000001_init_schema.up.sql

migrate-down:
	psql "$(DATABASE_URL)" -q -v ON_ERROR_STOP=1 -f migrations/000001_init_schema.down.sql
