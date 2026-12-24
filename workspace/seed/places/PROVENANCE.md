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
  (`build_vn500_instance.py`), stay the usual ones: Vanmieu Hotel (node/1000087537), Khách sạn Sofitel Plaza
  Saigon (way/39598491), Phu An (node/12175129739).
- Twelve more hotels, four per city, from OpenStreetMap (Overpass API, map of 2026-12-24 21:57 UTC). Taken from the
  hotels of the city area with a name, an official website, a star rating or a Wikidata entry, and an edit in 2024
  or later: each time the one that shortens the average distance from the places to their nearest hotel the most.
  Left out: node/13504233437, whose website is of a management company. Nobody checked prices or free rooms.
  - Hà Nội: Sofitel Legend Metropole Hà Nội (way/1582903175), https://www.sofitel-legend-metropole-hanoi.com/vi/
  - Hà Nội: Khách sạn Hà Nội Daewoo (way/1247039155), https://www.daewoohotel.com/
  - Hà Nội: Nesta Boutique Hotel Hanoi (way/1246805133), https://nestahotel.com.vn/en/hotel/nesta-boutique-hotel-hanoi-126
  - Hà Nội: Army Hotel (way/698018247), http://armyhotel.com.vn/
  - TP. Hồ Chí Minh: Khách sạn Nikko Saigon (way/289968621), https://www.hotelnikkosaigon.com.vn/
  - TP. Hồ Chí Minh: Saigon Hanoi Hotel (way/440707744), http://saigonhanoihotel.vn/
  - TP. Hồ Chí Minh: Khách sạn Rex Sài Gòn (way/39598474), https://www.rexhotelsaigon.com
  - TP. Hồ Chí Minh: Bay Hotel (way/409004249), https://www.bayhotelhcm.com/
  - Đà Nẵng: Hyatt Regency Danang Resort and Spa (way/164333086), https://www.hyatt.com/en-US/hotel/vietnam/hyatt-regency-danang-resort-and-spa/danhr
  - Đà Nẵng: Crowne Plaza Danang City Centre by IHG (way/1472741992), https://www.ihg.com/crowneplaza/hotels/us/en/da-nang/dadcc/hoteldetail
  - Đà Nẵng: Four Points by Sheraton Danang (way/693392824), https://www.marriott.com/en-us/hotels/dadfp-four-points-by-sheraton-danang/overview/
  - Đà Nẵng: Furama Resort (way/485212452), https://furamavietnam.com
- Licence: OpenStreetMap ODbL 1.0 (see `NOTICE`).
- Official opening hours/fees: read on 2026-12-23 from the venue or government page listed
  below, quoted verbatim from the sentence read on the page. The page URL and check date are
  stored with each fact. Only the price for a Vietnamese adult is stored; when a page gives a
  different foreign or local-resident price, that difference is noted below (our users are
  mostly Vietnamese). Concessions are not modelled.
- Seasonal hours: the schema stores one weekly schedule. Where an official page gives different
  summer and winter hours, the stored window is the safe intersection (the latest opening and
  earliest closing of the two seasons) so the planner never promises an hour that is closed;
  both seasons are quoted below.
- Conflicting official pages: the newest page wins and both are noted below. A page that was
  blocked, JS-only or an image is named as such; a fact from an image is recorded only where
  the image was actually read.
- Activity codes for kinds matched by `places.activity_rules` come from the rule origin.
  `attraction` is too vague for a rule, so the implementer (AI) chose existing 2024 Adult
  Compendium codes and minutes in `ai-activities.json` with origin `ai`; no MET values are
  copied there. Museums, temples, theatres, cafés and similar kinds without a direct table
  entry use the nearest entry and are marked `nearest_match`.

## Held back (rule 3)

A place with no source link (wikidata, wikipedia or official website) or an improper name
(for example `fpt`, `Voi`, `Cầu`) is imported with `held_back = true`: it is in no plan and
no search until a person confirms it (`held_back = false`, `verification_status = verified`).
This leaves 53 active Hà Nội places, 38 active TP. Hồ Chí Minh and 11 active Đà Nẵng (102
usable places); the remaining 38 are in the review queue (see
`.scratch/planner-realism/to-confirm.md`). Two official pages say their venue is temporarily
closed (`operating_status = 'closed'`, `places.json`), so they are imported but kept out of
plans and search: **Bảo tàng Hồ Chí Minh (TP.HCM, Bến Nhà Rồng)** and **Nhà thờ Đức Bà Sài
Gòn** (closed to tourists during restoration; see their entries below). Đà Nẵng therefore
still needs more confirmed places later.

## Official-site lookups (2026-12-23)

`prepared` means the fact was read on the linked official or government page; `unknown`
means the page was checked but did not state the fact, or no official page was found.
Every quote and link below was read on 2026-12-23.

### Hà Nội

#### Đoan Môn (Hoàng thành Thăng Long)
- Hours `08:00–17:00` daily. Quote: "Mở cửa từ 8h00 - 17h00 (Tất cả các ngày)" —
  https://hoangthanhthanglong.vn/
- Fee `100,000 đ` (same for Vietnamese and foreign adults). Quote: "Thời gian: Áp dụng từ
  ngày 01/01/2025 Giá vé áp dụng cho du khách Việt Nam và Quốc tế: 100.000đồng/người/lượt" —
  https://hoangthanhthanglong.vn/gia-ve-tham-quan-hoang-thanh-thang-long/
