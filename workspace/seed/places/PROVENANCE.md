# Place data for Hà Nội, TP. Hồ Chí Minh and Đà Nẵng

Loaded by `cmd/seed` (`/api-seed`) together with `workspace/seed/compendium/activities.csv`.
Only real facts are stored: OpenStreetMap identity, name, coordinates, category/kind, links and
tags; official-site hours/fees where an official page was found. Hours and fees are
`prepared`, not `confirmed`: the team confirms them before they count as confirmed.
A field that could not be found on an official page stays `unknown` (never invented).
No MET value or kcal per place is written anywhere; energy comes from the activity table at
plan time.

## Sources

- Base set: `origin/LLM-research` `data/datasets/vn500/places.json` (curated from the
  2026-09-23 OpenStreetMap Overpass snapshot), filtered to the three cities:
  Hà Nội (55 places), TP. Hồ Chí Minh (55), Đà Nẵng (32). Three hotels, one per city,
  chosen as the nearest named hotel to each destination centroid in the research policy
  (`build_vn500_instance.py`): Vanmieu Hotel (node/1000087537), Khách sạn Sofitel Plaza
  Saigon (way/39598491), Phu An (node/12175129739).
- Licence: OpenStreetMap ODbL 1.0 (see `NOTICE`).
- Official opening hours/fees: read on 2026-12-23 from the venue or government page listed
  below. The page URL and check date are stored with each fact. Only the general adult
  price is stored; concession prices are not modelled.
- Activity codes for kinds matched by `places.activity_rules` come from the rule origin.
  `attraction` is too vague for a rule, so the implementer (AI) chose existing 2024 Adult
  Compendium codes and minutes in `ai-activities.json` with origin `ai`; no MET values are
  copied there. Museums, temples, theatres, cafés and similar kinds without a direct table
  entry use the nearest entry and are marked `nearest_match`.

## Held back (rule 3)

A place with no source link (wikidata, wikipedia or official website) or an improper name
(for example `fpt`, `Voi`, `Cầu`) is imported with `held_back = true`: it is in no plan and
no search until a person confirms it (`held_back = false`, `verification_status = verified`).
This leaves 53 active Hà Nội places, 40 TP. Hồ Chí Minh and 5 Đà Nẵng; the remaining 44
are in the review queue. Đà Nẵng therefore needs more confirmed places later.

## Official-site lookups (2026-12-23)

`prepared` means the fact was read on the linked official page; `unknown` means the page was
checked but did not state the fact, or no official page was found. Every row where a page is
listed is stored in `places.json` with that source and date.

### Hà Nội (20 popular places reviewed)

| Place | Official page | Hours | Fee |
|---|---|---|---|
| Bảo tàng Hà Nội | https://baotanghanoi.com.vn/ | Tue–Sun 09:00–17:00, Mon closed | 50,000 đ |
| Bảo tàng Hồ Chí Minh | https://baotanghochiminh.vn/gio-mo-cua.htm | Tue–Thu, Sat–Sun 08:00–12:00 & 14:00–16:30; Mon, Fri closed | 40,000 đ (international adult; Vietnamese free on the ticket page) |
| Bảo tàng Phụ nữ Việt Nam | https://baotangphunu.org.vn/tham-quan/ | Daily 08:00–17:00 | unknown (not on page) |
| Bảo tàng Lịch sử Quốc gia Việt Nam (2 OSM rows) | https://baotanglichsu.vn/vi/Articles/3107/gio-mo-cua ; .../3108/ve-va-le-phi | Tue–Sun 08:00–12:00 & 13:30–17:00, Mon closed | 40,000 đ |
| Nhà tù Hỏa Lò | https://hoalo.vn/Contact ; https://hoalo.vn/Home/Ve | Daily 08:00–17:00 | 50,000 đ |
| Đoan Môn (Hoàng thành Thăng Long) | https://hoangthanhthanglong.vn/ ; .../gia-ve-tham-quan-hoang-thanh-thang-long/ | Daily 08:00–17:00 | 100,000 đ |
| Cung Văn hóa Lao động Hữu nghị Việt Xô | https://cungvanhoalaodonghuunghivietxo.vn/ | unknown | unknown |
| Bảo tàng Dân tộc học Việt Nam | https://www.vme.org.vn/ (blocked) | unknown | unknown |
| Bảo tàng Lịch sử Quân sự Việt Nam | https://btlsqsvn.mod.gov.vn/ (unreadable) | unknown | unknown |
| Lăng Chủ tịch Hồ Chí Minh | no official page found | unknown | unknown |
| Chùa Một Cột | no official page found | unknown | unknown |
| Chùa Trấn Quốc | no official page found | unknown | unknown |
| Đền Ngọc Sơn | no official page found | unknown | unknown |
| Nhà thờ Lớn Hà Nội | no official page found | unknown | unknown |
| Nhà hát Lớn Hà Nội | no official page found | unknown | unknown |
| Phủ Chủ Tịch | no official page found | unknown | unknown |
| Bảo tàng Chiến thắng B52 | no official page found | unknown | unknown |
| Vườn bách thảo Hà Nội | no official page found | unknown | unknown |
| Hanoi Garden Restaurant | no official page found | unknown | unknown |
| Tháp Bút | no official page found | unknown | unknown |

