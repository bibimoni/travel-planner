# The final trip on the real stack

Run of 2026-12-24 16:55 (+07), `tools/final-trip.py`. Four accounts, HTTP through Nginx.
Real: API, Postgres with the seeded places and roads, Redis, Synapse, the Harness, one Rust worker.
**Faked: the language model (it calls the tool the script names), TomTom, Open-Meteo.** The two flights are typed in.
The clock: after chốt the stored dates were moved back 7 days (same weekdays), so that the trip was on day 3.
Not covered: web screens, a real model, real TomTom/Open-Meteo, more than one worker.
The fake TomTom was asked 0 times (it is asked only for a chặng about to be left, so this depends on the hour of the run).

## Solve

| stay | days | solve time (s) | L1 |
| --- | --- | --- | --- |
| Hà Nội | 1-5 | 24.0 | 1.4916 |
| Đà Nẵng | 6-9 | 3.8 | 2.2330 |
| TP. Hồ Chí Minh | 10-14 | 13.9 | 1.7168 |

The whole request took 24.3 s (times per stay include waiting for the one worker).
The replan on day 3: 11.7 s from the confirmed form to the đề xuất; solves 11.2 s.

## Lịch trình as chosen

| day | date | city | stops (arrive-depart, way there) |
| --- | --- | --- | --- |
| 1 | 22/12 | Hà Nội | Chùa Một Cột 08:16-09:01 (walk) → Bảo tàng Chiến thắng B52 09:07-10:07 (car) → Nhà tù Hỏa Lò 10:18-11:18 (car) → Hanoi Garden Restaurant 11:28-12:13 (walk) → Nhà 48 phố Hàng Ngang 12:20-13:20 (walk) → Nhà thờ Cửa Bắc 13:25-14:10 (car) → Chùa Trấn Quốc 14:16-15:01 (car) → Chùa Sét 15:25-16:10 (car) → Nhà thờ Giáo xứ Kẻ Sét 16:14-16:59 (car) → Đền Kim Liên 17:12-17:57 (car) |
| 2 | 23/12 | Hà Nội | Lăng Chủ tịch Hồ Chí Minh 08:05-08:50 (car) → Tháp Rùa 09:02-09:32 (car) → Vườn hoa Diên Hồng 09:36-10:16 (car) → Bắc Bộ Phủ 10:16-11:01 (walk) → Chùa Quán Sứ 11:07-11:52 (car) → Bảo tàng Lịch sử Quân sự Việt Nam 12:24-13:24 (car) |
| 3 | 24/12 | Hà Nội | Đền Ngọc Sơn 08:14-08:59 (car) → Nhà hát Lớn 09:06-09:51 (car) → Chùa Nga My 10:13-10:58 (car) → Chùa Phúc Khánh 11:14-11:59 (car) → Công viên Indira Gandhi 12:07-12:47 (car) → Đền Voi Phục 12:57-13:42 (car) |
| 4 | 25/12 | Hà Nội | Nhà hát Nhạc, Vũ kịch Việt Nam 08:09-09:39 (car) → Phủ Chủ Tịch 09:48-10:33 (car) → Tháp Hòa Phong 10:43-11:28 (car) → Tòa nhà trung tâm Bưu điện Hà Nội 11:28-12:13 (walk) → Tháp Bút 12:15-12:35 (car) → Cầu Thê Húc 12:36-13:06 (walk) → Đền Quán Thánh 13:14-13:59 (car) → Công viên Hòa Bình 14:24-15:04 (car) |
| 5 | 26/12 | Hà Nội | Phố đường tàu Hà Nội 08:07-08:37 (car) → Nhà hát Hồng Hà 08:44-10:14 (walk) → Đền Bạch Mã 10:19-11:04 (car) → José Martí 11:12-11:32 (car) → Cung Văn hóa Lao động Hữu nghị Việt Xô 11:39-12:24 (car) → Công viên Võ Thị Sáu 12:39-13:19 (car) → Công viên Thống Nhất 13:29-14:09 (car) → Công viên Lê-nin 14:21-15:01 (car) |
| 6 | 27/12 | Đà Nẵng | Cầu Rồng 08:10-08:40 (walk) → Art in Paradise Da Nang 3D Museum 08:56-09:56 (car) → Dinh Dong Museum and Café 10:07-11:07 (car) → Nhà Trưng bày Hoàng Sa 11:14-14:30 (car) → Thuỷ Sơn 14:56-15:41 (car) → Chợ đêm Helio 16:01-17:30 (car) |
| 7 | 28/12 | Đà Nẵng (nghỉ) | — |
| 8 | 29/12 | Đà Nẵng | Bảo tàng Nghệ thuật Điêu khắc Chăm Đà Nẵng 08:06-09:06 (walk) → Dragon's Head 09:15-09:45 (walk) → Bảo tàng Đà Nẵng 09:52-10:52 (car) → Bảo tàng Mỹ thuật Đà Nẵng 10:55-11:55 (car) → Bảo tàng Hồ Chí Minh 12:07-13:07 (car) |
| 9 | 30/12 | Đà Nẵng | — |
| 10 | 31/12 | TP. Hồ Chí Minh | Bảo tàng Chứng tích Chiến tranh 08:08-09:08 (car) → Đền Sri Mariamman 09:16-10:01 (car) → Chùa Phụng Sơn 10:05-10:50 (car) → Hội quán Quảng Triệu 10:55-11:40 (walk) → Cầu Mống 11:43-12:13 (car) → Công viên Bến Bạch Đằng 12:15-12:55 (car) → Trụ sở Ủy ban nhân dân Thành phố Hồ Chí Minh 13:00-13:30 (car) |
| 11 | 01/01 | TP. Hồ Chí Minh | Công viên Bách Tùng Diệp 08:06-08:46 (car) → Công viên Tao Đàn 08:51-09:31 (car) → Công viên Hòa Bình 09:40-10:20 (car) → Chùa Ấn Quang 10:24-11:09 (car) → Công viên Lê Văn Tám 11:20-12:00 (car) → Thảo Cầm Viên Sài Gòn 12:06-12:46 (car) → Luu Bar 12:50-13:35 (car) |
| 12 | 02/01 | TP. Hồ Chí Minh (nghỉ) | Bưu điện Trung tâm Sài Gòn 10:08-10:53 (walk) → Đền thờ Vua Hùng 11:18-12:03 (walk) |
| 13 | 03/01 | TP. Hồ Chí Minh | Nhà hát Thành phố 08:04-08:34 (car) → Tượng đài Tôn Đức Thắng 08:57-09:17 (car) → Hội quán Nhị Phủ 09:37-10:22 (car) → Hội quán Phước An 10:29-11:14 (walk) → Chùa Giác Lâm 11:24-12:09 (car) → Bảo tàng Lực lượng Vũ trang miền Đông Nam Bộ 12:20-13:20 (car) → Chùa Vĩnh Nghiêm 13:28-14:13 (car) |
| 14 | 04/01 | TP. Hồ Chí Minh | Chùa Ngọc Hoàng 08:07-08:52 (car) → Chùa Linh Phước 09:28-10:13 (car) → Nhà thờ Tân Định 10:53-11:38 (car) → Nhà thờ Huyện Sỹ 11:50-12:35 (car) → Tượng Thánh Mátthêu Lê Văn Gẫm (1813-1847) 12:35-13:05 (walk) → Chợ Bến Thành 13:12-13:42 (car) → Công viên Chi Lăng 13:45-14:25 (car) |

