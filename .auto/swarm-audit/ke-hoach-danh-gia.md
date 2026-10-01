# Audit: Sections/ke-hoach-danh-gia.tex (slug: ke-hoach-danh-gia)

File 198 dòng, chủ đề: kế hoạch kiểm thử & đánh giá thực nghiệm (RQ, ba nhánh E0/E1/E2, testcase, rubric chuyên gia, giám khảo LLM, giới hạn). Audit theo thesis-report-contract §1–§4, §7 (§7 N/A — file không có bảng UC).

**Lưu ý phương thức:** sandbox subagent không có `web_search`/`fetch_url` (gọi tool → "Tool not found"). Mục "Từ đã tự kiểm chứng" vì thế dựa trên (a) chính contract, (b) chứng cứ chéo trong repo (file:dòng), (c) kiến thức từ vựng phổ thông được nêu rõ — session chính nên tra lại từ điển trước khi chốt các dòng đánh dấu (*).

## Vi phạm chắc chắn

| Dòng | Trích nguyên văn | Vi phạm | Đề xuất sửa |
|---|---|---|---|
| 85 | `Chỉ số tiện ích nội bộ theo thành viên ($V_h$, tiện ích trung bình và thấp nhất $\nu$, độ chênh tiện ích, thời gian giải)` | §3 ký hiệu: gắn ν cho cả "trung bình và thấp nhất". Phụ lục (phu-luc-mo-hinh-thuat-toan.tex:138,140) định nghĩa `ν=min_h V_h` = chỉ mức THẤP NHẤT; trung bình là `(1/N)ΣV_h` không mang ký hiệu ν | `($V_h$ theo thành viên, tiện ích trung bình của nhóm, mức thấp nhất $\nu=\min_h V_h$, độ chênh tiện ích, thời gian giải)` |
| 5–11, 14 | `trả lời sáu câu hỏi nghiên cứu (RQ)` + `trả lời cho RQ6` | Lệch xuyên file §3: bang-tu-viet-tat.tex:34, ket-luan.tex:12,32, phan1.tex:309,768 đều nói "Bốn câu hỏi nghiên cứu RQ1--RQ4". Contract cho phép "RQ5+ nếu cần" nhưng các file kia chưa đồng bộ → báo cáo tự mâu thuẫn về số RQ | Chủ đề quyết (§6): hoặc đồng bộ bảng viết tắt + kết luận + phan1 sang "sáu câu hỏi RQ1–RQ6", hoặc gom RQ5/RQ6 về RQ1–RQ4 |
| 193 | `Phong bì chứng nhận chính xác hạn hẹp` / `trong phong bì $|O|\le 10$ địa điểm, $D\le 2$ ngày` | §1 cấm tự chế thuật ngữ: "đường bao hiệu năng (envelope, đã có sẵn)" là từ được chốt (phan1.tex:467,499). "phong bì" nghĩa gốc = bì thư; cùng lỗi tại phu-luc-mo-hinh-thuat-toan.tex:229 ("phong bì chính xác") | `Đường bao chứng nhận chính xác hạn hẹp` / `trong đường bao |O|≤10 địa điểm, D≤2 ngày` (vá luôn phụ lục khi session chính cho phép) |
| 193 | `khe cách tới nghiệm tối ưu` | §1: tự chế cụm mới, lệch gloss chuẩn repo: phan1.tex:301 đã dùng "khoảng cách sai số (Optimality Gap)" | `khoảng cách sai số tới nghiệm tối ưu (optimality gap)` |
| 193 | `họ lịch trì hoãn -- lớn hơn thực sự khi di chuyển phụ thuộc giờ xuất phát và hao sức di chuyển khác không -- chưa được chứng nhận` | §1 translationese: câu gãy ("lớn hơn thực sự" lơ lửng không bổ ngữ rõ); "hao sức" là từ ghép không chuẩn, lệch ngôn ngữ F7 của phụ lục (dùng "năng lượng di chuyển", "mức tiêu hao", $\psi_h^m>0$); "lịch" thiếu "trình" so với toàn file | `họ lịch trình có trì hoãn — vốn lớn hơn hẳn khi thời gian di chuyển phụ thuộc giờ xuất phát và mức tiêu hao năng lượng khác không — chưa được chứng nhận` |
| 194 | `chặn trên tổng tiện ích theo trọng số (một rào bảo vệ đặt chặn dạng worst-member lên tổng vị lợi)` | (i) `tổng vị lợi`: từ không chuẩn, tự mâu thuẫn ngay trong câu (vừa nói "tổng tiện ích"); thuật ngữ kinh tế học song song là "phúc lợi" nếu ý là welfare — repo chỉ dùng "tiện ích". (ii) "rào bảo vệ đặt chặn..." là cấu trúc dịch máy. (iii) "chặn trên" lệch repo chuẩn "cận trên" (phu-luc:120) | Viết lại theo phụ lục:138: `thành phần nâng sàn thành viên ít hài lòng nhất λ_H·ν đi kèm trọng số có cận trên trên tổng tiện ích — một phương án tổng hợp bảo vệ được...` |
| 46 | `đã thiết kế một bộ testcase nền tảng gồm 30 tình huống` (và split 10/10/10 ở dòng 50–52) | §2 honesty: KHÔNG TRUY ĐƯỢC NGUỒN — "30" không có trong SPEC_CORE.md (file này không chứa từ "testcase"), không trong paper/main.tex; phu-luc-testcase.tex đang comment toàn bộ và chỉ có 2 mẫu nháp; data/instances chỉ có 22 pilot instances. Động từ quá khứ "đã thiết kế" có nguy cơ overclaim so với hiện trạng repo (dù câu có ngoặc "thiết kế nội bộ của nhóm") | Chủ đề xác nhận bộ 30 tình huống có tồn tại ở đâu; nếu chưa, đổi `dự kiến thiết kế ... 30 tình huống` |
| 79 | `(F1--F9: cửa sổ thời gian, di chuyển, ngân sách, điểm bắt buộc/phải tránh, sức chứa/tiếp cận, thể lực, đa dạng)` | §2/§3: dấu ":" ngụ ý liệt kê đủ F1–F9 nhưng chỉ có 7 nhóm, bỏ F1 (visit-once), F2 (day chaining), F4 (khung ngày); "điểm bắt buộc/phải tránh" trộn F8 với tính năng sản phẩm. Đ/c chính thức: phu-luc:72–82 | Đổi ":" thành "như" (liệt kê minh họa) hoặc liệt kê đủ / tham chiếu `mục~\ref{app:rang-buoc-lich-trinh}` |
| 46 | `hay khách đoàn có sức chứa giới hạn` | Ngữ nghĩa lệch (style/accuracy): "sức chứa" thuộc phương tiện/địa điểm, không thuộc đoàn khách | `đoàn khách đông vượt sức chứa của phương tiện/địa điểm` |
| 50–52 vs 79 vs 102 | `Khả thi nhưng kém tối ưu (Feasible & Suboptimal)` / `Kém tối ưu` / `Khả thi nhưng Kém tối ưu` | §1/§3 nhất quán tên: ba biến thể cho cùng một nhãn phân loại (kể cả viết hoa "Kém") | Chuẩn hóa một tên, VD mọi nơi dùng `Khả thi nhưng kém tối ưu` |
| 7, 43, 62, 194 | `(trade-off)` gloss 4 lần; dòng 14 vs 57: `(structured input)`, `(natural-language input)` gloss 2 lần | §1: gloss ở lần xuất hiện đầu, không gloss trùng lặp | Giữ gloss đầu (dòng 7, 14), bỏ ngoặc ở các lần sau |
| 136 | `người lập lịch tham chiếu (Ground Truth)` | §1 biến thể gloss: "ground truth" đã xuất hiện lowercase nhiều lần trước (dòng 31, 57, 62); viết hoa kiểu Title Case là dấu vết dịch. Cùng câu `(từ Baseline, Hệ thống đề xuất, và Chuyên gia)` — viết hoa danh từ Việt kiểu Anh | `(ground truth)`; `từ baseline, hệ thống đề xuất và chuyên gia` |
| 192 | `là minh hoạ trên lớp dữ liệu tổng hợp` | Chính tả lệch repo: phan1.tex:28,619 dùng "minh họa" | `minh họa` |
| 51 | `nhồi nhét chạy show, thừa thời gian chết` | Register: "chạy show" là lối nói showbiz, học thuật súc tích nên tránh (dòng 102 đã viết lại sạch hơn: "thời gian tham quan quá ngắn do nhồi nhét, thừa thời gian trống") — chỉ là đề xuất nhỏ | `xếp lịch quá dày, thừa thời gian chết` |

