# Secrets (HARMOTREK_DATABASE__URL) come from .env; everything else from config.yaml.
-include .env
export

.PHONY: run build test test-integration lint migrate-up migrate-down

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

test-integration:
	TEST_DATABASE_URL="$(HARMOTREK_DATABASE__URL)" go test -count=1 ./internal/repository

lint:
	@test -z "$$(gofmt -l .)" || (gofmt -l .; exit 1)
	go vet ./...

migrate-up:
	psql "$(HARMOTREK_DATABASE__URL)" -q -v ON_ERROR_STOP=1 -f migrations/000001_init_schema.up.sql

migrate-down:
	psql "$(HARMOTREK_DATABASE__URL)" -q -v ON_ERROR_STOP=1 -f migrations/000001_init_schema.down.sql
