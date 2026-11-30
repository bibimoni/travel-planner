# -*- coding: utf-8 -*-
"""Nguồn duy nhất cho danh sách endpoint của HarmoTrek.
Sinh ra report/Sections/thiet-ke-api-danh-sach.tex (liệt kê trong 5.3.7)
và report/Sections/phu-luc-api.tex (bảng chi tiết trong phụ lục).
Mô tả viết dạng văn bản thường; `...` được in bằng \\texttt.
"""
import re, sys, os

ORDER = ["POST", "SSE", "GET", "QUERY", "HEAD", "PUT", "PATCH", "DELETE", "OPTIONS"]

# (method, path, mô tả, UC, quyền)
P = []
def part(title, obj, routes, note=None):
    P.append((title, obj, routes, note))

part("Xác thực và phiên", "auth", [
    ("POST", "/auth/registrations", "Nhận email, mật khẩu, cờ đồng ý điều khoản và `invite_token` (nếu đến từ lời mời); gửi liên kết xác minh có thời hạn. Trả 202, chưa tạo tài khoản; 409 nếu email đã có mật khẩu; 422 nếu chưa đồng ý điều khoản.", "UC-01-0001", "Khách"),
    ("POST", "/auth/registrations/verification", "Nhận token xác minh; tạo tài khoản (hoặc gắn mật khẩu vào tài khoản chỉ có Google), ghi phiên bản điều khoản và thời điểm đồng ý, mở phiên. Trả 201; 410 nếu token hết hạn hoặc đã dùng.", "UC-01-0001", "Khách"),
    ("POST", "/auth/registrations/verification-emails", "Gửi lại liên kết xác minh. Luôn trả 202.", "UC-01-0001", "Khách"),
    ("POST", "/auth/sessions", "Đăng nhập bằng email và mật khẩu. Trả 201 kèm access token và refresh token trong cookie `HttpOnly`; 401 với thông báo chung; 403 nếu tài khoản bị khóa; 428 kèm `consent_token` nếu cần đồng ý phiên bản điều khoản mới.", "UC-01-0002", "Khách"),
    ("POST", "/auth/sessions/refresh", "Cấp access token mới từ refresh token. Trả 401 nếu phiên đã bị thu hồi hoặc tài khoản bị khóa.", "UC-01-0002", "Khách"),
    ("GET", "/auth/google", "Chuyển hướng 302 tới Google (OpenID Connect, có `state` và PKCE). Tham số `mode=login|link` và `return_to`.", "UC-01-0003, UC-01-0006", "Khách, TV"),
    ("GET", "/auth/google/callback", "Nhận mã từ Google. Với `login`: mở phiên, tự liên kết nếu email trùng tài khoản có mật khẩu, hoặc trả trạng thái chờ đồng ý điều khoản. Với `link`: gắn danh tính vào tài khoản đang đăng nhập; 409 nếu danh tính thuộc tài khoản khác.", "UC-01-0003, UC-01-0006", "Khách, TV"),
    ("POST", "/auth/terms-acceptances", "Ghi việc đồng ý điều khoản bằng `consent_token` (tài khoản Google mới hoặc phiên bản điều khoản mới), rồi mở phiên. Trả 201.", "UC-01-0002, UC-01-0003", "Khách"),
    ("POST", "/auth/password-resets", "Gửi email khôi phục có thời hạn. Luôn trả 202 để không lộ email nào đã đăng ký.", "UC-01-0004", "Khách"),
    ("POST", "/auth/password-resets/confirmation", "Nhận token khôi phục và mật khẩu mới; vô hiệu hóa token. Trả 204; 410 nếu token hết hạn; 422 nếu mật khẩu yếu (token vẫn còn hiệu lực).", "UC-01-0004", "Khách"),
    ("POST", "/matrix/login-token", "Cấp JWT sống khoảng 60 giây để ứng dụng khách đăng nhập Synapse bằng `org.matrix.login.jwt` (ADR-0002).", "UC-05-0004", "TV"),
    ("DELETE", "/auth/sessions/current", "Đăng xuất: thu hồi phiên của thiết bị hiện tại. Idempotent, gọi lại khi có mạng vẫn trả 204.", "UC-01-0005", "TV"),
])

part("Tài khoản của tôi", "me", [
    ("GET", "/me", "Thông tin tài khoản: tên hiển thị, số điện thoại, ảnh đại diện, cách đăng nhập đang có (mật khẩu, Google), vai trò quản trị.", "UC-02-0002", "TV"),
    ("GET", "/me/identities", "Các danh tính đăng nhập đã liên kết.", "UC-01-0006, UC-01-0007", "TV"),
    ("GET", "/me/sessions", "Các phiên đăng nhập theo thiết bị.", "UC-01-0008", "TV"),
    ("GET", "/me/preference-profile", "Hồ sơ sở thích dùng chung. Trả 404 nếu chưa thiết lập.", "UC-02-0001, UC-02-0003", "TV"),
    ("QUERY", "/me/preference-profile", "Tổng hợp các câu trả lời thành hồ sơ dự kiến để rà soát, không lưu.", "UC-02-0001", "TV"),
    ("HEAD", "/me", "Kiểm tra phiên còn hiệu lực mà không tải nội dung (200 hoặc 401).", "UC-01-0002", "TV"),
    ("PUT", "/me/avatar", "Tải ảnh đại diện (multipart). Trả 413 hoặc 415 nếu ảnh vượt giới hạn hoặc sai kiểu.", "UC-02-0002", "TV"),
    ("PUT", "/me/password", "Đổi mật khẩu (cần mật khẩu hiện tại) hoặc đặt mật khẩu cho tài khoản chỉ có Google. Thu hồi các phiên khác và gửi email báo thay đổi trong cùng giao dịch. Trả 204.", "UC-01-0008", "TV"),
    ("PUT", "/me/preference-profile", "Lưu hồ sơ sở thích (`status=draft|confirmed`), kèm thời điểm cập nhật. Không đổi yêu cầu cá nhân đã xác nhận ở các chuyến đi hiện có.", "UC-02-0001, UC-02-0003", "TV"),
    ("PATCH", "/me", "Sửa tên hiển thị và số điện thoại. Trả 422 kèm lỗi theo trường.", "UC-02-0002", "TV"),
    ("PATCH", "/me/preference-profile", "Sửa một số mục của hồ sơ sở thích.", "UC-02-0003", "TV"),
    ("DELETE", "/me/avatar", "Gỡ ảnh đại diện.", "UC-02-0002", "TV"),
    ("DELETE", "/me/identities/google", "Hủy liên kết Google ở phía HarmoTrek. Trả 409 nếu tài khoản chưa có mật khẩu.", "UC-01-0007", "TV"),
    ("DELETE", "/me/sessions/{session_id}", "Thu hồi một phiên trên thiết bị khác.", "UC-01-0008", "TV"),
])

part("Người dùng và bạn bè", "users, friends", [
    ("POST", "/me/friend-requests", "Gửi lời mời kết bạn (`recipient_id`), trạng thái đang chờ, thông báo cho người nhận. Trả 409 nếu đã là bạn hoặc đã có lời mời giữa hai người; nếu người kia đã gửi trước, 409 kèm mã lời mời để phản hồi; 422 nếu tự mời mình.", "UC-02-0004", "TV"),
    ("GET", "/users", "Tìm người dùng theo `q` (email hoặc tên tài khoản). Chỉ trả tên hiển thị, ảnh đại diện và trạng thái quan hệ; có giới hạn tốc độ.", "UC-02-0004, UC-04-0001", "TV"),
    ("GET", "/users/{user_id}", "Hồ sơ công khai tối thiểu của một người dùng.", "UC-02-0004", "TV"),
    ("GET", "/me/friends", "Danh sách bạn bè kèm thời điểm kết bạn.", "UC-02-0007", "TV"),
    ("GET", "/me/friend-requests", "Lời mời kết bạn đang chờ, lọc `direction=incoming|outgoing`.", "UC-02-0007", "TV"),
    ("PATCH", "/me/friend-requests/{request_id}", "Người nhận chấp nhận (`status=accepted`); ghi thời điểm và thông báo cho người gửi. Trả 410 nếu người gửi đã thu hồi.", "UC-02-0005", "Người nhận"),
    ("DELETE", "/me/friend-requests/{request_id}", "Người nhận từ chối hoặc người gửi thu hồi. Xóa hẳn bản ghi, không thông báo cho người gửi.", "UC-02-0005, UC-02-0007", "Người nhận, người gửi"),
    ("DELETE", "/me/friends/{user_id}", "Hủy kết bạn. Không thông báo, không ảnh hưởng chuyến đi chung.", "UC-02-0006", "TV"),
])

