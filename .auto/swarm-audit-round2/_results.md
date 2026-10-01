# Swarm Report: High-effort Vietnamese report prose audit (round 2, read-only, gpt-6-luna)

**Mode:** swarm | **Tier:** premium | **Status:** completed

## Tasks

### ✓ explore: report/Sections/bang-tu-viet-tat.tex + report/Sect
- **Model:** openai-codex:gpt-6-luna | **Duration:** 2m 41s | **Turns:** 7
- **Tokens:** ↑73k ↓11k | **Cost:** $0.02

  **Output:**

  ```
  ### Findings
  
  **P2**
  
  - `report/Sections/bang-tu-viet-tat.tex:32` | “POI … (điểm tham quan)” | Hẹp hơn cách gọi trong phần thuật ngữ của báo cáo; POI còn gồm địa điểm không nhất thiết là điểm tham quan. | `điểm tham quan` → `địa điểm quan tâm` | `phan2.tex:486` định nghĩa “địa điểm quan tâm (Point of Interest, POI)”; confidence cao.
  - `report/Sections/bang-tu-viet-tat.tex:20` | “hệ số chuyển mức hoạt động sang năng lượng” | Cụm gượng và không khớp phần giải thích cùng báo cáo. Không kết luận định nghĩa kỹ thuật sai. | `hệ số chuyển mức hoạt động sang năng lượng` → `đơn vị biểu thị cường độ hoạt động so với lúc nghỉ` | `phu-luc-mo-hinh-thuat-toan.tex:95` dùng đúng cách diễn đạt đề xuất; chưa đối chiếu độc lập với tài liệu Compendium được trích dẫn.
  - `report/Sections/modau.tex:6` | “thường chỉ tạo ra văn bản trôi chảy, đọc có vẻ hợp lý nhưng lại dễ dàng bị vỡ trong thực tế” | “bị vỡ” khẩu ngữ; “chỉ” và “dễ dàng” khái quát mạnh hơn bằng chứng cụ thể nêu ngay trong câu. Đây cần tác giả xác nhận, không nên tự hạ mức chắc chắn. | Gợi ý: `thường tạo lịch trình trôi chảy, có vẻ hợp lý nhưng vẫn dễ vi phạm các ràng buộc cứng khi áp dụng thực tế` | Kết quả benchmark trong báo cáo hỗ trợ vấn đề khả thi, nhưng chưa đủ để xác nhận mệnh đề rộng về “các mô hình này” nói chung; confidence vừa.
  
  **P3**
  
  - `report/Sections/bang-tu-viet-tat.tex:22` | “tỷ lệ tổng tiêu thụ / tiêu thụ nền” | Dạng gạch chéo rút gọn khiến thiếu rõ đối tượng được so sánh. | `tỷ lệ tổng tiêu thụ / tiêu thụ nền` → `tỷ số giữa tổng năng lượng tiêu hao và mức tiêu hao năng lượng nền` | Khớp định nghĩa PAL trong `phu-luc-mo-hinh-thuat-toan.tex:95`; confidence cao.
  
  ### Quyết định tác giả
  
  Câu về khả năng các mô hình ngôn ngữ vi phạm ràng buộc nên được đối chiếu với phạm vi bằng chứng benchmark trước khi giữ cách khái quát hiện tại.
  
  ### Đã rà soát
  
  Các phát hiện trước về danh sách F1–F8, gloss TOPTW, cách viết ALNS, gloss GT và kiểu bảng đã được cập nhật trong snapshot hiện tại. Tóm tắt nêu rõ đánh giá với chuyên gia du lịch **là kế hoạch thực nghiệm**, không phải kết quả; không có nội dung về “điểm chuyên gia” trong hai file được giao.
  
  Không sửa file và không chạy `latexmk` theo phạm vi read-only. Build status chưa được kiểm tra.
  ```

