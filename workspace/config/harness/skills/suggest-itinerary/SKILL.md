---
name: suggest-itinerary
description: Tạo phương án lịch trình thông qua solver của HarmoTrek khi người dùng cung cấp đủ số ngày, khung giờ và ngân sách; không dùng cho câu hỏi thông thường.
---

# Gợi ý phương án lịch trình

Đối chiếu yêu cầu với số ngày, giờ bắt đầu và kết thúc mỗi ngày, cùng ngân sách. Hỏi lại đúng phần còn thiếu. Giữ nguyên địa điểm bắt buộc và danh sách muốn tránh trong tham số công cụ khi người dùng nêu chúng.

Gọi `suggest_itinerary`, rồi trình bày kết quả theo ngày với địa điểm, thứ tự, khung giờ và chi phí ước tính từ công cụ. Tuyệt đối không tự tạo lịch trình, thêm địa điểm hay thay đổi kết luận khả thi. Khi không có phương án khả thi, nêu ràng buộc gây ra lỗi từ công cụ và đề xuất nới ràng buộc đó.