part("Chuyến đi", "trips", [
    ("POST", "/trips", "Tạo chuyến đi ở trạng thái đang lên kế hoạch cùng nhóm và hội thoại, người gọi là Trưởng nhóm, trong một giao dịch. Thân yêu cầu nhận một trong các dạng: `name`, `description` (tạo theo biểu mẫu); `initial_prompt` (tạo nhanh, trả kèm `system_request_id`); `from_reference_trip_id` (tạo từ chuyến đi tham khảo, kèm một phương án đã giữ). Tùy chọn `reinvite_from_trip_id` và `recipient_ids`. Trả 201; 410 nếu chuyến đi tham khảo đã bị gỡ.", "UC-05-0001, UC-05-0002, UC-09-0005", "TV"),
    ("SSE", "/trips/{trip_id}/events", "Luồng sự kiện mức chuyến đi cho thành viên: `trip.updated`, `trip.status_changed`, `member.*`, `poll.*`, `plan.kept`, `itinerary.updated`, `adjustment.*`, `ledger.*`. Hỗ trợ `Last-Event-ID`. Server đóng luồng ngay khi người gọi bị loại khỏi nhóm.", "UC-03-0001, UC-05-0012", "TV"),
    ("GET", "/trips", "Các chuyến đi người gọi là thành viên, gồm cả chuyến đi đã kết thúc. Lọc `status`, `archived`, `q`; phân trang bằng `cursor`.", "UC-05-0003", "TV"),
    ("GET", "/trips/{trip_id}", "Chi tiết chuyến đi, vai trò và các quyền của người gọi (`capabilities`), cờ chỉ đọc. Trả kèm `ETag`.", "UC-05-0003", "TV"),
    ("HEAD", "/trips/{trip_id}", "Kiểm tra quyền truy cập và `ETag` mà không tải nội dung.", "UC-05-0003", "TV"),
    ("PUT", "/trips/{trip_id}/archive", "Lưu trữ chuyến đi, khóa nhóm và hội thoại ở chế độ chỉ đọc. Idempotent. Trả 409 nếu chuyến đi chưa kết thúc, sổ chi tiêu chưa quyết toán hoặc còn khoản nợ.", "UC-03-0006", "TN"),
    ("PATCH", "/trips/{trip_id}", "Sửa tên và mô tả. Bắt buộc `If-Match`; trả 412 kèm bản mới nhất nếu người khác vừa lưu.", "UC-03-0001", "PN"),
    ("PATCH", "/trips/{trip_id}/status", "Kết thúc chuyến đi (`status=ended`): dừng theo dõi, chuyển đề xuất điều chỉnh đang chờ sang hết hiệu lực, thông báo và đăng tin nhắn hệ thống. Trả 409 nếu đã kết thúc.", "UC-08-0006", "TN"),
])

part("Thành viên nhóm", "members", [
    ("GET", "/trips/{trip_id}/members", "Thành viên kèm vai trò; mỗi người chỉ hiện các trường đã chọn chia sẻ.", "UC-03-0002", "TV"),
    ("GET", "/trips/{trip_id}/members/{user_id}", "Thông tin một thành viên trong phạm vi được chia sẻ.", "UC-03-0002", "TV"),
    ("GET", "/trips/{trip_id}/member-candidates", "Người có thể mời: `source=friends|previous_trips|search`, kèm cờ đã là thành viên hoặc đang có lời mời.", "UC-04-0001, UC-05-0002", "PN"),
    ("PATCH", "/trips/{trip_id}/members/{user_id}", "Đổi vai trò (`role=deputy|member`), hoặc chuyển Trưởng nhóm (`role=leader`, người chuyển thành Phó nhóm) trong một giao dịch. Thông báo cho người được đổi vai trò.", "UC-03-0005", "TN"),
    ("DELETE", "/trips/{trip_id}/members/me", "Rời nhóm. Trả 409 nếu người gọi là Trưởng nhóm và nhóm còn người khác. Khoản chi và khoản nợ vẫn giữ trong sổ.", "UC-03-0003", "TV"),
    ("DELETE", "/trips/{trip_id}/members/{user_id}", "Loại thành viên và thông báo cho người đó. Phó nhóm chỉ loại được thành viên thường (403 với Trưởng nhóm hoặc Phó nhóm khác).", "UC-03-0004", "PN"),
])

part("Lời mời", "invitations", [
    ("POST", "/trips/{trip_id}/invitations", "Tạo một lời mời gửi tới nhiều người (`recipient_ids`). Trả 201 kèm kết quả từng người: `created`, `skipped_pending`, `skipped_member`. Trả 409 nếu nhóm đã đủ số thành viên tối đa hoặc mọi người nhận đều bị bỏ qua.", "UC-04-0001", "PN"),
    ("POST", "/trips/{trip_id}/invite-link", "Tạo liên kết mời mới; liên kết cũ bị thu hồi. Trả 201 kèm URL.", "UC-04-0002", "PN"),
    ("POST", "/invite-links/{token}/memberships", "Tham gia nhóm qua liên kết hoặc mã QR. Trả 201; 200 nếu đã là thành viên; 410 nếu liên kết hết hạn hoặc bị thu hồi; 409 nếu nhóm đã đủ người.", "UC-04-0003", "TV"),
    ("GET", "/trips/{trip_id}/invitations", "Lời mời của chuyến đi, lọc `status`, kèm trạng thái từng người nhận.", "UC-04-0004", "PN"),
    ("GET", "/trips/{trip_id}/invitations/{invitation_id}", "Chi tiết một lời mời.", "UC-04-0004", "PN"),
    ("GET", "/trips/{trip_id}/invite-link", "Liên kết mời đang hiệu lực. Trả 404 nếu chưa có hoặc đã hết hạn.", "UC-04-0002", "PN"),
    ("GET", "/trips/{trip_id}/invite-link/qr", "Mã QR của liên kết mời (`image/png` hoặc `image/svg+xml`).", "UC-04-0002", "PN"),
    ("GET", "/invite-links/{token}", "Xem trước chuyến đi và người mời. Không cần đăng nhập, chỉ trả thông tin tối thiểu để Khách đăng ký hoặc đăng nhập rồi quay lại.", "UC-04-0003", "Khách"),
    ("GET", "/me/invitations", "Lời mời vào chuyến đi mà người gọi đã nhận.", "UC-04-0003", "TV"),
    ("GET", "/me/invitations/{invitation_id}", "Thông tin chuyến đi được mời và người mời.", "UC-04-0003", "Người nhận"),
    ("PATCH", "/trips/{trip_id}/invitations/{invitation_id}", "Thu hồi lời mời (`status=revoked`); giữ bản ghi, báo cho người nhận còn đang chờ. Trả 409 nếu không còn ai đang chờ hoặc lời mời đã hết hạn.", "UC-04-0004", "PN"),
    ("PATCH", "/me/invitations/{invitation_id}", "Chấp nhận hoặc từ chối (`response=accepted|declined`) cho riêng người gọi. Trả 410 nếu lời mời hết hạn hoặc bị thu hồi; 409 nếu nhóm đã đủ người.", "UC-04-0003", "Người nhận"),
    ("DELETE", "/trips/{trip_id}/invite-link", "Thu hồi liên kết mời đang hiệu lực.", "UC-04-0002", "PN"),
])