### ✓ explore: report/Sections/phan1.tex
- **Model:** openai-codex:gpt-6-luna | **Duration:** 3m 55s | **Turns:** 8
- **Tokens:** ↑103k ↓11k | **Cost:** $0.02

  **Output:**

  ```
  Audit độc lập `report/Sections/phan1.tex` (774 dòng), đối chiếu toàn bộ contract và bốn skill. **Không sạch; không sửa file, không chạy `latexmk`.** Các điểm còn tồn tại:
  
  ### Cần tác giả quyết định
  
  1. **P1 — `report/Sections/phan1.tex:118–123, 161–164`** | “độ tin cậy thấp” / “độ tin cậy đã được kiểm chứng” | Bảng đo **tỷ lệ kế hoạch hợp lệ**, không đo độ tin cậy theo nghĩa tính ổn định; đang khái quát kết quả validity thành reliability. | `độ tin cậy thấp` → `tỷ lệ lịch trình hợp lệ thấp`; cân nhắc sửa câu sau thành “tỷ lệ hợp lệ quan sát được trên các benchmark”. | Bằng chứng ngay trong bảng 134–140 ghi các tỷ lệ hợp lệ; **tin cậy cao**. Đây là phát hiện mới.
  
  2. **P2 — `report/Sections/phan1.tex:69–78`** | “Không một công cụ phổ thông nào kiểm tra tự động những điều kiện này.” | Tuyên bố phủ định phổ quát, nhưng bằng chứng tiếp theo chỉ nói về các bản kế hoạch nhóm thu thập, không cho biết đã khảo sát công cụ nào. | Nếu chưa khảo sát công cụ: “Trong quy trình thủ công được mô tả, các điều kiện này chưa được kiểm tra tự động…” | Phạm vi bằng chứng không nâng đỡ tuyên bố phổ quát; **tin cậy cao**. Cần tác giả xác nhận phạm vi khảo sát.
  
  3. **P2 — `report/Sections/phan1.tex:16–19`** | “chi phí phối hợp tăng gần như tuyến tính … thay vì giảm dần như trực giác thường nghĩ” | Quan hệ “trực giác thường nghĩ” không rõ căn cứ hoặc đối tượng so sánh; làm luận điểm mở đầu khó theo dõi. | Bỏ vế “thay vì giảm dần như trực giác thường nghĩ” nếu đây không phải kết quả quan sát riêng. | Câu tự đưa ra nhận định nhưng không nêu căn cứ; **tin cậy vừa**. Cần tác giả xác nhận có dữ liệu cho so sánh này không.
  
  ### Sửa cơ học / thuật ngữ
  
  4. **P2 — `report/Sections/phan1.tex:278`** | “Kiểm thử biến hình (metamorphic testing)” | Thuật ngữ hợp lệ, nhưng chỉ xuất hiện ở tiêu chí M1; không tìm thấy trong `paper/`, `research/`, `SPEC_CORE.md` hay phần đánh giá khác để xác nhận đây là phép thử dự kiến. Vấn đề là truy vết, không phải bản dịch. | Bỏ mục này nếu không nằm trong kế hoạch; nếu có, ghi rõ phép thử tương ứng trong kế hoạch đánh giá. | Tìm kiếm toàn repo; **tin cậy cao**. Phát hiện này vẫn còn từ audit trước, chưa thấy được xử lý.
  
  5. **P2 — `report/Sections/phan1.tex:306–307, 319, 677`** | “thực thể gốc”, “các trường tham chiếu” | Lệch thuật ngữ cố định trong contract (`ground-truth instance`, `gold fields`) và cách gọi ở kế hoạch đánh giá; khó truy vết ý nghĩa giữa các phần. | Dùng nhất quán `ground-truth instance` và `gold fields` theo glossary dự án. | Contract §3 và `ke-hoach-danh-gia.tex:57`; **tin cậy cao**. Chưa thấy được sửa từ audit trước.
  
  6. **P2 — `report/Sections/phan1.tex:290–291`** | “Khe hở giữa nghiệm của heuristic và nghiệm chính xác” | Dùng không nhất quán với thuật ngữ `khoảng cách sai số (Optimality Gap)` ngay ở tiêu chí M3; “khe hở” cũng lệch glossary contract. | “Khoảng cách sai số (optimality gap) giữa nghiệm heuristic và nghiệm chính xác”. | Contract §1.1, đối chiếu dòng 297; **tin cậy cao**. Phát hiện này bổ sung.
  
  7. **P3 — `report/Sections/phan1.tex:371, 412`** | “chốt lịch chung” | Khẩu ngữ trong phần thuyết minh học thuật; không làm đổi nghĩa nhưng lệch register. | “xác nhận lịch trình chung”. | Nhất quán với register học thuật súc tích của contract; **tin cậy vừa**. Cụm này đã được nêu trong audit trước, vẫn còn.
  
  Các lỗi đã nêu trước đó về `\FloatBarrier`, hardcode chương, và “siêu heuristic” **đã được khắc phục**; không lặp lại ở đây. Gloss `Independent Checker` viết hoa ở dòng 295 cũng chưa khớp lần gloss đầu, nhưng ưu tiên thấp hơn các điểm trên.
  ```