- No last-admission time or seasonal variation is published.

#### Nhà tù Hỏa Lò
- Hours `08:00–17:00` daily, including holidays. Quote: "GIỜ MỞ CỬA: Từ 8h00 đến 17h00 tất
  cả các ngày trong tuần (kể cả ngày Lễ, Tết)" — https://hoalo.vn/Contact
- Fee `50,000 đ` (same for Vietnamese and foreign visitors). Quote: "GIÁ VÉ: 50.000đ/người" —
  https://hoalo.vn/Home/Ve . Cross-check notice:
  "Giá vé tham quan: 50.000đ/lượt/khách … Các tổ chức, cá nhân trong và ngoài nước" —
  https://hoalo.vn/Articles/12/26017/thong-bao-thay-doi-phi-tham-quan-ban-ngay.html

#### Bảo tàng Hà Nội
- Hours closed Monday; Tue–Sun `09:00–17:00`. Quote: "Giờ tham quan Từ 9h00 đến 17h00 Từ
  Thứ Ba đến Chủ Nhật hàng tuần (nghỉ Thứ Hai)" — https://baotanghanoi.com.vn/
- Fee `50,000 đ`; quote: "50K/vé * Trẻ em dưới 16 tuổi: Miễn phí * Học sinh, sinh viên,
  người cao tuổi (60 tuổi trở lên): Giảm 50%" — https://baotanghanoi.com.vn/

#### Bảo tàng Hồ Chí Minh
- Hours closed Monday and Friday; Tue–Thu, Sat–Sun `08:00–12:00` and `14:00–16:30`. Quote:
  "Thứ Ba, thứ Tư, thứ Năm, thứ Bẩy, Chủ Nhật: Sáng từ 8h00 đến 12h00; Chiều từ 14h00 đến
  16h30. Thứ Hai và thứ Sáu: Đóng cửa" — https://baotanghochiminh.vn/gio-mo-cua.htm