### TP. Hồ Chí Minh (20 popular places reviewed)

| Place | Official page | Hours | Fee |
|---|---|---|---|
| Dinh Độc Lập | https://dinhdoclap.gov.vn/gio-tham-quan/ | Daily 07:00–18:00 | 80,000 đ (adult, palace + exhibition) |
| Bảo tàng Mỹ thuật TP.HCM | http://baotangmythuattphcm.com.vn/dat-ve | Daily 08:00–17:00 | 30,000 đ |
| Thảo Cầm Viên Sài Gòn | https://www.saigonzoo.net/p/bang-gia-ve-hp14.html ; .../ve-tham-quan | Daily 07:00–18:30 | 60,000 đ |
| Bảo Tàng FITO | https://fitomuseum.com.vn/ | Mon–Sun 08:30–17:00 | 180,000 đ |
| Chùa Vĩnh Nghiêm | https://www.vinhnghiemvn.com/ | Daily 07:00–21:00 | Free |
| Chợ Bến Thành | https://benthanhmarket.vn/ | unknown (not on page) | unknown |
| Bảo tàng Chứng tích Chiến tranh | https://www.baotangchungtichchientranh.vn/ (empty response) | unknown | unknown |
| Nhà hát Thành phố | https://saigonconcert.com/ (JS only) | unknown | unknown |
| Trụ sở UBND TP.HCM | https://vpub.hochiminhcity.gov.vn/ | unknown | unknown |
| Luu Bar | https://luubar.com/ | unknown | unknown |
| Nhà thờ Đức Bà Sài Gòn | no official visitor page found | unknown | unknown |
| Bưu điện Trung tâm Sài Gòn | no official visitor page found | unknown | unknown |
| Chùa Ngọc Hoàng | no official page found | unknown | unknown |
| Chùa Giác Lâm | no official page found | unknown | unknown |
| Nhà thờ Tân Định | no official page found | unknown | unknown |
| Đền thờ Vua Hùng | no official page found | unknown | unknown |
| Bảo tàng Hồ Chí Minh (TP.HCM) | no official page found | unknown | unknown |
| Bảo tàng Lực lượng Vũ trang miền Đông Nam Bộ | no official page found | unknown | unknown |
| Công viên Tao Đàn | no official page found | unknown | unknown |
| Bảo tàng Không quân phía Nam | no official page found | unknown | unknown |

### Đà Nẵng (20 popular places reviewed)

| Place | Official page | Hours | Fee |
|---|---|---|---|
| Bảo tàng Đà Nẵng | https://www.baotangdanang.vn/bao-tang-da-nang-1 ; https://danang.gov.vn/vi/w/bao-tang-da-nang-ap-dung-gia-ve-tham-quan-moi-tu-ngay-3-7-2025 | Daily 08:00–17:00 | 50,000 đ |
| Bảo tàng Mỹ thuật Đà Nẵng | https://www.baotangdanang.vn/danh-cho-du-khach/thong-tin-can-biet | Daily 08:00–17:00 | unknown (2026 notice is an image) |
| Bảo tàng Điêu khắc Chăm Đà Nẵng | https://chammuseum.vn/ve-tham-quan/ | Daily 07:00–17:00 | 60,000 đ |
| Nhà Trưng bày Hoàng Sa | https://nhatrungbayhoangsa.danang.gov.vn/chi-tiet-tin-tuc?d=895&c=4 | unknown — site announced a temporary suspension on 27/07/2026, so not prepared | unknown |
| Chợ Cồn | no official page found | unknown | unknown |
| Thuỷ Sơn (Ngũ Hành Sơn) | no official page found | unknown | unknown |
| Cầu Rồng | no official page found | unknown | unknown |
| Dragon's Head | no official page found | unknown | unknown |
| Cầu Sông Hàn | no official page found | unknown | unknown |
| Chùa Nam Sơn | no official page found | unknown | unknown |
| Bảo tàng Quân khu 5 | no official page found | unknown | unknown |
| Bảo tàng Hồ Chí Minh (Đà Nẵng) | no official page found | unknown | unknown |
| Chợ đêm Helio | no official page found | unknown | unknown |
| Art in Paradise Đà Nẵng | no official page found | unknown | unknown |
| Cầu Tiên Sơn | no official page found | unknown | unknown |
| Marble Mountains Museum | no official page found | unknown | unknown |
| Dinh Dong Museum and Café | no official page found | unknown | unknown |
| Bảo tàng Phật giáo | no official page found | unknown | unknown |
| Tượng Mẹ Nhu | no official page found | unknown | unknown |
| Love Bridge | no official page found | unknown | unknown |
