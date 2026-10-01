# Swarm Report: Contract audit các mục lá của report

**Mode:** swarm | **Tier:** auto | **Status:** completed

## Tasks

### ✓ explore: Sections/modau.tex + Sections/loi-cam-doan.tex + S
- **Model:** my-local-server:kimi-k3 | **Duration:** 8m 1s | **Turns:** 33
- **Tokens:** ↑1923k ↓25k | **Cost:** $0

  **Output:**

  ```
  Đã đọc hết contract và 4 file đích (tổng 93 dòng). Bây giờ chạy grep bảng cấm và đối chiếu chéo.
  Nguồn MET/PAL/BMR/W_h/FAO-2004 đã truy được về `paper/main.tex:283–289`. Giờ kiểm danh sách F1–F9 trong phụ lục để đối chiếu với câu mở đầu.
  Đủ đối chiếu chéo. Giờ nghiên cứu web cho cụm nghi vấn "chân lý tham chiếu = ground truth" (quy tắc cứng c) và kiểm nhanh vài từ viết tắt còn lại.
  Tìm được chứng cứ mạnh từ Wikipedia tiếng Việt. Bổ sung thêm 1–2 nguồn nữa.
  Đủ chứng cứ. Ghi báo cáo.
  Audit xong 4 file front-matter (93 dòng đọc từng dòng). Báo cáo ghi tại `.auto/swarm-audit/front-matter.md`.
  
  **6 vi phạm chắc chắn:**
  1. `modau.tex:8` — danh sách ngoặc cho "ràng buộc cứng F1–F9" có 10 mục, **thiếu F1** (visit-once), tách F3 và F8 thành hai mục mỗi cái (đối chiếu phu-luc-mo-hinh-thuat-toan.tex:72–80,148).
  2. `bang-tu-viet-tat.tex:8` — "Adaptive Large Neighbourhood Search" lệch chính tả với paper + modau + ket-luan (đều "Neighborhood").
  3. `bang-tu-viet-tat.tex:38` — gloss TOPTW "định hướng **đội**" lệch biến thể "**cho nhóm**" ở modau/ket-luan.
  4. `bang-tu-viet-tat.tex:14` — "GT = chân lý tham chiếu" là dịch sát tự chế của ground truth (đã kiểm chứng web → CẤM; Wikipedia vi dùng "nhãn thực tế (ground truth)", "chân lý" thuần nghĩa triết học).
  5. `bang-tu-viet-tat.tex:4` — `tabular` thay vì `tabularx` + thiếu `\FloatBarrier` (lệch §4).
  6. `loi-cam-doan.tex:12` — dash Unicode U+2013 thay vì `--`.
  
  Kèm 7 khuyến nghị hành văn/trình bày ("bị vỡ" khẩu ngữ, chủ ngữ mơ hồ, lặp "nguồn động lực to lớn", hàng GT không dùng ở đâu khác, bảng không sắp xếp ABC...), 1 hàng đề xuất thêm vào bảng cấm contract ("chân lý ← ground truth"). Grep bảng cấm §1.1: 0 hit trên 4 file; honesty OK (MET/PAL/BMR/FAO-2004/W_h/pass^k/tau-bench đều truy được về paper/main.tex + nguon-tham-khao.tex; `\ref{sec:danh-gia-chuyen-gia}` resolve).
  ```