part("Hội thoại và tham chiếu", "conversation", [
    ("GET", "/trips/{trip_id}/conversation", "Thông tin hội thoại: `room_id` của Matrix, cờ chỉ đọc, giới hạn độ dài tin nhắn và tệp đính kèm.", "UC-05-0003, UC-05-0004", "TV"),
    ("GET", "/trips/{trip_id}/conversation/timeline", "Các mục do Gin API quản lý trong lịch sử hội thoại: tin nhắn hệ thống, kết quả đã công bố, và yêu cầu riêng của chính người gọi. Phân trang `before`, `limit`; ứng dụng khách trộn với dòng thời gian Matrix.", "UC-05-0006", "TV"),
    ("GET", "/trips/{trip_id}/reference-suggestions", "Gợi ý tham chiếu theo `symbol` và `q`: `@` thành viên (và HarmoTrek), `#` địa điểm, `!` phương án đã giữ của chuyến đi này.", "UC-05-0005", "TV"),
    ("QUERY", "/trips/{trip_id}/conversation/timeline", "Tìm theo từ khóa trong phạm vi người gọi được xem.", "UC-05-0006", "TV"),
    ("QUERY", "/trips/{trip_id}/references", "Giải danh sách tham chiếu trong tin nhắn thành tên hiển thị và trạng thái khả dụng; đối tượng đã xóa trả `available=false`.", "UC-05-0005, UC-05-0006", "TV"),
], note="Gửi, sửa, xóa, trả lời tin nhắn và đính kèm tệp đi thẳng tới Synapse qua Matrix Client-Server API, không qua Gin API (Bảng~\\ref{tab:api-matrix}).")

part("Yêu cầu hệ thống", "system-requests", [
    ("POST", "/trips/{trip_id}/system-requests", "Gửi yêu cầu tới hệ thống (`content` hoặc slash command, `visibility=private|public`, `source_message_id` khi hỏi công khai bằng @HarmoTrek). Trả 202 kèm `Location`; nhận `Idempotency-Key`. Trả 409 nếu hội thoại đang chỉ đọc.", "UC-05-0007", "TV"),
    ("POST", "/trips/{trip_id}/system-requests/{request_id}/replies", "Trả lời câu hỏi làm rõ hoặc xác nhận bản diễn giải; hệ thống xử lý tiếp. Trả 202.", "UC-05-0007, UC-05-0008", "Chủ"),
    ("POST", "/trips/{trip_id}/system-requests/{request_id}/retries", "Thử lại trên nội dung gốc; tạo một lượt xử lý mới. Trả 202.", "UC-05-0007", "Chủ"),
    ("SSE", "/trips/{trip_id}/system-requests/{request_id}/events", "Luồng xử lý gửi riêng cho người yêu cầu: `accepted`, `stage`, `delta` (từng đoạn câu trả lời), `clarification`, `result`, `error`, `cancelled`, `done`.", "UC-05-0007", "Chủ"),
    ("GET", "/trips/{trip_id}/system-requests", "Các yêu cầu của chính người gọi trong chuyến đi, lọc `status`.", "UC-05-0007", "TV"),
    ("GET", "/trips/{trip_id}/system-requests/{request_id}", "Yêu cầu và kết quả đã lưu: câu trả lời kèm nguồn, danh sách địa điểm, bản diễn giải, giải thích xung đột hoặc câu hỏi làm rõ. Yêu cầu riêng tư chỉ chủ sở hữu xem được.", "UC-05-0007", "Chủ"),
    ("PATCH", "/trips/{trip_id}/system-requests/{request_id}", "Hủy (`status=cancelled`). Nếu yêu cầu đã hoàn tất trước khi lệnh hủy tới, trả 409 kèm kết quả.", "UC-05-0007", "Chủ"),
])

part("Yêu cầu cá nhân", "requirements", [
    ("GET", "/trips/{trip_id}/requirements", "Trạng thái khai báo của từng thành viên (chưa khai, nháp, đã xác nhận) và các trường người đó chia sẻ.", "UC-05-0010", "TV"),
    ("GET", "/trips/{trip_id}/requirements/me", "Bản khai hiện có của người gọi, hoặc giá trị nạp sẵn từ hồ sơ sở thích dùng chung.", "UC-05-0008, UC-05-0009", "TV"),
    ("GET", "/trips/{trip_id}/requirements/me/places", "Các địa điểm người gọi đã chọn cùng mức ưu tiên hoặc bắt buộc.", "UC-06-0004", "TV"),
    ("QUERY", "/trips/{trip_id}/requirements/me", "Diễn giải lời mô tả tự do hoặc phần thay đổi thành giá trị có cấu trúc để xem lại, không lưu. Có thể trả câu hỏi làm rõ.", "UC-05-0008, UC-05-0009", "TV"),
    ("PUT", "/trips/{trip_id}/requirements/me", "Lưu bản khai (`status=draft|confirmed`) kèm mức chia sẻ từng trường, thay bản trước của chuyến đi này. Trả 422 kèm lỗi theo trường; 409 nếu chuyến đi đã kết thúc.", "UC-05-0008, UC-05-0009", "TV"),
    ("PUT", "/trips/{trip_id}/requirements/me/places/{place_id}", "Chọn địa điểm hoặc đổi mức (`level=priority|mandatory`), giữ nguyên mức chia sẻ của trường. Trả 409 nếu địa điểm ngừng hoạt động.", "UC-06-0003", "TV"),
    ("PATCH", "/trips/{trip_id}/requirements/me", "Sửa một phần: đổi giá trị, xóa trường, hoặc chỉ đổi mức chia sẻ.", "UC-05-0009", "TV"),
    ("DELETE", "/trips/{trip_id}/requirements/me/places/{place_id}", "Bỏ địa điểm đã chọn; áp dụng từ lần lập lịch sau. Idempotent.", "UC-06-0004", "TV"),
])

part("Bình chọn", "polls", [
    ("POST", "/trips/{trip_id}/polls", "Tạo bình chọn: câu hỏi, ít nhất hai lựa chọn, cờ nhiều đáp án, tham chiếu tùy chọn, `closes_at`, `status=draft|open`. Trả 422 nếu thiếu câu hỏi hoặc chưa đủ hai lựa chọn.", "UC-05-0011", "TV"),
    ("POST", "/trips/{trip_id}/polls/{poll_id}/options", "Thêm lựa chọn. Trả 409 nếu trùng hoặc bình chọn đã đóng.", "UC-05-0012", "TV"),
    ("GET", "/trips/{trip_id}/polls", "Các bình chọn của hội thoại, lọc `status`. Bản nháp chỉ hiện với người tạo.", "UC-05-0011", "TV"),
    ("GET", "/trips/{trip_id}/polls/{poll_id}", "Bình chọn kèm số người chọn từng lựa chọn và lựa chọn hiện tại của người gọi.", "UC-05-0012", "TV"),
    ("PUT", "/trips/{trip_id}/polls/{poll_id}/votes/me", "Đặt toàn bộ lựa chọn của người gọi (`option_ids`). Với bình chọn một đáp án, lựa chọn mới thay lựa chọn cũ. Trả 409 nếu bình chọn đã đóng.", "UC-05-0012", "TV"),
    ("PUT", "/trips/{trip_id}/polls/{poll_id}/result-message", "Đăng lại tin nhắn kết quả khi lần đăng trước lỗi. Idempotent.", "UC-05-0013", "Chủ, PN"),
    ("PATCH", "/trips/{trip_id}/polls/{poll_id}", "Mở bản nháp (`status=open`) hoặc đóng (`status=closed`). Khi đóng, đăng tin nhắn hệ thống tóm tắt kết quả. Trả 409 nếu đã đóng.", "UC-05-0011, UC-05-0013", "Chủ, PN"),
    ("DELETE", "/trips/{trip_id}/polls/{poll_id}/votes/me", "Rút phiếu khi bình chọn còn mở.", "UC-05-0012", "TV"),
    ("DELETE", "/trips/{trip_id}/polls/{poll_id}/options/{option_id}", "Xóa lựa chọn chưa có phiếu. Trả 409 nếu đã có phiếu.", "UC-05-0012", "Chủ"),
])

part("Thông báo", "notifications", [
    ("SSE", "/me/notifications/events", "Luồng `notification.created` và `unread_count` cho tài khoản đang đăng nhập.", "UC-05-0014", "TV"),
    ("GET", "/me/notifications", "Thông báo của người gọi, mới nhất trước; lọc `unread`, phân trang `cursor`.", "UC-05-0014", "TV"),
    ("HEAD", "/me/notifications", "Số thông báo chưa đọc trong header `X-Unread-Count`, dùng cho huy hiệu.", "UC-05-0014", "TV"),
    ("PATCH", "/me/notifications", "Đánh dấu đã đọc theo bộ lọc, ví dụ mọi thông báo của một hội thoại khi người dùng mở hội thoại đó.", "UC-05-0014", "TV"),
    ("PATCH", "/me/notifications/{notification_id}", "Đánh dấu một thông báo đã đọc khi người dùng mở nó.", "UC-05-0014", "TV"),
])