### ✓ explore: report/Sections/phan2.tex
- **Model:** openai-codex:gpt-6-luna | **Duration:** 2m 49s | **Turns:** 6
- **Tokens:** ↑96k ↓9.6k | **Cost:** $0.02

  **Output:**

  ```
  Independent second-pass audit: **3 actionable findings**. No repository changes made. I read all of `report/Sections/phan2.tex`, the project contract, the four installed Vietnamese skills, and relevant academic-register/translation references.
  
  1. **P2 — Symbol convention | `report/Sections/phan2.tex:488`**  
     Quote: “khung hoạt động $[e_p,l_p]$ … $a_p$ … $d_p$”  
     The contract fixes location index **i**, not **p**. Use `$[e_i,l_i]$`, `$a_i$`, `$d_i$` consistently; this preserves meaning while matching the report’s notation. **High confidence.**
  
  2. **P2 — Actor ambiguity | `report/Sections/phan2.tex:642`**  
     Quote: “Báo bằng một câu nói; hệ thống sửa ít nhất có thể…”  
     The table describes system intervention, but the service blueprint identifies this stage as the user “Báo sự cố.” It is unclear who reports in one sentence. If the user is intended: “Người dùng báo sự cố bằng một câu; hệ thống sửa ít nhất có thể…” **Medium confidence; verify intended actor.**
  
  3. **P2 — Market claim needs qualification | `report/Sections/phan2.tex:352`**  
     Quote: “thế hệ thứ tư thì chưa” [has a clear revenue model]  
     Earlier, the section says some dedicated planning tools use subscriptions/freemium (around lines 184–191), so the categorical claim conflicts with its own account. **Author decision:** distinguish “some revenue models exist” from “no dominant/standard model,” if that is the intended claim. **Medium confidence; substantive, not a mechanical edit.**
  
  **Expert/user scoring check:** The nearby rubric explicitly says expert-scored satisfaction and fairness are based on the input profile and do not replace users’ self-reports (line 773). The distinction is clear; I found no supported change to recommend there.
  
  Previously flagged changes now present include the corrected 37% denominator, two-benchmark wording, “có thể đi được,” chapter cross-reference, QT definitions, and HarmoTrek introduction. The required banned-phrase grep returned no matches.
  
  **Build:** not run (read-only request; no `latexmk`).
  ```

### ✓ explore: report/Sections/cong-trinh-lien-quan.tex
- **Model:** openai-codex:gpt-6-luna | **Duration:** 2m 11s | **Turns:** 9
- **Tokens:** ↑82k ↓7.7k | **Cost:** $0.02

  **Output:**

  ```
  ## Phát hiện độc lập
  
  1. **P1 — `report/Sections/cong-trinh-lien-quan.tex:47,49`** | “kiểm tra tính khả thi … NP-đầy đủ”; “Vì ngay cả kiểm tra khả thi cũng đã NP-đầy đủ” | Nguồn nói bài toán TOP-ST-MIN là NP-đầy đủ ở bước **tìm** nghiệm khả thi, không phải kiểm tra một nghiệm đã cho. Cách viết hiện tại nhầm hai bài toán và dùng nhầm kết quả đó làm căn cứ cho lựa chọn ở câu sau. | `kiểm tra tính khả thi` → `tìm một nghiệm khả thi`; ở câu 49, nêu rõ kết quả áp dụng cho TOP-ST-MIN. | **Độ tin cậy cao.** Hồ sơ nguồn trong repo ghi nguyên văn claim “Even finding a feasible solution is NP-complete” và mức xác minh abstract: `research/RESEARCH_NOTES.md:77`; nguồn: https://doi.org/10.1016/j.cor.2025.107170. |
  
  ## Cần quyết định của tác giả
  
  - **`cong-trinh-lien-quan.tex:23`** | “tín hiệu cho thấy nhu cầu mô hình hoá giá trị phụ thuộc giờ đang tăng” | Một công trình về *variable profit* chứng minh có hướng nghiên cứu này, nhưng riêng nó không chứng minh nhu cầu đang tăng. Không có sửa đổi thuần cơ học nào vừa giữ nguyên tuyên bố về xu hướng vừa khắc phục thiếu bằng chứng. Có thể bổ sung bằng chứng về xu hướng, hoặc chủ động thu hẹp thành “một ví dụ về mô hình hoá giá trị phụ thuộc giờ”. **Độ tin cậy: vừa–cao.** Công trình được dẫn: https://doi.org/10.1016/j.asoc.2024.111399.
  
  Các claim còn lại được rà soát không cho thấy sai lệch đáng kể về con số, phạm vi hay mức chắc chắn; những điểm đã nêu trong audit trước không lặp lại ở đây. File này **không có** nội dung về “điểm chuyên gia” hay các đoạn chuyên gia/người dùng nêu trong yêu cầu.
  
  **Không chỉnh sửa file. Không chạy `latexmk`; trạng thái build chưa được kiểm tra.** `git status` cho thấy file báo cáo và contract đã có thay đổi trong working tree; các thay đổi đó không do lượt audit này thực hiện.
  ```