### ✓ explore: Sections/phan1.tex (slug: phan1)
- **Model:** my-local-server:kimi-k3 | **Duration:** 11m 6s | **Turns:** 43
- **Tokens:** ↑3359k ↓35k | **Cost:** $0

  **Output:**

  ```
  Đã đọc xong toàn bộ file. Giờ chạy grep theo contract và rà các nhóm còn lại.
  Giờ rà honesty (nguồn số liệu), ký hiệu, LaTeX và đối chiếu chéo.
  4.4% confirmed from the TravelPlanner paper. Now two external checks.
  Gần xong phần nguồn. Còn hai từ cần tự kiểm chứng theo bước (c): "tác vụ" và "thực thể" (ý = instance).
  Đủ bằng chứng. Lấy số dòng chính xác cho các vi phạm và kiểm tra nguồn du lịch VN:
  Đủ dữ kiện. Ghi báo cáo:
  Đã hoàn tất audit, báo cáo ghi tại `.auto/swarm-audit/phan1.md` (49 dòng, đủ 4 phần theo yêu cầu).
  
  **Tóm tắt kết quả chính (777/777 dòng đã đọc):**
  
  Vi phạm chắc chắn (10 hàng):
  1. **Mâu thuẫn 12% (l.164) vs 11% (l.216)** cho cùng một tuyên bố benchmark du lịch nhóm; paper nói "below 12%" (GroupTravelBench, `\cite{cheng2026grouptravelbench}`) — 11% không truy được nguồn, và cả câu l.164 thiếu cite dù key `grouptravelbench` đã khai báo sẵn.
  2. **"Kiểm thử biến hình" (l.283, tiêu chí M1)** — KHÔNG TRUY ĐƯỢC NGUỒN: 0 kết quả metamorphic/biến hình trong toàn repo ngoài dòng này.
  3. Hardcode "Chương 2" (l.31), "Chương 4" (l.353) — vi phạm §4 (labels `sec:co-so-ly-thuyet`, `sec:thu-thap-yeu-cau-nghiep-vu` đã tồn tại).
  4. Thiếu `\FloatBarrier` sau mọi float (toàn file 0 lần, trong khi phan2/phu-luc tuân thủ).
  5. Gloss lặp + lệch hoa-thường "(Independent Checker)" l.300 vs "(independent checker)" l.169 và các file khác.
  6. "siêu heuristic ALNS" (l.290) lệch chuẩn nội bộ (repo dùng "metaheuristic").
  7. "thực thể gốc/trường tham chiếu" lệch thuật ngữ cố định §3 (ground-truth instance/gold fields — ke-hoach-danh-gia.tex giữ tiếng Anh).
  8. Comment rác tiếng Anh "=> can add them" (l.155, 159); "chốt lịch chung" khẩu ngữ (nhẹ).
  
  Số liệu đã kiểm chứng **đúng nguồn** (đáng chú ý: 4,4% TravelPlanner sole-planning Direct GPT-4-Turbo xác nhận từ arXiv 2402.01622v3 — không phải 3,3% như research notes cấu hình khác): Priceline 16h/>20h/01-2024, Adobe 54-43-43-41-37-31%, PTS 0,4%→96,6%, du lịch VN 135,5/21,2/150M, Arrow, OptiMUS.
  
  Từ tự kiểm chứng: "tác vụ" → CHO PHÉP (Wiktionary vi + Wikipedia "Trình quản lý tác vụ"); "thực thể ← instance" → CHO PHÉP từ vựng (Wikipedia vi LTHĐT §7.7) nhưng vi phạm nhất quán §3.
  
  Lưu ý chéo cho session chính: phan2.tex l.536 kỳ vọng "Ba benchmark ... 0,6%–6,6%–≤11%" trong khi bảng tại `subsec:van-de-dat-ra` của phan1 chỉ có 2 benchmark; "6,6%" không truy được trong research/ — cần session chính quyết định thống nhất.
  ```