## Từ đã tự kiểm chứng

| Từ/cụm | Kết luận | Chứng cứ |
|---|---|---|
| phong bì (chứng nhận) | CẤM | Contract §1 chốt "đường bao hiệu năng (envelope, đã có sẵn)"; repo đã dùng: phan1.tex:467,499 "đường bao hiệu năng đã đo". "Phong bì" = danh từ vật lý (bì thư) — đúng mô tả lỗi mà §1.1 nhắm tới (*) |
| vị lợi | CẤM (*) | Không xuất hiện thêm ở bất kỳ file nào khác (grep report/, paper/, SPEC_CORE.md → 0 hit ngoài dòng 194); repo thống nhất dùng "tiện ích" (phụ lục:126–140, hàm L1 = Σω_h·V_h + λ_D·μ + λ_H·ν). Thuật ngữ kinh tế học phổ thông cho welfare là "phúc lợi", không phải "vị lợi" (kiến thức nền; chưa tra web được) |
| hao sức | CẤM (*) | Từ ghép không chuẩn; ngữ cảnh F7 của chính report dùng "năng lượng di chuyển", "mức tiêu hao", "giới hạn thể lực" (phu-luc:77,84,227). Chính file đích cũng dùng "giới hạn thể lực" (dòng 46) — nên thống nhất |
| khe cách (tới nghiệm tối ưu) | CẤM | Gloss chuẩn repo: phan1.tex:301 "khoảng cách sai số (Optimality Gap)"; paper/main.tex:47,104 dùng "optimality gap" |
| chặn trên | CẤM (nhất quán) (*) | phu-luc-mo-hinh-thuat-toan.tex:120 dùng "cận trên"; toán học Việt chuẩn trường học là "cận trên/chặn trên" cả hai tồn tại, nhưng repo đã chọn "cận trên" → file đích lệch (chưa tra web) |
| lịch trì hoãn | CHO PHÉP (có điều kiện) | Khớp cách dùng nội bộ phụ lục: phu-luc:227 "một lịch trì hoãn", :260 "lịch bị trì hoãn", :179 "nếu trì hoãn" — là thuật ngữ repo tự định nghĩa quanh lịch chính tắc. Nhưng trong file đích nên viết đủ "lịch trình (có) trì hoãn" vì phần còn lại của file chỉ dùng "lịch trình" |
| khung hoạt động (POI Nhóm 1/2) | CHO PHÉP | Thuộc danh sách TRẮNG §1.1 (họ "khung ngày/khung giờ — khung thời gian"); phụ lục:108 dùng đúng "khung hoạt động phủ trọn khung ngày" — khớp |
| ảo giác (hallucination) | CHO PHÉP | Dùng phổ biến trong tài liệu/báo chí CNTT Việt về LLM; file tự đánh dấu mức nói bóng bằng ngoặc kép (dòng 43); contract không cấm (*) |
| thời gian chết (dead time) | CHO PHÉP | Cụm phổ dụng trong vận hành/lập lịch tiếng Việt; contract không cấm (*) |
| chấm mù (blind review), hiệu chuẩn (Calibration), hoán đổi vị trí/Position Swap, self-enhancement bias | CHO PHÉP | Gloss Anh đầy đủ lần đầu, cách dùng khớp cốt truyện \cite{llm-as-judge}; đúng nghĩa thuật ngữ gốc |
| ground-truth instance / gold fields / pass^k / worst-member fairness | CHO PHÉP | Đúng danh sách từ khóa domain §3; pass^k kèm \cite{tau-bench} — key tồn tại tại nguon-tham-khao.tex:88 |
| giám khảo LLM, testcase, rubric, baseline | CHO PHÉP | Giữ tiếng Anh/mượn chuẩn IT, gloss đúng chỗ |

