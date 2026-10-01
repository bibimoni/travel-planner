# Audit: front-matter (modau.tex, loi-cam-doan.tex, loi-cam-on.tex, bang-tu-viet-tat.tex)

## Vi phạm chắc chắn

| Dòng (file) | Trích nguyên văn | Vi phạm mục | Đề xuất sửa |
|---|---|---|---|
| modau.tex:8 | "các ràng buộc cứng F1--F9 (thiết lập chuỗi ngày, thời gian di chuyển, cửa sổ mở cửa, khung ngày, ngân sách, sức chứa, thể lực, điểm bắt buộc, cặp không tương thích và đa dạng giữa các phương án)" | §3 + honesty §6: danh sách liệt kê có **10 mục** cho 9 ràng buộc, **thiếu F1** (mỗi điểm tham quan tối đa một lần — visit-once, định nghĩa tại phu-luc-mo-hinh-thuat-toan.tex:72), đồng thời tách F3 thành hai mục ("thời gian di chuyển" + "cửa sổ mở cửa") và tách F8 thành hai mục ("điểm bắt buộc" + "cặp không tương thích"). Người đọc đếm theo dấu phẩy sẽ không khớp F1–F9. (ket-luan.tex:9 có cùng kiểu liệt kê thiếu F1 — mẫu chung, cần chủ đề quyết.) | Thêm "mỗi điểm tối đa một lần" và gộp đủ 9 mục, VD: "(mỗi điểm xuất hiện tối đa một lần, chuỗi ngày liên tục, thời gian di chuyển và cửa sổ mở cửa, khung ngày, ngân sách, sức chứa và điều kiện tham gia, thể lực, điểm bắt buộc và cặp không tương thích, đa dạng giữa các phương án)" |
| bang-tu-viet-tat.tex:8 | "ALNS & Adaptive Large Neighbourhood Search (tìm kiếm lân cận lớn thích nghi)" | §1 "giữ nguyên byte các gloss đã có": chính tả lệch biến thể — ở đây là "Neighbourhood" (Anh-Anh), còn paper/main.tex:39, 138 ("adaptive large neighborhood search"), modau.tex:8 và ket-luan.tex:10 đều dùng "Neighborhood" (Anh-Mỹ) | Sửa thành "Adaptive Large Neighborhood Search" |
| bang-tu-viet-tat.tex:38 | "TOPTW & ... (bài toán định hướng đội có cửa sổ thời gian)" | §1 gloss nhất quán giữa các file: modau.tex:8 + ket-luan.tex:9 định nghĩa "bài toán định hướng có cửa sổ thời gian **cho nhóm**" — bảng này dùng biến thể "**đội**" | Đồng bộ về "bài toán định hướng có cửa sổ thời gian cho nhóm" (biến thể đa số trong report) |
| bang-tu-viet-tat.tex:14 | "GT & Ground Truth (chân lý tham chiếu)" | §1 "Cấm từ gượng ít ai nói" + "Không tự chế thuật ngữ": "chân lý tham chiếu" là dịch sát nguyên tử của "ground truth" (xem bảng tự kiểm chứng dưới); bản thân report (ke-hoach-danh-gia.tex:57,62,69,146; phu-luc-testcase.tex:5) toàn giữ "ground truth"/"ground-truth instance" tiếng Anh | Sửa thành "Ground Truth (dữ liệu tham chiếu chuẩn)" hoặc "Ground truth (lịch trình/bản ghi tham chiếu)" — khớp cách dùng sẵn có của report |
| bang-tu-viet-tat.tex:4 | `\begin{tabular}{|c|P{10cm}|}` | §4: quy ước bảng của repo là `tabularx` với cột `P{..cm}` + `\FloatBarrier` sau mỗi bảng; file này dùng `tabular` thường và không có `\FloatBarrier` (fit bảng danh mục viết tắt full-width nên tabularx `X` là khớp hơn; FloatBarrier ở đây vô hại). Không có nhãn `tab:` cũng lệch quy ước, dù bảng front-matter không caption có thể là ngoại lệ hợp lý (pending chủ đề). | Đổi sang `\begin{tabularx}{\textwidth}{|c|X|}...` + `\FloatBarrier` sau `\end{tabularx}` |
| loi-cam-doan.tex:12 | "Khoa Khoa học và Kỹ thuật Máy tính – Trường Đại học Bách Khoa" | §4/quy ước typographic của repo: dùng gạch nối LaTeX `--`, file này dùng ký tự en-dash Unicode U+2013 (Biên dịch được với utf8/vntex nhưng lệch convention; loi-cam-on.tex:9 dùng đúng `--`) | Đổi "– " thành " -- " |

### Khuyến nghị hành văn (không chắc chắn vi phạm, để chủ đề quyết)

