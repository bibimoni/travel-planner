# UC-07-0006: Chốt phương án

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
    actor TN as Trưởng nhóm
    participant App as Ứng dụng HarmoTrek
    participant API as Gin API
    participant Q as Hàng đợi Redis
    participant W as Rust worker
    participant DB as PostgreSQL
    participant MX as Synapse

    TN->>App: Chọn chốt trên một phương án đã giữ
    App->>API: Yêu cầu chốt phương án
    activate API
    API->>DB: Kiểm tra vai trò Trưởng nhóm và trạng thái chuyến đi
    DB--)API: Vai trò và trạng thái
    break Chuyến đi đã được chốt trước đó
        API--)App: Từ chối, kèm lịch trình đang có hiệu lực
        App--)TN: Chỉ tới lịch trình đang có hiệu lực
    end
    API-)Q: Đẩy tác vụ kiểm tra lại phương án
    W->>Q: Đọc tác vụ
    Q--)W: Tác vụ kiểm tra
    activate W
    W->>W: Kiểm tra lại phương án theo dữ liệu hiện tại
    W-)Q: Ghi kết quả kiểm tra
    deactivate W
    API->>Q: Đọc kết quả kiểm tra
    Q--)API: Kết quả kiểm tra
    break Không còn qua kiểm tra
        API--)App: Lý do không chốt được
        App--)TN: Nêu lý do, gợi ý lập phương án mới
    end
    API--)App: Tóm tắt phương án
    deactivate API
    App--)TN: Hiển thị tóm tắt và yêu cầu xác nhận
    alt Hủy
        TN->>App: Hủy xác nhận
        App--)TN: Chuyến đi giữ trạng thái đang lên kế hoạch
    else Xác nhận
        TN->>App: Xác nhận chốt phương án
        App->>API: Xác nhận chốt
        activate API
        API->>DB: Đặt phương án làm lịch trình đang có hiệu lực
        alt Chưa tới ngày bắt đầu
            API->>DB: Chuyển chuyến đi sang chưa bắt đầu
        else Đã tới ngày bắt đầu
            API->>DB: Chuyển chuyến đi sang đang diễn ra
        end
        par Đăng tin nhắn hệ thống
            API->>MX: Đăng tin nhắn hệ thống vào hội thoại của chuyến đi
        and Thông báo
            API->>DB: Tạo thông báo cho mọi thành viên
        end
        API--)App: Chốt thành công
        deactivate API
        App--)TN: Hiển thị lịch trình đang có hiệu lực
    end
```