## ĐỀ XUẤT BỔ SUNG CONTRACT

Bảng cấm §1.1 — thêm hàng:

| Không dùng | Khi ý là | Dùng thay thế | Chứng cứ |
|---|---|---|---|
| phong bì | envelope (đường bao chứng nhận/hiệu năng) | đường bao | Contract §1 đã chốt "đường bao hiệu năng"; phan1.tex:467,499; lỗi hiện có ở ke-hoach-danh-gia.tex:193 + phu-luc-mo-hinh-thuat-toan.tex:229 |
| khe cách | (optimality) gap | khoảng cách sai số (optimality gap) | Gloss chuẩn phan1.tex:301; lỗi ở ke-hoach-danh-gia.tex:193 |
| vị lợi | welfare / aggregate utility | tiện ích (chung) / phúc lợi | Repo dùng "tiện ích" xuyên suốt (phu-luc:126–140); "vị lợi" duy nhất 1 hit tại ke-hoach-danh-gia.tex:194 |
| hao sức | energy/fatigue cost | mức tiêu hao (năng lượng) / thể lực | phu-luc:77–84 định nghĩa F7 bằng năng lượng kcal/phút; hits tại ke-hoach-danh-gia.tex:192,193 |

Danh sách TRẮNG — đề xuất thêm: "khung hoạt động" (đã là từ repo, phu-luc:108), "ảo giác" (hallucination, khi đặt trong ngoặc kép là dấu nói bóng), "thời gian chết" (dead time), "lịch trình trì hoãn" (đối lập với lịch trình chính tắc, phu-luc:227,260).