- Stored fee `0 đ` for a Vietnamese adult: quote "Các trường hợp miễn phí vé tham quan -
  Người Việt Nam - Người tàn tật - Thành viên Hiệp hội Bảo tàng Quốc tế ICOM." The foreign
  adult price is `40,000 đ`: "Giá vé tham quan - Giá vé: 40.000 VNĐ/vé đối với khách quốc
  tế" — https://baotanghochiminh.vn/thong-tin-ve-tham-quan.htm . Ticket sales end at 11:30
  and 16:00 ("Mua vé trực tiếp … Sáng: Từ 8h đến 11h30 các ngày trong tuần; Chiều: Từ 14h
  đến 16h các ngày trong tuần (trừ ngày thứ 2 và ngày thứ 6)"), earlier than the 16:30
  closing.

#### Bảo tàng Phụ nữ Việt Nam
- Hours `08:00–17:00` daily. Quote: "Mở cửa hàng ngày 8:00 – 17:00" (footer: "Từ thứ Hai
  đến Chủ nhật") — https://baotangphunu.org.vn/tham-quan/
- Fee remains `unknown`: no admission price on the visit pages or sitemap; the online-ticket
  subdomain `https://ssml.baotangphunu.org.vn/onlineticket.aspx` returned HTTP 503 on
  2026-12-23. Source recorded as the page checked.

#### Bảo tàng Lịch sử Quốc gia Việt Nam / Bảo tàng Cách mạng Việt Nam (2 OpenStreetMap rows)
- Hours closed Monday; Tue–Sun `08:00–12:00` and `13:30–17:00`. Quote: "Giờ mở cửa Sáng: Từ
  8h00 đến 12h00 Chiều: Từ 13h30 đến 17h Hệ thống trưng bày mở cửa tất cả các ngày trong
  tuần, (trừ ngày thứ Hai). Nếu các ngày nghỉ Lễ trong năm trùng vào ngày thứ Hai, hệ thống
  trưng bày vẫn mở cửa phục vụ khách tham quan." — https://baotanglichsu.vn/vi/Articles/3107/gio-mo-cua
- Fee `40,000 đ` adult, no Vietnamese/foreign split published. Quote: "Giá vé: - Người lớn:
  40.000đ/lượt/người - Sinh viên, học viên các trường Đại học, cao đẳng, trung cấp, dạy
  nghề: 20.000đ/người/vé. - Học sinh: 10.000đ/người/vé." —
  https://baotanglichsu.vn/vi/Articles/3108/ve-va-le-phi
- Two real sites share the official source pages: `way/37933256` is Bảo tàng Lịch sử Việt Nam
  (Q5370414, `vi:Bảo tàng Lịch sử Việt Nam`) and `way/37933258` is Bảo tàng Cách mạng Việt Nam
  (Q5370340, `vi:Bảo tàng Cách mạng Việt Nam`). The second row is named after its Wikipedia/Wikidata
  source so the two rows can be told apart.

#### Công viên Bến Bạch Đằng (2 OpenStreetMap rows)
- `way/472074784` and `way/1056572948` are the same park (both Q32226383, `vi:Bến Bạch Đằng`).
  One row (`way/1056572948`) is held back with `hold_back_reason` until the team merges or confirms it.

#### Bảo tàng Dân tộc học Việt Nam
- Hours closed Monday; Tue–Sun `08:30–17:30`. Quote: "Giờ mở cửa: 08:30 – 17:30 (Thứ Ba –
  Chủ Nhật)" — https://visithanoi.hanoi.gov.vn/hanoi-heritage/vietnam-museum-of-ethnology-explore-vietnams-54-ethnic-cultures
- Fee `40,000 đ`. Quote (same page): "Bảo tàng mở cửa từ 8 giờ 30 phút đến 17 giờ 30 phút
  các ngày trong tuần, trừ thứ Hai. Giá vé tham quan hiện nay là 40.000 đồng/người/lượt;
  sinh viên được giảm còn 20.000 đồng, học sinh 10.000 đồng." The museum's own
  `https://www.vme.org.vn/` returned HTTP 403 Cloudflare (blocked).

#### Bảo tàng Lịch sử Quân sự Việt Nam
- Hours closed Monday and Friday; Tue, Wed, Thu, Sat, Sun `08:00–16:30`. Quote (official
  site's own API): "08:00 - 16:30 Các ngày Thứ Ba, Thứ Tư, Thứ Năm, Thứ Bảy và Chủ Nhật
  (Trừ Thứ Hai và Thứ Sáu)" — https://btlsqsvn.mod.gov.vn/api/v1/abouts/open_time?lang=vn
  (site `https://btlsqsvn.mod.gov.vn/` is a JS app).
- Fee `40,000 đ` Vietnamese adult and `40,000 đ` foreign adult; under 16 free. Quotes from
  https://btlsqsvn.mod.gov.vn/api/v1/ticket_types : `{"name":"Vé người lớn","price":40000}`,
  `{"name":"Vé người nước ngoài","price":40000}`,
  `{"name":"Trẻ em dưới 16 tuổi","price":0}`.

#### Bảo tàng Chiến thắng B52
- Hours closed Monday and Friday; Tue–Thu, Sat, Sun `08:00–11:00` and `13:30–16:30`. Quote:
  "Thời gian mở cửa: Bảo tàng mở cửa các ngày trong tuần (Trừ thứ Hai và thứ Sáu) Sáng : Từ
  8 giờ đến 11 giờ Chiều: Từ 13 giờ 30 đến 16 giờ 30" —
  http://baotangchienthangb52.com.vn/bao-tang/noi-quy-bao-tang
- Fee remains `unknown`: the "Thời gian tham quan & giá vé" page
  (http://baotangchienthangb52.com.vn/bao-tang/thoi-gian-tham-quan-gia-ve) carries the fee
  only as an image (`/upload/64675/fck/files/Thời gian mở cửa(3).png`), not text.

#### Lăng Chủ tịch Hồ Chí Minh
- Managing-body site `https://www.bqllang.gov.vn/` timed out. The schedule was quoted from
  the Government portal article dated 30/07/2025:
  "Thứ Ba, Thứ Tư, Thứ Năm, Thứ Bảy, Chủ Nhật" / "Thứ Hai và Thứ Sáu" / "không tổ chức lễ
  viếng." ; "Mùa nóng (từ ngày 01 tháng 4 đến ngày 31 tháng 10): Thời gian từ 7 giờ 30 phút
  đến 10 giờ 30 phút. Thứ Bảy, Chủ Nhật và ngày lễ từ 7 giờ 30 phút đến 11 giờ." ; "Mùa
  lạnh (từ ngày 01 tháng 11 đến ngày 31 tháng 3 năm sau): Thời gian từ 8 giờ đến 11 giờ.
  Thứ Bảy, Chủ Nhật và ngày lễ từ 8 giờ đến 11 giờ 30 phút." —
  https://xaydungchinhsach.chinhphu.vn/tiep-tuc-to-chuc-le-vieng-chu-tich-ho-chi-minh-tu-2-8-2025-119250729235835166.htm
- Stored safe intersection: Tue–Thu `08:00–10:30`; Sat, Sun and holidays `08:00–11:00`;
  Monday and Friday closed (open on 19/5, 2/9 and Mồng 1 Tết if they fall on Mon/Fri).
- Annual maintenance: "Công trình Lăng Chủ tịch Hồ Chí Minh sẽ được tiến hành tu bổ định kỳ
  từ ngày 4/9 đến ngày 2/11/2026. Lăng Chủ tịch Hồ Chí Minh mở cửa trở lại phục vụ nhân
  dân và khách quốc tế đến viếng Chủ tịch Hồ Chí Minh từ ngày 3/11/2026." —
  https://xaydungchinhsach.chinhphu.vn/tu-bo-dinh-ky-lang-chu-tich-ho-chi-minh-tu-4-9-den-2-11-2026-119260828075627647.htm
- Fee `0 đ` (free): the Hà Nội tourism portal shows the price badge "Miễn phí" —
  https://hanoigo.hanoi.gov.vn/place/lang-chu-tich-ho-chi-minh-va-quang-truong-ba-dinh-ctv-nvs1mv

#### Phủ Chủ Tịch
- Quote: "Khu di tích mở cửa tất cả các ngày trong tuần (trừ chiều thứ 2 và chiều thứ 6)" ;
  "Mùa đông: Sáng: 8h – 11h. Chiều: 13h30 – 16h" ; "Mùa hè: Sáng: 7h30 – 11h. Chiều: 13h30
  – 16h" — https://nhasanbacho.vn/tham-quan (venue's own site; former
  `ditichhochiminhphuchutich.gov.vn` now redirects to an unrelated university). Stored safe
  intersection: every day `08:00–11:00`, plus `13:30–16:00` except Monday and Friday
  afternoons. The footer of `/trang` mentions only Monday afternoon; `/tham-quan` and the
  2013 notice both say Monday and Friday afternoons, so the more specific wording is used.
- Fee remains `unknown`: the adult amount on the fee block is not text (blank/image-only);
  only "Miễn phí đối với trẻ em dưới 15 tuổi" could be quoted.

#### Đền Ngọc Sơn
- Hours Monday–Thursday `07:00–18:00`; Friday–Sunday `07:00–22:00`. Quote: "Giờ mở cửa:
  07:00 – 18:00 (Thứ Hai – Thứ Năm) | 07:00 – 22:00 (Thứ Sáu – Chủ Nhật)" —
  https://visithanoi.hanoi.gov.vn/hanoi-heritage/ngoc-son-temple-renowned-religious-and-cultural-landmark
- Fee `50,000 đ` (students `25,000 đ`). Quotes: "Admission Fee 50,000 VND / ticket (25,000
  VND for students)" (same page); "di tích đền Ngọc Sơn 50.000 đồng/lượt/ khách" and free on
  lunar 1st days, 20/8 lunar and 23/11 heritage day —
  https://cuuchienbinh.hanoi.gov.vn/web/guest/tin-chi-tiet/-/chi-tiet/tang-phi-tham-quan-chua-huong-va-nhieu-di-tich-tren-%C4%91ia-ban-ha-noi-11797-2401.html

#### Nhà thờ Lớn (St Joseph's Cathedral)
- Hours daily `08:00–11:00` and `14:00–17:00` (visitor window). Quote: "Giờ mở cửa: 08:00 –
  11:00 & 14:00 – 17:00 (Thánh lễ ngày thường: 05:30 & 18:15; Chủ Nhật: 18:00)" —
  https://visithanoi.hanoi.gov.vn/hanoi-heritage/st-josephs-cathedral-hanoi-history-architecture-mass
- Fee `0 đ`: "Admission Fee Free Admission" (same page). The archdiocese site
  `tonggiaophanhanoi.org` returned HTTP 403 Cloudflare (blocked).

#### Nhà hát Lớn (Hanoi Opera House)
- Hours daily `09:00–17:00` (guided tours / evening performances). Quote: "Giờ mở cửa: 09:00
  – 17:00 Hàng ngày (Các buổi biểu diễn tối & Tour tham quan có hướng dẫn)" —
  https://visithanoi.hanoi.gov.vn/hanoi-heritage/hanoi-opera-house-a-symbol-of-the-capitals-architecture-culture-and-art
- Stored fee `120,000 đ` (cheapest guided architectural tour). Quote: "Admission Fee 120,000 –
  400,000 VND / architectural tour (Show tickets vary)" (same page). Conflict: Hà Nội Go
  marks the landmark "Miễn phí" (the exterior/plaza is free) —
  https://hanoigo.hanoi.gov.vn/destination/nha-hat-lon-ha-noi ; the opera house's own
  `hanoioperahouse.org.vn` timed out.

#### Hanoi Garden Restaurant
- Hours daily `11:00–14:00` and `17:00–22:00`. Quote: "11am-2pm & 5pm-10pm" —
  https://hanoigarden.vn/contact.html . Fee remains `unknown` (restaurant; no entrance fee
  stated on the site).

