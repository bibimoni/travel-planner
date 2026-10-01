# Audit: Sections/phu-luc-mo-hinh-thuat-toan.tex (slug: phu-luc-mo-hinh)

## Vi phạm chắc chắn

| Dòng | Trích nguyên văn | Vi phạm | Đề xuất sửa |
|---|---|---|---|
| 165 | `Thiết kế do đó dùng một chồng phương pháp (method stack): ...` | §1.1 bảng cấm: **chồng (danh từ) ← stack**. Dạng chuẩn đã chốt trong report: "tổ hợp bộ giải (solver stack)" (modau.tex:8, ket-luan.tex:10) | `Thiết kế do đó dùng một tổ hợp phương pháp (solver stack): ...` |
| 229 | `Để lý giải vì sao phong bì chính xác dừng ở cỡ $n\leq 10$...` | §1: quy ước cố định "đường bao hiệu năng (envelope, đã có sẵn)"; "phong bì" là danh từ vật lý (bao thư) dịch sát "envelope", cùng lớp "đường ống ← pipeline". paper/main.tex dùng "exact envelope" (dòng 650, 807); phan1.tex:467,499 đã dùng "đường bao hiệu năng" | `Để lý giải vì sao đường bao chính xác dừng ở cỡ $n\leq 10$...` |
| 60 + 133 | Gloss `(transfer day)` xuất hiện 2 lần (d.60: "...không tham quan (transfer day)"; d.133: "ngày rỗng (transfer day) mang $U_d=0$") | §1: gloss lần xuất hiện đầu; không gloss trùng lặp | Giữ gloss d.60; d.133 viết "ngày rỗng" (không ngoặc) |
| 150 + 256 | Gloss `(independent checker)` xuất hiện 2 lần trong cùng file | §1: gloss lần xuất hiện đầu; không gloss trùng lặp | Giữ gloss d.150; d.256 bỏ ngoặc, giữ "bộ kiểm tra độc lập" |
| 143 | Heading `\subsubsection{K phương án đa dạng ...}` — chữ K thường, trong khi d.240 cùng khái niệm viết `$K$ phương án` | §4 nhất quán LaTeX/ký hiệu toán trong tiêu đề (biến phải ở math mode) | `\subsubsection{$K$ phương án đa dạng và bộ kiểm tra độc lập}` |

Ghi chú quan sát (không tính vi phạm cứng): `(time windows)`, `(capacity)`, `(accessibility)` được gloss trong bảng \ref{tab:cac-ky-hieu} (d.22, 24, 26) và lặp lại trong mục F3/F6 (d.74, 77). Bảng ký hiệu trung tâm vốn là bảng tra nên mức này chấp nhận được; nếu siết §1 thì bỏ gloss ở d.74/77.

## Từ đã tự kiểm chứng

