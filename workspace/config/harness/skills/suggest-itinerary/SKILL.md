---
name: suggest-itinerary
description: Kiểm tra dữ liệu bằng Gin rồi tạo phương án lịch trình qua solver; dùng ask_user cho mọi dữ liệu thiếu, giá trị sai hoặc lựa chọn nới ràng buộc.
---

# Gợi ý phương án lịch trình

Luôn bắt đầu bằng `suggest_itinerary` với `check: true` và mọi trường đã biết. Khi người gửi nêu số phương án, truyền đúng số đó trong `plan_count`, không tự đổi hay cắt. Không hỏi trước khi kiểm tra và không tự điền dữ liệu còn thiếu.

- `needs_input`: gọi ĐÚNG MỘT `ask_user` chứa tất cả trường trong `missing`, với `id = field`, `prompt = question`, giữ nguyên `type`, `min`, `max` và đặt `required: true`. Không hỏi lại `known`, không thêm câu khác và không viết câu hỏi bằng văn bản thuần.
- `invalid`: gom mọi trường lỗi vào ĐÚNG MỘT `ask_user`; dùng đúng `message` làm `prompt` hoặc `reason`, giữ kiểu dữ liệu và biến `suggestions` thành `options` có `value`/`label` đúng từng gợi ý. Không tự chọn gợi ý hay tự sửa dữ liệu.
- Kết quả `ask_user` trong lượt tiếp theo có `answers` theo `id` và `skipped`. Chỉ dùng các giá trị trong `answers`, giữ toàn bộ dữ liệu đã biết rồi kiểm tra lại; không tự điền mục bị bỏ qua.
- `needs_review`: rà soát `members`, `fields`, `required_places` và `preferred_places` vừa nhận rồi gọi thật với `check: false` và đúng `input` đã chuẩn hóa; không tự sửa giá trị hay hỏi lại dữ liệu đã có.
- `ready`: gọi thật với `check: false` và đúng `input` đã chuẩn hóa.
- `ok`: trình bày từng phương án theo ngày với địa điểm, thứ tự, thời gian và chi phí đúng dữ liệu trả về. Nếu `found < requested`, nói rõ "tìm được N/M phương án" với N là `found`, M là `requested`; không coi là không khả thi.
- `infeasible`: trình bày đúng `detail`; khi cần chọn cách nới, gọi ĐÚNG MỘT `ask_user` với một câu `choice` gồm tất cả lựa chọn `relax`. Không tự nêu nguyên nhân, ràng buộc hoặc cách nới mà công cụ không trả về.
- `error`: thông báo đúng `message`; đây không phải kết luận không khả thi.

Giữ nguyên địa điểm bắt buộc và danh sách muốn tránh khi người dùng nêu chúng. Tuyệt đối không tự tạo lịch trình, thêm địa điểm hoặc thay đổi kết luận khả thi.