#### No official hours/fee found in Hà Nội
- **Chùa Một Cột**: no official page with hours or fee (its complex page
  `ditichhochiminhphuchutich.gov.vn` now redirects to an unrelated university;
  `chuamotcot.vn` is a placeholder blog, discarded). Unknown.
- **Chùa Trấn Quốc**: `sovhtt.hanoi.gov.vn` / `sodulich.hanoi.gov.vn` unreachable;
  `hanoi.nssc.gov.vn/chua-tran-quoc` is history only. Unknown.
- **Tháp Bút**: no separate hours or ticket; quote from the Đền Ngọc Sơn page: "Tháp Bút và
  Đài Nghiên là hai công trình nằm ngay phía ngoài cổng đền" — unknown as a separate venue.
- **Vườn bách thảo Hà Nội**: `vuonbachthao.vn` is a plant nursery shop, not the garden. Unknown.
- **Cung Văn hóa Lao động Hữu nghị Việt Xô**: its own page
  https://cungvanhoalaodonghuunghivietxo.vn/ has event schedules only, no visitor hours/fee.
  Unknown.

### TP. Hồ Chí Minh

#### Dinh Độc Lập
- Hours `07:00–18:00` daily. Quote: "Giờ tham quan: Từ 7h00 tới 18h00" and ticket sales:
  "Cổng 135 Nam Kỳ Khởi Nghĩa: Từ 7h00 tới 18h00 - Cổng 106 Nguyễn Du: Từ 8h00 tới 16h00"
  — https://dinhdoclap.gov.vn/gio-tham-quan/
