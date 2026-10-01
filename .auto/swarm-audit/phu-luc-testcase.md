# Audit: Sections/phu-luc-testcase.tex (slug: phu-luc-testcase)

**Trạng thái file:** toàn bộ 37 dòng đang được comment (mọi dòng mở đầu bằng `%`), nhưng file vẫn được `\input` tại `report/main.tex:101`. Phụ lục hiện không hiện trong bản build; nhãn `\label{app:testcase}` cũng đang comment, và lời tham chiếu duy nhất tới nó (`ke-hoach-danh-gia.tex:64`, `Phụ lục~\ref{app:testcase}`) cũng đang comment — hai phía nhất quán, không dangling ref. Khi phụ lục được mở comment, hai `\ref` nội tệp (`tab:rubric-chuyen-gia` → ke-hoach-danh-gia.tex:130; `sec:thiet-ke-testcase` → ke-hoach-danh-gia.tex:18) đều resolve.

## Vi phạm chắc chắn

| Dòng | Trích nguyên văn | Vi phạm mục nào của contract | Đề xuất sửa |
|---|---|---|---|
| 5 | "…chi phí theo nguồn và **ma trận thời gian** tương ứng." | §1/§3 nhất quán thuật ngữ: dạng chuẩn toàn report là "ma trận thời gian di chuyển (travel-time matrix)" (định nghĩa tại phan2.tex:463) và dạng rút gọn "ma trận di chuyển" (7 file: modau, ke-hoach-danh-gia, phu-luc-mo-hinh-thuat-toan, thiet-ke-bo-sung, kể cả chính file này dòng 32). Không file nào dùng "ma trận thời gian" trần. File nội tại tự mâu thuẫn dòng 5 vs dòng 32. | Đổi thành "ma trận di chuyển tương ứng" (hoặc "ma trận thời gian di chuyển tương ứng" nếu muốn dạng đầy đủ). |

Không có vi phạm chắc chắn nào khác. Cụ thể:
- **Bảng cấm §1.1**: chạy đúng lệnh grep của contract → 0 hit (exit 1). Không "đường ống / chồng / dòng công việc / khuôn khổ / khung làm việc / mở khóa / điều hướng / tận dụng".
- **"thật" (§1)**: duy nhất dòng 5 "danh sách POI có thật" — không thuộc mẫu bị cấm (xem bảng tự kiểm chứng).
- **Translationese (b)**: câu chủ động, động từ đi trước ("nhóm phải chọn…", "Chuyên gia chỉ lập ground truth sau khi…", "trạng thái khả thi… phải được xác nhận lại"). Không thấy "thông qua việc", danh hóa dây chuyền, business cliché.
- **Honesty §2 (e)**: file tự gắn nhãn đúng lớp bằng chứng — "kịch bản đầu vào **do nhóm tự thiết kế**", "ngân sách **giả định**", "được để **chưa có dữ liệu** cho đến khi thực sự thu thập" — khớp khung "planned/giả định thiết kế". Mọi con số (2.400.000/3.500.000 đồng, bóc 800.000/800.000/400.000/400.000 và 900.000/800.000/800.000/650.000/350.000, 08:00–18:00/20:00, 20/30/90 phút, 17:00) là THAM SỐ THIẾT KẾ testcase, không phải số đo; mã TC-FAM-01/TC-FRD-01 chỉ tồn tại ở file này nhưng được ke-hoach-danh-gia.tex:46 bảo chứng chung ("bộ testcase nền tảng… thiết kế nội bộ của nhóm, không trích nguồn ngoài"). "không từ chối chỉ vì vượt tám người" (dòng 26) khớp phan2.tex:261 ("Hệ thống không áp đặt giới hạn cứng 4–8 người…"). "POI Nhóm 1" khớp định nghĩa phan2.tex:458 (Time-bound POIs). → không cờ "KHÔNG TRUY ĐƯỢC NGUỒN".
- **§3/§4 (f)**: không bảng/công thức/thuật toán; không ký hiệu h–m–p–k–b; "khung 12:00–13:00", "lấn khung nghỉ" thuộc danh sách trắng "khung giờ/khung thời gian". "Pass/Fail" khớp phan2.tex:738. "ground truth" để trần — nhất quán với ke-hoach-danh-gia.tex:57,62 (file đó cũng trộn `\textit{ground-truth instance}` và "ground truth" trần trong cùng đoạn).

## Từ đã tự kiểm chứng

