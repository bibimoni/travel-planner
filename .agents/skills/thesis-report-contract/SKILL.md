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
- **Không tự chế thuật ngữ.** Dùng thuật ngữ chuẩn đã có sẵn: phạm vi thí điểm / phạm vi kiểm chứng (phần đã chứng minh), phạm vi hoặc yêu cầu sản phẩm (phần mục tiêu), đường bao hiệu năng (envelope, đã có sẵn). Không coin các cụm mới như "đường bao thí điểm". Nếu thực sự cần khái niệm chưa có tên, định nghĩa tường minh một lần và dùng nhất quán.
- Con số, hằng số (σ₁=33, r=0,1, n≤10, 0,6%, 360/360, 18 testcase), tên riêng, trích dẫn, bảng giá trị: tuyệt đối bảo toàn (xem mục 2).

### 1.1 Thuật ngữ kỹ thuật — cấm dịch sát nguyên tử (word-level ban list)

Thuật ngữ công nghệ đang dùng (pipeline, stack, workflow, framework, token, embedding...) trong ngữ cảnh phần mềm/AI **giữ tiếng Anh** (gloss lần đầu theo §1), không dịch sang danh từ vật lý hay hành chính. Quy ước khớp với cách viết IT tiếng Việt phổ biến (khảo sát 2026-09: tài liệu phổ cập giữ nguyên "pipeline", "workflow", "framework"; "đường ống" chỉ là chú thích từ nguyên). Bắt nguồn: sự cố "đường ống ← pipeline" lọt vào report.

Bảng cấm — grep bắt buộc sau khi sửa (gộp vào lượt bảo toàn mục 5):

| Không dùng | Khi ý là | Dùng thay thế |
|---|---|---|
| đường ống | pipeline (software/AI/data) | pipeline |
| chồng (danh từ) | stack (solver stack, tech stack) | tổ hợp / bộ … (gloss: stack), hoặc giữ stack |
| dòng công việc, dòng chảy công việc | workflow | workflow, hoặc quy trình |
| khuôn khổ, khung làm việc | framework (phần mềm) | framework |
| lõi (đứng một mình) | core | phiên bản rút gọn tối thiểu / phần chính (core) / cốt lõi |
| thật (làm tính từ) | real, actual | thực tế |
| mở khóa (tiềm năng), điều hướng (sự phức tạp), tác động có ý nghĩa | business cliché: unlock, navigate, impactful | nói thẳng hành động/kết quả |
| tận dụng | leverage (khi chỉ cần "dùng") | dùng, khai thác |
| chân lý, chân lý tham chiếu | ground truth | ground truth / gold fields (giữ tiếng Anh theo §3) |
| vỏ (danh từ phần mềm) | container bao ngoài | đối tượng có trạng thái, bản ghi |
| phong bì | envelope | đường bao (đã chuẩn ở §1) |
| khe cách (tới nghiệm tối ưu) | optimality gap | khoảng cách sai số (optimality gap) |
| đoạn giải | leg/segment (đường đi) | chặng |
| dấu đầy đủ | completeness marker | diễn giải đúng ngữ cảnh, không dịch nguyên tử |
| siêu heuristic | metaheuristic | metaheuristic |
| heurístic (có dấu) | heuristic | heuristic (không dấu — chuẩn toàn repo) |

Danh sách TRẮNG — chuẩn CS tiếng Việt, KHÔNG sửa (tránh false positive khi grep): ngăn xếp (stack ADT), hàng đợi, đống (heap), cây, đồ thị, cụm (cluster), trình điều khiển, độ trễ (latency), thông lượng (throughput), điểm nghẽn (bottleneck), tất định (deterministic), chồng chéo/chồng lặp (overlap), khung ngày/khung giờ + khung lý thuyết/khung hoạt động, luồng hội thoại/luồng xử lý, truy vết, đóng băng (freeze), chốt, lỗi thời, có thật/có thực (cụm động từ tồn tại — ngoại lệ của lệnh cấm "thật" tính từ), tác vụ, thực thể (instance; riêng dữ liệu chuẩn giữ "ground-truth instance"), chân trời thời gian, siêu tìm kiếm (metasearch), ảo giác (hallucination), thời gian chết, tái hoạch định (gloss "(replanning)" lần đầu), transfer day, base (điểm lưu trú), thang Likert, cận trên, thích nghi (adaptive — biến thể chuẩn, không viết "thích ứng").

Lệnh kiểm: `grep -rn "đường ống\|chồng bộ giải\|chồng phương pháp\|dòng công việc\|dòng chảy\|khuôn khổ\|khung làm việc\|mở khóa\|điều hướng sự\|tận dụng\|chân lý\|vỏ chuyến\|phong bì\|khe cách\|đoạn giải\|dấu đầy đủ\|siêu heuristic\|heurístic" Sections/`. Ngoại lệ: trích dẫn nguyên văn và tựa tài liệu trong `nguon-tham-khao.tex` không áp bảng này (mục 2).

## 2. Hợp đồng trung thực (honesty contract)

- Không đổi mức chắc chắn: "dự kiến", "kế hoạch", "chưa phải kết quả đo", "giả định thiết kế" giữ nguyên; không biến "có thể" thành "sẽ".
- Phân biệt lớp bằng chứng: *derived/theory*, *machine-verified* (đã chạy, đã đo), *planned* (chuyên gia/người dùng chưa chạy). Không trình bày số derived như số đo, không trộn kiểm chứng mức solver với đánh giá mức sản phẩm.
- Không thêm con số/ví dụ mới. Mọi con số phải truy được về `paper/main.tex` hoặc `SPEC_CORE.md`; mọi tài liệu tham khảo phải tồn tại trong `paper/references.bib` hoặc trang chính thức (đã đọc, không suy diễn).

