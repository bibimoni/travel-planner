# Audit: Sections/ket-luan.tex (slug: ket-luan)

## Vi phạm chắc chắn

| Dòng | Trích nguyên văn | Vi phạm | Đề xuất sửa |
|---|---|---|---|
| 37 | `Chuỗi ràng buộc phụ thuộc kiểu thị thực (visa chains)` | §1/nhiệm vụ d — gloss lệch biến thể so với file đã định nghĩa: `phu-luc-mo-hinh-thuat-toan.tex:152` dùng `chuỗi ràng buộc kiểu thị thực (visa-processing chains)`. Lệch cả cụm Việt lẫn gloss Anh. | Khớp phụ lục: `Chuỗi ràng buộc kiểu thị thực (visa-processing chains)` |
| 21 | `trong lớp lịch trình chính tắc (canonical schedules)` | §1/nhiệm vụ d — gloss lệch biến thể: `phu-luc-mo-hinh-thuat-toan.tex:168` định nghĩa `Lịch trình chính tắc (canonical schedule)` (số ít). | Đổi gloss thành `(canonical schedule)` |
| 20 | `cỡ $n\leq 10$ địa điểm do không gian liệt kê tăng siêu giai thừa` | §3 — lệch ký hiệu với nguồn: phụ lục (dòng 227) và ke-hoach-danh-gia.tex:193 phát biểu `|O|≤ 10 địa điểm, D≤ 2 ngày`; file này dùng `n` không có trong bảng ký hiệu. Đồng thời §2 — "siêu giai thừa" (super-factorial) mạnh hơn phát biểu nguồn: phụ lục dòng 236 viết "tăng theo giai thừa", paper:691 "super-exponentially". | `Bộ giải chính xác chỉ khả thi tới cỡ $\abs{O}\le 10$ địa điểm, $D\le 2$ ngày do không gian liệt kê tăng xấp xỉ theo giai thừa…` (giữ nguyên dạng math như repo đang dùng) |
| 11 | `chứng nhận dựa trên dấu đầy đủ do bộ giải xuất` | §1 — cụm dịch sát gượng của `solver-provenance completeness marker` (paper:792; SPEC_CORE.md:281): "dấu đầy đủ" đọc trần nghĩa "vết đầy đủ", không gợi khái niệm cờ/dấu hiệu kết luận vô nghiệm do solver xuất. | `chứng nhận dựa trên cờ đầy đủ (completeness marker) do bộ giải xuất và được gắn nhãn đúng như vậy` — hoặc `bằng chứng đầy đủ (completeness marker)` |
| 36 | `mốc nối giữa các đoạn giải` | §1 — "đoạn giải" là từ tự chế (paper dùng `leg` cho chặng; không có ngữ dùng "đoạn giải" trong từ điển); §1 cấm tự chế thuật ngữ khi đã có từ chuẩn ("chặng"). | `mốc nối giữa các chặng được giải riêng` |
| 33 | `theo các tiêu chí kiểm tra được.` | Nhiệm vụ b — bị động cụt kiểu dịch sát ("…that are checkable"); câu đọc ngắc ngứ. Minor. | `theo các tiêu chí có thể kiểm tra được` |

## Từ đã tự kiểm chứng

| Từ/cụm | Kết luận | Chứng cứ |
|---|---|---|
| tổ hợp bộ giải (solver stack) | CHO PHÉP | Khớp đúng phương án contract §1.1 (“tổ hợp / bộ … (gloss: stack)”) và khớp byte gloss đã có ở `modau.tex:8`. Không phải “chồng”. |
| dấu đầy đủ | CẤM (xếp bảng vi phạm trên) | Nguồn là `solver-provenance completeness marker` — paper/main.tex:792 "infeasibility *claim* rests on a solver-provenance completeness marker (exit code 2…)"; SPEC_CORE.md:281 "exact solver's completeness marker grounds a certified `status: infeasible`". Không tra web được trong phiên (curl tới Wiktionary không trả nội dung); phán đoán "không phải ngữ dùng tiếng Việt chuẩn" dựa trên ngữ pháp: thành ngữ hiện có là "dấu hiệu/dấu vết", "dấu + tính từ" không tạo thành danh từ mảng ("sky"→"dấu trời" là ngoại lệ cổ, không tổng quát). Chủ đề nên xác nhận lại. |
| đoạn giải | CẤM (xếp bảng vi phạm trên) | paper/main.tex:227 "each traversed **leg** — each visit-to-visit…" — thuật ngữ chuẩn đã dùng trong repo là "chặng"; "đoạn giải" không xuất hiện ở bất kỳ file nào khác (grep toàn Sections/ = 0 hit ngoài ket-luan). |
| khung ngày / khung giờ | CHO PHÉP | Có trong danh sách TRẮNG §1.1 ("khung ngày/khung giờ (khung thời gian — từ riêng của report)"). |
| thang Likert | CHO PHÉP | Dùng nhất quán toàn repo (phan1.tex:332 "thang Likert năm mức"; ke-hoach-danh-gia "thang Likert 1--5"); tên riêng Likert không cần gloss. |
| siêu giai thừa | CẤM (đã xếp trong hàng dòng 20, gộp với lỗi ký hiệu) | Phản nguồn: phu-luc-mo-hinh-thuat-toan.tex:236 "tức tăng theo giai thừa"; paper/main.tex:691 "super-exponentially smaller". |
| F1--F9, E0/E1/E2, RQ1--RQ4, FR-04, FR-04.3 | CHO PHÉP, truy được nguồn | §3 nhãn cố định; FR-04 (thu-thap-yeu-cau-nghiep-vu.tex:442), FR-04.3 (dòng 444) tồn tại đúng nội dung "chuyến nhiều vùng, chặng qua đêm / kiểm tra độc lập gồm điểm nối giữa các chặng". |
| \cite{evers2012stochastic} | CHO PHÉP | Có trong nguon-tham-khao.tex:86 và tailieuthamkhao.tex:44; khớp phát biểu robust deadline buffers ở phụ lục dòng 152. |
| transfer day | CHO PHÉP | Đã định nghĩa gloss `(transfer day)` ở phu-luc-mo-hinh-thuat-toan.tex:60,133; dùng lại ở ket-luan dòng 23 không gloss lặp. |
| base | CHO PHÉP | Dùng trần nhất quán toàn repo (phu-luc-mo-hinh-thuat-toan.tex:60 "Nói riêng về base: đây là nơi nhóm ngủ lại…"). |