- Stored fee `80,000 đ` = adult combined ticket (Palace + exhibition house). Quote: "Vé tham
  quan tổng hợp (bao gồm Dinh và Nhà trưng bày) - Người lớn: 80.000 VNĐ/người" (same page).
  Palace-only is `40,000 đ` ("Vé tham quan Dinh Độc Lập - Người lớn: 40.000 VNĐ/người"),
  electric car `25,000 đ`, full combo `105,000 đ`. No Vietnamese/foreign split; gate 106
  stops selling tickets at 16:00.

#### Bảo tàng Mỹ thuật Thành phố Hồ Chí Minh
- Hours `08:00–17:00` daily. Quote: "Giờ mở cửa: 8:00 – 17:00 từ Thứ Hai đến Chủ Nhật." —
  http://baotangmythuattphcm.com.vn/dat-ve
- Stored fee `60,000 đ`. Quote: "BẢNG GIÁ VÉ THAM QUAN BẢO TÀNG - GIÁ VÉ: 60.000 ĐỒNG/LƯỢT"
  — http://baotangmythuattphcm.com.vn/tham-quan ; footer agrees: "Giá vé: 60.000 đồng/ lượt
  (Chi tiết miễn, giảm xem mục Tham quan)" — http://baotangmythuattphcm.com.vn/ . Conflict:
  the older `/dat-ve` page still says 30,000/15,000; the detailed fee page and footer both
  say 60,000, so 60,000 is used. No Vietnamese/foreign split.

#### Chùa Vĩnh Nghiêm
- Hours `06:00–22:00` daily. Quote: "Giờ mở cửa 6 sáng - 10 tối Tất cả các ngày trong tuần"
  — https://vinhnghiemhcm.com/lien-he/ (the temple's own site; the earlier source
  `vinhnghiemvn.com` is a third-party travel microsite saying 07:00–21:00, discarded).
- Fee `0 đ` (free; the temple site mentions no admission fee).

#### Thảo Cầm Viên Sài Gòn
- Hours `07:00–18:30` daily; ticket sales stop 17:30. Quote: "Giờ bán vé cổng: Từ 07h00 đến
  17h30. Giờ mở cửa tham quan: Từ 07h00 đến 18h30." —
  https://saigonzoo.vn/p/bang-gia-ve-hp14.html (old `saigonzoo.net` redirects here)
- Fee `60,000 đ` adult (height ≥1.3 m; child `40,000 đ`). Quote: "Vé người lớn: Áp dụng cho
  quý khách cao từ 1.3m trở lên … 60.000₫ Người lớn - 40.000₫ Trẻ em" —
  https://saigonzoo.vn/ve-tham-quan . Some smaller enclosures close earlier (butterfly
  garden 08:00–16:30, children's zoo weekends 09:00–15:00).

#### Bảo Tàng FITO (Bảo tàng Y học Cổ truyền Việt Nam, 41 Hoàng Dư Khương)
- Hours `08:30–17:00` daily. Quote: "Giờ mở cửa Thứ 2 đến Chủ nhật hàng tuần từ 8:30 đến
  17:00." — https://fitomuseum.com.vn/
- Fee `180,000 đ` adult. Quote: "Giá vé: - Người lớn/ Chụp ảnh: 180,000 VND." (same page).
  Caveats: the same page also lists a second museum (Bảo tàng Dược cổ truyền, 26 Bis/1 Bình
  Hoà) open Saturdays only at 120,000 đ; the page carries injected SEO spam links, so phone
  re-check is wise before relying on the figure.

#### Chợ Bến Thành
- Hours `07:00–22:00` daily. Quote: "Chợ mở cửa từ 07 giờ 00 đến 22 giờ 00. (ngày Lễ, Tết
  và các ngày nghỉ khác sẽ có thông báo riêng). Ngành hàng tươi sống, ăn uống mở cửa từ 04
  giờ 00 sáng." — https://benthanhmarket.vn/about/noi-quy-cho.html
- Fee remains `unknown` (no entrance fee stated on the page).

#### Bảo tàng Chứng tích Chiến tranh
- Hours `07:30–17:30` daily. Quote from the site's own API: "7h30 đến 17h30 tất cả các ngày"
  — https://baotangchungtichchientranh.vn/api/api/thong-tin-chung?locale=vi (the web page
  is a JS-only SPA).
- Stored fee `60,000 đ` general ticket from 01/10/2026, same for Vietnamese and foreign adults
  not exempt. Quote: "Vé phổ thông" 60000 / "Vé giảm 50%" 30000 and "(Áp dụng từ ngày
  01/10/2026)" / "Du khách trong nước và quốc tế không thuộc đối tượng miễn, giảm phí." —
  https://baotangchungtichchientranh.vn/api/api/chinh-sach-mua-ve?locale=vi and
  https://ticket.baotangchungtichchientranh.vn/vi/ ("Vé thông thường 60.000 VNĐ"). Conflict:
  the SPA's JS bundle still carries older 40,000/20,000 strings; the ticketing API (updated
  2026-10-11) and ticketing page are newer and win.

#### Bưu điện Trung tâm Sài Gòn
- Hours Mon–Fri `07:00–19:00`; Sat, Sun and holidays `07:00–18:00`. Quote: "Giờ hoạt động:
  07:00-19:00 từ thứ Hai đến thứ Sáu & 07:00-18:00 thứ Bảy và Chủ Nhật (kể cả Lễ, Tết)." —
  Sở Du lịch TP.HCM page
  https://sodulich.hochiminhcity.gov.vn/Home/moduleId/564/id/4365/ngonnguid/vi/act/Home/ctr/HomeDuKhach/controller/HomeDuKhach/action/ChiTietTinTucByIdWithDiaDiem