## 3. Thuật ngữ & ký hiệu cố định (không đổi ngầm ý)

- Nhãn: **F1–F9** (đều là ràng buộc cứng: F1–F8 trên từng lịch, F9 về độ đa dạng của tập phương án), **E0/E1/E2** (ba nhánh thực nghiệm), **RQ1–RQ6** (sáu câu hỏi nghiên cứu của báo cáo — KHÔNG trùm paper's Q1–Q4), **QT-01–QT-08** (nhóm quy trình chức năng, định nghĩa trong `report/Sections/phan2.tex`, bảng `tab:nhom-quy-trinh-qt`).
- Từ khoá domain: ground-truth instance, gold fields, canonical schedule, independent checker, worst-member / worst-day fairness (ν, μ), K-diverse alternatives (Jaccard, D_min), pass^k, TRUST pins.
- Ký hiệu (theo chuẩn paper/main.tex): thành viên **h**, phương thức di chuyển **m**, địa điểm **i** (không phải p), ngày **d** (không phải k), base **b**; bảng ký hiệu trung tâm là `tab:cac-ky-hieu` — sửa ký hiệu thì phải sửa đồng loạt cả bảng và mọi \eqref liên quan (members: u_h, V_h, ω_h, R_h, W_h, C_h, B_h, acc_{hi}, φ_{hi}, v_{hi}).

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

## 7. Quy ước đặc tả use case (UC-xx)

Nguồn chuẩn: Thinhnotes — "Viết đặc tả Use Case sao đơn giản nhưng hiệu quả?" (đã đọc 2026-10, thinhnotes.com/chuyen-nghe-ba/viet-dac-ta-use-case-sao-don-gian-nhung-hieu-qua/), điều chỉnh cho LaTeX của repo. UC nằm ở Phụ lục A, `report/Sections/phu-luc-use-case.tex`.

**Khung bắt buộc:** mỗi UC là một bảng `tabularx` hai cột `|P{3.2cm}|>{\raggedright\arraybackslash}X|` trong `table[H]` (không caption, `\FloatBarrier` sau mỗi bảng), gồm đúng 10 hàng theo thứ tự: Use Case ID · Use Case Name · Description · Actor · Pre-Condition · Trigger · Basic Flow · Alternative Flow · Post-Condition · Exception Flow (nhãn cột trái bằng tiếng Anh theo mẫu Thinhnotes; nội dung các hàng viết tiếng Việt).

- **Description (Tổng quan)**: tối đa 3 dòng, cú pháp gần user story (là <tác nhân>, muốn <điều tên UC nói>, để <mục đích>) — theo Thinhnotes.
- **Sự kiện kích hoạt ≠ tiền điều kiện**: trigger là "cò nổ" khởi động UC (thường bắt buộc có); tiền điều kiện là điều phải có để UC thành công (có thể vắng).
- **Luồng chính**: happy case; MỖI bước một dòng (`\newline` trong ô cột X), đánh số 1., 2., ... liên tục; bước luân phiên giữa tác nhân và hệ thống, câu chủ động ("Người dùng chọn...", "Hệ thống ghi nhận..."). Không gộp nhiều bước vào một câu.
- **Luồng thay thế** = cách khác để UC VẪN THÀNH CÔNG (đường vòng tới đích): đánh mã theo bước chính nơi rẽ nhánh, dạng `X.Y.` (mẫu Thinhnotes dùng `4a`, `4a1` — report chuẩn hóa thành `4.1`). Mỗi nhánh nêu rõ điểm nhập lại hoặc lối thoát: "quay lại bước 2", "chuyển sang UC-04" (tương đương "Use Case tiếp tục bước X / tiếp tục Use Case khác").
- **Luồng ngoại lệ** = nhánh khiến UC KHÔNG đạt mục tiêu: mỗi ngoại lệ một dòng, mở đầu "Tại bước X:" khi gắn một bước cụ thể; phải kết bằng kết cục rõ ràng — dừng, giữ nguyên trạng thái hiện hành, hoặc chuyển UC khác (tương đương "Use Case dừng lại").
- **Phép thử phân loại**: kết quả cuối vẫn thành công → luồng thay thế; UC không đạt mục tiêu → luồng ngoại lệ. Không trộn.
- **Giới hạn và quy tắc**: không có hàng Special Requirement. Giá trị giới hạn (dung lượng tệp, thời hạn liên kết) ghi ngay tại bước áp dụng; yêu cầu bảo mật và hiệu năng nằm ở bảng NFR; quy tắc nghiệp vụ mới phải vào bảng FR trước.
- **Truy vết**: mã US-xx và FR-xx của từng UC ghi ở `docs/UML/usecases_inventory.md`, không ghi trong bảng đặc tả; hàng "Use Case Name" phải trùng với tiêu đề `\subsubsection` của UC đó; đổi US/FR phải quét lại mọi bảng UC. Post-condition của UC này có thể là trigger của UC kia — ghi rõ khi nối chuỗi (VD "sẵn sàng cho UC-04"). Không viết tên nút/màn hình cụ thể trừ khi mang tính tải trọng.
