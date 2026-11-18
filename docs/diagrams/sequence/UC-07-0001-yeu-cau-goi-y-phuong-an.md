# UC-07-0001: Yêu cầu gợi ý phương án

```mermaid
---
config:
  theme: redux
  look: classic
  fontFamily: '''Open Sans Variable'', sans-serif'
  themeVariables:
    fontFamily: '''Open Sans Variable'', sans-serif'
  themeCSS: ".actor-line { stroke-dasharray: 5 4; }"
---
sequenceDiagram
    actor KDL as Khách du lịch
    participant App as Ứng dụng HarmoTrek
    participant API as Gin API
    participant H as Harness
    participant Q as Hàng đợi Redis
    participant W as Rust worker
    participant DB as PostgreSQL

    KDL->>App: Chọn Gợi ý phương án
    App->>API: Lấy tham số hiện hành
    activate API
    API->>DB: Kiểm tra quyền thành viên và trạng thái chuyến đi
    DB--)API: Quyền và trạng thái
    break Bị loại hoặc chuyến đi đã kết thúc
        API--)App: Từ chối yêu cầu
        App--)KDL: Báo không thể gợi ý
    end
    API->>DB: Đọc trạng thái khai báo, thời gian, ngân sách và địa điểm trong phạm vi được chia sẻ
    DB--)API: Tham số
    API--)App: Tham số hiện hành
    deactivate API
    App--)KDL: Hiển thị tham số để xem lại
    opt Nêu thêm ràng buộc cho lần gợi ý này
        KDL->>App: Mô tả ràng buộc
        App->>API: Gửi lời mô tả ràng buộc
        activate API
        API->>H: Trích xuất ràng buộc có cấu trúc
        activate H
        H--)API: Ràng buộc có cấu trúc
        deactivate H
        API->>DB: Ghi ràng buộc vào yêu cầu
        API--)App: Tham số đã cập nhật
        deactivate API
    end
    KDL->>App: Gửi yêu cầu
    App->>API: Tạo yêu cầu gợi ý phương án
    activate API
    API->>DB: Tạo yêu cầu hệ thống và lưu đầu vào
    API-)Q: Đẩy tác vụ lập phương án kèm mã công việc
    API--)App: Mã công việc
    deactivate API
    App--)KDL: Hiển thị giai đoạn đang thực hiện
    W->>Q: Đọc tác vụ
    Q--)W: Tác vụ lập phương án
    activate W
    W->>W: Lập các phương án khác biệt bằng bộ giải
    alt Có phương án
        W->>W: Kiểm tra độc lập từng phương án trên đúng đầu vào
    else Không có phương án khả thi
        W->>W: Xác định các điều kiện xung đột
    end
    W-)Q: Ghi kết quả và xác nhận tác vụ
    deactivate W
    API->>Q: Đọc kết quả tác vụ
    activate API
    Q--)API: Kết quả tác vụ
    API->>DB: Lưu phương án và trạng thái tác vụ
    API-)App: Đẩy kết quả qua SSE
    deactivate API
    alt Có phương án qua kiểm tra
        App--)KDL: Hiển thị các phương án cho riêng người gửi
    else Không có phương án khả thi
        App--)KDL: Báo không lập được kèm điều kiện xung đột
    else Lỗi hoặc hết thời gian chờ
        App--)KDL: Báo lỗi, không trả phương án dở dang
    end
```