Ngoài bảng §1.1: đề xuất §3 ghi rõ tập RQ của báo cáo (hiện ke-hoach-danh-gia định nghĩa RQ1–RQ6 còn bang-tu-viet-tat/ket-luan/phan1 ghi RQ1–RQ4) và chốt tên nhãn phân loại testcase ("Tối ưu / Khả thi nhưng kém tối ưu / Đề xuất nới lỏng") để dùng đồng nhất.

## Phạm vi đã rà

- Đã đọc đủ 198/198 dòng của file đích (kể cả khối comment dòng ~141–186: bảng tab:chi-so-cau-hoi bị tắt cùng nhãn app:testcase ở phu-luc-testcase.tex:2 — cả ref lẫn label đều comment nên không gãy cross-ref; ghi nhận để biết).
- a. Grep §1.1 bằng đúng lệnh contract trên file đích: 0 hit ("đường ống/chồng bộ giải/dòng công việc/dòng chảy/khuôn khổ/khung làm việc/mở khóa/điều hướng sự/tận dụng"). Grep thêm "lõi" đứng một mình (0; chỉ có "cốt lõi" dòng 126 — được phép) và "thật" tính từ (0).
- b. Translationese: xử ở bảng vi phạm (dòng 193, 194, 136, 51).
- c. Từ Việt thay thuật ngữ Anh: đã tách 5 cụm nghi ngờ (phong bì, vị lợi, hao sức, khe cách, chặn trên) — xem bảng tự kiểm chứng. Web tools không khả dụng trong sandbox; các kết luận CẤM đều có chứng cứ repo trực tiếp, chỗ chưa có từ điển/web đánh dấu (*).
- d. Gloss: kiểm đủ; lỗi gloss trùng/lệch biến thể ở bảng vi phạm (trade-off ×4, structured/natural-language input ×2, "Ground Truth" hoa/thường).
- e. Honesty §2: ĐÃ TRUY ĐƯỢC — |O|≤10, D≤2 (phu-luc:227); chính sách wheelchair=unknown→tiếp cận được (data/PROVENANCE.md:104–107 + tools/build_instances.py:185–189, khớp nguyên ý "lựa chọn chính sách, không phải phép đo"); OpenStreetMap/ODbL (research/RESEARCH_NOTES.md:205–206); Hoàn Kiếm (phan1:474,516); ν, V_h (phu-luc:138,140); E0/E1/E2 (phan1:768); F1–F9 (phu-luc:72–82,256); Likert rubric là kế hoạch "dự kiến" — khung honesty giữ đúng (dòng 16–17 tuyên bố chưa có số đo, tốt). KHÔNG TRUY ĐƯỢC NGUỒN: "30 tình huống" + phân bổ 10/10/10 (dòng 46, 50–52) — không có ở SPEC_CORE.md, paper/main.tex, data/, và phụ lục testcase đang comment chỉ có 2 mẫu.
- f. §3/§4 LaTeX: 3 bảng đều tabularx + P{..cm} + \FloatBarrier ✓; nhãn tab:ba-nhanh/phan-tang-cham/rubric-chuyen-gia ✓; không \multirow ✓; không dùng proposition/algorithm2e ✓; `` '' nhất quán ✓; không có tiếng Việt trong \mathrm ✓; \cite{tau-bench}, \cite{llm-as-judge} tồn tại trong nguon-tham-khao.tex ✓; mọi \ref (sec:ba-nhanh, sec:rang-buoc-lich-trinh, sec:du-lieu-poi, app:mo-hinh-thuat-toan, sec:llm-judge, tab:*) resolve được trừ app:testcase đang comment cả hai đầu ✓. Lỗi ký hiệu duy nhất: gắn sai ν (dòng 85, đã liệt kê).
- §7 (use case): không áp dụng — file không có bảng UC.
