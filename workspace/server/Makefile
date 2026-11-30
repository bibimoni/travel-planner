# Secrets come from .env; everything else from config.yaml.
#   HARMOTREK_DATABASE__URL  runtime login (harmotrek_api)
#   MIGRATE_DATABASE_URL     migration login (harmotrek_migrator); defaults to the runtime URL
-include .env
export
MIGRATE_DATABASE_URL ?= $(HARMOTREK_DATABASE__URL)

.PHONY: run build test test-integration lint docs migrate-up migrate-down

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

test-integration:
	TEST_DATABASE_URL="$(HARMOTREK_DATABASE__URL)" TEST_API_DATABASE_URL="$(HARMOTREK_DATABASE__URL)" go test -count=1 ./internal/repository

docs:
	go tool swag fmt
	go tool swag init -g cmd/api/main.go -o docs --parseInternal --outputTypes go,yaml

lint:
	@test -z "$$(gofmt -l .)" || (gofmt -l .; exit 1)
	go vet ./...

# Plain psql, no version table: for a scratch database. Compose uses golang-migrate.
migrate-up:
	for f in $$(ls migrations/*.up.sql | sort); do psql "$(MIGRATE_DATABASE_URL)" -q -v ON_ERROR_STOP=1 -f $$f || exit 1; done

migrate-down:
	for f in $$(ls migrations/*.down.sql | sort -r); do psql "$(MIGRATE_DATABASE_URL)" -q -v ON_ERROR_STOP=1 -f $$f || exit 1; done