### ✓ explore: report/Sections/thu-thap-yeu-cau-nghiep-vu.tex
- **Model:** openai-codex:gpt-6-luna | **Duration:** 2m 30s | **Turns:** 4
- **Tokens:** ↑89k ↓13k | **Cost:** $0.02

  **Output:**

  ```
  ## Kết quả second-pass
  
  Đã đọc toàn bộ `report/Sections/thu-thap-yeu-cau-nghiep-vu.tex` (504 dòng), hợp đồng repo, cả bốn skill tiếng Việt và các reference liên quan. Đối chiếu `.auto/swarm-audit/thu-thap-yeu-cau.md` sau lượt đọc độc lập.
  
  1. **P2 — `report/Sections/thu-thap-yeu-cau-nghiep-vu.tex:187`** | “Tại bước 7: thành viên từ chối tham gia” | Bước 7 đã xử lý hồ sơ của thành viên sau khi họ xác nhận tham gia ở bước 6; nhánh từ chối gắn sai bước. | `Tại bước 7` → `Tại bước 6` | Luồng UC-02, dòng 181–187; **độ tin cậy cao**.
  
  2. **P2 — `report/Sections/thu-thap-yeu-cau-nghiep-vu.tex:253`** | “bằng ngôn ngữ người đọc được” | Cụm này gượng và có thể bị hiểu là “ngôn ngữ mà người đọc biết”, thay vì cách diễn đạt dễ hiểu để xác nhận. | `bằng ngôn ngữ người đọc được` → `bằng cách diễn đạt dễ hiểu` | Ngữ cảnh bước xác nhận đầu vào; **độ tin cậy cao**.
  
  3. **P2 — `report/Sections/thu-thap-yeu-cau-nghiep-vu.tex:217`** | “1. Hệ thống đọc… 2. Hệ thống truy vấn… 3. Hệ thống loại bớt… 4. Hệ thống hiển thị…” | Luồng chính UC-03 có bốn bước hệ thống liên tiếp, không theo quy ước luân phiên tác nhân–hệ thống của §7. Có thể gộp các thao tác hệ thống thành một bước trình bày kết quả, rồi giữ bước người dùng chọn làm bước kế tiếp. | Gộp bước 1–4 thành một bước hệ thống; giữ nguyên nội dung và thứ tự xử lý | Hợp đồng §7; **độ tin cậy cao**.
  
  4. **P2 — Cần quyết định của tác giả — `report/Sections/thu-thap-yeu-cau-nghiep-vu.tex:353`** | “hệ thống không tự ý báo hay tự ý đổi” | “Không tự ý báo” chưa rõ là không tự cảnh báo khi lịch lệch thực tế hay không thông báo sau khi Trưởng nhóm áp dụng thay đổi; bước 6 ở dòng 361 lại yêu cầu thông báo cả nhóm. | Nếu ý là không tự cảnh báo khi lịch lệch: `không tự ý báo` → `không chủ động cảnh báo khi lịch lệch thực tế` | Đối chiếu UC-07 bước 6 và US-17; **độ tin cậy vừa**, cần xác nhận nghĩa “báo”.
  
  **Đối chiếu findings cũ:** UC-02 đã thống nhất tên; nhánh thay thế đã nêu điểm tiếp tục; quy tắc riêng tư đã có tham chiếu NFR-01; cách gọi “vỏ chuyến đi” không còn trong nội dung hiện hành. Hai điểm cũ vẫn còn nguyên: “đối tượng chứa có trạng thái” (dòng 104) và số “hai đến ba” chưa có căn cứ truy được (dòng 259); không lặp lại thành finding mới. Không thấy nội dung đang hoạt động về `điểm chuyên gia` trong file này; đoạn chuyên gia ở dòng 4–22 đã bị chú thích.
  
  **Kiểm chứng:** không sửa file và không chạy `latexmk` theo yêu cầu read-only/quy ước repo. Build status chưa được kiểm tra; phiên chính cần chạy build sau các thay đổi nếu có.
  ```

### ✓ explore: report/Sections/thiet-ke-bo-sung.tex
- **Model:** openai-codex:gpt-6-luna | **Duration:** 3m 2s | **Turns:** 8
- **Tokens:** ↑69k ↓7.6k | **Cost:** $0.01

  **Output:**

  ```
  ## Second-pass audit: `report/Sections/thiet-ke-bo-sung.tex`
  
  **Findings: 4** — all low-severity editorial/terminology issues; no P1. No new substantive discrepancy found. The F1–F8 omission from the prior audit is fixed: the current text includes “khung ngày.” I did not repeat that finding.
  
  - **P2 — line 64** | “mô hình ngôn ngữ lớn (Large Language Model, LLM)” | Repeats the expansion after LLM is defined earlier in the report, including the abbreviations table and related-work section; capitalization and punctuation also differ from the earlier gloss. | `thiết kế sử dụng mô hình ngôn ngữ lớn (Large Language Model, LLM) tóm tắt` → `thiết kế dùng LLM để tóm tắt` | Confirmed by `report/main.tex` input order, `bang-tu-viet-tat.tex:16`, and `cong-trinh-lien-quan.tex:8`; high confidence.
  
  - **P2 — line 73** | “phù hợp cửa sổ hoạt động” | Uses a variant for opening-hour windows where the report’s established terms are “cửa sổ mở cửa” / “khung mở cửa.” | `cửa sổ hoạt động` → `cửa sổ mở cửa` | Supported by the contract glossary and `phu-luc-mo-hinh-thuat-toan.tex:74`; high confidence.
  
  - **P3 — line 60** | “bộ liệt kê chính xác phục vụ đối chiếu” | “Đối chiếu” elsewhere describes matching or checking data; here the exact enumerator is a baseline for heuristic comparison, for which the report uses “đối chứng.” | `phục vụ đối chiếu trong phạm vi` → `phục vụ đối chứng trong phạm vi` | Supported by `modau.tex:8`, `ket-luan.tex:10`, and `phan1.tex:302`; medium-high confidence.
  
  - **P3 — lines 36, 50, 64–73** | “điểm đánh giá và bài đánh giá” / “rating hay review” | The same concepts switch between Vietnamese and English labels in this section. Keep a consistent pair; for example, retain “điểm đánh giá” and “review,” then use those forms throughout. | `không tạo rating hay review giả` → `không tạo điểm đánh giá hay review giả` | Local usage supports the mapping; this is a consistency preference, not a technical error; medium confidence.
  
  **Substantive author decisions:** None identified in the assigned file. The special concern about “điểm chuyên gia” and nearby expert-scoring paragraphs does not apply here; those passages are in other sections.
  
  The provenance statement and planned-versus-completed distinction are consistent with the inspected `data/PROVENANCE.md` and the section’s opening scope statement. No formulas, use cases, or user/expert scoring claims occur in this file.
  
  **Build status:** Not run; this was a read-only audit, and no `latexmk` was run.
  ```

