# Audit: Sections/thu-thap-yeu-cau-nghiep-vu.tex (slug: thu-thap-yeu-cau)

Phạm vi: 504 dòng, đọc toàn bộ 1 lượt, đã rà đủ mục a–f. Đối chiếu chéo với report/Sections/{modau,phan1,phan2,thiet-ke-bo-sung,ke-hoach-danh-gia,ket-luan}.tex, SPEC_CORE.md, paper/main.tex và 1 nguồn ngoài repo (NN/g, Wikipedia tiếng Việt).

## Vi phạm chắc chắn

| Dòng | Trích nguyên văn | Vi phạm | Đề xuất sửa |
|---|---|---|---|
| 169 (vs 159) | UC-02: tiêu đề mục `\subsubsection{Tạo chuyến đi và mời thành viên}` nhưng hàng `Tên use case` trong bảng ghi "Bắt đầu chuyến đi và mời thành viên" (đoạn dẫn hai giai đoạn cũng gọi "bắt đầu chuyến đi") | §7: trường "Tên use case" là chuẩn của đặc tả, cần nhất quán trong toàn đặc tả UC | Thống nhất một tên; đề xuất đổi tiêu đề subsubsection thành "Bắt đầu chuyến đi và mời thành viên" (khớp tên UC và đoạn dẫn) |
| 73, 81 | `tôi muốn nói “giữ phần này của A, ...”;  báo “đang trễ”, “địa điểm đã đóng cửa” ...` | §4: quy ước LaTeX của repo — mọi file khác dùng ``...'' (cong-trinh-lien-quan, ke-hoach-danh-gia, phan1, phu-luc, thiet-ke-bo-sung); chỉ file này dùng nháy Unicode (2/5 file có ký tự “, cả 2 hit đều ở file này) | Đổi “...” thành ``...'' |
| 173, 185 | `lời nhắn đầu tiên tự tạo ra vỏ chuyến đi`; `Chuyến đi tồn tại với vỏ có trạng thái và danh sách thành viên...` | §1.1 cùng lớp sự cố pipeline→"đường ống": dịch sát khái niệm phần mềm (shell/đối tượng rỗng) sang danh từ vật lý "vỏ"; "vỏ" không phải cách viết IT tiếng Việt phổ biến (chứng cứ mục dưới) | 173: "lời nhắn đầu tiên tự tạo ra một chuyến đi mới"; 185: "Chuyến đi tồn tại dưới dạng bản ghi có trạng thái..." |
| 153 | `Yêu cầu đặc biệt & Hồ sơ từng thành viên được khai riêng tư; ... không hiển thị con số riêng của người khác.` (không tham chiếu mã nào) | §7 "Yêu cầu đặc biệt: chỉ tham chiếu mã đã tồn tại (NFR-xx, FR-xx); không sáng tạo quy tắc nghiệp vụ ở đây" — hàng này tự sáng quy tắc riêng tư chưa vào bảng US/FR/NFR | Gắn (NFR-01) — NFR-01 đã nói "Bảo vệ thông tin chuyến đi và giới hạn thao tác theo quyền", khớp nội dung; hoặc đưa quy tắc vào bảng FR/NFR trước rồi tham chiếu |
| 259 | `chẩn đoán vị trí mâu thuẫn và đề xuất hai đến ba cách nới ràng buộc kèm hệ quả (US-10)` | §2 honesty: con số "hai đến ba" KHÔNG TRUY ĐƯỢC NGUỒN — SPEC_CORE.md 0 hit; paper/main.tex:888 chỉ nói "propose a trade-off" (số ít); ke-hoach-danh-gia.tex dùng "đề xuất nới lỏng" không con số | "đề xuất một số cách nới ràng buộc kèm hệ quả" (bỏ số), hoặc giữ nếu chủ đề xác nhận là mục tiêu thiết kế |
| 104 | `Chuyến đi là đối tượng chứa có trạng thái: tên, khung thời gian, địa bàn,...` | (nhẹ) §1/b: "chứa có" dư từ kiểu dịch máy ("stateful container"); register học thuật súc tích | "Chuyến đi là đối tượng có trạng thái: ..." |
| 259 + toàn file | `cách nới ràng buộc` | (nhẹ) Nhất quán thuật ngữ nội bộ: ke-hoach-danh-gia.tex dùng "nới lỏng ràng buộc" (7 hit), file này dùng dạng tắt "nới ràng buộc" | "nới lỏng ràng buộc" |
| 181 | `4.1. Trưởng nhóm không đặt tên: hệ thống giữ tên tạm và cho đổi bất cứ lúc nào.` | (nhẹ) §7: mỗi nhánh luồng thay thế phải nêu rõ điểm nhập lại hoặc lối thoát | Thêm "tiếp tục bước 5" |
| 173 | `Tổng quan UC-02` dài 3 câu, chứa giải thích thiết kế ("không cần thao tác tạo chuyến riêng -- ...", "Các chuyến đi trước đều có thể mở lại...") | (nhẹ) §7: Tổng quan tối đa 3 dòng, cú pháp gần user story (là <tác nhân>, muốn ..., để ...) | Thu gọn về một câu actor–muốn–để; phần giải thích đưa ra ngoài bảng (đoạn dẫn subsubsection) |
| 405 | `Tuân thủ điều khoản giấy phép của nguồn dữ liệu mở;` (không mã), nối tiếp `thao tác bị giới hạn bởi quyền Quản trị viên (NFR-01)` | (rất nhẹ, borderline) §7: nửa đầu không có mã tham chiếu; nội dung có truy được phan1.tex:532 (ODbL) nên không vi phạm honesty | Chấp nhận được; nếu muốn khít §7 thì thêm tham chiếu vào một NFR về nguồn gốc dữ liệu (NFR-05) |

