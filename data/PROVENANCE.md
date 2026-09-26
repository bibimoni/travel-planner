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
| numeric fees | **synthetic** category base × jitter (85% of POIs pay); `fee_kind = per_person` iff fee > 0 — with one opt-in exception: `tools/build_instances.py --time-priced` converts one leisure venue to `fee_kind = per_minute`, fee 0.58 kVND·min−1 per party, grounded on the TNGo e-bike official block (“Vé 60 phút 35.000 VNĐ/vé” ⇒ 35,000 VNĐ / 60 min = 583.3 VNĐ·min−1 per rider; tngo.vn, retrieved 2026-09-26; verbatim lines frozen in `data/external/tngo_vn_tariff_2026-09-26.txt`; the classic-bike điểm tariff is NOT converted — no official điểm↔VNĐ cash rate is fetchable). Default/pilot builds never pass the flag: no committed pilot instance carries `per_minute` | builder; freeze per row below |
| capacities | **synthetic**: 25% of POIs draw cap ∈ {2, 4, 8} | builder |
| fatigue φ/ψ rates, recovery structure, and member limits W_h | **grounded, with disclosed conventions** (R3 energy recast; per-constant measured-vs-fit truth table below) — constants of the *regenerated* instances: ψ^walk = 2.8 kcal/min net at M = 60 kg, φ = duration × 1.3 kcal/min net, W_h per archetype (710.4 / 1031.8 / 1276.5 / 1571.6 kcal). **Interim state disclosure:** pre-recast committed instance bytes still carry the superseded synthetic constants (φ_i = duration/45·(1 ± 0.125); W_h = 10–14) until the R3 migration commit regenerates them and re-pins the byte-identity gate in the same commit | builder; anchors cited from the FAO 2004 freeze (below) |
| travel buckets / mode | **synthetic** rush-hour speed-divisor profile (walk 4.5 km/h; FIFO by speed integration per SPEC_CORE §2 rev. 2); distances = haversine over **real** coordinates. Multi-mode instances (R3 item 4) add the `grabcar_hn` mode whose fare constants are the Grab anchor row below (freeze file governs; licensing note below) | builder |
| money budget G | **synthetic**: 0.7 × (party fees of the cheapest 60% of POIs + lodging 300/night × days) | builder |

## External anchors added at the R3 round (item 2: energy recast; item 6: TNGo tariff)