### ✓ explore: report/Sections/ke-hoach-danh-gia.tex
- **Model:** openai-codex:gpt-6-luna | **Duration:** 7m 12s | **Turns:** 10
- **Tokens:** ↑88k ↓18k | **Cost:** $0.02

  **Output:**

  ```
  ## Kết quả audit độc lập
  
  Đã đọc toàn bộ `report/Sections/ke-hoach-danh-gia.tex` (198 dòng), hợp đồng repo và bốn skill tiếng Việt cùng các tham chiếu liên quan đến register học thuật, bảo toàn nghĩa và thuật ngữ. Đã so sánh với audit trước sau lượt đọc độc lập. **Không sửa file; không chạy `latexmk`.**
  
  ### Phát hiện còn mở
  
  #### Sửa cơ học có căn cứ rõ
  
  1. **P1 — `report/Sections/ke-hoach-danh-gia.tex:85`** | “tiện ích trung bình và thấp nhất $\nu$” | Cách gắn ký hiệu hiện tại khiến $\nu$ có thể chỉ cả tiện ích trung bình; theo phụ lục, $\nu=\min_h V_h$ chỉ là tiện ích thấp nhất. | `tiện ích trung bình và thấp nhất $\nu$` → `tiện ích trung bình của nhóm và tiện ích thấp nhất $\nu$` | Phụ lục cùng báo cáo, dòng 138–140 định nghĩa và tách hai chỉ số; **tin cậy cao**. Đây cũng là phát hiện trước, hiện chưa sửa.
  
  2. **P1 — `report/Sections/ke-hoach-danh-gia.tex:101`** | “Tối ưu: Lịch trình đạt 100% các kiểm tra bắt buộc” | Đạt mọi kiểm tra ràng buộc chứng minh tính khả thi, không chứng minh lịch trình tối ưu theo hàm mục tiêu. Phân loại như hiện tại có thể gán nhãn “Tối ưu” cho nghiệm khả thi nhưng chưa tối ưu. | `Tối ưu` → `Khả thi` nếu chỉ phân loại theo kiểm tra; nếu muốn giữ `Tối ưu`, cần nêu tiêu chí so sánh/ chứng nhận tối ưu | Phụ lục, mục Hàm mục tiêu: nêu riêng các ràng buộc cứng và mục tiêu cần tối ưu; **tin cậy cao**. **Cần tác giả quyết định** tiêu chí phân loại.
  
  3. **P1 — `report/Sections/ke-hoach-danh-gia.tex:194`** | “có chặn trên tổng tiện ích theo trọng số (một rào bảo vệ đặt chặn dạng worst-member lên tổng vị lợi)” | Vừa diễn đạt gượng, vừa mô tả sai cơ chế: công thức cộng thành phần $\lambda_H\nu$ vào tổng tiện ích có trọng số; không đặt “chặn trên” lên tổng đó. “Tổng vị lợi” cũng lệch thuật ngữ “tiện ích” trong cùng câu và trong phần mô hình. | `có chặn trên tổng tiện ích theo trọng số (một rào bảo vệ đặt chặn dạng worst-member lên tổng vị lợi)` → `có thêm thành phần $\lambda_H\nu$ để nâng mức sàn tiện ích của thành viên ít hài lòng nhất` | Phụ lục, dòng 135–141, đặc biệt phần giải thích $\lambda_H\nu$; **tin cậy cao**. Vấn đề đã có trong audit trước và vẫn còn.
  
  4. **P2 — `report/Sections/ke-hoach-danh-gia.tex:193`** | “họ lịch trì hoãn -- lớn hơn thực sự khi … và hao sức di chuyển khác không” | Câu không nói rõ cái gì “lớn hơn”; “hao sức di chuyển” cũng không khớp thuật ngữ mô hình. | `họ lịch trì hoãn -- lớn hơn thực sự khi di chuyển phụ thuộc giờ xuất phát và hao sức di chuyển khác không` → `các lịch trình có trì hoãn tạo thành một lớp nghiệm khả thi lớn hơn khi thời gian di chuyển phụ thuộc giờ xuất phát và mức tiêu hao năng lượng di chuyển khác không` | `paper/main.tex:1126–1130` nêu đúng “strictly larger feasible class” dưới các điều kiện này; phụ lục định nghĩa năng lượng di chuyển; **tin cậy cao**. Phát hiện trước, chưa sửa.
  
  5. **P2 — `report/Sections/ke-hoach-danh-gia.tex:46`** | “nhiều cấu trúc xã hội khác nhau” | “Cấu trúc xã hội” thường chỉ một khái niệm xã hội học rộng hơn các nhóm ví dụ ngay sau đó; ở đây có vẻ muốn nói kiểu/thành phần nhóm. | `nhiều cấu trúc xã hội khác nhau` → `nhiều kiểu nhóm khác nhau` | Ngữ cảnh tại chỗ: gia đình, nhóm bạn, khách đoàn; **tin cậy cao**.
  
  6. **P2 — `report/Sections/ke-hoach-danh-gia.tex:51`** | “nhồi nhét chạy show” | Cụm khẩu ngữ, không hợp register học thuật; ý được giữ ở ví dụ khác trong file bằng cách mô tả lịch trình dày và thời gian tham quan ngắn. | `nhồi nhét chạy show` → `lịch trình nhồi nhét` | Quy ước register học thuật trong skill humanizer; **tin cậy cao**.
  
  7. **P2 — `report/Sections/ke-hoach-danh-gia.tex:43`** | “các hệ thống trước đây thường báo lỗi vô nghiệm” | Đây là khẳng định thực chứng về các hệ thống không nêu tên, nhưng đoạn không kèm nguồn hay giới hạn phạm vi. Không đủ căn cứ để gọi là sai; hiện **chưa xác minh được**. | `các hệ thống trước đây thường báo lỗi vô nghiệm` → `bỏ mệnh đề này nếu không có nguồn; nếu giữ, nêu hệ thống/phạm vi và dẫn chứng` | Không có trích dẫn tại chỗ; **độ tin cậy cao rằng câu chưa được hỗ trợ trong file**, không kết luận khẳng định là sai.
  
  8. **P2 — `report/Sections/ke-hoach-danh-gia.tex:33`** | “mọi khác biệt với E0 … được quy cho lỗi hiểu yêu cầu” | Cách khẳng định bao quát cả khác biệt do biến thiên khi chạy bộ giải, trừ khi thiết kế thực nghiệm ghép cặp và kiểm soát cấu hình/ngẫu nhiên. Bảng nói dùng cùng bộ giải nhưng chưa nêu các kiểm soát này. | `mọi khác biệt … được quy cho lỗi hiểu yêu cầu` → `chênh lệch do instance E2 khác ground truth được quy cho khâu hiểu yêu cầu` | Bảng E0/E2 và mục độ tin cậy tại dòng 83; **tin cậy trung bình**. **Cần tác giả xác nhận** mức kiểm soát giữa các lần chạy trước khi giữ quy kết nhân quả.
  
  #### Cần tác giả quyết định
  
  9. **P2 — `report/Sections/ke-hoach-danh-gia.tex:50`** | “ràng buộc cứng (như … ngân sách cá nhân chênh lệch)” | Phụ lục F5 mô tả ngân sách nhóm là ràng buộc; trần/phân bổ theo thành viên được nêu là phần mở rộng phía sản phẩm. Chưa rõ “ngân sách cá nhân chênh lệch” ở đây có phải ràng buộc đã hiện thực hay chỉ là tình huống thử nghiệm. | Nếu là ràng buộc của nhánh đánh giá, ghi rõ tiêu chí và phạm vi; nếu không, bỏ nó khỏi ví dụ ràng buộc cứng | Phụ lục, F5, đoạn mở đầu phần hàm mục tiêu; **tin cậy trung bình** — cần xác nhận phạm vi sản phẩm.
  
  ### Kiểm tra riêng về “điểm chuyên gia”
  
  Cách phân biệt **điểm chuyên gia** với cảm nhận do người dùng tự báo cáo nhìn chung rõ: dòng 14 gọi khảo sát người dùng là tùy chọn và đối chiếu riêng với điểm chuyên gia; dòng 89 nói chuyên gia tự xác định thành viên ít được đáp ứng từ hồ sơ và lịch trình, không sao chép $V_h$; dòng 134 cũng không gán điểm AI cho lịch trình thủ công không có phần giải thích. Vì vậy **không đề xuất đổi thước đo chuyên gia thành thước đo người dùng**. Cụm “khả năng thuyết phục người dùng” ở dòng 134 có thể được hiểu là tiêu chí chuyên gia đánh giá chất lượng lời giải thích; không đủ bằng chứng để coi là đánh tráo cảm nhận người dùng.
  
  ### Trạng thái các điểm audit trước
  
  RQ1–RQ6 và phần liệt kê F1–F9 hiện nhất quán hơn trong file; khẳng định “đã thiết kế” 30 testcase cũng đã đổi thành “dự kiến thiết kế”. Không lặp lại các điểm đó. Những vấn đề về $\nu$, câu dòng 193 và mô tả hàm công bằng dòng 194 vẫn còn.
  
  Không kiểm chứng được nguồn web bên ngoài trong lượt audit này; các kết luận kỹ thuật nêu trên dựa trên công thức và tài liệu nguồn nội bộ đã đọc. **Trạng thái LaTeX build: chưa xác định** — không chạy build theo giới hạn read-only và yêu cầu không chạy `latexmk`.
  ```

