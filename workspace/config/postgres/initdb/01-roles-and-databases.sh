#!/bin/sh
# Provisioning: runs once, as the superuser, on an empty data directory (docker-entrypoint-initdb.d).
# In production the same roles are created by the infrastructure tool (Terraform, cloud console…);
# migrations only ever refer to the NOLOGIN group roles, so they run unchanged everywhere.
#
#   NOLOGIN group roles (hold privileges)      LOGIN users (hold passwords, from .env)
#   harmotrek_owner  owns the schema       ◄── harmotrek_migrator   used by `migrate`
#   harmotrek_rw     read/write rows       ◄── harmotrek_api        used by Gin API
#   harmotrek_ro     read rows                 (no login yet)
#                                              monitor  ∈ pg_monitor   used by Alloy
#                                              synapse  owns database synapse
set -eu

psql -v ON_ERROR_STOP=1 --username postgres --dbname postgres \
  -v migrator_pw="$HARMOTREK_MIGRATOR_PASSWORD" \
  -v api_pw="$HARMOTREK_API_PASSWORD" \
  -v synapse_pw="$SYNAPSE_DB_PASSWORD" \
  -v monitor_pw="$MONITOR_DB_PASSWORD" <<'SQL'
-- Group roles: stable names, no passwords, referenced by migrations.
CREATE ROLE harmotrek_owner NOLOGIN;
CREATE ROLE harmotrek_rw    NOLOGIN;
CREATE ROLE harmotrek_ro    NOLOGIN;

-- Login users: one per consumer; rotate by creating a new user in the same group.
CREATE ROLE harmotrek_migrator LOGIN PASSWORD :'migrator_pw' IN ROLE harmotrek_owner;
CREATE ROLE harmotrek_api      LOGIN PASSWORD :'api_pw'      IN ROLE harmotrek_rw;
CREATE ROLE monitor            LOGIN PASSWORD :'monitor_pw'  IN ROLE pg_monitor;
CREATE ROLE synapse            LOGIN PASSWORD :'synapse_pw';

-- The migrator acts as the owner role, so every object it creates (including
-- golang-migrate's schema_migrations) belongs to harmotrek_owner, not to a login user.
ALTER ROLE harmotrek_migrator SET role = 'harmotrek_owner';

CREATE DATABASE harmotrek OWNER harmotrek_owner;
REVOKE ALL ON DATABASE harmotrek FROM PUBLIC;
GRANT CONNECT ON DATABASE harmotrek TO harmotrek_rw, harmotrek_ro, monitor;

-- Synapse requires C collation and ctype (Synapse docs: "Set up database").
CREATE DATABASE synapse OWNER synapse
  ENCODING 'UTF8' LC_COLLATE 'C' LC_CTYPE 'C' TEMPLATE template0;
SQL

psql -v ON_ERROR_STOP=1 --username postgres --dbname harmotrek <<'SQL'
-- Only the owner may create objects in public (PostgreSQL 15+ default; stated explicitly).
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
-- Extensions need a superuser, so they belong to provisioning, not to migrations.
-- (000001's CREATE EXTENSION IF NOT EXISTS is then a no-op.)
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS vector;
SQL
