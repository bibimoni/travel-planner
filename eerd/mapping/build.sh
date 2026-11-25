#!/usr/bin/env bash
# Sinh migration PostgreSQL từ schema.dbml.
#   up   = prelude.sql + dbml2sql(schema.dbml) + extras.sql
#   down = DROP mọi bảng, enum và domain do up tạo ra
# Ghi thẳng vào workspace/server/migrations/, thư mục migration duy nhất. Các migration viết tay
# (000002_… trở đi) nằm cùng thư mục đó và không do script này sinh ra.
# Cần Node.js; @dbml/cli được ghim phiên bản.
set -euo pipefail
cd "$(dirname "$0")"
DBML_CLI_VERSION=11.1.0
dir=../../workspace/server/migrations
out=$dir/000001_init_schema
mkdir -p "$dir"

gen=$(npx --yes -p "@dbml/cli@${DBML_CLI_VERSION}" dbml2sql schema.dbml --postgres)
{
  echo "-- Sinh bởi eerd/mapping/build.sh từ schema.dbml (@dbml/cli ${DBML_CLI_VERSION}). Không sửa tay."
  echo "BEGIN;"
  echo
  cat prelude.sql
  echo
  echo "$gen" | grep -v '^-- SQL dump generated' | grep -v '^-- Generated at'
  echo
  cat extras.sql
  echo
  echo "COMMIT;"
} > "$out.up.sql"

{
  echo "-- Sinh bởi eerd/mapping/build.sh. Hoàn tác 000001_init_schema.up.sql."
  echo "BEGIN;"
  grep -oE '^CREATE TABLE "[a-z_]+"' "$out.up.sql" | sed -E 's/CREATE TABLE "([a-z_]+)"/DROP TABLE IF EXISTS "\1" CASCADE;/' | tail -r
  grep -oE '^CREATE TYPE "[a-z_]+"' "$out.up.sql" | sed -E 's/CREATE TYPE "([a-z_]+)"/DROP TYPE IF EXISTS "\1";/' | tail -r
  echo 'DROP DOMAIN IF EXISTS geo_point;'
  echo "COMMIT;"
} > "$out.down.sql"

echo "wrote $out.up.sql ($(grep -c '^CREATE TABLE' "$out.up.sql") tables) and $out.down.sql"