### ✓ explore: report/Sections/ket-luan.tex
- **Model:** openai-codex:gpt-6-luna | **Duration:** 4m 29s | **Turns:** 7
- **Tokens:** ↑77k ↓12k | **Cost:** $0.02

  **Output:**

  ```
  Đã đọc toàn bộ `report/Sections/ket-luan.tex`, hợp đồng dự án và bốn skill tiếng Việt cùng các tài liệu tham chiếu về register học thuật, bảo toàn ý và translationese. Không sửa file, không chạy `latexmk`.
  
  ## Phát hiện cơ học
  
  1. **P1 — `report/Sections/ket-luan.tex:20`**  
     | `cỡ $n\leq 10$ địa điểm do không gian liệt kê tăng siêu giai thừa`  
     | Câu vừa bỏ giới hạn ngày `D\leq2`, vừa dùng “siêu giai thừa” trong khi nguồn nói số đếm tăng theo giai thừa.  
     | **Đề xuất:** `chỉ khả thi trong phạm vi $|O|\leq10$ địa điểm, $D\leq2$ ngày; không gian liệt kê tăng theo giai thừa theo số địa điểm`  
     | **Bằng chứng:** `phu-luc-mo-hinh-thuat-toan.tex:227,236`; `SPEC_CORE.md` §6. **Tin cậy cao.** Hai điểm này cũng còn trong audit trước, chưa được sửa ở trạng thái hiện tại.
  
  2. **P1 — `report/Sections/ket-luan.tex:21`**  
     | `không bao giờ công nhận nhầm một phương án vô nghiệm`  
     | Phát biểu rộng và mơ hồ hơn bảo đảm trong phụ lục: phép kiểm tra bảo thủ có thể loại nhầm lịch khả thi, nhưng không chấp nhận lịch **vi phạm F7** là khả thi. Gloss số nhiều cũng lệch dạng đã định nghĩa ở phụ lục.  
     | **Đề xuất:** `có thể loại nhầm lịch khả thi nếu trì hoãn, nhưng không chấp nhận lịch vi phạm F7 là khả thi`; dùng gloss `(canonical schedule)`.  
     | **Bằng chứng:** `phu-luc-mo-hinh-thuat-toan.tex:168,179,227`; cùng giới hạn trong `paper/main.tex:606–608`. **Tin cậy cao.** Gloss lệch đã được audit trước ghi nhận và vẫn còn.
  
  3. **P1 — `report/Sections/ket-luan.tex:11`**  
     | `chứng nhận dựa trên bằng chứng đầy đủ do bộ giải xuất`  
     | “Bằng chứng đầy đủ” có thể khiến người đọc hiểu bộ giải xuất một chứng minh hoàn chỉnh; nguồn mô tả một **completeness marker** gắn với provenance của bộ giải, không phải checker tự xác minh phép tính.  
     | **Đề xuất:** `với tuyên bố vô nghiệm, bộ kiểm tra dựa vào cờ hoàn tất do bộ giải xuất (completeness marker)`  
     | **Bằng chứng:** `paper/main.tex` mục “Independent checker”; `SPEC_CORE.md` §6 nêu marker là điều kiện cho trạng thái `infeasible`. **Tin cậy cao.**
  
  4. **P3 — `report/Sections/ket-luan.tex:37`**  
     | `chuỗi ràng buộc phụ thuộc kiểu thị thực (visa chains)`  
     | Gloss ngắn hơn thuật ngữ đã dùng ở phần định nghĩa mở rộng, gây lệch thuật ngữ giữa các phần.  
     | **Đề xuất:** `chuỗi ràng buộc kiểu thị thực (visa-processing chains)`  
     | **Bằng chứng:** `phu-luc-mo-hinh-thuat-toan.tex:152`. **Tin cậy cao.** Phát hiện này cũng còn từ audit trước.
  
  ## Quyết định nội dung cần tác giả chốt
  
  - **P2 — `report/Sections/ket-luan.tex:32`** *(hiện nằm trong khối comment, không được đưa vào bản biên dịch ở trạng thái tôi đọc lần cuối).*  
    | `đối chiếu cảm nhận với điểm chuyên gia để trả lời RQ6`  
    | Cần quyết định liệu điểm chuyên gia có chủ ý được dùng làm đối chiếu cho trải nghiệm người dùng hay chỉ là một thước đo riêng. Kế hoạch đánh giá nói cảm nhận người dùng được báo cáo độc lập với điểm chuyên gia; không nên khiến hai nguồn bị hiểu là cùng đo một khái niệm.  
    | **Nếu báo cáo riêng:** `nếu triển khai khảo sát người dùng, báo cáo cảm nhận của họ riêng để trả lời RQ6`. **Nếu vẫn đối chiếu:** cần nói rõ đây chỉ là đối chiếu tham khảo, không thay thế điểm chuyên gia hay cảm nhận tự báo cáo.  
    | **Bằng chứng:** `ke-hoach-danh-gia.tex:14,136–138`; `phan2.tex:773` nói điểm chuyên gia không thay thế cảm nhận người dùng. **Tin cậy cao về điểm chưa nhất quán; lựa chọn nội dung thuộc tác giả.**
  
  Các phát hiện trước về `đoạn giải` và câu ở dòng 33 không còn trong nội dung hiện đọc được. **Trạng thái build:** chưa xác minh; theo yêu cầu, không chạy `latexmk`.
  ```

