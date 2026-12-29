# Thời gian đi đường được tính trước, ứng dụng đang chạy không có bộ định tuyến

Trạng thái: chấp nhận (2026-12-23).

## Bối cảnh

Khoảng cách đường chim bay khiến hai địa điểm ở hai bờ sông trông rất gần. Bộ giải cần thời gian và quãng đường thật giữa mọi cặp địa điểm, theo từng cách di chuyển. Dự án không có ngân sách cho API trả phí và máy chủ nhỏ.

## Quyết định

1. Một tác vụ chạy riêng dùng Valhalla trên dữ liệu OpenStreetMap để tính phút và km cho mọi cặp địa điểm trong cùng điểm đến, theo từng cách di chuyển, rồi lưu vào cơ sở dữ liệu kèm phiên bản bản đồ. Đường đi của mỗi cặp cũng được lưu, để bản đồ vẽ theo đường phố.
2. Ứng dụng đang chạy chỉ đọc bảng này. Cặp bị thiếu nghĩa là chặng đó không đi được, không thay bằng đường chim bay.
3. Hệ số theo giờ nhân lên thời gian đã lưu và được ghi rõ là giả định.
4. Giao thông trực tiếp chỉ hỏi cho chặng sắp tới của chuyến đi đang diễn ra. Khi nguồn này lỗi hoặc hết hạn mức thì dùng bảng đã lưu nhân hệ số.

## Phương án đã cân nhắc

- **Google Routes.** Điều khoản không cho hiển thị kết quả trên bản đồ khác và không cho lưu ma trận; chi phí lớn khi hỏi mọi cặp.
- **Chạy bộ định tuyến cùng ứng dụng.** Luôn mới, nhưng tốn bộ nhớ thường trực cho dữ liệu hiếm khi đổi.

## Hệ quả

- Địa điểm mới chỉ vào được phương án sau khi tác vụ đã chạy cho nó.
- Đường mới mở hoặc bị chặn chỉ được thấy sau lần cập nhật bản đồ tiếp theo.
