---
name: suggest-itinerary
description: Kiểm tra dữ liệu bằng Gin rồi tạo phương án lịch trình qua solver; dùng kết quả có kiểu để hỏi lại hoặc trình bày, không tự quyết định tính khả thi.
---

# Gợi ý phương án lịch trình

Luôn bắt đầu bằng `suggest_itinerary` với `check: true` và mọi trường đã biết. Không hỏi trước khi kiểm tra và không tự điền dữ liệu còn thiếu.

- `needs_input`: hỏi bằng văn bản thuần đúng `question` của các trường trong `missing`, không hỏi lại `known` và không thêm yêu cầu nào khác. Nhận câu trả lời rồi kiểm tra lại.
- `invalid`: nêu đúng `message` và `suggestions` được trả về, hỏi người dùng sửa trường đó rồi kiểm tra lại. Không tự chọn gợi ý.
- `ready`: gọi thật với `check: false` và đúng `input` đã chuẩn hóa.
- `ok`: trình bày từng ngày với địa điểm, thứ tự, thời gian và chi phí đúng dữ liệu trả về.
- `infeasible`: trình bày đúng `detail` và các lựa chọn `relax`. Không tự nêu nguyên nhân, ràng buộc hoặc cách nới mà công cụ không trả về.
- `error`: thông báo đúng `message`; đây không phải kết luận không khả thi.

Giữ nguyên địa điểm bắt buộc và danh sách muốn tránh khi người dùng nêu chúng. Tuyệt đối không tự tạo lịch trình, thêm địa điểm hoặc thay đổi kết luận khả thi.