- Fee `0 đ`: "Giá vé: miễn phí vào tham quan." —
  https://hello.hochiminhcity.gov.vn/vi/discover/buu-dien-thanh-pho . The same portal gives
  the rougher "khoảng 7h–19h (cuối tuần có thể đóng sớm hơn)"; the department's specific
  weekend 18:00 is used.

#### Nhà thờ Đức Bà Sài Gòn
- No visitor opening hours: quote "TRONG THỜI GIAN TRÙNG TU, KHÁCH DU LỊCH KHÔNG THỂ THAM
  QUAN NHÀ THỜ, NHƯNG VẪN MỞ CỬA CHO TÍN HỮU ĐẾN THAM DỰ THÁNH LỄ HẰNG NGÀY." —
  https://www.chinhtoasaigon.org/ . Hours stay `unknown`; imported with
  `operating_status = "closed"` so the planner cannot schedule a visit until restoration ends.
- Fee `0 đ`: "Giá vé: miễn phí." —
  https://hello.hochiminhcity.gov.vn/vi/discover/nha-tho-duc-ba

#### Chùa Ngọc Hoàng (Phước Hải Tự)
- Hours `07:00–18:00` daily. Quote: "Giờ mở cửa: khoảng 7h–18h hằng ngày; ngày rằm, mùng
  một mở sớm hơn (tham khảo, cập nhật 11/2026)." —
  https://hello.hochiminhcity.gov.vn/vi/discover/chua-ngoc-hoang (government portal; its
  footer says the content is compiled from Wikipedia, OpenStreetMap and city tourism
  information, so this is a reference value, not a managing-body statement). A cached
  Korean-portal snippet said 7:00–17:30; the live Vietnamese page is newer and used.
- Fee `0 đ`: "Giá vé: miễn phí." (same page).

#### Chùa Giác Lâm
- Hours stay `unknown`: quote "Giờ mở cửa: chùa mở cửa hằng ngày vào ban ngày; giờ cụ thể
  nên kiểm tra trước khi đi." —
  https://hello.hochiminhcity.gov.vn/vi/discover/chua-giac-lam
- Fee `0 đ`: "Giá vé: miễn phí; có thể tùy tâm công đức." (same page).

#### Nhà thờ Tân Định
- Hours Mon–Fri `07:00–12:00`, `14:00–17:00`, `20:00–21:00`; Saturday `07:00–12:00`;
  Sunday closed to visitors. Quote: "NGÀY THƯỜNG: (Thứ Hai – Thứ Sáu) Sáng: 7g00 – 12g00
  Chiều: 14g00 – 17g00 Tối : 20g00 – 21g00 Không tham quan trong giờ có Thánh Lễ. THỨ BẢY:
  Không tham quan từ 14g00 trở về sau. Nghỉ trưa (không tham quan): 12g00 – 14g00 CHÚA
  NHẬT: KHÔNG THAM QUAN." — https://www.giaoxutandinh.net/2023/12/20/gio-tham-quan/
- Fee `0 đ`: "Giá vé: miễn phí." —
  https://hello.hochiminhcity.gov.vn/vi/discover/nha-tho-tan-dinh

#### Công viên Tao Đàn
- Hours `07:00–22:00` daily. Quote: "Giờ mở cửa: Khoảng 7:00–22:00 hằng ngày (tham khảo, cập
  nhật 11/2026)" — https://hello.hochiminhcity.gov.vn/vi/discover/cong-vien-tao-dan
- Fee `0 đ` on normal days. Quote: "Giá vé: Miễn phí ngày thường; các lễ hội, triển lãm có
  thể thu phí riêng; gửi xe máy khoảng 5.000đ (tham khảo, cập nhật 11/2026)" (same page;
  portal content compiled from third parties). The page also notes metro construction may
  block some paths.

#### Bảo tàng Hồ Chí Minh (TP.HCM, Bến Nhà Rồng)
- Hours stay `unknown`, currently closed: imported with `operating_status = "closed"` so the
  planner cannot schedule a visit. Quotes: "Giờ mở cửa Đang đóng cửa" and "từ ngày 07 tháng
  5 năm 2026, bảo tàng sẽ tạm ngưng phục vụ khách tham quan đến tháng 9 năm 2026." —
  https://bennharong.vn/ and https://bennharong.vn/thong-bao-dong-cua-2026trung-tu . On
  2026-12-23 the site still showed "Đang đóng cửa"; fee not published while closed, stays
  `unknown`.

#### No official hours/fee found in TP. Hồ Chí Minh
- **Trụ sở UBND TP.HCM**: no official visitor-hours page read; `ttbc-hcm.gov.vn` DNS failed,
  `vpub.hochiminhcity.gov.vn` has no hours/fee sentence. Unknown.
- **Luu Bar**: own site https://luubar.com/index.html read; no hours or fee text. Unknown.
- **Bảo tàng Lực lượng Vũ trang miền Đông Nam Bộ**: no venue domain or gov page; portal
  listing has no page. Unknown.
