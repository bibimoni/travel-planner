#!/bin/sh
# Runs once, on an empty data directory (docker-entrypoint-initdb.d).
# Creates one database per owner. Passwords come from the environment (.env), never from this file.
set -eu

psql -v ON_ERROR_STOP=1 --username postgres --dbname postgres \
  -v harmotrek_pw="$HARMOTREK_DB_PASSWORD" \
  -v synapse_pw="$SYNAPSE_DB_PASSWORD" \
  -v monitor_pw="$MONITOR_DB_PASSWORD" <<'SQL'
CREATE ROLE harmotrek LOGIN PASSWORD :'harmotrek_pw';
CREATE ROLE synapse   LOGIN PASSWORD :'synapse_pw';
CREATE ROLE monitor   LOGIN PASSWORD :'monitor_pw';
GRANT pg_monitor TO monitor;

-- HarmoTrek business data. Schema comes from server/migrations (service "migrate").
CREATE DATABASE harmotrek OWNER harmotrek;

-- Synapse requires C collation and ctype (Synapse docs: "Set up database").
CREATE DATABASE synapse OWNER synapse
  ENCODING 'UTF8' LC_COLLATE 'C' LC_CTYPE 'C' TEMPLATE template0;
SQL

# PostGIS must be created by a superuser; the migration's CREATE EXTENSION IF NOT EXISTS is then a no-op.
psql -v ON_ERROR_STOP=1 --username postgres --dbname harmotrek \
  -c 'CREATE EXTENSION IF NOT EXISTS postgis;'