## ĐỀ XUẤT BỔ SUNG CONTRACT

| Loại | Hàng đề xuất | Chứng cứ |
|---|---|---|
| Bảng cấm | Không dùng: **dấu đầy đủ** — khi ý là `completeness marker` — thay bằng: cờ đầy đủ / bằng chứng đầy đủ (completeness marker) | paper/main.tex:792; SPEC_CORE.md:281; "dấu đầy đủ" chỉ 1 hit toàn repo (ket-luan.tex:11), không thuộc ngữ dùng tiếng Việt chuẩn |
| Bảng cấm | Không dùng: **đoạn giải** — khi ý là chặng được bộ giải xử lý (leg/solution segment) — thay bằng: chặng / chặng được giải | paper/main.tex:227,232,250 dùng "leg"; repo dùng "chặng" ở mọi nơi khác |
| Danh sách trắng | Thêm: **transfer day**, **base** (danh từ kỹ thuật của mô hình), **thang Likert** | Đã dùng nhất quán đa file (phu-luc-mo-hinh-thuat-toan.tex:60,133; phan1.tex:332; ke-hoach-danh-gia.aux:24) |
| Quy ước gloss | Quy tắc: gloss cross-file phải khớp byte biến thể đã định nghĩa (kể cả số ít/số nhiều: canonical schedule ≠ canonical schedules; visa-processing chains ≠ visa chains). | Hai lệch biến thể phát hiện ở ket-luan.tex dòng 21, 37 so với phu-luc-mo-hinh-thuat-toan.tex:152,168 |

## Phạm vi đã rà

Đã đọc đủ 40/40 dòng `Sections/ket-luan.tex`. Đã đi qua đủ các mục:
- (a) Grep bảng cấm §1.1 bằng đúng lệnh contract: 0 hit (đường ống, chồng bộ giải, dòng công việc, dòng chảy, khuôn khổ, khung làm việc, mở khóa, điều hướng sự, tận dụng, lõi, "thật " — đều sạch).
- (b) Translationese: rà từng câu; 1 điểm minor dòng 33.
- (c) Từ mới tự kiểm chứng: 2 cụm "dấu đầy đủ", "đoạn giải" — ghi rõ hạn chế tra cứu web (curl không trả nội dung), phán đoán dựa trên nguồn nội bộ + ngữ pháp, cần chủ đề xác nhận.
- (d) Gloss & nhất quán: 2 lệch biến thể khắc chắc (dòng 21, 37); các gloss khác khớp byte với modau/phụ lục.
- (e) Honesty: mọi nhãn (FR-04, FR-04.3, RQ1–RQ4, E0/E1/E2, F1–F9), citation (evers2012stochastic), ngữ bị động mức chắc ("dự kiến", "chưa phải kết quả đo" — phần kế hoạch đánh giá phát biểu đúng lớp planned) đều truy được; duy nhất "siêu giai thừa" tuyên bố mạnh hơn nguồn.
- (f) §3/§4: mọi \ref (`sec:rang-buoc-lich-trinh`, `sec:phuong-phap-giai`, `alg:alns`, `sec:danh-gia-chuyen-gia`) resolve tới \label thật; không có bảng/công thức/proposition nên các quy ước tabularx/eq/proposition không áp; ký hiệu $n$ lệch nguồn (đã cờ).
