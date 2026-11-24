# Sync Drive về repo và kiểm tra

Status: resolved
Blocked by: 01, 02

Export lại hai file drawio trong `eerd/` và 9 PNG trong `report/Pictures/eerd/`, như mục "Quy trình" trong `../spec.md`. Sau đó kiểm theo mục **Testing Decisions**.

## Done khi
- Repo khớp Drive.
- Script kiểm tra liệt kê thực thể và quan hệ từng trang, không thấy lệch giữa trang 0 và trang 1–8, không còn cạnh hở.
- Kết quả kiểm tra được ghi vào mục `## Comments` của ticket này.

## Comments

Sync done 2026-11-24 (not committed).
- Drive cleanup: deleted the two source-less/target-less edges `R8u-uC5C0wMy326qhZ5O-3`, `-5` and the empty hidden ellipse `-4` on page 1 (nothing referenced it), then save-document.
- `eerd/dacn-eerd-mapping-sitemap.drawio` = full export (19 pages); `eerd/dacn-eerd.drawio` = first 9 pages, `pages="9"`, built with xml.etree. Both parse.
- 9 PNG re-exported. Pages 0-2 with `crop:false`; pages 3-8 with `size:page, crop:true, border:40` because `crop:false` cut the title at the left edge of page 3. Sizes: p0 4478x2114 (scale 0.7), p1 3174x1828, p2 3102x1653, p3 3775x2173, p4 3341x3701, p5 3500x2458, p6 3579x2574, p7 3747x2589, p8 3339x2712. All viewed, none cut.
- diff.py on the 9-page file: no entity only on one side, no relation (name + endpoints + line type) only on one side, no spec-note differences, page 0 has no dangling edge. Remaining "CARD differences" are geometric label-assignment noise (dense labels); checked key ones by eye (bắt đầu từ, đăng thành, nhận, mời vào match).
- Spec check (chk.py): all user stories present/absent as intended (CD name/description/archived_at; NHÓM only group_id/created_at; tạo on p0 and p2; no conversation_type; nhận attrs; THÀNH VIÊN NHÓM weak entity; constraints 12/13; đăng thành and bắt đầu từ; no áp dụng hiện tại; tạo bởi, seeded_at; message_id = event_id note; visibility note; no `update`; CD.status order; conversation_id = room_id; page 0 entities; no Siêu quản trị).
- Open: 3 edges on detail pages still lack an end in the XML, but sit on a drawn point so they render attached: p1 `oe80hJ8umZ7DIbcD9Q0H-36` (NGƯỜI DÙNG to the `d` circle, no source), p3 `e14` (short stub above the U circle, no ends), p4 `5RdwC5VuCm0n4MvRVwU0-4` (KHÁCH DU LỊCH to `thêm`, no target). Left as is, so status stays ready-for-agent until the user decides whether to rewire them.
- Follow-up (main session): wired the 3 edges to their real ends on Drive via edit-edge (p1 -36 source = NGƯỜI DÙNG; p3 e14 = ĐỐI TƯỢNG THAM CHIẾU → U; p4 -4 target = thêm), save-document, re-synced both drawio files and re-exported PNG pages 1, 3, 4. Open-edge check on the 9-page file: 0 on every page. Resolved.