part("Địa điểm", "places", [
    ("POST", "/trips/{trip_id}/place-recommendations", "Xếp hạng gợi ý địa điểm theo hồ sơ và ràng buộc của nhóm (hoặc yêu cầu cá nhân nếu nhóm một người), có thể kèm ràng buộc thêm. Lưu thành một yêu cầu hệ thống của người hỏi; trả 202 kèm `system_request_id` để theo dõi qua SSE. Trả 422 nếu chưa có hồ sơ lẫn yêu cầu cá nhân.", "UC-06-0001", "TV"),
    ("GET", "/places", "Tìm địa điểm đơn giản theo `q`, `type`, `near`, phân trang `cursor`.", "UC-06-0002, UC-11-0007", "TV"),
    ("GET", "/places/{place_id}", "Chi tiết địa điểm, nguồn và thời điểm cập nhật từng trường, trạng thái xác minh. Kèm `trip_id` thì thêm mức phù hợp với nhóm và mức đã chọn của người gọi.", "UC-06-0002", "TV"),
    ("GET", "/places/{place_id}/revisions", "Lịch sử phiên bản của địa điểm.", "UC-06-0002", "TV"),
    ("GET", "/places/{place_id}/review-summary", "Ba thẻ tóm tắt đánh giá, kèm số bài, khoảng thời gian và cảnh báo khi mẫu ít.", "UC-06-0002", "TV"),
    ("GET", "/places/{place_id}/cover-photo", "Chuyển hướng 302 tới URL có chữ ký của ảnh đặc trưng trong SeaweedFS.", "UC-06-0002", "TV"),
    ("GET", "/trips/{trip_id}/place-recommendations/{recommendation_id}", "Đọc lại danh sách gợi ý đã lưu, kèm lý do xếp hạng, nguồn và thời điểm dữ liệu.", "UC-06-0001", "Chủ"),
    ("QUERY", "/places", "Tìm nâng cao: vùng bản đồ, nhiều loại địa điểm, mở cửa vào một thời điểm, khoảng cách tới một tọa độ. Tọa độ của thiết bị chỉ dùng cho yêu cầu này, không lưu.", "UC-06-0001, UC-11-0007", "TV"),
    ("HEAD", "/places/{place_id}", "Kiểm tra địa điểm còn tồn tại và `ETag`.", "UC-06-0002", "TV"),
])

part("Phương án lịch trình", "plans", [
    ("POST", "/trips/{trip_id}/plan-generations", "Yêu cầu gợi ý phương án, có thể kèm ràng buộc chỉ cho lần này. Đẩy tác vụ vào hàng đợi Redis cho Rust worker. Trả 202; 409 nếu chuyến đi đã kết thúc.", "UC-07-0001", "TV"),
    ("POST", "/trips/{trip_id}/plans", "Giữ một hoặc nhiều phương án được gợi ý (`candidate_ids`, tên tùy chọn); đăng tin nhắn hệ thống có tham chiếu. Trả 201; 409 nếu người gọi đã giữ phương án đó.", "UC-07-0002, UC-09-0005", "TV"),
    ("SSE", "/trips/{trip_id}/plan-generations/{generation_id}/events", "Tiến trình gửi riêng cho người yêu cầu: `queued`, `stage`, `candidate_verified`, `infeasible` (kèm giải thích), `completed`, `error`, `cancelled`.", "UC-07-0001", "Chủ"),
    ("GET", "/trips/{trip_id}/planning-inputs", "Tham số hiện hành trong phạm vi được chia sẻ: thành viên được tính và trạng thái khai báo, khoảng thời gian, ngân sách, địa điểm đã chọn.", "UC-07-0001", "TV"),
    ("GET", "/trips/{trip_id}/plan-generations/{generation_id}", "Trạng thái lượt gợi ý và các phương án đã qua kiểm tra, hoặc giải thích vì sao không lập được.", "UC-07-0001", "Chủ"),
    ("GET", "/trips/{trip_id}/plan-generations/{generation_id}/candidates/{candidate_id}", "Chi tiết một phương án được gợi ý nhưng chưa giữ.", "UC-07-0004", "Chủ"),
    ("GET", "/trips/{trip_id}/plans", "Các phương án đã giữ của chuyến đi.", "UC-07-0002, UC-07-0005", "TV"),
    ("GET", "/trips/{trip_id}/plans/{plan_id}", "Tổng quan phương án: số ngày, chi phí dự kiến, mức đáp ứng của từng thành viên tính theo yêu cầu hiện tại trong phạm vi chia sẻ.", "UC-07-0004", "TV"),
    ("GET", "/trips/{trip_id}/plans/{plan_id}/days/{day_index}", "Một ngày của phương án: địa điểm theo thứ tự, chặng di chuyển, giờ đến, giờ rời, chi phí dự kiến.", "UC-07-0004", "TV"),
    ("GET", "/trips/{trip_id}/plans/{plan_id}/validation", "Kiểm tra lại phương án theo dữ liệu hiện tại trước khi chốt, không lưu.", "UC-07-0006", "TN"),
    ("GET", "/trips/{trip_id}/plan-comparisons", "So sánh hai phương án đã giữ (`left`, `right`, `day`): địa điểm chỉ có ở một bên, chênh lệch thời gian, chi phí và mức đáp ứng.", "UC-07-0005", "TV"),
    ("PUT", "/trips/{trip_id}/plan-generations/{generation_id}/announcement", "Báo cho nhóm có phương án mới bằng tin nhắn hệ thống, không chép nội dung riêng. Idempotent.", "UC-07-0001", "Chủ"),
    ("PATCH", "/trips/{trip_id}/plan-generations/{generation_id}", "Hủy lượt gợi ý (`status=cancelled`).", "UC-07-0001", "Chủ"),
    ("DELETE", "/trips/{trip_id}/plans/{plan_id}", "Xóa mềm phương án đã giữ; tham chiếu cũ hiện là không còn. Báo chủ sở hữu nếu người xóa là Phó nhóm hoặc Trưởng nhóm. Trả 409 nếu phương án đang là lịch trình có hiệu lực.", "UC-07-0003", "Chủ, PN"),
])

part("Lịch trình đang có hiệu lực và theo dõi", "itinerary", [
    ("GET", "/trips/{trip_id}/itinerary", "Lịch trình đang có hiệu lực, kèm `ETag`.", "UC-08-0001", "TV"),
    ("GET", "/trips/{trip_id}/itinerary/days/{day_index}", "Một ngày của lịch trình đang có hiệu lực.", "UC-08-0001", "TV"),
    ("GET", "/trips/{trip_id}/itinerary/calendar", "Xuất lịch trình dạng iCalendar (`text/calendar`, tải về tệp .ics).", "UC-08-0005", "TV"),
    ("GET", "/me/tracking-settings", "Cấu hình theo dõi: GPS, gợi ý, thời gian nhắc trước, bán kính chấp nhận được. Trả giá trị mặc định nếu chưa lưu.", "UC-08-0002", "TV"),
    ("QUERY", "/trips/{trip_id}/progress", "Gửi thời điểm và vị trí (tùy chọn) để nhận điểm kế tiếp, mức sớm hay trễ và các chặng. Vị trí không được lưu hay chia sẻ.", "UC-08-0001", "TV"),
    ("HEAD", "/trips/{trip_id}/itinerary", "Lấy `ETag` để biết lịch trình vừa thay đổi mà không tải lại.", "UC-08-0001", "TV"),
    ("PUT", "/trips/{trip_id}/itinerary", "Chốt một phương án đã giữ (`plan_id`) thành lịch trình đang có hiệu lực; chuyển chuyến đi sang chưa bắt đầu hoặc đang diễn ra, đăng tin nhắn hệ thống và thông báo. Trả 409 nếu chuyến đi không còn đang lên kế hoạch hoặc phương án không qua kiểm tra lại.", "UC-07-0006", "TN"),
    ("PUT", "/trips/{trip_id}/check-ins/{item_id}", "Ghi câu trả lời “đã tới chưa” khi tín hiệu vị trí không ổn định; dùng cho tới khi có tín hiệu mới.", "UC-08-0001", "TV"),
    ("PUT", "/me/tracking-settings", "Lưu cấu hình theo dõi. Trả 422 nếu giá trị ngoài phạm vi.", "UC-08-0002", "TV"),
    ("DELETE", "/me/tracking-settings", "Đặt lại cấu hình về mặc định.", "UC-08-0002", "TV"),
])