- **Bảo tàng Không quân phía Nam**: no venue domain or gov page. Unknown.
- **Đền thờ Vua Hùng**: the OpenStreetMap row is `Đền thờ Vua Hùng (Thảo Cầm Viên)` per its
  Wikipedia tag, not the Tao Đàn shrine or the Suối Tiên temple; no official page for this
  venue's hours/fee found. Unknown.
- **Nhà hát Thành phố**: own site `saigonconcert.com` is JS-only; government portal says "Giờ
  mở cửa: chỉ vào bên trong khi xem biểu diễn hoặc theo chương trình tham quan được tổ
  chức…" and "Giá vé: tùy chương trình" —
  https://hello.hochiminhcity.gov.vn/vi/discover/nha-hat-lon-thanh-pho ; no fixed visitor
  hours or adult admission price, stays unknown.

### Đà Nẵng

#### Bảo tàng Đà Nẵng
- Hours `08:00–17:00` daily. Quote: "* Thời gian mở cửa: 08h00 – 17h00 (Hằng ngày)" —
  https://www.baotangdanang.vn/bao-tang-da-nang-1
- Fee `50,000 đ` for Vietnamese and foreign adults; Đà Nẵng residents/students `20,000 đ`.
  Quote: "Mức thu phí tham quan: - 50.000 đồng/người/lượt đối với người Việt Nam và người
  nước ngoài, trừ các đối tượng được miễn hoặc áp dụng mức phí khác theo quy định. - 20.000
  đồng/người/lượt đối với công dân thường trú tại thành phố Đà Nẵng; sinh viên, học viên…" —
  https://danang.gov.vn/vi/w/bao-tang-da-nang-ap-dung-gia-ve-tham-quan-moi-tu-ngay-3-7-2025

#### Bảo tàng Mỹ thuật Đà Nẵng
- Hours `08:00–17:00` daily. Quote: "Thời gian mở cửa: 08h00 – 17h00 (Hằng ngày)" —
  https://www.baotangdanang.vn/danh-cho-du-khach/thong-tin-can-biet
- Fee `40,000 đ` (Vietnamese and foreign adults; Đà Nẵng residents/students `20,000 đ`).
  The notice page text says: "Bảo tàng Đà Nẵng xin thông báo giá vé tham quan tại Bảo tàng Mỹ
  thuật Đà Nẵng áp dụng từ ngày 10/6/2026 theo Nghị quyết số 47/2026/NQ-HĐND của Hội đồng
  Nhân dân thành phố Đà Nẵng" — https://www.baotangdanang.vn/thong-bao-gia-ve-tham-quan .
  The fee table is an image (`.webp`, read on 2026-12-23), quoting "Người Việt Nam và người
  nước ngoài, trừ các đối tượng tại khoản 1 và khoản 3." — "40.000".

#### Bảo tàng Nghệ thuật Điêu khắc Chăm Đà Nẵng
- Hours `07:00–17:00` daily including holidays. Quote: "Giờ mở cửa Từ 7h00 đến 17h00 hàng
  ngày (kể cả các ngày Lễ, Tết)" — https://chammuseum.vn/ve-tham-quan/
- Fee `60,000 đ` Vietnamese and foreign adults; Đà Nẵng residents/students `20,000 đ`.
  Quote: "Người Việt Nam và người nước ngoài, không thuộc diện miễn phí tại mục 1 và 3. Mức
  vé: 60.000 đồng/người/lượt" (same page).

#### Nhà Trưng bày Hoàng Sa
- Hours closed Monday; Tue–Sun `08:00–11:30` and `13:30–17:00`. Quote: "Giờ mở cửa: Sáng:
  8h00 - 11h30, Chiều: 13h30 - 17h00 (Thứ Ba đến Chủ nhật)" —
  https://nhatrungbayhoangsa.danang.gov.vn/
- Fee `0 đ`: "Nhà Trưng bày Hoàng Sa không thu phí tham quan." (same page). The notice dated
  27/07/2026 has its detail only in a PNG image: "Thời gian tạm dừng đón khách: từ ngày
  10/8/2026 đến hết ngày 19/8/2026." That suspension window had ended before 2026-12-23, no
  newer notice was found, and the site header still shows the regular hours.

#### Thuỷ Sơn (Ngũ Hành Sơn)
- Hours `07:00–17:00` daily. Quote: "Thời gian phục vụ khách tham quan: Từ 07g00 đến 17g00
  hằng ngày." —
  https://nguhanhson.org/news/thong-tin-can-biet/gia-ve-tham-quan/ (Ban Quản lý Di tích
  Danh thắng Ngũ Hành Sơn, price page dated 18/06/2014)
- Fee `40,000 đ` for Thuỷ Sơn (no Vietnamese/foreign split; Âm Phủ cave adds `20,000 đ`,
  elevator `15,000 đ`). Quote: "Đối với điểm tham quan Thủy Sơn – Người lớn:
  40.000đ/người/lần – Học sinh, sinh viên: 10.000đ/người/lần – Trẻ em dưới 6 tuổi: Miễn
  thu" (same page). Newer notices dated 12/12/2026 and 16/12/2026 announce a central ticket
  booth from 14/12/2026 and state no price change.