| Từ/cụm | Kết luận | Chứng cứ |
|---|---|---|
| "có thật" (dòng 5, "danh sách POI có thật") | **CHO PHÉP** (không vi phạm lệnh cấm "thật làm tính từ"); gợi ý register nhẹ | Lệnh cấm §1 nhắm "thật" đứng sau danh từ kiểu "dữ liệu thật" (= real/actual). "có thật" là cụm động từ khẳng định sự tồn tại, tự nhiên trong tiếng Việt. Chứng cứ nội repo: phan2.tex:480 dùng "có thật sự đứng về phía họ"; phan2.tex:641 dùng "lịch trình đi được thật" (trong trích dẫn). Tuy nhiên văn học thuật của report ưu tiên "có thực" (phu-luc-mo-hinh-thuat-toan.tex:242: "việc khoá tiền tố là có thực") → nếu mở comment, cân nhắc "POI có thực" cho đồng register; đây là mức gợi ý, không phải vi phạm. Lưu ý: subagent audit này chỉ có quyền read/grep (không có web_search), nên kiểm chứng bằng nguồn nội repo thay từ điển/web. |
| "ma trận thời gian" (dòng 5) | **CẤM dạng trần** (dùng "ma trận di chuyển" / "ma trận thời gian di chuyển") | Định nghĩa chuẩn tại phan2.tex:463 "ma trận thời gian di chuyển (travel-time matrix)"; dạng ngắn "ma trận di chuyển" dùng ở 7 file. Đã liệt vào bảng vi phạm vì lệch biến thể trong cùng file (dòng 32 dùng "ma trận di chuyển"). |
| "hạch toán chi phí theo người" (dòng 10) | **CHO PHÉP** | Thuật ngữ kế toán chuẩn (hạch toán = ghi nhận/phân bổ chi phí), không phải dịch sát thuật ngữ Anh; không xung đột bảng cấm. |
| "testcase", "POI", "Pass/Fail", "ground truth", "review" (để trần, không gloss/italic) | **CHO PHÉP** | Toàn report dùng trần nhất quán: "review" trần tại ke-hoach-danh-gia.tex (đoạn rubric), "Pass/Fail" tại phan2.tex:738, ground truth trộn italic/trần tại ke-hoach-danh-gia.tex:57–62. File này không tạo gloss lệch biến thể. |

## ĐỀ XUẤT BỔ SUNG CONTRACT

1. **Bổ sung hàng danh sách trắng §1.1**: "có thật / có thực (cụm động từ khẳng định tồn tại)" — tách khỏi lệnh cấm "thật làm tính từ". Chứng cứ: regex grep "thật" gặp false positive tại "POI có thật" (phu-luc-testcase.tex:5) và "có thật sự" (phan2.tex:480); hai cụm này là động từ tồn tại/khẳng định, không phải tính từ dịch "real/actual".
2. **Bổ sung dòng chống biến thể lệch (mục gloss nhất quán, không phải bảng cấm)**: «ma trận thời gian (trần) → ma trận di chuyển / ma trận thời gian di chuyển» theo định nghĩa chuẩn phan2.tex §F3. Chứng cứ: 9/10 chỗ trong report dùng hai dạng chuẩn; chỉ phu-luc-testcase.tex:5 lệch.
3. **Ghi chú trạng thái comment (đề xuất cho quy trình, không phải bảng cấm)**: phụ lục đang comment toàn bộ trong khi main.tex:101 vẫn `\input`. Nên có quy ước trong contract: file phụ lục bị comment phải kèm ghi chú lý do/ngày dự kiến mở, tránh phụ lục "mồ côi" khi quên mở lại trước nộp (lời hứa tới `Phụ lục~\ref{app:testcase}` ở ke-hoach-danh-gia.tex:64 cũng đang comment theo — hai phía đồng bộ nên hiện không lỗi build).

## Phạm vi đã rà

- Đã đọc hết 37/37 dòng của file đích (wc -l = 36 + dòng cuối không newline; xác nhận grep thấy nội dung tới dòng 37).
- Đã đọc đầy đủ SKILL.md (§0–§7) trước khi rà.
- Mục (a): chạy đúng lệnh grep §1.1 trên file đích → 0 hit; grep mở rộng "lõi|thật" → 1 hit đã phân tích (dòng 5, không vi phạm).
- Mục (b): rà tay từng câu cả 37 dòng — văn tự nhiên, chủ động; sạch translationese.
- Mục (c): xác minh "có thật", "ma trận thời gian", "hạch toán", các từ Anh trần — bằng chứng nội repo (subagent không có web_search trong phiên này; đã ghi rõ giới hạn).
- Mục (d): đối chiếu chéo gloss/thuật ngữ với ke-hoach-danh-gia.tex, phan2.tex, phu-luc-mo-hinh-thuat-toan.tex, modau.tex, thiet-ke-bo-sung.tex.
- Mục (e): truy nguồn mọi con số/mã TC-FAM-01/TC-FRD-01/"vượt tám người"/"POI Nhóm 1" — đều là tham số thiết kế được gắn nhãn giả định và/hoặc khớp tuyên bố ở phan2/ke-hoach-danh-gia; không cờ.
- Mục (f): không bảng/công thức/thuật toán trong file; nhãn `\ref` nội tệp resolve; `%` comment toàn file nên không ảnh hưởng build hiện tại.

**Kết luận:** file gần như sạch — 1 vi phạm chắc chắn mức nhất quán thuật ngữ ("ma trận thời gian" dòng 5); 1 gợi ý register ("có thật" → cân nhắc "có thực"); 1 ghi chú vận hành (toàn file đang comment).
