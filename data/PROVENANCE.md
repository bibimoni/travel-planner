# Data provenance — Hoàn Kiếm (Hanoi) OSM pilot snapshot

## Fetch record (real, authoritative, redistributable)

| field | value |
|---|---|
| data source | OpenStreetMap via the Overpass API |
| endpoint | `https://overpass-api.de/api/interpreter` (fallback mirror: `https://overpass.private.coffee/api/interpreter`, unused) |
| query | bbox `21.0195,105.8410,21.0395,105.8615` (Hoàn Kiếm district); nodes+ways with `tourism ∈ {attraction, museum, gallery, viewpoint, artwork}`, `historic ∈ {monument, memorial, archaeological_site}`, `amenity = theatre`, `tourism = hotel`; `out center tags;` — full text is the `QUERY` constant in `data/fetch_overpass.py` |
| retrieved at (UTC) | 2026-08-26T22:59:11Z (see `data/raw/overpass_hoankiem_fetch_meta.json`) |
| OSM base timestamp | 2026-08-26T22:58:15Z (`osm3s.timestamp_osm_base` in the raw response) |
| HTTP status / bytes / elements | 200 / 146,748 bytes / 458 elements |
| raw file | `data/raw/overpass_hoankiem_latest.json` (+ timestamped copy) |
| curated snapshot | `data/poi_snapshot.json` (61 named POIs in Overpass response order + **all 367 named hotel records**, sorted deterministically by (osm_type, osm_id); 30 unnamed elements dropped) |
| license | OpenStreetMap data © OpenStreetMap contributors, **ODbL 1.0** — <https://opendatacommons.org/licenses/odbl/1-0/>. Attribution + share-alike apply to derived databases; derived instance files in `data/instances/` carry this attribution. |
| fetch script | `data/fetch_overpass.py` (stdlib-only; exits nonzero rather than fabricating) |

## Per-field truth table

| experiment field | status | how produced |
|---|---|---|
| POI identity, name, coordinates, `category_raw` tag, hotel base identity | **real OSM** (ODbL) | fetch + `data/snapshot.py` curation; pilot base PINNED to OSM node 335641430 by osm_id |
| raw `opening_hours`, raw `fee`/`charge`, `wheelchair` tags | **real OSM**, kept verbatim in `meta.osm_*` of each place (not used directly: sparse) | snapshot |
| preference values `v_{hi}`, normalizers `R_h` | **synthetic** | `tools/build_instances.py`: category affinity of the member archetype × SHA256(osm_id\|member\|field\|seed) jitter ∈ [0.75, 1.25] × 10; `R_h = Σ_i v_{hi}` |
| time windows | **synthetic** archetypes by category (culture/art lunch-split 08:30–11:30 & 13:30–17:00; history morning-early; view long; leisure late), ±15 min hash jitter, clamped to the day horizon | builder |
| numeric fees | **synthetic** category base × jitter (85% of POIs pay); `fee_kind = per_person` iff fee > 0 | builder |
| capacities | **synthetic**: 25% of POIs draw cap ∈ {2, 4, 8} | builder |
| fatigue φ_i and member limits W_h | **synthetic**: φ_i = duration/45·(1 ± 0.125); W_h per archetype (10–14) | builder |
| travel buckets / mode | **synthetic** rush-hour speed-divisor profile (walk 4.5 km/h; FIFO by speed integration per SPEC_CORE §2 rev. 2); distances = haversine over **real** coordinates | builder |
| money budget G | **synthetic**: 0.7 × (party fees of the cheapest 60% of POIs + lodging 300/night × days) | builder |

## Pilot lodging base pin

The pilot lodging base is **PINNED to OSM node 335641430** ("Khách Sạn Đức Thái"), selected
by `osm_id` in `tools/build_instances.py` (`BASE_OSM_ID`, overridable via `--base-osm-id`)
— never by list position in the snapshot's `hotels` array. The pinned hotel is recorded in
each instance as `places[0]` with `places[0].meta.osm_id == 335641430` (and `start_base ==
"base_335641430"`). Instance files are **byte-frozen** (regeneration must reproduce
`data/instances/*.json` byte-for-byte), so the snapshot truncation/base rule is disclosed
here and in the snapshot header (`hotel_records_stored`) rather than by editing instance
provenance. `tools/verify_pilot_byte_identity.py` re-proves all three gates.

## Coverage caveats (relevant to the paper's threats-to-validity)

- `opening_hours` present on 9/61 POIs (14.8%) — matches the known OSM sparsity, especially
  outside Europe; hence synthetic windows for experiments.
- `wheelchair` present on 1/61 POIs (1.6%) — global OSM coverage is ~0.03% of all objects
  (RESEARCH_NOTES §6.9). Pilot policy: `wheelchair=no` pins inaccessibility only for the
  designated mobility-limited member (last member, parties ≥ 2); **"unknown" is treated as
  accessible** in the pilot — a policy choice, not a measurement.
- Way geometry uses the Overpass `center` (not a polygon centroid) — recorded per record as
  `geom: "center"`.
- The snapshot is one small, dense, walkable district; it is a pilot, not a coverage claim.
- Single day's OSM state; re-running the fetch yields a fresh snapshot (timestamps above are
  the ones the committed artifacts were built from).
