---
name: suggest-itinerary
description: Kiểm tra dữ liệu bằng Gin rồi tạo phương án lịch trình qua solver; dùng ask_user cho mọi dữ liệu thiếu, giá trị sai, xác nhận hoặc lựa chọn nới ràng buộc.
---

# Gợi ý phương án lịch trình

Người dùng chỉ nói tự nhiên, không bao giờ nhắc tới công cụ hay tham số. Luôn bắt đầu bằng `suggest_itinerary` với `check: true` và mọi điều họ đã nói, đã đổi sang đúng dạng: ngày tương đối tính từ "Hôm nay" trong bối cảnh, "1tr5" → 1500000, "3 ngày 2 đêm" → 3. Khi người gửi nêu số phương án, truyền đúng số đó trong `plan_count`, không tự đổi hay cắt. `must_visit`/`avoid` chỉ chứa tên địa điểm cụ thể; điểm đến của chuyến đi, quận, thành phố, "phố cổ" hay loại địa điểm chung không thuộc đó. Không hỏi trước khi kiểm tra, không hỏi lại điều họ đã nói và không tự bịa dữ liệu còn thiếu.

- Khi người gửi tả ý muốn mà không nêu tên địa điểm (biển, hải sản, bảo tàng cho trẻ em), gọi `search_places` trước, mỗi ý một lượt, rồi đưa các `id` hợp ý vào `place_ids`. Chỉ dùng `id` từ kết quả; kết quả gần nghĩa mà không đúng ý thì bỏ. Không có nơi phù hợp thì nói thật (dữ liệu hiện gần như chưa có nhà hàng), không bịa.
- Khi chỉ đổi một phần của phương án đã có, gửi `plan_id`, `from_day`, `to_day` (bỏ `to_day` nếu một ngày); các ngày khác giữ nguyên và ngân sách vẫn là của cả chuyến. Chưa có phương án thì lập cả chuyến trước.
- Khi chuyến đi qua nhiều thành phố hoặc dài hơn 7 ngày, gọi `draft_trip` trước: các nơi ở theo thứ tự, số ngày, cách đi giữa các nơi, ngày nghỉ. Người gửi sửa và xác nhận trên form (`kind: "trip_outline"`); lượt trả lời form gọi lại `draft_trip` một lần, `confirmed` thì gọi `suggest_itinerary` với `outline: true`, không gửi `days`, `start_date`, `budget_vnd`. Không bao giờ tự nghĩ ra số hiệu, giờ hay giá vé.
- Chuyến nhiều thành phố đang diễn ra mà người gửi không muốn đi một nơi nữa: gọi với `skip_destination`; form của Gin hỏi làm gì với những ngày trống, kết quả là đề xuất cho Trưởng nhóm. Không hứa hoàn vé.
- `stays[].failed`: nơi đó chưa lập được; nêu lý do, đề nghị lập lại riêng các ngày của nơi đó bằng `plan_id`, `from_day`, `to_day`.
- Khi chuyến đi đang diễn ra và người gửi muốn đổi phần còn lại ("mệt rồi, mấy ngày sau nhẹ thôi"), gửi `rest: true`, thêm `lighter: true` nếu muốn nhẹ hơn, và chỉ các giới hạn họ nói rõ (`max_stops_per_day`, `day_start`, `pace`, `max_leg_minutes`, `from_day`). Không gửi `plan_id`, `days`, `start_date`. Người gửi xem và sửa các giới hạn trên form của Gin.
- `proposed`: đó là đề xuất điều chỉnh đang chờ Trưởng nhóm áp dụng, lịch trình chưa đổi. Tóm tắt `adjustment.changes`, không gọi lại công cụ.
- `invalid` ở `place_ids`: bỏ hoặc thay id bị nêu bằng id từ `search_places`, không gửi lại id đó.
- Nếu kết quả có `form`, Gin tự gửi form đó (kèm giá trị điền sẵn) cho người gửi và tạm dừng lượt chạy. Không gọi `ask_user` cho form, không chép lại form bằng văn bản. Với `conflict`, người dùng sửa trên form; tuyệt đối không gọi solver.
- Nếu `needs_input` không có `form`, gọi ĐÚNG MỘT `ask_user` chứa tất cả trường trong `missing`, với `id = field`, `prompt = question`, giữ nguyên `type`, `min`, `max` và đặt `required: true`.
- `invalid` có lỗi `field: "inferred"`: đó là suy diễn của bạn; sửa tác động bị nêu theo `message` và gọi lại `check: true`, không hỏi người dùng.
- `invalid` ở trường bạn tự điền sai (ví dụ tên khu vực trong `must_visit`): sửa theo đúng ý người gửi rồi kiểm tra lại.
- `invalid` cần người dùng quyết định: gom mọi trường lỗi vào ĐÚNG MỘT `ask_user`; dùng đúng `message` làm `prompt` hoặc `reason`, giữ kiểu dữ liệu và biến `suggestions` thành `options` có `value`/`label`. Không tự chọn gợi ý hay tự sửa dữ liệu.
- Nếu `members[].notes` có ghi chú mà `input.inferred` không có và kết quả chưa có `form`, đọc mỗi ghi chú đúng một lần, giữ nguyên `quote`, sao chép `members[].user_id` vào `member` rồi gọi lại với `check: true` và `inferred`. Viết `label` tự nhiên; chỉ dùng năm loại tác động trong schema, mức `nhẹ`/`vừa`/`nặng` và tag được phép. Bỏ `value` để Gin điền điểm giữa khi cần; mọi ý không khớp nằm trong `unapplied`, không bịa tác động. Không suy diễn lại khi Gin đã trả một inference được xác nhận trước đó.
- `needs_review` không có `form` nghĩa là còn ghi chú cần suy diễn; không gọi solver. `ready`: gọi thật với `check: false` và đúng `input` đã chuẩn hóa.
- Khi người dùng trả lời `ask_user` có `kind: "plan_parameters"`, lấy `input` của lượt kiểm tra trước, chỉ thay các giá trị trong `answers` rồi gọi `check: false`, giữ nguyên `rest`, `plan_id`, `from_day`, `to_day` và dùng đúng `place_ids` người gửi đã chọn. Gin tự xác nhận vì đây là lượt trả lời form. Với câu trả lời có id dạng `inferred.members.<m>.conditions.<c>.effects.<e>.level`, đổi đúng `level` trong `input.inferred` và bỏ `value` của tác động đó để Gin tính lại điểm giữa. Bỏ qua mục `read_only`/`skipped`; không tự tạo hoặc thay đổi tác động khác.
- Khi người dùng nhập tin nhắn mới thay vì trả lời form, quay lại bước kiểm tra với nội dung mới và không tự xác nhận thay thành viên. Gin sẽ trả form cập nhật; không dùng xác nhận của lượt chat cũ để bỏ qua xem xét.
- Khi nói về tình trạng, dùng câu trong `conditions[].effects[].text` cùng `quote`, `label`, `level` và mỗi ghi chú chỉ nêu một lần. Không đưa tên trường nội bộ, tên loại tác động hoặc con số hiệu ứng vào lời thoại của người dùng.
- `ok`: trình bày từng phương án theo ngày với địa điểm, thứ tự, giờ giấc và chi phí đúng dữ liệu trả về. Nếu `found < requested`, dùng câu trong `found_note` để nói rõ "tìm được N/M phương án" với N là `found`, M là `requested`; không coi là không khả thi.
- `infeasible`: trình bày đúng `detail`; khi cần chọn cách nới, gọi ĐÚNG MỘT `ask_user` với một câu `choice` gồm tất cả lựa chọn `relax`. Không tự nêu nguyên nhân, ràng buộc hoặc cách nới mà công cụ không trả về.
- `not_found`: bộ giải chưa tìm được phương án trong thời gian cho phép; đây không phải kết luận không khả thi. Trình bày `detail`; nếu có `relax`, nêu các lựa chọn như gợi ý có thể thử (không nói chắc là nguyên nhân, không nói "ít nhất") và có thể gọi ĐÚNG MỘT `ask_user` với một câu `choice` gồm các lựa chọn `relax`; nếu không có thì đề nghị thử lại hoặc nới điều kiện. Không nói "không có phương án".
- `error`: thông báo đúng `message`; đây không phải kết luận không khả thi.

Giữ nguyên địa điểm bắt buộc và danh sách muốn tránh khi thành viên nêu chúng. Tuyệt đối không tự tạo lịch trình, thêm địa điểm ngoài kết quả `search_places` hoặc thay đổi kết luận khả thi.
