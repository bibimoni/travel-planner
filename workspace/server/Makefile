# Settings live in config/api/config.yaml (Compose). .env here only feeds the database targets below.
#   HARMOTREK_DATABASE__URL  runtime login (harmotrek_api)
#   MIGRATE_DATABASE_URL     migration login (harmotrek_migrator); defaults to the runtime URL
-include .env
export
MIGRATE_DATABASE_URL ?= $(HARMOTREK_DATABASE__URL)
TEST_REDIS_URL ?= $(patsubst %/0,%/15,$(HARMOTREK_REDIS__URL))

.PHONY: build test test-integration lint docs docs-check check hooks migrate-up migrate-down backfill-embeddings

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

test-integration:
	TEST_DATABASE_URL="$(HARMOTREK_DATABASE__URL)" TEST_API_DATABASE_URL="$(HARMOTREK_DATABASE__URL)" go test -count=1 ./internal/repository
	TEST_REDIS_URL="$(TEST_REDIS_URL)" go test -count=1 ./internal/platform
	TEST_DATABASE_URL="$(MIGRATE_DATABASE_URL)" TEST_REDIS_URL="$(TEST_REDIS_URL)" go test -count=1 ./internal/e2e

backfill-embeddings:
	HARMOTREK_PLANS__WORKER_CONFIG_PATH=../config/worker/config.yaml \
		go run ./cmd/backfill-embeddings -config ../config/api/config.yaml \
		-worker-config ../config/worker/config.yaml \
		-file ../seed/hoankiem/pilot_hoankiem_n60_d2_p4.json

SWAG_INIT = go tool swag init -g cmd/api/main.go -o docs --parseInternal --outputTypes go,yaml --quiet

docs:
	go tool swag fmt
	$(SWAG_INIT)

# Fails when docs/ differs from what the annotations generate (compared with the index, so staged docs count).
docs-check:
	@$(SWAG_INIT)
	@unset GIT_DIR GIT_PREFIX; git diff --quiet -- docs || (echo "docs/ is stale: run 'make docs' and commit docs/"; git diff --stat -- docs; exit 1)

# What the pre-commit hook and CI run.
check: lint docs-check test

# Use the repo's shared hooks (workspace/frontend/.husky) without installing frontend dependencies.
hooks:
	git config core.hooksPath workspace/frontend/.husky

lint:
	@test -z "$$(gofmt -l .)" || (gofmt -l .; exit 1)
	go vet ./...

# Plain psql, no version table: for a scratch database. Compose uses golang-migrate.
migrate-up:
	for f in $$(ls migrations/*.up.sql | sort); do psql "$(MIGRATE_DATABASE_URL)" -q -v ON_ERROR_STOP=1 -f $$f || exit 1; done

migrate-down:
	for f in $$(ls migrations/*.down.sql | sort -r); do psql "$(MIGRATE_DATABASE_URL)" -q -v ON_ERROR_STOP=1 -f $$f || exit 1; done
