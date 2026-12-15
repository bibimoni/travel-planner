# Official PostgreSQL 19 + PostGIS (geo_point) + pgvector (embedding columns), from PGDG.
FROM postgres:19-trixie

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
    "postgresql-${PG_MAJOR}-postgis-3" \
    "postgresql-${PG_MAJOR}-pgvector" \
 && rm -rf /var/lib/apt/lists/*