part("Đề xuất điều chỉnh", "adjustments", [
    ("POST", "/trips/{trip_id}/adjustments", "Gửi lý do và điều muốn đổi, kèm thời điểm và sự kiện đang diễn ra. Tạo bản nháp riêng và tác vụ lập phương án điều chỉnh cho phần chặng còn lại. Trả 202; 409 nếu chuyến đi không đang diễn ra.", "UC-08-0003", "TV"),
    ("SSE", "/trips/{trip_id}/adjustments/{adjustment_id}/events", "Tiến trình gửi riêng cho người gửi: `stage`, `clarification`, `plan_ready` (kèm khác biệt), `infeasible`, `error`, `cancelled`.", "UC-08-0003", "Chủ"),
    ("GET", "/trips/{trip_id}/adjustments", "Đề xuất của chuyến đi, lọc `status` (chờ áp dụng, đã áp dụng, hết hiệu lực).", "UC-08-0004", "TV"),
    ("GET", "/trips/{trip_id}/adjustments/{adjustment_id}", "Lý do, phạm vi ảnh hưởng và khác biệt so với lịch trình hiện hành.", "UC-08-0003, UC-08-0004", "TV"),
    ("GET", "/trips/{trip_id}/adjustments/{adjustment_id}/validation", "Kiểm tra lại phương án điều chỉnh theo dữ liệu và giờ hiện tại, không lưu.", "UC-08-0004", "TN"),
    ("PUT", "/trips/{trip_id}/adjustments/{adjustment_id}/announcement", "Đăng lại tin nhắn hệ thống của đề xuất khi lần đăng trước lỗi. Idempotent.", "UC-08-0003", "Chủ"),
    ("PATCH", "/trips/{trip_id}/adjustments/{adjustment_id}", "Người gửi đăng bản nháp (`status=pending`); Trưởng nhóm áp dụng (`status=applied`, bắt buộc `If-Match`): thay phần chặng còn lại, chuyển các đề xuất khác sang hết hiệu lực, ghi người và thời điểm áp dụng. Trả 409 nếu đề xuất hết hiệu lực hoặc không qua kiểm tra lại.", "UC-08-0003, UC-08-0004", "Chủ, TN"),
    ("DELETE", "/trips/{trip_id}/adjustments/{adjustment_id}", "Hủy bản nháp chưa đăng và tác vụ đang chạy; không lưu gì.", "UC-08-0003", "Chủ"),
])

part("Chuyến đi tham khảo", "reference-trips", [
    ("POST", "/reference-trips", "Đăng chuyến đi tham khảo (`trip_id`, tên, mô tả, `topic_ids`) từ ảnh chụp lịch trình lúc đăng; thông báo cho thành viên. Trả 409 kèm liên kết nếu chuyến đi đã có bản đang công khai.", "UC-09-0002", "TN"),
    ("GET", "/reference-trip-topics", "Danh sách chủ đề để gắn và lọc.", "UC-09-0002, UC-09-0004", "TV"),
    ("GET", "/trips/{trip_id}/reference-trip-preview", "Bản xem trước: tên, mô tả, địa điểm theo thứ tự, thời gian, và các thông tin cá nhân bị loại trừ.", "UC-09-0002", "TN"),
    ("GET", "/reference-trips", "Chuyến đi tham khảo đang công khai, lọc `topic`, `place_id`, `q`, phân trang `cursor`.", "UC-09-0004", "TV"),
    ("GET", "/reference-trips/{reference_trip_id}", "Lịch trình theo từng ngày: địa điểm, thứ tự, thời gian. Trả 410 nếu đã bị gỡ.", "UC-09-0004", "TV"),
    ("GET", "/me/reference-trips", "Chuyến đi tham khảo do người gọi đăng.", "UC-09-0003", "TV"),
    ("QUERY", "/reference-trips", "Lọc kết hợp nhiều chủ đề, nhiều địa điểm và số ngày.", "UC-09-0004", "TV"),
    ("DELETE", "/reference-trips/{reference_trip_id}", "Tác giả gỡ: đánh dấu đã gỡ, ghi người và thời điểm gỡ. Chuyến đi gốc và chuyến đi đã tạo từ nó không đổi. Trả 410 nếu đã bị gỡ.", "UC-09-0003", "Chủ"),
])

part("Đề xuất địa điểm", "place-proposals", [
    ("POST", "/place-proposals", "Gửi đề xuất (multipart): tên, vị trí, địa chỉ, loại, một ảnh bắt buộc, các trường tùy chọn. Trả 201 ở trạng thái chờ duyệt; 409 kèm liên kết nếu trùng một đề xuất đang chờ; 413 hoặc 415 nếu ảnh không hợp lệ.", "UC-09-0001", "TV"),
    ("GET", "/me/place-proposals", "Đề xuất của người gọi, kèm trạng thái và lý do.", "UC-09-0001", "TV"),
    ("GET", "/place-proposals/{proposal_id}", "Chi tiết một đề xuất.", "UC-09-0001", "Chủ, BA"),
    ("PUT", "/place-proposals/{proposal_id}", "Gửi lại đề xuất đã sửa khi ở trạng thái cần bổ sung; quay về chờ duyệt.", "UC-09-0001", "Chủ"),
    ("DELETE", "/place-proposals/{proposal_id}", "Rút đề xuất khi còn chờ duyệt.", "UC-09-0001", "Chủ"),
])

part("Sổ chi tiêu và khoản chi", "ledger, expenses", [
    ("POST", "/trips/{trip_id}/expenses", "Ghi khoản chi: số tiền (VND), nội dung, danh mục, thời điểm, người trả, người được chia, cách chia, món, địa điểm hoặc tên tự do, ảnh hóa đơn. Bắt buộc `Idempotency-Key`. Trả 201; 422 kèm chênh lệch nếu tổng phần không khớp; 409 nếu sổ đã quyết toán.", "UC-11-0004, UC-11-0005, UC-11-0007", "TV"),
    ("POST", "/trips/{trip_id}/receipt-photos", "Tải ảnh hóa đơn lên trước khi lưu khoản chi. Trả 201; 413 hoặc 415 nếu không hợp lệ.", "UC-11-0006", "TV"),
    ("POST", "/trips/{trip_id}/receipt-photos/{photo_id}/extractions", "Đọc ảnh hóa đơn bằng AI để gợi ý tổng tiền, cửa hàng, thời điểm và các món. Trả 202.", "UC-11-0006", "TV"),
    ("SSE", "/trips/{trip_id}/receipt-photos/{photo_id}/extractions/{extraction_id}/events", "Tiến trình đọc hóa đơn: `stage`, `suggestions`, `unreadable`, `error`, `cancelled`.", "UC-11-0006", "Chủ"),
    ("GET", "/trips/{trip_id}/ledger", "Tổng chi của nhóm, phần của người gọi, số dư quỹ, số dư tạm tính của từng thành viên, trạng thái và phiên bản của sổ.", "UC-11-0010", "TV"),
    ("GET", "/trips/{trip_id}/ledger/breakdowns", "Tổng theo `by=category|place`; nhóm theo địa điểm dùng được trên bản đồ.", "UC-11-0010", "TV"),
    ("GET", "/trips/{trip_id}/expenses", "Khoản chi theo thời gian, lọc `date`, `category`, `payer_id`, `participant_id`, `place_id`, phân trang `cursor`.", "UC-11-0010", "TV"),
    ("GET", "/trips/{trip_id}/expenses/{expense_id}", "Chi tiết khoản chi: phần từng người, món, ảnh hóa đơn; kèm `ETag`.", "UC-11-0010", "TV"),
    ("GET", "/trips/{trip_id}/expenses/{expense_id}/history", "Lịch sử thay đổi: các phiên bản cũ, người sửa hoặc xóa và thời điểm.", "UC-11-0008, UC-11-0010", "TV"),
    ("GET", "/trips/{trip_id}/expenses/{expense_id}/deletion-impact", "Số dư của từng người sẽ thay đổi thế nào nếu xóa khoản chi.", "UC-11-0009", "Chủ, TN"),
    ("GET", "/trips/{trip_id}/expense-place-suggestions", "Địa điểm của lịch trình trong ngày của khoản chi, địa điểm có giờ gần `at` nhất lên đầu.", "UC-11-0007", "TV"),
    ("GET", "/trips/{trip_id}/receipt-photos/{photo_id}", "Chuyển hướng 302 tới URL có chữ ký của ảnh hóa đơn; chỉ thành viên chuyến đi.", "UC-11-0006, UC-11-0010", "TV"),
    ("QUERY", "/trips/{trip_id}/expenses", "Lọc kết hợp nhiều giá trị cho mỗi tiêu chí.", "UC-11-0010", "TV"),
    ("QUERY", "/trips/{trip_id}/expense-splits", "Tính phần của từng người theo cách chia (đều, số tiền, số phần, theo món kèm thuế, phí, giảm giá), làm tròn đến đồng; trả chênh lệch so với số tiền, không lưu.", "UC-11-0004, UC-11-0005, UC-11-0008", "TV"),
    ("PUT", "/trips/{trip_id}/expenses/{expense_id}/restoration", "Hoàn tác việc xóa trong khoảng thời gian cho phép; ghi vào lịch sử thay đổi.", "UC-11-0009", "Chủ, TN"),
    ("PATCH", "/trips/{trip_id}/expenses/{expense_id}", "Sửa khoản chi, bắt buộc `If-Match`; lưu bản cũ vào lịch sử, thông báo cho người có phần thay đổi. Trả 412 kèm bản mới nhất nếu người khác vừa sửa; 409 nếu sổ đã quyết toán.", "UC-11-0008", "Chủ, TN"),
    ("PATCH", "/trips/{trip_id}/receipt-photos/{photo_id}/extractions/{extraction_id}", "Hủy việc đọc hóa đơn (`status=cancelled`); ảnh vẫn được giữ.", "UC-11-0006", "Chủ"),
    ("DELETE", "/trips/{trip_id}/expenses/{expense_id}", "Xóa mềm khoản chi, bỏ khỏi số dư tạm tính, thông báo cho người trả và người được chia. Trả 409 nếu sổ đã quyết toán.", "UC-11-0009", "Chủ, TN"),
    ("DELETE", "/trips/{trip_id}/receipt-photos/{photo_id}", "Gỡ ảnh hóa đơn chưa gắn vào khoản chi nào.", "UC-11-0006", "Chủ"),
])