| Dòng (file) | Trích | Ghi chú |
|---|---|---|
| modau.tex:6 | "dễ dàng bị vỡ trong thực tế" | "bị vỡ" hơi khẩu ngữ cho register học thuật §1; đề xuất "thất bại/sai khi áp dụng thực tế" |
| modau.tex:8 | "Chi tiết của nhóm được mô hình hoá thành bài toán tối ưu" | Chủ ngữ "Chi tiết của nhóm" mơ hồ; đề xuất "Yêu cầu chuyến đi của nhóm được mô hình hoá..." |
| modau.tex:8 | "thiết lập chuỗi ngày" | Biến thể lệch với "chuỗi ngày liên tục (day chaining)" ở phu-luc-mo-hinh-thuat-toan.tex:73 |
| loi-cam-on.tex:7 & 11 | "nguồn động lực to lớn" / "nguồn động lực tinh thần to lớn" | Lặp gần nguyên cụm ở đoạn 1 và đoạn 4; đề xuất biến hóa câu đoạn 4 |
| bang-tu-viet-tat.tex:14 | hàng "GT" | Viết tắt GT không được dùng ở bất kỳ file nào khác trong Sections/ (grep `\bGT\b` chỉ trúng chính bảng này; ke-hoach-danh-gia.tex:136 viết đầy đủ "Ground Truth"); cân nhắc bỏ hàng |
| bang-tu-viet-tat.tex (cả bảng) | thứ tự hàng | Không theo thứ tự bảng chữ cái (sau LLM là ODbL, MET, PAL, BMR, kcal rồi mới đến OSM...): ALNS, E0/E1/E2, F1–F9, GT, LLM, ODbL, MET, PAL, BMR, kcal, OSM, pass^k, POI, RQ1–RQ4, SA, TOPTW. Đề xuất sort: ALNS, BMR, E0/E1/E2, F1–F9, GT, kcal, LLM, MET, ODbL, OSM, PAL, pass^k, POI, RQ1–RQ4, SA, TOPTW |
| bang-tu-viet-tat.tex:20 | "$1\,\mathrm{MET} = 1\,$kcal/kg/h" | Paper (main.tex:289) nói đầy đủ "net above quiet rest", phu lục (dòng ~95) nói "tính thêm so với nghỉ"; gloss ở bảng hơi rụt — nếu sửa thì thêm "phần thêm so với lúc nghỉ" cho khớp |

## Từ đã tự kiểm chứng

| Từ/cụm | Kết luận | Chứng cứ |
|---|---|---|
| chân lý tham chiếu ← ground truth | **CẤM** | (1) Wikipedia tiếng Việt, bài "Chưng cất tri thức" — https://vi.wikipedia.org/wiki/Chưng_cất_tri_thức — trích wikitext: "Nếu nhãn thực tế (ground truth) có sẵn cho tập chuyển giao..." → mẫu dùng phổ biến: gloss Việt "nhãn thực tế" + giữ "ground truth" trong ngoặc, KHÔNG dùng "chân lý". (2) Wikipedia tiếng Việt, bài "Chân lý" — https://vi.wikipedia.org/wiki/Chân_lý — "Chân lý ... là thuộc tính của những gì phù hợp với sự thật hoặc thực tại... niềm tin, mệnh đề hay câu trần thuật" → từ triết học thông dụng, không phải thuật ngữ ML/định chuẩn. (3) Tìm fulltext "chân lý" + "ground truth" trên vi.wikipedia: 4 hit đều thuộc nghĩa triết học/tuyên truyền ("chân lý lịch sử", "chân lý toán học"). |
| mô phỏng tôi ← simulated annealing (SA) | **CHO PHÉP** (có ghi chú) | Wikipedia tiếng Việt dùng biến thể khác: bài "Tối ưu hóa (toán học)" — https://vi.wikipedia.org/wiki/Tối_ưu_hóa_(toán_học) — "phương pháp luyện thép (simulated annealing)"; bài "Mạng thần kinh" — "giải thuật luyện kim (simulated annealing)". "Tôi/luyện kim loại" là chuẩn Việt luyện kim nên "mô phỏng tôi" là gloss tự nhiên, không phải dịch sát vật-lý-lạc-ngữ-cảnh như "đường ống"; giữ nguyên ngoặc tiếng Anh nên đủ rõ. Ghi chú: nếu muốn khớp Wikipedia, đổi gloss thành "luyện thép/luyện kim". |
| đường ống / chồng bộ giải / dòng công việc / dòng chảy / khuôn khổ / khung làm việc / mở khóa / điều hướng sự / tận dụng | Không có hit | Đã chạy đúng lệnh grep §1.1 trên cả 4 file đích (và toàn Sections/): 0 kết quả. |
| khung ngày (modau.tex:8), luồng hội thoại | Danh sách trắng §1.1 | "khung ngày" nằm trong whitelist ("khung ngày/khung giờ"); modau dùng đúng nghĩa day-horizon (F4). |
| solver stack → "tổ hợp bộ giải (solver stack)" (modau.tex:8) | **CHO PHÉP** theo §1.1 | Cột "Dùng thay thế" của chính bảng cấm cho phép "tổ hợp / bộ … (gloss: stack)"; khớp byte với ket-luan.tex:10. |