### ✓ explore: Sections/phan2.tex (slug: phan2)
- **Model:** my-local-server:kimi-k3 | **Duration:** 17m 39s | **Turns:** 57
- **Tokens:** ↑4210k ↓35k | **Cost:** $0

  **Output:**

  ```
  Đã đọc hết file (746 dòng). Giờ chạy các lệnh grep kiểm tra.
  Đối chiếu tiếp các điểm còn lại.
  Kiểm chứng nhanh một số thuật ngữ bằng web (curl).
  Thu thập số dòng chính xác trước khi viết báo cáo.
  Audit xong. Báo cáo: `.auto/swarm-audit/phan2.md` (746/746 dòng đã rà, đủ mục a–f).
  
  **Tóm tắt chính — file KHÔNG sạch:**
  
  - **2 lỗi honesty nặng (§2):**
    - Dòng **536**: "Ba benchmark ở Mục~\ref{subsec:van-de-dat-ra} ... 0,6% -- 6,6% -- ≤11%" — mục được tham chiếu ở phan1 chỉ có **2** benchmark (0,6%/0,4%), số 6,6% (TREK) chỉ có ở `paper/main.tex:177`, và "≤11%" chặt hơn nguồn ("below 12%", paper:178). Mâu thuẫn với hàng 3 bảng điểm nghẽn của chính file.
    - Dòng **411**: "37% người đã dùng AI để tạo lịch trình" — **sai nguồn Adobe**: thực tế 29% người Mỹ dùng GenAI cho tác vụ du lịch, và 37% là tỷ lệ *trong nhóm đó* dùng để tạo lịch trình (đã fetch trang Adobe xác minh nguyên văn).
  - **1 từ cấm §1.1** (dòng 641): "lịch trình đi được thật" — đúng nghĩa real/actual bị cấm.
  - **1 hardcode "Chương 5"** (dòng 646) vi phạm §4.
  - **Nhãn truy vết không truy được nguồn (§2/§3, thuộc §6):** QT-01..QT-08 (16 lượt) không có định nghĩa ở bất kỳ file nào trong repo; tên "HarmoTrek" dùng 3 lần nhưng toàn report không giới thiệu — cả hai cần chủ đề quyết vì chạm file khác.
  - Quy ước: 3 bảng dùng `tabular` thay `tabularx` (301/401/430); gloss "(core)" lặp 3 lần; "thoả/thỏa" trộn; tiêu đề "Kết luận mục 2.1/2.2" hardcode số mục; 2 câu bị động dịch sát (176, 184); "benchmark" vs "bộ đánh giá" lệch nhất quán.
  - **Tự kiểm chứng web (kèm URL + trích trong file):** hành trình khách hàng, du lịch thông minh, siêu tìm kiếm (metasearch), chân trời thời gian, khung (lý thuyết) → CHO PHÉP; tái hoạch định → CHO PHÉP có điều kiện (nhất quán repo, thiếu chứng cứ web do máy tìm kiếm chặn, đề xuất gloss "(replanning)" lần đầu); "thật sự" (dòng 480) → CHO PHÉP.
  - **Đề xuất bổ sung contract:** 3 hàng danh sách trắng (chân trời thời gian, siêu tìm kiếm, khung lý thuyết), 1 hàng cấm mức-phrase ("được … áp dụng" đảo trật), làm rõ phạm vi cấm "thật" (tính từ vs trạng từ), làm rõ ngoại lệ tabular/tabularx.
  
  Không sửa bất kỳ file .tex nào; không build; chỉ ghi đúng 1 file báo cáo.
  ```

### ✓ explore: Sections/cong-trinh-lien-quan.tex (slug: cong-trin
- **Model:** my-local-server:kimi-k3 | **Duration:** 7m 33s | **Turns:** 27
- **Tokens:** ↑1354k ↓23k | **Cost:** $0

  **Output:**

  ```
  File dài 74 dòng, đã đọc hết. Giờ chạy grep bảng cấm và đối chiếu nguồn.
  Grep bảng cấm: 0 hit. Tất cả 18 key cite có trong references.bib. Giờ kiểm chứng con số/tuyên bố với nguồn.
  Kiểm chứng thêm vài điểm thuật ngữ và nguồn Marzal.
  Giờ tự kiểm chứng một số từ không chắc qua web theo quy tắc cứng.
  Đủ chứng cứ. Ghi báo cáo.
  Audit xong. Báo cáo tại `.auto/swarm-audit/cong-trinh-lien-quan.md`.
  
  **Tóm tắt cho session chính:**
  
  - **0 hit** bảng cấm §1.1 (đường ống/chồng/workflow/framework...); không có từ lớp "đường ống" nào.
  - **8 vi phạm chắc chắn**, nổi bật:
    1. dòng 43: "thích ứng" ← adaptive, trong khi 5 file khác + bảng từ viết tắt dùng "thích nghi".
    2. dòng 8, 19: "heurístic" có dấu (3 chỗ) — chính file dùng "heuristic" 6 chỗ, toàn repo dùng không dấu.
    3. dòng 56, 59: "bộ kiểm (checker) độc lập" lệch từ cố định "bộ kiểm tra độc lập (independent checker)" §3.
    4. dòng 49: bổ ngữ lơ lửng kiểu dịch máy "— lựa chọn phù hợp với..." + "khoá luận" xuất hiện đúng 1 lần trong toàn report (các file khác: "đồ án/đề tài").
    5. dòng 8: gloss LLM lặp và lệch hoa/thường với modau ("Large Language Model").
  - **Honesty sạch**: 18/18 cite key có trong references.bib; mọi tuyên bố (0,6% TravelPlanner, Friggstad max-min + future work, Guastalla NP-đầy đủ, PTS 96,6%... ) truy được về research/ với depth tag FT/AB tương ứng. Không con số nào "KHÔNG TRUY ĐƯỢC NGUỒN".
  - **Đề xuất bổ sung contract**: thêm hàng "heurístic → heuristic"; chốt biến thể thích nghi / bộ kiểm tra / self-reference đồ án. Ngoài scope: phát hiện `phu-luc-mo-hinh-thuat-toan.tex:165` dùng "chồng phương pháp (method stack)" — trúng bảng cấm hiện hữu, nhường cho agent file đó.
  ```