part("Quỹ nhóm, quyết toán và khoản chuyển", "fund, settlement, debts, transfers", [
    ("POST", "/trips/{trip_id}/fund/contributions", "Đánh dấu đã chuyển hoặc đã trả tiền mặt cho một khoản góp; tạo khoản chuyển chờ xác nhận và thông báo người giữ quỹ. Người giữ quỹ tự góp thì ghi đã nhận ngay. Nhận `Idempotency-Key`.", "UC-11-0003", "TV"),
    ("POST", "/trips/{trip_id}/debts/{debt_id}/repayments", "Đánh dấu đã chuyển hoặc tiền mặt cho khoản nợ (có thể trả một phần); tạo khoản chuyển chờ xác nhận và thông báo người nhận.", "UC-11-0012", "Người nợ"),
    ("POST", "/trips/{trip_id}/transfers", "Người nhận tự ghi đã nhận tiền khi người trả chưa đánh dấu.", "UC-11-0013", "Người nhận"),
    ("GET", "/trips/{trip_id}/fund", "Quỹ nhóm: người giữ, số dư, hạn góp, mức góp đề xuất, số đã góp và còn thiếu của người gọi, cờ đã khai tài khoản nhận tiền của từng thành viên.", "UC-11-0002, UC-11-0003", "TV"),
    ("GET", "/trips/{trip_id}/settlement-preview", "Bản xem trước quyết toán: số dư ròng và cách tính của từng người (kể cả người đã rời nhóm), danh sách khoản nợ dự kiến, khoản góp còn chờ xác nhận, phiên bản sổ.", "UC-11-0011", "TN"),
    ("GET", "/trips/{trip_id}/settlement", "Kết quả quyết toán đã lưu.", "UC-11-0010, UC-11-0011", "TV"),
    ("GET", "/trips/{trip_id}/debts", "Khoản nợ sau quyết toán, lọc `role=debtor|creditor` theo người gọi.", "UC-11-0010, UC-11-0012", "TV"),
    ("GET", "/trips/{trip_id}/debts/{debt_id}", "Người nhận, số tiền, trạng thái và cách tính khoản nợ.", "UC-11-0012", "TV"),
    ("GET", "/trips/{trip_id}/transfers", "Khoản chuyển, lọc `status` và `role=recipient|payer`; người nhận dùng để xem danh sách chờ xác nhận.", "UC-11-0013", "TV"),
    ("GET", "/trips/{trip_id}/transfers/{transfer_id}", "Người chuyển, số tiền, thời điểm đánh dấu và nội dung chuyển khoản có mã tham chiếu.", "UC-11-0013", "Người nhận, người trả"),
    ("QUERY", "/trips/{trip_id}/fund/payment-code", "Tạo mã VietQR (chuẩn NAPAS) cho số tiền muốn góp: tài khoản của người giữ quỹ, số tiền và mã tham chiếu. Không ghi khoản góp. Trả 409 nếu sổ đã quyết toán.", "UC-11-0003", "TV"),
    ("QUERY", "/trips/{trip_id}/debts/{debt_id}/payment-code", "Tạo mã VietQR cho khoản nợ hoặc một phần khoản nợ. Trả 409 nếu người nhận chưa khai tài khoản nhận tiền.", "UC-11-0012", "Người nợ"),
    ("PUT", "/trips/{trip_id}/fund", "Thiết lập hoặc sửa quỹ: người giữ quỹ, mức góp đề xuất từng người, hạn góp. Đổi người giữ quỹ tạo khoản chuyển bàn giao số dư. Trả 422 và gửi đề nghị khai báo nếu người giữ quỹ chưa có tài khoản nhận tiền.", "UC-11-0002", "TN"),
    ("PUT", "/trips/{trip_id}/settlement", "Quyết toán: khóa sổ, khoản chi và khoản góp, tạo khoản nợ, đăng tin nhắn hệ thống, thông báo từng người. Bắt buộc `If-Match` theo phiên bản sổ; trả 412 nếu dữ liệu đổi sau bản xem trước; 409 nếu chuyến đi chưa kết thúc hoặc sổ đã quyết toán.", "UC-11-0011", "TN"),
    ("PATCH", "/trips/{trip_id}/transfers/{transfer_id}", "Người nhận xác nhận (`status=received`, kèm `actual_amount` nếu khác) hoặc báo chưa nhận được (`status=not_received`). Mỗi khoản chuyển chỉ được tính một lần; trả 409 nếu đã xác nhận.", "UC-11-0013, UC-11-0002", "Người nhận"),
])

part("Tài khoản nhận tiền và ngân hàng", "payout-account, banks", [
    ("GET", "/banks", "Danh sách ngân hàng hỗ trợ VietQR.", "UC-11-0001", "TV"),
    ("GET", "/me/payout-account", "Tài khoản nhận tiền của người gọi; số tài khoản được che bớt.", "UC-11-0001", "TV"),
    ("QUERY", "/me/payout-account", "Kiểm tra định dạng số tài khoản, chuẩn hóa tên chủ tài khoản và tạo mã VietQR mẫu không kèm số tiền để quét thử. Không lưu.", "UC-11-0001", "TV"),
    ("PUT", "/me/payout-account", "Lưu hoặc thay tài khoản nhận tiền; số tài khoản được mã hóa khi lưu. Trả 422 kèm lỗi theo trường.", "UC-11-0001", "TV"),
    ("DELETE", "/me/payout-account", "Gỡ tài khoản nhận tiền.", "UC-11-0001", "TV"),
])