| anchor / field | value | provenance / class |
|---|---|---|
| FAO/WHO/UNU 2004 energy-requirement anchors (Schofield BMR equations as Table 5.2 rows; PAL bands 1.40–1.69 / 1.70–1.99 / 2.00–2.40; requirement rows 2 800 / 2 300 / 2 400 kcal) | **cited** — verbatim excerpts frozen in-repo at `data/external/fao2004_human_energy_requirements_excerpt.md` (that file, not the network, is the reproduction terminus); report ISBN 92-5-105212-3; official site `fao.org/4/Y5686E/` script-blocked, read via Wayback capture (access route only); retrieved 2026-09-26 | decision record `reviews/decision_r3_item2_rev2_energy-budget.md`; bib key `fao2004energy` |
| WHO anchor (sanity note only) | adult mean BMI, Vietnam 2016, crude, NCD-RisC-modeled: male 21.9 [95% CI 21.4–22.5]; both-sexes 21.9 | **cited, non-load-bearing** — WHO GHO API, indicator `NCD_BMI_MEANC`, filter `SpatialDimension eq 'VNM' and TimeDimension eq 2016`, endpoint `https://ghoapi.azureedge.net/api/NCD_BMI_MEANC`, retrieved 2026-09-26; role: sanity note for adopting the 55–70 kg FAO rows; never used as a number inside any budget |
| TNGo public-bike tariff, Hanoi (R3 item 6) | classic-bike block “Vé lượt 10.000 điểm TNGo/lượt — Thời lượng 60 phút — Cước phí quá thời lượng 3.000 điểm/15 phút”; e-bike VNĐ blocks “Vé 15 phút 10.000 VNĐ/vé”, “Vé 30 phút 20.000 VNĐ/vé”, “Vé 60 phút 35.000 VNĐ/vé”, “Vé 3 giờ 60.000 VNĐ/vé” | **cited** — `tngo.vn` tariff section (operator vantaiso.com.vn) fetched HTTP 200 and re-verified live at freeze time 2026-09-26 (every quoted line grep-checked verbatim); freeze file `data/external/tngo_vn_tariff_2026-09-26.txt` is the reproduction terminus; Wayback capture `20241009093915` (digest 4TG3UMJAFQVTY4OR5JBF42XNWJDHL6XD) is the structural anchor — the classic line is verbatim in the capture, the e-bike VNĐ blocks postdate it, so for those the freeze file governs (amendment A2(iv)); decision record `reviews/decision_r3_item6_per-minute-fees.md`; bib key `tngo2026tariff`. Load-bearing use: the per_minute builder example’s 0.58 kVND·min−1 rate (583.3 VNĐ·min−1 per-rider anchor re-scoped to per-party; diversion from the anchor’s per-rider convention is printed in the paper’s F5 remark) |
| GrabCar 4-seat HN fare anchor (R3 item 4) | minimum fare 25.000đ covering the first 2 km; 8.500đ/km; 400đ/min traversal | **cited** — official page `grab.com/vn/car/` (redirects to `/vn/transport/car/`, HTTP 200, 185,309 B), retrieved 2026-09-26, re-verified verbatim at the R3 defense; surge disclaimer present on the page and excluded from the model. Freeze file `data/external/grab_vn_car_fares_2026-09-26.txt` (verbatim quoted lines) **is the only provenance route**: the 2024-10 Wayback route is a 302→`/vn/transport/car/` chain whose capture is non-content-bearing (JS-rendered page) — permanence is provided by this in-repo record, not the archive (J3-Q6). The UNVERIFIED repo-side fare constants formerly asserted in `tools/viz_server.py` (the pre-freeze digit set, see amendment A8's acceptance grep) never had an official source and are superseded by this freeze; the viz note is explicitly labeled a stale approximation. Model mapping: `grabcar_hn` Mode = base_fare 25,000 VNĐ (base_km 2) + 8,500 VNĐ/km + 400 VNĐ/min on bucket-free base durations; decision record `reviews/decision_r3_item4_per-leg-modes.md`; bib key `zhong2023multiday` (model class); see the licensing note below |

**Negative assertion (standing acceptance rule, J3-Q4):** the National Nutrition Survey
2019–20 (National Institute of Nutrition / MoH) and WHO STEPS Vietnam 2009/2015/2021 are
**UNVERIFIED — fetch failed (unfetchable to scripted clients), excluded**: they are not cited
in any load-bearing role and appear **nowhere** in `paper/`, `spip/`, `data/instances/`,
`experiments/`, `tools/`, or `SPEC_CORE.md` — this note is their single permitted in-repo
mention. Acceptance grep (must return no hits):
`grep -rnE "STEPS|Nutrition Survey|nin\.vn|viendinhduong" paper/ spip/ data/instances/ experiments/ tools/ SPEC_CORE.md`

### F7 energy recast — per-constant measured-vs-fit truth table (verbatim per amendment B7)

This classification appears identically here and in the paper's F7 remark. No constant in the
recast ships as "grounded" unless it sits in the first two rows of this table.

| constant | value(s) | class |
|---|---|---|
| BMR equations & coefficients | Table 5.2 rows | **cited** (FAO 2004 Table 5.2, frozen per B6) |
| PAL bands | 1.40–1.69 / 1.70–1.99 / 2.00–2.40 | **cited** (Table 5.3) |
| Palette picks per archetype | 1.55 / 1.75 / 1.80 / 1.90 | **within-band researcher pick** (band cited; point disclosed, not grounded) |
| Body masses | {55, 60, 70} kg | **within-cited-table researcher pick** (rows cited; pick disclosed; WHO-GHO BMI 21.9 sanity note only, never derivational) |
| W_h decomposition | W_h = (PAL−1)·BMR | **derived** from the report's own definitions (PAL = TEE/BMR; resting ≈ 1×BMR; labeled derived, not a printed row) |
| Small-grid budget | W = 750 kcal | **within-band researcher pick, fit to preserve the 1.33 experimental corner** — fit-to-outcome; disclosed and covered by the B5 sensitivity arm |
| Meal credit | r_meal = 550 kcal | **instrument-free convention** (no instrument exists; see the J3-lane negative assertion: no meal-energy instrument is fetchable this round) |
| Meal cap | r_meal ≤ ⅓ daily row requirement | **instrument-free convention** — invented round fraction |
| `recovery_cap` C_max | default = r_meal | **instrument-free convention**; loader-level abuse guard, not physiology |

Meal-cap wording, verbatim replacement for the record's struck "derivable" claim:

> "…rule `r_meal ≤ (1/3) × daily requirement` … — an invented convention: a round one-third
> fraction of the table-row daily requirement, chosen for interpretability; nothing in the
> fetched material supports any specific meal-size bound."

### Commercial web sources (J3-Q7, amendment A9 of the item-4 record; items 4+6)

Cross-referenced from the numeric-fees row (per_minute TNGo anchor) and the travel buckets/mode
row (Grab anchor) above, and from the paper's F5/fare footnote.

> **Commercial web sources.** This package quotes individual published fare points from two Hanoi
> operator pages: Grab (grab.com/vn/car/ — three numbers: minimum fare covering the first 2 km,
> per-km, per-minute, retrieved 2026-09-26) and TNGo (tngo.vn — classic-bike block/overage prices
> in điểm TNGo and e-bike block prices in VNĐ, retrieved 2026-09-26). What is quoted are isolated
> factual data points (prices), not creative content; no bulk table, screenshot, logo, or page
> design is reproduced, and each point carries its retrieval date above. Grab and TNGo are
> trademarks of their owners; quotation is nominative, for scientific comparison only, and implies
> no affiliation or endorsement. **No TomTom content is used anywhere in this repository or paper**:
> TomTom's Hanoi traffic-index figures were declared UNVERIFIED (client-side-fetchable page;
> ToS-scrutinized), are excluded from every load-bearing role, and appear only as an "UNVERIFIED,
> not used" note in the item-1 decision trail.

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
