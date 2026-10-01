# Audit: Sections/cong-trinh-lien-quan.tex (74 dòng — đã đọc toàn bộ)

## Vi phạm chắc chắn

| Dòng | Trích nguyên văn | Vi phạm mục | Đề xuất sửa |
|---|---|---|---|
| 43 (2 chỗ) | "tìm kiếm lân cận lớn **thích ứng** (adaptive large neighborhood search -- ALNS)" / "được chọn **thích ứng** theo thành tích" | §1 nhất quán thuật ngữ: bang-tu-viet-tat.tex:8, modau.tex:8, ket-luan.tex:10, phu-luc-mo-hinh-thuat-toan.tex:196,222, thiet-ke-bo-sung.tex:60 đều dùng "**thích nghi**" | Đổi cả hai về "thích nghi" |
| 8, 19 | "**siêu heurístic**, tức các khung **heurístic** tổng quát" / "các **heurístic** chất lượng cao" | §1 nhất quán chính tả: chính file này dùng "heuristic" không dấu 6 lần; toàn repo (phan1, ket-luan, ke-hoach, phu-luc, nguon-tham-khao) dùng "heuristic" — không file nào khác dùng dạng có dấu | Đổi 3 chỗ "heurístic" → "heuristic" |
| 56, 59 | "một **bộ kiểm** độc lập có thể chỉ rõ lỗi" / "một **bộ kiểm (checker) độc lập**" | §3 từ khoá cố định "independent checker" + nhất quán: modau/phan1/ket-luan/ke-hoach dùng "**bộ kiểm tra** độc lập (independent checker)"; dòng 56 là lần đầu trong file nhưng không gloss | Dùng "bộ kiểm tra độc lập"; gloss "(independent checker)" ngay dòng 56 (lần đầu), dòng 59 bỏ gloss lặp |
| 49 | "...chẩn đoán khả thi thay vì chứng minh tính tối ưu -- **lựa chọn phù hợp với cả bằng chứng văn liệu lẫn nguồn lực của một khoá luận**." | §1 translationese: bổ ngữ "lựa chọn phù hợp..." lơ lửng, không chủ ngữ (calque "— a choice consistent with...") | "...thay vì chứng minh tính tối ưu; lựa chọn này phù hợp với cả bằng chứng văn liệu lẫn nguồn lực của một đồ án." |
| 49 | "nguồn lực của một **khoá luận**" | §1 nhất quán cách tự xưng: "khoá luận" xuất hiện đúng 1 lần trong toàn report (grep xác nhận); modau/ket-luan dùng "đồ án", phan1/Makefile mục dùng "đề tài" | Đổi "khoá luận" → "đồ án" |
| 8 | "mô hình ngôn ngữ lớn (**large language model** -- LLM)" | §1 gloss lần đầu: modau.tex:6 đã gloss "(Large Language Model -- LLM)" (viết hoa); gloss ở đây lặp lại và lệch biến thể viết hoa (ket-luan.tex:7 cũng lặp gloss viết hoa — vấn đề chung nhiều file) | Tối thiểu: viết hoa "(Large Language Model -- LLM)" cho khớp; tốt hơn: bỏ gloss lặp (quyết ở cấp repo vì ket-luan cũng lặp) |
| 45 | "huỷ cùng lúc các biến liên quan nhau để **tạo biên độ sửa có ý nghĩa** cho bước tái chèn" | §1 translationese nhẹ (calque "meaningful repair margin") | "để bước tái chèn có đủ khoảng tự do sửa đáng kể" (hoặc tương đương) |
| 52 | "đã **được benchmark TravelPlanner đo một cách trung thực**" | §1 bị động + trạng từ cảm tính "một cách trung thực"; mức MINOR (nội dung trung thực, chỉ cách nói) | "đã được benchmark TravelPlanner~\cite{travelplanner} phơi bày rõ: ..." hoặc chủ động "benchmark TravelPlanner~\cite{travelplanner} đo rạch ròi điều này: ..." |

Ghi chú: dòng 19 "các heurístic chất lượng cao cho bài toán này cần được..." có lặp giới từ "cho...cho" nhẹ — có thể chỉnh khi sửa chính tả, không tách thành vi phạm riêng.

## Từ đã tự kiểm chứng