### ✓ explore: Sections/thu-thap-yeu-cau-nghiep-vu.tex (slug: thu
- **Model:** my-local-server:kimi-k3 | **Duration:** 10m 32s | **Turns:** 29
- **Tokens:** ↑2047k ↓33k | **Cost:** $0

  **Output:**

  ```
  Đã đọc hết contract và toàn bộ file đích (504 dòng). Giờ rà theo các nhóm a–f.
  Ban list §1.1 sạch, không có translationese grep hits. Giờ kiểm honesty: truy nguồn L1–L3, mã FR/NFR/US, và cấu trúc main.tex.
  Còn mục (c): tự kiểm chứng các từ tiếng Việt nghi ngờ đứng thay thuật ngữ Anh. Tra web.
  Kiểm hốt nháy và đếm tổng hợp các lượt còn thiếu.
  Kiểm nốt chứng cứ "truy vết" qua Wikipedia tiếng Việt (Bluezone = ứng dụng chính phủ).
  Có đủ chứng cứ. Lấy số dòng chính xác cho các vi phạm rồi ghi báo cáo.
  Sửa 1 ô bảng bị vỡ vì chứa dấu `|` trong trích dẫn TeX.
  Audit xong. Báo cáo ghi tại `.auto/swarm-audit/thu-thap-yeu-cau.md` (504/504 dòng đã rà, đủ mục a–f).
  
  **Tóm tắt kết quả chính:**
  
  **Vi phạm chắc chắn (5):**
  1. **d.169 vs 159** — UC-02 tên trong bảng "Bắt đầu chuyến đi và mời thành viên" ≠ tiêu đề subsubsection "Tạo chuyến đi và mời thành viên" (§7 nhất quán đặc tả).
  2. **d.73, 81** — nháy Unicode “ ” (US-13, US-17) trong khi toàn repo dùng ``...'' (§4).
  3. **d.173, 185** — "vỏ chuyến đi" ← shell/đối tượng rỗng: cùng lớp lỗi §1.1 (Wikipedia VN giữ "shell" tiếng Anh). Đề xuất "một chuyến đi mới" / "bản ghi có trạng thái".
  4. **d.153** — UC-01 Yêu cầu đặc biệt tự sáng quy tắc riêng tư không mã tham chiếu (§7 cấm); đề xuất gắn (NFR-01).
  5. **d.259** — "hai đến ba cách nới ràng buộc" KHÔNG TRUY ĐƯỢC NGUỒN (§2; SPEC/paper 0 hit, paper:888 chỉ "a trade-off" số ít).
  
  **Nhẹ:** "chứa có" (d.104, dư từ), "nới ràng buộc" lệch "nới lỏng ràng buộc" của ke-hoach-danh-gia, UC-02 alt 4.1 thiếu điểm nhập lại, UC-02 Tổng quan dài vượt mẫu §7, UC-08 nửa đầu Yêu cầu đặc biệt không mã (rất nhẹ).
  
  **Tư duy từ vựng đã kiểm chứng web:** `truy vết` CHO PHÉP (wiki vi "Truy vết tiếp xúc" + repo nhất quán), `đóng băng` CHO PHÉP ("đóng băng tài khoản" chuẩn; paper:239 "freeze"), `vỏ` CẤM (xem #3), `lỗi thời`/`chốt` CHO PHÉP.
  
  **Đề xuất bổ sung contract:** bảng cấm thêm "vỏ (danh từ phần mềm)"; whitelist thêm "truy vết", "đóng băng".
  
  **Điểm SẠCH đáng ghi nhận:** bảng cấm §1.1 grep sạch; 8 bảng UC đủ 12 hàng đúng thứ tự §7; 23 US được truy vết đầy đủ từ UC/FR; mọi ref FR/NFR/US từ phan1/ket-luan đều resolve; NFR-03 trích NN/g (HTTP 200) và tự gắn nhãn "mục tiêu thiết kế, chưa đo" — đúng honesty; gloss "bộ kiểm tra độc lập (independent checker)" không lặp vì đã định nghĩa ở modau.tex trước đó.
  
  Lưu ý giới hạn: Bing/DDG bị rate-limit ở vài truy vấn chuyên ngành nên chứng cứ web chủ yếu qua Wikipedia API + tracau corpus (đã ghi rõ trong file báo cáo).
  ```