#### Bảo tàng Hồ Chí Minh – chi nhánh Quân khu 5 (Đà Nẵng)
- Hours `07:30–16:30` every day, including noon. Quote: "- Thời gian mở cửa đón khách tham
  quan: Các ngày trong tuần kể cả buổi trưa từ 7 giờ 30 đến 16 giờ 30." —
  https://baotanghochiminh.vn/bao-tang-ho-chi-minh-chi-nhanh-quan-khu-5.htm . The page gives
  both "số 01 đường Duy Tân" and "Số 03 Duy Tân" for the address (unresolved conflict); the
  parent site's Hà Nội hours/fees were deliberately not applied.
- Fee remains `unknown` (the branch page states no fee). The branch page lives on the
  national museum's own site `baotanghochiminh.vn`; it is not the Hà Nội main museum's
  hours/fee page (those were deliberately not applied).

#### Chợ đêm Helio
- Hours `17:00–22:30` daily (night market). Quote (newest article, 11/06/2019): "Chợ đêm
  Helio sôi động từ 17h00 đến 22h30 mỗi ngày" —
  https://danangfantasticity.com/kham-pha/cho-dem-helio-thien-duong-am-thuc-ve-dem-lon-nhat-da-nang.html
- Fee `0 đ`: "Vé vào cổng : Miễn phí" —
  https://danangfantasticity.com/en/cung-kham-pha/helio-center-vn . Conflict: an older
  31/08/2017 article says Fri/Sat/Sun only 17:00–22:00; the 2019 article is newer and wins.
  The operator's current `helio.vn` says the night market continues as B.Fair and states no
  hours/fee.

#### Art in Paradise Đà Nẵng
- Hours `08:30–18:00`, 7 days a week. Quote: "OPENING HOURS **Open 7 days a week** 8:30 AM -
  6:00 PM" — https://artinparadise.com.vn/
- Fee remains `unknown`: the ticket page https://artinparadise.com.vn/ticket-price carries
  the price only as an image, and that image URL returned HTML instead of an image.

#### Dinh Dong Museum and Café (Đồng Đình Museum)
- Hours `08:00–17:00` daily. Quote: "Mở cửa: hàng ngày từ 8h00 đến 17h00." —
  http://dongdinhmuseum.vn/
- Fee `35,000 đ` adult (no Vietnamese/foreign split stated). Quote: "Giá vé: 35,000
  đồng/người/lượt" (same page).

#### No official hours/fee found in Đà Nẵng
- **Chợ Cồn**: official pages `danang.gov.vn/vi/w/cho-con-i` and
  `danang-markets.com.vn/category/cho-con` contain no hours/fee sentence. Unknown.
- **Cầu Tiên Sơn**: `danang.gov.vn/vi/w/cau-tien-son-i` describes the bridge only. Unknown.
- **Chùa Nam Sơn**: `danangfantasticity.com` article has no hours/fee; the national tourism
  page `vietnamtourism.gov.vn/post/60472` is JS-only. Unknown.
- **Bảo tàng Quân khu 5**: the Ministry of Defence page on `mod.gov.vn` was unreadable
  (JS/download stub); no quote. Unknown.
- **Marble Mountains Museum**: `danangfantasticity.com` article has no hours/fee and the
  cited `baotangdieukhacnonnuoc.vn` does not resolve. Unknown.
- **Bảo tàng Phật giáo**: `danangfantasticity.com` article has no hours/fee; `baodanang.vn`
  returned 403. Unknown.
- **Tượng Mẹ Nhu, Love Bridge**: no official page with hours/fee. Unknown.
- **Cầu Rồng / Dragon's Head**: only show schedule published: "Thời gian phun lửa và phun
  nước: bắt đầu vào lúc 21 giờ các ngày Thứ 6, Thứ Bảy, Chủ nhật hàng tuần và các ngày Lễ
  lớn." — https://danangfantasticity.com/cau-rong ; no opening hours or fee sentence.
- **Cầu Sông Hàn**: only rotation schedule published: "Thời gian cầu quay phục vụ khách du
  lịch: Từ 23h00 đến 00h00 các ngày thứ Bảy và Chủ Nhật" —
  https://danangfantasticity.com/cau-song-han-quay (older city article says daily
  01:00–04:00; newer tourism portal wins); no opening hours or fee sentence.

## Other active places

The 20 popular places per city were all re-checked in this pass, plus the additional places
named above; additionally checked but with no official hours/fee found:
**Bảo tàng Phòng không - Không quân** (search results were a 2012 Ministry of Defence
article with no hours/fee and non-official travel pages; no official hours/fee page read).
The remaining 64 unchecked active places whose hours and fee are still `unknown` are
outside the 20-per-city review (parks, smaller temples, theatres, restaurants and markets);
they keep `unknown` until a later check. Counts: 101 usable active places (53 Hà Nội, 37 TP. Hồ Chí
Minh, 11 Đà Nẵng), 38 prepared-fact places (37 active + Nhà thờ Đức Bà Sài Gòn), 39 held
back and 2 temporarily closed.

## Activity origins

Activity codes for kinds matched by `places.activity_rules` come from the rule origin.
`ai-activities.json` holds the implementer's choices for places whose kind says too little,
with origin `ai`; codes and minutes were checked against the 2024 Adult Compendium table and
no MET or kcal value is copied into that file. `nearest_match` is true where the Compendium
has no exact activity for the place kind.