part("Quản trị dữ liệu địa điểm và cộng đồng", "admin: places, proposals, reference-trips", [
    ("POST", "/admin/places/{place_id}/revisions", "Tạo phiên bản mới của địa điểm kèm nguồn và lý do: sửa trường, đánh dấu ngừng hoạt động, hoặc xác minh (`verification_status=verified`). Bắt buộc `If-Match`; trả 412 kèm bản mới nhất nếu người khác vừa lưu; 422 nếu nguồn trống hoặc không hợp lệ.", "UC-10-0001, UC-10-0002", "BA"),
    ("GET", "/admin/places/{place_id}", "Các trường của địa điểm cùng giá trị, nguồn và thời điểm cập nhật từng trường.", "UC-10-0001, UC-10-0002", "BA"),
    ("GET", "/admin/place-sources", "Các nguồn dữ liệu được phép dùng.", "UC-10-0002", "BA"),
    ("GET", "/admin/place-proposals", "Hàng chờ đề xuất, lọc `status`; đề xuất gần một địa điểm đã có mang nhãn “Có thể trùng”.", "UC-10-0003", "BA"),
    ("GET", "/admin/place-proposals/{proposal_id}", "Chi tiết đề xuất kèm các địa điểm ở gần.", "UC-10-0003", "BA"),
    ("GET", "/admin/reference-trips", "Chuyến đi tham khảo, lọc `status`.", "UC-10-0004", "BA"),
    ("GET", "/admin/reference-trip-removal-reasons", "Danh sách lý do gỡ theo quy tắc đăng bài.", "UC-10-0004", "BA"),
    ("QUERY", "/admin/places", "Rà soát địa điểm: lọc mức tin cậy, trường còn thiếu hoặc lâu chưa cập nhật; địa điểm chưa xác minh lên trước; kèm số bản ghi mỗi mức.", "UC-10-0001", "BA"),
    ("QUERY", "/admin/places/{place_id}/revisions", "Kiểm tra nguồn và giá trị, trả bản xem trước gồm giá trị cũ và mới, không lưu.", "UC-10-0002", "BA"),
    ("QUERY", "/admin/place-sources/{source_id}", "Tra giá trị của một địa điểm từ nguồn được phép để điền vào biểu mẫu.", "UC-10-0002", "BA"),
    ("PUT", "/admin/places/{place_id}/cover-photo", "Thay ảnh đặc trưng; ghi thành phiên bản mới.", "UC-10-0002", "BA"),
    ("PATCH", "/admin/place-proposals/{proposal_id}", "Quyết định đề xuất (`decision=approved|rejected|needs_info`, `reason`). Duyệt thì tạo địa điểm với nguồn là người đề xuất. Trả 409 nếu đề xuất đã có quyết định hoặc trùng địa điểm đã có; 422 nếu thiếu lý do.", "UC-10-0003", "BA"),
    ("PATCH", "/admin/reference-trips/{reference_trip_id}", "Gỡ chuyến đi tham khảo vi phạm (`status=removed`, `reason_code`), chặn tạo chuyến đi mới từ nó và gửi tin nhắn từ chối cho tác giả. Trả 410 nếu tác giả đã gỡ.", "UC-10-0004", "BA"),
])

part("Quản trị hệ thống", "admin: accounts", [
    ("GET", "/admin/accounts", "Tìm tài khoản theo `email`.", "UC-10-0007, UC-10-0008", "SA"),
    ("GET", "/admin/accounts/{user_id}", "Tài khoản kèm vai trò quản trị và trạng thái khóa.", "UC-10-0007, UC-10-0008", "SA"),
    ("GET", "/admin/role-assignments", "Các tài khoản đang có vai trò quản trị.", "UC-10-0007", "SA"),
    ("GET", "/admin/audit-logs", "Nhật ký cấp, thu hồi vai trò, khóa tài khoản và sửa dữ liệu địa điểm; lọc theo người thực hiện, hành động, đối tượng.", "UC-10-0007, UC-10-0008", "SA"),
    ("GET", "/internal/auth/grafana", "Nginx gọi qua `auth_request` cho mỗi yêu cầu tới `/grafana`: 204 nếu tài khoản là System Admin, 403 nếu không.", "UC-10-0006", "Nội bộ"),
    ("PUT", "/admin/accounts/{user_id}/admin-role", "Cấp vai trò (`role=business_admin|system_admin`), ghi nhật ký. Trả 409 nếu tài khoản đang giữ vai trò quản trị kia.", "UC-10-0007", "SA"),
    ("PATCH", "/admin/accounts/{user_id}", "Khóa hoặc mở khóa (`locked`, `reason` bắt buộc), ghi nhật ký; tài khoản bị khóa bị từ chối từ yêu cầu kế tiếp. Trả 403 với System Admin khởi tạo.", "UC-10-0008", "SA"),
    ("DELETE", "/admin/accounts/{user_id}/admin-role", "Thu hồi vai trò quản trị, ghi nhật ký. Trả 403 với System Admin khởi tạo.", "UC-10-0007", "SA"),
], note="UC-10-0005 (Sentry) không có endpoint trong Gin API: System Admin làm việc trên giao diện của Sentry.")

part("Cấu hình và tình trạng hệ thống", "system", [
    ("GET", "/config/client", "Cấu hình cho ứng dụng khách: độ dài tin nhắn tối đa, kích thước và kiểu tệp cho phép, thời hạn lời mời, phiên bản điều khoản hiện hành.", "UC-05-0004, UC-05-0018", "Khách"),
    ("GET", "/terms/current", "Điều khoản sử dụng và Chính sách quyền riêng tư hiện hành.", "UC-01-0001", "Khách"),
    ("GET", "/terms/{version}", "Một phiên bản điều khoản cụ thể.", "UC-01-0002", "Khách"),
    ("GET", "/healthz", "Tình trạng Gin API và kết nối PostgreSQL (nằm ngoài tiền tố `/api/v1`).", "UC-10-0006", "Nội bộ"),
    ("HEAD", "/healthz", "Như trên, không có thân phản hồi.", "UC-10-0006", "Nội bộ"),
    ("OPTIONS", "/{path}", "Trả header `Allow` và, với tài nguyên nhận QUERY, header `Accept-Query`.", "—", "Khách"),
])

part("Nội bộ: Harness và Synapse", "internal", [
    ("POST", "{harness}/v1/runs", "Gin API giao một lượt xử lý AI cho Harness (yêu cầu hệ thống, diễn giải, đọc hóa đơn, tóm tắt đánh giá). Trả 202 kèm `run_id`.", "UC-05-0007", "Nội bộ"),
    ("SSE", "{harness}/v1/runs/{run_id}/events", "Gin API đọc sự kiện của lượt xử lý (`stage`, `delta`, `tool_call`, `result`, `error`) rồi chuyển tiếp tới luồng SSE của người dùng.", "UC-05-0007", "Nội bộ"),
    ("GET", "/internal/v1/tools/trips/{trip_id}/context", "Công cụ của Harness: tóm tắt chuyến đi trong phạm vi người yêu cầu được xem. Token có phạm vi hẹp.", "UC-05-0007", "Nội bộ"),
    ("GET", "/internal/v1/tools/places/{place_id}/reviews", "Công cụ của Harness: các bài đánh giá được phép dùng để tóm tắt.", "UC-06-0002", "Nội bộ"),
    ("GET", "/internal/v1/tools/faq", "Công cụ của Harness: tra trang FAQ và chính sách.", "UC-05-0007", "Nội bộ"),
    ("QUERY", "/internal/v1/tools/places", "Công cụ của Harness: tìm địa điểm theo điều kiện có cấu trúc.", "UC-05-0007, UC-06-0001", "Nội bộ"),
    ("POST", "/internal/v1/tools/system-requests/{request_id}/proposals", "Công cụ của Harness: đề xuất một thao tác (khai báo, chọn địa điểm, tạo bình chọn, gợi ý phương án) chờ người dùng xác nhận. Gin API kiểm tra dữ liệu bằng thẻ `binding`.", "UC-05-0007, UC-05-0011", "Nội bộ"),
    ("PUT", "/internal/v1/tools/places/{place_id}/review-summary", "Công cụ của Harness: ghi kết quả tóm tắt đánh giá ba thẻ.", "UC-06-0002", "Nội bộ"),
    ("PUT", "/_matrix/app/v1/transactions/{txn_id}", "Synapse đẩy sự kiện phòng tới Gin API theo Application Service API; Gin API dùng sự kiện trả lời để tạo thông báo cho tác giả tin nhắn gốc.", "UC-05-0017", "Nội bộ"),
    ("DELETE", "{harness}/v1/runs/{run_id}", "Hủy lượt xử lý khi người dùng hủy yêu cầu.", "UC-05-0007", "Nội bộ"),
])

