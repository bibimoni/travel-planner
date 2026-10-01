# Audit vòng 2 — đối chiếu thủ công

Nguồn phát hiện theo từng mục: [`_results.md`](./_results.md) (10 subagent `openai-codex:gpt-6-luna`, chỉ đọc). Chỉ áp dụng sửa câu ngắn, giữ nghĩa và mức chắc chắn; không tự sửa mâu thuẫn nghiên cứu/mô hình.

## Đã sửa, kiểm lại trong ngữ cảnh

- `phan2.tex`: viết tự nhiên đoạn phân biệt điểm chuyên gia với cảm nhận người dùng; thay “điểm mềm” bằng “điểm Likert”; nêu rõ người dùng báo sự cố; sửa hai câu bị động; theo xác nhận của tác giả chỉ đổi **chỉ số** `p→i` trong nhóm `e,l,a,d`, không đổi vai trò `a→s`.
- `ke-hoach-danh-gia.tex`: “điểm chuyên gia” → “điểm do chuyên gia chấm”; phân biệt tiện ích trung bình với mức thấp nhất `\nu`; “cấu trúc xã hội” → “kiểu nhóm”, “chạy show” → “lịch trình xếp quá dày”; viết rõ lớp lịch trình có trì hoãn so với lớp chính tắc (đối chiếu `paper/main.tex:1126–1130`).
- `bang-tu-viet-tat.tex`: POI = địa điểm quan tâm; diễn đạt MET/PAL theo định nghĩa ở phụ lục. `phan1.tex`: “khe hở” → “khoảng cách sai số”. `cong-trinh-lien-quan.tex`: ALNS “thích nghi”, không “thích ứng”.
- `thu-thap-yeu-cau-nghiep-vu.tex`: nhánh từ chối tham gia gắn bước 6 thay vì 7; diễn đạt dễ hiểu thay “ngôn ngữ người đọc được”; bỏ mô tả thành phần giao diện trong UC-04. `thiet-ke-bo-sung.tex`: bỏ gloss LLM lặp, thống nhất khung mở cửa/đối chứng/điểm đánh giá. `phu-luc-mo-hinh-thuat-toan.tex`: “suy biến theo buổi” → “biến thiên theo buổi”.

## Đã xử lý theo quyết định của tác giả (1–4, 6)

1 `cong-trinh-lien-quan.tex`: dùng **NP-complete** và sửa đúng đối tượng của nguồn là **tìm** một nghiệm khả thi cho TOP-ST-MIN, không phải kiểm tra một nghiệm đã cho. Nguồn: https://arxiv.org/abs/2410.12368.
2. `phu-luc-mo-hinh-thuat-toan.tex`: nối mốc đến base với giờ rời điểm cuối và thời gian chặng về; công thức cũng bao phủ ngày không ghé điểm. Theo `paper/main.tex:246–262` (mới hơn) và công thức tương thích tại `SPEC_CORE.md:160–175`.
3. `ke-hoach-danh-gia.tex`: thay nhãn “Tối ưu” bằng “Khả thi”, thay “kém tối ưu” (chưa được chứng minh) bằng “chất lượng hạn chế”; giữ phân bổ testcase 10/10/10.
4. `ke-hoach-danh-gia.tex`: mô tả thành phần công bằng đúng công thức `L_1=Σ_hω_hV_h+λ_Dμ+λ_Hν` ở phụ lục, bỏ mệnh đề “chặn trên tổng tiện ích”.
6. `phan1.tex` và `phan2.tex`: thu hẹp khẳng định về các công cụ phổ thông và mô hình doanh thu của thế hệ thứ tư vào phạm vi bằng chứng đang có.

## Còn chờ làm rõ (5, 7) — không sửa ngầm

5. **Đã xử lý.** `ket-luan.tex` đã sửa đúng phạm vi nguồn: đường bao `|O|≤10, D≤2`; chứng nhận tối ưu chỉ trong lớp lịch trình chính tắc khi liệt kê hoàn tất; tuyên bố vô nghiệm dựa vào cờ `metadata complete = true` của bộ liệt kê (checker kiểm tra tài liệu, không xác minh phép tính), riêng mâu thuẫn F8 checker tự chứng minh; F7 trên lịch chính tắc là đánh giá bảo thủ, không phải bằng chứng vô nghiệm. Kiểm chứng: `paper/main.tex:593–609, 779–796`, `SPEC_CORE.md:301–310`.
7. **Đã xử lý.** UC-03 gộp bốn bước hệ thống thành một bước 1, đánh số lại nhánh (1.1, 1.2, 2.1, 2.2) và ngoại lệ (đều tại bước 1); tạo chuyến mới chưa thêm điểm, bước 3 thêm đúng một lần. UC-07 bỏ cấm "không tự ý báo", chỉ còn cấm tự đổi lịch; bước 6 vẫn thông báo nhóm sau khi Trưởng nhóm áp dụng.

## Kiểm chứng

Build chính sau sửa ký hiệu: `latexmk -g -pdf -interaction=nonstopmode main.tex` thoát 0; `main.log` có 0 lỗi `!`, 0 undefined reference/citation; 3 Overfull (cùng số lượng ở các lượt build trước). Grep cấm chỉ còn “chân lý tuyệt đối” dùng theo nghĩa triết học, được ngoại lệ ở contract.
