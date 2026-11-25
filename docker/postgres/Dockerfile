# Official PostgreSQL 19 (Debian trixie) + PostGIS from the PGDG apt repository
# that the official image already configures. The schema needs PostGIS (geo_point).
FROM postgres:19-trixie

RUN apt-get update \
 && apt-get install -y --no-install-recommends "postgresql-${PG_MAJOR}-postgis-3" \
 && rm -rf /var/lib/apt/lists/*