## ĐỀ XUẤT BỔ SUNG CONTRACT

| Không dùng | Khi ý là | Dùng thay thế | Chứng cứ |
|---|---|---|---|
| chân lý (tham chiếu/tuyệt đối) | ground truth (nhãn/dữ liệu chuẩn để so sánh trong ML/đánh giá) | giữ "ground truth" (+ gloss "nhãn thực tế", "dữ liệu tham chiếu chuẩn", "lịch trình tham chiếu") | xem bảng tự kiểm chứng: Wikipedia vi "Chưng cất tri thức" dùng "nhãn thực tế (ground truth)"; "chân lý" là từ triết học (Wikipedia vi "Chân lý"). Lưu ý: ke-hoach-danh-gia.tex:146 có "chân lý tuyệt đối do máy tính xác định" — cùng lớp, nên đưa cụm này vào lệnh grep §1.1 để các audit khác bắt được. |

Không đề xuất thêm hàng nào cho danh sách TRẮNG.

## Phạm vi đã rà

- Đã đọc toàn bộ 4 file: modau.tex (13 dòng), loi-cam-doan.tex (19 dòng), loi-cam-on.tex (21 dòng), bang-tu-viet-tat.tex (40 dòng) — tổng 93 dòng, từng dòng.
- Đã đọc toàn bộ SKILL.md (§0–§7, gồm §7 dù 4 file này không có bảng UC).
- (a) Grep bảng cấm §1.1 bằng đúng pattern của contract trên 4 file đích + toàn `Sections/`: 0 hit (không ngoại lệ nào cần xét).
- (b) Hành văn/translationese: không thấy bị động dịch sát, danh hóa dây chuyền, "thông qua việc", "được tiến hành", business cliché trong 4 file; các điểm nhỏ (khẩu ngữ "bị vỡ", chủ ngữ mơ hồ, lặp cụm) liệt kê ở mục khuyến nghị. loi-cam-doan/loi-cam-on là văn thể nghi thức (cam đoan/cảm ơn) — register phù hợp.
- (c) Từ Việt thay thuật ngữ Anh: tự kiểm chứng web cho "chân lý tham chiếu" (→ CẤM) và "mô phỏng tôi" (→ CHO PHÉP); kiểm "khung ngày", "solver stack" theo whitelist/bảng cấm của contract.
- (d) Gloss & nhất quán: đối chiếu chéo ALNS (Neighborhood vs Neighbourhood), TOPTW ("cho nhóm" vs "đội"), GT/"chân lý tham chiếu" với ke-hoach-danh-gia.tex, phu-luc-testcase.tex; worst-member/worst-day fairness, independent checker, pass^k, E0/E1/E2 (ke-hoach-danh-gia.tex:31–35), F1–F9 (phu-luc-mo-hinh-thuat-toan.tex:72–80,148) — khớp trừ các lỗi đã liệt kê.
- (e) Honesty §2: mọi con số/tên riêng trong 4 file truy được nguồn: F1–F9, TOPTW, ALNS, K phương án, independent checker (paper/main.tex passim); MET 1 kcal/kg/h (paper/main.tex:289; phu-luc dòng ~95); PAL/BMR/Schofield/FAO-WHO-UNU 2004 (paper/main.tex:283–287; nguon-tham-khao.tex:96–98, cite `fao2004energy` tồn tại); W_h đo bằng kcal (paper/main.tex:241, 283); pass^k ↔ tau-bench (ke-hoach-danh-gia.tex:83). Mức chắc chắn được giữ đúng: modau.tex:10 nói rõ "đánh giá ... với chuyên gia du lịch hiện là kế hoạch thực nghiệm" (planned), không nâng cấp thành kết quả — tốt. `\ref{sec:danh-gia-chuyen-gia}` resolve về ke-hoach-danh-gia.tex:2. **Một điểm lệch nội dung cần chủ đề quyết**: danh sách ràng buộc ở modau.tex:8 thiếu F1 và chia F3/F8 thành 10 mục (chi tiết trong bảng vi phạm). Tên PGS.TS Võ Thị Ngọc Châu khớp giữa loi-cam-doan.tex:7 và loi-cam-on.tex:7.
- (f) §3/§4: không có \mathrm{} chứa tiếng Việt có dấu; không có proposition/algorithm2e; ký hiệu W_h, K, $\mathrm{pass}^k$ đúng; duy nhất bảng danh mục viết tắt lệch quy ước tabularx/FloatBarrier (đã liệt kê); dash Unicode U+2013 ở loi-cam-doan.tex:12 lệch convention `--`.

Kết luận: 4 file front-matter tương đối sạch — 6 vi phạm chắc chắn (1 nội dung F1–F9, 1 chính tả ALNS, 1 lệch gloss TOPTW, 1 từ tự chế "chân lý tham chiếu", 1 quy ước bảng §4, 1 dash Unicode) + 7 khuyến nghị hành văn/trình bày.