### ✓ explore: report/Sections/phu-luc-mo-hinh-thuat-toan.tex
- **Model:** openai-codex:gpt-6-luna | **Duration:** 2m 12s | **Turns:** 7
- **Tokens:** ↑80k ↓8.2k | **Cost:** $0.01

  **Output:**

  ```
  Independent second-pass audit: **3 additional findings**. I read the full 262-line file, the repo contract, all four installed Vietnamese skills, and their relevant academic-register/translation references. The file has no uncommitted diff; the prior audit’s five findings remain present at lines 143, 165, 229, 133, and 256, so I’m not repeating them below.
  
  1. **P1 — `report/Sections/phu-luc-mo-hinh-thuat-toan.tex:102–106`** | “`a_{b_d} \leq A_d + B_d`” | The timing constraints never require arrival at the final base to follow the last stop’s departure plus travel time. The text says the return leg is included, but as written the day-horizon check alone can accept a route that cannot reach its base in time. | Add the missing constraint, e.g. `a_{b_d} \geq \mathrm{dep}_{k_d} + t_{i_{k_d}b_d}^{m}(\mathrm{dep}_{k_d})`, and define the zero-POI case. | **High confidence**, from the displayed constraints and surrounding description.
  
  2. **P2 — `...tex:165`** | “`quy dẫn ... đặt ngân sách ngày B=2n-3`” | The proof sketch omits the construction details needed to derive that budget and the claimed equivalence: the endpoint bases represent \(s,t\), there are \(n-2\) POIs, and each has unit visit duration and prize. These details appear in `paper/main.tex:716–724`, but not in this proof. | State those construction assumptions alongside the budget and equivalence. | **High confidence**, cross-checked against the paper’s full reduction.
  
  3. **P2 — `...tex:62`** | “`tốc độ di chuyển được cho là suy biến theo buổi`” | “Suy biến” suggests degeneration, not a speed that varies by time of day; the same file later describes it as “biến thiên theo buổi.” | “`tốc độ di chuyển được giả định thay đổi theo buổi`” | **High confidence**, based on immediate context and the file’s own terminology.
  
  **Substantive author decision:** none identified in this file about expert scores; it explicitly distinguishes internal utility from expert Likert scores.  
  **Build:** not run, as requested.
  ```

### ✓ explore: report/Sections/phu-luc-testcase.tex (rendered con
- **Model:** openai-codex:gpt-6-luna | **Duration:** 39s | **Turns:** 4
- **Tokens:** ↑19k ↓2.0k | **Cost:** $0.0040

  **Output:**

  ```
  **Kết quả: 0/10 phát hiện có thể áp dụng vào nội dung đang render.**
  
  - `report/Sections/phu-luc-testcase.tex` có 36 dòng; mọi dòng không trống đều bắt đầu bằng `%`. Dù được `\input` tại `report/main.tex:101`, hiện file không tạo nội dung trong PDF.
  - Vì phạm vi là nội dung đang render, không đưa lại phát hiện cũ về “ma trận thời gian” ở dòng 5: câu đó đang bị comment. Các đoạn về chuyên gia và chấm điểm cũng đều không render; không có đề xuất nào làm thay đổi đối tượng đo.
  - Không có quyết định nội dung cần tác giả xử lý. Không chạy `latexmk`; trạng thái build hiện tại **chưa được xác minh**.
  ```

## Total
- **Cost:** $0.16
- **Duration:** 12m 4s