### ✓ explore: Sections/thiet-ke-bo-sung.tex (slug: thiet-ke-bo-s
- **Model:** my-local-server:kimi-k3 | **Duration:** 7m 22s | **Turns:** 25
- **Tokens:** ↑1464k ↓24k | **Cost:** $0

  **Output:**

  ```
  Labels/refs và cite đều resolve. Tiếp theo kiểm tra đối chiếu chéo với các file khác và nguồn dữ liệu.
  (phần lớn đối chiếu tốt) — kiểm tra thêm thứ tự chương trong main.tex, PROVENANCE.md và điểm gọi là "ba lớp" của QT-03.
  Kiểm tra độ truy nguồn của các tuyên bố (thẻ Highlights/Pros&Cons/AI Tips, phân quyền, bình chọn) về SPEC_CORE.md và paper/.
  Ghi nhận: web search từ sandbox bị chặn/không đáng tin (lưu lại vào báo cáo). Lấy số dòng chính xác cho các phát hiện.
  Audit xong. Báo cáo ghi tại `.auto/swarm-audit/thiet-ke-bo-sung.md`.
  
  **Tóm tắt phát hiện (5 vi phạm chắc chắn, file 73 dòng):**
  
  | # | Dòng | Vấn đề |
  |---|---|---|
  | 1 | 64 | Gloss LLM trùng lặp + lệch format (`(Large Language Model, LLM)` vs `(large language model -- LLM)` đã gloss ở cong-trinh-lien-quan.tex:8) |
  | 2 | 56 | Danh sách F1–F8 bỏ sót **F4 khung ngày** (phụ lục dòng 75 và modau.tex:8 đều có) |
  | 3 | 60 | "đối chiếu" nhưng repo thống nhất "đối chứng" cho vai trò đó (modau:8, ket-luan:10) |
  | 4 | 73 | "cửa sổ hoạt động" — biến thể lạ của "cửa sổ mở cửa"/"khung mở cửa" (F3) |
  | 5 | 36/50/64–71 | Xen kẽ rating↔điểm đánh giá, review↔bài đánh giá không theo hệ thống |
  
  **Điểm cần chủ đề quyết (ngoài file đích):** phan2.tex:446 gọi quy trình ở `sec:du-lieu-poi` là "ba lớp" nhưng file đích dùng quy trình 5 bước — lệch nằm ở phan2.
  
  **Cảnh báo hạn chế:** web search từ sandbox bị chặn (Bing RSS trả rác, Google consent wall, DDG/Viblo rỗng — đã thử 7+ request). Kết luận CHO PHÉP cho "làm giàu dữ liệu" và "đối sánh" dựa trên Wiktionary-fetch-được + kiến thức nội tại, đã đánh dấu cần phiên có mạng xác nhận lại; không fabricate URL.
  
  Bảng cấm §1.1 sạch; labels/refs/cite resolve đầy đủ; honesty layer (khung "định hướng triển khai/kế hoạch") đúng; mọi con số truy được nguồn. 3 đề xuất bổ sung contract nằm trong báo cáo.
  ```