Days without a stop, as chosen: 7, 9.

Total for the four: 23,946,697 đ of a budget of 80,000,000 đ (hotels 4,200,000 đ, fares 3,898,547-5,326,697 đ; flights typed in: 12,000,000 đ). At the end: 23,015,527 đ.
Travel by way, as chosen: car: 75 chặng, 840 min, 264.0 km, 3,898,547-5,326,697 đ; walk: 16 chặng, 130 min, 10.7 km, 0-0 đ.
Travel by way, at the end: car: 60 chặng, 683 min, 217.9 km, 3,204,311-4,395,527 đ; walk: 20 chặng, 207 min, 17.2 km, 0-0 đ.
Served: An 100%, Bình 100%, Chi 100%, Dũng 100%.
Notes of the plan: Giá xe công nghệ là khoảng ước tính từ bảng giá công bố ngày 2026-07-08 (https://www.grab.com/vn/en/blog/bang-thong-tin-cac-dich-vu-tren-ung-dung-grab/) và mức tăng theo giờ do hệ thống giả định; chưa gồm phí cầu đường, bến bãi. Tổng chi phí tính theo mức cao. / Điểm đến Đà Nẵng chỉ có 11 địa điểm phù hợp, ít hơn 12 chỗ cho 3 ngày; một số ngày có thể trống.

## Changes during the trip

### Chặng đổi tay (ngày 4)

Chặng khách sạn → Nhà hát Nhạc, Vũ kịch Việt Nam đi bộ Total 23,946,697 → 23,894,987 đ.

- {"kind": "travel", "text": "Chặng khách sạn → Nhà hát Nhạc, Vũ kịch Việt Nam đi bộ: đi bộ, khoảng 19 phút (1.6 km)"}
- {"kind": "warning", "text": "Ngày 4 phải rời khách sạn lúc 07:50"}

### Lập lại từ ngày 3 đến ngày 5 (nhẹ hơn)

Lập lại từ 17:25 ngày 3 đến ngày 5 (tối đa 3 điểm mỗi ngày, ra khỏi khách sạn từ 09:30, nhịp nhẹ nhàng) Total 23,894,987 → 23,015,527 đ.

- {"kind": "replan", "text": "Ngày 4: Phủ Chủ Tịch (09:51–10:36), Công viên Lê-nin (10:52–11:32), Phố đường tàu Hà Nội (11:38–12:08)"}
- {"kind": "replan", "text": "Ngày 5: Tòa nhà trung tâm Bưu điện Hà Nội (09:52–10:37), Cầu Thê Húc (10:42–11:12), Tháp Bút (11:14–11:34)"}
- {"kind": "drop", "text": "Bỏ Nhà hát Nhạc, Vũ kịch Việt Nam (08:09 ngày 25/12)"}
- {"kind": "drop", "text": "Bỏ Tháp Hòa Phong (10:43 ngày 25/12)"}
- {"kind": "drop", "text": "Bỏ Đền Quán Thánh (13:14 ngày 25/12)"}
- {"kind": "drop", "text": "Bỏ Công viên Hòa Bình (14:24 ngày 25/12)"}
- {"kind": "drop", "text": "Bỏ Nhà hát Hồng Hà (08:44 ngày 26/12)"}
- {"kind": "drop", "text": "Bỏ Đền Bạch Mã (10:19 ngày 26/12)"}
- {"kind": "drop", "text": "Bỏ José Martí (11:12 ngày 26/12)"}
- {"kind": "drop", "text": "Bỏ Cung Văn hóa Lao động Hữu nghị Việt Xô (11:39 ngày 26/12)"}
- {"kind": "drop", "text": "Bỏ Công viên Võ Thị Sáu (12:39 ngày 26/12)"}
- {"kind": "drop", "text": "Bỏ Công viên Thống Nhất (13:29 ngày 26/12)"}

### Cách đổi được bình chọn (ngày 4)

Bỏ Phủ Chủ Tịch (09:51 ngày 25/12) Total 23,015,527 → 23,015,527 đ.

- {"kind": "drop", "text": "Bỏ Phủ Chủ Tịch (09:51 ngày 25/12)"}

## Lịch trình at the end, Hà Nội

| day | date | city | stops |
| --- | --- | --- | --- |
| 1 | 22/12 | Hà Nội | Chùa Một Cột 08:16-09:01 (walk) → Bảo tàng Chiến thắng B52 09:07-10:07 (car) → Nhà tù Hỏa Lò 10:18-11:18 (car) → Hanoi Garden Restaurant 11:28-12:13 (walk) → Nhà 48 phố Hàng Ngang 12:20-13:20 (walk) → Nhà thờ Cửa Bắc 13:25-14:10 (car) → Chùa Trấn Quốc 14:16-15:01 (car) → Chùa Sét 15:25-16:10 (car) → Nhà thờ Giáo xứ Kẻ Sét 16:14-16:59 (car) → Đền Kim Liên 17:12-17:57 (car) |
| 2 | 23/12 | Hà Nội | Lăng Chủ tịch Hồ Chí Minh 08:05-08:50 (car) → Tháp Rùa 09:02-09:32 (car) → Vườn hoa Diên Hồng 09:36-10:16 (car) → Bắc Bộ Phủ 10:16-11:01 (walk) → Chùa Quán Sứ 11:07-11:52 (car) → Bảo tàng Lịch sử Quân sự Việt Nam 12:24-13:24 (car) |
| 3 | 24/12 | Hà Nội | Đền Ngọc Sơn 08:14-08:59 (car) → Nhà hát Lớn 09:06-09:51 (car) → Chùa Nga My 10:13-10:58 (car) → Chùa Phúc Khánh 11:14-11:59 (car) → Công viên Indira Gandhi 12:07-12:47 (car) → Đền Voi Phục 12:57-13:42 (car) |
| 4 | 25/12 | Hà Nội | Công viên Lê-nin 10:52-11:32 (walk) → Phố đường tàu Hà Nội 11:38-12:08 (walk) |
| 5 | 26/12 | Hà Nội | Tòa nhà trung tâm Bưu điện Hà Nội 09:52-10:37 (walk) → Cầu Thê Húc 10:42-11:12 (walk) → Tháp Bút 11:14-11:34 (walk) |

## Warning

Urgent: False. Sources: traffic estimate, weather available.
- day 4, storm: Dự báo có giông bão khi nhóm ở Phủ Chủ Tịch (09:51 ngày 25/12) Options: Bỏ Phủ Chủ Tịch (09:51 ngày 25/12); Thay Phủ Chủ Tịch (09:51 ngày 25/12) bằng Đền Quán Thánh (09:51), lùi 2 điểm sau đó
- day 4, storm: Dự báo có giông bão khi nhóm ở Công viên Lê-nin (10:52 ngày 25/12) Options: Bỏ Công viên Lê-nin (10:52 ngày 25/12); Thay Công viên Lê-nin (10:52 ngày 25/12) bằng Nhà hát Hồng Hà (11:04), lùi 1 điểm sau đó
- day 4, storm: Dự báo có giông bão khi nhóm ở Phố đường tàu Hà Nội (11:38 ngày 25/12) Options: Bỏ Phố đường tàu Hà Nội (11:38 ngày 25/12); Thay Phố đường tàu Hà Nội (11:38 ngày 25/12) bằng Nhà hát Hồng Hà (11:45); Thay Phố đường tàu Hà Nội (11:38 ngày 25/12) bằng Nhà thờ Lớn (14:00)

The four voted in a Matrix poll (3 for the first option, 1 to keep), a member sent it, the leader applied it.

## Independent checker (`worker/src/checker.rs`)

`solve-N`: each solve's stored instance and output, as it is. `<version>-stayN`: the stored lịch trình after that
step, rebuilt as the output of the stay's first solve (stored seconds put back to the exact minutes within 1 s);
where a day differs from the solve, OBJ is not judged.

| plan | result |
| --- | --- |
| chosen-stay1 | pass |
| chosen-stay2 | pass |
| chosen-stay3 | pass |
| replan-stay1 | pass |
| replan-stay2 | pass |
| replan-stay3 | pass |
| solve-1 | pass |
| solve-2 | pass |
| solve-3 | pass |
| solve-4 | pass |
| travel-stay1 | pass |
| travel-stay2 | pass |
| travel-stay3 | F3 c7af996a-7ffc-4dcc-9366-25119f237ead day 4: arrive 4809.546666666667 < earliest 4818.6; F7 member 0d8c3048-3561-4b37-ad52-6254389b1fb5 day 4: stop 8e07065f-50e4-4854-9b12-dc176816a4e6 raises fatigue to 744.716000 > limit 710.4; F7 member 0d8c3048-3561-4b37-ad52-6254389b1fb5 day 4: return leg raises fatigue to 752.336000 > limit 710.4 |
| warning-stay1 | pass |
| warning-stay2 | pass |
| warning-stay3 | pass |

## Reading this run (written by hand)

- `travel-stay3` is what the app let through: the chặng changed by hand from car to walking means leaving before
  08:00 (the app warns) and takes one member over the energy limit on day 4, 752 > 710 (the app does not warn). The
  later replan replaced that day.
- Days 7 and 9 are empty because all 11 usable places of Đà Nẵng are already on days 6 and 8.
- Solve time is from the request to the stay's answer, so it includes waiting for the one worker.