MATRIX = [
    ("PUT", "/_matrix/client/v3/rooms/{room_id}/send/m.room.message/{txn_id}", "Gửi tin nhắn; trả lời dùng quan hệ rich reply, sửa dùng `m.replace`. `txn_id` chống gửi trùng.", "UC-05-0004, UC-05-0015, UC-05-0017"),
    ("PUT", "/_matrix/client/v3/rooms/{room_id}/redact/{event_id}/{txn_id}", "Xóa tin nhắn; homeserver để lại sự kiện đã bị xóa nội dung.", "UC-05-0016"),
    ("POST", "/_matrix/media/v3/upload", "Tải tệp đính kèm lên homeserver.", "UC-05-0018"),
    ("GET", "/_matrix/client/v1/media/download/{server_name}/{media_id}", "Tải tệp đính kèm, có xác thực.", "UC-05-0018"),
    ("GET", "/_matrix/client/v3/sync", "Nhận sự kiện mới bằng long-polling.", "UC-05-0004, UC-05-0006"),
    ("GET", "/_matrix/client/v3/rooms/{room_id}/messages", "Tải lịch sử tin nhắn theo trang.", "UC-05-0006"),
]

# ---------------------------------------------------------------- render
SPECIAL = {'\\': r'\textbackslash{}', '&': r'\&', '%': r'\%', '$': r'\$', '#': r'\#',
           '_': r'\_', '{': r'\{', '}': r'\}', '~': r'\textasciitilde{}', '^': r'\textasciicircum{}'}
def esc(s):
    return ''.join(SPECIAL.get(c, c) for c in s)

def brk(e):
    for c in ('|', '=', ',', r'\_'):
        e = e.replace(c, c + r'\allowbreak{}')
    return e

def code(s):
    return r'\texttt{' + brk(esc(s)) + '}'

def desc(s):
    out, parts = [], re.split(r'`([^`]*)`', s)
    for i, p in enumerate(parts):
        out.append(code(p) if i % 2 else esc(p))
    return ''.join(out).replace('“', "``").replace('”', "''")

def path(s):
    e = esc(s)
    for c in ('/', '-', r'\_'):
        e = e.replace(c, c + r'\allowbreak{}')
    return r'\texttt{' + e + '}'

def method(m):
    return r'\texttt{' + m + '}'

def sort(routes):
    return sorted(routes, key=lambda r: ORDER.index(r[0]))

def check():
    seen = set()
    for t, o, rs, _ in P:
        for r in rs:
            assert r[0] in ORDER, r
            k = (r[0], r[1])
            assert k not in seen, k
            seen.add(k)
    return len(seen)

def body():
    L = []
    for i, (t, o, rs, note) in enumerate(P, 1):
        L.append(r'\paragraph{Phần %d: %s (%s)}' % (i, esc(t), code(o)))
        L.append(r'\begin{itemize}[nosep, leftmargin=0pt, label={}]')
        for m, p, *_ in sort(rs):
            L.append(r'    \item \makebox[1.9cm][l]{%s}%s' % (method(m), path(p)))
        L.append(r'\end{itemize}')
        L.append('')
    return '\n'.join(L)

# Tạm ẩn cột Mô tả và Quyền: nội dung vẫn được sinh nhưng nằm trong chú thích LaTeX.
# Đặt True để hiện lại.
SHOW_DETAILS = False
# Tạm ẩn cột UC (chỉ có tác dụng khi SHOW_DETAILS = False).
SHOW_UC = False

COLS_FULL = r'|P{1.65cm}|P{4.3cm}|>{\raggedright\arraybackslash}p{5.2cm}|P{1.75cm}|P{1.35cm}|'
HEAD_FULL = (r'\hline' '\n'
        r'\textbf{Phương\newline thức} & \textbf{Đường dẫn} & \textbf{Mô tả và mã trạng thái} & \textbf{UC} & \textbf{Quyền} \\' '\n'
        r'\hline')
COLS_SHORT = r'|P{1.65cm}|P{9.6cm}|P{3.6cm}|'
HEAD_SHORT = (r'\hline' '\n'
        r'\textbf{Phương\newline thức} & \textbf{Đường dẫn} & \textbf{UC} \\' '\n'
        r'\hline')
COLS_MIN = r'|P{1.65cm}|P{13.2cm}|'
HEAD_MIN = (r'\hline' '\n'
        r'\textbf{Phương\newline thức} & \textbf{Đường dẫn} \\' '\n'
        r'\hline')
if not SHOW_DETAILS and not SHOW_UC:
    COLS_SHORT, HEAD_SHORT = COLS_MIN, HEAD_MIN
COLS = COLS_FULL if SHOW_DETAILS else COLS_SHORT
HEAD = HEAD_FULL if SHOW_DETAILS else HEAD_SHORT

def short_row(m, p, u):
    if SHOW_UC:
        return [r'%s & %s & %s \\ \hline' % (method(m), path(p), ucs(u))]
    return [r'%s & %s \\ \hline' % (method(m), path(p)), '% UC: ' + u]

def comment(s):
    return ' '.join(s.split())

def ucs(u):
    return esc(u).replace(', ', r',\newline ')

def appendix_tables():
    L = []
    for i, (t, o, rs, note) in enumerate(P, 1):
        L.append(r'\Needspace{10\baselineskip}')
        L.append(r'\subsection{Phần %d: %s (%s)}' % (i, esc(t), code(o)))
        L.append(r'\label{app:api-phan-%d}' % i)
        if note:
            L.append(note)
            L.append('')
        L.append(r'{\small\setlength{\tabcolsep}{3pt}\renewcommand{\arraystretch}{1.15}')
        L.append(r'\begin{longtable}{%s}' % COLS)
        L.append(HEAD + r' \endfirsthead')
        L.append(HEAD + r' \endhead')
        L.append(r'\hline \endfoot')
        for m, p, d, u, a in sort(rs):
            if SHOW_DETAILS:
                L.append(r'%s & %s & %s & %s & %s \\ \hline' % (method(m), path(p), desc(d), ucs(u), esc(a)))
            else:
                L.extend(short_row(m, p, u))
                L.append('% Mô tả: ' + comment(desc(d)))
                L.append('% Quyền: ' + esc(a))
        L.append(r'\end{longtable}}')
        L.append(r'\FloatBarrier')
        L.append('')
    return '\n'.join(L)

def matrix_table():
    if SHOW_DETAILS:
        cols = r'|P{1.65cm}|P{5.5cm}|>{\raggedright\arraybackslash}p{5.4cm}|P{2.0cm}|'
        head = (r'\hline' '\n'
                r'\textbf{Phương\newline thức} & \textbf{Đường dẫn} & \textbf{Vai trò} & \textbf{UC} \\' '\n'
                r'\hline')
    else:
        cols, head = COLS_SHORT, HEAD_SHORT
    L = [r'{\small\setlength{\tabcolsep}{3pt}\renewcommand{\arraystretch}{1.15}',
         r'\begin{longtable}{%s}' % cols,
         r'\caption{Các endpoint của Matrix Client-Server API mà ứng dụng khách gọi trực tiếp}\label{tab:api-matrix}\\',
         head + r' \endfirsthead', head + r' \endhead', r'\hline \endfoot']
    for m, p, d, u in MATRIX:
        if SHOW_DETAILS:
            L.append(r'%s & %s & %s & %s \\ \hline' % (method(m), path(p), desc(d), ucs(u)))
        else:
            L.extend(short_row(m, p, u))
            L.append('% Vai trò: ' + comment(desc(d)))
    L += [r'\end{longtable}}', r'\FloatBarrier']
    return '\n'.join(L)

if __name__ == '__main__':
    n = check()
    out = sys.argv[1]
    hdr = '% Tệp sinh tự động từ report/scripts/api_routes.py — sửa nguồn rồi sinh lại, không sửa tay.\n'
    open(os.path.join(out, 'thiet-ke-api-danh-sach.tex'), 'w', encoding='utf-8').write(hdr + body())
    open(os.path.join(out, 'phu-luc-api-bang.tex'), 'w', encoding='utf-8').write(hdr + appendix_tables() + '\n\\subsection{Endpoint Matrix do ứng dụng khách gọi trực tiếp}\n\\label{app:api-matrix}\n' + matrix_table() + '\n')
    counts = {}
    for _, _, rs, _ in P:
        for r in rs:
            counts[r[0]] = counts.get(r[0], 0) + 1
    print(n, 'endpoints in', len(P), 'parts', counts)