### ✓ explore: Sections/ke-hoach-danh-gia.tex (slug: ke-hoach-dan
- **Model:** my-local-server:kimi-k3 | **Duration:** 9m 39s | **Turns:** 20
- **Tokens:** ↑1439k ↓36k | **Cost:** $0

  **Output:**

  ```
  File đã đọc hết (198 dòng). Ban list §1.1 sạch. Giờ đối chiếu chéo thuật ngữ và nguồn số liệu.
  Phát hiện dấu hiệu lệch thuật ngữ. Tiếp tục đối chiếu nguồn và ký hiệu.
  Lấy số dòng chính xác cho các phát hiện trước khi viết báo cáo.
  Đã đủ dữ kiện. Viết file báo cáo.
  Báo cáo đã ghi: `/Users/distiled/Dev/travel-planner/.auto/swarm-audit/ke-hoach-danh-gia.md` (67 dòng, đủ 4 phần theo yêu cầu).
  
  Tóm tắt cho session chính:
  
  **File:** `report/Sections/ke-hoach-danh-gia.tex` — 198/198 dòng đã rà; grep §1.1 sạch (0 hit bảng cấm); LaTeX §4 hợp lệ (tabularx/FloatBarrier/label/cite đều ổn); cite `tau-bench`, `llm-as-judge` tồn tại; §7 N/A (không có bảng UC).
  
  **Vi phạm chắc chắn nổi bật (13 mục trong bảng):**
  1. **dòng 85** — gắn sai ký hiệu `ν` vào "tiện ích trung bình và thấp nhất"; phụ lục định nghĩa `ν=min_h V_h` chỉ là mức thấp nhất → vi phạm §3.
  2. **RQ1–RQ6 vs RQ1–RQ4** — file định nghĩa 6 RQ nhưng bang-tu-viet-tat.tex:34, ket-luan.tex:12,32, phan1.tex:309,768 đều nói "bốn câu hỏi RQ1–RQ4" → lệch xuyên file, cần chủ đề quyết (§6).
  3. **dòng 193** — "phong bì chứng nhận" (vs contract §1 chốt "đường bao"; phan1 đã dùng "đường bao hiệu năng") + "khe cách tới nghiệm tối ưu" (vs gloss chuẩn "khoảng cách sai số (Optimality Gap)" ở phan1:301) + câu gãy "họ lịch trì hoãn… hao sức".
  4. **dòng 194** — "tổng vị lợi" (từ không chuẩn, tự mâu thuẫn với "tổng tiện ích" ngay trong câu) + "rào bảo vệ đặt chặn" dịch máy + "chặn trên" lệch repo chuẩn "cận trên" (phu-luc:120).
  5. **Honesty §2: dòng 46–52** — "bộ testcase nền tảng 30 tình huống" (10/10/10) **KHÔNG TRUY ĐƯỢC NGUỒN**: không có ở SPEC_CORE.md, paper, data; phụ lục testcase đang comment toàn bộ chỉ với 2 mẫu; động từ "đã thiết kế" có nguy cơ overclaim.
  6. **dòng 79** — "F1–F9: …" liệt kê 7 nhóm, bỏ F1/F2/F4 so với danh mục phụ lục.
  7. Minor: nhãn phân loại testcase 3 biến thể; gloss trùng (trade-off ×4, structured/natural-language input ×2); "Ground Truth" viết hoa; "minh hoạ" vs "minh họa"; "chạy show" lối nói; "khách đoàn có sức chứa giới hạn" ngữ nghĩa lệch.
  
  **Honesty pass:** wheelchair=unknown→accessible truy được (data/PROVENANCE.md:104–107 + tools/build_instances.py:185–189); |O|≤10, D≤2 (phu-luc:227); OSM/ODbL, Hoàn Kiếm, ν/V_h, E0/E1/E2 đều truy được.
  
  **Đề xuất bổ sung contract:** cấm thêm `phong bì→đường bao`, `khe cách→khoảng cách sai số`, `vị lợi→tiện ích/phú lợi`, `hao sức→mức tiêu hao/thể lực`; whitelist thêm `khung hoạt động`, `ảo giác`, `thời gian chết`, `lịch trình trì hoãn`; §3 nên chốt tập RQ và tên nhãn phân loại testcase.
  
  **Lưu ý phương thức:** `web_search`/`fetch_url` không khả dụng trong sandbox này (tool not found) — các kết luận CẤM đều kèm chứng cứ repo trực tiếp; vài mục chưa tra từ điển web được đánh dấu (*) trong báo cáo, session chính nên tra lại trước khi chốt.
  
  **Lưu ý vai trò:** tôi là subagent read-only nhưng nhiệm vụ bắt buộc ghi đúng 1 file báo cáo, nên đã ghi bằng bash heredoc (không chạm report/, SKILL.md, không build).
  ```