Ghi chú phủ sóng: bảng cấm §1.1 (đường ống, chồng, dòng công việc, khuôn khổ, lõi một mình, tận dụng, mở khóa, điều hướng, thật làm tính từ) — grep sạch; "thật sự" dòng 118 là phó từ thành ngữ, không đụng lệnh cấm. Translationese grep ("thông qua việc", "được tiến hành") — sạch. 12 hàng UC: cả 8 bảng đủ thứ tự chuẩn §7. Mã truy vết: 23 user story đều tồn tại; mọi tham chiếu FR/NFR/US từ phan1.tex:369-384,511 và ket-luan.tex:36 resolve về bản ghi trong file này (FR-04.3, FR-05.1, FR-06.3, FR-07.1, FR-08, FR-09.1, FR-10, US-11 — đều có). NFR-03 trích "một giây / mười giây" có footnote NN/g (URL kiểm HTTP 200) và tự gắn nhãn "mục tiêu thiết kế tham khảo, không phải thời gian đã đo" — đúng §2.

## Từ đã tự kiểm chứng

| Từ/cụm | Kết luận | Chứng cứ |
|---|---|---|
| truy vết (traceability) | CHO PHÉP | Wikipedia tiếng Việt có bài chính "Truy vết tiếp xúc" (thuật ngữ dịch tễ + phần mềm nhà nước): https://vi.wikipedia.org/w/api.php?action=query&list=search&srsearch=%22truy%20v%E1%BA%BFt%22%20ti%E1%BA%BFp%20x%C3%BAc — snippet: "truy vết tiếp xúc hay truy tìm tiếp xúc là quá trình xác định..."; bài "PC-COVID": "truy vết tiếp xúc gần". Nội bộ repo nhất quán: phan1.tex:353 "quan hệ truy vết", phan1.tex:532, phan2.tex:446 đều dùng. Ghi chú: Bing rate-limit khi tìm nguồn SE chuyên ngành; tracau corpus chỉ cho "traceability" ngành đo lường → "khả năng tạo vết" (khác miền, không chống lại kết luận). |
| đóng băng (phiên bản) | CHO PHÉP | Wikipedia tiếng Việt: bài "Tài sản bị đóng băng của Iran" — snippet "đóng băng tài khoản ngân hàng" (Helios Airways, Hoàng Hoa Trung...) — "đóng băng" là động từ thuần Việt chuẩn trong tài chính/pháp lý ("đóng băng tài khoản"), mở rộng sang "đóng băng phiên bản" tự nhiên, không gây hiểu nhầm. Repo: paper/main.tex:239 có "freeze and licensing" (đóng băng dữ liệu). URL: https://vi.wikipedia.org/wiki/T%C3%A0i_s%E1%BA%A3n_b%E1%BB%8B_%C4%91%C3%B3ng_b%C4%83ng_c%E1%BB%A7a_Iran |
| vỏ (chuyến đi) | CẤM | Wikipedia tiếng Việt bài "Unix"/"Linux" giữ nguyên "shell" tiếng Anh ("một shell (Unix shell)"), không dịch "vỏ" — tức cách viết IT tiếng Việt phổ biến không dùng "vỏ" cho khái niệm shell; càng không dùng "vỏ" cho đối tượng dữ liệu rỗng. Cùng lớp lỗi §1.1 (danh từ vật lý thay thuật ngữ phần mềm). URL: https://vi.wikipedia.org/wiki/Unix (grep snippet ở trên). |
| lỗi thời (outdated/stale) | CHO PHÉP | Từ tiếng Việt thuần ("thông tin lỗi thời" phổ biến trong báo chí); nội bộ repo nhất quán: phan2.tex:446 dùng cho trường giờ mở cửa trên nguồn mở. Không phải dịch sát nguyên tử. |
| chốt (lịch/đơn) | CHO PHÉP | Ngôn ngữ sản phẩm tiếng Việt chuẩn ("chốt đơn"); phan2.tex:325 tự định nghĩa "Trưởng nhóm ... chốt phiên bản lịch trình cuối cùng". Nhất quán toàn report. |
| hai đến ba (cách nới ràng buộc) | KHÔNG TRUY ĐƯỢC NGUỒN | grep "hai đến ba\|two to three" SPEC_CORE.md, paper/main.tex, report/Sections/*.tex: chỉ 1 hit ở chính file này; paper:888 nêu không định lượng. Xem hàng vi phạm §2 ở bảng trên. |

## ĐỀ XUẤT BỔ SUNG CONTRACT

1. Bảng cấm §1.1, thêm hàng:
   | Không dùng | Khi ý là | Dùng thay thế |
   |---|---|---|
   | vỏ (danh từ, khái niệm phần mềm/dữ liệu) | shell; đối tượng rỗng khởi tạo | giữ "shell" nếu là shell HĐH; với đối tượng miền nghiệp vụ dùng "bản ghi (rỗng)", "đối tượng ... mới" |
   Chứng cứ: Wikipedia tiếng Việt giữ "shell" English trong bài "Unix"; bản gốc trong file này là "vỏ chuyến đi" (đã sửa theo đề xuất ở trên nếu được duyệt).
2. Danh sách TRẮNG §1.1, thêm: **truy vết** (traceability — có thuật ngữ hành chính/phần mềm chính thống "truy vết tiếp xúc", repo đang dùng nhất quán), **đóng băng** (freeze; chuẩn tài chính-pháp lý "đóng băng tài khoản", repo dùng "đóng băng phiên bản"). Tránh false-positive cho các đợt grep sau.

## Phạm vi đã rà

- Đã đọc toàn bộ 504/504 dòng (1 lượt hiển thị đầy đủ), kèm đọc chéo mục liên quan ở 7 file còn lại trong report/Sections/ và SPEC_CORE.md, paper/main.tex (grep định hướng).
- a. Bảng cấm §1.1: grep đúng lệnh contract + mở rộng ("lõi", "thật") — sạch, ngoại trừ không có; duy nhất "thật sự" (d.118) là phó từ, ngoài phạm vi lệnh cấm.
- b. Translationese: grep "thông qua việc/được tiến hành/được thực hiện bởi/quá trình/việc xây dựng" sạch; 1 lỗi nhẹ "chứa có" (d.104).
- c. Từ tiếng Việt thay thuật ngữ Anh: đã tự kiểm chứng web (Wikipedia API vi + tracau + thử Bing/DDG) cho 6 từ/cụm — bảng "Từ đã tự kiểm chứng" kèm URL và câu trích. Hạn chế: Bing/DDG bị rate-limit trong vài truy vấn SE chuyên ngành; kết luận "truy vết"/"đóng băng" dựa trên Wikipedia tiếng Việt (nguồn đáng tin) + nhất quán nội bộ repo.
- d. Gloss/nhất quán: "bộ giải (solver)", "bộ kiểm tra độc lập (independent checker)", "structured input" đã được gloss ở modau.tex/ke-hoach-danh-gia.tex (đứng trước file này trong main.tex) — file này dùng không gloss lại, đúng quy ước; "Trưởng nhóm (Group Leader)" định nghĩa ở phan2.tex:325 (trước file này); "(iCalendar)" gloss tại chỗ đúng §1. Lỗi nhất quán duy nhất: tên UC-02 ≠ tiêu đề subsubsection.
- e. Honesty: L1–L3 truy được phan1.tex:484,544; số 1s/10s có cite NN/g (HTTP 200) + disclaimer "mục tiêu thiết kế" — đạt; con số "hai đến ba" KHÔNG TRUY ĐƯỢC NGUỒN (đã gắn cờ ở bảng vi phạm); mọi mã US-01..US-23/FR/NFR tham chiếu chéo phan1/ket-luan đều resolve.
- f. §3/§4/§7: ký hiệu h/m/p/k/b — không xuất hiện trong file (N/A); nhãn tab:... đúng tiền tố; 8 bảng UC dùng `tabularx |P{3.2cm}|X|` trong `table[H]` + `\FloatBarrier` và đủ 12 hàng đúng thứ tự; bảng dài US/FR dùng longtable (không cấm); nháy Unicode vi phạm quy ước repo (đã liệt kê). Không proposition/algorithm/eq trong file.
