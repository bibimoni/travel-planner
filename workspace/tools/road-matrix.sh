#!/usr/bin/env bash
# Computes the road times and paths between all places with a Valhalla server of our own and writes them to
# seed/roads/roads.json, which the seed job loads everywhere else. Heavy: run it by hand, never in CI.
#
#   tools/road-matrix.sh        download, build, compute, export, stop; run again to continue
#
# It uses the Compose stack's own database, so the places come from there. Settings from the environment:
#   ROADS_CPUS=4 ROADS_MEMORY=6g   limits of the router
#   ROADS_DATA=./.roads            the map and the router's files; delete it for a newer map
#   ROADS_MAP_URL                  the OpenStreetMap extract
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
export ROADS_DATA=${ROADS_DATA:-./.roads}
map_url=${ROADS_MAP_URL:-https://download.geofabrik.de/asia/vietnam-latest.osm.pbf}
map=$ROADS_DATA/map.osm.pbf
out=seed/roads/roads.json
compose=(docker compose --profile roads)

step() { echo "road-matrix: $1 at $(date +%T), ${SECONDS}s since the start, $(du -sh "$ROADS_DATA" | cut -f1) on disk"; }

mkdir -p "$ROADS_DATA" "$(dirname "$out")"
if [ ! -f "$map" ]; then
  step "downloading the map"
  # -R keeps the date of the extract, which names the map version.
  curl -fL -R --retry 3 -o "$map.part" "$map_url"
  expected=$(curl -fsSL "$map_url.md5" | cut -d' ' -f1)
  actual=$(openssl md5 -r "$map.part" | cut -d' ' -f1)
  [ "$expected" = "$actual" ] || { echo "road-matrix: the map is damaged, delete $map.part and run again" >&2; exit 1; }
  mv "$map.part" "$map"
fi
version=$(basename "$map_url" -latest.osm.pbf)-$(date -r "$map" +%Y%m%d)

"${compose[@]}" build roads
trap '"${compose[@]}" rm --stop --force router' EXIT
# The router completes this file with its defaults at every start.
cp config/router/valhalla.json "$ROADS_DATA/valhalla.json"
step "building the routing tiles of $version"
"${compose[@]}" up --detach --wait router
step "computing the matrices and paths"
"${compose[@]}" run --rm roads -config /config/api/config.yaml -map-version "$version" compute
step "exporting"
"${compose[@]}" run --rm -T roads -config /config/api/config.yaml export >"$out.part"
mv "$out.part" "$out"
peak=$("${compose[@]}" exec -T router cat /sys/fs/cgroup/memory.peak)
step "finished"
echo "road-matrix: the router used at most $((peak / 1024 / 1024)) MiB; $out is $(du -h "$out" | cut -f1)"