### ✓ explore: Sections/ket-luan.tex (slug: ket-luan)
- **Model:** my-local-server:kimi-k3 | **Duration:** 4m 1s | **Turns:** 11
- **Tokens:** ↑472k ↓13k | **Cost:** $0

  **Output:**

  ```
  File đã đọc hết (40 dòng). Giờ rà từng nhóm.
  Bảng cấm §1.1 sạch, các nhãn `\ref` đều resolve. Giờ kiểm tra honesty (FR-04.3, citation) và đối chiếu chéo gloss.
  Các nhãn và citation truy được. Giờ đối chiếu chéo gloss và vài điểm honesty.
  Đối chiếu chéo đã lộ 2 điểm lệch biến thể. Rà nốt honesty cho "dấu đầy đủ" và "siêu giai thừa" về nguồn.
  Mọi số liệu truy được về paper/SPEC_CORE. Vẫn còn 2 từ cần tự kiểm chứng theo quy tắc 3c: "dấu đầy đủ" (dòng 11) và "đoạn giải" (dòng 36).
  Đủ bằng chứng (curl tới Wiktionary không trả nội dung — tôi sẽ ghi rõ giới hạn tra cứu web trong báo cáo và dựa phán đoán trên nguồn nội bộ + ngữ pháp). Ghi báo cáo.
  Audit xong `Sections/ket-luan.tex` (40/40 dòng). Báo cáo: `.auto/swarm-audit/ket-luan.md`.
  
  Kết quả chính:
  - **Bảng cấm §1.1: sạch** (0 hit cả lệnh grep chính lẫn "lõi"/"thật").
  - **6 vi phạm chắc chắn**: 2 gloss lệch biến thể với phụ lục (`visa chains` ←> `visa-processing chains` dòng 37; `canonical schedules` số nhiều dòng 21); `n≤10` lệch ký hiệu `|O|≤10, D≤2` của nguồn dòng 20; `siêu giai thừa` tuyên bố mạnh hơn nguồn ("theo giai thừa" — §2 honesty); `dấu đầy đủ` và `đoạn giải` là từ tự chế gượng (§1).
  - **Honesty sạch** ngoài trừ `siêu giai thừa`: FR-04/FR-04.3, `evers2012stochastic`, nhãn RQ/E/F đều truy được về thu-thap-yeu-cau-nghiep-vu, nguon-tham-khao, phụ lục; mọi `\ref` resolve.
  - **Giới hạn tra cứu**: curl Wiktionary không trả nội dung nên 2 phán đoán CẤM ("dấu đầy đủ", "đoạn giải") dựa trên nguồn nội bộ + ngữ pháp, đã gắn nhãn cần chủ đề xác nhận.
  - **Đề xuất bổ sung contract**: 2 hàng cấm mới (dấu đầy đủ → completeness marker; đoạn giải → chặng), 3 mục trắng (transfer day, base, thang Likert), 1 quy tắc gloss cross-file khớp byte kể cả số ít/nhiều.
  
  Không đụng file .tex nào, không build. → báo cáo tại `.auto/swarm-audit/ket-luan.md`, skipped: không có.
  ```

