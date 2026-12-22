# AI lập khung chuyến đi, bộ giải lập lịch từng điểm đến

Trạng thái: chấp nhận (2026-12-23).

## Bối cảnh

Một lần giải xử lý tối đa 7 ngày trong một khu vực. Chuyến đi qua nhiều tỉnh, có chuyến bay và ngày nghỉ, không đưa vào một lần giải được: bài toán quá lớn và bộ giải không biết chuyến bay. Mô hình ngôn ngữ hiểu mong muốn của nhóm nhưng không bảo đảm được giờ giấc, chi phí và ràng buộc.

## Quyết định

1. AI đề xuất khung chuyến đi: điểm đến, số ngày, cách di chuyển giữa các điểm đến, ngày nghỉ. AI chọn địa điểm từ mã mà Gin API trả về, không viết giờ, giá hay kết luận khả thi.
2. Thành viên sửa và xác nhận khung. Trước đó không có lần giải nào.
3. Gin API kiểm tra khung bằng quy tắc cố định: ngày nối nhau, giờ ra sân bay, chia ngân sách, không trùng địa điểm.
4. Bộ giải lập lịch riêng từng điểm đến. Phần nào thất bại thì chỉ giải lại phần đó.
5. Mọi phương án qua một bộ kiểm tra viết tách khỏi bộ giải trước khi thành viên thấy.

## Phương án đã cân nhắc

- **Đưa cả chuyến vào một lần giải.** Tối ưu chung được mức công bằng, nhưng phải mở rộng mô hình cho chuyến bay và nhiều thành phố, thời gian giải tăng mạnh.
- **Để AI viết cả lịch trình.** Đơn giản nhất, nhưng không bảo đảm lịch đi được.

## Hệ quả

- Mức công bằng giữa các thành viên được đo và hiển thị trên cả chuyến, không được tối ưu chung giữa các điểm đến.
- Chặng liên tỉnh và ngày nghỉ cần chỗ lưu riêng, vì mỗi mục của lịch trình hiện phải là một địa điểm.