| Từ/cụm | Kết luận | Chứng cứ |
|---|---|---|
| thích nghi (adaptive) | CHO PHÉP — chuẩn, nên chốt | Wiktionary tiếng Việt (nguồn Từ điển Hồ Ngọc Đức 2003), mục "thích nghi": "Quen dần, phù hợp với điều kiện mới, nhờ sự biến đổi, điều chỉnh nhất định. Dịch: tiếng Anh: adapt." — https://vi.wiktionary.org/wiki/th%C3%ADch_nghi |
| thích ứng | CHO PHÉP như từ vựng (đồng nghĩa thích nghi), nhưng CẤM trong repo này vì phá nhất quán (5 file khác dùng "thích nghi") | Wiktionary HND, mục "thích ứng": "Có những thay đổi cho phù hợp với điều kiện mới... (hiếm) Như thích nghi." — https://vi.wiktionary.org/wiki/th%C3%ADch_%E1%BB%A9ng |
| siêu heuristic / metaheuristic giữ tiếng Anh | CHO PHÉP cách viết của file (giữ "metaheuristic", gloss "siêu heuristic") | Wikipedia tiếng Việt bài "Giải thuật tham lam": "là một thuật toán giải quyết một bài toán theo kiểu **metaheuristic** để tìm kiếm lựa chọn tối ưu địa phương..." (giữ nguyên tiếng Anh, không dịch) — https://vi.wikipedia.org/wiki/Gi%E1%BA%A3i_thu%E1%BA%ADt_tham_lam |
| tìm kiếm cục bộ gia tăng (incremental local search) | CHO PHÉP | Khớp nguyên văn tựa bài: "Solving the tourist trip design problem with time windows and variable profit using **incremental local search**" (references.bib:60-62, DOI 10.1016/j.asoc.2024.111399); "gia tăng" cũng dùng cho incremental ở phu-luc-mo-hinh-thuat-toan.tex:193 |
| khung heurístic tổng quát | CHO PHÉP | "khung" ở đây là lược đồ phương pháp (methodological framework), không phải software framework → ngoài bảng cấm §1.1; Wikipedia tiếng Việt dùng tự do "khung/khung lý thuyết" trong nghĩa này |
| mô hình chính tắc (canonical) | CHO PHÉP | Chuẩn toán học VN (dạng chính tắc); khớp từ cố định của repo "lịch trình chính tắc (canonical schedule)" (ket-luan.tex:21, phu-luc:167) |
| theo người khó tính nhất (least misery), thoả mãn luân phiên (fairness) | CHO PHÉP | research/MULTI_PERSON_RESEARCH.md:28: Masthoff 2004 FT "human subjects used average, average-without-misery, **least-misery**, and **fairness** strategies" — paraphrase trung thực |
| văn liệu, định tuyến, cửa sổ thời gian, tất định, max–min, tính khả thi, giá trị điểm đến biến thiên (variable profit) | CHO PHÉP | Chuẩn CS/toán VN; "tất định" nằm trong danh sách trắng §1.1; variable profit khớp tựa bài marzal2024variable |

Không phát hiện từ nào cùng lớp sự cố "đường ống ← pipeline" trong file.

## ĐỀ XUẤT BỔ SUNG CONTRACT

1. Thêm hàng bảng cấm §1.1 (chính tả loanword): `heurístic (có dấu)` → dùng `heuristic`. Chứng cứ: toàn report dùng "heuristic" (14 lần ngoài file này); Wiktionary/HND có mục "heuristic" như từ vay không dấu.
2. Thêm mục nhất quán biến thể vào §3 (bảng fixed-term): "adaptive → thích nghi" (chốt một dạng; hiện 5 file dùng thích nghi, 1 file thích ứng); "independent checker → bộ kiểm tra độc lập" (cấm biến thể "bộ kiểm"); "tự xưng: đồ án/đề tài — cấm 'khoá luận'"; "Large Language Model: viết hoa khi gloss".
3. Ngoài phạm vi nhưng cần agent khác xử lý: `phu-luc-mo-hinh-thuat-toan.tex:165` có "một **chồng** phương pháp (method stack)" — trúng bảng cấm §1.1 hiện hữu ("chồng ← stack"); và `bang-tu-viet-tat.tex:38` viết "bài toán định hướng **đội** có cửa sổ thời gian" lệch với "cho **nhóm**" ở modau.tex:8.

## Phạm vi đã rà

- Đọc hết 74/74 dòng file đích; đọc toàn bộ SKILL.md (§0–§7).
- Mục a: chạy đúng lệnh grep §1.1 (`đường ống|chồng bộ giải|dòng công việc|dòng chảy|khuôn khổ|khung làm việc|mở khóa|điều hướng sự|tận dụng` + `thông qua việc|được tiến hành|lõi|thật `) → 0 hit.
- Mục b: rà translationese từng câu → 3 lỗi (bảng trên, dòng 45/49/52).
- Mục c: kiểm chứng web (Wiktionary/Wikipedia tiếng Việt) cho thích nghi/thích ứng, siêu heuristic/metaheuristic, incremental, framework-sense của "khung" → bảng trên.
- Mục d: đối chiếu gloss chéo modau/phan1/phan2/ket-luan/bang-tu-viet-tat/phu-luc/thiet-ke/ke-hoach → 4 lỗi nhất quán (thích ứng, heurístic, bộ kiểm, LLM gloss).
- Mục e: 18/18 cite key tồn tại trong paper/references.bib; các tuyên bố truy được: 0,6% TravelPlanner (RELATED_WORK_EVIDENCE.md:31 + phan2.tex:411 nhất quán), Friggstad max-min ngày + hướng mở để ngỏ (:122-146, trích Conclusion), Guastalla TOP-ST-MIN NP-đầy đủ (METHOD_EVIDENCE.md:32, abs-verified), PTS kiến trúc+số liệu (:51-87), Marzal (RESEARCH_NOTES.md:35 + tựa bài), Zhong (tựa bài), Nagata joining/forking (:217), Masthoff (METHOD_EVIDENCE.md:16, MULTI_PERSON_RESEARCH.md:28), Danna (METHOD_EVIDENCE.md:62 R17), Gendreau (R20), Gunawan (R5), Gavalas (R3), Vansteenwegen (R1), Lim/Anagnostopoulos/Amer-Yahia (:183/:201/M6). KHÔNG có con số/tên nào không truy được nguồn.
- Mục f: file không có bảng/hình/công thức/thuật toán/UC → tabularx, eq:, proposition, §7 không áp dụng; 5 \label (sec: + 4 subsec:) đúng quy ước; vntex OK (không \mathrm chứa dấu); dấu `` '' và -- dùng đúng; ~\cite đúng.