### ✓ explore: Sections/phu-luc-mo-hinh-thuat-toan.tex (slug: phu
- **Model:** my-local-server:kimi-k3 | **Duration:** 4m 47s | **Turns:** 20
- **Tokens:** ↑1138k ↓16k | **Cost:** $0

  **Output:**

  ```
  Pass/Fail dùng nhất quán toàn report và truy được về SPEC_CORE.md. Giờ kiểm chứng "phong bì" vs "đường bao" cho envelope theo quy tắc (c).
  Đủ bằng chứng. Ghi báo cáo.
  Audit xong. Báo cáo tại `.auto/swarm-audit/phu-luc-mo-hinh.md` (262/262 dòng đã rà, đủ mục a–f).
  
  **5 vi phạm chắc chắn trong file đích:**
  1. **d.165** — `chồng phương pháp (method stack)`: trúng bảng cấm §1.1 ("chồng ← stack"); đề xuất "tổ hợp phương pháp (solver stack)" theo dạng chuẩn đã dùng ở modau.tex/ket-luan.tex.
  2. **d.229** — `phong bì chính xác`: "phong bì" là bao thư vật lý (đã kiểm chứng vi.wikipedia), dịch sát "envelope"; contract §1 đã chuẩn "đường bao". Lệnh grep hiện tại của contract **không bắt được từ này** → đề xuất bổ sung bảng cấm + lệnh grep. Lỗi cùng lớp còn ở ke-hoach-danh-gia.tex:193 (ngoài phạm vi file của tôi).
  3–4. Gloss trùng `transfer day` (d.60+133) và `independent checker` (d.150+256) — bỏ gloss lần 2.
  5. **d.143** heading "K phương án" thiếu math mode (d.240 viết `$K$`).
  
  **Honesty sạch:** mọi hằng số (σ₁=33, r=0.1, B=2n−3, U₁ counts, 3,8 MET→2,8 kcal, 8 reseed, TNGo...) và cả 7 cite key truy được về paper/main.tex + references.bib; mức chắc chắn "giả định mô hình/chưa đo" được giữ đúng.
  
  **Vấn đề contract cần session chính quyết:** §3 ghi ký hiệu "địa điểm p / ngày k" (members `acc_{hp}`...) nhưng paper (d.147: `v_{hi}`) và file này dùng `i`/`d`. File đích theo đúng paper (chuẩn mực) — đề xuất sửa §3 contract, không sửa file.
  
  Không sửa .tex nào, không sửa SKILL.md, không build.
  ```

### ✓ explore: Sections/phu-luc-testcase.tex (slug: phu-luc-testc
- **Model:** my-local-server:kimi-k3 | **Duration:** 2m 46s | **Turns:** 15
- **Tokens:** ↑525k ↓12k | **Cost:** $0

  **Output:**

  ```
  File chỉ có 36 dòng và toàn bộ đang bị comment. Tôi tiếp tục rà theo đủ các bước.
  File được `\input` từ `main.tex` nhưng toàn bộ nội dung đang comment. Tiếp tục kiểm tra truy vết nhãn và nguồn số liệu.
  Một điểm cần kiểm chứng theo quy tắc cứng (c): cụm "có thật" ở dòng 5 so với lệnh cấm "thật (làm tính từ)" trong §1.
  Đủ dữ kiện. Ghi báo cáo.
  Audit xong. Báo cáo đã ghi tại `/Users/distiled/Dev/travel-planner/.auto/swarm-audit/phu-luc-testcase.md`.
  
  **Tóm tắt cho session chính:**
  
  - **File đích**: `report/Sections/phu-luc-testcase.tex`, 37 dòng — toàn bộ đang comment (`%`), vẫn được `\input` tại main.tex:101. Hai phía ref (`app:testcase` và lời hứa ở ke-hoach-danh-gia.tex:64) cùng comment đồng bộ → không dangling ref, không lỗi build hiện tại.
  - **1 vi phạm chắc chắn** (nhất quán thuật ngữ §1/§3): dòng 5 dùng "ma trận thời gian" trần — lệch dạng chuẩn "ma trận thời gian di chuyển (travel-time matrix)" (phan2.tex:463) và "ma trận di chuyển" (7 file khác, kể cả dòng 32 chính file này). Đề xuất: "ma trận di chuyển tương ứng".
  - **Bảng cấm §1.1**: grep đúng lệnh contract → 0 hit. "có thật" (dòng 5) là cụm động từ, không thuộc lệnh cấm "thật tính từ" — CHO PHÉP, kèm gợi ý register nhẹ ("có thực" khớp phu-luc-mo-hinh-thuat-toan.tex:242).
  - **Honesty §2**: sạch — mọi con số là tham số testcase được gắn nhãn "giả định/tự thiết kế"; "vượt tám người" khớp phan2.tex:261; "POI Nhóm 1" khớp phan2.tex:458. Không cờ "KHÔNG TRUY ĐƯỢC NGUỒN".
  - **2 đề xuất bổ sung contract**: (1) thêm "có thật/có thực (động từ tồn tại)" vào danh sách TRẮNG để tránh false positive khi grep "thật"; (2) dòng chống biến thể lệch "ma trận thời gian → ma trận di chuyển".
  - **Giới hạn**: subagent audit không có web_search trong phiên này → ảnh (c) kiểm chứng bằng nguồn nội repo (đã ghi rõ trong báo cáo).
  - Không sửa bất kỳ file .tex nào, không build.
  ```

## Total
- **Cost:** $0
- **Duration:** 17m 41s