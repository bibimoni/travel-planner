---
name: thesis-report-contract
description: Chỉnh sửa hay viết mới nội dung cho báo cáo tiếng Việt trong repo này (report/). Dùng khi edit, mở rộng, dịch, kiểm tra hay humanize bất kỳ file nào thuộc báo cáo đồ án. Gồm hợp đồng phong cách (style contract), hợp đồng trung thực (honesty contract) và quy ước kỹ thuật LaTeX của riêng dự án; áp dụng chồng lên stack humanizer-vi/grammar-checker-vi/style-guide-vi/translationese-cleaner-vi.
metadata:
  language: vi
  project: travel-planner group-thesis report
---

# Hợp đồng biên tập báo cáo đồ án (Vietnamese thesis report contract)

Skill project-level cho repo travel-planner. Báo cáo nằm ở `report/` (build: `report/main.tex`, sections ở `report/Sections/`), paper song ngữ nghiên cứu ở `paper/main.tex` (chuẩn mực tham chiếu), bản đặc tả hiện thực ở `SPEC_CORE.md`.

## 0. Trước khi sửa

1. Nếu có, đọc bốn skill nền (cài tại `~/.agents/skills/`; nguồn: github.com/longhang2004/vietnamese-humanizer):
   `humanizer-vi`, `translationese-cleaner-vi`, `grammar-checker-vi`, `style-guide-vi` (với `references/` tương ứng). Hợp đồng dưới đây **ghi đè** default của chúng khi xung đột.
2. Đọc hết file mục tiêu trước khi đụng vào. Chỉ chạm các file được giao; không chạm `main.tex`, `preamp.tex`, file người khác đang sở hữu.
3. Không chạy `latexmk` từ subagent (tránh đua file aux) — việc build do phiên chính làm ở cuối.

## 1. Phong cách tiếng Việt (style contract)

- Register: học thuật, súc tích, trung thực. Câu phải đọc tự nhiên như người viết tiếng Việt, **không** nghe như dịch từ tiếng Anh — cấu trúc lại câu khi cần (bớt bị động, bớt danh hoá, động từ đi trước).
- Trộn Việt–Anh là chủ động: thuật ngữ domain giữ tiếng Anh trong ngoặc ở lần dùng đầu, ví dụ *(canonical schedule)*, *(structured input)*, *(independent checker)*, *(worst-member fairness)*, *(pass^$k$)* — giữ nguyên byte các gloss đã có.
- Cấm từ gượng ít ai nói: **lõi** đứng một mình nghĩa core (→ "phiên bản rút gọn tối thiểu", "phần chính (core)", "bộ testcase nền tảng", hoặc giữ "core" nếu rõ hơn); **thật** làm tính từ (→ *thực tế*); các cụm bồn chỉnh kiểu dịch máy. "Cốt lõi" thì được.
- Con số, hằng số (σ₁=33, r=0,1, n≤10, 0,6%, 360/360, 18 testcase), tên riêng, trích dẫn, bảng giá trị: tuyệt đối bảo toàn (xem mục 2).

## 2. Hợp đồng trung thực (honesty contract)

- Không đổi mức chắc chắn: "dự kiến", "kế hoạch", "chưa phải kết quả đo", "giả định thiết kế" giữ nguyên; không biến "có thể" thành "sẽ".
- Phân biệt lớp bằng chứng: *derived/theory*, *machine-verified* (đã chạy, đã đo), *planned* (chuyên gia/người dùng chưa chạy). Không trình bày số derived như số đo, không trộn kiểm chứng mức solver với đánh giá mức sản phẩm.
- Không thêm con số/ví dụ mới. Mọi con số phải truy được về `paper/main.tex` hoặc `SPEC_CORE.md`; mọi tài liệu tham khảo phải tồn tại trong `paper/references.bib` hoặc trang chính thức (đã đọc, không suy diễn).

## 3. Thuật ngữ & ký hiệu cố định (không đổi ngầm ý)

- Nhãn: **F1–F9** (ràng buộc cứng + đa dạng), **E0/E1/E2** (ba nhánh thực nghiệm), **RQ1–RQ4** (câu hỏi nghiên cứu của báo cáo — KHÔNG trùm paper's Q1–Q4), RQ5+ nếu cần.
- Từ khoá domain: ground-truth instance, gold fields, canonical schedule, independent checker, worst-member / worst-day fairness (ν, μ), K-diverse alternatives (Jaccard, D_min), pass^k, TRUST pins.
- Ký hiệu: thành viên **h**, phương thức di chuyển **m**, địa điểm **p**, ngày **k**, base **b**; bảng ký hiệu trung tâm là `tab:cac-ky-hieu` — sửa ký hiệu thì phải sửa đồng loạt cả bảng và mọi \eqref liên quan (members: u_h, V_h, ω_h, R_h, W_h, C_h, B_h, acc_{hp}, φ_{hp}, v_{hp}).

## 4. Quy ước LaTeX của repo

- vntex/UTF-8: tiếng Việt có dấu KHÔNG nằm trong `\mathrm{}`; dùng `\text{}` hoặc ngoài math mode.
- `proposition` (in `\begin{proposition}[Tên]...\end{proposition}`, hiển thị **Mệnh đề 3.x**, section-numbered) — đừng khai `\newtheorem` mới; không dùng `\begin{proof}` (in ra "Proof." tiếng Anh) — viết "\textbf{Ý chứng minh:}" dạng prose.
- `algorithm2e` đã nạp với tuỳ chọn `[ruled,vlined]` (KHÔNG đục hộp quanh thuật toán; tên float là "Thuật toán"). Không nạp lại gói với tuỳ chọn khác.
- Bảng: `tabularx` với cột `P{..cm}` + `\FloatBarrier` sau mỗi bảng; nhãn `tab:...`; không `\multirow` (gói chưa nạp).
- Công thức có nhãn `eq:...`; mọi công thức phải có câu dẫn động cơ TRƯỚC khi xuất hiện (giải thích vì sao cần, nó giải quyết gì), rồi giải nghĩa ký hiệu SAU.
- `\newcommand{\inst}{\mathcal{I}}` đã có; methodology constants trong Thuật toán 1 không được đổi.
- Chương lai: §1 Giới thiệu, §2 Công trình liên quan, §3 Thiết kế, §4 Đánh giá, §5 Kết luận; cross-ref bằng `\ref{sec:...}` / `Chương~\ref{...}`, không hardcode số chương.

## 5. Quy trình audit khi sửa xong

1. Lượt bảo toàn: grep số/tên/khóa cite trước-sau; so khớp mọi `\label` còn nguyên và mọi `\ref` vẫn resolve.
2. Build trung tâm (phiên chính chạy): `cd report && latexmk -g -pdf -interaction=nonstopmode main.tex` — phải exit 0, 0 lỗi `!`, 0 Overfull mới, không undefined ref mới (cảnh báo tiền tồn đã biết, nếu có, ghi trong báo cáo handoff).
3. Báo cáo lại: số chỗ sửa, 3–5 cặp before→after tiêu biểu, mọi ngoại lệ buộc phải phá quy tắc.

## 6. Khi nghi ngờ nội dung lệch paper/SPEC_CORE

Không tự sửa ngầm. Ghi rõ điểm lệch (file, dòng, hai phiên bản) vào phần trả lời để chủ đề quyết.