| Từ/cụm | Kết luận | Chứng cứ |
|---|---|---|
| chồng (danh từ) ← stack | CẤM | Contract §1.1 đã liệt kê tường minh ("chồng bộ giải" nằm trong lệnh grep bắt buộc). Trong repo, dạng chuẩn đã dùng: modau.tex:8 và ket-luan.tex:10 — "tổ hợp bộ giải (solver stack)". Không cần tra thêm ngoài contract. |
| phong bì ← envelope (nghĩa kỹ thuật/hình thức) | CẤM | (1) Wikipedia tiếng Việt "Phong bì" (https://vi.wikipedia.org/wiki/Phong_bì) là bài về bao thư vật lý — mục lục "Lịch sử / Phân loại / Sản xuất, in ấn" — không mang nghĩa toán/kỹ thuật. (2) Contract §1 đã cố định "đường bao hiệu năng (envelope, đã có sẵn)". (3) Trong repo: phan1.tex:467 "đường bao hiệu năng đã đo"; ke-hoach-danh-gia.tex:193 cũng mắc cùng lỗi "phong bì chứng nhận" (báo cáo riêng cho file đó). |
| đường bao ← envelope | CHO PHÉP (chuẩn) | Contract §1 liệt kê là thuật ngữ đã có sẵn; phan1.tex:467,499 dùng đúng. |
| bộ kiểm tra độc lập, lịch trình chính tắc, tìm kiếm lân cận lớn thích nghi, chèn tham lam, độ hối tiếc (regret), leo đồi, cắt tỉa, gieo hạt | CHO PHÉP | Thuật ngữ toán/tối ưu tiếng Việt chuẩn (giáo trình OR/Việt Nam); gloss tiếng Anh kèm đúng lần đầu; không nằm trong bảng cấm và không phải dịch sát nguyên tử kiểu "đường ống". |
| khung ngày / khung giờ | CHO PHÉP | Nằm trong danh sách TRẮNG §1.1. |
| cụm (điểm) | CHO PHÉP | Danh sách TRẮNG §1.1 ("cụm (cluster)"). |

## ĐỀ XUẤT BỔ SUNG CONTRACT

1. Thêm hàng vào bảng cấm §1.1: **phong bì** | ý: envelope (performance/exact/certification envelope) | dùng: **đường bao** (gloss: envelope). Chứng cứ: vi.wikipedia "Phong bì" chỉ là bao thư vật lý; contract đã chuẩn "đường bao"; paper dùng "exact envelope". Grep hiện có KHÔNG bắt được từ này — cần thêm "phong bì" vào lệnh grep §1.1. Hit hiện tại còn ở ke-hoach-danh-gia.tex:193 ("Phong bì chứng nhận chính xác").
2. §3 liệt kê ký hiệu "địa điểm p, ngày k" và members `acc_{hp}, φ_{hp}, v_{hp}` — nhưng paper/main.tex (d.147: `v_{hi}`) và toàn bộ file phụ lục này dùng chỉ số `i` (địa điểm) và `d` (ngày). Đề xuất sửa §3 thành "địa điểm i, ngày d" và members `acc_{hi}, φ_{hi}, v_{hi}` cho khớp paper (chuẩn mực tham chiếu), hoặc ghi chú rõ file nào theo biến thể nào. File đích hiện KHÔNG vi phạm vì theo đúng paper.

## Phạm vi đã rà

- Đã đọc đủ 262/262 dòng (hai lượt: 1–259, 255–262), đi qua đủ mục a–f.
- (a) Lệnh grep bảng cấm §1.1 chạy nguyên văn trên file đích: 0 hit ngoài "chồng" (d.165, vi phạm 1). Không có "đường ống / dòng công việc / dòng chảy / khuôn khổ / khung làm việc / mở khóa / điều hướng sự / tận dụng / lõi / thật (tính từ)".
- (b) Không thấy "thông qua việc", "được tiến hành", business cliché; văn dùng "--" và chủ động, đạt register.
- (c) Tự kiểm chứng 6 từ (bảng trên); chỉ "phong bì" trượt.
- (d) Gloss trùng: transfer day (2×), independent checker (2×) — đã lập biểu. Biến thể gloss khớp các file khác (worst-member fairness giống modau.tex).
- (e) Honesty: mọi con số/hằng số/citation truy được nguồn — σ₁=33, σ₂=9, σ₃=13 (paper/main.tex:560–563); r=0.1, 100 vòng (paper:564–565); δ₀=0.05, 0.35, 10⁻³ (paper:554–566); U₁(6)=5232, U₁(7)=37072, U₁(8)=297600, U₁(10)=26812160 (paper:697); B=2n−3 (paper:719); 3,8 MET → 2,8 kcal/phút @ 60 kg (paper:289–311); TNGo Hà Nội (paper:375, 881, kèm `\cite{tngo2026tariff}`); 8 lần gieo lại hạt (paper:745); 6 toán tử láng giềng (paper:536). Cả 7 khóa cite (fao2004energy, ainsworth2011compendium, jaccard1901, evers2012stochastic, nagata2006grouptours, anagnostopoulos2017tour, masthoff2004group) đều tồn tại trong paper/references.bib. KHÔNG có con số nào "không truy được nguồn". Ghi chú: mức chắc chắn "dự kiến / giả định của mô hình / chưa có kết quả đo" được giữ đúng (vd. d.96 nêu rõ mức bù năng lượng là giả định, không phải số đo).
- (f) LaTeX: tabularx + P{..} + `\FloatBarrier` đúng; không `\multirow`; nhãn tab:/eq:/md: hợp lệ; `\eqref` đều có định nghĩa trong file; proposition dùng đúng quy ước `\textbf{Ý chứng minh:}`, không `\begin{proof}`; mọi công thức đều có câu dẫn trước + giải nghĩa sau. Mệnh đề "Kích thước không gian liệt kê" không có `\label` nhưng cũng không được `\ref` ở đâu — không lỗi.
